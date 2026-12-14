package main

import (
	"fmt"
	"math"
)

// Boss fights in the spirit of classic action-sandbox bosses: an arrival
// announcement, phases with a transformation roar, body archetypes with their
// own movement (charging brutes, burrowing worms, heads with hands, guarded
// cores, hopping slimes, twin eyes, hooked plants) and a rotating set of
// telegraphed abilities. All designs are original.

type BossSeg struct {
	x, y, r float64
	hp, max float64
	alive   bool
	mode    int
	st      float64
	tx, ty  float64
	hurt    float64
}

type Minion struct {
	x, y, vx, vy, hp, hurt float64
	r                      float64
	shoot                  bool
	st                     float64
}

var variantNames = []string{"Uralter", "Wütender", "Erwachter", "Verderbter", "Gestählter"}

func containsInt(l []int, v int) bool {
	for _, x := range l {
		if x == v {
			return true
		}
	}
	return false
}

// bossName: name with variant prefix
func (g *Game) bossName(b *Boss) string {
	if b.variant != "" {
		return b.variant + " " + bossDefs[b.kind].name
	}
	return bossDefs[b.kind].name
}

type Boss struct {
	variant          string
	kind, arch, tier int
	ult              bool
	phase, mode      int
	x, y, r, baseR   float64
	ang              float64
	hp, max          float64
	st, atk, anim    float64
	intro, roar      float64
	hurt, slow       float64
	poison, burn     float64
	vx, vy, tx, ty   float64
	nextHand         int
	dead             bool
	timeLeft         float64
	rage             bool
	rageT            float64
	segs             []BossSeg
	mins             []Minion
	hop              float64 // slime: visual height of the current hop
	sigT             float64 // signature attack timer of the archetype
	// abilities
	abil             []int
	abT, ulT         float64
	lastAb           int
	castA            int
	castT, castMax   float64
	castX, castY     float64
	castR            float64
	label            string
	labelT           float64
	dashN            int
	dashT            float64
	dashing          bool
	boostT           float64
	chanSpiral       float64
	chanStorm        float64
	stormRing        float64
	spiralCD         float64
	healT, healDmg   float64
	shieldT, mirrorT float64
	mirrorCD         float64
	freezeT, darkT   float64
	pullT, holeT     float64
	pullX, pullY     float64
	holeX, holeY     float64
	enrageT          float64
}

type Proj struct {
	x, y, vx, vy, life float64
	kind               int    // 0 plain, 1 corrupting, 2 burning, 3 frost
	src                string // what fired it (for the death screen)
	c1, c2             uint32
	hom                float64
	bounce             int
}

// Hazard: a telegraphed impact zone (blinks, then strikes)
type Hazard struct {
	x, y, r, t, max float64
	c               uint32
}

type body struct {
	x, y, r float64
	part    int // -1 core, 0.. segments/hands/eyes, 1000+ minions
}

func (g *Game) bossTier() int { return maxi(0, g.floor/5-1) }

// pickBoss chooses a random boss that has not appeared in this run yet
// (ultimate bosses every 10 levels).
func (g *Game) pickBoss(level int) int {
	pool := normalBosses
	if level%10 == 0 {
		pool = ultBosses
	}
	if g.bossSeen == nil {
		g.bossSeen = map[int]bool{}
	}
	var cand []int
	for _, k := range pool {
		if !g.bossSeen[k] {
			cand = append(cand, k)
		}
	}
	if len(cand) == 0 {
		for _, k := range pool {
			delete(g.bossSeen, k)
		}
		cand = pool
	}
	k := cand[g.rndN(len(cand))]
	g.bossSeen[k] = true
	return k
}

func bossHP(tier int, ult bool) float64 {
	t := float64(tier)
	hp := 470 * math.Pow(1+t, 1.55) * deepGrowth(1.06, maxi(1, tier-2), 18, 0.05)
	if ult {
		hp *= math.Min(1.6, 0.95+0.07*t) // the first ultimate bosses are gentler
	}
	return hp
}

func (g *Game) spawnBoss() {
	k := g.bossKind
	if k < 0 || k >= len(bossDefs) {
		k = g.pickBoss(g.floor)
		g.bossKind = k
	}
	d := bossDefs[k]
	w := g.w
	tier := g.bossTier()
	r := archInfo[d.arch].r
	if d.ult {
		r *= 1.3
	}
	hp := bossHP(tier, d.ult)
	if g.cu(1) {
		hp *= 1.25
	}
	hp *= 1 + 0.15*float64(g.depthCurse())
	hp *= 1 + 0.06*math.Max(0, float64(g.floor-8)) // late stages get much tougher
	if g.tut != nil {
		hp *= 0.8 // the tutorial boss stays gentle
	}
	b := &Boss{kind: k, arch: d.arch, tier: tier, ult: d.ult, x: float64(w.gx) + 0.5, y: float64(w.gy) + 0.5,
		r: r, baseR: r, hp: hp, max: hp, intro: introLen, castA: -1, lastAb: -1,
		timeLeft: 120 + 8*math.Min(float64(tier), 10) + 4*float64(g.ups["bosstime"]), abil: d.abil, abT: 2.5, ulT: 10}
	b.abil = append([]int(nil), d.abil...)
	// late stages: bosses come back as variants with one learned extra ability
	if g.floor >= 11 && !d.ult && g.tut == nil {
		pool := []int{AB_FAN, AB_RING, AB_SPIRAL, AB_RAIN, AB_METEOR, AB_LASER, AB_HOMING, AB_MINES, AB_CROSS, AB_BOUNCE, AB_FIRE, AB_WALLS}
		for tries := 0; tries < 20; tries++ {
			a := pool[g.rndN(len(pool))]
			if !containsInt(b.abil, a) {
				b.abil = append(b.abil, a)
				b.variant = variantNames[g.rndN(len(variantNames))]
				b.hp *= 1.1
				b.max = b.hp
				break
			}
		}
	}
	if d.ult {
		b.timeLeft += 45
		b.ulT = 7
	}
	parts := d.parts
	switch d.arch {
	case A_WORM:
		if parts == 0 {
			parts = 18
		}
		b.ang = -math.Pi / 2
		for i := 0; i < parts; i++ {
			b.segs = append(b.segs, BossSeg{x: b.x, y: b.y + float64(i+1)*2.4, r: 2.6 * r / 3.2, alive: true})
		}
	case A_HANDS:
		if parts == 0 {
			parts = 2
		}
		for i := 0; i < parts; i++ {
			b.segs = append(b.segs, BossSeg{x: b.x, y: b.y, r: 3 * r / 5, hp: hp * 0.15, max: hp * 0.15, alive: true})
		}
	case A_CORE:
		if parts == 0 {
			parts = 4
		}
		for i := 0; i < parts; i++ {
			e := hp * 0.42 / float64(parts)
			b.segs = append(b.segs, BossSeg{x: b.x, y: b.y, r: 3 * r / 7, hp: e, max: e, alive: true})
		}
	case A_TWINS:
		b.segs = append(b.segs, BossSeg{x: b.x + 10, y: b.y, r: r, hp: hp * 0.45, max: hp * 0.45, alive: true})
	case A_PLANT:
		if parts == 0 {
			parts = 3
		}
		for i := 0; i < parts; i++ {
			e := hp * 0.3 / float64(parts)
			b.segs = append(b.segs, BossSeg{x: b.x, y: b.y, r: 1.8, hp: e, max: e, alive: true})
		}
	}
	g.boss = b
	g.toast(d.name+" ist erwacht!", d.col2)
	playSound(sndRoar)
	g.shake = 4
}

func (g *Game) bossBodies() []body {
	b := g.boss
	if b == nil || b.dead {
		return nil
	}
	out := []body{{b.x, b.y, b.r, -1}}
	for i, s := range b.segs {
		if s.alive {
			out = append(out, body{s.x, s.y, s.r, i})
		}
	}
	for i, m := range b.mins {
		out = append(out, body{m.x, m.y, m.r, 1000 + i})
	}
	return out
}

func (g *Game) hitBoss(amt float64) { g.hitPart(-1, amt) }

var guardLost = [NARCH]string{A_HANDS: "Eine Hand zerbricht!", A_CORE: "Ein Auge erlischt!",
	A_TWINS: "Ein Zwilling fällt - der andere tobt!", A_PLANT: "Eine Ranke reißt ab!"}

func (b *Boss) guards() int {
	n := 0
	for _, s := range b.segs {
		if s.alive && s.max > 0 {
			n++
		}
	}
	return n
}

func (g *Game) hitPart(part int, amt float64) {
	b := g.boss
	if b == nil || b.dead || b.intro > 0 {
		return
	}
	amt *= 1 + g.mods.boss
	g.bossDmgAcc += amt
	if part >= 1000 {
		i := part - 1000
		if i < len(b.mins) {
			b.mins[i].hp -= amt
			b.mins[i].hurt = 0.08
		}
		return
	}
	if b.roar > 0 {
		return
	}
	if b.shieldT > 0 {
		if g.rnd() < 0.3 {
			g.burst(b.x, b.y, 2, cWhite, bossDefs[b.kind].col2, 10, 0, 0.3, 2)
		}
		return
	}
	if b.mirrorT > 0 && b.mirrorCD <= 0 {
		b.mirrorCD = 0.18
		g.shootP(b.x, b.y, math.Atan2(g.ly-b.y, g.lx-b.x)+(g.rnd()-0.5)*0.3, 12, 0)
	}
	d := bossDefs[b.kind]
	switch b.arch {
	case A_WORM: // every segment shares the core's health, body hits count half
		if part >= 0 {
			amt *= 0.5
		}
		part = -1
	case A_HANDS, A_CORE, A_TWINS, A_PLANT:
		if part >= 0 {
			s := &b.segs[part]
			s.hp -= amt
			s.hurt = 0.08
			if s.hp <= 0 && s.alive {
				s.alive = false
				g.explode(s.x, s.y, s.r+2, 0, d.col2)
				g.burst(s.x, s.y, 30, cWhite, d.col2, 26, 6, 0.9, 3)
				g.toast(guardLost[b.arch], d.col2)
			}
			return
		}
		if b.guards() > 0 {
			switch b.arch {
			case A_HANDS:
				amt *= 0.4
			case A_CORE:
				amt *= 0.12
			case A_TWINS:
				amt *= 0.5
			case A_PLANT:
				amt *= 0.6
			}
		}
	}
	b.hp -= amt
	b.hurt = 0.08
	if b.healT > 0 {
		b.healDmg += amt
		if b.healDmg > b.max*0.05 {
			b.healT = 0
			g.toast("Regeneration unterbrochen!", cYellow)
		}
	}
	if b.hp <= 0 {
		g.killBoss()
	}
}

func (g *Game) killBoss() {
	b := g.boss
	if b.dead {
		return
	}
	b.dead = true
	g.hitStop(0.15)
	if g.tut == nil && !g.cheated { // the practice boss does not count
		g.stat("boss", 1)
		g.recordBossKill(b.kind)
		if g.meta.Stat["arch"]&(1<<b.arch) == 0 {
			g.meta.Stat["arch"] |= 1 << b.arch
		}
		g.checkAch(EV_BOSS)
	}
	g.slowmo = 1.2
	d := bossDefs[b.kind]
	g.explode(b.x, b.y, b.r+3, 0, d.col)
	for _, s := range b.segs {
		if s.alive {
			g.burst(s.x, s.y, 12, cWhite, d.col, 20, 6, 0.8, 3)
		}
	}
	for k := 0; k < 4; k++ {
		g.ringFx(b.x, b.y, b.r+2+float64(k)*3, d.col2, 1)
	}
	g.burst(b.x, b.y, 90, cWhite, d.col2, 36, 6, 1.4, 4)
	g.shake = 8
	g.hazards, g.projs = nil, nil
	g.toast(d.name+" wurde besiegt!", cYellow)
	if g.door.obj == OBJ_TUTORIAL {
		return
	}
	g.markBoss(b.kind)
	g.levelComplete()
}

func (g *Game) bossAreaDamage(x, y, r, d float64) {
	wormHit := false
	for _, bd := range g.bossBodies() {
		if math.Hypot(bd.x-x, bd.y-y) < r+bd.r {
			if g.boss.arch == A_WORM && bd.part < 1000 {
				if wormHit {
					continue
				}
				wormHit = true
			}
			g.hitPart(bd.part, d)
		}
	}
}

func (g *Game) nearestBody(x, y, maxd float64) (body, bool) {
	best, bd := body{}, 1e18
	for _, b := range g.bossBodies() {
		d := math.Hypot(b.x-x, b.y-y) - b.r
		if d < bd && d < maxd {
			best, bd = b, d
		}
	}
	return best, bd < 1e17
}

func (g *Game) carve(x, y, r float64) {
	w := g.w
	ri := int(r) + 1
	cx, cy := int(x), int(y)
	for yy := -ri; yy <= ri; yy++ {
		for xx := -ri; xx <= ri; xx++ {
			if float64(xx*xx+yy*yy) <= r*r && w.in(cx+xx, cy+yy) {
				i := w.idx(cx+xx, cy+yy)
				if m := w.mat[i]; m != EMPTY && m != BEDROCK && !mats[m].special && m != CORRUPT {
					// special cells (nests, switches, chests, targets) are left
					// alone: removing them silently could make a goal unreachable
					w.mat[i] = EMPTY
					w.rev[i] = 1
					g.paint(i)
				}
			}
		}
	}
}

// fillRock restores rock inside a circle (keeps a pocket around the launcher,
// the boss and the balls so nothing gets stuck)
func (g *Game) fillRock(x, y, r float64, keepL float64) int {
	w := g.w
	ri := int(r) + 1
	cx, cy := int(x), int(y)
	n := 0
	bodies := g.bossBodies()
	for yy := -ri; yy <= ri; yy++ {
	cell:
		for xx := -ri; xx <= ri; xx++ {
			px, py := cx+xx, cy+yy
			if float64(xx*xx+yy*yy) > r*r || px < 1 || py < 1 || px >= w.W-1 || py >= w.H-1 {
				continue
			}
			i := w.idx(px, py)
			if w.mat[i] != EMPTY {
				continue
			}
			fx, fy := float64(px)+0.5, float64(py)+0.5
			if math.Hypot(fx-g.lx, fy-g.ly) < keepL {
				continue
			}
			for _, bd := range bodies {
				if bd.part < 1000 && math.Hypot(fx-bd.x, fy-bd.y) < bd.r+1.5 {
					continue cell
				}
			}
			for _, bl := range g.balls {
				if math.Abs(fx-bl.x) < 1.5 && math.Abs(fy-bl.y) < 1.5 {
					continue cell
				}
			}
			m := uint8(STONE)
			if g.rnd() < 0.25 {
				m = HARD
			}
			w.mat[i] = m
			w.hp[i] = float32(mats[m].hp * w.hpMult)
			w.rev[i] = 1
			g.paint(i)
			n++
		}
	}
	return n
}

func (g *Game) bossSpd() float64 {
	s := 0.7 + 0.1*math.Min(float64(g.bossTier()), 13) // projectile and charge speed
	if b := g.boss; b != nil && b.enrageT > 0 {
		s *= 1.35
	}
	return s
}

func (g *Game) shootP(x, y, a, s float64, kind int) *Proj {
	// the first bosses leave gaps in their patterns (60% of the bullets for the
	// first boss, the full pattern from the fourth on)
	keep := 0.6 + 0.14*float64(g.bossTier())
	if b := g.boss; b != nil && b.ult && b.tier < 4 {
		keep -= 0.15 // the first ultimate bosses already fire a lot of patterns
	}
	if keep < 1 && g.rnd() > keep {
		return &Proj{}
	}
	s *= g.bossSpd()
	c1, c2 := uint32(cWhite), uint32(cRedL)
	if b := g.boss; b != nil {
		d := bossDefs[b.kind]
		c1, c2 = mix(d.col2, cWhite, 0.4), d.col2
		if lum(c2) < 0.25 {
			c2 = d.col
		}
	}
	switch kind {
	case 1:
		c1, c2 = 0xe080e0, cPurple
	case 2:
		c1, c2 = cYellow, cOrange
	case 3:
		c1, c2 = cWhite, 0x80c8ff
	}
	g.projs = append(g.projs, Proj{x: x, y: y, vx: math.Cos(a) * s, vy: math.Sin(a) * s, life: 7, kind: kind, c1: c1, c2: c2})
	return &g.projs[len(g.projs)-1]
}

func (g *Game) spawnHazard(x, y, r, delay float64) {
	if len(g.hazards) > 260 {
		return
	}
	c := uint32(cOrange)
	if b := g.boss; b != nil {
		c = bossDefs[b.kind].col2
	}
	g.hazards = append(g.hazards, Hazard{x, y, r, delay, delay, c})
}

func (g *Game) updateHazards(dt float64) {
	out := g.hazards[:0]
	hit := false
	for _, h := range g.hazards {
		h.t -= dt
		if h.t > 0 {
			out = append(out, h)
			continue
		}
		g.ringFx(h.x, h.y, h.r, h.c, 0)
		if len(g.parts) < 1200 {
			g.burst(h.x, h.y, 10, cWhite, h.c, h.r*7, 8, 0.5, 3)
		}
		g.carve(h.x, h.y, h.r*0.6)
		g.shake = math.Max(g.shake, 2.5)
		playSoundV(sndBoom, 0.4, 1.2)
		if !hit && math.Hypot(g.lx-h.x, g.ly-h.y) < h.r+0.8 {
			hit = true
		}
	}
	g.hazards = out
	cause := "Einschlag"
	if g.boss != nil && !g.boss.dead {
		cause = "Einschlag von " + bossDefs[g.boss.kind].name
	} else if len(g.enemies) > 0 {
		cause = "Stampfer eines Felsgolems"
	}
	if hit && g.hurt(cause) {
		g.hazards = nil
	}
}

func moveTo(x, y, tx, ty, spd, dt float64) (float64, float64) {
	dx, dy := tx-x, ty-y
	d := math.Hypot(dx, dy)
	if d < 0.01 {
		return x, y
	}
	st := math.Min(d, spd*dt)
	return x + dx/d*st, y + dy/d*st
}

func (g *Game) clampToWorld(x, y, m float64) (float64, float64) {
	return clampf(x, m, float64(g.w.W)-m), clampf(y, m, float64(g.w.H)-m)
}

func (g *Game) updateBoss(dt float64) {
	b := g.boss
	if b.dead {
		return
	}
	d := bossDefs[b.kind]
	b.anim += dt
	b.hurt -= dt
	b.slow -= dt
	b.st += dt
	b.labelT -= dt
	b.mirrorCD -= dt
	for i := range b.segs {
		b.segs[i].hurt -= dt
	}
	if b.intro <= 0 {
		g.bossFightT += dt
	}
	if b.intro > 0 {
		b.intro -= dt
		if g.rnd() < 0.6 {
			g.burst(b.x, b.y, 2, cWhite, d.col2, 18, 0, 0.5, 3)
		}
		return
	}
	if b.poison > 0 {
		b.hp -= b.poison * dt * 4
		b.poison = math.Max(0, b.poison-dt*1.5)
	}
	if b.burn > 0 {
		b.hp -= b.burn * dt * 5
		b.burn = math.Max(0, b.burn-dt*2)
	}
	if b.healT > 0 {
		b.healT -= dt
		b.hp = math.Min(b.max, b.hp+b.max*0.025*dt)
		if g.rnd() < 0.5 {
			g.burst(b.x+(g.rnd()-0.5)*b.r*2, b.y+b.r*0.5, 1, cGreen, 0x9aff9a, 4, -8, 0.6, 3)
		}
	}
	if b.hp <= 0 {
		g.killBoss()
		return
	}
	// pace grows with every boss; melee bosses are noticeably faster
	spdMul := 0.95 + 0.4*math.Min(float64(b.tier), 4)/4
	switch b.arch {
	case A_BEAST, A_WORM, A_SLIME, A_EYE, A_HANDS:
		spdMul *= 1.3
	}
	if g.dm(DM_BOSS) {
		spdMul *= 1.25
	}
	if b.slow > 0 {
		spdMul *= 0.4
	}
	if b.enrageT > 0 {
		b.enrageT -= dt
		spdMul *= 1.5
	}
	// time window: when it runs out the boss goes berserk and drains hearts
	b.timeLeft -= dt
	if b.timeLeft <= 0 {
		if !b.rage {
			b.rage = true
			b.rageT = 0
			g.shake = 6
			g.toast("Zeit abgelaufen - "+d.name+" gerät in Raserei!", cRedL)
			playSound(sndHurt)
		}
		spdMul *= 1.6
		b.rageT += dt
		if b.rageT >= 8 {
			b.rageT = 0
			g.invuln = 0
			if g.hurt("Die Raserei zehrt an dir!") {
				return
			}
		}
	}
	// phase transition with a roar
	if b.phase == 0 {
		trig := b.hp < b.max*0.5
		if b.arch == A_CORE {
			trig = b.guards() == 0
		}
		if trig {
			b.phase = 1
			b.roar = 1.4
			g.hitStop(0.12)
			b.mode, b.st, b.dashN, b.dashing = 0, 0, 0, false
			b.castA = -1
			g.shake = 7
			g.ringFx(b.x, b.y, b.r+6, d.col2, 1)
			g.burst(b.x, b.y, 50, cWhite, d.col2, 30, 0, 1, 3)
			g.toast(d.name+" verwandelt sich!", cRedL)
			playSound(sndRoar)
		}
	}
	if b.roar > 0 {
		b.roar -= dt
		g.shake = math.Max(g.shake, 2)
		return
	}
	aim := math.Atan2(g.ly-b.y, g.lx-b.x)
	g.updateAbilities(b, dt, spdMul)
	if g.st != ST_PLAY {
		return
	}
	// archetype movement (a running charge overrides it)
	if !(b.dashN > 0 && b.arch != A_WORM) {
		switch b.arch {
		case A_BEAST, A_EYE:
			g.bossBeast(b, dt, aim, spdMul)
		case A_WORM:
			g.bossWorm(b, dt, spdMul)
		case A_HANDS:
			g.bossHands(b, dt, aim, spdMul)
		case A_CORE:
			g.bossCore(b, dt, aim, spdMul)
		case A_SLIME:
			g.bossSlime(b, dt, aim, spdMul)
		case A_TWINS:
			g.bossTwins(b, dt, aim, spdMul)
		case A_PLANT:
			g.bossPlant(b, dt, aim, spdMul)
		}
	} else {
		g.updateHands(b, dt, spdMul)
	}
	if g.st != ST_PLAY {
		return
	}
	// minions chase the launcher (some keep distance and shoot)
	keep := b.mins[:0]
	for _, m := range b.mins {
		m.hurt -= dt
		if m.hp <= 0 {
			g.burst(m.x, m.y, 10, cWhite, d.col2, 14, 6, 0.5, 2)
			continue
		}
		dist := math.Hypot(g.lx-m.x, g.ly-m.y)
		a := math.Atan2(g.ly-m.y, g.lx-m.x) + math.Sin(b.anim*3+m.vx)*0.6
		sp := 7.0
		if m.shoot {
			m.st += dt
			if dist < 12 {
				a += math.Pi * 0.6
			}
			sp = 5
			if m.st > 2.2 {
				m.st = 0
				g.shootP(m.x, m.y, math.Atan2(g.ly-m.y, g.lx-m.x), 11, 0)
			}
		}
		m.x += math.Cos(a) * sp * spdMul * dt
		m.y += math.Sin(a) * sp * spdMul * dt
		m.x, m.y = g.clampToWorld(m.x, m.y, 2)
		if dist < m.r+0.5 {
			g.burst(m.x, m.y, 10, cWhite, d.col2, 14, 0, 0.5, 2)
			if g.hurt("Ein Diener hat dich erwischt!") {
				return
			}
			continue
		}
		keep = append(keep, m)
	}
	b.mins = keep
	// body contact
	for _, bd := range g.bossBodies() {
		if bd.part < 1000 && math.Hypot(bd.x-g.lx, bd.y-g.ly) < bd.r+1.3 {
			// only real attacks hurt; touching a resting boss just pushes you away
			if msg := b.attacking(bd.part); msg != "" {
				if g.hurt(fmt.Sprintf(msg, d.name)) {
					return
				}
			}
			a := math.Atan2(g.ly-bd.y, g.lx-bd.x)
			g.dashDX, g.dashDY, g.dashT = math.Cos(a), math.Sin(a), 0.22
			return
		}
	}
}

func (g *Game) spawnMinions(b *Boss, n int, shoot bool) {
	for k := 0; k < n && len(b.mins) < 12; k++ {
		a := g.rnd() * 6.283
		hp := 18 * (1 + 0.5*float64(b.tier))
		r := 1.3
		if shoot {
			hp *= 0.7
			r = 1.6
		}
		b.mins = append(b.mins, Minion{x: b.x + math.Cos(a)*b.r, y: b.y + math.Sin(a)*b.r, vx: g.rnd() * 6, hp: hp, r: r, shoot: shoot, st: g.rnd() * 2})
	}
}

// ---------------- abilities ----------------

func (g *Game) updateAbilities(b *Boss, dt, sm float64) {
	d := bossDefs[b.kind]
	b.shieldT -= dt
	b.mirrorT -= dt
	b.freezeT -= dt
	b.darkT -= dt
	b.boostT -= dt
	// pulls on balls are applied in the ball loop via bossBallFx
	if b.pullT > 0 {
		b.pullT -= dt
		b.pullX, b.pullY = b.x, b.y
	}
	if b.holeT > 0 {
		b.holeT -= dt
		if g.rnd() < 0.8 {
			a := g.rnd() * 6.283
			g.parts = append(g.parts, Part{b.holeX + math.Cos(a)*7, b.holeY + math.Sin(a)*7, -math.Cos(a) * 9, -math.Sin(a) * 9, 0.7, 0.7, 0, 2, d.col2, cBlack})
		}
	}
	// channelled bullet patterns
	if b.chanSpiral > 0 || b.chanStorm > 0 {
		b.chanSpiral -= dt
		b.chanStorm -= dt
		b.spiralCD -= dt
		if b.spiralCD <= 0 {
			b.spiralCD = 0.11
			arms := 2 + b.phase
			if b.chanStorm > 0 {
				arms = 4
				b.spiralCD = 0.08
			}
			for k := 0; k < arms; k++ {
				g.shootP(b.x, b.y, b.anim*2.4+float64(k)*6.283/float64(arms), 9, 0)
				if b.chanStorm > 0 {
					g.shootP(b.x, b.y, -b.anim*2.0+float64(k)*6.283/float64(arms), 7, 0)
				}
			}
		}
		if b.chanStorm > 0 {
			b.stormRing -= dt
			if b.stormRing <= 0 {
				b.stormRing = 0.7
				for k := 0; k < 14; k++ {
					g.shootP(b.x, b.y, float64(k)*0.4488+b.anim, 8, 0)
				}
			}
		}
	}
	// charges (several dashes with a wind-up)
	if b.dashN > 0 && b.arch != A_WORM {
		b.dashT -= dt
		if !b.dashing {
			if b.dashT <= 0 {
				a := math.Atan2(g.ly-b.y, g.lx-b.x)
				s := 30 * sm * g.bossSpd()
				b.vx, b.vy = math.Cos(a)*s, math.Sin(a)*s
				b.dashing, b.dashT = true, 0.5
				playSoundV(sndRoar, 0.3, 1.5)
			}
		} else {
			b.x += b.vx * dt
			b.y += b.vy * dt
			b.x, b.y = g.clampToWorld(b.x, b.y, b.r+1)
			g.carve(b.x, b.y, b.r)
			if g.rnd() < 0.8 {
				g.burst(b.x, b.y, 2, d.col2, d.col, 10, 0, 0.4, 3)
			}
			if b.dashT <= 0 {
				b.dashing = false
				b.dashN--
				b.dashT = 0.5
			}
		}
	}
	// casting
	if b.castA >= 0 {
		b.castT -= dt
		if isUlt(b.castA) {
			g.shake = math.Max(g.shake, 1)
		}
		if b.castT <= 0 {
			a := b.castA
			b.castA = -1
			g.execAbility(b, a)
		}
		return
	}
	if len(b.abil) == 0 || b.chanStorm > 0 || b.dashN > 0 {
		return
	}
	cd := math.Max(0.8, 2.1*math.Pow(0.96, float64(b.tier))) * (1 - 0.25*float64(b.phase))
	if g.cu(6) {
		cd *= 0.85
	}
	cd *= math.Max(0.7, 1-0.02*math.Max(0, float64(g.floor-8))) // late bosses attack more often
	if b.enrageT > 0 {
		cd *= 0.6
	}
	if b.ult {
		cd *= 0.85
	}
	b.abT -= dt * sm
	b.ulT -= dt * sm
	if b.abT > 0 {
		return
	}
	b.abT = cd
	var normal, ults []int
	for _, a := range b.abil {
		if isUlt(a) {
			ults = append(ults, a)
		} else if a != b.lastAb || len(b.abil) <= 2 {
			normal = append(normal, a)
		}
	}
	var a int
	switch {
	case len(ults) > 0 && b.ulT <= 0:
		a = ults[g.rndN(len(ults))]
		b.ulT = 15 - 3*float64(b.phase)
		if b.ult {
			b.ulT = math.Max(9, 15-1.5*float64(b.tier)) - 2*float64(b.phase)
		}
	case len(normal) > 0:
		a = normal[g.rndN(len(normal))]
	default:
		return
	}
	b.lastAb = a
	b.castA = a
	b.castMax = 0.55
	if isUlt(a) {
		b.castMax = 2.4
		playSound(sndRoar)
	}
	b.castT = b.castMax
	b.castX, b.castY = g.lx, g.ly
	b.castR = 0
	if a == U_RESTORE {
		b.castR = math.Min(13+0.6*float64(b.tier), 22)
	}
	b.label, b.labelT = abilDefs[a].name, b.castMax+1.0
}

func (g *Game) execAbility(b *Boss, a int) {
	aim := math.Atan2(g.ly-b.y, g.lx-b.x)
	ph := b.phase
	tx, ty := b.castX, b.castY
	switch a {
	case AB_FAN:
		n := 5 + ph*2
		for k := 0; k < n; k++ {
			g.shootP(b.x, b.y, aim+(float64(k)-float64(n-1)/2)*0.17, 13, 0)
		}
	case AB_RING:
		n := 12 + 4*ph
		for k := 0; k < n; k++ {
			g.shootP(b.x, b.y, b.anim+float64(k)*6.283/float64(n), 9, 0)
		}
	case AB_SPIRAL:
		b.chanSpiral = 2.6
	case AB_RAIN:
		for k := 0; k < 8+4*ph; k++ {
			x := g.lx + (g.rnd()-0.5)*22
			p := g.shootP(x, g.ly-18-g.rnd()*6, math.Pi/2+(g.rnd()-0.5)*0.2, 11, 0)
			p.life = 4
		}
	case AB_METEOR:
		for k := 0; k < 3+ph; k++ {
			ox, oy := 0.0, 0.0
			if k > 0 {
				an := g.rnd() * 6.283
				ox, oy = math.Cos(an)*(4+g.rnd()*6), math.Sin(an)*(4+g.rnd()*6)
			}
			g.spawnHazard(g.lx+ox, g.ly+oy, 3.3, 1.2)
		}
	case AB_LASER:
		a2 := math.Atan2(ty-b.y, tx-b.x)
		for t := b.r + 1; t < 60; t += 2.2 {
			x, y := b.x+math.Cos(a2)*t, b.y+math.Sin(a2)*t
			if !g.w.in(int(x), int(y)) {
				break
			}
			g.spawnHazard(x, y, 1.7, 0.9+t*0.006)
		}
	case AB_CHARGE:
		b.resetHop()
		if b.arch == A_WORM {
			b.boostT = 2.5
		} else {
			b.dashN, b.dashT, b.dashing = 2+ph, 0.45, false
		}
	case AB_SUMMON:
		g.spawnMinions(b, 3+ph, false)
		g.ringFx(b.x, b.y, b.r+2, bossDefs[b.kind].col2, 1)
	case AB_SWEEP:
		// long-reaching melee: lunge forward and strike in a wide arc
		dist := math.Hypot(g.lx-b.x, g.ly-b.y)
		lunge := math.Max(0, dist-b.r-10) * 0.6
		b.x, b.y = g.clampToWorld(b.x+math.Cos(aim)*lunge, b.y+math.Sin(aim)*lunge, b.r+1)
		g.carve(b.x, b.y, b.r)
		reach := b.r + 15 + 2*float64(ph)
		for an := -1.0; an <= 1.0; an += 0.25 {
			for t := b.r + 2; t < reach; t += 3 {
				g.spawnHazard(b.x+math.Cos(aim+an)*t, b.y+math.Sin(aim+an)*t, 2.1, 0.8)
			}
		}
	case AB_SLAM:
		for k, rr := range []float64{5, 9, 13, 17} {
			n := int(2 * math.Pi * rr / 3.6)
			for i := 0; i < n; i++ {
				an := float64(i) * 6.283 / float64(n)
				g.spawnHazard(b.x+math.Cos(an)*(rr+b.r*0.5), b.y+math.Sin(an)*(rr+b.r*0.5), 1.9, 0.6+0.3*float64(k))
			}
		}
	case AB_HOMING:
		for k := 0; k < 4+ph; k++ {
			p := g.shootP(b.x, b.y, aim+(float64(k)-1.5)*0.6, 7, 0)
			p.hom, p.life = 2.4, 5
		}
	case AB_MINES:
		for k := 0; k < 6+2*ph; k++ {
			an := g.rnd() * 6.283
			r := 3 + g.rnd()*12
			g.spawnHazard(g.lx+math.Cos(an)*r, g.ly+math.Sin(an)*r, 2.6, 2.6+g.rnd()*0.8)
		}
	case AB_CORRUPT:
		w := g.w
		for k := 0; k < 50+20*ph; k++ {
			an, r := g.rnd()*6.283, 5+g.rnd()*9 // never right on top of the player
			x, y := int(g.lx+math.Cos(an)*r), int(g.ly+math.Sin(an)*r)
			if w.in(x, y) {
				g.corrupt(w.idx(x, y))
			}
		}
		for k := 0; k < 5; k++ {
			g.shootP(b.x, b.y, aim+(float64(k)-2)*0.2, 10, 1)
		}
	case AB_FIRE:
		for k := 0; k < 9; k++ {
			g.shootP(b.x, b.y, aim+(float64(k)-4)*0.14, 12, 2)
		}
		w := g.w
		for k := 0; k < 30; k++ {
			an, r := g.rnd()*6.283, 2+g.rnd()*8
			x, y := int(g.lx+math.Cos(an)*r), int(g.ly+math.Sin(an)*r)
			if w.in(x, y) {
				g.ignite(w.idx(x, y), 4)
			}
		}
	case AB_TELE:
		if b.arch == A_WORM {
			for k := 0; k < 7; k++ {
				g.shootP(b.x, b.y, aim+(float64(k)-3)*0.2, 14, 0)
			}
			return
		}
		b.resetHop()
		g.burst(b.x, b.y, 30, cWhite, bossDefs[b.kind].col2, 22, 0, 0.6, 3)
		an := g.rnd() * 6.283
		b.x, b.y = g.clampToWorld(g.lx+math.Cos(an)*17, g.ly+math.Sin(an)*13, b.r+3)
		g.carve(b.x, b.y, b.r)
		g.ringFx(b.x, b.y, b.r+3, bossDefs[b.kind].col2, 1)
		for k := 0; k < 8+2*ph; k++ {
			g.shootP(b.x, b.y, float64(k)*6.283/float64(8+2*ph), 9, 0)
		}
	case AB_SHIELD:
		b.shieldT = 3
	case AB_FREEZE:
		b.freezeT = 4
		for k := 0; k < 8; k++ {
			g.shootP(b.x, b.y, aim+(float64(k)-3.5)*0.25, 10, 3)
		}
	case AB_PULL:
		b.pullT, b.pullX, b.pullY = 3.5, b.x, b.y
	case AB_CLONES:
		g.spawnMinions(b, 2+ph, true)
	case AB_DARK:
		b.darkT = 5.5
	case AB_WALLS:
		for k := 0; k < 2+ph; k++ {
			an := g.rnd() * 6.283
			cx, cy := g.lx+math.Cos(an)*7, g.ly+math.Sin(an)*7
			pa := an + math.Pi/2
			for t := -6.0; t <= 6; t += 0.7 {
				g.fillRock(cx+math.Cos(pa)*t, cy+math.Sin(pa)*t, 1.2, 3.5)
			}
		}
	case AB_HEAL:
		b.healT, b.healDmg = 3.5, 0
	case AB_CROSS:
		for t := -26.0; t <= 26; t += 2.4 {
			if math.Abs(t) < 0.1 {
				continue
			}
			g.spawnHazard(tx+t, ty, 1.5, 1.1)
			g.spawnHazard(tx, ty+t, 1.5, 1.1)
		}
		g.spawnHazard(tx, ty, 1.8, 1.1)
	case AB_BOUNCE:
		for k := 0; k < 6+2*ph; k++ {
			p := g.shootP(b.x, b.y, aim+(float64(k)-3)*0.3, 12, 0)
			p.bounce, p.life = 3, 6
		}
	// ---- ultimates ----
	case U_RESTORE:
		n := g.fillRock(tx, ty, b.castR, 3.5)
		g.shake = 8
		g.ringFx(tx, ty, b.castR, bossDefs[b.kind].col2, 1)
		playSound(sndBoom)
		if n > 0 {
			g.toast("Die Höhle schließt sich wieder!", cRedL)
		}
	case U_STORM:
		b.chanStorm, b.stormRing = 4, 0
	case U_ENRAGE:
		b.enrageT = 8
		g.ringFx(b.x, b.y, b.r+4, cRedL, 1)
	case U_HOLE:
		b.holeT, b.holeX, b.holeY = 5, tx, ty
	case U_STARFALL:
		for k := 0; k < 22+4*ph; k++ {
			x := g.lx + (g.rnd()-0.5)*60
			y := g.ly + (g.rnd()-0.5)*40
			g.spawnHazard(x, y, 3, 0.8+g.rnd()*2.8)
		}
		for k := 0; k < 4; k++ {
			g.spawnHazard(g.lx, g.ly, 3, 1+float64(k)*0.8)
		}
	case U_PRISON:
		for k, rr := range []float64{10, 6} {
			gap := g.rnd() * 6.283
			n := int(2 * math.Pi * rr / 2.4)
			for i := 0; i < n; i++ {
				an := float64(i) * 6.283 / float64(n)
				if math.Abs(math.Remainder(an-gap, 2*math.Pi)) < 0.55 {
					continue
				}
				g.spawnHazard(tx+math.Cos(an)*rr, ty+math.Sin(an)*rr, 1.8, 1.3+0.9*float64(k))
			}
		}
		g.spawnHazard(tx, ty, 2.6, 2.4)
	case U_FLOOD:
		w := g.w
		for k := 0; k < 260; k++ {
			an, r := g.rnd()*6.283, 6+g.rnd()*20
			x, y := int(g.lx+math.Cos(an)*r), int(g.ly+math.Sin(an)*r)
			if w.in(x, y) {
				g.corrupt(w.idx(x, y))
			}
		}
		g.toast("Die Fäulnis flutet die Arena!", cPink)
	case U_SPLIT:
		for k := 0; k < 2; k++ {
			if len(b.mins) >= 12 {
				break
			}
			an := g.rnd() * 6.283
			b.mins = append(b.mins, Minion{x: b.x + math.Cos(an)*b.r, y: b.y + math.Sin(an)*b.r, hp: b.max * 0.06, r: b.r * 0.5, shoot: true})
		}
	case U_TIME:
		steal := math.Min(12, math.Max(0, b.timeLeft-5))
		b.timeLeft -= steal
		g.toast(fmt.Sprintf("%s raubt dir %.0f Sekunden!", bossDefs[b.kind].name, steal), cRedL)
		for k := 0; k < 10; k++ {
			g.shootP(b.x, b.y, float64(k)*0.628, 10, 0)
		}
	case U_MIRROR:
		b.mirrorT = 4.5
	}
}

// bossBallFx: slow, pull and black-hole effects on the player's balls
func (g *Game) bossBallFx(bl *Ball, dt float64) float64 {
	b := g.boss
	if b == nil || b.dead {
		return dt
	}
	if b.pullT > 0 {
		dx, dy := b.pullX-bl.x, b.pullY-bl.y
		dd := math.Max(3, math.Hypot(dx, dy))
		f := 40 / dd
		bl.vx += dx / dd * f * dt * 6
		bl.vy += dy / dd * f * dt * 6
	}
	if b.holeT > 0 {
		dx, dy := b.holeX-bl.x, b.holeY-bl.y
		dd := math.Hypot(dx, dy)
		if dd < 22 {
			bl.vx += dx / math.Max(dd, 1) * 50 * dt
			bl.vy += dy / math.Max(dd, 1) * 50 * dt
		}
		if dd < 3.5 {
			bl.life -= 8 * dt
		}
	}
	if b.freezeT > 0 {
		return dt * 0.5
	}
	return dt
}

// ---------------- archetype movement ----------------

// Beast / Eye: hovers around the launcher and spits a short volley;
// in phase 2 charges on its own between abilities.
func (g *Game) bossBeast(b *Boss, dt, aim, sm float64) {
	tx := g.lx + math.Sin(b.anim*0.8)*12
	ty := g.ly - 13
	if b.arch == A_EYE {
		tx, ty = g.lx+math.Cos(b.anim*0.6)*16, g.ly+math.Sin(b.anim*0.6)*9-6
	}
	tx, ty = g.clampToWorld(tx, ty, b.r+2)
	b.x, b.y = moveTo(b.x, b.y, tx, ty, 8*sm, dt)
	b.vx, b.vy = tx-b.x, ty-b.y
	b.sigT += dt * sm
	iv := 2.4 - 0.6*float64(b.phase)
	if b.sigT > iv {
		b.sigT = 0
		for k := -1; k <= 1; k++ {
			g.shootP(b.x, b.y, aim+float64(k)*0.3, 11, 0)
		}
		if b.phase == 1 && g.rnd() < 0.35 && b.castA < 0 {
			b.dashN, b.dashT, b.dashing = 1, 0.45, false
		}
	}
}

// Worm: passes through the launcher, then swings away; segments fire shards
func (g *Game) bossWorm(b *Boss, dt, sm float64) {
	spd, turn := 13.0, 2.2
	if b.phase == 1 {
		spd, turn = 18, 3.0
	}
	if b.boostT > 0 {
		spd *= 1.7
		turn *= 1.3
	}
	spd *= sm
	if b.mode == 0 {
		b.tx, b.ty = g.lx, g.ly
		if math.Hypot(b.x-g.lx, b.y-g.ly) < 5 {
			b.mode, b.st = 1, 0
			a := b.ang
			b.tx, b.ty = g.clampToWorld(b.x+math.Cos(a)*30, b.y+math.Sin(a)*30, 6)
		}
	} else if b.st > 2.2 {
		b.mode = 0
	}
	want := math.Atan2(b.ty-b.y, b.tx-b.x)
	da := math.Remainder(want-b.ang, 2*math.Pi)
	b.ang += clampf(da, -turn*dt, turn*dt) + math.Sin(b.anim*4)*0.6*dt
	b.x += math.Cos(b.ang) * spd * dt
	b.y += math.Sin(b.ang) * spd * dt
	if b.x < b.r+2 || b.x > float64(g.w.W)-b.r-2 || b.y < b.r+2 || b.y > float64(g.w.H)-b.r-2 {
		b.ang += math.Pi * 0.6
		b.x, b.y = g.clampToWorld(b.x, b.y, b.r+2)
	}
	g.carve(b.x, b.y, b.r+0.5)
	px, py := b.x, b.y
	gap := 2.4 * b.r / 3.2
	for i := range b.segs {
		s := &b.segs[i]
		dx, dy := s.x-px, s.y-py
		dd := math.Hypot(dx, dy)
		if dd > gap {
			s.x, s.y = px+dx/dd*gap, py+dy/dd*gap
		}
		if i%3 == 0 {
			g.carve(s.x, s.y, s.r)
		}
		px, py = s.x, s.y
	}
	b.sigT += dt * sm
	iv := 2.6 - 0.8*float64(b.phase)
	if b.sigT > iv {
		b.sigT = 0
		for k := 0; k < 2+b.phase*2; k++ {
			s := b.segs[g.rndN(len(b.segs))]
			g.shootP(s.x, s.y, math.Atan2(g.ly-s.y, g.lx-s.x)+(g.rnd()-0.5)*0.3, 14, 0)
		}
	}
}

// Hands: hovering head; the hands slam down on the launcher in turn
func (g *Game) bossHands(b *Boss, dt, aim, sm float64) {
	tx, ty := g.clampToWorld(g.lx+math.Sin(b.anim*0.6)*8, g.ly-15, b.r+2)
	b.x, b.y = moveTo(b.x, b.y, tx, ty, 7*sm, dt)
	if b.phase == 1 {
		b.sigT += dt * sm
		if b.sigT > 3.5 {
			b.sigT = 0
			n := 10
			for k := 0; k < n; k++ {
				g.shootP(b.x, b.y, b.anim+float64(k)*6.283/float64(n), 9, 0)
			}
		}
	}
	g.updateHands(b, dt, sm)
}

func (g *Game) updateHands(b *Boss, dt, sm float64) {
	if b.arch != A_HANDS {
		return
	}
	n := len(b.segs)
	for i := range b.segs {
		h := &b.segs[i]
		if !h.alive {
			continue
		}
		side := float64(i%2*2 - 1)
		row := float64(i / 2)
		rx, ry := b.x+side*(b.r+4+row*3), b.y+4-row*7+math.Sin(b.anim*2+float64(i))*1.5
		h.st += dt
		switch h.mode {
		case 0:
			h.x, h.y = moveTo(h.x, h.y, rx, ry, 16*sm, dt)
		case 1: // rise above the launcher
			h.x, h.y = moveTo(h.x, h.y, h.tx, h.ty-10, 18*sm, dt)
			if h.st > 0.8 {
				h.mode, h.st = 2, 0
				h.tx, h.ty = g.lx, g.ly
			}
		case 2: // slam
			h.x, h.y = moveTo(h.x, h.y, h.tx, h.ty, 34*sm, dt)
			g.carve(h.x, h.y, h.r)
			if math.Hypot(h.x-h.tx, h.y-h.ty) < 0.5 || h.st > 0.6 {
				g.ringFx(h.x, h.y, 4, bossDefs[b.kind].col2, 1)
				g.burst(h.x, h.y, 16, cYellow, cGrey2, 18, 20, 0.6, 3)
				g.shake = math.Max(g.shake, 3)
				h.mode, h.st = 3, 0
			}
		case 3:
			h.x, h.y = moveTo(h.x, h.y, rx, ry, 12*sm, dt)
			if h.st > 0.8 {
				h.mode = 0
			}
		}
	}
	b.tx += dt * sm
	if b.tx > (2.4-0.6*float64(b.phase))*2/float64(maxi(n, 2)) {
		b.tx = 0
		for tries := 0; tries < n; tries++ {
			b.nextHand = (b.nextHand + 1) % n
			h := &b.segs[b.nextHand]
			if h.alive && h.mode == 0 {
				h.mode, h.st = 1, 0
				h.tx, h.ty = g.lx, g.ly
				return
			}
		}
	}
}

// Core: drifts slowly, orbiting eyes fire aimed shots; phase 2 bullet stream
func (g *Game) bossCore(b *Boss, dt, aim, sm float64) {
	if b.phase == 0 {
		tx, ty := g.clampToWorld(g.lx+math.Cos(b.anim*0.3)*20, g.ly+math.Sin(b.anim*0.3)*6+14, b.r+3)
		b.x, b.y = moveTo(b.x, b.y, tx, ty, 3*sm, dt)
	} else {
		b.sigT += dt * sm
		if b.sigT > 0.2 {
			b.sigT = 0
			g.shootP(b.x, b.y, b.anim*2.2, 10, 0)
			g.shootP(b.x, b.y, b.anim*2.2+math.Pi, 10, 0)
		}
		tx, ty := g.clampToWorld(g.lx+math.Cos(b.anim*0.5)*18, g.ly+math.Sin(b.anim*0.5)*12, b.r+3)
		b.x, b.y = moveTo(b.x, b.y, tx, ty, 5*sm, dt)
	}
	n := len(b.segs)
	for i := range b.segs {
		e := &b.segs[i]
		if !e.alive {
			continue
		}
		a := b.anim*0.8 + float64(i)*2*math.Pi/float64(n)
		e.x, e.y = b.x+math.Cos(a)*(b.r+4), b.y+math.Sin(a)*(b.r+4)
		e.st += dt * sm
		if e.st > 2.8+float64(i)*0.2 {
			e.st = 0
			g.shootP(e.x, e.y, math.Atan2(g.ly-e.y, g.lx-e.x), 20, 0)
		}
	}
}

// Slime: squashes, then hops onto the launcher; landing sends a shockwave.
// Shrinks as it loses health and drops little slimes in phase 2.
func (g *Game) bossSlime(b *Boss, dt, aim, sm float64) {
	b.r = b.baseR * (0.6 + 0.4*b.hp/b.max)
	switch b.mode {
	case 0: // squash
		wait := 0.9 - 0.3*float64(b.phase)
		if b.st > wait/sm {
			b.mode, b.st = 1, 0
			b.vx, b.vy = b.x, b.y
			tx, ty := g.lx+(g.rnd()-0.5)*6, g.ly-2
			b.tx, b.ty = g.clampToWorld(tx, ty, b.r+1)
		}
	case 1: // hop (parabolic arc, drawn with height)
		dur := 0.75 / sm
		f := math.Min(1, b.st/dur)
		b.x = b.vx + (b.tx-b.vx)*f
		b.y = b.vy + (b.ty-b.vy)*f
		b.hop = math.Sin(f*math.Pi) * 8
		if f >= 1 {
			b.hop = 0
			b.mode, b.st = 0, 0
			g.carve(b.x, b.y, b.r+1)
			g.shake = math.Max(g.shake, 4)
			g.ringFx(b.x, b.y, b.r+3, bossDefs[b.kind].col2, 1)
			playSoundV(sndBoom, 0.6, 0.8)
			n := 8 + 4*b.phase
			for k := 0; k < n; k++ {
				g.shootP(b.x, b.y, float64(k)*6.283/float64(n), 8, 0)
			}
			if b.phase == 1 && g.rnd() < 0.5 {
				g.spawnMinions(b, 2, false)
			}
		}
	}
}

// Twins: both eyes circle the launcher on opposite sides; the partner fires
// fast shots, in phase 2 it dashes. Losing one enrages the other.
func (g *Game) bossTwins(b *Boss, dt, aim, sm float64) {
	alone := b.guards() == 0
	sp := 0.7
	if alone {
		sp = 1.1
	}
	a := b.anim * sp
	tx, ty := g.clampToWorld(g.lx+math.Cos(a)*18, g.ly+math.Sin(a)*11, b.r+2)
	b.x, b.y = moveTo(b.x, b.y, tx, ty, 11*sm, dt)
	b.vx, b.vy = tx-b.x, ty-b.y
	b.sigT += dt * sm
	if b.sigT > 1.8-0.5*boolF(alone) {
		b.sigT = 0
		g.shootP(b.x, b.y, aim, 14, 2)
	}
	if len(b.segs) == 0 || !b.segs[0].alive {
		return
	}
	p := &b.segs[0]
	p.st += dt * sm
	if p.mode == 0 {
		px, py := g.clampToWorld(g.lx+math.Cos(a+math.Pi)*18, g.ly+math.Sin(a+math.Pi)*11, p.r+2)
		p.x, p.y = moveTo(p.x, p.y, px, py, 11*sm, dt)
		if p.st > 1.3 {
			p.st = 0
			pa := math.Atan2(g.ly-p.y, g.lx-p.x)
			for k := -1; k <= 1; k++ {
				g.shootP(p.x, p.y, pa+float64(k)*0.12, 17, 0)
			}
			if b.phase == 1 && g.rnd() < 0.5 {
				p.mode, p.tx, p.ty = 1, g.lx, g.ly
			}
		}
	} else {
		p.x, p.y = moveTo(p.x, p.y, p.tx, p.ty, 28*sm, dt)
		g.carve(p.x, p.y, p.r)
		if math.Hypot(p.x-p.tx, p.y-p.ty) < 0.6 || p.st > 0.9 {
			p.mode, p.st = 0, 0
		}
	}
}

// Plant: hooks latch onto rock near the launcher and drag the bulb along;
// the bulb spits seeds. Phase 2: hooks bite towards the launcher.
func (g *Game) bossPlant(b *Boss, dt, aim, sm float64) {
	ax, ay, n := 0.0, 0.0, 0
	for i := range b.segs {
		h := &b.segs[i]
		h.st += dt * sm
		if h.mode == 0 && h.st > 1.6+float64(i)*0.3 {
			h.st = 0
			an := g.rnd() * 6.283
			r := 6 + g.rnd()*10
			if b.phase == 1 && g.rnd() < 0.4 {
				r = 1
			}
			h.tx, h.ty = g.clampToWorld(g.lx+math.Cos(an)*r, g.ly+math.Sin(an)*r, 2)
			h.mode = 1
		}
		if h.mode == 1 {
			h.x, h.y = moveTo(h.x, h.y, h.tx, h.ty, 26*sm, dt)
			g.carve(h.x, h.y, 1.2)
			if math.Hypot(h.x-h.tx, h.y-h.ty) < 0.4 {
				h.mode = 0
			}
		}
		if h.x == 0 && h.y == 0 {
			h.x, h.y = b.x, b.y
		}
		if h.alive {
			ax += h.x
			ay += h.y
			n++
		}
		// hooks are dangerous when they bite at the launcher
		if h.alive && h.mode == 1 && math.Hypot(h.x-g.lx, h.y-g.ly) < 1.6 {
			if g.hurt("Eine Ranke hat zugeschnappt!") {
				return
			}
		}
	}
	spd := 4.0
	if b.phase == 1 {
		spd = 7
	}
	if n > 0 {
		ax, ay = ax/float64(n), ay/float64(n)
	} else {
		ax, ay = g.lx, g.ly
		spd = 9
	}
	tx, ty := g.clampToWorld(ax, ay, b.r+2)
	b.x, b.y = moveTo(b.x, b.y, tx, ty, spd*sm, dt)
	g.carve(b.x, b.y, b.r)
	b.sigT += dt * sm
	if b.sigT > 2.2-0.6*float64(b.phase) {
		b.sigT = 0
		for k := -1; k <= 1; k++ {
			g.shootP(b.x, b.y, aim+float64(k)*0.25, 12, 0)
		}
	}
}

// resetHop cancels a running slime hop (dash and teleport move the body directly)
func (b *Boss) resetHop() {
	if b.arch == A_SLIME {
		b.mode, b.st, b.hop = 0, 0, 0
	}
}

func boolF(b bool) float64 {
	if b {
		return 1
	}
	return 0
}

// ---------------- projectiles ----------------

func (g *Game) updateProjs(dt float64) {
	w := g.w
	out := g.projs[:0]
	for _, p := range g.projs {
		p.life -= dt
		alive := p.life > 0
		if g.rel(R_SPIEGELSCHERBE) && p.src == "" {
			// Zeitspiegel: balls catch boss shots close by and slow the rest
			for _, b := range g.balls {
				if b.dead {
					continue
				}
				d := math.Hypot(p.x-b.x, p.y-b.y)
				if d < 1.6 {
					alive = false
					g.burst(p.x, p.y, 5, 0xd8e8ff, 0x8aa0d8, 10, 0, 0.3, 2)
					break
				}
				if d < 5 {
					p.vx *= 1 - 1.5*dt
					p.vy *= 1 - 1.5*dt
				}
			}
		}
		if p.hom > 0 {
			want := math.Atan2(g.ly-p.y, g.lx-p.x)
			cur := math.Atan2(p.vy, p.vx)
			da := math.Remainder(want-cur, 2*math.Pi)
			cur += clampf(da, -p.hom*dt, p.hom*dt)
			s := math.Hypot(p.vx, p.vy)
			p.vx, p.vy = math.Cos(cur)*s, math.Sin(cur)*s
		}
		steps := 3
		for s := 0; s < steps && alive; s++ {
			ox, oy := p.x, p.y
			p.x += p.vx * dt / float64(steps)
			p.y += p.vy * dt / float64(steps)
			ix, iy := int(p.x), int(p.y)
			if !w.in(ix, iy) {
				alive = false
				break
			}
			i := w.idx(ix, iy)
			if w.mat[i] != EMPTY {
				if p.bounce > 0 {
					p.bounce--
					if w.in(int(ox), iy) && w.mat[w.idx(int(ox), iy)] == EMPTY {
						p.vx = -p.vx
					} else {
						p.vy = -p.vy
					}
					p.x, p.y = ox, oy
					continue
				}
				g.damage(i, 3)
				switch p.kind {
				case 1:
					g.corrupt(i)
				case 2:
					g.ignite(i, 4)
				}
				if len(g.parts) < 1200 {
					g.burst(p.x, p.y, 6, p.c1, p.c2, 12, 0, 0.35, 2)
				}
				alive = false
				break
			}
			if math.Hypot(p.x-g.lx, p.y-g.ly) < 1.3 {
				alive = false
				g.burst(p.x, p.y, 10, p.c1, p.c2, 14, 0, 0.4, 3)
				if g.hurt(g.projCause(p)) {
					return
				}
				break
			}
			for _, b := range g.balls {
				if math.Abs(b.x-p.x) < 1.3 && math.Abs(b.y-p.y) < 1.3 {
					alive = false
					g.burst(p.x, p.y, 8, cWhite, p.c2, 14, 0, 0.3, 2)
					break
				}
			}
		}
		if alive && len(g.parts) < 1200 && g.rnd() < 0.4 {
			g.parts = append(g.parts, Part{p.x, p.y, 0, 0, 0.3, 0.3, 0, 2, p.c1, p.c2})
		}
		if alive && len(out) < 600 {
			out = append(out, p)
		}
	}
	g.projs = out
}

func (g *Game) projAreaClear(x, y, r float64) {
	out := g.projs[:0]
	for _, p := range g.projs {
		if math.Hypot(p.x-x, p.y-y) > r {
			out = append(out, p)
		}
	}
	g.projs = out
}

// attacking: is this body part currently in an attack that deals contact
// damage? Returns the message for the hit ("" = no attack, just a push).
func (b *Boss) attacking(part int) string {
	switch {
	case b.rage:
		return "%s erwischt dich in Raserei!"
	case b.dashing || b.boostT > 0:
		return "%s hat dich überrannt!"
	}
	if part < 0 {
		switch b.arch {
		case A_WORM:
			return "%s hat dich gebissen!"
		case A_SLIME:
			if b.mode == 1 && b.hop < 2 {
				return "%s ist auf dir gelandet!"
			}
		}
		return ""
	}
	if part >= len(b.segs) {
		return ""
	}
	s := b.segs[part]
	switch {
	case b.arch == A_HANDS && s.mode == 2:
		return "%s hat dich zerquetscht!"
	case b.arch == A_TWINS && s.mode == 1:
		return "Sturzflug von %s!"
	}
	return ""
}
