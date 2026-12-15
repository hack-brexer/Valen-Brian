package main

import (
	"encoding/json"
	"os"
	"os/user"
	"path/filepath"
	"strings"
)

// Config is remembered between runs.
type Config struct {
	RepoPath string `json:"repoPath"`
	Name     string `json:"name"`
	AutoSync bool   `json:"autoSync"`
}

func configPath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		dir = "."
	}
	return filepath.Join(dir, "ValenBrianSync", "config.json")
}

func loadConfig() Config {
	var cfg Config
	if b, err := os.ReadFile(configPath()); err == nil {
		json.Unmarshal(b, &cfg)
	}
	return cfg
}

func saveConfig(cfg Config) error {
	p := configPath()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	b, _ := json.MarshalIndent(cfg, "", "  ")
	return os.WriteFile(p, b, 0o644)
}

// guessName picks a name for the "Cambios de ..." messages.
func guessName() string {
	if gitBin != "" {
		if n, err := git(os.TempDir(), "config", "--global", "user.name"); err == nil && n != "" {
			return n
		}
	}
	if u, err := user.Current(); err == nil {
		n := u.Username
		if i := strings.LastIndex(n, `\`); i >= 0 {
			n = n[i+1:]
		}
		return n
	}
	return ""
}

// guessRepo looks for the project folder in the places GitHub Desktop and git usually put it.
func guessRepo() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	var docs []string
	for _, d := range []string{
		filepath.Join(home, "Documents"),
		filepath.Join(home, "Documentos"),
		filepath.Join(home, "OneDrive", "Documents"),
		filepath.Join(home, "OneDrive", "Documentos"),
	} {
		docs = append(docs, filepath.Join(d, "GitHub"), d)
	}
	docs = append(docs, home, filepath.Join(home, "Desktop"), filepath.Join(home, "source", "repos"))

	for _, base := range docs {
		entries, err := os.ReadDir(base)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if !e.IsDir() {
				continue
			}
			dir := filepath.Join(base, e.Name())
			if _, err := os.Stat(filepath.Join(dir, ".git")); err != nil {
				continue
			}
			lower := strings.ToLower(e.Name())
			if strings.Contains(lower, "valen-brian") || strings.Contains(lower, "valen_brian") {
				return dir
			}
			if url, err := git(dir, "remote", "get-url", "origin"); err == nil && strings.Contains(strings.ToLower(url), "valen-brian") {
				return dir
			}
		}
	}
	return ""
}
