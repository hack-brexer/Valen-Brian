// Sincronizador Valen-Brian: a small window with big buttons to keep the
// shared web folder in sync with GitHub without typing git commands.
//
// It runs a tiny web server on this computer only (127.0.0.1) and opens the
// window in the default browser. Build for Windows with build.sh.
package main

import (
	_ "embed"
	"encoding/json"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

//go:embed ui.html
var uiHTML []byte

const defaultPort = 47321

func main() {
	background := flag.Bool("segundo-plano", false, "start without opening the window (used when starting with Windows)")
	port := flag.Int("puerto", defaultPort, "local port for the window")
	flag.Parse()

	addr := fmt.Sprintf("127.0.0.1:%d", *port)
	url := "http://" + addr + "/"

	if alreadyRunning(addr) {
		// Already running: just show the window again.
		if !*background {
			openInBrowser(url)
		}
		return
	}
	if relaunchFromInstallDir(os.Args[1:]) {
		return
	}
	cleanOldCopy()

	ln, err := net.Listen("tcp", addr)
	if err != nil {
		if !*background {
			openInBrowser(url)
		}
		return
	}
	if isInstalledCopy() && autostartEnabled() {
		setAutostart(true) // make sure Windows starts this copy, not an old one
	}

	gitBin = findGit()
	cfg := loadConfig()
	if cfg.Name == "" {
		cfg.Name = guessName()
	}
	if !isRepo(cfg.RepoPath) {
		if found := guessRepo(); found != "" {
			cfg.RepoPath = found
		}
	}
	saveConfig(cfg)

	app := newApp(cfg)
	if gitBin == "" {
		app.setMessage("error", friendlyError(errNoGit))
	} else if !isRepo(cfg.RepoPath) {
		app.setMessage("info", "Elige la carpeta del proyecto (Valen-Brian) con el botón \"Cambiar carpeta\".")
	} else {
		app.setMessage("info", "Listo. Pulsa \"Actualizar\" para tener la última versión y publicar lo que hayas cambiado.")
		if cfg.AutoSync {
			app.run("Comprobando cambios…", func() error { return app.sync(true) })
		}
	}
	srv := &http.Server{Handler: app.routes(*port), ReadHeaderTimeout: 10 * time.Second}
	app.afterSync = func() {
		if !isInstalledCopy() {
			return
		}
		if newExe := newerExeInRepo(app.config().RepoPath); newExe != "" {
			app.setMessage("info", "Instalando la versión nueva del programa…")
			if err := app.selfUpdate(newExe, srv, *port); err != nil {
				app.setMessage("error", "No he podido instalar la versión nueva del programa. Ciérralo y vuelve a abrirlo.")
			}
		}
	}
	go app.autoLoop()

	if !*background {
		go func() {
			time.Sleep(300 * time.Millisecond)
			openInBrowser(url)
		}()
	}
	srv.Serve(ln)
}

func (a *App) routes(port int) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Write(uiHTML)
	})
	mux.HandleFunc("GET /api/state", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, a.state())
	})

	action := func(path string, h func(r *http.Request) (string, error)) {
		mux.HandleFunc("POST "+path, func(w http.ResponseWriter, r *http.Request) {
			msg, err := h(r)
			if err != nil {
				writeJSON(w, map[string]string{"error": err.Error()})
				return
			}
			writeJSON(w, map[string]string{"ok": msg})
		})
	}
	busyErr := fmt.Errorf("Espera un momento, estoy terminando otra cosa.")

	action("/api/update", func(r *http.Request) (string, error) {
		if !a.run("Actualizando: trayendo lo último y publicando tus cambios…", func() error { return a.sync(false) }) {
			return "", busyErr
		}
		return "", nil
	})
	action("/api/resolve", func(r *http.Request) (string, error) {
		keepMine := r.URL.Query().Get("keep") == "mine"
		if !a.run("Arreglando el choque de cambios…", func() error { return a.resolve(keepMine) }) {
			return "", busyErr
		}
		return "", nil
	})
	action("/api/open-web", func(r *http.Request) (string, error) {
		dir := a.config().RepoPath
		page := filepath.Join(dir, "index.html")
		if _, err := os.Stat(page); err != nil {
			return "", fmt.Errorf("No encuentro index.html en la carpeta del proyecto.")
		}
		openInBrowser(page)
		return "", nil
	})
	action("/api/open-folder", func(r *http.Request) (string, error) {
		dir := a.config().RepoPath
		if !isRepo(dir) {
			return "", fmt.Errorf("Primero elige la carpeta del proyecto.")
		}
		openFolder(dir)
		return "", nil
	})
	action("/api/auto", func(r *http.Request) (string, error) {
		on := r.URL.Query().Get("on") == "1"
		a.updateConfig(func(c *Config) { c.AutoSync = on })
		if on {
			a.setMessage("info", "Actualización automática activada: cada 30 segundos traigo lo último publicado, y lo que cambies se publica solo unos segundos después de guardar.")
			a.mu.Lock()
			a.lastFetch = time.Time{}
			a.mu.Unlock()
		} else {
			a.setMessage("info", "Actualización automática desactivada. Pulsa \"Actualizar\" cuando quieras.")
		}
		return "", nil
	})
	action("/api/autostart", func(r *http.Request) (string, error) {
		on := r.URL.Query().Get("on") == "1"
		if err := setAutostart(on); err != nil {
			return "", fmt.Errorf("No he podido cambiar el inicio automático.")
		}
		return "", nil
	})
	action("/api/pick-folder", func(r *http.Request) (string, error) {
		dir, err := pickFolder()
		if err != nil || dir == "" {
			return "", nil // cancelled
		}
		return "", a.setRepo(dir)
	})
	action("/api/set-folder", func(r *http.Request) (string, error) {
		var body struct{ Path string }
		json.NewDecoder(r.Body).Decode(&body)
		return "", a.setRepo(strings.Trim(strings.TrimSpace(body.Path), `"`))
	})
	action("/api/set-name", func(r *http.Request) (string, error) {
		var body struct{ Name string }
		json.NewDecoder(r.Body).Decode(&body)
		name := strings.TrimSpace(body.Name)
		if name == "" {
			return "", fmt.Errorf("Escribe tu nombre.")
		}
		a.updateConfig(func(c *Config) { c.Name = name })
		return "", nil
	})
	action("/api/quit", func(r *http.Request) (string, error) {
		go func() {
			time.Sleep(300 * time.Millisecond)
			a.opMu.Lock() // wait for any running operation to finish
			os.Exit(0)
		}()
		return "", nil
	})

	return guard(port, mux)
}

// alreadyRunning checks whether another copy is already serving the window.
func alreadyRunning(addr string) bool {
	c, err := net.DialTimeout("tcp", addr, 300*time.Millisecond)
	if err != nil {
		return false
	}
	c.Close()
	return true
}

func (a *App) setRepo(dir string) error {
	if !isRepo(dir) {
		return fmt.Errorf("Esa carpeta no es la del proyecto. Elige la carpeta Valen-Brian (la que tiene index.html).")
	}
	a.updateConfig(func(c *Config) { c.RepoPath = dir })
	a.setMessage("ok", "Carpeta guardada: "+dir)
	return nil
}

// guard only lets this computer's own window talk to the program, so a web
// page on the internet cannot press the buttons behind your back.
func guard(port int, next http.Handler) http.Handler {
	allowed := map[string]bool{
		fmt.Sprintf("127.0.0.1:%d", port): true,
		fmt.Sprintf("localhost:%d", port): true,
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !allowed[r.Host] {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		if r.Method != http.MethodGet && r.Header.Get("X-Sincronizador") != "1" {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(v)
}
