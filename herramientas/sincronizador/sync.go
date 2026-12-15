package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	autoCheckEvery = 10 * time.Second // how often auto mode looks at the folder
	autoQuietTime  = 20 * time.Second // wait this long after the last edit before uploading
	autoPullEvery  = 30 * time.Second // how often auto mode asks GitHub for news
)

type activity struct {
	Time string `json:"time"`
	Text string `json:"text"`
	Kind string `json:"kind"`
}

type commitInfo struct {
	Author  string `json:"author"`
	When    string `json:"when"`
	Message string `json:"message"`
}

// App holds everything the window shows and runs the git operations one at a time.
type App struct {
	opMu sync.Mutex // only one git operation at a time

	mu            sync.Mutex
	cfg           Config
	busy          string
	message       string
	messageKind   string // ok, info, error, conflict
	conflictFiles []string
	activity      []activity
	lastFetch     time.Time
	lastSync      time.Time
	afterSync     func() // checks for a newer version of this program
}

func newApp(cfg Config) *App {
	return &App{cfg: cfg}
}

func (a *App) config() Config {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.cfg
}

func (a *App) updateConfig(f func(*Config)) error {
	a.mu.Lock()
	f(&a.cfg)
	cfg := a.cfg
	a.mu.Unlock()
	return saveConfig(cfg)
}

func (a *App) setMessage(kind, text string) {
	a.mu.Lock()
	a.message, a.messageKind = text, kind
	a.mu.Unlock()
	a.log(kind, text)
}

func (a *App) log(kind, text string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if len(a.activity) > 0 && a.activity[0].Text == text {
		a.activity[0].Time = time.Now().Format("15:04")
		return
	}
	a.activity = append([]activity{{Time: time.Now().Format("15:04"), Text: text, Kind: kind}}, a.activity...)
	if len(a.activity) > 30 {
		a.activity = a.activity[:30]
	}
}

func (a *App) setBusy(text string) {
	a.mu.Lock()
	a.busy = text
	a.mu.Unlock()
}

func (a *App) inConflict() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return len(a.conflictFiles) > 0
}

// run executes one operation in the background unless another one is running.
func (a *App) run(label string, op func() error) bool {
	if !a.opMu.TryLock() {
		return false
	}
	a.setBusy(label)
	go func() {
		defer a.opMu.Unlock()
		defer a.setBusy("")
		if err := op(); err != nil {
			a.setMessage("error", friendlyError(err))
		}
		if a.afterSync != nil {
			a.afterSync()
		}
	}()
	return true
}

func (a *App) repo() (string, error) {
	dir := a.config().RepoPath
	if !isRepo(dir) {
		return "", errors.New("not a git repository")
	}
	return dir, nil
}

// saveLocal stores the person's edits in the local history (a commit), if there are any.
func (a *App) saveLocal(dir string) ([]string, error) {
	files, err := changedFiles(dir)
	if err != nil || len(files) == 0 {
		return nil, err
	}
	name := a.config().Name
	if name == "" {
		name = "Sin nombre"
	}
	if v, _ := git(dir, "config", "user.name"); v == "" {
		if _, err := git(dir, "config", "user.name", name); err != nil {
			return nil, err
		}
	}
	if v, _ := git(dir, "config", "user.email"); v == "" {
		email := strings.ToLower(strings.ReplaceAll(name, " ", "")) + "@users.noreply.github.com"
		if _, err := git(dir, "config", "user.email", email); err != nil {
			return nil, err
		}
	}
	if _, err := git(dir, "add", "-A"); err != nil {
		return nil, err
	}
	msg := fmt.Sprintf("Cambios de %s (%s)", name, time.Now().Format("02/01/2006 15:04"))
	if _, err := git(dir, "commit", "-m", msg); err != nil {
		return nil, err
	}
	return files, nil
}

// errConflict means both people changed the same part of the same file.
var errConflict = errors.New("conflict")

// bringChanges downloads what the friend uploaded and mixes it with our history.
// It returns a sentence describing what arrived (empty if there was nothing new).
func (a *App) bringChanges(dir, branch string) (string, error) {
	if _, err := git(dir, "fetch", "--prune", "origin"); err != nil {
		return "", err
	}
	a.mu.Lock()
	a.lastFetch = time.Now()
	a.mu.Unlock()
	_, behind, exists, err := aheadBehind(dir, branch)
	if err != nil || !exists || behind == 0 {
		return "", err
	}
	incomingOut, _ := git(dir, "log", "--no-merges", "--format=%an\x1f%at", "HEAD..origin/"+branch)
	incoming := describeIncoming(incomingOut)
	if _, err := git(dir, "merge", "--no-edit", "origin/"+branch); err != nil {
		files := unmergedFiles(dir)
		if mergeInProgress(dir) {
			git(dir, "merge", "--abort")
		}
		if len(files) > 0 {
			a.mu.Lock()
			a.conflictFiles = files
			a.mu.Unlock()
			return "", errConflict
		}
		return "", err
	}
	return incoming, nil
}

// describeIncoming builds "2 cambios publicados por Claude (21:18) y Brian (21:10)".
func describeIncoming(logOut string) string {
	type who struct {
		name  string
		count int
		last  time.Time
	}
	var order []*who
	byName := map[string]*who{}
	total := 0
	for _, l := range strings.Split(logOut, "\n") {
		p := strings.Split(l, "\x1f")
		if len(p) != 2 {
			continue
		}
		sec, _ := strconv.ParseInt(strings.TrimSpace(p[1]), 10, 64)
		t := time.Unix(sec, 0)
		w := byName[p[0]]
		if w == nil {
			w = &who{name: p[0]}
			byName[p[0]] = w
			order = append(order, w)
		}
		w.count++
		total++
		if t.After(w.last) {
			w.last = t
		}
	}
	if total == 0 {
		return "Nuevo: hay una versión más reciente publicada."
	}
	var names []string
	for _, w := range order {
		names = append(names, fmt.Sprintf("%s (%s)", w.name, w.last.Format("15:04")))
	}
	what := "1 cambio publicado"
	if total > 1 {
		what = fmt.Sprintf("%d cambios publicados", total)
	}
	return "Nuevo: " + what + " por " + joinSpanish(names) + ". Ya lo tienes en tu ordenador."
}

func joinSpanish(items []string) string {
	if len(items) <= 1 {
		return strings.Join(items, "")
	}
	return strings.Join(items[:len(items)-1], ", ") + " y " + items[len(items)-1]
}

// sendChanges uploads our saved changes to GitHub, retrying once if the friend
// uploaded something in the meantime.
func (a *App) sendChanges(dir, branch string) (bool, error) {
	for attempt := 0; attempt < 2; attempt++ {
		ahead, _, exists, err := aheadBehind(dir, branch)
		if err != nil {
			return false, err
		}
		if exists && ahead == 0 {
			return false, nil
		}
		_, err = git(dir, "push", "origin", "HEAD:refs/heads/"+branch)
		if err == nil {
			git(dir, "fetch", "origin")
			return true, nil
		}
		var ge *gitError
		if errors.As(err, &ge) && (strings.Contains(ge.output, "rejected") || strings.Contains(ge.output, "fetch first")) && attempt == 0 {
			if _, err := a.bringChanges(dir, branch); err != nil {
				return false, err
			}
			continue
		}
		return false, err
	}
	return false, nil
}

// sync does the whole round: save local edits, bring what others published,
// and publish ours. quiet hides the "nothing new" message (used by auto mode).
func (a *App) sync(quiet bool) error {
	dir, err := a.repo()
	if err != nil {
		return err
	}
	if mergeInProgress(dir) {
		git(dir, "merge", "--abort")
	}
	branch, err := currentBranch(dir)
	if err != nil {
		return err
	}
	saved, err := a.saveLocal(dir)
	if err != nil {
		return err
	}
	incoming, err := a.bringChanges(dir, branch)
	if errors.Is(err, errConflict) {
		a.setMessage("conflict", conflictText)
		return nil
	}
	if err != nil {
		return err
	}
	pushed, err := a.sendChanges(dir, branch)
	if errors.Is(err, errConflict) {
		a.setMessage("conflict", conflictText)
		return nil
	} else if err != nil {
		return err
	}
	a.mu.Lock()
	a.lastSync = time.Now()
	a.mu.Unlock()

	var parts []string
	if incoming != "" {
		parts = append(parts, incoming)
	}
	if pushed {
		switch {
		case len(saved) == 1:
			parts = append(parts, "Has publicado tu cambio en "+saved[0]+".")
		case len(saved) > 1 && len(saved) <= 4:
			parts = append(parts, fmt.Sprintf("Has publicado tus cambios en %d archivos: %s.", len(saved), joinSpanish(saved)))
		case len(saved) > 4:
			parts = append(parts, fmt.Sprintf("Has publicado tus cambios en %d archivos.", len(saved)))
		default:
			parts = append(parts, "Has publicado los cambios que tenías guardados.")
		}
	}
	if len(parts) == 0 {
		if quiet {
			return nil
		}
		parts = append(parts, "Todo al día: tienes la última versión publicada y no tenías cambios tuyos por publicar.")
	}
	a.setMessage("ok", strings.Join(parts, " "))
	return nil
}

const conflictText = "Tú y otra persona habéis cambiado la misma parte del mismo archivo. Elige qué versión quieres quedarte."

// resolve settles a conflict by keeping "mine" or "theirs" for the clashing parts.
// The version that is thrown away is copied to a backup folder first.
func (a *App) resolve(keepMine bool) error {
	dir, err := a.repo()
	if err != nil {
		return err
	}
	branch, err := currentBranch(dir)
	if err != nil {
		return err
	}
	if mergeInProgress(dir) {
		git(dir, "merge", "--abort")
	}
	if _, err := a.saveLocal(dir); err != nil {
		return err
	}
	if _, err := git(dir, "fetch", "origin"); err != nil {
		return err
	}
	a.mu.Lock()
	files := append([]string(nil), a.conflictFiles...)
	a.mu.Unlock()

	// Back up the version we are about to discard.
	discard := "origin/" + branch
	if !keepMine {
		discard = "HEAD"
	}
	backup := filepath.Join(filepath.Dir(dir), "Copias de seguridad "+filepath.Base(dir), time.Now().Format("2006-01-02 15-04-05"))
	for _, f := range files {
		if content, err := gitRaw(dir, "show", discard+":"+f); err == nil {
			dst := filepath.Join(backup, filepath.FromSlash(f))
			os.MkdirAll(filepath.Dir(dst), 0o755)
			os.WriteFile(dst, content, 0o644)
		}
	}

	strategy, side := "-Xtheirs", "--theirs"
	if keepMine {
		strategy, side = "-Xours", "--ours"
	}
	if _, err := git(dir, "merge", "--no-edit", strategy, "origin/"+branch); err != nil {
		// Some clashes (a file deleted on one side) need a hand.
		for _, f := range unmergedFiles(dir) {
			if _, err := git(dir, "checkout", side, "--", f); err == nil {
				git(dir, "add", "--", f)
			} else {
				git(dir, "rm", "--quiet", "--", f)
			}
		}
		if _, err := git(dir, "commit", "--no-edit"); err != nil {
			git(dir, "merge", "--abort")
			return err
		}
	}
	a.mu.Lock()
	a.conflictFiles = nil
	a.mu.Unlock()
	if _, err := a.sendChanges(dir, branch); err != nil {
		return err
	}
	who := "la versión publicada por la otra persona"
	if keepMine {
		who = "tu versión"
	}
	a.setMessage("ok", "Listo: te has quedado con "+who+" y todo está actualizado. La otra versión está guardada en la carpeta \""+filepath.Base(filepath.Dir(backup))+"\", junto a tu proyecto.")
	return nil
}

// autoLoop runs in the background and keeps the folder in sync when auto mode is on.
func (a *App) autoLoop() {
	t := time.NewTicker(autoCheckEvery)
	defer t.Stop()
	for range t.C {
		cfg := a.config()
		if !cfg.AutoSync || a.inConflict() || !isRepo(cfg.RepoPath) {
			continue
		}
		files, err := changedFiles(cfg.RepoPath)
		if err != nil {
			continue
		}
		a.mu.Lock()
		sinceFetch := time.Since(a.lastFetch)
		a.mu.Unlock()
		switch {
		case len(files) > 0 && time.Since(newestChange(cfg.RepoPath, files)) >= autoQuietTime:
			a.run("Actualizando automáticamente…", func() error { return a.sync(true) })
		case len(files) == 0 && sinceFetch >= autoPullEvery:
			a.run("", func() error { return a.sync(true) })
		}
	}
}

// State is what the window shows.
type State struct {
	RepoPath      string       `json:"repoPath"`
	RepoOK        bool         `json:"repoOk"`
	GitOK         bool         `json:"gitOk"`
	Name          string       `json:"name"`
	AutoSync      bool         `json:"autoSync"`
	StartWithPC   bool         `json:"startWithPc"`
	CanAutostart  bool         `json:"canAutostart"`
	Branch        string       `json:"branch"`
	Busy          string       `json:"busy"`
	Message       string       `json:"message"`
	MessageKind   string       `json:"messageKind"`
	ConflictFiles []string     `json:"conflictFiles"`
	Pending       int          `json:"pending"`
	LastSync      string       `json:"lastSync"`
	Activity      []activity   `json:"activity"`
	Version       int          `json:"version"`
	Commits       []commitInfo `json:"commits"`
}

func (a *App) state() State {
	a.mu.Lock()
	s := State{
		RepoPath:      a.cfg.RepoPath,
		Name:          a.cfg.Name,
		AutoSync:      a.cfg.AutoSync,
		Busy:          a.busy,
		Message:       a.message,
		MessageKind:   a.messageKind,
		ConflictFiles: a.conflictFiles,
		Activity:      a.activity,
		GitOK:         gitBin != "",
		CanAutostart:  autostartSupported,
		Version:       appVersion,
	}
	if !a.lastSync.IsZero() {
		s.LastSync = a.lastSync.Format("15:04")
	}
	a.mu.Unlock()
	s.StartWithPC = autostartEnabled()
	if s.GitOK && isRepo(s.RepoPath) {
		s.RepoOK = true
		s.Branch, _ = currentBranch(s.RepoPath)
		if files, err := changedFiles(s.RepoPath); err == nil {
			s.Pending = len(files)
		}
		out, _ := git(s.RepoPath, "log", "-8", "--no-merges", "--format=%an\x1f%ar\x1f%s")
		for _, l := range strings.Split(out, "\n") {
			p := strings.Split(l, "\x1f")
			if len(p) == 3 {
				s.Commits = append(s.Commits, commitInfo{Author: p[0], When: spanishAgo(p[1]), Message: p[2]})
			}
		}
	}
	return s
}

// spanishAgo translates git's "3 hours ago" into Spanish.
func spanishAgo(s string) string {
	r := strings.NewReplacer(
		" seconds ago", " segundos", " second ago", " segundo",
		" minutes ago", " minutos", " minute ago", " minuto",
		" hours ago", " horas", " hour ago", " hora",
		" days ago", " días", " day ago", " día",
		" weeks ago", " semanas", " week ago", " semana",
		" months ago", " meses", " month ago", " mes",
		" years ago", " años", " year ago", " año",
		", ", " y ",
	)
	return "hace " + r.Replace(s)
}
