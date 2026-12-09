package main

import (
	"fmt"
	"math/rand"
	"sort"
	"strings"
)

// ---------------- rarity ----------------
const (
	RAR_COMMON = iota
	RAR_UNCOMMON
	RAR_RARE
	RAR_EPIC
	RAR_LEGEND
	NRAR
)

var rarInfo = [NRAR]struct {
	name   string
	col    uint32
	chance float64 // drop chance in percent
}{
	{"Gewöhnlich", 0xb0b0b0, 55},
	{"Ungewöhnlich", 0x5ad04a, 27},
	{"Selten", 0x4a9aff, 12},
	{"Episch", 0xc060ff, 5},
	{"Legendär", 0xffa020, 1},
}

// rollRarity picks a rarity by the drop table; luck shifts weight to rarer tiers
func rollRarity(luck float64) int {
	tot := 0.0
	w := [NRAR]float64{}
	for r := 0; r < NRAR; r++ {
		w[r] = rarInfo[r].chance
		if r > 0 {
			w[r] *= 1 + luck*float64(r)
		}
		tot += w[r]
	}
	x := rand.Float64() * tot
	for r := 0; r < NRAR; r++ {
		if x < w[r] {
			return r
		}
		x -= w[r]
	}
	return RAR_COMMON
}

// ---------------- ball traits ----------------
const (
	T_SCHARF = iota
	T_ZAEH
	T_FLINK
	T_BILLIG
	T_GIFTIG
	T_BRENNEND
	T_EISIG
	T_EXPLOSIV
	T_GELADEN
	T_SPALTEND
	T_PRAEZISE
	T_GIERIG
	T_VAMPIR
	T_SUCHEND
	T_LEUCHTEND
	T_LAEUTERND
	T_RIESENTOETER
	T_GROSS
	T_EWIG
	T_KOSMISCH
	// negative
	T_STUMPF
	T_BRUECHIG
	T_TRAEGE
	T_TEUER
	T_VERDERBT
	T_WIRR
	T_SCHWER
	T_INSTABIL
	T_WERTLOS
	T_FLUECHTIG
	T_BLUTIG
	// v1.21: former ball types as traits
	T_LANZE
	T_KREUZ
	T_HAMMER
	T_WUCHT2
	T_QUER
	T_MOND
	T_FEUERSPUR
	NTRAIT
)

type TraitDef struct {
	adj, gen, desc string
	power          float64 // >0 good, <0 bad
}

var traits = [NTRAIT]TraitDef{
	{"Scharfe", "der Klinge", "30% mehr Schaden", 1},
	{"Zähe", "der Ausdauer", "40% mehr Lebensdauer", 1},
	{"Flinke", "des Windes", "25% schneller", 0.6},
	{"Glänzende", "des Glanzes", "25% mehr Punkte", 0.8},
	{"Giftige", "der Natter", "Treffer vergiften", 1},
	{"Brennende", "der Glut", "Treffer entzünden", 1},
	{"Eisige", "des Frosts", "Treffer frieren ein", 1},
	{"Explosive", "des Donners", "12% Chance auf eine kleine Explosion", 1.0},
	{"Geladene", "des Sturms", "20% Chance auf Kettenblitz", 1.2},
	{"Spaltende", "der Vielen", "8% Chance sich zu teilen", 1.2},
	{"Präzise", "des Falken", "20% mehr kritische Treffer", 1},
	{"Gierige", "des Goldes", "50% mehr Punkte aus Treffern", 1},
	{"Vampirische", "des Blutes", "15% der Treffer kosten keine Lebensdauer", 0.8},
	{"Suchende", "des Jägers", "lenkt sanft zum Ziel", 0.9},
	{"Leuchtende", "des Lichts", "deckt die Umgebung auf", 0.5},
	{"Läuternde", "der Reinheit", "4x Schaden gegen Fäulnis", 0.8},
	{"Heldenhafte", "der Helden", "80% mehr Schaden gegen Bosse", 1},
	{"Große", "des Riesen", "Treffer beschädigen Nachbarpixel", 1.1},
	{"Ewige", "der Ewigkeit", "doppelte Lebensdauer und Zeitlimit", 1.5},
	{"Kosmische", "des Kosmos", "Treffer vergiften, entzünden und frieren", 2.2},
	{"Stumpfe", "der Trägheit", "35% weniger Schaden", -1},
	{"Brüchige", "des Zerfalls", "40% weniger Lebensdauer", -1},
	{"Träge", "des Schlamms", "30% langsamer", -0.6},
	{"Trübe", "der Trübsal", "40% weniger Punkte", -0.8},
	{"Verderbte", "der Fäulnis", "10% Chance, Fäulnis zu säen", -1},
	{"Wirre", "des Wahnsinns", "ändert zufällig die Richtung", -0.5},
	{"Schwere", "des Bleis", "wird von der Schwerkraft gezogen", -0.5},
	{"Instabile", "des Chaos", "kann jederzeit zerplatzen", -0.7},
	{"Wertlose", "des Bettlers", "50% weniger Punkte aus Treffern", -0.8},
	{"Flüchtige", "des Nebels", "verschwindet nach 8 Sekunden", -0.7},
	{"Blutige", "des Opfers", "doppelte Punkte, aber 4% Chance pro Schuss auf Herzverlust", -0.4},
	{"Lanzen", "der Lanze", "Lanzenstoß: jeder Treffer stößt tief in Flugrichtung ins Gestein", 0.8},
	{"Kreuz", "des Kreuzes", "Kreuzschlag: jeder Treffer schlägt ein Kreuz in alle vier Richtungen", 0.8},
	{"Hammer", "des Hammers", "Hammerschlag: jeder Treffer schlägt eine Schneise quer zur Flugbahn", 0.8},
	{"Wuchtige", "der Wucht", "Wucht: jeder Treffer zertrümmert auch die Nachbarpixel", 0.7},
	{"Querschläger", "der Querschläger", "Querschläger: 30% Chance, bei Treffern zwei Splitter abzusprengen", 0.7},
	{"Mond", "des Mondes", "Mond: ein kleiner Mond umkreist die Kugel und schleift Gestein ab", 0.7},
	{"Glut", "der Glutspur", "Feuerspur: die Kugel brennt eine Spur in das Gestein entlang ihrer Bahn", 0.7},
}

type BallVar struct {
	id      int
	base    int
	traits  []int
	rarity  int
	name    string
	neg     int
	retired bool // v1.21: type no longer generated (kept for stable ids)
	power   float64
	look    BallLook
	pur     int // negative traits turned positive by the Paria ball
}

func (v *BallVar) has(t int) bool {
	for _, x := range v.traits {
		if x == t {
			return true
		}
	}
	return false
}

var basePower = [NB]float64{0, 0.3, 0.8, 0.7, 1, 0.8, 0.8, 0.8, 0.8, 1.1, 1.8, 1.6, B_PARIA: 2}

var conflicts = [][2]int{{T_SCHARF, T_STUMPF}, {T_ZAEH, T_BRUECHIG}, {T_FLINK, T_TRAEGE}, {T_BILLIG, T_TEUER},
	{T_GIERIG, T_WERTLOS}, {T_EWIG, T_FLUECHTIG}, {T_EWIG, T_BRUECHIG}, {T_KOSMISCH, T_GIFTIG},
	{T_KOSMISCH, T_BRENNEND}, {T_KOSMISCH, T_EISIG}}

func (v *BallVar) desc() string {
	s := ballDefs[v.base].desc
	if tl := tagLine(v.base); tl != "" {
		s += "\nElement: " + tl
	}
	if e, ok := evoOf[v.base]; ok {
		s += "\nEntwickelt sich ab Stufe 5 zur " + evoName[e]
	}
	for _, t := range v.traits {
		s += "\n" + traitSign(t) + traits[t].desc
	}
	return s
}

func traitSign(t int) string {
	if traits[t].power < 0 {
		return "- "
	}
	return "+ "
}

func randomBallOf(rar int) *BallVar {
	// the Paria ball shows up in roughly 15% of epic/legendary rolls
	if rar >= RAR_EPIC && rand.Float64() < 0.15 {
		return pariaBall
	}
	var c []*BallVar
	for _, v := range ballCatalog {
		if v.rarity == rar && v.base != B_PARIA && !v.retired {
			c = append(c, v)
		}
	}
	if len(c) == 0 {
		return ballCatalog[rand.Intn(len(ballCatalog))]
	}
	return c[rand.Intn(len(c))]
}

// ---------------- artifacts ----------------
const (
	S_DMG = iota
	S_LIFE
	S_MULTMAX
	S_POINTS
	S_MULTI
	S_CORR
	S_CHAIN
	S_CRIT
	S_SPEED
	S_RATE
	S_SIGHT
	S_COMBO
	S_HEARTS
	S_BOSS
	S_STATUS
	S_EXPL
	S_SPLIT
	S_MULTGAIN
	S_STARTMULT
	S_ORE
	S_TYPE // + base index
	NSTAT  = S_TYPE + B_PARIA
)

type StatDef struct {
	fmtPos, fmtNeg string
	pos, neg       []float64 // possible magnitudes
	power          float64   // power per unit of magnitude
}

var statDefs = map[int]StatDef{
	S_DMG:       {"%.0f%% mehr Schaden", "%.0f%% weniger Schaden", []float64{15, 25, 40}, []float64{10, 20}, 1.0 / 25},
	S_LIFE:      {"%.0f%% mehr Lebensdauer", "%.0f%% weniger Lebensdauer", []float64{20, 35, 60}, []float64{15, 25}, 1.0 / 35},
	S_MULTMAX:   {"%.1f höherer max. Multiplikator", "%.1f niedrigerer max. Multiplikator", []float64{0.5, 1, 1.5}, []float64{0.5}, 1.0 / 0.8},
	S_POINTS:    {"%.0f%% mehr Punkte", "%.0f%% weniger Punkte", []float64{15, 30, 50}, []float64{15, 25}, 1.0 / 30},
	S_MULTI:     {"%.0f%% Chance auf Doppelschuss", "", []float64{10, 20}, nil, 1.0 / 15},
	S_CORR:      {"Fäulnis %.0f%% langsamer", "Fäulnis %.0f%% schneller", []float64{15, 30}, []float64{15, 30}, 1.0 / 25},
	S_CHAIN:     {"%.0f%% Chance auf Kettenexplosion", "", []float64{3, 6}, nil, 1.0 / 4},
	S_CRIT:      {"%.0f%% mehr Krit-Chance", "", []float64{6, 12}, nil, 1.0 / 10},
	S_SPEED:     {"%.0f%% schnellere Kugeln", "%.0f%% langsamere Kugeln", []float64{10, 20}, []float64{10, 20}, 1.0 / 25},
	S_RATE:      {"%.0f%% schnelleres Feuern", "%.0f%% langsameres Feuern", []float64{12, 25}, []float64{15, 25}, 1.0 / 25},
	S_SIGHT:     {"%.0f mehr Sichtradius", "%.0f weniger Sichtradius", []float64{2, 4}, []float64{2}, 1.0 / 4},
	S_COMBO:     {"Kombo hält %.1fs länger", "Kombo bricht %.1fs früher ab", []float64{0.3, 0.6, 1}, []float64{0.3}, 1.0 / 0.6},
	S_HEARTS:    {"%.0f maximales Herz mehr", "%.0f maximales Herz weniger", []float64{1}, []float64{1}, 1.2},
	S_BOSS:      {"%.0f%% mehr Bossschaden", "%.0f%% weniger Bossschaden", []float64{25, 50}, []float64{20}, 1.0 / 50},
	S_STATUS:    {"%.0f%% stärkeres Gift/Feuer/Frost", "%.0f%% schwächeres Gift/Feuer/Frost", []float64{40, 80}, []float64{30}, 1.0 / 70},
	S_EXPL:      {"%.0f mehr Explosionsradius", "", []float64{1}, nil, 0.9},
	S_MULTGAIN:  {"Multiplikator steigt %.0f%% schneller", "Multiplikator steigt %.0f%% langsamer", []float64{25, 50}, []float64{25}, 1.0 / 40},
	S_STARTMULT: {"Kombo startet bei x%.1f mehr", "", []float64{0.2, 0.5}, nil, 1.0 / 0.4},
	S_ORE:       {"%.0f%% mehr Punkte aus Erz & Kristall", "%.0f%% weniger Punkte aus Erz & Kristall", []float64{50, 100}, []float64{40}, 1.0 / 90},
	S_SPLIT:     {"%.0f Splitter nach jeder Ebene", "%.0f Splitter weniger pro Ebene", []float64{2, 4}, []float64{2}, 1.0 / 4},
}

func statDef(s int) StatDef {
	if s >= S_TYPE {
		n := ballDefs[liveType(s-S_TYPE)].name
		return StatDef{"%.0f%% mehr Schaden: " + n, "%.0f%% weniger Schaden: " + n, []float64{40, 80}, []float64{30}, 1.0 / 90}
	}
	return statDefs[s]
}

type Effect struct {
	stat int
	amt  float64 // positive = good for player, negative = bad
}

type Artifact struct {
	id      int
	name    string
	effects []Effect
	rarity  int
	neg     int
	col     uint32
	stack   bool
	power   float64
	icon    int
	c1, c2  uint32 // icon colours: theme of the main effect, accent
	pur     int    // drawbacks turned into boons by the Paria ball
	kind    int    // relic special (R_*), -1 = none
}

// ---------------- strength model & rarity by rank ----------------
// estimated destruction power of each base ball (basic = 1)
var baseStrength = [NB]float64{1.0, 1.3, 1.8, 1.6, 2.0, 1.6, 1.7, 1.6, 1.7, 1.9, 2.6, 2.4, B_PARIA: 2.2}

func ballPower(v *BallVar) float64 {
	mul := map[int]float64{T_SCHARF: 1.3, T_STUMPF: 0.65, T_ZAEH: 1.25, T_BRUECHIG: 0.7, T_FLINK: 1.12, T_TRAEGE: 0.85, T_EWIG: 1.6, T_FLUECHTIG: 0.75}
	add := map[int]float64{T_GIFTIG: 0.35, T_BRENNEND: 0.35, T_EISIG: 0.3, T_EXPLOSIV: 0.5, T_GELADEN: 0.4, T_SPALTEND: 0.45,
		T_PRAEZISE: 0.25, T_GROSS: 0.45, T_KOSMISCH: 0.9, T_VAMPIR: 0.15, T_SUCHEND: 0.15, T_LEUCHTEND: 0.1, T_LAEUTERND: 0.15,
		T_RIESENTOETER: 0.25, T_GIERIG: 0.3, T_BILLIG: 0.15, T_WERTLOS: -0.3, T_TEUER: -0.25, T_BLUTIG: -0.1,
		T_VERDERBT: -0.35, T_WIRR: -0.2, T_SCHWER: -0.2, T_INSTABIL: -0.25,
		T_LANZE: 0.35, T_KREUZ: 0.35, T_HAMMER: 0.35, T_WUCHT2: 0.3, T_QUER: 0.3, T_MOND: 0.3, T_FEUERSPUR: 0.3}
	p := baseStrength[v.base]
	a := 1.0
	for _, t := range v.traits {
		if m, ok := mul[t]; ok {
			p *= m
		}
		a += add[t]
	}
	return p * maxf(a, 0.2)
}

// share of each rarity in the catalog, weakest first
var rarShare = [NRAR]float64{0.40, 0.28, 0.17, 0.10, 0.05}

func rarityByRank(rank, n int) int {
	f := float64(rank) / float64(n)
	acc := 0.0
	for r := 0; r < NRAR; r++ {
		acc += rarShare[r]
		if f < acc {
			return r
		}
	}
	return RAR_LEGEND
}

func rankBalls() {
	var list []*BallVar
	for _, v := range ballCatalog {
		v.power = ballPower(v)
		if v.base != B_PARIA {
			list = append(list, v)
		} else {
			v.rarity = RAR_LEGEND
		}
	}
	sort.SliceStable(list, func(a, b int) bool { return list[a].power < list[b].power })
	for i, v := range list {
		v.rarity = rarityByRank(i, len(list))
	}
}

// real impact of one unit of each stat
func statImpact(s int) float64 {
	switch s {
	case S_DMG:
		return 1.0 / 25
	case S_LIFE:
		return 0.8 / 35
	case S_POINTS:
		return 0.6 / 30
	case S_MULTMAX:
		return 1.0
	case S_COMBO:
		return 0.6 / 0.6
	case S_MULTGAIN:
		return 0.6 / 40
	case S_STARTMULT:
		return 0.5 / 0.4
	case S_ORE:
		return 0.4 / 90
	case S_SPLIT:
		return 0.4 / 4
	case S_MULTI:
		return 0.9 / 15
	case S_CORR:
		return 0.6 / 25
	case S_CHAIN:
		return 0.8 / 4
	case S_CRIT:
		return 0.8 / 10
	case S_SPEED:
		return 0.5 / 25
	case S_RATE:
		return 0.6 / 25
	case S_SIGHT:
		return 0.3 / 4
	case S_HEARTS:
		return 1.3
	case S_BOSS:
		return 0.6 / 50
	case S_STATUS:
		return 0.6 / 70
	case S_EXPL:
		return 0.7
	}
	return 0.35 / 90 // single ball type
}

func rankArts() {
	for _, a := range artCatalog {
		p := 0.0
		for _, e := range a.effects {
			v := e.amt * statImpact(e.stat)
			if v < 0 {
				v *= 1.2 // drawbacks weigh a bit heavier
			}
			p += v
		}
		if a.kind >= 0 && a.kind < NREL {
			p += relicPower(a.kind)
		}
		a.power = p
	}
	list := append([]*Artifact(nil), artCatalog...)
	sort.SliceStable(list, func(x, y int) bool { return list[x].power < list[y].power })
	for i, a := range list {
		a.rarity = rarityByRank(i, len(list))
		a.col = rarInfo[a.rarity].col
	}
}

func (a *Artifact) desc() string {
	var p []string
	if a.kind >= 0 && a.kind < NREL {
		p = append(p, "* "+relics[a.kind].desc)
	}
	for _, e := range a.effects {
		d := statDef(e.stat)
		if e.amt >= 0 {
			p = append(p, "+ "+fmt.Sprintf(d.fmtPos, e.amt))
		} else {
			p = append(p, "- "+fmt.Sprintf(d.fmtNeg, -e.amt))
		}
	}
	return strings.Join(p, "\n")
}

func (g *Game) applyArtifact(a *Artifact) {
	for _, e := range a.effects {
		v := e.amt
		m := &g.mods
		switch {
		case e.stat == S_DMG:
			m.dmg += v / 100
		case e.stat == S_LIFE:
			m.life += v / 100
		case e.stat == S_MULTMAX:
			m.maxMult += v
		case e.stat == S_POINTS:
			m.points += v / 100
		case e.stat == S_MULTI:
			m.multi += v / 100
		case e.stat == S_CORR:
			m.corr *= 1 - v/100
		case e.stat == S_CHAIN:
			m.chain += v / 100
		case e.stat == S_CRIT:
			m.crit += v / 100
		case e.stat == S_SPEED:
			m.speed += v / 100
		case e.stat == S_RATE:
			m.rate *= 1 - v/100
		case e.stat == S_SIGHT:
			m.sight += int(v)
		case e.stat == S_COMBO:
			m.combo += v
		case e.stat == S_HEARTS:
			m.hearts += int(v)
		case e.stat == S_BOSS:
			m.boss += v / 100
		case e.stat == S_STATUS:
			m.status += v / 100
		case e.stat == S_EXPL:
			m.expl += v
		case e.stat == S_SPLIT:
			m.split += v
		case e.stat == S_MULTGAIN:
			m.multGain += v / 100
		case e.stat == S_STARTMULT:
			m.startMult += v
		case e.stat == S_ORE:
			m.ore += v / 100
		case e.stat >= S_TYPE:
			t := liveType(e.stat - S_TYPE)
			m.typeDmg[t] += v / 100
			if ev, ok := evoOf[t]; ok {
				m.typeDmg[ev] += v / 100 // the evolved form profits too
			}
		}
	}
	m := &g.mods
	m.dmg, m.life, m.speed = maxf(m.dmg, 0.2), maxf(m.life, 0.2), maxf(m.speed, 0.4)
	m.sight = maxi(m.sight, 3)
	m.maxMult = maxf(m.maxMult, 1.5)
	m.combo = maxf(m.combo, -1)
}

func maxf(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}

func randomArtOf(rar int, owned map[int]bool) *Artifact {
	var c []*Artifact
	for _, a := range artCatalog {
		if a.rarity == rar && !owned[a.id] && !a.stack {
			c = append(c, a)
		}
	}
	if len(c) == 0 {
		for _, a := range artCatalog {
			if !owned[a.id] && !a.stack {
				c = append(c, a)
			}
		}
	}
	if len(c) == 0 {
		return nil
	}
	return c[rand.Intn(len(c))]
}

// negCount: all negative effects the player carries (loadout traits + artifact drawbacks)
func (g *Game) negCount() int {
	n := 0
	for _, s := range g.loadout {
		n += s.v.neg
	}
	for _, st := range g.arts {
		n += st.a.neg * st.n
	}
	return n
}

// ---------------- timed bonus effects ----------------
const (
	BON_RAUSCH = iota
	BON_GOLD
	BON_FREI
	BON_FLUT
	BON_STILLE
	BON_SALVE
	NBON
)

var bonusInfo = [NBON]struct {
	name, desc string
	col        uint32
}{
	{"Rausch", "Doppelter Schaden", cRedL},
	{"Punkteregen", "Doppelte Punkte", cYellow},
	{"Dauerkombo", "Die Kombo bricht nicht ab", cGreen},
	{"Kugelflut", "+6 Kugeln auf dem Feld", cTeal},
	{"Stille", "Die Fäulnis erstarrt", 0xa0ffd8},
	{"Salve", "Jeder Schuss feuert 3 Kugeln", cOrange},
}

func (g *Game) addBonus(k int, dur float64) {
	g.bonus[k] = maxf(g.bonus[k], dur)
	g.toast(fmt.Sprintf("Bonus: %s - %s (%.0fs)", bonusInfo[k].name, bonusInfo[k].desc, dur), bonusInfo[k].col)
	playSound(sndUnlock)
}

func (g *Game) bon(k int) bool { return g.bonus[k] > 0 }
