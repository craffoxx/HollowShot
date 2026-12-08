package main

import (
	"fmt"
	"math"
	"math/rand"
)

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
	if g.floor < 6 || o == OBJ_BOSS || o == OBJ_ARENA || o == OBJ_TUTORIAL || o == OBJ_VAULT || o == OBJ_MERCH {
		return
	}
	w := g.w
	n := minI(1+g.floor/4, 7)
	for tries := 0; tries < 3000 && len(g.traps) < n; tries++ {
		x, y := 3+rand.Intn(w.W-6), 3+rand.Intn(w.H-6)
		m := w.mat[w.idx(x, y)]
		if m == EMPTY || m == BEDROCK || mats[m].special || math.Hypot(float64(x)-g.lx, float64(y)-g.ly) < 25 {
			continue
		}
		dirs := [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
		d := dirs[rand.Intn(4)]
		// needs a corridor of at least 6 free cells in front
		ok := true
		for k := 1; k <= 6; k++ {
			if !w.in(x+d[0]*k, y+d[1]*k) || w.mat[w.idx(x+d[0]*k, y+d[1]*k)] != EMPTY {
				ok = false
				break
			}
		}
		if ok {
			g.traps = append(g.traps, Trap{x, y, d[0], d[1], rand.Float64() * 2})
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
				vx: float64(t.dx) * s, vy: float64(t.dy) * s, life: 2.5, c1: 0xd0d0d0, c2: 0x806040})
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
	if g.floor < 6 {
		return false
	}
	return rand.Float64() < math.Min(0.35, 0.1+0.012*float64(g.floor))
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
