package main

import (
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"
)

var httpDownload = &http.Client{Timeout: 5 * time.Minute}

// updApply writes a tiny batch file that waits until the game has closed,
// replaces the exe with the downloaded one and starts it again.
func updApply() {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	dir := filepath.Dir(exe)
	bat := filepath.Join(os.TempDir(), "hollowshot_update.bat")
	script := "@echo off\r\n" +
		"cd /d \"" + dir + "\"\r\n" +
		":wait\r\n" +
		"timeout /t 1 /nobreak >nul\r\n" +
		"move /y \"" + upd.tmp + "\" \"" + filepath.Base(exe) + "\" >nul 2>&1 || goto wait\r\n" +
		"start \"\" \"" + filepath.Base(exe) + "\"\r\n" +
		"del \"%~f0\"\r\n"
	if os.WriteFile(bat, []byte(script), 0644) != nil {
		return
	}
	cmd := exec.Command("cmd", "/C", bat)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000} // CREATE_NO_WINDOW
	if cmd.Start() == nil {
		quitGame()
	}
}
