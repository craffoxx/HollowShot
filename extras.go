package main

import (
	"fmt"
	"math"
	"math/rand"
)

// ---- feel ----
// Game feel: hit-stop, slow motion, floating numbers, combo announcer,
// material sounds and a camera that looks ahead towards the mouse.

type floatText struct {
	x, y, t float64
	txt     string
	col     uint32
	big     bool
}

var comboCalls = []struct {
	at   float64
	text string
	col  uint32
}{
	{2, "KETTE!", cTeal},
	{3, "ZERSTÖRUNG!", cYellow},
	{4, "UNAUFHALTSAM!", cOrange},
	{5, "LEGENDÄR!", cPink},
	{6, "GÖTTLICH!", cWhite},
}

// hitStop freezes the action for a few frames (keeps the longest request)
func (g *Game) hitStop(d float64) {
	// many explosions in a row must not freeze the game again and again
	if g.ttime < g.hitstopNext {
		return
	}
	g.hitstopNext = g.ttime + 0.5
	g.hitstop = math.Max(g.hitstop, d)
}

// feelDt: returns the time step the simulation should use this frame
// (0 while frozen, slowed during slow motion)
func (g *Game) feelDt(dt float64) float64 {
	if g.hitstop > 0 {
		g.hitstop -= dt
		return 0
	}
	if g.slowmo > 0 {
		g.slowmo -= dt
		return dt * 0.3
	}
	return dt
}

func (g *Game) addFloat(x, y float64, txt string, col uint32, big bool) {
	if len(g.floats) > 40 {
		return
	}
	g.floats = append(g.floats, floatText{x + (g.rnd()-0.5)*0.8, y, 0, txt, col, big})
}

func (g *Game) updateFeel(dt float64) {
	keep := g.floats[:0]
	for _, f := range g.floats {
		f.t += dt
		f.y -= dt * 3
		if f.t < 0.9 {
			keep = append(keep, f)
		}
	}
	g.floats = keep
	// boss damage numbers are summed up and shown every 0.25 s
	g.bossDmgT -= dt
	if g.bossDmgT <= 0 && g.bossDmgAcc > 0 && g.boss != nil {
		g.addFloat(g.boss.x, g.boss.y-g.boss.r-1, fmtNum(g.bossDmgAcc), cYellow, g.bossDmgAcc > g.boss.max*0.03)
		g.bossDmgAcc, g.bossDmgT = 0, 0.25
	}
	// combo announcer
	if g.mult < g.comboCallAt-0.6 {
		g.comboCallAt = 0
	}
	for _, c := range comboCalls {
		if g.mult >= c.at && g.comboCallAt < c.at {
			g.comboCallAt = c.at
			g.bannerEv, g.bannerEvT = c.text, 1.2
			g.bannerCol = c.col
			playSoundV(sndPick, 0.6, 0.8+c.at*0.15)
		}
	}
}

func (g *Game) drawFloats() {
	for _, f := range g.floats {
		sx, sy := g.w2s(f.x, f.y)
		sc := 1
		if f.big {
			sc = 2
		}
		c := f.col
		if f.t > 0.6 && int(f.t*20)%2 == 0 {
			c = mix(c, cBlack, 0.5)
		}
		tw := textW(f.txt, sc)
		drawText(int(sx)-tw/2+1, int(sy)+1, f.txt, cBlack, sc)
		drawText(int(sx)-tw/2, int(sy), f.txt, c, sc)
	}
}

// breakSound: every material has its own sound when it breaks
func breakSound(m uint8) {
	p := 0.85 + rand.Float64()*0.3
	switch m {
	case CRYSTAL, ICE, ICICLE:
		playSoundV(sndGlass, 0.45, p)
	case DIRT, MOSS, SAND, MUSH, BLOOM, GAS:
		playSoundV(sndSoft, 0.5, p)
	case ORE, SHARD, CHESTCORE:
		playSoundV(sndCoin, 0.35, p*1.2)
	case HARD, MAGMA, OBSID, BONE, FOSSIL:
		playSoundV(sndBreak, 0.55, p*0.7)
	default:
		playSoundV(sndBreak, 0.5, p)
	}
}

// cameraTarget: the camera leads a little towards where you aim
func (g *Game) cameraTarget() (float64, float64) {
	mx, my := g.screenToWorld(in.mx, in.my)
	dx, dy := (mx-g.lx)*0.22, (my-g.ly)*0.22
	lim := 40 / g.zoom * 2
	return g.lx + clampf(dx, -lim, lim), g.ly + clampf(dy, -lim, lim)
}

// ---- hard ----
// Extra difficulty: dart traps in the rock, elite cave dwellers and the
// stacking depth curse of the endless mode.

type Trap struct {
	x, y   int
	dx, dy int
	t      float64
}

// placeTraps: from stage 6, rock cells next to open space become dart traps
func (g *Game) placeTraps() {
	g.traps = nil
	o := g.door.obj
	if g.floor < 4 || o == OBJ_BOSS || o == OBJ_ARENA || o == OBJ_TUTORIAL || o == OBJ_VAULT || o == OBJ_MERCH {
		return
	}
	w := g.w
	n := minI(1+g.floor/4, 7)
	for tries := 0; tries < 3000 && len(g.traps) < n; tries++ {
		x, y := 3+g.rndN(w.W-6), 3+g.rndN(w.H-6)
		m := w.mat[w.idx(x, y)]
		if m == EMPTY || m == BEDROCK || mats[m].special || math.Hypot(float64(x)-g.lx, float64(y)-g.ly) < 25 {
			continue
		}
		dirs := [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
		d := dirs[g.rndN(4)]
		// needs a corridor of at least 6 free cells in front
		ok := true
		for k := 1; k <= 6; k++ {
			if !w.in(x+d[0]*k, y+d[1]*k) || w.mat[w.idx(x+d[0]*k, y+d[1]*k)] != EMPTY {
				ok = false
				break
			}
		}
		if ok {
			g.traps = append(g.traps, Trap{x, y, d[0], d[1], g.rnd() * 2})
		}
	}
}

func (g *Game) updateTraps(dt float64) {
	w := g.w
	keep := g.traps[:0]
	for _, t := range g.traps {
		if w.mat[w.idx(t.x, t.y)] == EMPTY { // the rock around it was destroyed
			g.burst(float64(t.x)+0.5, float64(t.y)+0.5, 6, cGrey3, cRedL, 12, 0, 0.4, 2)
			continue
		}
		t.t += dt
		every := math.Max(1.4, 3.0-0.05*float64(g.floor))
		if t.t >= every && math.Hypot(float64(t.x)-g.lx, float64(t.y)-g.ly) < 30 {
			t.t = 0
			s := 14 + 0.3*float64(g.floor)
			g.projs = append(g.projs, Proj{x: float64(t.x) + 0.5 + float64(t.dx)*0.8, y: float64(t.y) + 0.5 + float64(t.dy)*0.8,
				vx: float64(t.dx) * s, vy: float64(t.dy) * s, life: 2.5, c1: 0xd0d0d0, c2: 0x806040, src: "Pfeilfalle"})
		}
		keep = append(keep, t)
	}
	g.traps = keep
}

func (g *Game) drawTraps() {
	z := g.zoom
	for _, t := range g.traps {
		if g.w.rev[g.w.idx(t.x, t.y)] == 0 {
			continue
		}
		sx, sy := g.w2s(float64(t.x)+0.5, float64(t.y)+0.5)
		r := math.Max(2, z*0.45)
		fillCircle(sx, sy, r+1, cBlack)
		fillCircle(sx, sy, r, 0x5a4a3a)
		// warning glow just before it fires
		every := math.Max(1.4, 3.0-0.05*float64(g.floor))
		c := uint32(0x902020)
		if t.t > every-0.5 && int(g.time*12)%2 == 0 {
			c = cRedL
		}
		fillCircle(sx+float64(t.dx)*r*0.6, sy+float64(t.dy)*r*0.6, math.Max(1, r*0.45), c)
	}
}

// elite chance for newly spawned cave dwellers
func (g *Game) eliteRoll() bool {
	if g.floor < 4 {
		return false
	}
	return g.rnd() < math.Min(0.4, 0.12+0.015*float64(g.floor))
}

// depthCurse: stacks every 10 stages beyond 20 in endless mode
func (g *Game) depthCurse() int {
	if !g.endless || g.floor <= 20 {
		return 0
	}
	return (g.floor - 11) / 10
}

func roman(n int) string {
	r := []string{"", "I", "II", "III", "IV", "V", "VI", "VII", "VIII", "IX", "X"}
	if n < len(r) {
		return r[n]
	}
	return fmt.Sprint(n)
}

// ---- demo ----
// Demo / trailer mode: after 30 seconds without input on the title screen a
// bot plays a run. Nothing is saved; any key or mouse movement ends it.
var (
	demoMode  bool
	userInput int // counts real key/mouse events (set by the window code)
)

type demoState struct {
	g      *Game
	bot    *simBot
	lastIn int
	t      float64
}

func (g *Game) startDemo() {
	demoMode = true
	d := newGame()
	d.set = &Settings{}
	*d.set = *g.set
	d.set.Keys = defaultKeys
	d.meta.TutDone = true
	d.daily = false
	demoSetup(d)
	g.demo = &demoState{g: d, bot: &simBot{}, lastIn: userInput}
	g.padOn = false
}

// demoSetup: the demo should look good, so it starts deeper in the cave
// with a strong loadout, often right before a boss
func demoSetup(d *Game) {
	for _, u := range metaUps {
		d.meta.Up[u.id] = u.max
	}
	d.newRun()
	for k := 0; k < 3; k++ {
		d.addBall(randomBallOf(RAR_EPIC+rand.Intn(2)), true)
	}
	for k := 0; k < 4; k++ {
		if c := d.artCards(1, RAR_RARE); len(c) > 0 && c[0].art != nil {
			d.gainArtifact(c[0].art)
		}
	}
	d.recalc()
	d.hearts = d.maxHearts
	if rand.Float64() < 0.5 {
		d.floor = []int{4, 9, 14}[rand.Intn(3)] // next door is a boss
	} else {
		d.floor = 5 + rand.Intn(10)
	}
	d.offerDoors()
}

func (g *Game) stopDemo() {
	g.demo = nil
	demoMode = false
	in.keys = [256]bool{}
	in.l, in.r = false, false
	g.idleT = 0
	g.lockInput()
}

// demoTick: returns true while the demo runs (instead of the normal update)
func (g *Game) demoTick(dt float64) bool {
	if g.demo == nil {
		if g.st == ST_TITLE && upd.state != 1 && upd.state != 2 && !g.notesOpen && !g.changelogPending() {
			if userInput != g.idleIn {
				g.idleIn, g.idleT = userInput, 0
			}
			g.idleT += dt
			if g.idleT > 30 {
				g.startDemo()
			}
		} else {
			g.idleT = 0
		}
		return false
	}
	ds := g.demo
	if userInput != ds.lastIn || g.padOn {
		g.stopDemo()
		return true
	}
	d := ds.g
	ds.t += dt
	switch d.st {
	case ST_DOORS:
		d.pickDoor(g.rndN(len(d.doors)))
		ds.bot = &simBot{}
	case ST_REWARD:
		if d.skippable() && g.rnd() < 0.2 {
			d.skipCards()
		} else {
			d.pickCard(g.rndN(len(d.cards)))
		}
	case ST_SWAP:
		d.doSwap(-1)
	case ST_MERCHANT:
		d.st = ST_DOORS
		if a := d.shopAfter; a != nil {
			d.shopAfter = nil
			a()
		}
	case ST_PLAY:
		ds.bot.step(d, dt)
		d.update(dt)
	default:
		// run over: start a fresh one
		demoSetup(d)
	}
	return true
}

func (g *Game) renderDemo() {
	d := g.demo.g
	if d.st == ST_PLAY && d.w != nil {
		d.renderPlay()
	} else {
		g.crtBackdrop()
	}
	t := "HOLLOWSHOT DEMO  ·  Taste drücken zum Spielen"
	w := textW(t, 1) + 20
	blendRect(fbW/2-w/2, fbH-74, w, 16, cBlack, 0.7)
	c := uint32(cYellow)
	if int(g.ttime*1.5)%2 == 0 {
		c = cWhite
	}
	drawTextC(fbW/2, fbH-69, t, c, 1)
}

// ---- pad ----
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
		if padPrev.ok && g.padOn {
			// controller unplugged: release everything it was holding
			for _, a := range []int{ACT_UP, ACT_DOWN, ACT_LEFT, ACT_RIGHT, ACT_DASH} {
				in.keys[g.set.Keys[a]&0xff] = false
			}
			in.l, in.r = false, false
			g.padOn = false
		}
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
		if tap(PB_X) {
			in.press[0x58] = true // skip a reward
		}
		if tap(PB_Y) {
			in.press[0x52] = true // run again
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

// keyHint: keyboard or controller wording for a hint
func (g *Game) keyHint(kb, pad string) string {
	if g.padOn {
		return pad
	}
	return kb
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
