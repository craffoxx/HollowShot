package main

import (
	"fmt"
	"math"
)

// Level variety (v1.23): new level types, living caves, level rules and
// levels made of several chambers.

// ---------------- living caves ----------------

const (
	DYN_NONE = iota
	DYN_WALLS
	DYN_WIND
	DYN_GRAV
	DYN_CAVEIN
	DYN_FLOOD
	NDYN
)

var dynInfo = [NDYN]struct {
	name, desc string
	col        uint32
}{
	{},
	{"Wandernde Wände", "Gesteinsbänder schieben sich hin und her", 0xb09a7a},
	{"Strömung", "Ein Luftstrom lenkt deine Kugeln ab", 0x9ad8e8},
	{"Schwerkraft-Wechsel", "Die Schwerkraft auf Kugeln dreht sich alle paar Sekunden", 0xb070f0},
	{"Einsturzgefahr", "Immer wieder fallen Brocken von der Decke", 0xc0a070},
	{"Steigendes Wasser", "Von unten läuft die Höhle voll Wasser", 0x4a9ae8},
}

// dynStart: called from levelModStart
func (g *Game) dynStart() {
	g.dynT, g.windA, g.gravDirB = 0, g.rnd()*6.283, 1
	g.floodY = float64(g.w.H - 2)
	if g.door.dyn > 0 {
		di := dynInfo[g.door.dyn]
		g.toast(di.name+": "+di.desc, di.col)
	}
}

func (g *Game) dynTick(dt float64) {
	w := g.w
	g.dynT += dt
	switch g.door.dyn {
	case DYN_WALLS:
		// every 3 s a band of rows slides one cell sideways
		if g.dynT > 3 {
			g.dynT = 0
			y0 := 3 + g.rndN(w.H-12)
			dir := 1 - 2*g.rndN(2)
			for y := y0; y < y0+4 && y < w.H-2; y++ {
				row := y * w.W
				if dir > 0 {
					for x := w.W - 3; x >= 2; x-- {
						g.slideCell(row+x, row+x+1)
					}
				} else {
					for x := 2; x <= w.W-3; x++ {
						g.slideCell(row+x, row+x-1)
					}
				}
			}
			g.shake = math.Max(g.shake, 0.8)
		}
	case DYN_WIND:
		g.windA += dt * 0.15
		wx, wy := math.Cos(g.windA)*9, math.Sin(g.windA)*4
		for _, b := range g.balls {
			if !b.dead && !b.stuck {
				b.vx += wx * dt
				b.vy += wy * dt
			}
		}
		if len(g.parts) < 1200 && g.rnd() < 0.5 {
			x, y := g.lx+(g.rnd()-0.5)*40, g.ly+(g.rnd()-0.5)*24
			g.parts = append(g.parts, Part{x, y, wx * 3, wy * 3, 0.8, 0.8, 0, 1, 0xc8f0ff, 0x7aa8b8})
		}
	case DYN_GRAV:
		if g.dynT > 5 {
			g.dynT = 0
			g.gravDirB = -g.gravDirB
			g.bannerEv, g.bannerEvT, g.bannerCol = "SCHWERKRAFT ↓", 1.2, 0xb070f0
			if g.gravDirB < 0 {
				g.bannerEv = "SCHWERKRAFT ↑"
			}
		}
		for _, b := range g.balls {
			if !b.dead && !b.stuck {
				b.vy += 14 * g.gravDirB * dt
			}
		}
	case DYN_CAVEIN:
		if g.dynT > 2.2 {
			g.dynT = 0
			g.dropNearPlayer()
		}
	case DYN_FLOOD:
		// the water line rises; every empty cell below it fills up
		g.floodY -= dt * (0.25 + 0.01*float64(g.floor))
		if g.dynT > 0.25 {
			g.dynT = 0
			y := int(g.floodY)
			for yy := w.H - 2; yy >= y && yy >= 1; yy-- {
				filled := false
				for x := 1; x < w.W-1; x++ {
					i := yy*w.W + x
					if w.mat[i] == EMPTY {
						w.mat[i], w.hp[i] = WATER, 0
						g.paint(i)
						filled = true
					}
				}
				if filled {
					break // one row per tick keeps it cheap
				}
			}
			g.water = true
		}
	}
}

// slideCell moves a rock cell into an empty neighbour (wandering walls)
func (g *Game) slideCell(from, to int) {
	w := g.w
	m := w.mat[from]
	if m == EMPTY || m == BEDROCK || mats[m].special || w.mat[to] != EMPTY {
		return
	}
	if math.Hypot(float64(to%w.W)-g.lx, float64(to/w.W)-g.ly) < 2 {
		return // never crush the player
	}
	w.mat[to], w.hp[to], w.col[to] = m, w.hp[from], w.col[from]
	w.mat[from] = EMPTY
	g.paint(from)
	g.paint(to)
}

// ---------------- level rules (door modifiers) ----------------

// regrowTick: destroyed pixels grow back after 7 s (rule "Nachwachsen")
func (g *Game) regrowTick() {
	w := g.w
	keep := g.regrow[:0]
	for _, r := range g.regrow {
		if g.time-r.t < 7 {
			keep = append(keep, r)
			continue
		}
		if w.mat[r.i] == EMPTY && math.Hypot(float64(r.i%w.W)-g.lx, float64(r.i/w.W)-g.ly) > 3 {
			w.mat[r.i], w.hp[r.i] = uint8(r.m), float32(mats[r.m].hp*w.hpMult*0.6)
			g.paint(r.i)
		}
	}
	g.regrow = keep
}

type regrowCell struct {
	i, m int
	t    float64
}

// ---------------- new level types ----------------

// placeGoal3: world layout for the v1.23 level types
func placeGoal3(w *World, obj int) {
	W, H := w.W, w.H
	chamber := func(cx, cy, rx, ry int) {
		for dy := -ry; dy <= ry; dy++ {
			for dx := -rx; dx <= rx; dx++ {
				if float64(dx*dx)/float64(rx*rx)+float64(dy*dy)/float64(ry*ry) <= 1 {
					w.set(cx+dx, cy+dy, EMPTY)
				}
			}
		}
	}
	switch obj {
	case OBJ_DESCENT:
		// start at the top, the exit waits at the very bottom; hard bands on the way
		w.sx, w.sy = W/2, 7
		chamber(w.sx, w.sy, 6, 4)
		w.ex, w.ey = W/2+(w.sx%7)-3, H-7
		chamber(w.ex, w.ey, 5, 3)
		for y := 16; y < H-10; y += 11 {
			for x := 2; x < W-2; x++ {
				if i := w.idx(x, y); w.mat[i] != EMPTY && !mats[w.mat[i]].special {
					w.set(x, y, HARD)
				}
			}
		}
	case OBJ_DEFEND:
		// the crystal sits in the middle of an open hall
		w.hx, w.hy = W/2, H/2
		chamber(w.hx, w.hy, 12, 8)
		w.sx, w.sy = w.hx, w.hy-4
	case OBJ_SHOTS:
		// single target crystals hidden in the rock
		// they float in open caves with a little air around them
		for n, tries := 0, 0; n < 6 && tries < 6000; tries++ {
			x, y := 6+(tries*37)%(W-12), 6+(tries*53)%(H-12)
			if w.mat[w.idx(x, y)] != EMPTY || math.Hypot(float64(x-w.sx), float64(y-w.sy)) < 14 {
				continue
			}
			ok := true
			for _, i := range w.heartCells {
				if math.Hypot(float64(i%W-x), float64(i/W-y)) < 12 {
					ok = false
				}
			}
			if !ok {
				continue
			}
			for dy := -2; dy <= 2; dy++ {
				for dx := -2; dx <= 2; dx++ {
					if m := w.mat[w.idx(x+dx, y+dy)]; !mats[m].special && m != BEDROCK {
						w.set(x+dx, y+dy, EMPTY)
					}
				}
			}
			w.set(x, y, HEARTC)
			w.heartCells = append(w.heartCells, w.idx(x, y))
			n++
		}
	case OBJ_ROOMS:
		// 3 chambers side by side; each has a switch that opens the gate to the next
		w.gates = nil
		w.switchGate = map[int]int{}
		w.gateCell = map[int]bool{}
		cw := W / 3
		w.sx, w.sy = cw/2, H/2
		for c := 0; c < 3; c++ {
			cx := c*cw + cw/2
			chamber(cx, H/2, cw/2-4, H/3)
			if c < 2 {
				wx := (c + 1) * cw
				var gate []int
				for y := 1; y < H-1; y++ {
					for x := wx - 1; x <= wx; x++ {
						if y > H/2-3 && y < H/2+3 {
							w.set(x, y, DOORW)
							gate = append(gate, w.idx(x, y))
							w.gateCell[w.idx(x, y)] = true
						} else {
							w.set(x, y, BEDROCK)
						}
					}
				}
				w.gates = append(w.gates, gate)
				// the switch hides in the rock of this chamber, away from the path
				sx, sy := cx+cw/4-2, H/2+H/3-2
				w.set(sx, sy, SWITCH)
				w.switchGate[w.idx(sx, sy)] = c
			}
		}
		w.ex, w.ey = 2*cw+cw/2, H/2
	}
}

func (g *Game) goal3Start() {
	switch g.door.obj {
	case OBJ_DESCENT:
		g.objTime = math.Round(timeLimit(g.floor) * 0.8)
	case OBJ_DEFEND:
		g.coreHP, g.objTime, g.defendT = 100, 50+float64(g.floor), 0
	case OBJ_SHOTS:
		g.objNeed = float64(len(g.w.heartCells))
		g.shotsLeft = 12 + 2*int(g.objNeed)
		for _, i := range g.w.heartCells {
			g.w.hp[i] = 1 // one clean hit is enough
		}
	case OBJ_ROOMS:
		g.objTime = math.Round(timeLimit(g.floor) * 1.1)
	}
}

func (g *Game) goal3Tick(dt float64) {
	w := g.w
	switch g.door.obj {
	case OBJ_DEFEND:
		g.defendT += dt
		every := math.Max(2.5, 6-0.1*float64(g.floor))
		if g.defendT > every {
			g.defendT = 0
			for k := 0; k < 2+g.floor/5; k++ {
				g.spawnEnemy([]int{EN_WORM, EN_BAT, EN_SLIME}[g.rndN(3)], 18)
			}
		}
		// enemies that reach the crystal hurt it
		for _, e := range g.enemies {
			if !e.dead && math.Hypot(e.x-float64(w.hx), e.y-float64(w.hy)) < 2.5 {
				e.dead = true
				g.coreHP -= 10
				g.shake = math.Max(g.shake, 1.5)
				g.burst(e.x, e.y, 10, 0x9fe4ff, 0x4a7ab8, 14, 0, 0.5, 2)
			}
		}
		if g.coreHP <= 0 {
			g.coreHP = 50
			g.invuln = 0
			g.hurt("Der Kristall ist zersprungen!")
		}
	case OBJ_SHOTS:
		if g.shotsLeft <= 0 && g.rootBalls() == 0 && g.heartLeft() > 0 {
			g.shotsLeft = 4
			g.invuln = 0
			g.hurt("Keine Kugeln mehr übrig!")
		}
	}
}

func (g *Game) goal3Progress() (float64, string, bool) {
	w := g.w
	switch g.door.obj {
	case OBJ_DESCENT:
		d := math.Hypot(float64(w.ex)-g.lx, float64(w.ey)-g.ly)
		return 1 - math.Min(d/float64(w.H), 1), fmt.Sprintf("noch %.0f Felder  ·  %ds", math.Max(0, d-4), int(math.Max(0, g.objTime))), true
	case OBJ_DEFEND:
		return 1 - g.objTime/(50+float64(g.floor)), fmt.Sprintf("Kristall %d%%  ·  halte %ds durch", int(math.Max(0, g.coreHP)), int(math.Max(0, g.objTime))), true
	case OBJ_SHOTS:
		left := g.heartLeft()
		return 1 - float64(left)/math.Max(1, g.objNeed), fmt.Sprintf("Ziele %d  ·  Kugeln übrig %d", left, g.shotsLeft), true
	case OBJ_ROOMS:
		open := 0
		for _, gt := range w.gates {
			if len(gt) > 0 && w.mat[gt[0]] != DOORW {
				open++
			}
		}
		return float64(open) / 3, fmt.Sprintf("Kammer %d / 3  ·  finde den Schalter  ·  %ds", open+1, int(math.Max(0, g.objTime))), true
	}
	return 0, "", false
}

func (g *Game) goal3Check(dt float64) {
	w := g.w
	switch g.door.obj {
	case OBJ_DESCENT, OBJ_ROOMS:
		g.objTime -= dt
		if g.objTime <= 0 {
			g.objTime = 30
			g.invuln = 0
			g.hurt("Zu langsam! +30 Sekunden")
		}
		if math.Hypot(g.lx-float64(w.ex)-0.5, g.ly-float64(w.ey)-0.5) < 4 {
			g.levelComplete()
		}
	case OBJ_DEFEND:
		g.objTime -= dt
		if g.objTime <= 0 {
			g.levelComplete()
		}
	case OBJ_SHOTS:
		if g.heartLeft() == 0 {
			g.levelComplete()
		}
	}
}

func (g *Game) goal3Target() (float64, float64, bool) {
	w := g.w
	switch g.door.obj {
	case OBJ_DESCENT:
		return float64(w.ex) + 0.5, float64(w.ey) + 0.5, true
	case OBJ_DEFEND:
		return float64(w.hx) + 0.5, float64(w.hy) + 0.5, true
	case OBJ_ROOMS:
		// the switch of the first closed gate, otherwise the exit
		for i, gi := range w.switchGate {
			if gt := w.gates[gi]; len(gt) > 0 && w.mat[gt[0]] == DOORW && (gi == 0 || w.mat[w.gates[gi-1][0]] != DOORW) {
				return float64(i%w.W) + 0.5, float64(i/w.W) + 0.5, true
			}
		}
		return float64(w.ex) + 0.5, float64(w.ey) + 0.5, true
	case OBJ_SHOTS:
		bd, bx, by := 1e9, 0.0, 0.0
		for _, i := range w.heartCells {
			if w.mat[i] == HEARTC {
				x, y := float64(i%w.W)+0.5, float64(i/w.W)+0.5
				if d := math.Hypot(x-g.lx, y-g.ly); d < bd {
					bd, bx, by = d, x, y
				}
			}
		}
		return bx, by, bd < 1e9
	}
	return 0, 0, false
}

// drawGoal3: the crystal to defend and markers for targets
func (g *Game) drawGoal3() {
	w := g.w
	z := g.zoom
	switch g.door.obj {
	case OBJ_DEFEND:
		sx, sy := g.w2s(float64(w.hx)+0.5, float64(w.hy)+0.5)
		r := math.Max(4, z*1.6)
		blendCircle(sx, sy, r*1.8+math.Sin(g.time*3), 0x9fe4ff, 0.2)
		fillCircle(sx, sy, r+1, cBlack)
		fillCircle(sx, sy, r, 0x6ac8ff)
		fillCircle(sx-r*0.3, sy-r*0.3, r*0.4, 0xe0f8ff)
		bw := int(r * 3)
		fillRect(int(sx)-bw/2, int(sy-r-6), bw, 3, 0x202020)
		fillRect(int(sx)-bw/2, int(sy-r-6), int(float64(bw)*math.Max(0, g.coreHP)/100), 3, 0x6ac8ff)
	case OBJ_DESCENT, OBJ_ROOMS:
		sx, sy := g.w2s(float64(w.ex)+0.5, float64(w.ey)+0.5)
		if int(g.time*3)%2 == 0 {
			drawTextC(int(sx), int(sy)-int(z*2)-8, "AUSGANG", cTeal, 1)
		}
	}
}

// gateFor: a switch of a chamber level opens only its own gate
func (g *Game) gateFor(i int) bool {
	w := g.w
	gi, ok := w.switchGate[i]
	if !ok || gi >= len(w.gates) {
		return false
	}
	for _, j := range w.gates[gi] {
		if w.mat[j] == DOORW {
			w.mat[j] = EMPTY
			g.paint(j)
		}
	}
	g.toast(fmt.Sprintf("Klick! Das Tor zur Kammer %d ist offen.", gi+2), cYellow)
	playSound(sndUnlock)
	return true
}
