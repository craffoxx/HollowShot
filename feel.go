package main

import (
	"math"
	"math/rand"
)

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
	g.floats = append(g.floats, floatText{x + (rand.Float64()-0.5)*0.8, y, 0, txt, col, big})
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
