package main

import (
	"math"
)

const (
	B_BASIC = iota
	B_DIR
	B_LIGHT
	B_POISON
	B_BOMB
	B_DRILL
	B_SPLIT
	B_FROST
	B_FIRE
	B_GHOST
	B_VOID
	B_PRISM
	B_BOOM
	B_ZICK
	B_SPIRAL
	B_HUEPF
	B_SCHLANGE
	B_RAKETE
	B_WUCHT
	B_TELE
	B_PENDEL
	B_TRABANT
	B_MAGNET
	B_GUMMI
	B_KOMET
	B_SCHOCK
	B_SPLITTER
	B_SAEURE
	B_JUWEL
	B_HAMMER
	B_LANZE
	B_KREUZ
	B_ECHO
	B_BEBEN
	B_WURZEL
	B_SPORE
	B_BLASE
	B_MAMPF
	B_KLON
	B_SPIEGEL
	B_LASER
	B_SAEGE
	B_FEUERWERK
	B_HAGEL
	B_METEOR
	B_WUERFEL
	B_ZEIT
	B_NETZ
	B_ANKER
	B_GESCHUETZ
	B_MINE
	B_PLANET
	B_PLASMA
	B_ZWILLING
	B_SCHROT
	B_SENKBLEI
	B_SCHATZ
	B_SCHWARM
	B_LEIT
	B_PARIA
	// v1.21 types (after Paria so old catalog ids stay stable)
	B_ZUENDER
	B_PHOENIX
	B_GEWITTER
	B_LAWINE
	B_TESLA
	B_GLETSCHER
	B_REINIGER
	B_LAVA
	B_WASSER
	NB
)

type BallDef struct {
	name  string
	col   uint32
	cost  float64
	speed float64
	desc  string
}

var ballDefs = [NB]BallDef{
	{"Kieselkugel", 0xe8e8e8, 10, 42, "Treuer Abpraller mit viel Ausdauer. Stufen erhöhen Schaden und Lebensdauer."},
	{"Richtungskugel", 0x3a6ad8, 18, 50, "Fliegt nur gerade Linien und biegt rechtwinklig ab. Hoher Schaden."},
	{"Blitzkugel", 0xe8c43a, 30, 40, "Schlägt Blitze in nahe Pixel. Ab Stufe 3 springen die Blitze weiter."},
	{"Giftkugel", 0x5aa83c, 28, 40, "Vergiftet Pixel. Das Gift frisst sich durch benachbartes Gestein."},
	{"Bombenkugel", 0xd8393a, 40, 36, "Explodiert bei jedem Aufprall. Wenige, aber heftige Ladungen."},
	{"Bohrkugel", 0xc89a5a, 35, 55, "Bohrt sich durch Gestein, statt abzuprallen."},
	{"Teilkugel", 0xd86aa8, 30, 44, "Halbiert sich bei jedem Treffer: beide Hälften haben halben Schaden, halbe Lebensdauer und halbe Größe - bis nichts mehr übrig ist. Stufen erlauben mehr Teilungen."},
	{"Frostkugel", 0x9fe4ff, 32, 40, "Friert Pixel ein: dreifacher Schaden, gefrorene Pixel zersplittern in Ketten."},
	{"Feuerkugel", 0xe8672b, 34, 42, "Setzt Pixel in Brand. Holz, Moos und Pilze brennen lichterloh."},
	{"Geisterkugel", 0xa8a8c8, 45, 30, "Gleitet durch alles hindurch und zersetzt, was sie streift."},
	{"Leerenkugel", 0x8a4ab0, 70, 10, "Ein langsames schwarzes Loch, das alles in seiner Nähe verschlingt."},
	{"Prismakugel", 0xffffff, 60, 38, "Feuert rotierende Laserstrahlen in vier Richtungen."},
	B_PARIA: {"Paria-Kugel", 0x9a1030, 45, 44, "Wird pro Nachteil um 30% stärker. Nachteile bleiben ein echter Preis."},
}

type Ball struct {
	t            int
	x, y, vx, vy float64
	life         float64
	age, maxAge  float64
	lvl, gen     int
	timer        float64
	charges      int
	dead         bool
	rot          float64
	lastCell     int
	trail        [10][2]float64
	tn, ti       int
	spin, squash float64
	sqAxis       int
	bossCD       float64
	v            *BallVar
	ltimer       float64
	share        float64 // split ball: fraction of the original attributes (1 = whole)
	child        bool    // created by a split (does not block new shots)
	splitCD      float64 // split ball: no new split until the piece reaches another pixel
	// hand-made types (balltypes.go)
	ck                       int     // child kind (CK_*)
	cd, cr                   float64 // child damage / radius
	scale                    float64 // draw scale (0 = normal)
	col                      uint32  // child colour override
	ang, sp0, st, timer2, ax float64
	phase, n, nn, target     int
	stuck                    bool
	twin                     *Ball
	net                      [3][2]float64
	// relic bookkeeping
	bounces, pierce           int
	sling, firstHit, returned bool
	portalCD, enemyCD         float64
}

func ballColor(t int, tm float64) uint32 {
	if t == B_PRISM {
		return []uint32{cRedL, cOrange, cYellow, cGreen, cTeal, cPurple}[int(tm*6)%6]
	}
	return ballDefs[t].col
}

func (g *Game) ballDmg(t, l int) float64 {
	L := float64(l)
	var d float64
	switch t {
	case B_BASIC:
		d = 1 + 0.5*L
	case B_DIR:
		d = 2 + L
	case B_LIGHT:
		d = 0.8 + 0.3*L
	case B_POISON, B_FROST, B_FIRE:
		d = 1 + 0.25*L
	case B_BOMB:
		d = 2.5 + L
	case B_DRILL:
		d = 3 + 1.2*L
	case B_SPLIT:
		d = 2 + 0.6*L
	case B_GHOST:
		d = 1.4 + 0.45*L
	case B_VOID:
		d = 0.7 + 0.3*L
	case B_PRISM:
		d = 1 + 0.45*L
	case B_PARIA:
		d = 2.2 + 0.7*L
	default:
		d = 1 + 0.5*L
		if nt := newTypeOf[t]; nt != nil {
			d = nt.dmg0 + nt.dmgL*L
		}
	}
	return d * g.mods.dmg
}

func (g *Game) ballLife(t, l int) float64 {
	L := float64(l)
	var v float64
	switch t {
	case B_BASIC:
		v = 18 + 7*L
	case B_DIR:
		v = 22 + 7*L
	case B_DRILL:
		v = 12 + 5*L
	case B_SPLIT:
		v = 24 + 8*L
	default:
		v = 13 + 4*L
		if nt := newTypeOf[t]; nt != nil {
			v = nt.life0 + nt.lifeL*L
		}
	}
	return v * g.mods.life
}

func traitMul(v *BallVar, good, bad int, gm, bm float64) float64 {
	m := 1.0
	if v.has(good) {
		m *= gm
	}
	if v.has(bad) {
		m *= bm
	}
	return m
}

// splitHalf: the split ball halves on every pixel it hits. Both halves keep
// half of the remaining damage and durability; they split again on their next
// pixel hit and so on, until the attributes are used up (then the piece fades).
func (g *Game) splitHalf(b *Ball) {
	if b.splitCD > 0 {
		return // freshly split pieces first have to fly to the next pixel
	}
	if b.share/2 < 1.0/64 || b.life/2 < 1 {
		b.dead = true // attributes used up
		g.burst(b.x, b.y, 6, cWhite, cPink, 10, 0, 0.3, 2)
		return
	}
	b.share /= 2
	b.life /= 2
	b.splitCD = 0.15
	if len(g.balls)+len(g.spawnQ) >= 300 {
		return // safety cap: the piece still loses half its attributes
	}
	c := *b
	c.child = true
	c.tn = 0
	a := 0.3 + g.rnd()*0.3
	c.vx, c.vy = rotate(b.vx, b.vy, a)
	b.vx, b.vy = rotate(b.vx, b.vy, -a)
	g.spawnQ = append(g.spawnQ, &c)
	g.burst(b.x, b.y, 4, cWhite, cPink, 14, 0, 0.3, 2)
}

// bd: final damage of one hit of this ball
func (g *Game) bd(b *Ball) float64 {
	v := b.v
	d := g.ballDmg(v.base, b.lvl) * traitMul(v, T_SCHARF, T_STUMPF, 1.3, 0.65) * (1 + g.mods.typeDmg[v.base])
	if b.share > 0 {
		d *= b.share
	}
	if v.base == B_PARIA {
		d *= 1 + 0.3*float64(g.parCache)
	}
	if g.bon(BON_RAUSCH) {
		d *= 2
	}
	if b.sling {
		d *= 1 + 0.06*float64(g.ups["sling"])
	}
	d *= g.relicDmgMul(b)
	if g.dev.dmg10 {
		d *= 10
	}
	if g.dmgBy != nil {
		g.dmgBy[v] += d
	}
	return d
}

func (g *Game) spawnBall(sl Slot, x, y, ang float64) *Ball {
	v := sl.v
	t := slotBase(sl)
	l := maxi(sl.lvl, 1)
	sp := ballDefs[t].speed * g.mods.speed * traitMul(v, T_FLINK, T_TRAEGE, 1.25, 0.7)
	b := &Ball{t: t, v: v, x: x, y: y, vx: math.Cos(ang) * sp, vy: math.Sin(ang) * sp, lvl: l, maxAge: 14, lastCell: -1, target: -1}
	if t == B_SPLIT {
		b.share = 1
	}
	b.life = g.ballLife(t, l) * traitMul(v, T_ZAEH, T_BRUECHIG, 1.4, 0.6)
	switch t {
	case B_DIR:
		if math.Abs(b.vx) > math.Abs(b.vy) {
			b.vx, b.vy = math.Copysign(sp, b.vx), 0
		} else {
			b.vx, b.vy = 0, math.Copysign(sp, b.vy)
		}
	case B_BOMB:
		b.charges = 2 + l
	case B_GHOST:
		b.maxAge = (2.4 + 0.5*float64(l)) * g.mods.life
	case B_VOID:
		b.maxAge = (2.0 + 0.45*float64(l)) * g.mods.life
	}
	if v.has(T_EWIG) {
		b.life *= 2
		b.maxAge *= 2
	}
	if v.has(T_FLUECHTIG) {
		b.maxAge = math.Min(b.maxAge, 8)
	}
	if newTypeOf[t] != nil {
		g.newSpawn(b, ang)
	}
	if g.inBallLoop {
		g.spawnQ = append(g.spawnQ, b)
	} else {
		g.balls = append(g.balls, b)
	}
	return b
}

// trait effects on every terrain hit
func (g *Game) traitHit(b *Ball, ci int) {
	v := b.v
	if len(v.traits) == 0 || ci < 0 {
		return
	}
	w := g.w
	st := 1 + g.mods.status
	if v.has(T_GIFTIG) || v.has(T_KOSMISCH) {
		g.addPoison(ci, 2*st)
	}
	if v.has(T_BRENNEND) || v.has(T_KOSMISCH) {
		g.ignite(ci, 3*st)
	}
	if (v.has(T_EISIG) || v.has(T_KOSMISCH)) && w.mat[ci] != EMPTY && w.mat[ci] != BEDROCK && w.mat[ci] != GOLDEN {
		w.frozen[ci] = 1
		g.paint(ci)
	}
	if v.has(T_GROSS) {
		for _, d := range []int{1, -1, w.W, -w.W} {
			g.damage(ci+d, g.bd(b)*0.5)
		}
	}
	if v.has(T_EXPLOSIV) && g.rnd() < 0.12 {
		g.explode(b.x, b.y, 1.4+g.mods.expl*0.7, g.bd(b)*0.6, cRedL)
	}
	if v.has(T_GELADEN) && g.rnd() < 0.2 {
		for tries := 0; tries < 20; tries++ {
			tx, ty := int(b.x)+g.rndN(9)-4, int(b.y)+g.rndN(9)-4
			if w.in(tx, ty) && w.mat[w.idx(tx, ty)] != EMPTY && w.mat[w.idx(tx, ty)] != BEDROCK {
				g.bolt(b.x, b.y, float64(tx)+0.5, float64(ty)+0.5)
				g.damage(w.idx(tx, ty), g.bd(b)*1.5)
				break
			}
		}
	}
	if v.has(T_SPALTEND) && g.rnd() < 0.08 && len(g.balls) < g.maxBalls()*3 && b.gen < 3 {
		c := *b
		c.gen++
		c.life = b.life * 0.6
		c.tn = 0
		c.vx, c.vy = rotate(b.vx, b.vy, 0.8*float64(1-2*g.rndN(2)))
		c.child = true
		g.spawnQ = append(g.spawnQ, &c)
	}
	if v.has(T_VERDERBT) && g.rnd() < 0.1 {
		g.corrupt(ci + []int{1, -1, w.W, -w.W}[g.rndN(4)])
	}
	if v.has(T_VAMPIR) && g.rnd() < 0.15 {
		b.life++
	}
	if v.has(T_INSTABIL) && g.rnd() < 0.03 {
		b.dead = true
		g.explode(b.x, b.y, 1.3, g.bd(b)*0.7, cOrange)
	}
}

// trait effects every frame
func (g *Game) traitTick(b *Ball, dt float64) {
	v := b.v
	if len(v.traits) == 0 {
		return
	}
	if v.has(T_SUCHEND) {
		if tx, ty, ok := g.target(); ok {
			sp := math.Hypot(b.vx, b.vy)
			a := math.Atan2(b.vy, b.vx)
			ta := math.Atan2(ty-b.y, tx-b.x)
			da := math.Remainder(ta-a, 2*math.Pi)
			a += clampf(da, -1.2*dt, 1.2*dt)
			b.vx, b.vy = math.Cos(a)*sp, math.Sin(a)*sp
		}
	}
	if v.has(T_WIRR) && g.rnd() < dt*1.5 {
		b.vx, b.vy = rotate(b.vx, b.vy, (g.rnd()-0.5)*2)
	}
	if v.has(T_SCHWER) {
		b.vy += 25 * dt
		sp := math.Hypot(b.vx, b.vy)
		if lim := ballDefs[b.t].speed * 1.6; sp > lim {
			b.vx, b.vy = b.vx/sp*lim, b.vy/sp*lim
		}
	}
	if v.has(T_LEUCHTEND) {
		b.ltimer -= dt
		if b.ltimer <= 0 {
			b.ltimer = 0.3
			g.reveal(int(b.x), int(b.y), 5)
		}
	}
}

func rotate(vx, vy, a float64) (float64, float64) {
	c, s := math.Cos(a), math.Sin(a)
	return vx*c - vy*s, vx*s + vy*c
}

func (g *Game) solid(x, y float64) (bool, int) {
	w := g.w
	ix, iy := int(math.Floor(x)), int(math.Floor(y))
	if !w.in(ix, iy) {
		return true, -1
	}
	i := iy*w.W + ix
	return w.mat[i] != EMPTY, i
}

func (g *Game) updateBall(b *Ball, dt float64) {
	if b.ck != CK_NONE {
		g.updateChild(b, dt)
		// child pieces (shards, sparks, bolts) hurt cave dwellers too
		b.enemyCD -= dt
		if !b.dead && b.enemyCD <= 0 {
			for _, e := range g.enemies {
				if !e.dead && math.Hypot(b.x-e.x, b.y-e.y) < e.r+0.5 {
					g.damageEnemy(e, b.cd)
					b.enemyCD = 0.2
					break
				}
			}
		}
		return
	}
	b.age += dt
	if (b.age > b.maxAge || b.life <= 0) && b.t == B_PHOENIX && b.n == 0 {
		b.n, b.age, b.life = 1, 0, math.Max(b.life, 0)+20+4*float64(b.lvl)
		g.burst(b.x, b.y, 16, cYellow, cOrange, 18, -6, 0.6, 2)
	}
	if b.age > b.maxAge || b.life <= 0 {
		b.dead = true
		g.burst(b.x, b.y, 8, cWhite, b.v.look.c1, 10, 0, 0.35, 2)
		return
	}
	b.trail[b.ti] = [2]float64{b.x, b.y}
	b.ti = (b.ti + 1) % len(b.trail)
	if b.tn < len(b.trail) {
		b.tn++
	}
	b.squash = math.Max(0, b.squash-dt*3)
	b.bossCD -= dt
	b.splitCD -= dt
	g.valMul, g.critAdd = traitMul(b.v, T_GIERIG, T_WERTLOS, 1.5, 0.5)*traitMul(b.v, T_BILLIG, T_TEUER, 1.25, 0.6), 0
	if b.v.has(T_BLUTIG) {
		g.valMul *= 2
	}
	if b.v.has(T_PRAEZISE) {
		g.critAdd = 0.2
	}
	if b.t == B_JUWEL {
		g.valMul *= 3
	}
	if g.rel(R_WUERFELBECHER) && g.rs.dice == 2 {
		g.valMul *= 1.2
	}
	g.valMul *= g.modValMul()
	defer func() { g.valMul, g.critAdd = 1, 0 }()
	g.traitTick(b, dt)
	g.reworkTraitTick(b, dt)
	g.ballTick(b, dt)
	if newTypeOf[b.t] != nil {
		g.newTick(b, dt)
		g.reworkTick(b, dt)
		if b.dead {
			return
		}
	}
	b.portalCD -= dt
	b.enemyCD -= dt
	g.ballHitEnemies(b)
	if x, y, ok := g.portalTeleport(b.x, b.y, b.vx, b.vy, &b.portalCD); ok {
		b.x, b.y = x, y
	}
	if gx, gy := g.voidGrav(); g.door.obj != OBJ_BOSS && (gx != 0 || gy != 0) {
		b.vx += gx * 16 * dt
		b.vy += gy * 16 * dt
	}
	sp := math.Hypot(b.vx, b.vy)
	b.spin += sp * dt * 0.9
	steps := int(math.Ceil(sp * dt / 0.45))
	if steps < 1 {
		steps = 1
	}
	s := dt / float64(steps)
	w := g.w
	for k := 0; k < steps && !b.dead; k++ {
		if g.newMove(b, s) {
			continue
		}
		if b.t == B_GHOST || b.t == B_VOID {
			nx, ny := b.x+b.vx*s, b.y+b.vy*s
			ix, iy := int(nx), int(ny)
			if ix < 1 || iy < 1 || ix >= w.W-1 || iy >= w.H-1 {
				if ix < 1 || ix >= w.W-1 {
					b.vx = -b.vx
				}
				if iy < 1 || iy >= w.H-1 {
					b.vy = -b.vy
				}
				continue
			}
			b.x, b.y = nx, ny
			ci := iy*w.W + ix
			if b.t == B_GHOST && ci != b.lastCell {
				b.lastCell = ci
				if w.mat[ci] != EMPTY {
					b.life -= 0.8 // decomposing costs lifetime
				}
				g.damage(ci, g.bd(b))
				if g.rnd() < 0.3 {
					g.damage(ci+[]int{1, -1, w.W, -w.W}[g.rndN(4)], g.bd(b)*0.5)
				}
			}
			if b.bossCD <= 0 {
				for _, bd := range g.bossBodies() {
					if math.Hypot(b.x-bd.x, b.y-bd.y) < bd.r+1 {
						b.bossCD = 0.15
						g.hitPart(bd.part, g.bd(b)*1.5)
						break
					}
				}
			}
			continue
		}
		if sol, ci := g.solid(b.x, b.y); sol && ci >= 0 {
			g.damage(ci, g.bd(b)*2)
		}
		nx := b.x + b.vx*s
		if sol, ci := g.solid(nx, b.y); sol {
			if g.ballHit(b, ci) {
				b.x = nx
			} else {
				b.vx = -b.vx
				g.afterBounce(b, 0)
			}
		} else {
			b.x = nx
		}
		ny := b.y + b.vy*s
		if sol, ci := g.solid(b.x, ny); sol {
			if g.ballHit(b, ci) {
				b.y = ny
			} else {
				b.vy = -b.vy
				g.afterBounce(b, 1)
			}
		} else {
			b.y = ny
		}
		// boss collision: reflect off its body
		for _, bo := range g.bossBodies() {
			dx, dy := b.x-bo.x, b.y-bo.y
			d := math.Hypot(dx, dy)
			if d < bo.r+0.5 && d > 0 {
				nxv, nyv := dx/d, dy/d
				dot := b.vx*nxv + b.vy*nyv
				if dot < 0 {
					b.vx -= 2 * dot * nxv
					b.vy -= 2 * dot * nyv
				}
				b.x, b.y = bo.x+nxv*(bo.r+0.6), bo.y+nyv*(bo.r+0.6)
				g.ballHitBoss(b, bo.part)
				break
			}
		}
	}
}

func (g *Game) ballHitBoss(b *Ball, part int) {
	bo := g.boss
	if b.bossCD > 0 {
		return
	}
	b.bossCD = 0.05
	d := g.bd(b)
	if b.v.has(T_RIESENTOETER) {
		d *= 1.8
	}
	L := float64(b.lvl)
	b.life--
	b.squash = 0.4
	switch b.t {
	case B_BOMB:
		g.explode(b.x, b.y, 1.4+L*0.3, d*0.6, cRedL)
		b.charges--
		if b.charges <= 0 {
			b.dead = true
		}
	case B_POISON:
		bo.poison += 1 + L*0.4
	case B_FIRE:
		bo.burn += 1 + L*0.4
	case B_FROST:
		bo.slow = 1 + L*0.3
		g.ringFx(b.x, b.y, 2, 0x9fe4ff, 2)
	case B_DRILL:
		d *= 1.5
	}
	if newTypeOf[b.t] != nil {
		d = g.newBossHit(b, d)
	}
	g.relicBossHit()
	g.hitPart(part, d)
	g.burst(b.x, b.y, 5, cWhite, b.v.look.c1, 16, 0, 0.3, 2)
}

func (g *Game) afterBounce(b *Ball, axis int) {
	b.squash = 0.45
	b.sqAxis = axis
	g.relicBounce(b)
	if newTypeOf[b.t] != nil {
		g.newBounce(b, axis)
		g.reworkBounce(b)
		if g.door.mod == MOD_FRAGILE {
			b.life -= 0.35
		}
	}
	if g.rnd() < 0.5 && len(g.parts) < 1400 {
		g.burst(b.x, b.y, 2, cWhite, b.v.look.c1, 10, 20, 0.25, 2)
	}
	if b.t == B_DIR {
		if g.rnd() < 0.35 {
			if g.rndN(2) == 0 {
				b.vx, b.vy = b.vy, -b.vx
			} else {
				b.vx, b.vy = -b.vy, b.vx
			}
		}
		return
	}
	b.vx, b.vy = rotate(b.vx, b.vy, (g.rnd()-0.5)*0.18)
}

// returns true if the ball passes through (no bounce)
func (g *Game) ballHit(b *Ball, ci int) bool {
	w := g.w
	if ci >= 0 && w.mat[ci] == WATER {
		g.waterHit(b, ci)
		return true
	}
	if ci < 0 || w.mat[ci] == BEDROCK {
		return false
	}
	d := g.bd(b)
	if b.v.has(T_LAEUTERND) && w.mat[ci] == CORRUPT {
		d *= 4
	}
	isNew := newTypeOf[b.t] != nil
	if isNew {
		d *= g.newHitMul(b, ci) * g.reworkHitMul(b)
		g.reworkHit(b, ci, d)
	}
	g.reworkTraitHit(b, ci, d)
	d *= g.relicHitMul(b, ci)
	d *= g.biomeBallHit(b, ci)
	if g.relicPierce(b) {
		g.damage(ci, d*1.5)
		return true
	}
	g.traitHit(b, ci)
	L := float64(b.lvl)
	switch b.t {
	case B_DRILL:
		g.damage(ci, d)
		b.life--
		if w.mat[ci] == EMPTY {
			if g.rnd() < 0.5 {
				g.burst(b.x, b.y, 2, cYellow, cOrange, 12, 10, 0.25, 2)
			}
			return true
		}
		return false
	case B_BOMB:
		g.explode(b.x, b.y, 1.4+L*0.3+g.mods.expl*0.7, d*0.6, cRedL)
		b.charges--
		if b.charges <= 0 {
			b.dead = true
		}
		return false
	}
	g.damage(ci, d)
	if b.t != B_SPLIT {
		b.life--
	}
	playSoundV(sndHit, 0.7, 0.8+g.rnd()*0.4)
	switch b.t {
	case B_POISON:
		g.addPoison(ci, 2+L*0.8)
		g.burst(b.x, b.y, 4, 0xb0ff70, cGreen, 10, 14, 0.4, 2)
	case B_FROST:
		x, y := ci%w.W, ci/w.W
		r := 1 + L/2
		ri := int(r)
		for dy := -ri; dy <= ri; dy++ {
			for dx := -ri; dx <= ri; dx++ {
				if float64(dx*dx+dy*dy) <= r*r && w.in(x+dx, y+dy) {
					j := w.idx(x+dx, y+dy)
					m := w.mat[j]
					if m != EMPTY && m != BEDROCK && m != GOLDEN && w.frozen[j] == 0 {
						w.frozen[j] = 1
						g.paint(j)
					}
				}
			}
		}
		g.ringFx(b.x, b.y, r+0.5, 0x9fe4ff, 2)
		g.burst(b.x, b.y, 5, cWhite, 0x9fe4ff, 14, 6, 0.45, 2)
	case B_FIRE:
		g.ignite(ci, 3+L)
		g.burst(b.x, b.y, 5, 0xffd040, cRedL, 12, -10, 0.45, 3)
	case B_SPLIT:
		g.splitHalf(b)
	}
	if isNew {
		return g.newHit(b, ci, d)
	}
	return false
}

func (g *Game) ballTick(b *Ball, dt float64) {
	w := g.w
	L := float64(b.lvl)
	b.timer += dt
	emit := func(n int, c, c2 uint32, vx, vy, spread, grav, life, size float64) {
		for k := 0; k < n && len(g.parts) < 1500; k++ {
			g.parts = append(g.parts, Part{b.x + (g.rnd()-0.5)*0.8, b.y + (g.rnd()-0.5)*0.8,
				vx + (g.rnd()-0.5)*spread, vy + (g.rnd()-0.5)*spread, life, life, grav, size, c, c2})
		}
	}
	switch b.t {
	case B_FIRE:
		if g.rnd() < 0.8 {
			emit(1, 0xffe060, cRedL, -b.vx*0.1, -6, 4, -10, 0.4, 3)
		}
		if b.timer > 0.25 {
			b.timer = 0
			ix, iy := int(b.x), int(b.y)
			for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				if w.in(ix+d[0], iy+d[1]) && g.rnd() < 0.3 {
					g.ignite(w.idx(ix+d[0], iy+d[1]), 1.5+L*0.5)
				}
			}
		}
	case B_POISON:
		if g.rnd() < 0.3 {
			emit(1, 0xb0ff70, 0x2f6a25, 0, -3, 3, -4, 0.7, 2)
		}
	case B_FROST:
		if g.rnd() < 0.4 {
			emit(1, cWhite, 0x9fe4ff, 0, 2, 4, 6, 0.6, 2)
		}
	case B_GHOST:
		if g.rnd() < 0.3 {
			emit(1, 0xd0d0f0, 0x404060, 0, 0, 1, 0, 0.5, 2)
		}
	case B_PRISM:
		if g.rnd() < 0.3 {
			emit(1, ballColor(B_PRISM, g.time+g.rnd()), cWhite, 0, 0, 6, 0, 0.3, 2)
		}
	case B_LIGHT:
		if g.rnd() < 0.4 {
			emit(1, cWhite, cYellow, 0, 0, 14, 0, 0.15, 2)
		}
		iv := 0.6 - 0.05*L
		if b.timer >= iv {
			b.timer = 0
			r := 4 + L
			if bo, ok := g.nearestBody(b.x, b.y, r); ok && g.rnd() < 0.5 {
				a := math.Atan2(bo.y-b.y, bo.x-b.x)
				g.bolt(b.x, b.y, bo.x-math.Cos(a)*bo.r, bo.y-math.Sin(a)*bo.r)
				g.hitPart(bo.part, g.bd(b)*2)
			}
			n := 1 + b.lvl
			for k := 0; k < n; k++ {
				fx, fy := b.x, b.y
				chain := 1
				if b.lvl >= 3 {
					chain = b.lvl - 1
				}
				for c := 0; c < chain; c++ {
					found := false
					for tries := 0; tries < 30; tries++ {
						a := g.rnd() * math.Pi * 2
						dd := 1 + g.rnd()*r
						tx, ty := int(fx+math.Cos(a)*dd), int(fy+math.Sin(a)*dd)
						if !w.in(tx, ty) {
							continue
						}
						ti := w.idx(tx, ty)
						m := w.mat[ti]
						if m != EMPTY && m != BEDROCK {
							g.bolt(fx, fy, float64(tx)+0.5, float64(ty)+0.5)
							g.damage(ti, g.bd(b)*1.5)
							g.burst(float64(tx)+0.5, float64(ty)+0.5, 3, cWhite, cYellow, 12, 0, 0.2, 2)
							fx, fy = float64(tx)+0.5, float64(ty)+0.5
							found = true
							break
						}
					}
					if !found {
						break
					}
					r = 3
				}
			}
		}
	}
	if b.t == B_PRISM {
		iv := 1.3 - 0.12*L
		if b.timer >= iv {
			b.timer = 0
			b.rot += 0.39
			ln := 10 + 4*L
			bodies := g.bossBodies()
			for k := 0; k < 4; k++ {
				a := b.rot + float64(k)*math.Pi/2
				dx, dy := math.Cos(a), math.Sin(a)
				ex, ey := b.x, b.y
				last := -1
				for t := 0.0; t < ln; t += 0.6 {
					px, py := b.x+dx*t, b.y+dy*t
					ix, iy := int(px), int(py)
					if !w.in(ix, iy) {
						break
					}
					i := w.idx(ix, iy)
					if w.mat[i] == BEDROCK {
						break
					}
					ex, ey = px, py
					if i != last {
						last = i
						g.damage(i, g.bd(b))
					}
					hitB := false
					for _, bo := range bodies {
						if math.Hypot(px-bo.x, py-bo.y) < bo.r {
							g.hitPart(bo.part, g.bd(b)*3)
							hitB = true
							break
						}
					}
					if hitB {
						break
					}
				}
				c := []uint32{cRedL, cYellow, cGreen, cTeal}[k]
				g.lines = append(g.lines, LineFx{pts: []float64{b.x, b.y, ex, ey}, c: c, c2: cWhite, w: 3, life: 0.25, max: 0.25})
				g.burst(ex, ey, 3, cWhite, c, 10, 0, 0.3, 2)
			}
		}
	}
	if b.t == B_VOID {
		r := 1.0 + 0.22*L
		if len(g.parts) < 1500 {
			for k := 0; k < 2; k++ {
				a := g.rnd() * 6.283
				rr := r * 2.2
				px, py := b.x+math.Cos(a)*rr, b.y+math.Sin(a)*rr
				// spiral inwards
				vx, vy := (b.x-px)*2.2-math.Sin(a)*6, (b.y-py)*2.2+math.Cos(a)*6
				g.parts = append(g.parts, Part{px, py, vx, vy, 0.45, 0.45, 0, 2, cPink, 0x2a0a3a})
			}
		}
		if b.timer >= 0.08 {
			b.timer = 0
			ri := int(r) + 1
			cx, cy := int(b.x), int(b.y)
			for dy := -ri; dy <= ri; dy++ {
				for dx := -ri; dx <= ri; dx++ {
					fx, fy := float64(cx+dx)+0.5-b.x, float64(cy+dy)+0.5-b.y
					if fx*fx+fy*fy <= r*r && w.in(cx+dx, cy+dy) {
						g.damage(w.idx(cx+dx, cy+dy), g.bd(b)*0.3)
						if w.mat[w.idx(cx+dx, cy+dy)] != EMPTY {
							b.life -= 0.25 // every swallowed pixel costs lifetime
						}
					}
				}
			}
			g.bossAreaDamage(b.x, b.y, r, g.bd(b)*1.3)
			g.projAreaClear(b.x, b.y, r)
		}
	}
}

// lightning bolt with a side branch
func (g *Game) bolt(x0, y0, x1, y1 float64) {
	mk := func(ax, ay, bx, by float64, n int, jit float64) []float64 {
		pts := []float64{ax, ay}
		for i := 1; i < n; i++ {
			t := float64(i) / float64(n)
			pts = append(pts, ax+(bx-ax)*t+(g.rnd()-0.5)*jit, ay+(by-ay)*t+(g.rnd()-0.5)*jit)
		}
		return append(pts, bx, by)
	}
	main := mk(x0, y0, x1, y1, 6, 1.6)
	playSoundV(sndZap, 0.6, 0.9+g.rnd()*0.3)
	g.lines = append(g.lines, LineFx{pts: main, c: cYellow, c2: cWhite, w: 2, life: 0.16, max: 0.16})
	if len(main) > 6 {
		mx, my := main[4], main[5]
		a := math.Atan2(y1-y0, x1-x0) + (g.rnd()-0.5)*2
		g.lines = append(g.lines, LineFx{pts: mk(mx, my, mx+math.Cos(a)*2.5, my+math.Sin(a)*2.5, 3, 0.8), c: cYellow, c2: cWhite, w: 1, life: 0.12, max: 0.12})
	}
}
