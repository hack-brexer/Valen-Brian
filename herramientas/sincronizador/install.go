package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// The program always runs from its own folder, outside the project folder.
// If it ran from inside the project, Windows would lock the .exe and git
// could not replace it when a new version is published.

func installDir() string {
	if runtime.GOOS == "windows" {
		if la := os.Getenv("LOCALAPPDATA"); la != "" {
			return filepath.Join(la, "ValenBrianSync")
		}
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		dir = os.TempDir()
	}
	return filepath.Join(dir, "ValenBrianSync")
}

func installedExe() string {
	name := "Sincronizador"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	return filepath.Join(installDir(), name)
}

func selfPath() string {
	p, err := os.Executable()
	if err != nil {
		return ""
	}
	if r, err := filepath.EvalSymlinks(p); err == nil {
		p = r
	}
	return p
}

func samePath(a, b string) bool {
	a, b = filepath.Clean(a), filepath.Clean(b)
	if runtime.GOOS == "windows" {
		return strings.EqualFold(a, b)
	}
	return a == b
}

// copyFile writes src to dst through a temporary file so a half-copied
// program is never left behind.
func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	tmp := dst + ".tmp"
	out, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		os.Remove(tmp)
		return err
	}
	if err := out.Close(); err != nil {
		os.Remove(tmp)
		return err
	}
	os.Remove(dst)
	return os.Rename(tmp, dst)
}

// relaunchFromInstallDir copies this program to its own folder (if that copy
// is missing or older) and starts it from there. It returns true if the
// caller should exit because the installed copy has taken over.
func relaunchFromInstallDir(args []string) bool {
	self, target := selfPath(), installedExe()
	if self == "" || samePath(self, target) {
		return false
	}
	if v := fileVersion(target); v < appVersion {
		if err := copyFile(self, target); err != nil {
			return false // run from here instead; better than not running at all
		}
	}
	cmd := exec.Command(target, args...)
	hideWindow(cmd)
	return cmd.Start() == nil
}

// isInstalledCopy tells whether this process runs from its own folder.
func isInstalledCopy() bool {
	return samePath(selfPath(), installedExe())
}

// cleanOldCopy removes the copy left behind by the last self-update.
func cleanOldCopy() {
	if p := selfPath(); p != "" {
		os.Remove(p + ".old")
	}
}

// newerExeInRepo returns the project folder's Sincronizador.exe if it is a
// newer version than the one running.
func newerExeInRepo(repo string) string {
	if repo == "" || runtime.GOOS != "windows" {
		return ""
	}
	p := filepath.Join(repo, "herramientas", "Sincronizador.exe")
	if fileVersion(p) > appVersion {
		return p
	}
	return ""
}

// selfUpdate swaps the running program for the newer one in the project
// folder and restarts it. Windows lets a running .exe be renamed, so the old
// one is moved aside and the new one copied into its place.
func (a *App) selfUpdate(newExe string, srv *http.Server, port int) error {
	self := selfPath()
	old := self + ".old"
	os.Remove(old)
	if err := os.Rename(self, old); err != nil {
		return err
	}
	if err := copyFile(newExe, self); err != nil {
		os.Rename(old, self)
		return err
	}
	srv.Close()
	time.Sleep(200 * time.Millisecond)
	cmd := exec.Command(self, "--segundo-plano", "--puerto", fmt.Sprint(port))
	hideWindow(cmd)
	if err := cmd.Start(); err != nil {
		// Put the old program back and start it again.
		os.Remove(self)
		os.Rename(old, self)
		cmd = exec.Command(self, "--segundo-plano", "--puerto", fmt.Sprint(port))
		hideWindow(cmd)
		cmd.Start()
	}
	os.Exit(0)
	return nil
}
