package main

import (
	"math"
	"math/rand"
)

// Biome rules: every biome plays differently.
//   Moosgruft      - moss grows back into dug tunnels and blossoms
//   Kristallminen  - crystals deflect and speed up balls
//   Pilzdickicht   - bumper mushrooms, mushroom flesh bursts in spore chains
//   Frosttiefe     - ice keeps balls sliding, icicles fall when undermined
//   Magmakern      - lava flows into tunnels and burns you
//   Die Leere      - gravity tilts every few seconds

const (
	BI_MOSS = iota
	BI_CRYSTAL
	BI_MUSH
	BI_FROST
	BI_MAGMA
	BI_VOID
)

var biomeRule = []string{
	"Moos wächst in deine Gänge nach - und blüht.",
	"Kristalle lenken Kugeln ab und beschleunigen sie.",
	"Sprungpilze schleudern Kugeln, Pilzfleisch platzt in Ketten.",
	"Kugeln rutschen über Eis - Vorsicht vor Eiszapfen!",
	"Lava fließt in deine Gänge. Kugeln lassen sie erstarren.",
	"Die Schwerkraft kippt alle paar Sekunden.",
}

type fallObj struct {
	x, y, vy float64
	m        uint8
}

// decorateBiome places the biome's special features after generation
func decorateBiome(w *World, bi int) {
	switch bi {
	case BI_MUSH:
		// bumper mushrooms on cave floors and walls
		n := w.W * w.H / 1400
		for k, tries := 0, 0; k < n && tries < n*60; tries++ {
			x, y := 2+rand.Intn(w.W-4), 12+rand.Intn(w.H-14)
			i := w.idx(x, y)
			if w.mat[i] == EMPTY || w.mat[i] == BEDROCK || w.mat[i-w.W] != EMPTY {
				continue
			}
			w.set(x, y, BUMPER)
			w.set(x+1, y, BUMPER)
			k++
		}
	case BI_FROST:
		// icicles hanging from cave ceilings
		for x := 2; x < w.W-2; x++ {
			for y := 12; y < w.H-4; y++ {
				i := w.idx(x, y)
				if w.mat[i] == EMPTY && w.mat[i-w.W] != EMPTY && w.mat[i-w.W] != BEDROCK && w.mat[i+w.W] == EMPTY && rand.Float64() < 0.2 {
					w.set(x, y, ICICLE)
					if w.mat[i+w.W] == EMPTY && rand.Float64() < 0.5 {
						w.set(x, y+1, ICICLE)
					}
				}
			}
		}
	case BI_MAGMA:
		// lava pockets inside the rock, deeper half of the level
		n := 5 + w.W*w.H/9000
		for k, tries := 0, 0; k < n && tries < 400; tries++ {
			cx, cy := 4+rand.Intn(w.W-8), w.H/3+rand.Intn(w.H*2/3-4)
			if math.Hypot(float64(cx-w.sx), float64(cy-w.sy)) < 25 {
				continue
			}
			r := 2 + rand.Intn(2)
			for dy := -r; dy <= r; dy++ {
				for dx := -r - 1; dx <= r+1; dx++ {
					x, y := cx+dx, cy+dy
					if float64(dx*dx)/float64((r+1)*(r+1))+float64(dy*dy)/float64(r*r) <= 1 && w.in(x, y) && w.mat[w.idx(x, y)] != BEDROCK {
						w.set(x, y, LAVA)
					}
				}
			}
			k++
		}
	}
}

// biomeTick runs the living-world rules of the current biome
func (g *Game) biomeTick(dt float64) {
	w := g.w
	if w == nil || g.door.obj == OBJ_TUTORIAL {
		return
	}
	g.updateFalls(dt)
	g.screeT += dt
	if g.screeT > 0.07 {
		g.screeT = 0
		g.stepScree()
	}
	g.portalCD -= dt
	if x, y, ok := g.portalTeleport(g.lx, g.ly, g.pvx, g.pvy, &g.portalCD); ok && g.boxFree(x, y) {
		g.lx, g.ly = x, y
		g.portalCD = 1.5
	}
	g.fossilT += dt
	if g.fossilT > 1 {
		g.fossilT = 0
		g.fossilCheck()
	}
	g.bioT += dt
	switch g.bi {
	case BI_MOSS:
		// dug cells grow back: only next to moss, away from the player
		for k := 0; k < 2 && len(g.dug) > 0; k++ {
			j := rand.Intn(len(g.dug))
			i := g.dug[j]
			x, y := i%w.W, i/w.W
			if w.mat[i] != EMPTY {
				g.dug[j] = g.dug[len(g.dug)-1]
				g.dug = g.dug[:len(g.dug)-1]
				continue
			}
			if math.Hypot(float64(x)-g.lx, float64(y)-g.ly) < 5 {
				continue
			}
			moss, solid := 0, 0
			for _, o := range []int{1, -1, w.W, -w.W} {
				switch w.mat[i+o] {
				case MOSS, BLOOM:
					moss++
					solid++
				case EMPTY:
				default:
					solid++
				}
			}
			if solid >= 2 && (moss > 0 || rand.Float64() < 0.3) {
				m := uint8(MOSS)
				if rand.Float64() < 0.05 {
					m = BLOOM
				}
				w.set(x, y, m)
				g.paint(i)
				g.dug[j] = g.dug[len(g.dug)-1]
				g.dug = g.dug[:len(g.dug)-1]
			}
		}
	case BI_FROST:
		if g.bioT > 0.2 {
			g.bioT = 0
			for k := 0; k < 60; k++ {
				i := rand.Intn(len(w.mat))
				if w.mat[i] == ICICLE && i > w.W && w.mat[i-w.W] == EMPTY {
					g.dropCell(i)
				}
			}
		}
	case BI_MAGMA:
		if g.bioT > 0.09 {
			g.bioT = 0
			g.flowLava()
		}
	case BI_VOID:
		g.gravT -= dt
		if g.gravT <= 0 {
			g.gravT = 9 + rand.Float64()*4
			g.gravDir = (g.gravDir + 1 + rand.Intn(3)) % 4
			g.toast("Die Schwerkraft kippt nach "+[]string{"unten", "links", "oben", "rechts"}[g.gravDir]+"!", cPurple)
			g.shake = math.Max(g.shake, 1.5)
		}
	}
}

// gravity vector of the void (balls and loose objects)
func (g *Game) voidGrav() (float64, float64) {
	if g.bi != BI_VOID || g.door.obj == OBJ_TUTORIAL {
		return 0, 0
	}
	return [][2]float64{{0, 1}, {-1, 0}, {0, -1}, {1, 0}}[g.gravDir][0], [][2]float64{{0, 1}, {-1, 0}, {0, -1}, {1, 0}}[g.gravDir][1]
}

// biomeBallHit: material reactions when a ball hits a cell; returns a
// damage factor
func (g *Game) biomeBallHit(b *Ball, ci int) float64 {
	w := g.w
	switch w.mat[ci] {
	case CRYSTAL:
		if g.bi == BI_CRYSTAL {
			sp := math.Hypot(b.vx, b.vy)
			b.vx, b.vy = rotate(b.vx, b.vy, (rand.Float64()-0.5)*0.7)
			if base := ballDefs[b.t].speed * g.mods.speed; sp < base*1.7 {
				setSpeed(b, sp*1.12)
			}
			if rand.Float64() < 0.3 {
				g.burst(b.x, b.y, 3, cWhite, 0x9fe4ff, 12, 0, 0.3, 2)
			}
		}
	case BUMPER:
		sp := math.Hypot(b.vx, b.vy)
		if base := ballDefs[b.t].speed * g.mods.speed; sp < base*2 {
			setSpeed(b, sp*1.35)
		}
		b.squash = 0.8
		g.burst(b.x, b.y, 5, 0xffb0d8, 0xff4aa0, 16, 0, 0.35, 2)
		playSoundV(sndSelect, 0.5, 0.7)
		return 1.5
	case ICE:
		if g.bi == BI_FROST {
			b.life += 0.5 // slides on instead of losing strength
		}
	}
	return 1
}

// biomeDestroy: a cell was destroyed
func (g *Game) biomeDestroy(i int, m uint8) {
	w := g.w
	if m == MUSH && g.bi == BI_MUSH && g.rs.depth == 0 && rand.Float64() < 0.2 {
		g.rs.depth++
		x, y := float64(i%w.W)+0.5, float64(i/w.W)+0.5
		g.areaDmg(x, y, 1.7, 2.5*w.hpMult)
		g.burst(x, y, 6, 0xe8c0ff, 0xb0508a, 10, -6, 0.6, 2)
		g.rs.depth--
	}
	if g.bi == BI_MOSS && len(g.dug) < 4000 {
		g.dug = append(g.dug, i)
	}
	// anything hanging on the destroyed cell falls down
	if i+w.W < len(w.mat) && w.mat[i+w.W] == ICICLE {
		g.dropCell(i + w.W)
	}
}

// dropCell turns a hanging cell into a falling object
func (g *Game) dropCell(i int) {
	w := g.w
	m := w.mat[i]
	w.mat[i] = EMPTY
	w.hp[i] = 0
	g.paint(i)
	g.falls = append(g.falls, fallObj{float64(i%w.W) + 0.5, float64(i/w.W) + 0.5, 2, m})
}

func (g *Game) updateFalls(dt float64) {
	if len(g.falls) == 0 {
		return
	}
	w := g.w
	keep := g.falls[:0]
	for _, f := range g.falls {
		f.vy = math.Min(f.vy+45*dt, 40)
		ny := f.y + f.vy*dt
		ix, iy := int(f.x), int(ny)
		hit := !w.in(ix, iy) || w.mat[w.idx(ix, iy)] != EMPTY
		if f.m == CRYSTAL {
			// crystal rain: lands as a crystal pixel, harmless
			if hit {
				if j := w.idx(int(f.x), int(f.y)); w.in(int(f.x), int(f.y)) && w.mat[j] == EMPTY {
					w.set(int(f.x), int(f.y), CRYSTAL)
					g.paint(j)
				}
				g.burst(f.x, f.y, 4, cWhite, 0x9fe4ff, 10, 0, 0.3, 2)
				continue
			}
			f.y = ny
			keep = append(keep, f)
			continue
		}
		if math.Abs(f.x-g.lx) < plHalfW+0.5 && math.Abs(ny-g.ly) < plHalfH+0.5 {
			msg := "Ein Felsbrocken hat dich getroffen!"
			if f.m == ICICLE {
				msg = "Ein Eiszapfen hat dich aufgespießt!"
			}
			g.hurt(msg)
			hit = true
		}
		if hit {
			g.areaDmg(f.x, f.y+0.5, 1.2, 4*w.hpMult)
			g.burst(f.x, f.y, 8, cWhite, mats[f.m].col, 16, 10, 0.5, 2)
			playSoundV(sndBreak, 0.4, 1.3)
			continue
		}
		f.y = ny
		keep = append(keep, f)
	}
	g.falls = keep
}

func (g *Game) drawFalls() {
	z := g.zoom
	for _, f := range g.falls {
		sx, sy := g.w2s(f.x, f.y)
		if f.m != ICICLE {
			s := math.Max(2, z)
			c := g.w.tex[f.m]
			fillRect(int(sx-s/2)-1, int(sy-s/2)-1, int(s)+2, int(s)+2, cBlack)
			fillRect(int(sx-s/2), int(sy-s/2), int(s), int(s), c[1])
			fillRect(int(sx-s/2), int(sy-s/2), int(s), int(math.Max(1, s/3)), c[0])
			continue
		}
		h := math.Max(2, z*1.6)
		fillRect(int(sx-z*0.35), int(sy-h/2), int(math.Max(1, z*0.7)), int(h), 0xe0f8ff)
		fillRect(int(sx-z*0.15), int(sy+h/2), int(math.Max(1, z*0.3)), int(math.Max(1, z*0.4)), 0x9fd4ea)
	}
}

// flowLava: one step of the lava fluid (down first, then sideways)
func (g *Game) flowLava() {
	w := g.w
	moved := map[int]bool{}
	for y := w.H - 2; y >= 1; y-- {
		dir := 1
		if y%2 == 0 {
			dir = -1
		}
		for xx := 1; xx < w.W-1; xx++ {
			x := xx
			if dir < 0 {
				x = w.W - 1 - xx
			}
			i := y*w.W + x
			if w.mat[i] != LAVA || moved[i] {
				continue
			}
			t := -1
			if w.mat[i+w.W] == EMPTY {
				t = i + w.W
			} else {
				s := []int{1, -1}
				if rand.Intn(2) == 0 {
					s = []int{-1, 1}
				}
				for _, o := range s {
					if w.mat[i+o] == EMPTY && rand.Float64() < 0.6 {
						t = i + o
						break
					}
				}
			}
			if t < 0 {
				// slowly eat into soft rock next to it
				if rand.Float64() < 0.004 {
					o := []int{1, -1, w.W}[rand.Intn(3)]
					if mats[w.mat[i+o]].soft {
						w.mat[i+o] = LAVA
						g.paint(i + o)
					}
				}
				continue
			}
			w.mat[t], w.hp[t] = LAVA, 0
			w.mat[i] = EMPTY
			moved[t] = true
			g.paint(i)
			g.paint(t)
			if rand.Float64() < 0.03 && len(g.parts) < 1400 {
				g.parts = append(g.parts, Part{float64(t%w.W) + 0.5, float64(t / w.W), 0, -4, 0.6, 0.6, -4, 2, cYellow, cOrange})
			}
		}
	}
	// burning feet: lava next to the player
	px, py := int(g.lx), int(g.ly)
	for dy := -1; dy <= 2; dy++ {
		for dx := -1; dx <= 1; dx++ {
			if w.in(px+dx, py+dy) && w.mat[w.idx(px+dx, py+dy)] == LAVA {
				g.hurt("Du bist in die Lava geraten!")
				return
			}
		}
	}
}

// coolLava: a ball (or any damage) makes lava solidify
func (g *Game) coolLava(i int) {
	w := g.w
	w.mat[i] = MAGMA
	w.hp[i] = float32(mats[MAGMA].hp * w.hpMult * 0.5)
	g.paint(i)
	if rand.Float64() < 0.4 {
		g.burst(float64(i%w.W)+0.5, float64(i/w.W)+0.5, 3, 0x9a9a9a, 0x5a5a5a, 8, -8, 0.6, 2)
	}
}
