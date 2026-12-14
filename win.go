//go:build windows

package main

import (
	"os"
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	winmm    = syscall.NewLazyDLL("winmm.dll")

	pRegisterClassExW   = user32.NewProc("RegisterClassExW")
	pCreateWindowExW    = user32.NewProc("CreateWindowExW")
	pDefWindowProcW     = user32.NewProc("DefWindowProcW")
	pPeekMessageW       = user32.NewProc("PeekMessageW")
	pTranslateMessage   = user32.NewProc("TranslateMessage")
	pDispatchMessageW   = user32.NewProc("DispatchMessageW")
	pGetDC              = user32.NewProc("GetDC")
	pReleaseDC          = user32.NewProc("ReleaseDC")
	pLoadCursorW        = user32.NewProc("LoadCursorW")
	pLoadIconW          = user32.NewProc("LoadIconW")
	pPostQuitMessage    = user32.NewProc("PostQuitMessage")
	pSetCapture         = user32.NewProc("SetCapture")
	pReleaseCapture     = user32.NewProc("ReleaseCapture")
	pSetProcessDPIAware = user32.NewProc("SetProcessDPIAware")
	pGetSystemMetrics   = user32.NewProc("GetSystemMetrics")
	pSetWindowLongPtrW  = user32.NewProc("SetWindowLongPtrW")
	pSetWindowPos       = user32.NewProc("SetWindowPos")
	pGetWindowRect      = user32.NewProc("GetWindowRect")
	pAdjustWindowRect   = user32.NewProc("AdjustWindowRect")
	pDestroyWindow      = user32.NewProc("DestroyWindow")
	pStretchDIBits      = gdi32.NewProc("StretchDIBits")
	pPatBlt             = gdi32.NewProc("PatBlt")
	pGetModuleHandleW   = kernel32.NewProc("GetModuleHandleW")
	pTimeBeginPeriod    = winmm.NewProc("timeBeginPeriod")
	pWaveOutOpen        = winmm.NewProc("waveOutOpen")
	pWaveOutPrepare     = winmm.NewProc("waveOutPrepareHeader")
	pWaveOutWrite       = winmm.NewProc("waveOutWrite")
)

type wndClassEx struct {
	cbSize        uint32
	style         uint32
	lpfnWndProc   uintptr
	cbClsExtra    int32
	cbWndExtra    int32
	hInstance     uintptr
	hIcon         uintptr
	hCursor       uintptr
	hbrBackground uintptr
	lpszMenuName  *uint16
	lpszClassName *uint16
	hIconSm       uintptr
}
type point struct{ X, Y int32 }
type winMsg struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      point
	Priv    uint32
}
type rect struct{ L, T, R, B int32 }
type bmiHeader struct {
	Size         uint32
	Width        int32
	Height       int32
	Planes       uint16
	BitCount     uint16
	Compression  uint32
	SizeImage    uint32
	XPels, YPels int32
	ClrUsed      uint32
	ClrImportant uint32
}
type bmInfo struct {
	H      bmiHeader
	Colors [3]uint32
}

const (
	wsOverlapped = 0x00CF0000
	wsPopup      = 0x80000000
	wsVisible    = 0x10000000
)

var (
	hwnd       uintptr
	bmi        bmInfo
	scale      = 2
	clientW    = 1280
	clientH    = 760
	quitReq    bool
	fullscreen bool
	savedRect  rect
)

func onResize(cw, ch int) {
	if cw <= 0 || ch <= 0 {
		return
	}
	clientW, clientH = cw, ch
	s := cw / 600
	if ch/340 < s {
		s = ch / 340
	}
	if s < 1 {
		s = 1
	}
	scale = s
	resizeFB(cw/s, ch/s)
	bmi.H = bmiHeader{Size: 40, Width: int32(fbW), Height: -int32(fbH), Planes: 1, BitCount: 32}
}

func setMouse(lp uintptr) {
	x := int(int16(lp & 0xffff))
	y := int(int16((lp >> 16) & 0xffff))
	in.mx = x / scale
	in.my = y / scale
	realMx, realMy = x, y
}

var realMx, realMy int

func wndProc(h, msg, wp, lp uintptr) uintptr {
	switch msg {
	case 0x0002: // WM_DESTROY
		quitReq = true
		pPostQuitMessage.Call(0)
		return 0
	case 0x0005: // WM_SIZE
		onResize(int(lp&0xffff), int((lp>>16)&0xffff))
		return 0
	case 0x0014: // WM_ERASEBKGND
		return 1
	case 0x0200:
		ox, oy := realMx, realMy
		setMouse(lp)
		if realMx != ox || realMy != oy {
			userInput++
		}
	case 0x0201:
		userInput++
		setMouse(lp)
		in.l, in.lPress = true, true
		pSetCapture.Call(h)
	case 0x0202:
		in.l = false
		if !in.m && !in.r {
			pReleaseCapture.Call()
		}
	case 0x0204:
		userInput++
		setMouse(lp)
		in.r, in.rPress = true, true
		pSetCapture.Call(h) // the slingshot is released even outside the window
	case 0x0205:
		in.r = false
		if !in.l && !in.m {
			pReleaseCapture.Call()
		}
	case 0x0207:
		setMouse(lp)
		in.m, in.mPress = true, true
		pSetCapture.Call(h)
	case 0x0208:
		in.m = false
		if !in.l && !in.r {
			pReleaseCapture.Call()
		}
	case 0x020A:
		d := int(int16(uint16(wp >> 16)))
		if d > 0 {
			in.wheel++
		} else if d < 0 {
			in.wheel--
		}
		return 0
	case 0x0100, 0x0104:
		userInput++
		k := wp & 0xff
		if msg == 0x0104 && k == 0x0D { // Alt+Enter: only fullscreen, no Enter action
			toggleFullscreen()
			return 0
		}
		if !in.keys[k] {
			in.press[k] = true
		}
		in.keys[k] = true
	case 0x0101, 0x0105:
		in.keys[wp&0xff] = false
	case 0x0102: // WM_CHAR: text input
		if r := rune(wp); r >= 32 && r != 127 {
			in.chars = append(in.chars, r)
		}
	case 0x0008: // WM_KILLFOCUS
		in.keys = [256]bool{}
		in.l, in.r, in.m = false, false, false
	case 0x0215: // WM_CAPTURECHANGED: another window took the mouse
		in.l, in.r, in.m = false, false, false
	}
	r, _, _ := pDefWindowProcW.Call(h, msg, wp, lp)
	return r
}

func toggleFullscreen() {
	if !fullscreen {
		pGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&savedRect)))
		sw, _, _ := pGetSystemMetrics.Call(0)
		sh, _, _ := pGetSystemMetrics.Call(1)
		pSetWindowLongPtrW.Call(hwnd, uintptr(^uintptr(15)), uintptr(wsPopup|wsVisible)) // GWL_STYLE = -16
		pSetWindowPos.Call(hwnd, 0, 0, 0, sw, sh, 0x0020|0x0200)
		fullscreen = true
	} else {
		pSetWindowLongPtrW.Call(hwnd, uintptr(^uintptr(15)), uintptr(wsOverlapped|wsVisible))
		r := savedRect
		pSetWindowPos.Call(hwnd, 0, uintptr(int(r.L)), uintptr(int(r.T)), uintptr(int(r.R-r.L)), uintptr(int(r.B-r.T)), 0x0020|0x0200)
		fullscreen = false
	}
}

func present() {
	if len(fb) == 0 {
		return
	}
	hdc, _, _ := pGetDC.Call(hwnd)
	dw, dh := fbW*scale, fbH*scale
	pStretchDIBits.Call(hdc, 0, 0, uintptr(dw), uintptr(dh), 0, 0, uintptr(fbW), uintptr(fbH),
		uintptr(unsafe.Pointer(&fb[0])), uintptr(unsafe.Pointer(&bmi)), 0, 0x00CC0020)
	if dw < clientW {
		pPatBlt.Call(hdc, uintptr(dw), 0, uintptr(clientW-dw), uintptr(clientH), 0x00000042)
	}
	if dh < clientH {
		pPatBlt.Call(hdc, 0, uintptr(dh), uintptr(clientW), uintptr(clientH-dh), 0x00000042)
	}
	pReleaseDC.Call(hwnd, hdc)
}

// ---------------- audio output (waveOut, polled double buffering) ----------------
type waveFormat struct {
	FormatTag      uint16
	Channels       uint16
	SamplesPerSec  uint32
	AvgBytesPerSec uint32
	BlockAlign     uint16
	BitsPerSample  uint16
	CbSize         uint16
}
type waveHdr struct {
	Data          uintptr
	BufferLength  uint32
	BytesRecorded uint32
	User          uintptr
	Flags         uint32
	Loops         uint32
	Next          uintptr
	Reserved      uintptr
}

const (
	nAudioBufs = 8
	audioBufN  = 512
)

var (
	hWaveOut  uintptr
	audioHdrs [nAudioBufs]*waveHdr
	audioBufs [nAudioBufs][]int16
	audioUsed [nAudioBufs]bool
)

func initAudio() {
	wf := waveFormat{FormatTag: 1, Channels: 1, SamplesPerSec: mixRate, AvgBytesPerSec: mixRate * 2, BlockAlign: 2, BitsPerSample: 16}
	r, _, _ := pWaveOutOpen.Call(uintptr(unsafe.Pointer(&hWaveOut)), 0xFFFFFFFF, uintptr(unsafe.Pointer(&wf)), 0, 0, 0)
	if r != 0 {
		return
	}
	for i := range audioHdrs {
		audioBufs[i] = make([]int16, audioBufN)
		audioHdrs[i] = &waveHdr{Data: uintptr(unsafe.Pointer(&audioBufs[i][0])), BufferLength: audioBufN * 2}
		pWaveOutPrepare.Call(hWaveOut, uintptr(unsafe.Pointer(audioHdrs[i])), unsafe.Sizeof(waveHdr{}))
	}
	audioOn = true
	pumpAudio()
}

// pumpAudio refills every buffer the device has finished playing
func pumpAudio() {
	if !audioOn {
		return
	}
	for i, h := range audioHdrs {
		if audioUsed[i] && h.Flags&1 == 0 { // WHDR_DONE not set yet
			continue
		}
		mixInto(audioBufs[i])
		h.Flags &^= 1
		pWaveOutWrite.Call(hWaveOut, uintptr(unsafe.Pointer(h)), unsafe.Sizeof(waveHdr{}))
		audioUsed[i] = true
	}
}

func quitGame() { pDestroyWindow.Call(hwnd) }

func main() {
	runtime.LockOSThread()
	pSetProcessDPIAware.Call()
	pTimeBeginPeriod.Call(1)
	updCheck()
	initSounds()
	loadCustomMusic()
	go prewarmMusic()
	steamInit()
	initAudio()
	hInst, _, _ := pGetModuleHandleW.Call(0)
	cls, _ := syscall.UTF16PtrFromString("HollowshotWnd")
	title, _ := syscall.UTF16PtrFromString("Hollowshot")
	cur, _, _ := pLoadCursorW.Call(0, 32515) // IDC_CROSS
	// program icon (resource id 1, embedded via rsrc_windows_amd64.syso)
	hinst, _, _ := pGetModuleHandleW.Call(0)
	ico, _, _ := pLoadIconW.Call(hinst, 1)
	if ico == 0 {
		ico, _, _ = pLoadIconW.Call(0, 32512)
	}
	wc := wndClassEx{style: 0x0003, lpfnWndProc: syscall.NewCallback(wndProc), hInstance: hInst,
		hCursor: cur, hIcon: ico, hIconSm: ico, lpszClassName: cls}
	wc.cbSize = uint32(unsafe.Sizeof(wc))
	pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
	r := rect{0, 0, 1280, 760}
	pAdjustWindowRect.Call(uintptr(unsafe.Pointer(&r)), wsOverlapped, 0)
	sw, _, _ := pGetSystemMetrics.Call(0)
	sh, _, _ := pGetSystemMetrics.Call(1)
	ww, wh := int(r.R-r.L), int(r.B-r.T)
	x, y := (int(sw)-ww)/2, (int(sh)-wh)/2
	if x < 0 {
		x = 0
	}
	if y < 0 {
		y = 0
	}
	g := newGame()
	hwnd, _, _ = pCreateWindowExW.Call(0, uintptr(unsafe.Pointer(cls)), uintptr(unsafe.Pointer(title)),
		wsOverlapped|wsVisible, uintptr(x), uintptr(y), uintptr(ww), uintptr(wh), 0, 0, hInst, 0)
	if len(fb) == 0 {
		onResize(1280, 760)
	}
	if g.set.Fullscreen {
		toggleFullscreen()
	}
	var m winMsg
	last := time.Now()
	next := last
	for !quitReq {
		for {
			ok, _, _ := pPeekMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0, 1)
			if ok == 0 {
				break
			}
			if m.Message == 0x0012 {
				quitReq = true
			}
			pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
			pDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
		}
		if quitReq {
			break
		}
		now := time.Now()
		dt := now.Sub(last).Seconds()
		last = now
		if dt > 0.05 {
			dt = 0.05
		}
		if in.press[0x7A] {
			toggleFullscreen()
			g.set.Fullscreen = fullscreen
		}
		blinkT += dt
		g.update(dt)
		steamTick()
		g.updateMusic()
		pumpAudio()
		g.render()
		in.endFrame()
		present()
		pumpAudio()
		// steady 60 fps: sleep until the next frame deadline instead of a
		// fixed 16 ms after each frame (avoids drift and uneven frames)
		next = next.Add(time.Second / 60)
		if d := time.Until(next); d > 0 {
			time.Sleep(d)
		} else if d < -50*time.Millisecond {
			next = time.Now()
		}
	}
	g.saveMeta()
	os.Exit(0)
}
