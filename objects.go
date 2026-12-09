package main

import (
	"math"
	"math/rand"
)

// Cave objects: explosive barrels, portal pairs, switch-locked treasure
// rooms, gas pockets and loose scree that falls when undermined.

type portal struct {
	x, y float64
	pair int
	col  uint32
}

func decorateObjects(w *World, lvl int) {
	area := float64(w.W*w.H) / 1000
	solidAt := func(x, y int) bool {
		return w.in(x, y) && w.mat[w.idx(x, y)] != EMPTY && w.mat[w.idx(x, y)] != BEDROCK && !mats[w.mat[w.idx(x, y)]].special
	}
	nearStart := func(x, y int, r float64) bool {
		return math.Hypot(float64(x-w.sx), float64(y-w.sy)) < r
	}
	blob := func(cx, cy, r int, m uint8) {
		for dy := -r; dy <= r; dy++ {
			for dx := -r; dx <= r; dx++ {
				if dx*dx+dy*dy <= r*r+rand.Intn(2) && solidAt(cx+dx, cy+dy) {
					w.set(cx+dx, cy+dy, m)
				}
			}
		}
	}
	// explosive barrels next to caves
	for k, tries := 0, 0; k < 1+int(area/5) && tries < 600; tries++ {
		x, y := 3+rand.Intn(w.W-6), 14+rand.Intn(w.H-17)
		if nearStart(x, y, 16) || !solidAt(x, y) || !solidAt(x+1, y) || !solidAt(x, y+1) || !solidAt(x+1, y+1) {
			continue
		}
		if w.mat[w.idx(x, y-1)] != EMPTY && w.mat[w.idx(x-1, y)] != EMPTY {
			continue
		}
		for _, d := range [][2]int{{0, 0}, {1, 0}, {0, 1}, {1, 1}} {
			w.set(x+d[0], y+d[1], BARREL)
		}
		k++
	}
	// gas pockets and scree inside the rock
	for k, tries := 0, 0; k < 1+int(area/8) && tries < 300; tries++ {
		x, y := 4+rand.Intn(w.W-8), 16+rand.Intn(w.H-20)
		if nearStart(x, y, 18) || !solidAt(x, y) {
			continue
		}
		blob(x, y, 2, GAS)
		k++
	}
	for k, tries := 0, 0; k < 1+int(area/6) && tries < 300; tries++ {
		x, y := 4+rand.Intn(w.W-8), 14+rand.Intn(w.H-20)
		if nearStart(x, y, 14) || !solidAt(x, y) {
			continue
		}
		blob(x, y, 3, SAND)
		k++
	}
	// one portal pair in open cave spots far apart
	var cand [][2]int
	for k := 0; k < 4000 && len(cand) < 200; k++ {
		x, y := 4+rand.Intn(w.W-8), 14+rand.Intn(w.H-18)
		if w.mat[w.idx(x, y)] == EMPTY && !nearStart(x, y, 10) {
			cand = append(cand, [2]int{x, y})
		}
	}
	for tries := 0; tries < 200 && len(cand) > 1; tries++ {
		a, b := cand[rand.Intn(len(cand))], cand[rand.Intn(len(cand))]
		if math.Hypot(float64(a[0]-b[0]), float64(a[1]-b[1])) < 40 {
			continue
		}
		col := []uint32{0x40c8ff, 0xff8a3a, 0xc070ff, 0x5aff8a}[rand.Intn(4)]
		for _, p := range [][2]int{a, b} {
			for dy := -1; dy <= 1; dy++ {
				for dx := -1; dx <= 1; dx++ {
					if solidAt(p[0]+dx, p[1]+dy) {
						w.set(p[0]+dx, p[1]+dy, EMPTY)
					}
				}
			}
		}
		n := len(w.portals)
		w.portals = append(w.portals, portal{float64(a[0]) + 0.5, float64(a[1]) + 0.5, n + 1, col},
			portal{float64(b[0]) + 0.5, float64(b[1]) + 0.5, n, col})
		break
	}
	// treasure room behind stone doors, opened by a switch nearby
	if rand.Float64() < 0.7 {
		for tries := 0; tries < 300; tries++ {
			x, y := 6+rand.Intn(w.W-18), 20+rand.Intn(w.H-30)
			if nearStart(x+5, y+4, 30) {
				continue
			}
			ok := true
			for dy := -1; dy <= 8 && ok; dy++ {
				for dx := -1; dx <= 10; dx++ {
					if !w.in(x+dx, y+dy) || w.mat[w.idx(x+dx, y+dy)] == BEDROCK || mats[w.mat[w.idx(x+dx, y+dy)]].special {
						ok = false
						break
					}
				}
			}
			if !ok {
				continue
			}
			// the switch: 8-16 cells away, inside rock
			sx, sy, found := 0, 0, false
			for t := 0; t < 80 && !found; t++ {
				a := rand.Float64() * 6.283
				d := 8 + rand.Float64()*8
				sx, sy = x+5+int(math.Cos(a)*d), y+4+int(math.Sin(a)*d)
				found = solidAt(sx, sy) && (sx < x-1 || sx > x+10 || sy < y-1 || sy > y+8)
			}
			if !found {
				continue
			}
			for dy := 0; dy <= 7; dy++ {
				for dx := 0; dx <= 9; dx++ {
					m := uint8(EMPTY)
					if dx == 0 || dy == 0 || dx == 9 || dy == 7 {
						m = DOORW
					}
					w.set(x+dx, y+dy, m)
				}
			}
			for dx := 2; dx <= 7; dx++ {
				w.set(x+dx, y+6, SHARD)
			}
			w.set(x+3, y+5, BONUS)
			w.set(x+6, y+5, UPGRADE)
			w.set(x+4, y+5, SHARD)
			w.set(x+5, y+5, SHARD)
			w.set(sx, sy, SWITCH)
			break
		}
	}
}

// objDestroy: reactions of objects to being destroyed
func (g *Game) objDestroy(i int, m uint8) {
	w := g.w
	x, y := float64(i%w.W)+0.5, float64(i/w.W)+0.5
	switch m {
	case BARREL:
		g.explode(x, y, 3.2, 10*w.hpMult, cOrange)
		g.shake = math.Min(g.shake+2, 6)
		if math.Hypot(x-g.lx, y-g.ly) < 3.5 {
			g.hurt("Ein Sprengfass ist neben dir explodiert!")
		}
	case GAS:
		burning := w.burn[i] > 0
		for _, o := range []int{1, -1, w.W, -w.W} {
			if i+o >= 0 && i+o < len(w.mat) && w.burn[i+o] > 0 {
				burning = true
			}
		}
		if burning {
			g.explode(x, y, 2.2, 6*w.hpMult, 0x9aff6a)
		} else {
			for _, o := range []int{1, -1, w.W, -w.W, 0} {
				g.addPoison(i+o, 3)
			}
			g.burst(x, y, 6, 0xc8ff9a, 0x6aa040, 8, -5, 0.8, 2)
		}
	case HEARTC:
		g.heartT = 0
		g.shake = math.Min(g.shake+0.5, 3)
	case FOSSIL:
		if !g.fossilBroken && !g.fossilDone {
			g.fossilBroken = true
			g.toast("Das Fossil ist beschädigt!", cGrey3)
		}
	case SWITCH:
		if g.gateFor(i) {
			break
		}
		n := 0
		for j, mm := range w.mat {
			if mm == DOORW && !w.gateCell[j] {
				w.mat[j] = EMPTY
				g.paint(j)
				n++
				if n%3 == 0 {
					g.burst(float64(j%w.W)+0.5, float64(j/w.W)+0.5, 2, 0xb0a890, 0x5a5448, 8, 6, 0.5, 2)
				}
			}
		}
		if n > 0 {
			g.toast("Klick! Eine Steintür öffnet sich irgendwo.", cYellow)
			playSound(sndUnlock)
		}
	}
}

// stepScree: loose scree falls when nothing holds it
func (g *Game) stepScree() {
	w := g.w
	for y := w.H - 2; y >= 1; y-- {
		for x := 1; x < w.W-1; x++ {
			i := y*w.W + x
			if w.mat[i] != SAND {
				continue
			}
			t := -1
			if w.mat[i+w.W] == EMPTY {
				t = i + w.W
			} else if d := []int{-1, 1}[g.rndN(2)]; w.mat[i+w.W+d] == EMPTY && w.mat[i+d] == EMPTY {
				t = i + w.W + d
			}
			if t < 0 {
				continue
			}
			tx, ty := float64(t%w.W)+0.5, float64(t/w.W)+0.5
			if math.Abs(tx-g.lx) < plHalfW+0.5 && math.Abs(ty-g.ly) < plHalfH+0.5 {
				g.hurt("Herabstürzendes Geröll von der Decke")
				w.mat[i] = EMPTY
				g.paint(i)
				continue
			}
			w.mat[t], w.hp[t] = SAND, w.hp[i]
			w.mat[i] = EMPTY
			g.paint(i)
			g.paint(t)
		}
	}
}

// portalTeleport moves something that touches a portal to its partner
func (g *Game) portalTeleport(x, y, vx, vy float64, cd *float64) (float64, float64, bool) {
	if *cd > 0 || len(g.w.portals) == 0 {
		return x, y, false
	}
	for _, p := range g.w.portals {
		if math.Hypot(x-p.x, y-p.y) < 1.1 {
			q := g.w.portals[p.pair]
			n := math.Hypot(vx, vy)
			ox, oy := 0.0, 0.0
			if n > 0 {
				ox, oy = vx/n*1.2, vy/n*1.2
			}
			*cd = 0.5
			g.burst(p.x, p.y, 5, cWhite, p.col, 12, 0, 0.3, 2)
			g.burst(q.x, q.y, 5, cWhite, q.col, 12, 0, 0.3, 2)
			return q.x + ox, q.y + oy, true
		}
	}
	return x, y, false
}

func (g *Game) drawPortals() {
	z := g.zoom
	for k, p := range g.w.portals {
		sx, sy := g.w2s(p.x, p.y)
		R := math.Max(6, 1.9*z)
		dir := 1.0
		if k%2 == 1 {
			dir = -1 // the two ends swirl in opposite directions
		}
		// stone ring frame with a light top edge
		fillCircle(sx, sy, R+2, cBlack)
		fillCircle(sx, sy, R+1, 0x4a4a58)
		for a := -2.6; a <= -0.5; a += 0.15 {
			pset(int(sx+math.Cos(a)*R), int(sy+math.Sin(a)*R), 0x8a8aa0)
		}
		// glowing rune stones on the frame
		for r := 0; r < 4; r++ {
			a := float64(r)*math.Pi/2 + math.Pi/4
			c := p.col
			if int(g.time*3+float64(r))%4 == 0 {
				c = cWhite
			}
			fillRect(int(sx+math.Cos(a)*R)-1, int(sy+math.Sin(a)*R)-1, 3, 3, c)
		}
		// vortex: dark depth, then rotating spiral arms in the pair colour
		fillCircle(sx, sy, R-1, mix(p.col, cBlack, 0.8))
		for arm := 0; arm < 3; arm++ {
			for t := 0.0; t < 1; t += 0.06 {
				a := dir*g.time*4 + float64(arm)*2.094 + t*4.5
				rr := (R - 2) * (1 - t)
				c := mix(p.col, cWhite, t*0.8)
				pset(int(sx+math.Cos(a)*rr), int(sy+math.Sin(a)*rr), c)
				if z >= 4 {
					pset(int(sx+math.Cos(a)*rr)+1, int(sy+math.Sin(a)*rr), c)
				}
			}
		}
		core := R * (0.22 + 0.06*math.Sin(g.time*9))
		fillCircle(sx, sy, core+1, p.col)
		fillCircle(sx, sy, core, cWhite)
		// sparks drifting into the vortex
		if g.rnd() < 0.25 && len(g.parts) < 1400 {
			a := g.rnd() * 6.283
			d := 2.4
			g.parts = append(g.parts, Part{p.x + math.Cos(a)*d, p.y + math.Sin(a)*d, -math.Cos(a) * 4, -math.Sin(a) * 4, 0.5, 0.5, 0, 1, cWhite, p.col})
		}
	}
}
