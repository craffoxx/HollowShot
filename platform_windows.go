//go:build windows

package main

import (
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"
	"unsafe"
)

// ---- pad_windows ----
var xinput = func() *syscall.LazyProc {
	for _, n := range []string{"xinput1_4.dll", "xinput1_3.dll", "xinput9_1_0.dll"} {
		d := syscall.NewLazyDLL(n)
		if d.Load() == nil {
			return d.NewProc("XInputGetState")
		}
	}
	return nil
}()

type xinputState struct {
	packet uint32
	btn    uint16
	lt, rt uint8
	lx, ly int16
	rx, ry int16
}

var padSlot = -1

// padRead polls the first connected XInput controller
func padRead() padState {
	if xinput == nil {
		return padState{}
	}
	var s xinputState
	try := func(i int) bool {
		r, _, _ := xinput.Call(uintptr(i), uintptr(unsafe.Pointer(&s)))
		return r == 0
	}
	if padSlot < 0 || !try(padSlot) {
		padSlot = -1
		for i := 0; i < 4; i++ {
			if try(i) {
				padSlot = i
				break
			}
		}
		if padSlot < 0 {
			return padState{}
		}
	}
	return padState{ok: true, btn: s.btn, lt: s.lt, rt: s.rt,
		lx: float64(s.lx) / 32768, ly: -float64(s.ly) / 32768, rx: float64(s.rx) / 32768, ry: -float64(s.ry) / 32768}
}

// ---- steam_windows ----
// Optional Steam support: only active when steam_api64.dll lies next to the
// exe (and the game was started through Steam or with a steam_appid.txt).
// Achievement ids are the same as in achieve.go.
var steam struct {
	ok            bool
	stats         uintptr
	setAch, store *syscall.LazyProc
	runCB         *syscall.LazyProc
	pendingStore  bool
}

func steamInit() {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	path := filepath.Join(filepath.Dir(exe), "steam_api64.dll")
	if _, err := os.Stat(path); err != nil {
		return
	}
	dll := syscall.NewLazyDLL(path)
	if dll.Load() != nil {
		return
	}
	init := dll.NewProc("SteamAPI_Init")
	if init.Find() != nil {
		return
	}
	if r, _, _ := init.Call(); r&0xff == 0 {
		return
	}
	for _, n := range []string{"SteamAPI_SteamUserStats_v013", "SteamAPI_SteamUserStats_v012", "SteamAPI_SteamUserStats_v011"} {
		p := dll.NewProc(n)
		if p.Find() == nil {
			steam.stats, _, _ = p.Call()
			break
		}
	}
	steam.setAch = dll.NewProc("SteamAPI_ISteamUserStats_SetAchievement")
	steam.store = dll.NewProc("SteamAPI_ISteamUserStats_StoreStats")
	steam.runCB = dll.NewProc("SteamAPI_RunCallbacks")
	steam.ok = steam.stats != 0 && steam.setAch.Find() == nil && steam.store.Find() == nil
}

func steamUnlock(id string) {
	if !steam.ok {
		return
	}
	b := append([]byte("ACH_"+id), 0)
	steam.setAch.Call(steam.stats, uintptr(unsafe.Pointer(&b[0])))
	steam.pendingStore = true
}

func steamTick() {
	if !steam.ok {
		return
	}
	if steam.runCB.Find() == nil {
		steam.runCB.Call()
	}
	if steam.pendingStore {
		steam.pendingStore = false
		steam.store.Call(steam.stats)
	}
}

// ---- updater_windows ----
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
		"copy /y \"" + filepath.Base(exe) + "\" \"Hollowshot_backup.exe\" >nul 2>&1\r\n" + // old version kept for a rollback
		"set n=0\r\n" +
		":wait\r\n" +
		"timeout /t 1 /nobreak >nul\r\n" +
		"set /a n+=1\r\n" +
		// after 30 s give up and start the old version instead of nothing
		"if %n% gtr 30 goto run\r\n" +
		"move /y \"" + upd.tmp + "\" \"" + filepath.Base(exe) + "\" >nul 2>&1 || goto wait\r\n" +
		":run\r\n" +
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
