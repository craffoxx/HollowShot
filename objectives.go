package main

import (
	"fmt"
	"math"
	"math/rand"
)

// New level goals: escape from a collapsing cave, outrun rising lava,
// guard a drilling machine and destroy the heart of the cave.

// placeGoal2 prepares the world for the new goals (called inside genWorld)
func placeGoal2(w *World, obj int) {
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
	case OBJ_ESCAPE, OBJ_RISE:
		// start deep down, the way out is the chamber at the top
		w.ex, w.ey = w.sx, w.sy
		w.sx, w.sy = W/2, H-11
		chamber(w.sx, w.sy, 7, 5)
		for y := w.sy + 6; y < H-1; y++ {
			for x := w.sx - 7; x <= w.sx+7; x++ {
				if w.mat[w.idx(x, y)] == EMPTY {
					w.set(x, y, STONE)
				}
			}
		}
	case OBJ_HEART:
		w.hx, w.hy = 20+rand.Intn(W-40), int(float64(H)*0.78)
		for dy := -6; dy <= 6; dy++ {
			for dx := -6; dx <= 6; dx++ {
				d := math.Hypot(float64(dx), float64(dy))
				x, y := w.hx+dx, w.hy+dy
				switch {
				case abs(dx)+abs(dy) <= 3:
					w.set(x, y, HEARTC)
					w.heartCells = append(w.heartCells, w.idx(x, y))
				case d < 4.6:
					w.set(x, y, OBSID)
				case d < 6.2:
					w.set(x, y, EMPTY)
				}
			}
		}
	}
}

// goal2Start: runs at the end of loadLevel
func (g *Game) goal2Start() {
	w := g.w
	g.goal3Start()
	switch g.door.obj {
	case OBJ_ESCAPE:
		g.objTime = math.Round(timeLimit(g.floor) * 0.6)
	case OBJ_RISE:
		g.lavaY, g.lavaT = float64(w.H-1), -8
	case OBJ_DRILL:
		g.drillX, g.drillY = float64(w.sx), float64(w.sy)+6
		g.drillHP, g.drillT, g.drillStuck = 100, 0, false
		g.objNeed = float64(w.H - 12)
	case OBJ_HEART:
		g.objNeed = float64(len(w.heartCells))
		g.heartT = 0
	}
}

func (g *Game) goal2Tick(dt float64) {
	w := g.w
	g.goal3Tick(dt)
	switch g.door.obj {
	case OBJ_ESCAPE:
		g.modT += dt
		if g.modT > 2.0 {
			g.modT = 0
			g.dropNearPlayer()
		}
		g.shake = math.Max(g.shake, 0.6)
	case OBJ_RISE:
		g.lavaT += dt
		step := 50.0 / float64(w.H) // the whole height in under a minute
		for g.lavaT >= step {
			g.lavaT -= step
			y := int(g.lavaY) - 1
			if y < 2 {
				break
			}
			g.lavaY = float64(y)
			for x := 1; x < w.W-1; x++ {
				i := w.idx(x, y)
				if w.mat[i] == EMPTY {
					w.mat[i], w.hp[i] = LAVA, 0
					g.paint(i)
				}
			}
		}
		if g.ly+plHalfH > g.lavaY {
			g.hurt("Die Lava hat dich eingeholt!")
			// a little mercy: the lava sinks back a few rows
			g.lavaY = math.Min(float64(w.H-1), g.lavaY+6)
			for y := int(g.lavaY) - 6; y < int(g.lavaY); y++ {
				for x := 1; x < w.W-1; x++ {
					if i := w.idx(x, y); w.mat[i] == LAVA {
						w.mat[i] = EMPTY
						g.paint(i)
					}
				}
			}
		}
	case OBJ_DRILL:
		g.drillT += dt
		if g.drillT < 0.45 {
			return
		}
		g.drillT = 0
		// the drill bores straight down through soft rock
		x, y := int(g.drillX), int(g.drillY)+2
		blocked := false
		for dx := -1; dx <= 1; dx++ {
			if !w.in(x+dx, y) {
				continue
			}
			i := w.idx(x+dx, y)
			m := w.mat[i]
			if m == EMPTY {
				continue
			}
			switch {
			case mats[m].soft || m == ORE || m == CORRUPT:
				g.damage(i, 1e9)
			case m == HARD || m == BONE || m == ICE || m == WOOD || m == MUSH:
				// tough rock: the drill grinds slowly, help it with your balls
				g.damage(i, 1.2*w.hpMult)
				blocked = true
			case m == BEDROCK:
				blocked = true
			default:
				// anything else (bumper mushrooms, specials) would block the drill
				// forever: it is pushed out of the way
				w.mat[i] = EMPTY
				g.paint(i)
			}
		}
		g.drillStuck = blocked
		if !blocked {
			g.drillY++
			if g.rnd() < 0.4 {
				g.burst(g.drillX, g.drillY+2, 3, cGrey3, cGrey1, 12, 6, 0.4, 2)
			}
		}
		// corruption gnaws on the drill
		for dy := -2; dy <= 2; dy++ {
			for dx := -2; dx <= 2; dx++ {
				if w.in(x+dx, y-2+dy) && w.mat[w.idx(x+dx, y-2+dy)] == CORRUPT {
					g.drillHP -= 3
				}
			}
		}
		if g.drillHP <= 0 {
			g.drillHP = 50
			g.hurt("Die Bohrmaschine wurde beschädigt!")
		}
	case OBJ_HEART:
		// the heart heals itself if you leave it alone
		g.heartT += dt
		if g.heartT > 2.5 {
			g.heartT = 1.6
			for _, i := range w.heartCells {
				if w.mat[i] == EMPTY {
					w.mat[i] = HEARTC
					w.hp[i] = float32(mats[HEARTC].hp * w.hpMult)
					g.paint(i)
					g.burst(float64(i%w.W)+0.5, float64(i/w.W)+0.5, 3, cPink, cRedL, 8, 0, 0.4, 2)
					break
				}
			}
		}
	}
}

// heartLeft: remaining heart cells
func (g *Game) heartLeft() int {
	n := 0
	for _, i := range g.w.heartCells {
		if g.w.mat[i] == HEARTC {
			n++
		}
	}
	return n
}

func (g *Game) goal2Progress() (float64, string, bool) {
	w := g.w
	if p, s, ok := g.goal3Progress(); ok {
		return p, s, ok
	}
	switch g.door.obj {
	case OBJ_ESCAPE:
		d := math.Hypot(float64(w.ex)-g.lx, float64(w.ey)-g.ly)
		return 1 - math.Min(d/float64(w.H), 1), fmt.Sprintf("noch %.0f Felder  ·  %ds", math.Max(0, d-4), int(math.Max(0, g.objTime))), true
	case OBJ_RISE:
		d := math.Hypot(float64(w.ex)-g.lx, float64(w.ey)-g.ly)
		return 1 - math.Min(d/float64(w.H), 1), fmt.Sprintf("noch %.0f Felder  ·  Lava %.0f unter dir", math.Max(0, d-4), math.Max(0, g.lavaY-g.ly)), true
	case OBJ_DRILL:
		s := fmt.Sprintf("Tiefe %.0f / %.0f  ·  Maschine %.0f%%", g.drillY, g.objNeed, g.drillHP)
		if g.drillStuck {
			s += "  ·  BLOCKIERT!"
		}
		return g.drillY / g.objNeed, s, true
	case OBJ_ARENA:
		return float64(g.arenaWave-1) / 3, fmt.Sprintf("Welle %d / 3  ·  noch %d Gegner", g.arenaWave, len(g.enemies)), true
	case OBJ_HEART:
		left := g.heartLeft()
		return 1 - float64(left)/math.Max(1, g.objNeed), fmt.Sprintf("Herz %d / %.0f zerstört", int(g.objNeed)-left, g.objNeed), true
	}
	return 0, "", false
}

func (g *Game) goal2Check(dt float64) {
	w := g.w
	g.goal3Check(dt)
	switch g.door.obj {
	case OBJ_ESCAPE, OBJ_RISE:
		if g.door.obj == OBJ_ESCAPE {
			g.objTime -= dt
			if g.objTime <= 0 {
				g.objTime = 30
				g.invuln = 0
				g.hurt("Die Höhle stürzt ein! +30 Sekunden")
			}
		}
		if math.Hypot(g.lx-float64(w.ex)-0.5, g.ly-float64(w.ey)-0.5) < 4 {
			g.levelComplete()
		}
	case OBJ_DRILL:
		if g.drillY >= g.objNeed {
			g.levelComplete()
		}
	case OBJ_HEART:
		if g.heartLeft() == 0 {
			g.levelComplete()
		}
	}
}

func (g *Game) goal2Target() (float64, float64, bool) {
	w := g.w
	if x, y, ok := g.goal3Target(); ok {
		return x, y, ok
	}
	switch g.door.obj {
	case OBJ_ESCAPE, OBJ_RISE:
		return float64(w.ex) + 0.5, float64(w.ey) + 0.5, true
	case OBJ_DRILL:
		return g.drillX + 0.5, g.drillY + 3, true
	case OBJ_HEART:
		return float64(w.hx) + 0.5, float64(w.hy) + 0.5, true
	case OBJ_ARENA:
		var best *Enemy
		bd := 1e9
		for _, e := range g.enemies {
			if d := math.Hypot(e.x-g.lx, e.y-g.ly); !e.dead && d < bd {
				best, bd = e, d
			}
		}
		if best != nil {
			return best.x, best.y, true
		}
	}
	return 0, 0, false
}

func (g *Game) drawDrill() {
	if g.door.obj != OBJ_DRILL {
		return
	}
	z := g.zoom
	sx, sy := g.w2s(g.drillX+0.5, g.drillY+0.5)
	u := math.Max(1, z/2)
	// body
	bw, bh := 3*z, 3*z
	fillRect(int(sx-bw/2)-1, int(sy-bh/2)-1, int(bw)+2, int(bh)+2, cBlack)
	fillRect(int(sx-bw/2), int(sy-bh/2), int(bw), int(bh), 0xd8a030)
	fillRect(int(sx-bw/2), int(sy-bh/2), int(bw), int(u), 0xf0d070)
	fillRect(int(sx-bw/4), int(sy-bh/4), int(bw/2), int(bh/3), 0x5ab0e0)
	// rotating bit
	for k := 0; k < 3; k++ {
		yy := sy + bh/2 + float64(k)*z*0.5
		w := bw * (0.8 - float64(k)*0.25)
		off := math.Sin(g.time*20+float64(k)) * u
		fillRect(int(sx-w/2+off), int(yy), int(w), int(math.Max(1, z*0.45)), []uint32{0xc0c0d0, 0x9090a0, 0x606070}[k])
	}
	if g.drillStuck && int(g.time*4)%2 == 0 {
		drawTextC(int(sx), int(sy-bh/2-12), "!", cRedL, 2)
	}
	// health bar
	segBar(int(sx-bw/2), int(sy-bh/2-4), int(bw), 2, g.drillHP/100, cGreen, 0)
}

// drawLavaLine marks the rising lava edge
func (g *Game) drawLavaLine() {
	if g.door.obj != OBJ_RISE {
		return
	}
	_, sy := g.w2s(0, g.lavaY)
	if sy < float64(fbH) {
		top := maxi(0, int(sy))
		blendRect(0, top, fbW, fbH-top, cOrange, 0.22)
	}
	if sy > 0 && sy < float64(fbH) {
		for x := 0; x < fbW; x += 6 {
			fillRect(x, int(sy+math.Sin(g.time*4+float64(x)*0.1)*2), 4, 2, cYellow)
		}
	}
}
