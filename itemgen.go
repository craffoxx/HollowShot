package main

import (
	"fmt"
	"math/rand"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Item catalogues: 300 unique balls and 420 artifacts. Most items are purely
// positive, a few are purely negative (cursed - interesting with the Paria
// ball) and some mix both. Every item gets its own name and its own look.

// ---------------- balls ----------------

type BallLook struct {
	pat        int // base pattern (by ball type)
	mark       int // overlay motif (by dominant trait), -1 none
	c1, c2, c3 uint32
}

var ballCatalog []*BallVar
var pariaBall *BallVar

// compound names: trait prefix + base suffix ("Dorn" + "glut" = "Dornglut")
var baseSuffix = [NB][]string{
	B_BASIC:  {"kiesel", "murmel", "perle", "knopf", "stein", "kugel"},
	B_DIR:    {"pfeil", "bolzen", "speer", "lanze", "kompass", "nadel"},
	B_LIGHT:  {"funke", "blitz", "donner", "strahl", "gewitter", "zucken"},
	B_POISON: {"tropfen", "natter", "sumpf", "spore", "galle", "qualle"},
	B_BOMB:   {"bombe", "knaller", "mine", "granate", "böller", "zünder"},
	B_DRILL:  {"bohrer", "meißel", "wurm", "schraube", "hauer", "spitze"},
	B_SPLIT:  {"zwilling", "teiler", "spalter", "echo", "spiegel", "schwarm"},
	B_FROST:  {"frost", "reif", "zapfen", "flocke", "gletscher", "hagel"},
	B_FIRE:   {"glut", "flamme", "fackel", "lohe", "ofen", "brand"},
	B_GHOST:  {"geist", "schemen", "irrlicht", "spuk", "nebel", "seele"},
	B_VOID:   {"loch", "schlund", "leere", "abgrund", "nichts", "wirbel"},
	B_PRISM:  {"prisma", "regenbogen", "spektrum", "juwel", "facette", "glanz"},
}

var traitPrefix = [NTRAIT][]string{
	T_SCHARF: {"Dorn", "Klingen", "Zacken", "Schneid"}, T_ZAEH: {"Eisen", "Granit", "Stahl", "Fels"},
	T_FLINK: {"Wind", "Wirbel", "Schwalben", "Hasen"}, T_BILLIG: {"Glanz", "Silber", "Perlmutt", "Spiegel"},
	T_GIFTIG: {"Gift", "Schlangen", "Moder", "Kröten"}, T_BRENNEND: {"Brand", "Asche", "Zunder", "Feuer"},
	T_EISIG: {"Eis", "Schnee", "Raureif", "Polar"}, T_EXPLOSIV: {"Donner", "Krach", "Pulver", "Kanonen"},
	T_GELADEN: {"Sturm", "Funken", "Volt", "Gewitter"}, T_SPALTEND: {"Zwillings", "Spalt", "Doppel", "Schwarm"},
	T_PRAEZISE: {"Falken", "Adler", "Ziel", "Luchs"}, T_GIERIG: {"Gold", "Schatz", "Münz", "Kronen"},
	T_VAMPIR: {"Blut", "Vampir", "Nacht", "Fleder"}, T_SUCHEND: {"Jäger", "Spür", "Wolfs", "Fährten"},
	T_LEUCHTEND: {"Licht", "Sonnen", "Stern", "Morgen"}, T_LAEUTERND: {"Heil", "Weih", "Rein", "Engels"},
	T_RIESENTOETER: {"Helden", "Drachen", "Titan", "Recken"}, T_GROSS: {"Riesen", "Berg", "Koloss", "Mammut"},
	T_EWIG: {"Äonen", "Zeit", "Ur", "Ewig"}, T_KOSMISCH: {"Kosmos", "Galaxie", "Astral", "Nova"},
	T_STUMPF: {"Stumpf", "Rost", "Matsch", "Lahm"}, T_BRUECHIG: {"Glas", "Ton", "Bröckel", "Kreide"},
	T_TRAEGE: {"Schnecken", "Moor", "Schlamm", "Faul"}, T_TEUER: {"Trüb", "Grau", "Staub", "Fahl"},
	T_VERDERBT: {"Pest", "Fäulnis", "Seuchen", "Morast"}, T_WIRR: {"Irr", "Wirr", "Taumel", "Narren"},
	T_SCHWER: {"Blei", "Anker", "Klotz", "Wuchtig"}, T_INSTABIL: {"Chaos", "Wackel", "Beben", "Funkel"},
	T_WERTLOS: {"Bettel", "Lumpen", "Kupfer", "Blech"}, T_FLUECHTIG: {"Dunst", "Hauch", "Schatten", "Traum"},
	T_BLUTIG: {"Opfer", "Sühne", "Schmerz", "Pakt"},
	T_LANZE:  {"Lanzen", "Speer", "Stachel"}, T_KREUZ: {"Kreuz", "Kompass", "Stern"},
	T_HAMMER: {"Hammer", "Amboss", "Faust"}, T_WUCHT2: {"Wucht", "Ramm", "Koloss"},
	T_QUER: {"Quer", "Splitter", "Scherben"}, T_MOND: {"Mond", "Trabanten", "Orbit"}, T_FEUERSPUR: {"Glut", "Funken", "Schweif"},
}

// colour theme of each trait (used for textures)
var traitCol = [NTRAIT]uint32{
	T_SCHARF: 0xd8d8e8, T_ZAEH: 0x7a7a8a, T_FLINK: 0x9ff0e0, T_BILLIG: 0xf0f0ff, T_GIFTIG: 0x7ad040,
	T_BRENNEND: 0xff7020, T_EISIG: 0xa0e0ff, T_EXPLOSIV: 0xe04030, T_GELADEN: 0xf0e040, T_SPALTEND: 0xe880c0,
	T_PRAEZISE: 0xd0a060, T_GIERIG: 0xf0c030, T_VAMPIR: 0x9a1020, T_SUCHEND: 0x60a060, T_LEUCHTEND: 0xfff0a0,
	T_LAEUTERND: 0xffffff, T_RIESENTOETER: 0xe08020, T_GROSS: 0x8a6a4a, T_EWIG: 0x60d0c0, T_KOSMISCH: 0x6a40d0,
	T_STUMPF: 0x8a5a3a, T_BRUECHIG: 0xc0d8e0, T_TRAEGE: 0x5a5a30, T_TEUER: 0x8a8a8a, T_VERDERBT: 0x8a3a8a,
	T_WIRR: 0xd060a0, T_SCHWER: 0x4a4a5a, T_INSTABIL: 0xff60ff, T_WERTLOS: 0xa07050, T_FLUECHTIG: 0xb0b0c8,
	T_BLUTIG: 0xc01010,
	T_LANZE:  0xe0d090, T_KREUZ: 0xf0f0a0, T_HAMMER: 0xa0a0b0, T_WUCHT2: 0x8a7a6a, T_QUER: 0x6ab0d8, T_MOND: 0x6ad8ff, T_FEUERSPUR: 0xffb04a,
}

// positive counterpart of every drawback (the Paria ball turns them around)
var traitFlip = map[int]int{T_STUMPF: T_SCHARF, T_BRUECHIG: T_ZAEH, T_TRAEGE: T_FLINK, T_TEUER: T_BILLIG,
	T_VERDERBT: T_LAEUTERND, T_WIRR: T_SUCHEND, T_SCHWER: T_GROSS, T_INSTABIL: T_EXPLOSIV, T_WERTLOS: T_GIERIG,
	T_FLUECHTIG: T_EWIG, T_BLUTIG: T_VAMPIR}

func lowerFirst(s string) string {
	r, n := utf8.DecodeRuneInString(s)
	return string(unicode.ToLower(r)) + s[n:]
}

func buildBallCatalog() {
	ballCatalog = nil
	r := rand.New(rand.NewSource(91827))
	seen := map[string]bool{}
	names := map[string]bool{}
	add := func(base int, tr []int, name string) *BallVar {
		// every ball needs its own set of effects - the base type alone does not count
		key := fmt.Sprint(tr)
		if len(tr) == 0 {
			key = fmt.Sprint("base", base)
		}
		if seen[key] || (len(tr) > 0 && !ballDistinct(base, tr)) {
			return nil
		}
		v := &BallVar{id: len(ballCatalog), base: base, traits: tr}
		for _, t := range tr {
			if traits[t].power < 0 {
				v.neg++
			}
		}
		if name == "" {
			// dominant trait (strongest effect) names the ball
			ord := append([]int(nil), tr...)
			sort.SliceStable(ord, func(a, b int) bool { return absf(traits[ord[a]].power) > absf(traits[ord[b]].power) })
			for tries := 0; tries < 40 && name == ""; tries++ {
				t := ord[tries%len(ord)]
				p := traitPrefix[t][r.Intn(len(traitPrefix[t]))]
				sfx := baseSuffix[base][r.Intn(len(baseSuffix[base]))]
				nm := p + sfx
				if strings.HasSuffix(strings.ToLower(p), sfx[:1]) {
					nm = p + "-" + strings.ToUpper(sfx[:1]) + sfx[1:]
				}
				if !names[nm] {
					name = nm
				}
			}
			if name == "" {
				return nil
			}
		}
		seen[key] = true
		names[name] = true
		v.name = name
		v.look = makeBallLook(base, tr)
		ballCatalog = append(ballCatalog, v)
		return v
	}
	bases := genBases()
	for _, b := range bases {
		add(b, nil, ballDefs[b].name)
	}
	pariaBall = add(B_PARIA, nil, ballDefs[B_PARIA].name)
	var pos, neg []int
	for t := 0; t < NTRAIT; t++ {
		if traits[t].power > 0 {
			pos = append(pos, t)
		} else {
			neg = append(neg, t)
		}
	}
	pick := func(list []int, n int, used map[int]bool) []int {
		var out []int
		for tries := 0; len(out) < n && tries < 50; tries++ {
			t := list[r.Intn(len(list))]
			if used[t] {
				continue
			}
			ok := true
			for _, c := range conflicts {
				if (c[0] == t && used[c[1]]) || (c[1] == t && used[c[0]]) {
					ok = false
				}
			}
			if ok {
				used[t] = true
				out = append(out, t)
			}
		}
		return out
	}
	// 300 balls = 59 basic types + Paria + 240 variants with bonus effects
	// (135 positive, 21 negative, 84 mixed); the types take turns so every
	// type gets the same number of variants
	rr := 0
	fill := func(n int, gen func(used map[int]bool) []int) {
		for made, guard := 0, 0; made < n && guard < 5000; guard++ {
			base := bases[rr%len(bases)]
			rr++
			for tries := 0; tries < 300; tries++ {
				used := map[int]bool{}
				tr := gen(used)
				if len(tr) == 0 {
					continue
				}
				sort.Ints(tr)
				if add(base, tr, "") != nil {
					made++
					break
				}
			}
		}
	}
	fill(137, func(u map[int]bool) []int { return pick(pos, 1+r.Intn(2)+r.Intn(2), u) })
	fill(21, func(u map[int]bool) []int { return pick(neg, 1+r.Intn(2), u) })
	fill(86, func(u map[int]bool) []int { return append(pick(pos, 1+r.Intn(2), u), pick(neg, 1, u)...) })
	rankBalls()
}

// genBases: every ball type that is generated (retired types only live on
// as evolutions), Paria excluded
func genBases() []int {
	var out []int
	for b := 0; b < NB; b++ {
		if b != B_PARIA && !retiredBase[b] {
			out = append(out, b)
		}
	}
	return out
}

// baseDup: traits that only repeat what the base type already does
var baseDup = map[int][]int{
	B_POISON: {T_GIFTIG, T_KOSMISCH},
	B_FIRE:   {T_BRENNEND, T_KOSMISCH},
	B_FROST:  {T_EISIG, T_KOSMISCH},
	B_LIGHT:  {T_GELADEN},
	B_SPLIT:  {T_SPALTEND},
	B_BOMB:   {T_EXPLOSIV},
}

// setDiff counts the elements that are in exactly one of the two sets
func setDiff(a, b []int) (onlyA, onlyB int) {
	in := map[int]int{}
	for _, x := range a {
		in[x] |= 1
	}
	for _, x := range b {
		in[x] |= 2
	}
	for _, v := range in {
		switch v {
		case 1:
			onlyA++
		case 2:
			onlyB++
		}
	}
	return
}

// ballDistinct: a new ball must not repeat its base effect, must differ from
// every ball of the same type in at least two effects and must not be a
// subset (or superset) of another one
func ballDistinct(base int, tr []int) bool {
	for _, d := range baseDup[base] {
		for _, t := range tr {
			if t == d {
				return false
			}
		}
	}
	for _, o := range ballCatalog {
		if o.base != base || len(o.traits) == 0 {
			continue
		}
		a, b := setDiff(tr, o.traits)
		if a == 0 || b == 0 || a+b < 2 {
			return false
		}
	}
	return true
}

func absf(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}

func makeBallLook(base int, tr []int) BallLook {
	l := BallLook{pat: base, mark: -1, c1: ballDefs[base].col, c2: shade(ballDefs[base].col, -60), c3: cWhite}
	if len(tr) == 0 {
		return l
	}
	ord := append([]int(nil), tr...)
	sort.SliceStable(ord, func(a, b int) bool { return absf(traits[ord[a]].power) > absf(traits[ord[b]].power) })
	l.mark = ord[0]
	l.c1 = mix(ballDefs[base].col, traitCol[ord[0]], 0.55)
	if len(ord) > 1 {
		l.c2 = mix(traitCol[ord[1]], cBlack, 0.15)
	} else {
		l.c2 = mix(ballDefs[base].col, cBlack, 0.35)
	}
	l.c3 = mix(traitCol[ord[0]], cWhite, 0.5)
	return l
}

// purifiedBall: the Paria ball turns every drawback of a new ball into a boon
var purBalls = map[int]*BallVar{}

func purifiedBall(v *BallVar) *BallVar {
	if v.neg == 0 {
		return v
	}
	if p, ok := purBalls[v.id]; ok {
		return p
	}
	has := map[int]bool{}
	for _, t := range v.traits {
		has[t] = true
	}
	var tr []int
	for _, t := range v.traits {
		if traits[t].power >= 0 {
			tr = append(tr, t)
			continue
		}
		f := traitFlip[t]
		if has[f] {
			for c := 0; c < NTRAIT; c++ {
				if traits[c].power > 0 && !has[c] {
					f = c
					break
				}
			}
		}
		has[f] = true
		tr = append(tr, f)
	}
	sort.Ints(tr)
	p := &BallVar{id: v.id, base: v.base, traits: tr, rarity: v.rarity, name: v.name + " (geläutert)", pur: v.neg, power: v.power}
	p.look = makeBallLook(v.base, tr)
	purBalls[v.id] = p
	return p
}

// ---------------- artifacts ----------------

var artCatalog []*Artifact

type noun struct {
	w    string
	g    int // 0 m, 1 f, 2 n
	icon int
}

const (
	IC_RING = iota
	IC_AMULET
	IC_CROWN
	IC_SKULL
	IC_CHALICE
	IC_DAGGER
	IC_MIRROR
	IC_TOOTH
	IC_RUNESTONE
	IC_FEATHER
	IC_COIN
	IC_LANTERN
	IC_CHAIN
	IC_MASK
	IC_HOURGLASS
	IC_EYE
	IC_HEART
	IC_BOOK
	IC_HORN
	IC_SCEPTER
	IC_POTION
	IC_MUSHROOM
	IC_KEY
	IC_CRYSTAL
	NICON
)

var artNouns = []noun{{"Ring", 0, IC_RING}, {"Reif", 0, IC_RING}, {"Amulett", 2, IC_AMULET}, {"Anhänger", 0, IC_AMULET},
	{"Krone", 1, IC_CROWN}, {"Diadem", 2, IC_CROWN}, {"Schädel", 0, IC_SKULL}, {"Kelch", 0, IC_CHALICE}, {"Pokal", 0, IC_CHALICE},
	{"Dolch", 0, IC_DAGGER}, {"Klinge", 1, IC_DAGGER}, {"Spiegel", 0, IC_MIRROR}, {"Zahn", 0, IC_TOOTH}, {"Fang", 0, IC_TOOTH},
	{"Runenstein", 0, IC_RUNESTONE}, {"Feder", 1, IC_FEATHER}, {"Münze", 1, IC_COIN}, {"Taler", 0, IC_COIN},
	{"Laterne", 1, IC_LANTERN}, {"Kette", 1, IC_CHAIN}, {"Maske", 1, IC_MASK}, {"Sanduhr", 1, IC_HOURGLASS},
	{"Auge", 2, IC_EYE}, {"Herz", 2, IC_HEART}, {"Buch", 2, IC_BOOK}, {"Grimoire", 2, IC_BOOK}, {"Horn", 2, IC_HORN},
	{"Zepter", 2, IC_SCEPTER}, {"Elixier", 2, IC_POTION}, {"Fläschchen", 2, IC_POTION}, {"Pilz", 0, IC_MUSHROOM},
	{"Schlüssel", 0, IC_KEY}, {"Kristall", 0, IC_CRYSTAL}, {"Splitter", 0, IC_CRYSTAL}}

type statTheme struct {
	adj []string // adjective stems (declined by noun gender)
	gen []string // genitive phrases
	col uint32
}

func statTheme_(s int) statTheme {
	switch s {
	case S_DMG:
		return statTheme{[]string{"Blutrot", "Wütend", "Grimmig"}, []string{"der Wut", "des Zorns", "der Schlacht"}, 0xd83030}
	case S_LIFE:
		return statTheme{[]string{"Moosgrün", "Zäh", "Beständig"}, []string{"der Ausdauer", "des Atems", "der Geduld"}, 0x5ab040}
	case S_MULTMAX:
		return statTheme{[]string{"Violett", "Ekstatisch", "Rauschend"}, []string{"der Ekstase", "des Rausches", "der Fülle"}, 0xa060e0}
	case S_POINTS:
		return statTheme{[]string{"Golden", "Prunkvoll", "Reich"}, []string{"des Reichtums", "des Glücks", "der Gier"}, 0xf0c030}
	case S_MULTI:
		return statTheme{[]string{"Gespiegelt", "Doppelt", "Zwiefach"}, []string{"der Zwillinge", "des Echos", "der Zwei"}, 0xe880c0}
	case S_CORR:
		return statTheme{[]string{"Heilig", "Rein", "Geweiht"}, []string{"der Reinheit", "des Lichts", "der Läuterung"}, 0xf0f0ff}
	case S_CHAIN:
		return statTheme{[]string{"Rußig", "Glühend", "Lodernd"}, []string{"der Ketten", "des Funkenflugs", "der Detonation"}, 0xff7020}
	case S_CRIT:
		return statTheme{[]string{"Geschliffen", "Scharf", "Präzise"}, []string{"des Falken", "der Präzision", "des Treffers"}, 0xd0d8e8}
	case S_SPEED:
		return statTheme{[]string{"Windig", "Flink", "Schnell"}, []string{"des Windes", "der Eile", "des Sturms"}, 0x80e8e0}
	case S_RATE:
		return statTheme{[]string{"Hastig", "Rastlos", "Ungeduldig"}, []string{"der Hast", "des Trommelfeuers", "der Salven"}, 0xffb040}
	case S_SIGHT:
		return statTheme{[]string{"Leuchtend", "Hell", "Strahlend"}, []string{"der Sicht", "der Fackel", "des Mondes"}, 0xfff0a0}
	case S_COMBO:
		return statTheme{[]string{"Rhythmisch", "Taktvoll", "Tanzend"}, []string{"des Rhythmus", "des Taktes", "des Tanzes"}, 0x40c0ff}
	case S_HEARTS:
		return statTheme{[]string{"Rubinrot", "Lebendig", "Pochend"}, []string{"des Lebens", "der Heilung", "des Herzens"}, 0xff4060}
	case S_BOSS:
		return statTheme{[]string{"Mutig", "Kühn", "Heldenhaft"}, []string{"der Helden", "des Drachentöters", "der Recken"}, 0xe08020}
	case S_STATUS:
		return statTheme{[]string{"Alchemistisch", "Brodelnd", "Elementar"}, []string{"der Elemente", "der Alchemie", "des Kessels"}, 0x60d080}
	case S_EXPL:
		return statTheme{[]string{"Explosiv", "Donnernd", "Krachend"}, []string{"des Donners", "des Pulvers", "der Sprengkraft"}, 0xe04030}
	case S_SPLIT:
		return statTheme{[]string{"Kristallin", "Funkelnd", "Splitternd"}, []string{"der Splitter", "des Händlers", "der Kristalle"}, 0xd86aa8}
	case S_MULTGAIN:
		return statTheme{[]string{"Feurig", "Eifrig", "Brennend"}, []string{"des Eifers", "der Glut", "der Leidenschaft"}, 0xff5020}
	case S_STARTMULT:
		return statTheme{[]string{"Erwacht", "Wach", "Früh"}, []string{"des Morgens", "des Erwachens", "der Dämmerung"}, 0xffd080}
	case S_ORE:
		return statTheme{[]string{"Erzbeschlagen", "Bergmännisch", "Glänzend"}, []string{"der Bergleute", "der Erzader", "des Stollens"}, 0xc8a050}
	}
	if s >= S_TYPE {
		b := s - S_TYPE
		n := strings.TrimSuffix(ballDefs[b].name, "kugel")
		return statTheme{[]string{"Verzaubert", "Gesegnet", "Geprägt"}, []string{"der " + n + "kunst", "des " + n + "meisters", "der " + n + "zunft"}, ballDefs[b].col}
	}
	return statTheme{[]string{"Seltsam"}, []string{"des Rätsels"}, cGrey3}
}

var curseAdj = []string{"Verflucht", "Rostig", "Zersplittert", "Finster", "Verdorben", "Gebrochen", "Hohl", "Wahnsinnig", "Vergessen", "Unheilig"}
var curseGen = []string{"des Unglücks", "der Verdammnis", "des Fluchs", "der Qual", "des Verderbens", "der Schatten"}

func adjForm(a string, g int) string { return a + []string{"er", "e", "es"}[g] }

var artKeys [][]string

// artDistinct: an artifact's effects must not be a subset or superset of
// another artifact's effects (amounts ignored)
func artDistinct(ks []string) bool {
	for _, o := range artKeys {
		in := map[string]int{}
		for _, k := range ks {
			in[k] |= 1
		}
		for _, k := range o {
			in[k] |= 2
		}
		a, b := 0, 0
		for _, v := range in {
			if v == 1 {
				a++
			} else if v == 2 {
				b++
			}
		}
		if a == 0 || b == 0 {
			return false
		}
	}
	return true
}

func buildArtCatalog() {
	artCatalog = nil
	// the multiplier crystal from the shop counts as an existing artifact
	artKeys = [][]string{{fmt.Sprintf("%d%v", S_MULTMAX, true)}}
	r := rand.New(rand.NewSource(66231))
	seen := map[string]bool{}
	names := map[string]bool{}
	pickStat := func() int {
		if r.Float64() < 0.18 {
			return S_TYPE + r.Intn(B_PARIA)
		}
		return r.Intn(S_TYPE)
	}
	// fixed shares: 252 positive, 50 cursed, 118 mixed
	plan := []struct{ n, pos, neg int }{{252, 1, 0}, {50, 0, 1}, {118, 2, 1}}
	pi, made := 0, 0
	for tries := 0; len(artCatalog) < 420 && tries < 200000; tries++ {
		if made >= plan[pi].n {
			pi, made = pi+1, 0
			if pi >= len(plan) {
				break
			}
		}
		npos, nneg := plan[pi].pos, plan[pi].neg
		// sizes are chosen so that no artifact can be contained in another:
		// boons 2-3 effects, cursed 2 drawbacks, mixed 2+1
		if npos == 1 {
			npos += 1 + r.Intn(2)
		}
		if npos == 0 {
			nneg = 2
		}
		before := len(artCatalog)
		var eff []Effect
		used := map[int]bool{}
		for k := 0; k < 60 && len(eff) < npos; k++ {
			s := pickStat()
			d := statDef(s)
			if used[s] || len(d.pos) == 0 {
				continue
			}
			used[s] = true
			i := r.Intn(len(d.pos))
			if nneg > 0 && i < len(d.pos)-1 {
				i++ // mixed artifacts carry stronger boons
			}
			eff = append(eff, Effect{s, d.pos[i]})
		}
		for k := 0; k < 60 && len(eff) < npos+nneg; k++ {
			s := pickStat()
			d := statDef(s)
			if used[s] || len(d.neg) == 0 {
				continue
			}
			used[s] = true
			eff = append(eff, Effect{s, -d.neg[r.Intn(len(d.neg))]})
		}
		if len(eff) == 0 {
			continue
		}
		sort.SliceStable(eff, func(a, b int) bool { return eff[a].amt > eff[b].amt })
		var ks []string
		for _, e := range eff {
			ks = append(ks, fmt.Sprintf("%d%v", e.stat, e.amt > 0))
		}
		sort.Strings(ks)
		key := strings.Join(ks, ",")
		if seen[key] || !artDistinct(ks) {
			continue
		}
		a := &Artifact{effects: eff, kind: -1}
		for _, e := range eff {
			if e.amt < 0 {
				a.neg++
			}
		}
		// name and look follow the main effect
		main := eff[0].stat
		th := statTheme_(main)
		for tries := 0; tries < 60 && a.name == ""; tries++ {
			nn := artNouns[r.Intn(len(artNouns))]
			var nm string
			if npos == 0 {
				nm = adjForm(curseAdj[r.Intn(len(curseAdj))], nn.g) + " " + nn.w + " " + curseGen[r.Intn(len(curseGen))]
			} else {
				nm = adjForm(th.adj[r.Intn(len(th.adj))], nn.g) + " " + nn.w
				if len(eff) > 1 && eff[1].amt > 0 {
					th2 := statTheme_(eff[1].stat)
					nm += " " + th2.gen[r.Intn(len(th2.gen))]
				} else if r.Float64() < 0.5 {
					nm += " " + th.gen[r.Intn(len(th.gen))]
				}
			}
			if !names[nm] {
				a.name, a.icon = nm, nn.icon
			}
		}
		if a.name == "" {
			continue
		}
		seen[key] = true
		artKeys = append(artKeys, ks)
		names[a.name] = true
		a.c1 = th.col
		if npos == 0 {
			a.c1 = mix(th.col, 0x3a1a3a, 0.6)
		}
		a.id = len(artCatalog)
		artCatalog = append(artCatalog, a)
		if len(artCatalog) > before {
			made++
		}
	}
	rankArts()
	for _, a := range artCatalog {
		a.c2 = rarInfo[a.rarity].col
	}
	addQuiver()
	quiverArt.icon, quiverArt.c1, quiverArt.c2 = IC_CRYSTAL, 0x5ac8ff, cWhite
}

// purifiedArt: with the Paria ball every drawback of a new artifact becomes a boon
var purArts = map[int]*Artifact{}

func purifiedArt(a *Artifact) *Artifact {
	if a.neg == 0 {
		return a
	}
	if p, ok := purArts[a.id]; ok {
		return p
	}
	p := *a
	p.effects = nil
	for _, e := range a.effects {
		if e.amt < 0 {
			d := statDef(e.stat)
			mag := -e.amt
			if len(d.pos) > 0 {
				mag = d.pos[0]
			}
			e.amt = mag
		}
		p.effects = append(p.effects, e)
	}
	p.pur, p.neg = a.neg, 0
	p.name = a.name + " (geläutert)"
	purArts[a.id] = &p
	return &p
}

// hasParia: the Paria ball no longer turns new drawbacks into boons (v1.21)
func (g *Game) hasParia() bool {
	return false
}

func (g *Game) hasPariaBall() bool {
	for _, sl := range g.loadout {
		if sl.v.base == B_PARIA {
			return true
		}
	}
	return false
}

// parCount: everything that feeds the Paria ball - current drawbacks plus
// the ones it has already turned around
func (g *Game) parCount() int {
	n := 0
	for _, s := range g.loadout {
		n += s.v.neg + s.v.pur
	}
	for _, st := range g.arts {
		n += (st.a.neg + st.a.pur) * st.n
	}
	return n
}
