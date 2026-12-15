//go:build windows

package main

import (
	"os"
	"os/exec"
	"strings"
	"sync"
	"syscall"
)

const createNoWindow = 0x08000000

// hideWindow stops a black console window from flashing for every git command.
func hideWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow}
}

func openInBrowser(target string) {
	cmd := exec.Command("rundll32", "url.dll,FileProtocolHandler", target)
	cmd.Start()
}

func openFolder(dir string) {
	exec.Command("explorer", dir).Start()
}

// pickFolder shows the normal Windows "choose a folder" dialog.
func pickFolder() (string, error) {
	script := `Add-Type -AssemblyName System.Windows.Forms;` +
		`[Console]::OutputEncoding=[Text.Encoding]::UTF8;` +
		`$o=New-Object System.Windows.Forms.Form -Property @{TopMost=$true};` +
		`$f=New-Object System.Windows.Forms.FolderBrowserDialog;` +
		`$f.Description='Elige la carpeta del proyecto Valen-Brian';` +
		`if($f.ShowDialog($o) -eq 'OK'){$f.SelectedPath}`
	cmd := exec.Command("powershell", "-NoProfile", "-STA", "-ExecutionPolicy", "Bypass", "-Command", script)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	out, err := cmd.Output()
	return strings.TrimSpace(string(out)), err
}

const runKey = `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`
const runValue = "SincronizadorValenBrian"

const autostartSupported = true

var (
	autostartOnce  sync.Once
	autostartMu    sync.Mutex
	autostartState bool
)

func autostartEnabled() bool {
	autostartOnce.Do(func() {
		cmd := exec.Command("reg", "query", runKey, "/v", runValue)
		hideWindow(cmd)
		on := cmd.Run() == nil
		autostartMu.Lock()
		autostartState = on
		autostartMu.Unlock()
	})
	autostartMu.Lock()
	defer autostartMu.Unlock()
	return autostartState
}

// setAutostart makes the program start (hidden, in the background) when Windows starts.
func setAutostart(on bool) error {
	autostartEnabled()
	var cmd *exec.Cmd
	if on {
		exe, err := os.Executable()
		if err != nil {
			return err
		}
		cmd = exec.Command("reg", "add", runKey, "/v", runValue, "/t", "REG_SZ", "/d", `"`+exe+`" --segundo-plano`, "/f")
	} else {
		cmd = exec.Command("reg", "delete", runKey, "/v", runValue, "/f")
	}
	hideWindow(cmd)
	if err := cmd.Run(); err != nil {
		return err
	}
	autostartMu.Lock()
	autostartState = on
	autostartMu.Unlock()
	return nil
}
