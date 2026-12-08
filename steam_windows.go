//go:build windows

package main

import (
	"os"
	"path/filepath"
	"syscall"
	"unsafe"
)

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
