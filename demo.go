package main

import "math/rand"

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
	d.newRun()
	g.demo = &demoState{g: d, bot: &simBot{}, lastIn: userInput}
	g.padOn = false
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
		d.pickDoor(rand.Intn(len(d.doors)))
		ds.bot = &simBot{}
	case ST_REWARD:
		if d.skippable() && rand.Float64() < 0.2 {
			d.skipCards()
		} else {
			d.pickCard(rand.Intn(len(d.cards)))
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
		d.newRun()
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
