//go:build !windows

package main

import (
	"errors"
	"os/exec"
	"runtime"
)

// These versions exist so the program can be tested on Linux and macOS.

func hideWindow(cmd *exec.Cmd) {}

func openInBrowser(target string) {
	if runtime.GOOS == "darwin" {
		exec.Command("open", target).Start()
		return
	}
	exec.Command("xdg-open", target).Start()
}

func openFolder(dir string) { openInBrowser(dir) }

func pickFolder() (string, error) { return "", errors.New("not supported") }

const autostartSupported = false

func autostartEnabled() bool { return false }

func setAutostart(on bool) error { return errors.New("not supported") }
