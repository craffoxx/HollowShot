//go:build windows

package main

import (
	"syscall"
	"unsafe"
)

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
