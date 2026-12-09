package main

import (
	"fmt"
	"math"
	"math/rand"
	"sort"
)

// Ball rework (v1.21): retired types, new traits, evolutions, element tags
// with resonances, nine new ball types and flowing water.

// ---------------- retired types ----------------

// retired: no longer generated as balls. Their code stays: evolutions and
// old run saves still use it, and catalog ids stay stable.
var retiredBase = map[int]bool{
	B_SENKBLEI: true, B_SAEURE: true, B_LANZE: true, B_KREUZ: true, B_HAMMER: true, B_WUCHT: true,
	B_SPLITTER: true, B_PLANET: true, B_KOMET: true, B_BLASE: true, B_PENDEL: true,
	B_SPIEGEL: true, B_ZEIT: true,
}

// evolutions: a level-5 ball can turn into its stronger form once
var evoOf = map[int]int{B_DRILL: B_SENKBLEI, B_POISON: B_SAEURE, B_SPORE: B_BLASE, B_ANKER: B_PENDEL}

var evoName = map[int]string{B_SENKBLEI: "Senkblei-Bohrer", B_SAEURE: "Säurekugel", B_BLASE: "Seifenblase", B_PENDEL: "Pendelkugel"}

// slotBase: the type a slot fires (its evolved form if it evolved)
func slotBase(sl Slot) int {
	if sl.evo {
		if e, ok := evoOf[sl.v.base]; ok {
			return e
		}
	}
	return sl.v.base
}

// offerEvolution: called when a slot reaches level 5
func (g *Game) offerEvolution(k int) {
	if k < 0 || k >= len(g.loadout) || g.tut != nil {
		return
	}
	sl := g.loadout[k]
	to, ok := evoOf[sl.v.base]
	if !ok || sl.evo || sl.lvl < 5 {
		return
	}
	g.evoPending = append(g.evoPending, k)
	_ = to
}

// evoTick shows a pending evolution as a card choice once the player is free
func (g *Game) evoTick() {
	if len(g.evoPending) == 0 || g.st != ST_PLAY {
		return
	}
	k := g.evoPending[0]
	g.evoPending = g.evoPending[1:]
	if k >= len(g.loadout) {
		return
	}
	sl := g.loadout[k]
	to := evoOf[sl.v.base]
	cards := []Card{
		{title: "Weiterentwickeln", desc: fmt.Sprintf("%s wird zur %s: %s", sl.v.name, evoName[to], ballDefs[to].desc), col: cYellow,
			apply: func() {
				g.loadout[k].evo = true
				g.toast(sl.v.name+" hat sich entwickelt: "+evoName[to], cYellow)
				g.recalc()
			}},
		{title: "So lassen", desc: "Die Kugel bleibt, wie sie ist. Das Angebot kommt nicht wieder.", col: cGrey3,
			apply: func() { g.loadout[k].evo = false }},
	}
	g.showCards("ENTWICKLUNG", sl.v.name+" hat Stufe 5 erreicht", cards, nil)
}

// ---------------- element tags and resonances ----------------

const (
	TAG_FIRE = iota
	TAG_FROST
	TAG_BOLT
	TAG_POISON
	TAG_BOOM
	TAG_GRAV
	TAG_WATER
	TAG_LUCK // dice ball: counts as any element
	NTAG
)

var tagNames = [NTAG]string{"Feuer", "Frost", "Blitz", "Gift", "Explosiv", "Schwerkraft", "Wasser", "Zufall"}
var tagCols = [NTAG]uint32{0xff7030, 0x9fe4ff, 0xfff060, 0x80e040, 0xffb040, 0xb070f0, 0x4a9ae8, 0xf0f0f0}

var ballTags = map[int][]int{
	B_FIRE: {TAG_FIRE}, B_METEOR: {TAG_FIRE}, B_FEUERWERK: {TAG_FIRE, TAG_BOOM}, B_LAVA: {TAG_FIRE}, B_PHOENIX: {TAG_FIRE},
	B_FROST: {TAG_FROST}, B_HAGEL: {TAG_FROST}, B_GLETSCHER: {TAG_FROST}, B_LAWINE: {TAG_FROST, TAG_GRAV},
	B_LIGHT: {TAG_BOLT}, B_PLASMA: {TAG_BOLT}, B_TESLA: {TAG_BOLT}, B_GEWITTER: {TAG_BOLT},
	B_POISON: {TAG_POISON}, B_SPORE: {TAG_POISON}, B_SAEURE: {TAG_POISON}, B_SCHWARM: {TAG_POISON},
	B_BOMB: {TAG_BOOM}, B_MINE: {TAG_BOOM}, B_ZUENDER: {TAG_BOOM}, B_SCHOCK: {TAG_BOOM},
	B_VOID: {TAG_GRAV}, B_MAGNET: {TAG_GRAV}, B_HUEPF: {TAG_GRAV}, B_TRABANT: {TAG_GRAV}, B_LEIT: {TAG_GRAV},
	B_WASSER:  {TAG_WATER},
	B_WUERFEL: {TAG_LUCK},
}

// resonance: 2 balls with one tag give the small bonus, 3 the big one
var resonances = [NTAG - 1]struct{ small, big string }{
	{"+15% Schaden für Feuer-Kugeln", "+35% Schaden für Feuer-Kugeln, Brand hält länger"},
	{"+15% Schaden für Frost-Kugeln", "+35% Schaden für Frost-Kugeln, Statuseffekte +20%"},
	{"+10% Kettenblitz", "+25% Kettenblitz, Blitz-Kugeln +25% Schaden"},
	{"+15% Statuseffekte", "+35% Statuseffekte, Gift-Kugeln +20% Schaden"},
	{"+15% Explosionsgröße", "+35% Explosionsgröße"},
	{"+10% Kugeltempo", "+20% Kugeltempo, Schwerkraft-Kugeln +25% Schaden"},
	{"+20% Erz", "+40% Erz, Wasser-Kugeln +30% Schaden"},
}

// tagCounts: how many loadout balls carry each tag; dice balls fill the
// element with the most balls (joker)
func (g *Game) tagCounts() [NTAG]int {
	var n [NTAG]int
	jokers := 0
	for _, sl := range g.loadout {
		for _, t := range ballTags[slotBase(sl)] {
			if t == TAG_LUCK {
				jokers++
			} else {
				n[t]++
			}
		}
	}
	for ; jokers > 0; jokers-- {
		best := 0
		for t := 1; t < NTAG-1; t++ {
			if n[t] > n[best] {
				best = t
			}
		}
		n[best]++
	}
	return n
}

func (g *Game) typesWithTag(tag int) []int {
	var out []int
	for b, ts := range ballTags {
		for _, t := range ts {
			if t == tag {
				out = append(out, b)
			}
		}
	}
	return out
}

// applyResonances: part of recalc
func (g *Game) applyResonances() {
	n := g.tagCounts()
	g.resonance = [NTAG]int{}
	for t := 0; t < NTAG-1; t++ {
		lvl := 0
		if n[t] >= 3 {
			lvl = 2
		} else if n[t] >= 2 {
			lvl = 1
		}
		g.resonance[t] = lvl
		if lvl == 0 {
			continue
		}
		f := []float64{0, 1, 2.33}[lvl]
		addType := func(p float64) {
			for _, b := range g.typesWithTag(t) {
				g.mods.typeDmg[b] += p
			}
		}
		switch t {
		case TAG_FIRE, TAG_FROST:
			addType(0.15 * f)
			if t == TAG_FROST && lvl == 2 {
				g.mods.status += 0.2
			}
		case TAG_BOLT:
			g.mods.chain += 0.1 * []float64{0, 1, 2.5}[lvl]
			if lvl == 2 {
				addType(0.25)
			}
		case TAG_POISON:
			g.mods.status += 0.15 * f
			if lvl == 2 {
				addType(0.2)
			}
		case TAG_BOOM:
			g.mods.expl += 0.15 * f
		case TAG_GRAV:
			g.mods.speed *= 1 + 0.1*[]float64{0, 1, 2}[lvl]
			if lvl == 2 {
				addType(0.25)
			}
		case TAG_WATER:
			g.mods.ore += 0.2 * []float64{0, 1, 2}[lvl]
			if lvl == 2 {
				addType(0.3)
			}
		}
	}
}

// tagLine: short text for tooltips, e.g. "Feuer · Explosiv"
func tagLine(base int) string {
	s := ""
	for _, t := range ballTags[base] {
		if s != "" {
			s += " · "
		}
		s += tagNames[t]
	}
	return s
}

// drawResonances: small chips above the hotbar while a resonance is active
func (g *Game) drawResonances(x, y int) {
	for t := 0; t < NTAG-1; t++ {
		if g.resonance[t] == 0 {
			continue
		}
		s := tagNames[t] + map[int]string{1: " II", 2: " III"}[g.resonance[t]]
		w := textW(s, 1) + 8
		fillRect(x, y, w, 11, scaleC(tagCols[t], 0.3))
		rectLine(x, y, w, 11, tagCols[t])
		drawText(x+4, y+2, s, tagCols[t], 1)
		if inRect(in.mx, in.my, x, y, w, 11) {
			r := resonances[t].small
			if g.resonance[t] == 2 {
				r = resonances[t].big
			}
			g.tooltip(in.mx+10, in.my-30, "Resonanz: "+tagNames[t], r, tagCols[t])
		}
		x += w + 3
	}
}

// ---------------- new traits (former ball types) ----------------

func (g *Game) reworkTraitHit(b *Ball, ci int, d float64) {
	v := b.v
	w := g.w
	x, y := float64(ci%w.W)+0.5, float64(ci/w.W)+0.5
	sp := math.Hypot(b.vx, b.vy)
	if sp <= 0 {
		return
	}
	dx, dy := b.vx/sp, b.vy/sp
	if v.has(T_LANZE) {
		g.lineDmg(x, y, dx, dy, 5, d*0.4, 0xe0d090)
	}
	if v.has(T_KREUZ) {
		for _, o := range []int{1, -1, w.W, -w.W} {
			for k := 1; k <= 2; k++ {
				g.damage(ci+o*k, d*0.3)
			}
		}
	}
	if v.has(T_HAMMER) {
		for k := -2; k <= 2; k++ {
			if k != 0 {
				g.damage(w.idx(clampi(int(x-dy*float64(k)), 0, w.W-1), clampi(int(y+dx*float64(k)), 0, w.H-1)), d*0.35)
			}
		}
	}
	if v.has(T_WUCHT2) {
		for _, o := range []int{1, -1, w.W, -w.W} {
			g.damage(ci+o, d*0.4)
		}
	}
	if v.has(T_QUER) && g.rnd() < 0.3 {
		base := math.Atan2(-b.vy, -b.vx)
		for k := -1; k <= 1; k += 2 {
			a := base + float64(k)*0.6
			g.spawnChild(b, CK_SHARD, b.x, b.y, math.Cos(a)*sp, math.Sin(a)*sp, d*0.35, 2, 1.2)
		}
	}
}

func (g *Game) reworkTraitTick(b *Ball, dt float64) {
	v := b.v
	if v.has(T_FEUERSPUR) {
		b.ax += dt
		if b.ax > 0.08 {
			b.ax = 0
			if _, ci := g.solid(b.x-b.vx*0.05, b.y-b.vy*0.05); ci >= 0 {
				for _, o := range []int{g.w.W, -g.w.W, 1, -1} {
					g.damage(ci+o, g.bd(b)*0.12)
				}
			}
		}
	}
	if v.has(T_MOND) {
		// a small moon circles the ball and grinds what it touches
		a := b.age * 7
		mx, my := b.x+math.Cos(a)*1.6, b.y+math.Sin(a)*1.6
		if s, ci := g.solid(mx, my); s && ci >= 0 {
			g.damage(ci, g.bd(b)*0.25*dt*12)
		}
	}
}

// ---------------- new ball types ----------------

// detonateZuender: a second click blows up the newest remote charge
func (g *Game) detonateZuender() bool {
	var last *Ball
	for _, b := range g.balls {
		if !b.dead && b.t == B_ZUENDER && b.ck == CK_NONE && b.age > 0.15 {
			if last == nil || b.age < last.age {
				last = b
			}
		}
	}
	if last == nil {
		return false
	}
	L := float64(last.lvl)
	g.explode(last.x, last.y, 2.6+0.3*L, g.bd(last)*3.2, 0xff8040)
	last.dead = true
	return true
}

func (g *Game) reworkTick(b *Ball, dt float64) {
	L := float64(b.lvl)
	switch b.t {
	case B_LAWINE:
		b.vy += 26 * dt
		b.scale = math.Min(2.2, 1+b.age*0.18)
	case B_TESLA:
		if !b.stuck && b.age > 0.5 {
			b.stuck = true
			b.vx, b.vy = 0, 0
		}
		if b.stuck {
			b.vx, b.vy = 0, 0
			b.st += dt
			if b.st > 0.35 {
				b.st = 0
				g.areaDmg(b.x, b.y, 1.6+0.15*L, g.bd(b)*0.45) // the coil zaps what it touches
				for _, o := range g.balls {
					if o == b || o.dead || o.t != B_TESLA || !o.stuck {
						continue
					}
					dx, dy := o.x-b.x, o.y-b.y
					if d := math.Hypot(dx, dy); d < 14+L && d > 0.5 {
						g.lineDmg(b.x, b.y, dx, dy, d, g.bd(b)*0.5, 0xfff060)
					}
				}
			}
		}
	case B_PHOENIX:
		if b.n == 0 && b.age > b.maxAge*0.97 {
			b.n = 1
			b.age, b.life = 0, b.life+20+4*L
			g.burst(b.x, b.y, 16, cYellow, cOrange, 18, -6, 0.6, 2)
			g.toast("Der Phönix erhebt sich!", cOrange)
		}
	}
}

func (g *Game) reworkHitMul(b *Ball) float64 {
	switch b.t {
	case B_LAWINE:
		return math.Max(1, b.scale)
	}
	return 1
}

func (g *Game) reworkHit(b *Ball, ci int, d float64) {
	w := g.w
	L := float64(b.lvl)
	x, y := float64(ci%w.W)+0.5, float64(ci/w.W)+0.5
	switch b.t {
	case B_LAWINE:
		g.areaDmg(x, y, 0.8*math.Max(1, b.scale), d*0.4)
	case B_GLETSCHER:
		// ice walls grow next to the hit
		n := 0
		for _, o := range []int{-w.W, w.W, 1, -1, -w.W - 1, -w.W + 1} {
			j := ci + o
			if j > 0 && j < len(w.mat) && w.mat[j] == EMPTY && n < 2+b.lvl/2 {
				w.mat[j], w.hp[j] = ICE, float32(mats[ICE].hp*w.hpMult*0.6)
				g.paint(j)
				n++
			}
		}
	case B_REINIGER:
		for dy := -1; dy <= 1; dy++ {
			for dx := -1; dx <= 1; dx++ {
				j := ci + dy*w.W + dx
				if j > 0 && j < len(w.mat) && w.mat[j] == CORRUPT {
					w.mat[j], w.hp[j] = EMPTY, 0
					g.paint(j)
					pv := 8 * g.mult * g.depthV
					g.score += pv
					g.totalScore += pv
					if g.rnd() < 0.2 {
						g.splitters++
					}
					g.burst(float64(j%w.W)+0.5, float64(j/w.W)+0.5, 4, 0xe0fff0, 0x60e0a0, 8, -4, 0.5, 2)
				}
			}
		}
	case B_LAVA:
		// molten rock drips down and burns its way through
		for k := 1; k <= 3+b.lvl/2; k++ {
			g.damage(ci+k*w.W, d*(0.6-float64(k)*0.07))
		}
		g.burst(x, y, 5, cYellow, cOrange, 8, 14, 0.6, 2)
	case B_WASSER:
		g.spawnWater(ci, 5+b.lvl)
	case B_GEWITTER:
		_ = L
	}
}

func (g *Game) reworkBounce(b *Ball) {
	if b.t != B_GEWITTER {
		return
	}
	b.n++
	if b.n >= 10 {
		b.n = 0
		g.areaDmg(b.x, b.y, 4+0.3*float64(b.lvl), g.bd(b)*1.6)
		g.ringFx(b.x, b.y, 4, 0xfff060, 3)
		g.shake = math.Min(g.shake+1, 4)
	}
}

// ---------------- water ----------------

// spawnWater fills empty cells around a hit with water
func (g *Game) spawnWater(ci, n int) {
	w := g.w
	q := []int{ci}
	seen := map[int]bool{ci: true}
	for len(q) > 0 && n > 0 {
		j := q[0]
		q = q[1:]
		for _, o := range []int{-w.W, 1, -1, w.W} {
			k := j + o
			if k <= w.W || k >= len(w.mat)-w.W || seen[k] {
				continue
			}
			seen[k] = true
			if w.mat[k] == EMPTY {
				w.mat[k], w.hp[k] = WATER, 0
				g.paint(k)
				n--
				q = append(q, k)
				if n <= 0 {
					break
				}
			}
		}
	}
	g.water = true
}

// waterHit: what a ball does to water instead of normal damage
func (g *Game) waterHit(b *Ball, ci int) {
	w := g.w
	tags := ballTags[b.t]
	has := func(t int) bool {
		for _, x := range tags {
			if x == t {
				return true
			}
		}
		return false
	}
	switch {
	case has(TAG_FROST):
		// freezes the whole pool around the hit
		g.floodWater(ci, 30, func(j int) {
			w.mat[j], w.hp[j] = ICE, float32(mats[ICE].hp*w.hpMult*0.5)
			g.paint(j)
		})
	case has(TAG_BOLT):
		// water conducts: everything touching the pool takes damage
		d := g.bd(b) * 0.6
		g.floodWater(ci, 40, func(j int) {
			for _, o := range []int{-w.W, w.W, 1, -1} {
				if k := j + o; k > 0 && k < len(w.mat) && w.mat[k] != WATER {
					g.damage(k, d)
				}
			}
			if g.rnd() < 0.3 {
				g.burst(float64(j%w.W)+0.5, float64(j/w.W)+0.5, 1, cWhite, 0xfff060, 6, 0, 0.3, 1)
			}
		})
		for _, e := range g.enemies {
			if !e.dead {
				if j := w.idx(int(e.x), int(e.y)); j >= 0 && j < len(w.mat) && w.mat[j] == WATER {
					g.damageEnemy(e, d*3)
				}
			}
		}
	case has(TAG_FIRE):
		// evaporates
		g.floodWater(ci, 12, func(j int) {
			w.mat[j] = EMPTY
			g.paint(j)
			g.burst(float64(j%w.W)+0.5, float64(j/w.W)+0.5, 1, 0xe0e0e0, 0xa0a0a0, 6, -10, 0.6, 2)
		})
	default:
		w.mat[ci] = EMPTY
		g.paint(ci)
		g.burst(float64(ci%w.W)+0.5, float64(ci/w.W)+0.5, 3, 0x9ad0ff, 0x4a9ae8, 8, 0, 0.4, 2)
	}
}

func (g *Game) floodWater(ci, max int, f func(j int)) {
	w := g.w
	q := []int{ci}
	seen := map[int]bool{ci: true}
	for len(q) > 0 && max > 0 {
		j := q[0]
		q = q[1:]
		if w.mat[j] != WATER {
			continue
		}
		f(j)
		max--
		for _, o := range []int{-w.W, 1, -1, w.W} {
			if k := j + o; k > 0 && k < len(w.mat) && !seen[k] && w.mat[k] == WATER {
				seen[k] = true
				q = append(q, k)
			}
		}
	}
}

// flowWater: water falls and spreads; next to lava both turn to stone
func (g *Game) flowWater() {
	w := g.w
	moved := map[int]bool{}
	cells := 0
	for y := w.H - 2; y >= 1; y-- {
		for x := 1; x < w.W-1; x++ {
			i := y*w.W + x
			if w.mat[i] != WATER || moved[i] {
				continue
			}
			cells++
			for _, o := range []int{1, -1, w.W, -w.W} {
				if w.mat[i+o] == LAVA {
					g.coolLava(i + o)
					w.mat[i] = EMPTY
					g.paint(i)
					break
				}
			}
			if w.mat[i] != WATER {
				continue
			}
			t := -1
			if w.mat[i+w.W] == EMPTY {
				t = i + w.W
			} else {
				s := []int{1, -1}
				if (x+y)%2 == 0 {
					s = []int{-1, 1}
				}
				for _, o := range s {
					if w.mat[i+o] == EMPTY {
						t = i + o
						break
					}
				}
			}
			if t < 0 {
				continue
			}
			w.mat[t], w.hp[t] = WATER, 0
			w.mat[i] = EMPTY
			moved[t] = true
			g.paint(i)
			g.paint(t)
		}
	}
	if cells == 0 {
		g.water = false
	}
}

// addReworkBalls appends the v1.21 balls to the catalog without touching the
// old entries (ids, names and rarities of existing balls stay the same).
// Retired types are hidden; the new types fill the catalog back to 300.
func addReworkBalls(add func(int, []int, string) *BallVar, pick func([]int, int, map[int]bool) []int, r *rand.Rand) {
	var old []*BallVar
	active := 0
	for _, v := range ballCatalog {
		if retiredBase[v.base] {
			v.retired = true
			continue
		}
		active++
		if v.base != B_PARIA {
			old = append(old, v)
		}
	}
	sort.Slice(old, func(a, b int) bool { return old[a].power < old[b].power })
	first := len(ballCatalog)
	for b := B_ZUENDER; b < NB; b++ {
		if add(b, nil, ballDefs[b].name) != nil {
			active++
		}
	}
	var pos, neg []int
	for t := 0; t < NTRAIT; t++ {
		if traits[t].power > 0 {
			pos = append(pos, t)
		} else {
			neg = append(neg, t)
		}
	}
	news := NB - B_ZUENDER
	for k, guard := 0, 0; active < 300 && guard < 20000; guard++ {
		base := B_ZUENDER + k%news
		used := map[int]bool{}
		var tr []int
		switch k % 10 {
		case 0, 1, 2, 3, 4, 5:
			tr = pick(pos, 1+r.Intn(2)+r.Intn(2), used)
		case 6:
			tr = pick(neg, 1+r.Intn(2), used)
		default:
			tr = append(pick(pos, 1+r.Intn(2), used), pick(neg, 1, used)...)
		}
		if len(tr) == 0 {
			continue
		}
		sort.Ints(tr)
		if add(base, tr, "") != nil {
			active++
			k++
		}
	}
	// rarity of the new balls: their place among the old ones by strength
	for _, v := range ballCatalog[first:] {
		v.power = ballPower(v)
		rank := sort.Search(len(old), func(i int) bool { return old[i].power >= v.power })
		v.rarity = rarityByRank(rank, len(old))
	}
}

// typeRedirect: artifacts that boost a retired ball type now boost its successor
var typeRedirect = map[int]int{
	B_SENKBLEI: B_DRILL, B_SAEURE: B_POISON, B_BLASE: B_SPORE, B_PENDEL: B_ANKER,
	B_LANZE: B_LASER, B_KREUZ: B_PRISM, B_HAMMER: B_BEBEN, B_WUCHT: B_LAWINE,
	B_SPLITTER: B_SCHROT, B_PLANET: B_TRABANT, B_KOMET: B_METEOR, B_SPIEGEL: B_ECHO, B_ZEIT: B_GLETSCHER,
}

func liveType(b int) int {
	if t, ok := typeRedirect[b]; ok {
		return t
	}
	return b
}
