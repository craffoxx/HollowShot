package main

import "math"

// Controller support (XInput): sticks and buttons are turned into the
// same key and mouse input the game already understands.
type padState struct {
	ok             bool
	btn            uint16
	lt, rt         uint8
	lx, ly, rx, ry float64
}

const (
	PB_UP = 1 << iota
	PB_DOWN
	PB_LEFT
	PB_RIGHT
	PB_START
	PB_BACK
	PB_LS
	PB_RS
	PB_LB
	PB_RB
	_
	_
	PB_A
	PB_B
	PB_X
	PB_Y
)

var pad, padPrev padState

func dz(v float64) float64 {
	if math.Abs(v) < 0.22 {
		return 0
	}
	return v
}

func (g *Game) padUpdate(dt float64) {
	padPrev = pad
	pad = padRead()
	if !pad.ok {
		return
	}
	// real mouse movement switches back to mouse mode
	if g.padOn && (in.mx != g.padMx || in.my != g.padMy) {
		g.padOn = false
	}
	b, pb := pad.btn, padPrev.btn
	trig := pad.rt > 60 || pad.lt > 60
	if b != 0 || dz(pad.lx) != 0 || dz(pad.ly) != 0 || dz(pad.rx) != 0 || dz(pad.ry) != 0 || trig {
		g.padOn = true
	}
	if !g.padOn {
		return
	}
	on := func(bit uint16) bool { return b&bit != 0 }
	tap := func(bit uint16) bool { return b&bit != 0 && pb&bit == 0 }
	key := func(a int) int { return int(g.set.Keys[a] & 0xff) }
	hold := func(k int, now, was bool) {
		if now {
			in.keys[k] = true
			if !was {
				in.press[k] = true
			}
		} else if was {
			in.keys[k] = false
		}
	}
	lx, ly := dz(pad.lx), dz(pad.ly)
	plx, ply := dz(padPrev.lx), dz(padPrev.ly)
	if g.st == ST_PLAY {
		hold(key(ACT_UP), ly < -0.3 || on(PB_UP), ply < -0.3 || pb&PB_UP != 0)
		hold(key(ACT_DOWN), ly > 0.3 || on(PB_DOWN), ply > 0.3 || pb&PB_DOWN != 0)
		hold(key(ACT_LEFT), lx < -0.3 || on(PB_LEFT), plx < -0.3 || pb&PB_LEFT != 0)
		hold(key(ACT_RIGHT), lx > 0.3 || on(PB_RIGHT), plx > 0.3 || pb&PB_RIGHT != 0)
		hold(key(ACT_DASH), on(PB_B) || pad.lt > 60, pb&PB_B != 0 || padPrev.lt > 60)
		if tap(PB_LB) {
			in.press[key(ACT_PREV)] = true
		}
		if tap(PB_RB) {
			in.press[key(ACT_NEXT)] = true
		}
		if tap(PB_Y) {
			in.press[key(ACT_INV)] = true
		}
		if tap(PB_START) {
			in.press[key(ACT_PAUSE)] = true
		}
		// right stick aims around the player, the last direction is kept
		if rx, ry := dz(pad.rx), dz(pad.ry); rx != 0 || ry != 0 {
			g.padAim = math.Atan2(ry, rx)
		}
		sx, sy := g.w2s(g.lx, g.ly)
		in.mx = int(sx + math.Cos(g.padAim)*80)
		in.my = int(sy + math.Sin(g.padAim)*80)
		shoot, was := pad.rt > 60 || on(PB_A), padPrev.rt > 60 || pb&PB_A != 0
		if g.set.SwapMouse {
			in.r, in.rPress = shoot, shoot && !was
		} else {
			in.l, in.lPress = shoot, shoot && !was
		}
	} else {
		// menus: left stick / d-pad move a cursor, A clicks, B goes back
		for _, a := range []int{ACT_UP, ACT_DOWN, ACT_LEFT, ACT_RIGHT, ACT_DASH} {
			in.keys[key(a)] = false
		}
		sp := 300 * dt
		dx, dy := lx*sp, ly*sp
		if on(PB_LEFT) {
			dx = -sp * 0.7
		}
		if on(PB_RIGHT) {
			dx = sp * 0.7
		}
		if on(PB_UP) {
			dy = -sp * 0.7
		}
		if on(PB_DOWN) {
			dy = sp * 0.7
		}
		g.padFx += dx
		g.padFy += dy
		in.mx = clampi(int(g.padFx), 0, fbW-1)
		in.my = clampi(int(g.padFy), 0, fbH-1)
		g.padFx = math.Max(0, math.Min(float64(fbW-1), g.padFx))
		g.padFy = math.Max(0, math.Min(float64(fbH-1), g.padFy))
		if dx == 0 && dy == 0 {
			g.padFx, g.padFy = float64(in.mx), float64(in.my)
		}
		in.l, in.lPress = on(PB_A), tap(PB_A)
		if tap(PB_B) {
			in.press[0x1B] = true
		}
		if tap(PB_START) {
			in.press[0x0D] = true
		}
		if ry := dz(pad.ry); ry != 0 {
			g.padWheel += -ry * dt * 8
			if math.Abs(g.padWheel) >= 1 {
				in.wheel += int(g.padWheel)
				g.padWheel -= float64(int(g.padWheel))
			}
		}
	}
	g.padMx, g.padMy = in.mx, in.my
}

// drawPadCursor: software cursor while the controller drives the menus
func (g *Game) drawPadCursor() {
	if !g.padOn || g.st == ST_PLAY {
		return
	}
	x, y := in.mx, in.my
	for i := 0; i < 9; i++ {
		fillRect(x, y+i, i/2+1, 1, cWhite)
		fillRect(x+i/2+1, y+i, 1, 1, cBlack)
	}
	fillRect(x, y+9, 5, 1, cBlack)
}
