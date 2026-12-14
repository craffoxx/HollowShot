package main

import (
	"fmt"
	"math"
	"math/rand"
	"sort"
	"strings"
)

// Hand-made artifacts: 60 relics, every one with its own special ability.
// Each relic exists as a plain version and in 4 variants: 3 with one extra
// boon and 1 with a strong boon plus a drawback (never the same boon).
// 60 x 5 = 300 artifacts.

const (
	R_PHOENIX = iota
	R_DONNERHORN
	R_TOTENGLOCKE
	R_FUNKENSCHALE
	R_RACHEDORN
	R_SANDUHR
	R_ECHOSTEIN
	R_GLUECKSTALER
	R_KRISTALLHERZ
	R_BLUTMOND
	R_SEHERAUGE
	R_ZORNKRONE
	R_FROSTSIEGEL
	R_VAMPIRZAHN
	R_KRIEGSTROMMEL
	R_SCHMIEDEHAMMER
	R_HAENDLERBRIEF
	R_EWIGEFLAMME
	R_SEELENKRUG
	R_KETTENGLIED
	R_STURMGLAS
	R_LEUCHTTURM
	R_RUECKKEHR
	R_SPIEGELSCHERBE
	R_SCHWARZEPERLE
	R_ZWILLINGSSTERN
	R_KANONENROHR
	R_PANZERHANDSCHUH
	R_WINDROSE
	R_STAMPFSTEIN
	R_WURFNETZ
	R_AHNENTOTEM
	R_GLUECKSKLEE
	R_SPRENGMEISTER
	R_FROSTKERN
	R_GIFTPHIOLE
	R_ZAUBERSTAB
	R_BOGENSEHNE
	R_GOLDGANS
	R_WUERFELBECHER
	R_SCHICKSALSMASKE
	R_HERZAMULETT
	R_STERNENSTAUB
	R_SCHATTENMANTEL
	R_KOMETENMANTEL
	R_FEILSCHER
	R_DIEBESHAND
	R_PILGERSTAB
	R_RAUSCHKELCH
	R_SICHELMOND
	R_SEELENLATERNE
	R_BIENENKOENIGIN
	R_ZIELFERNROHR
	R_SAMMLERBEUTEL
	R_PRISMENSTEIN
	R_ERZMAGNET
	R_LEBENSBAUM
	R_FLUCHBRECHER
	R_FUNKENREGEN
	R_RUHMESBANNER
	NREL
)

type relicDef struct {
	name  string
	gen   int // grammatical gender: 0 der, 1 die, 2 das
	icon  int
	col   uint32
	power float64
	desc  string
}

var relics = [NREL]relicDef{
	R_PHOENIX:         {"Phönixfeder", 1, IC_FEATHER, 0xff8a3a, 2.4, "Verhindert einmal pro Akt (5 Ebenen) einen Herzverlust."},
	R_DONNERHORN:      {"Donnerhorn", 2, IC_HORN, 0xe8d040, 1.6, "Jeder 10. Schuss entfesselt 6 Blitze in nahe Pixel."},
	R_TOTENGLOCKE:     {"Totenglocke", 1, IC_SKULL, 0xb0b0c0, 1.7, "Kugeln explodieren, wenn sie verschwinden."},
	R_FUNKENSCHALE:    {"Funkenschale", 1, IC_CHALICE, 0xffa040, 1.4, "Zerstörte Pixel sprühen manchmal Funken auf ihre Nachbarn."},
	R_RACHEDORN:       {"Rachedorn", 0, IC_DAGGER, 0xd03050, 1.5, "Ein Herzverlust löst eine riesige Schockwelle aus und löscht alle Bossgeschosse."},
	R_SANDUHR:         {"Sanduhr der Geduld", 1, IC_HOURGLASS, 0xe8d8a0, 1.3, "Alle Zeitlimits sind 25 Sekunden länger."},
	R_ECHOSTEIN:       {"Echostein", 0, IC_RUNESTONE, 0xa0a0ff, 2.2, "Jeder Schuss wird kurz darauf als halb so starke Kopie wiederholt."},
	R_GLUECKSTALER:    {"Glückstaler", 0, IC_COIN, 0xf0c030, 1.3, "Je 40 zerstörte Pixel bringen 1 Splitter."},
	R_KRISTALLHERZ:    {"Kristallherz", 2, IC_HEART, 0x7ad8ff, 2.0, "In Bosskämpfen schützt dich ein Schild vor dem ersten Treffer."},
	R_BLUTMOND:        {"Blutmond", 0, IC_EYE, 0xa01020, 1.4, "60% mehr Schaden, solange du nur 1 Herz hast."},
	R_SEHERAUGE:       {"Seherauge", 2, IC_EYE, 0x9ad0ff, 1.1, "Deckt zu Beginn jeder Ebene Truhen, Runen und Splitter auf."},
	R_ZORNKRONE:       {"Zornkrone", 1, IC_CROWN, 0xff5030, 1.7, "Kritische Treffer lösen kleine Explosionen aus."},
	R_FROSTSIEGEL:     {"Frostsiegel", 2, IC_RUNESTONE, 0x9fe4ff, 1.3, "Kugeltreffer verlangsamen Bosse."},
	R_VAMPIRZAHN:      {"Vampirzahn", 0, IC_TOOTH, 0xb01030, 1.8, "Je 400 zerstörte Pixel heilen 1 Herz."},
	R_KRIEGSTROMMEL:   {"Kriegstrommel", 1, IC_HORN, 0xc06030, 1.5, "Je höher die Kombo, desto schneller feuerst du."},
	R_SCHMIEDEHAMMER:  {"Schmiedehammer", 0, IC_SCEPTER, 0x9a9aa8, 1.6, "Nach jeder Ebene steigt mit 35% Chance eine Kugel eine Stufe auf."},
	R_HAENDLERBRIEF:   {"Händlerbrief", 0, IC_BOOK, 0xd8b070, 1.2, "Alle Händlerpreise sind 25% günstiger."},
	R_EWIGEFLAMME:     {"Ewige Flamme", 1, IC_LANTERN, 0xff7020, 1.6, "Deine Kombo fällt nie unter x1,5."},
	R_SEELENKRUG:      {"Seelenkrug", 0, IC_POTION, 0x8a6ad8, 1.0, "30% mehr Seelen am Ende des Runs."},
	R_KETTENGLIED:     {"Kettenglied", 2, IC_CHAIN, 0xc0c0d0, 1.4, "Zerstörte Pixel lösen manchmal einen Strahl durch 6 Pixel aus."},
	R_STURMGLAS:       {"Sturmglas", 2, IC_CRYSTAL, 0xe8e060, 1.5, "Alle 6 Sekunden schlägt ein Blitz in den Boss oder nahe Pixel."},
	R_LEUCHTTURM:      {"Leuchtturm", 0, IC_LANTERN, 0xfff0a0, 1.2, "Alle 8 Sekunden reinigt eine Lichtwelle die Fäulnis um dich."},
	R_RUECKKEHR:       {"Rückkehrfeder", 1, IC_FEATHER, 0x6ae0c0, 1.8, "Kugeln kehren nach Ablauf ihrer Zeit einmal zu dir zurück."},
	R_SPIEGELSCHERBE:  {"Zeitspiegel", 1, IC_MIRROR, 0xd8e8ff, 1.8, "12% Chance, einen Treffer abzuwehren. Deine Kugeln fangen Bossgeschosse in ihrer Nähe ab und verlangsamen die übrigen."},
	R_SCHWARZEPERLE:   {"Schwarze Perle", 1, IC_AMULET, 0x5a2a7a, 1.7, "Je 400 zerstörte Pixel öffnet sich ein kurzes schwarzes Loch."},
	R_ZWILLINGSSTERN:  {"Zwillingsstern", 0, IC_CRYSTAL, 0xffe0a0, 1.6, "Jeder Schuss feuert zusätzlich eine kleine Begleitkugel."},
	R_KANONENROHR:     {"Kanonenrohr", 2, IC_SCEPTER, 0x6a6a7a, 1.5, "Der erste Treffer jeder Kugel richtet doppelten Schaden an."},
	R_PANZERHANDSCHUH: {"Panzerhandschuh", 0, IC_RING, 0x8a8aa0, 1.3, "Nach einem Dash 2 Sekunden lang 40% mehr Schaden."},
	R_WINDROSE:        {"Windrose", 1, IC_FEATHER, 0xa0e0ff, 1.1, "Dein Dash lädt doppelt so schnell."},
	R_STAMPFSTEIN:     {"Stampfstein", 0, IC_RUNESTONE, 0xa07a4a, 1.4, "Am Ende jedes Dashs entsteht eine Schockwelle."},
	R_WURFNETZ:        {"Wurfnetz", 2, IC_CHAIN, 0xd0d0b0, 1.2, "Bosse sind die ersten 8 Sekunden jedes Kampfes verlangsamt."},
	R_AHNENTOTEM:      {"Ahnentotem", 2, IC_MASK, 0xc08a4a, 1.6, "Jeder besiegte Boss gibt dir ein maximales Herz mehr (bis +3)."},
	R_GLUECKSKLEE:     {"Glücksklee", 0, IC_MUSHROOM, 0x5ad05a, 1.1, "Truhen geben 15 Splitter extra."},
	R_SPRENGMEISTER:   {"Sprengmeisterbuch", 2, IC_BOOK, 0xff6030, 1.4, "Explosionen setzen Pixel in Brand."},
	R_FROSTKERN:       {"Frostkern", 0, IC_CRYSTAL, 0xc0f0ff, 1.4, "Explosionen frieren ihren Rand ein."},
	R_GIFTPHIOLE:      {"Giftphiole", 1, IC_POTION, 0x8ad040, 1.4, "Vergiftete Pixel platzen beim Zerstören in einer Giftwolke."},
	R_ZAUBERSTAB:      {"Zauberstab", 0, IC_SCEPTER, 0xc070ff, 1.5, "Schleuderschüsse richten doppelten Schaden an."},
	R_BOGENSEHNE:      {"Bogensehne", 1, IC_CHAIN, 0xc0a060, 1.4, "Schleuderschüsse durchbohren die ersten 4 Pixel."},
	R_GOLDGANS:        {"Goldene Gans", 1, IC_COIN, 0xffd040, 1.4, "Nach jeder Ebene 10% Zinsen auf deine Splitter (bis 10)."},
	R_WUERFELBECHER:   {"Würfelbecher", 0, IC_CHALICE, 0xf0f0f0, 1.3, "Jede Ebene ein zufälliger Bonus von 20%: Schaden, Tempo, Punkte oder Lebensdauer."},
	R_SCHICKSALSMASKE: {"Schicksalsmaske", 1, IC_MASK, 0x7a1a3a, 2.0, "80% mehr Schaden - aber nur noch 1 maximales Herz."},
	R_HERZAMULETT:     {"Herzamulett", 2, IC_AMULET, 0xff6a8a, 1.6, "Jede 3. abgeschlossene Ebene heilt 1 Herz."},
	R_STERNENSTAUB:    {"Sternenstaub", 0, IC_POTION, 0xb0a0ff, 1.5, "Je 60 zerstörte Pixel fällt eine Sternschnuppe vom Himmel."},
	R_SCHATTENMANTEL:  {"Schattenmantel", 0, IC_MASK, 0x4a4a6a, 1.3, "Nach einem Treffer bist du doppelt so lange unverwundbar."},
	R_KOMETENMANTEL:   {"Kometenmantel", 0, IC_FEATHER, 0xffb050, 1.3, "Deine Figur schürft Gestein ab, an dem sie entlangfliegt."},
	R_FEILSCHER:       {"Feilscherzunge", 1, IC_TOOTH, 0xd8a070, 1.0, "Das erste Neu-Würfeln bei jedem Händlerbesuch ist gratis."},
	R_DIEBESHAND:      {"Diebeshandschuh", 0, IC_RING, 0x6a5a4a, 1.2, "15% Chance, dass ein Kauf beim Händler gratis ist."},
	R_PILGERSTAB:      {"Pilgerstab", 0, IC_SCEPTER, 0xc0a070, 1.2, "Jede Ebene ohne Herzverlust bringt 8 Splitter."},
	R_RAUSCHKELCH:     {"Rauschkelch", 0, IC_CHALICE, 0xd060e0, 1.6, "Ab Kombo x3 richten alle Kugeln 35% mehr Schaden an."},
	R_SICHELMOND:      {"Sichelmond", 0, IC_AMULET, 0xe0e0a0, 1.5, "Kugeln werden mit jedem Abprall stärker (bis +80%)."},
	R_SEELENLATERNE:   {"Seelenlaterne", 1, IC_LANTERN, 0x8ad0ff, 1.1, "Jeder besiegte Boss bringt 25 Splitter extra."},
	R_BIENENKOENIGIN:  {"Bienenkönigin", 1, IC_CROWN, 0xf0c020, 1.4, "Alle 10 Sekunden schwärmt eine Biene aus und greift Pixel an."},
	R_ZIELFERNROHR:    {"Zielfernrohr", 2, IC_EYE, 0x80a0a0, 1.3, "Treffer weit von dir entfernt richten 35% mehr Schaden an."},
	R_SAMMLERBEUTEL:   {"Sammlerbeutel", 0, IC_KEY, 0xb08a5a, 1.4, "3% mehr Schaden für jedes Artefakt in deiner Tasche."},
	R_PRISMENSTEIN:    {"Prismenstein", 0, IC_CRYSTAL, 0xff9ad0, 2.0, "Abpraller vergiften, entzünden oder vereisen oft die Stelle."},
	R_ERZMAGNET:       {"Erzmagnet", 0, IC_KEY, 0xd04040, 1.0, "Erz und Kristall nehmen dreifachen Schaden."},
	R_LEBENSBAUM:      {"Lebensbaumsamen", 0, IC_MUSHROOM, 0x5ab040, 1.5, "Alle 150 Sekunden heilst du 1 Herz."},
	R_FLUCHBRECHER:    {"Fluchbrecher", 0, IC_KEY, 0xa050c0, 1.0, "Flüche entfesseln keine Fäulnis mehr, sondern geben 3 Splitter."},
	R_FUNKENREGEN:     {"Funkenregen", 0, IC_HORN, 0xffd060, 1.5, "Jede Explosion versprüht vier Splitterfunken."},
	R_RUHMESBANNER:    {"Ruhmesbanner", 2, IC_BOOK, 0xe8c040, 1.8, "Jeder besiegte Boss hebt alle deine Kugeln eine Stufe an."},
}

// relicPower: strength of the special in stat-power units (for rarity)
func relicPower(k int) float64 { return relics[k].power }

func buildRelicCatalog() {
	artCatalog = nil
	r := rand.New(rand.NewSource(55117))
	names := map[string]bool{}
	pickStat := func(used map[int]bool, neg bool) int {
		for tries := 0; tries < 80; tries++ {
			var s int
			if r.Float64() < 0.15 {
				s = S_TYPE + r.Intn(B_PARIA)
			} else {
				s = r.Intn(S_TYPE)
			}
			d := statDef(s)
			if used[s] || (neg && len(d.neg) == 0) || (!neg && len(d.pos) == 0) {
				continue
			}
			used[s] = true
			return s
		}
		return -1
	}
	add := func(k int, eff []Effect) *Artifact {
		rd := relics[k]
		a := &Artifact{id: len(artCatalog), kind: k, effects: eff, icon: rd.icon, c1: rd.col}
		for _, e := range eff {
			if e.amt < 0 {
				a.neg++
			}
		}
		if len(eff) == 0 {
			a.name = rd.name
		} else {
			// the strongest boon names the variant
			main := eff[0].stat
			th := statTheme_(main)
			for tries := 0; tries < 30 && a.name == ""; tries++ {
				nm := adjForm(th.adj[r.Intn(len(th.adj))], rd.gen) + " " + rd.name
				if strings.Contains(rd.name, " ") {
					// two-word names ("Ewige Flamme"): use a genitive instead
					nm = rd.name + " " + th.gen[r.Intn(len(th.gen))]
				}
				if !names[nm] {
					a.name = nm
				}
			}
			if a.name == "" {
				return nil
			}
		}
		names[a.name] = true
		artCatalog = append(artCatalog, a)
		return a
	}
	for k := 0; k < NREL; k++ {
		add(k, nil)
		seen := map[string]bool{}
		usedBoon := map[int]bool{}
		for v, guard := 0, 0; v < 4 && guard < 200; guard++ {
			used := map[int]bool{}
			var eff []Effect
			if v < 3 {
				s := pickStat(used, false)
				if s < 0 || usedBoon[s] {
					continue
				}
				d := statDef(s)
				eff = append(eff, Effect{s, d.pos[r.Intn(len(d.pos))]})
				usedBoon[s] = true
			} else {
				s := pickStat(used, false)
				n := pickStat(used, true)
				if s < 0 || n < 0 {
					continue
				}
				if usedBoon[s] {
					continue // would contain a single-boon variant
				}
				d, dn := statDef(s), statDef(n)
				eff = []Effect{{s, d.pos[len(d.pos)-1]}, {n, -dn.neg[r.Intn(len(dn.neg))]}}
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
			if seen[key] {
				continue
			}
			if add(k, eff) != nil {
				seen[key] = true
				v++
			}
		}
	}
	rankArts()
	for _, a := range artCatalog {
		a.c2 = rarInfo[a.rarity].col
	}
	addQuiver()
	quiverArt.icon, quiverArt.c1, quiverArt.c2 = IC_CRYSTAL, 0x5ac8ff, cWhite
}

// ---------------- runtime state ----------------

type relicState struct {
	n         [NREL]int // owned count per relic
	phoenix   bool      // used on this level
	shield    bool
	shots     int
	pixels    int
	tStorm    float64
	tLight    float64
	tBee      float64
	tTree     float64
	dashBuff  float64
	wasDash   bool
	hurtLevel bool
	dice      int
	freeRoll  bool
	depth     int
	levelT    float64
}

func (g *Game) rel(k int) bool { return g.rs.n[k] > 0 }

// recalcRelics: count relics and apply the passive ones
func (g *Game) recalcRelics() {
	g.rs.n = [NREL]int{}
	for _, st := range g.arts {
		if st.a.kind >= 0 && st.a.kind < NREL {
			g.rs.n[st.a.kind]++
		}
	}
	m := &g.mods
	if g.rel(R_AHNENTOTEM) {
		m.hearts += minI(g.bossKills, 3)
	}
	if g.rel(R_SCHICKSALSMASKE) {
		m.dmg *= 1.8
	}
	if g.rel(R_SAMMLERBEUTEL) {
		m.dmg *= 1 + 0.03*float64(len(g.arts))
	}
	if g.rel(R_WINDROSE) {
		m.dashMul = 0.5
	}
}

// relicDmgMul: conditional damage multipliers for one ball hit
func (g *Game) relicDmgMul(b *Ball) float64 {
	f := 1.0
	if g.rel(R_BLUTMOND) && g.hearts <= 1 {
		f *= 1.6
	}
	if g.rel(R_PANZERHANDSCHUH) && g.rs.dashBuff > 0 {
		f *= 1.4
	}
	if g.rel(R_RAUSCHKELCH) && g.mult >= 3 {
		f *= 1.35
	}
	if g.rel(R_SICHELMOND) {
		f *= 1 + math.Min(0.8, 0.08*float64(b.bounces))
	}
	if g.rel(R_ZIELFERNROHR) && math.Hypot(b.x-g.lx, b.y-g.ly) > 14 {
		f *= 1.35
	}
	if g.rel(R_ZAUBERSTAB) && b.sling {
		f *= 2
	}
	if g.rel(R_WUERFELBECHER) && g.rs.dice == 0 {
		f *= 1.2
	}
	return f
}

// relicHitMul: first-hit and material bonuses for a terrain hit
func (g *Game) relicHitMul(b *Ball, ci int) float64 {
	f := 1.0
	if g.rel(R_KANONENROHR) && !b.firstHit {
		f *= 2
	}
	b.firstHit = true
	if g.rel(R_ERZMAGNET) {
		if m := g.w.mat[ci]; m == ORE || m == CRYSTAL {
			f *= 3
		}
	}
	return f
}

// relicPierce: sling shots with the bow string pass through some pixels
func (g *Game) relicPierce(b *Ball) bool {
	if g.rel(R_BOGENSEHNE) && b.sling && b.pierce < 4 {
		b.pierce++
		return true
	}
	return false
}

func (g *Game) relicFire(sl Slot, a float64, sling bool, balls []*Ball) {
	for _, b := range balls {
		b.sling = sling
		if g.rel(R_WUERFELBECHER) {
			switch g.rs.dice {
			case 1:
				setSpeed(b, math.Hypot(b.vx, b.vy)*1.2)
			case 3:
				b.life *= 1.2
				b.maxAge *= 1.2
			}
		}
	}
	g.rs.shots++
	if g.rel(R_DONNERHORN) && g.rs.shots%10 == 0 {
		w := g.w
		for k := 0; k < 6; k++ {
			for tries := 0; tries < 20; tries++ {
				aa := g.rnd() * 6.283
				d := 2 + g.rnd()*8
				tx, ty := int(g.lx+math.Cos(aa)*d), int(g.ly+math.Sin(aa)*d)
				if w.in(tx, ty) && w.mat[w.idx(tx, ty)] != EMPTY && w.mat[w.idx(tx, ty)] != BEDROCK {
					g.bolt(g.lx, g.ly, float64(tx)+0.5, float64(ty)+0.5)
					g.areaDmg(float64(tx)+0.5, float64(ty)+0.5, 1.2, g.ballDmg(B_LIGHT, sl.lvl)*3)
					break
				}
			}
		}
	}
	if g.rel(R_ECHOSTEIN) {
		g.pendShots = append(g.pendShots, pendShot{sl, a, 0.3})
	}
	if g.rel(R_ZWILLINGSSTERN) && len(balls) > 0 {
		b := balls[0]
		sp := math.Hypot(b.vx, b.vy)
		aa := a + 0.25
		g.spawnChild(b, CK_SHARD, g.lx, g.ly, math.Cos(aa)*sp, math.Sin(aa)*sp, g.bd(b)*0.6, 4, 4)
	}
}

type pendShot struct {
	sl Slot
	a  float64
	t  float64
}

// relicBallEnd: a (root) ball has just run out
func (g *Game) relicBallEnd(b *Ball) {
	if g.rs.depth > 0 {
		return
	}
	g.rs.depth++
	defer func() { g.rs.depth-- }()
	if g.rel(R_TOTENGLOCKE) {
		g.explode(b.x, b.y, 2+g.mods.expl, g.bd(b)*1.5, 0xb0b0c0)
	}
	if g.rel(R_RUECKKEHR) && !b.returned && b.ck == CK_NONE && !b.child {
		c := g.spawnBall(Slot{b.v, b.lvl, false}, g.lx, g.ly, g.rnd()*6.283)
		c.returned = true
		c.life *= 0.5
		c.maxAge *= 0.5
		g.burst(g.lx, g.ly, 8, cWhite, 0x6ae0c0, 14, 0, 0.4, 2)
	}
}

// relicDestroy: a pixel was destroyed
func (g *Game) relicDestroy(i, m int, poisoned bool) {
	if g.rs.depth > 0 {
		return
	}
	g.rs.depth++
	defer func() { g.rs.depth-- }()
	w := g.w
	x, y := float64(i%w.W)+0.5, float64(i/w.W)+0.5
	g.rs.pixels++
	p := g.rs.pixels
	d := g.ballDmg(B_BASIC, 2)
	if g.rel(R_FUNKENSCHALE) && g.rnd() < 0.06 {
		for _, o := range []int{1, -1, w.W, -w.W} {
			g.damage(i+o, d)
		}
		g.burst(x, y, 4, cYellow, cOrange, 12, 0, 0.3, 2)
	}
	if g.rel(R_KETTENGLIED) && g.rnd() < 0.03 {
		a := g.rnd() * 6.283
		g.lineDmg(x, y, math.Cos(a), math.Sin(a), 6, d*1.5, 0xc0c0d0)
	}
	if g.rel(R_GIFTPHIOLE) && poisoned {
		for _, o := range []int{1, -1, w.W, -w.W} {
			g.addPoison(i+o, 2)
		}
		g.burst(x, y, 3, 0xb0ff70, cGreen, 8, -4, 0.5, 2)
	}
	if g.rel(R_GLUECKSTALER) && p%40 == 0 {
		g.splitters++
		g.burst(x, y, 4, cPink, cWhite, 10, -4, 0.4, 2)
	}
	if g.rel(R_VAMPIRZAHN) && p%400 == 0 && g.hearts < g.maxHearts {
		g.hearts++
		g.toast("Vampirzahn: +1 Herz", cRedL)
	}
	if g.rel(R_SCHWARZEPERLE) && p%400 == 0 {
		if v := plainBall(B_VOID); v != nil {
			b := g.spawnBall(Slot{v, 2, false}, x, y, 0)
			b.vx, b.vy = 0, 0
			b.maxAge = 3
			b.child = true
		}
	}
	if g.rel(R_STERNENSTAUB) && p%60 == 0 {
		if v := plainBall(B_METEOR); v != nil {
			sx := g.lx + (g.rnd()-0.5)*16
			b := g.spawnBall(Slot{v, 2, false}, sx, math.Max(2, g.ly-14), math.Pi/2)
			b.child = true
		}
	}
}

// relicHurt: returns true when the hit is prevented
func (g *Game) relicHurt() bool {
	if g.rel(R_KRISTALLHERZ) && g.rs.shield {
		g.rs.shield = false
		g.invuln = 1.5
		g.ringFx(g.lx, g.ly, 3, 0x7ad8ff, 0)
		g.toast("Kristallherz: Schild zerbrochen!", 0x7ad8ff)
		return true
	}
	if g.rel(R_SPIEGELSCHERBE) && g.rnd() < 0.12 {
		g.invuln = 1
		g.ringFx(g.lx, g.ly, 2.5, 0xd8e8ff, 0)
		g.toast("Spiegelscherbe: abgewehrt!", 0xd8e8ff)
		return true
	}
	if g.rel(R_PHOENIX) && !g.rs.phoenix {
		g.rs.phoenix = true
		g.invuln = 2
		g.burst(g.lx, g.ly, 24, cYellow, cOrange, 26, -10, 0.8, 3)
		g.toast("Phönixfeder: Herz gerettet!", cOrange)
		return true
	}
	return false
}

// relicHurtAfter: effects after a heart was lost
func (g *Game) relicHurtAfter() {
	g.rs.hurtLevel = true
	if g.rel(R_RACHEDORN) {
		g.rs.depth++
		g.areaDmg(g.lx, g.ly, 8, g.ballDmg(B_BOMB, 3)*2)
		g.projs = nil
		g.ringFx(g.lx, g.ly, 8, 0xd03050, 0)
		g.shake = 6
		g.rs.depth--
	}
	if g.rel(R_SCHATTENMANTEL) {
		g.invuln *= 2
	}
}

func (g *Game) relicLevelStart() {
	if (g.floor-1)%5 == 0 {
		g.rs.phoenix = false // once per act
	}
	g.rs.hurtLevel = false
	g.rs.levelT = 0
	g.rs.shield = g.rel(R_KRISTALLHERZ) && g.door.obj == OBJ_BOSS
	g.rs.dice = g.rndN(4)
	g.rs.tStorm, g.rs.tLight, g.rs.tBee = 0, 0, 0
	g.pendShots = nil
	if g.rel(R_SANDUHR) && g.objTime > 0 && g.door.obj != OBJ_SURVIVE {
		g.objTime += 25
	}
	if g.rel(R_SEHERAUGE) {
		w := g.w
		for i, m := range w.mat {
			if m == CHESTCORE || m == UPGRADE || m == SHARD {
				g.reveal(i%w.W, i/w.W, 2)
			}
		}
	}
	if g.rel(R_WUERFELBECHER) && g.door.obj != OBJ_TUTORIAL {
		g.toast("Würfelbecher: "+[]string{"+20% Schaden", "+20% Tempo", "+20% Punkte", "+20% Lebensdauer"}[g.rs.dice]+" auf dieser Ebene", cWhite)
	}
}

func (g *Game) relicLevelDone() {
	var up []int
	for k, sl := range g.loadout {
		if sl.lvl < 5 {
			up = append(up, k)
		}
	}
	if g.rel(R_SCHMIEDEHAMMER) && len(up) > 0 && g.rnd() < 0.35 {
		k := up[g.rndN(len(up))] // only balls below the level cap
		g.loadout[k].lvl++
		if g.loadout[k].lvl == 5 {
			g.offerEvolution(k)
		}
		g.toast("Schmiedehammer: "+g.loadout[k].v.name+" steigt auf!", cGrey3)
	}
	if g.rel(R_GOLDGANS) {
		g.splitters += minI(10, g.splitters/10)
	}
	if g.rel(R_HERZAMULETT) && g.floor%3 == 0 && g.hearts < g.maxHearts {
		g.hearts++
	}
	if g.rel(R_PILGERSTAB) && !g.rs.hurtLevel {
		g.splitters += 8
	}
}

func (g *Game) relicBossKill() {
	if g.rel(R_SEELENLATERNE) {
		g.splitters += 25
	}
	if g.rel(R_RUHMESBANNER) {
		for k := range g.loadout {
			if g.loadout[k].lvl < 5 {
				g.loadout[k].lvl++
				if g.loadout[k].lvl == 5 {
					g.offerEvolution(k)
				}
			}
		}
		g.recalc()
	}
}

func (g *Game) relicExplode(x, y, r float64) {
	if g.rs.depth > 0 {
		return
	}
	g.rs.depth++
	defer func() { g.rs.depth-- }()
	w := g.w
	if g.rel(R_SPRENGMEISTER) || g.rel(R_FROSTKERN) {
		ri := int(r) + 1
		for k := 0; k < 10; k++ {
			a := g.rnd() * 6.283
			ix, iy := int(x+math.Cos(a)*float64(ri)), int(y+math.Sin(a)*float64(ri))
			if !w.in(ix, iy) {
				continue
			}
			j := w.idx(ix, iy)
			if g.rel(R_SPRENGMEISTER) {
				g.ignite(j, 3)
			}
			if g.rel(R_FROSTKERN) {
				if m := w.mat[j]; m != EMPTY && m != BEDROCK && m != GOLDEN {
					w.frozen[j] = 1
					g.paint(j)
				}
			}
		}
	}
	if g.rel(R_FUNKENREGEN) {
		dummy := &Ball{t: B_BASIC, v: ballCatalog[B_BASIC], lvl: 2}
		for k := 0; k < 4; k++ {
			a := g.rnd() * 6.283
			g.spawnChild(dummy, CK_SHARD, x, y, math.Cos(a)*28, math.Sin(a)*28, g.ballDmg(B_BASIC, 3), 3, 2)
		}
	}
}

func (g *Game) relicCrit(i int) {
	if g.rel(R_ZORNKRONE) && g.rs.depth == 0 && g.rnd() < 0.5 {
		g.rs.depth++
		w := g.w
		g.areaDmg(float64(i%w.W)+0.5, float64(i/w.W)+0.5, 1.3, g.ballDmg(B_BASIC, 2))
		g.ringFx(float64(i%w.W)+0.5, float64(i/w.W)+0.5, 1.3, 0xff5030, 2)
		g.rs.depth--
	}
}

func (g *Game) relicBounce(b *Ball) {
	b.bounces++
	if g.rel(R_PRISMENSTEIN) && g.rnd() < 0.4 {
		w := g.w
		ix, iy := int(b.x), int(b.y)
		for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			if !w.in(ix+d[0], iy+d[1]) {
				continue
			}
			j := w.idx(ix+d[0], iy+d[1])
			if m := w.mat[j]; m == EMPTY || m == BEDROCK {
				continue
			}
			switch g.rndN(3) {
			case 0:
				g.addPoison(j, 2)
			case 1:
				g.ignite(j, 2)
			case 2:
				if w.mat[j] != GOLDEN {
					w.frozen[j] = 1
					g.paint(j)
				}
			}
			break
		}
	}
}

func (g *Game) relicBossHit() {
	if bo := g.boss; bo != nil && g.rel(R_FROSTSIEGEL) {
		bo.slow = math.Max(bo.slow, 0.6)
	}
}

// relicTick: timers and continuous effects during play
func (g *Game) relicTick(dt float64) {
	g.rs.dashBuff -= dt
	g.rs.levelT += dt
	dashing := g.dashT > 0
	if dashing && !g.rs.wasDash {
		g.rs.dashBuff = 2
	}
	if !dashing && g.rs.wasDash && g.rel(R_STAMPFSTEIN) {
		g.areaDmg(g.lx, g.ly, 3, g.ballDmg(B_BOMB, 2))
		g.ringFx(g.lx, g.ly, 3, 0xa07a4a, 0)
		g.shake = math.Min(g.shake+1, 4)
	}
	g.rs.wasDash = dashing
	// echo shots
	if len(g.pendShots) > 0 {
		keep := g.pendShots[:0]
		for _, p := range g.pendShots {
			p.t -= dt
			if p.t <= 0 {
				b := g.spawnBall(p.sl, g.lx, g.ly, p.a+0.06)
				b.child = true
				if b.share == 0 {
					b.share = 0.5
				} else {
					b.share *= 0.5
				}
				b.returned = true
				continue
			}
			keep = append(keep, p)
		}
		g.pendShots = keep
	}
	if g.rel(R_STURMGLAS) {
		g.rs.tStorm += dt
		if g.rs.tStorm > 6 {
			g.rs.tStorm = 0
			if bo, ok := g.nearestBody(g.lx, g.ly, 40); ok {
				g.bolt(bo.x, bo.y-12, bo.x, bo.y)
				g.hitPart(bo.part, g.ballDmg(B_LIGHT, 3)*8)
			} else {
				w := g.w
				for tries := 0; tries < 30; tries++ {
					tx, ty := int(g.lx)+g.rndN(17)-8, int(g.ly)+g.rndN(17)-8
					if w.in(tx, ty) && w.mat[w.idx(tx, ty)] != EMPTY && w.mat[w.idx(tx, ty)] != BEDROCK {
						g.bolt(float64(tx), float64(ty)-10, float64(tx)+0.5, float64(ty)+0.5)
						g.areaDmg(float64(tx)+0.5, float64(ty)+0.5, 2, g.ballDmg(B_LIGHT, 3)*3)
						break
					}
				}
			}
		}
	}
	if g.rel(R_LEUCHTTURM) {
		g.rs.tLight += dt
		if g.rs.tLight > 8 {
			g.rs.tLight = 0
			w := g.w
			cx, cy := int(g.lx), int(g.ly)
			for dy := -6; dy <= 6; dy++ {
				for dx := -6; dx <= 6; dx++ {
					if dx*dx+dy*dy <= 36 && w.in(cx+dx, cy+dy) {
						if j := w.idx(cx+dx, cy+dy); w.mat[j] == CORRUPT {
							g.damage(j, 50)
						}
					}
				}
			}
			g.ringFx(g.lx, g.ly, 6, 0xfff0a0, 1)
		}
	}
	if g.rel(R_BIENENKOENIGIN) {
		g.rs.tBee += dt
		if g.rs.tBee > 10 {
			g.rs.tBee = 0
			dummy := &Ball{t: B_SCHWARM, v: ballCatalog[B_BASIC], lvl: 2}
			if c := g.spawnChild(dummy, CK_BEE, g.lx, g.ly, 0, -20, g.ballDmg(B_BASIC, 3), 5, 8); c != nil {
				c.col = cYellow
			}
		}
	}
	if g.rel(R_LEBENSBAUM) {
		g.rs.tTree += dt
		if g.rs.tTree > 150 {
			g.rs.tTree = 0
			if g.hearts < g.maxHearts {
				g.hearts++
				g.toast("Lebensbaumsamen: +1 Herz", cGreen)
			}
		}
	}
	if g.rel(R_KOMETENMANTEL) && int(g.time*8) != int((g.time-dt)*8) {
		w := g.w
		cx, cy := int(g.lx), int(g.ly)
		for dy := -2; dy <= 2; dy++ {
			for dx := -1; dx <= 1; dx++ {
				if w.in(cx+dx, cy+dy) {
					if j := w.idx(cx+dx, cy+dy); w.mat[j] != EMPTY && w.mat[j] != BEDROCK {
						g.damage(j, g.ballDmg(B_BASIC, 2))
					}
				}
			}
		}
	}
	if g.rel(R_WURFNETZ) && g.boss != nil && !g.boss.dead && g.rs.levelT < 8 {
		g.boss.slow = math.Max(g.boss.slow, 0.5)
	}
}
