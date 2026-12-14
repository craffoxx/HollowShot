package main

import (
	"fmt"
	"math"
)

// Small enemies between the bosses: bats swoop at you, stone worms eat
// through the rock, slimes hop along the floor and split when hit.

const (
	EN_BAT = iota
	EN_WORM
	EN_SLIME
	EN_SPIDER
	EN_GOLEM
)

var champNames = []string{"Grimmzahn", "Die Alte Mutter", "Felsfaust", "Schattenweber", "Knochenbrecher", "Fahlauge", "Moderkönig", "Glutherz"}

var enemyNames = []string{"Fledermaus", "Steinwurm", "Schleim", "Höhlenspinne", "Felsgolem"}

type Enemy struct {
	kind         int
	x, y, vx, vy float64
	hp, max, r   float64
	t, st, hurtT float64
	size         int
	dead         bool
	seg          [][2]float64
	ang          float64
	elite        bool
	champ        string // name of a champion (mini boss), empty otherwise
}

// spawnLevelEnemies: a few enemies per level, more in deeper levels
func (g *Game) spawnLevelEnemies() {
	g.enemies, g.enemyT = nil, 0
	d := g.door
	if d.obj == OBJ_BOSS || d.obj == OBJ_TUTORIAL || d.obj == OBJ_VAULT || (g.floor < 3 && !g.cu(2)) { // curse 2: dwellers from stage 1
		return
	}
	if d.obj == OBJ_ARENA {
		g.arenaWave = 0
		g.nextWave()
		return
	}
	n := minI(g.floor/2+g.floor/4, 14)
	if g.cu(2) {
		n = maxi(n, minI(g.floor/2+2, 13))
	}
	if g.dm(DM_HORDE) {
		n = minI(g.floor+2, 22)
	}
	// bigger caves get more dwellers, so deep levels do not feel empty
	area := float64(g.w.W*g.w.H) / 7000
	n = minI(int(math.Round(float64(n)*math.Max(1, math.Min(area, 1.8)))), 26)
	for k := 0; k < n; k++ {
		g.spawnEnemy(g.pickEnemyKind(), 25)
	}
	// champion: a named mini boss that guards an artifact
	if g.floor >= 8 && d.obj != OBJ_VAULT && d.obj != OBJ_MERCH && g.rnd() < 0.25 {
		kind := []int{EN_SLIME, EN_SPIDER, EN_GOLEM, EN_BAT}[g.rndN(4)]
		if e := g.spawnEnemy(kind, 30); e != nil {
			e.champ = champNames[g.rndN(len(champNames))]
			e.elite = true
			e.hp *= 10
			e.max = e.hp
			e.r *= 1.5
			e.size = 1
			g.toast(e.champ+" lauert in dieser Höhle!", cYellow)
		}
	}
}

func (g *Game) pickEnemyKind() int {
	if g.floor >= 5 && g.rnd() < 0.25 && (g.bi == BI_MUSH || g.bi == BI_VOID || g.bi == BI_CRYSTAL) {
		return EN_SPIDER
	}
	if g.floor >= 7 && g.rnd() < 0.2 && (g.bi == BI_MAGMA || g.bi == BI_FROST || g.bi == BI_MOSS) {
		return EN_GOLEM
	}
	switch g.bi {
	case BI_MOSS, BI_MAGMA:
		return []int{EN_BAT, EN_WORM, EN_WORM}[g.rndN(3)]
	case BI_MUSH, BI_FROST:
		return []int{EN_BAT, EN_SLIME, EN_SLIME}[g.rndN(3)]
	case BI_VOID:
		return []int{EN_BAT, EN_WORM, EN_SLIME}[g.rndN(3)]
	}
	return []int{EN_BAT, EN_BAT, EN_SLIME}[g.rndN(3)]
}

// spawnEnemy places an enemy at least minD cells away from the player
func (g *Game) spawnEnemy(kind int, minD float64) *Enemy {
	w := g.w
	hp := 3 * w.hpMult
	if g.cu(9) {
		hp *= 2
	}
	for tries := 0; tries < 400; tries++ {
		x, y := 3+g.rndN(w.W-6), 4+g.rndN(w.H-8)
		if math.Hypot(float64(x)-g.lx, float64(y)-g.ly) < minD {
			continue
		}
		m := w.mat[w.idx(x, y)]
		if (kind == EN_WORM) != (m != EMPTY) || m == BEDROCK || (m != EMPTY && mats[m].special) {
			continue
		}
		e := &Enemy{kind: kind, x: float64(x) + 0.5, y: float64(y) + 0.5, ang: g.rnd() * 6.283, elite: g.eliteRoll()}
		if e.elite {
			hp *= 3
		}
		switch kind {
		case EN_BAT:
			e.hp, e.r = hp, 0.9
		case EN_WORM:
			e.hp, e.r = hp*4, 0.8
			for s := 0; s < 6; s++ {
				e.seg = append(e.seg, [2]float64{e.x, e.y})
			}
		case EN_SLIME:
			e.hp, e.r, e.size = hp*1.6, 1.0, 2
		case EN_SPIDER:
			e.hp, e.r = hp*1.5, 0.9
			e.st = 1 + g.rnd()*2
		case EN_GOLEM:
			e.hp, e.r = hp*8, 1.4
			e.st = 2
		}
		e.max = e.hp
		g.enemies = append(g.enemies, e)
		return e
	}
	return nil
}

func (g *Game) updateEnemies(dt float64) {
	if len(g.enemies) == 0 && g.door.obj != OBJ_ARENA {
		return
	}
	w := g.w
	// a new enemy now and then (not in the arena, that has waves)
	if g.door.obj != OBJ_ARENA && g.door.obj != OBJ_BOSS && g.door.obj != OBJ_VAULT && g.floor >= 3 {
		g.enemyT += dt
		if g.enemyT > 20 && len(g.enemies) < 15 {
			g.enemyT = 0
			g.spawnEnemy(g.pickEnemyKind(), 30)
		}
	}
	free := func(x, y float64) bool {
		ix, iy := int(x), int(y)
		return w.in(ix, iy) && w.mat[w.idx(ix, iy)] == EMPTY
	}
	alive := g.enemies[:0]
	dt0 := dt
	for _, e := range g.enemies {
		if e.dead {
			continue
		}
		dt = dt0 * (1 + 0.06*float64(g.depthCurse()))
		if e.elite {
			dt *= 1.35
		}
		e.t += dt
		e.hurtT -= dt
		dx, dy := g.lx-e.x, g.ly-e.y
		if g.door.obj == OBJ_DEFEND {
			dx, dy = float64(g.w.hx)+0.5-e.x, float64(g.w.hy)+0.5-e.y
		}
		dist := math.Hypot(dx, dy)
		switch e.kind {
		case EN_BAT:
			e.st -= dt
			if dist < 14 && e.st <= 0 {
				// swoop at the player, then flutter away again
				sp := 16.0
				e.vx, e.vy = dx/dist*sp, dy/dist*sp
				e.st = 1.1 + g.rnd()
			} else if e.st < 0.6 {
				e.ang += (g.rnd() - 0.5) * 6 * dt
				e.vx += (math.Cos(e.ang)*5 - e.vx) * 2 * dt
				e.vy += (math.Sin(e.ang)*4 - e.vy) * 2 * dt
			}
			nx, ny := e.x+e.vx*dt, e.y+e.vy*dt
			if free(nx, e.y) {
				e.x = nx
			} else {
				e.vx, e.ang = -e.vx, math.Pi-e.ang
			}
			if free(e.x, ny) {
				e.y = ny
			} else {
				e.vy, e.ang = -e.vy, -e.ang
			}
		case EN_WORM:
			// creeps through the rock, slowly hunting the player
			e.st += dt
			if e.st > 0.22 {
				e.st = 0
				if dist < 30 {
					target := math.Atan2(dy, dx)
					diff := math.Remainder(target-e.ang, 2*math.Pi)
					e.ang += math.Max(-0.5, math.Min(0.5, diff))
				}
				e.ang += (g.rnd() - 0.5) * 0.6
				nx, ny := e.x+math.Cos(e.ang), e.y+math.Sin(e.ang)
				ix, iy := int(nx), int(ny)
				if !w.in(ix, iy) || ix < 2 || iy < 2 || ix >= w.W-2 || iy >= w.H-2 || w.mat[w.idx(ix, iy)] == BEDROCK || mats[w.mat[w.idx(ix, iy)]].special {
					e.ang += math.Pi * (0.5 + g.rnd())
				} else {
					i := w.idx(ix, iy)
					if w.mat[i] != EMPTY {
						w.mat[i], w.hp[i] = EMPTY, 0
						g.paint(i)
						if w.rev[i] != 0 && g.rnd() < 0.5 {
							g.burst(nx, ny, 2, mats[STONE].col, cGrey1, 6, 4, 0.3, 2)
						}
					}
					copy(e.seg[1:], e.seg[:len(e.seg)-1])
					e.seg[0] = [2]float64{e.x, e.y}
					e.x, e.y = nx, ny
				}
			}
		case EN_SLIME:
			// hops along the floor towards the player
			e.vy = math.Min(e.vy+40*dt, 30)
			onGround := !free(e.x, e.y+e.r+0.1)
			e.st -= dt
			if onGround {
				e.vx *= 0.8
				if e.st <= 0 {
					dir := 1.0
					if dx < 0 {
						dir = -1
					}
					if dist > 30 {
						dir = []float64{-1, 1}[g.rndN(2)]
					}
					e.vx, e.vy = dir*(6+g.rnd()*4), -14-g.rnd()*6
					e.st = 0.8 + g.rnd()*0.8
				}
			}
			nx, ny := e.x+e.vx*dt, e.y+e.vy*dt
			if free(nx, e.y) {
				e.x = nx
			} else {
				e.vx = -e.vx * 0.5
			}
			if free(e.x, ny+math.Copysign(e.r*0.6, e.vy)) {
				e.y = ny
			} else {
				e.vy = 0
			}
		case EN_SPIDER:
			// creeps closer, keeps some distance and spits slowing webs
			e.st -= dt
			want := 0.0
			if dist < 24 {
				want = 3.5
				if dist < 8 {
					want = -3
				}
			}
			e.vx += (dx/math.Max(dist, 0.1)*want - e.vx) * 3 * dt
			e.vy += (dy/math.Max(dist, 0.1)*want - e.vy) * 3 * dt
			if nx := e.x + e.vx*dt; free(nx, e.y) {
				e.x = nx
			}
			if ny := e.y + e.vy*dt; free(e.x, ny) {
				e.y = ny
			}
			if e.st <= 0 && dist < 22 {
				e.st = 2.6 + g.rnd()
				s := 12.0
				g.projs = append(g.projs, Proj{x: e.x, y: e.y, vx: dx / dist * s, vy: dy / dist * s, life: 2.5, kind: 3, c1: cWhite, c2: 0xc0c0d0, src: "Spinnennetz"})
			}
		case EN_GOLEM:
			// slow walker; when close it slams the ground (telegraphed)
			e.vy = math.Min(e.vy+40*dt, 30)
			e.st -= dt
			dir := 0.0
			if dist < 30 {
				dir = math.Copysign(2.2, dx)
			}
			e.vx += (dir - e.vx) * 4 * dt
			if nx := e.x + e.vx*dt; free(nx, e.y) && free(nx, e.y-0.6) {
				e.x = nx
			}
			if ny := e.y + e.vy*dt; free(e.x, ny+math.Copysign(e.r*0.6, e.vy)) {
				e.y = ny
			} else {
				e.vy = 0
			}
			if e.st <= 0 && dist < 9 {
				e.st = 3.2
				g.spawnHazard(g.lx, g.ly, 2.6, 0.9)
				g.shake = math.Max(g.shake, 1.5)
			}
		}
		// contact damage
		hitR := e.r + 0.6
		if e.kind == EN_WORM {
			for _, s := range e.seg {
				if math.Hypot(g.lx-s[0], g.ly-s[1]) < 1.2 {
					hitR = 99
				}
			}
		}
		if dist < hitR && g.invuln <= 0 {
			g.hurt([]string{"Eine Fledermaus hat dich gebissen!", "Ein Steinwurm hat dich erwischt!", "Ein Schleim hat dich erwischt!", "Eine Höhlenspinne hat dich gebissen!", "Ein Felsgolem hat dich zerquetscht!"}[e.kind])
		}
		alive = append(alive, e)
	}
	g.enemies = alive
	if g.door.obj == OBJ_ARENA && len(g.enemies) == 0 && !g.objDone {
		if g.arenaWave >= 3 {
			g.levelComplete()
		} else {
			g.nextWave()
		}
	}
}

// damageEnemy: returns true if the enemy died
func (g *Game) damageEnemy(e *Enemy, d float64) bool {
	if e.dead {
		return false
	}
	e.hp -= d
	e.hurtT = 0.12
	if e.hp > 0 {
		return false
	}
	e.dead = true
	if e.champ != "" {
		g.stat("champ", 1)
		g.hitStop(0.12)
		g.showCards("CHAMPION BESIEGT", e.champ+" hinterlässt ein Artefakt", g.artCards(3, RAR_RARE), nil)
	}
	pv := 30 * g.mult * (1 + g.mods.points) * g.depthV * g.modValMul()
	if e.elite {
		pv *= 3
		g.splitters += 4
	}
	g.score += pv
	g.totalScore += pv
	g.hitStop(0.035)
	g.stat("kill", 1)
	g.addFloat(e.x, e.y-1, "+"+fmtNum(pv), cYellow, false)
	col := []uint32{0x8a5ab0, 0xb08a6a, 0x7ad05a, 0xd0d0e0, 0x9a8a7a}[e.kind]
	g.burst(e.x, e.y, 12, cWhite, col, 18, 0, 0.6, 2)
	if g.rnd() < 0.25 {
		g.splitters++
		g.burst(e.x, e.y, 4, cPink, cWhite, 10, -6, 0.5, 2)
	}
	if e.kind == EN_SLIME && e.size > 1 {
		for k := 0; k < 2; k++ {
			s := &Enemy{kind: EN_SLIME, x: e.x + float64(k*2-1)*0.6, y: e.y, vx: float64(k*2-1) * 8, vy: -12,
				hp: e.max * 0.4, max: e.max * 0.4, r: 0.6, size: 1}
			g.enemies = append(g.enemies, s)
		}
	}
	return true
}

// ballHitEnemies: balls bounce off enemies and hurt them
func (g *Game) ballHitEnemies(b *Ball) {
	if len(g.enemies) == 0 || b.enemyCD > 0 {
		return
	}
	for _, e := range g.enemies {
		if e.dead {
			continue
		}
		pts := [][2]float64{{e.x, e.y}}
		if e.kind == EN_WORM {
			pts = append(pts, e.seg...)
		}
		for _, p := range pts {
			dx, dy := b.x-p[0], b.y-p[1]
			if d := math.Hypot(dx, dy); d < e.r+0.6 {
				g.damageEnemy(e, g.bd(b))
				b.enemyCD = 0.15
				b.life--
				if d > 0 {
					sp := math.Hypot(b.vx, b.vy)
					b.vx, b.vy = dx/d*sp, dy/d*sp
				}
				return
			}
		}
	}
}

// enemyAreaDamage: explosions and area effects hit enemies too
func (g *Game) enemyAreaDamage(x, y, r, d float64) {
	for _, e := range g.enemies {
		if !e.dead && math.Hypot(e.x-x, e.y-y) < r+e.r {
			g.damageEnemy(e, d)
		}
	}
}

func (g *Game) nextWave() {
	g.arenaWave++
	n := 3 + g.arenaWave*3 + g.floor/4
	for k := 0; k < n; k++ {
		kind := []int{EN_BAT, EN_SLIME}[g.rndN(2)]
		if g.arenaWave == 3 && k == 0 {
			kind = EN_WORM
		}
		g.spawnEnemy(kind, 12)
	}
	g.toast(fmt.Sprintf("Welle %d von 3!", g.arenaWave), cRedL)
	g.bannerEv, g.bannerEvT, g.bannerCol = fmt.Sprintf("WELLE %d", g.arenaWave), 1.8, cRedL
}

func (g *Game) drawEnemies() {
	z := g.zoom
	for _, e := range g.enemies {
		if e.dead || g.w.rev[g.w.idx(int(e.x), int(e.y))] == 0 && e.kind != EN_WORM {
			continue
		}
		sx, sy := g.w2s(e.x, e.y)
		flash := e.hurtT > 0
		if e.elite {
			gr := math.Max(4, 1.5*z) + math.Sin(g.time*8)*1.2
			gc := uint32(cRedL)
			if e.champ != "" {
				gc = cYellow
				gr *= 1.6
			}
			blendCircle(sx, sy, gr, gc, 0.35)
		}
		switch e.kind {
		case EN_BAT:
			r := math.Max(3, 1.0*z)
			body := uint32(0x6a4a8a)
			if flash {
				body = cWhite
			}
			flap := math.Sin(e.t*22) * r * 0.7
			th := int(math.Max(2, z/2))
			for side := -1.0; side <= 1; side += 2 {
				// wing: a fan of short strokes from the body to the tip
				for k := 0.0; k <= 1; k += 0.12 {
					wx := sx + side*(r*0.5+k*r*1.9)
					wy := sy - flap*k - r*0.4*k*k
					h := int(math.Max(1, (1-k)*r*0.9))
					fillRect(int(wx)-th/2, int(wy), th, h, 0x3a2a50)
					fillRect(int(wx)-th/2, int(wy), th, 1, 0x8a6ab0)
				}
			}
			fillCircle(sx, sy, r*0.8+1, cBlack)
			fillCircle(sx, sy, r*0.8, body)
			// ears and eyes
			fillRect(int(sx-r*0.55), int(sy-r*1.05), int(math.Max(1, r*0.3)), int(math.Max(1, r*0.4)), body)
			fillRect(int(sx+r*0.25), int(sy-r*1.05), int(math.Max(1, r*0.3)), int(math.Max(1, r*0.4)), body)
			fillRect(int(sx-r*0.4), int(sy-r*0.2), maxi(1, th/2+1), maxi(1, th/2+1), cRedL)
			fillRect(int(sx+r*0.2), int(sy-r*0.2), maxi(1, th/2+1), maxi(1, th/2+1), cRedL)
		case EN_WORM:
			for k := len(e.seg) - 1; k >= 0; k-- {
				s := e.seg[k]
				if g.w.rev[g.w.idx(int(s[0]), int(s[1]))] == 0 {
					continue
				}
				px, py := g.w2s(s[0], s[1])
				rr := math.Max(1.5, (0.75-float64(k)*0.05)*z)
				c := uint32(0xb08a6a)
				if k%2 == 1 {
					c = 0x8a6a4a
				}
				if flash {
					c = cWhite
				}
				fillCircle(px, py, rr+1, cBlack)
				fillCircle(px, py, rr, c)
			}
			if g.w.rev[g.w.idx(int(e.x), int(e.y))] != 0 {
				r := math.Max(2, 0.85*z)
				c := uint32(0xd8a080)
				if flash {
					c = cWhite
				}
				fillCircle(sx, sy, r+1, cBlack)
				fillCircle(sx, sy, r, c)
				pset(int(sx+math.Cos(e.ang)*r*0.5), int(sy+math.Sin(e.ang)*r*0.5), cBlack)
			}
		case EN_SLIME:
			r := math.Max(2, e.r*z)
			sq := 1 + 0.2*math.Sin(e.t*8)
			c := uint32(0x6ad04a)
			if flash {
				c = cWhite
			}
			fillEllipse(sx, sy+r*0.2, r*sq+1, r/sq+1, cBlack)
			fillEllipse(sx, sy+r*0.2, r*sq, r/sq, c)
			fillEllipse(sx-r*0.3, sy-r*0.1, r*0.25, r*0.2, 0xc0ffa0)
			pset(int(sx-r*0.25), int(sy+r*0.1), cBlack)
			pset(int(sx+r*0.25), int(sy+r*0.1), cBlack)
		case EN_SPIDER:
			r := math.Max(2, e.r*z)
			c := uint32(0x3a3044)
			if flash {
				c = cWhite
			}
			for k := 0; k < 8; k++ {
				a := float64(k)*0.785 + math.Sin(e.t*12+float64(k))*0.15
				line(int(sx), int(sy), int(sx+math.Cos(a)*r*1.7), int(sy+math.Sin(a)*r*1.5), 0x201828)
			}
			fillCircle(sx, sy, r+1, cBlack)
			fillCircle(sx, sy, r, c)
			pset(int(sx-r*0.3), int(sy-r*0.2), cRedL)
			pset(int(sx+r*0.3), int(sy-r*0.2), cRedL)
		case EN_GOLEM:
			r := math.Max(3, e.r*z)
			c := uint32(0x7a6a5a)
			if flash {
				c = cWhite
			}
			fillRect(int(sx-r)-1, int(sy-r)-1, int(2*r)+2, int(2*r)+2, cBlack)
			fillRect(int(sx-r), int(sy-r), int(2*r), int(2*r), c)
			fillRect(int(sx-r), int(sy-r), int(2*r), int(r*0.4), 0x9a8a7a)
			eye := uint32(cOrange)
			if e.st < 0.8 && int(g.time*10)%2 == 0 {
				eye = cRedL
			}
			fillRect(int(sx-r*0.5), int(sy-r*0.3), maxi(1, int(r*0.3)), maxi(1, int(r*0.25)), eye)
			fillRect(int(sx+r*0.2), int(sy-r*0.3), maxi(1, int(r*0.3)), maxi(1, int(r*0.25)), eye)
		}
		if e.champ != "" {
			drawTextC(int(sx)+1, int(sy-e.r*z-13), e.champ, cBlack, 1)
			drawTextC(int(sx), int(sy-e.r*z-14), e.champ, cYellow, 1)
		}
		if e.hp < e.max {
			segBar(int(sx-z), int(sy-e.r*z-5), int(2*z), 1, e.hp/e.max, cRedL, 0)
		}
	}
}
