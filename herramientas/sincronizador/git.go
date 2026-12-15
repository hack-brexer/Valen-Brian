package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

// gitBin is the path to the git executable we found on this computer.
var gitBin string

// findGit looks for git on the PATH and in the usual Windows install folders,
// including the copy that GitHub Desktop ships with.
func findGit() string {
	if p, err := exec.LookPath("git"); err == nil {
		return p
	}
	var candidates []string
	for _, env := range []string{"ProgramFiles", "ProgramW6432", "ProgramFiles(x86)"} {
		if v := os.Getenv(env); v != "" {
			candidates = append(candidates, filepath.Join(v, "Git", "cmd", "git.exe"))
		}
	}
	if la := os.Getenv("LOCALAPPDATA"); la != "" {
		candidates = append(candidates, filepath.Join(la, "Programs", "Git", "cmd", "git.exe"))
		matches, _ := filepath.Glob(filepath.Join(la, "GitHubDesktop", "app-*", "resources", "app", "git", "cmd", "git.exe"))
		sort.Sort(sort.Reverse(sort.StringSlice(matches)))
		candidates = append(candidates, matches...)
	}
	for _, c := range candidates {
		if st, err := os.Stat(c); err == nil && !st.IsDir() {
			return c
		}
	}
	return ""
}

// gitError keeps git's own output so we can turn it into a friendly message.
type gitError struct {
	args   []string
	output string
	err    error
}

func (e *gitError) Error() string {
	return fmt.Sprintf("git %s: %v: %s", strings.Join(e.args, " "), e.err, e.output)
}

// git runs a git command inside dir and returns its trimmed output.
func git(dir string, args ...string) (string, error) {
	if gitBin == "" {
		return "", errNoGit
	}
	full := append([]string{"-c", "core.quotepath=false", "-c", "color.ui=false"}, args...)
	cmd := exec.Command(gitBin, full...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(),
		"GIT_TERMINAL_PROMPT=0",
		"LC_ALL=C",
		"LANG=C",
		"GIT_MERGE_AUTOEDIT=no",
	)
	hideWindow(cmd)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	err := cmd.Run()
	text := strings.TrimRight(out.String(), "\r\n ")
	if err != nil {
		return text, &gitError{args: args, output: text, err: err}
	}
	return text, nil
}

var errNoGit = errors.New("git no encontrado")

// isRepo tells whether dir is the top folder of a git repository.
func isRepo(dir string) bool {
	if dir == "" {
		return false
	}
	if _, err := os.Stat(filepath.Join(dir, ".git")); err != nil {
		return false
	}
	_, err := git(dir, "rev-parse", "--git-dir")
	return err == nil
}

func currentBranch(dir string) (string, error) {
	b, err := git(dir, "rev-parse", "--abbrev-ref", "HEAD")
	if err != nil {
		return "", err
	}
	if b == "HEAD" {
		return "", errors.New("detached")
	}
	return b, nil
}

// changedFiles lists files that differ from the last saved version.
func changedFiles(dir string) ([]string, error) {
	out, err := git(dir, "status", "--porcelain", "--untracked-files=all")
	if err != nil {
		return nil, err
	}
	var files []string
	for _, line := range strings.Split(out, "\n") {
		if len(line) < 4 {
			continue
		}
		name := strings.TrimSpace(line[3:])
		if i := strings.Index(name, " -> "); i >= 0 {
			name = name[i+4:]
		}
		files = append(files, strings.Trim(name, `"`))
	}
	return files, nil
}

// newestChange returns the most recent modification time among the files.
func newestChange(dir string, files []string) time.Time {
	var newest time.Time
	for _, f := range files {
		if st, err := os.Stat(filepath.Join(dir, f)); err == nil && st.ModTime().After(newest) {
			newest = st.ModTime()
		}
	}
	return newest
}

// aheadBehind compares the local branch with the copy on GitHub.
func aheadBehind(dir, branch string) (ahead, behind int, remoteExists bool, err error) {
	if _, err := git(dir, "rev-parse", "--verify", "--quiet", "refs/remotes/origin/"+branch); err != nil {
		return 0, 0, false, nil
	}
	out, err := git(dir, "rev-list", "--left-right", "--count", "HEAD...origin/"+branch)
	if err != nil {
		return 0, 0, true, err
	}
	parts := strings.Fields(out)
	if len(parts) != 2 {
		return 0, 0, true, fmt.Errorf("salida inesperada: %q", out)
	}
	ahead, _ = strconv.Atoi(parts[0])
	behind, _ = strconv.Atoi(parts[1])
	return ahead, behind, true, nil
}

func unmergedFiles(dir string) []string {
	out, _ := git(dir, "diff", "--name-only", "--diff-filter=U")
	var files []string
	for _, l := range strings.Split(out, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			files = append(files, l)
		}
	}
	return files
}

func mergeInProgress(dir string) bool {
	_, err := git(dir, "rev-parse", "--verify", "--quiet", "MERGE_HEAD")
	return err == nil
}

// friendlyError turns a git failure into a sentence a non-technical person understands.
func friendlyError(err error) string {
	if err == nil {
		return ""
	}
	if errors.Is(err, errNoGit) {
		return "No encuentro Git en este ordenador. Instala \"Git para Windows\" (mira las instrucciones) y vuelve a abrir el programa."
	}
	var ge *gitError
	text := err.Error()
	if errors.As(err, &ge) {
		text = ge.output
	}
	low := strings.ToLower(text)
	switch {
	case strings.Contains(low, "could not resolve host"),
		strings.Contains(low, "unable to access"),
		strings.Contains(low, "failed to connect"),
		strings.Contains(low, "timed out"):
		return "No hay conexión con GitHub. Comprueba que tienes internet y vuelve a intentarlo."
	case strings.Contains(low, "authentication failed"),
		strings.Contains(low, "could not read username"),
		strings.Contains(low, "terminal prompts disabled"),
		strings.Contains(low, "permission denied"),
		strings.Contains(low, "403"):
		return "GitHub no te ha dejado entrar. Instala \"Git para Windows\" (mira las instrucciones); la primera vez que subas algo te pedirá iniciar sesión en GitHub."
	case strings.Contains(low, "index.lock"):
		return "Otro programa (quizá GitHub Desktop) está usando la carpeta ahora mismo. Espera unos segundos y vuelve a intentarlo."
	case strings.Contains(low, "not a git repository"):
		return "La carpeta elegida no es la del proyecto. Pulsa \"Cambiar carpeta\" y elige la carpeta Valen-Brian."
	}
	first := strings.SplitN(strings.TrimSpace(text), "\n", 2)[0]
	return "Algo ha fallado: " + first
}

// gitRaw runs git and returns stdout untouched (used to read file contents).
func gitRaw(dir string, args ...string) ([]byte, error) {
	if gitBin == "" {
		return nil, errNoGit
	}
	cmd := exec.Command(gitBin, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
	hideWindow(cmd)
	return cmd.Output()
}
