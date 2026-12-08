package main

import "fmt"

// Synergies: certain balls together with certain relics (or with each
// other) unlock a visible bonus.
type Synergy struct {
	name, need, desc string
	col              uint32
	balls            []int // at least one of these in the loadout (all of them if allBalls)
	allBalls         bool
	relics           []int // at least one of these relics (none = only balls)
	apply            func(g *Game)
}

var synergies = []Synergy{
	{"Inferno", "Feuerkugel + Ewige Flamme", "Feuerkugeln +50% Schaden, +20% Statuseffekte", 0xff7030,
		[]int{B_FIRE}, false, []int{R_EWIGEFLAMME}, func(g *Game) { g.mods.typeDmg[B_FIRE] += 0.5; g.mods.status += 0.2 }},
	{"Permafrost", "Frostkugel + Frostsiegel oder Frostkern", "Frostkugeln +50% Schaden, +15% Statuseffekte", 0x9fe4ff,
		[]int{B_FROST}, false, []int{R_FROSTSIEGEL, R_FROSTKERN}, func(g *Game) { g.mods.typeDmg[B_FROST] += 0.5; g.mods.status += 0.15 }},
	{"Seuche", "Gift- oder Säurekugel + Giftphiole", "Gift- und Säurekugeln +50% Schaden", 0x80e040,
		[]int{B_POISON, B_SAEURE}, false, []int{R_GIFTPHIOLE}, func(g *Game) { g.mods.typeDmg[B_POISON] += 0.5; g.mods.typeDmg[B_SAEURE] += 0.5 }},
	{"Kettenreaktion", "Bomben- oder Minenkugel + Sprengmeisterbuch", "+50% Explosionsgröße", 0xffb040,
		[]int{B_BOMB, B_MINE}, false, []int{R_SPRENGMEISTER}, func(g *Game) { g.mods.expl += 0.5 }},
	{"Gewitter", "Blitzkugel + Donnerhorn", "+15% Kettenblitz, Blitzkugeln +40% Schaden", 0xfff060,
		[]int{B_LIGHT}, false, []int{R_DONNERHORN}, func(g *Game) { g.mods.chain += 0.15; g.mods.typeDmg[B_LIGHT] += 0.4 }},
	{"Lichtbrechung", "Prismakugel + Prismenstein", "Prismakugeln +60% Schaden, +10% Mehrfachschuss", 0xe0a0ff,
		[]int{B_PRISM}, false, []int{R_PRISMENSTEIN}, func(g *Game) { g.mods.typeDmg[B_PRISM] += 0.6; g.mods.multi += 0.1 }},
	{"Sternenfall", "Komet- oder Meteorkugel + Kometenmantel oder Sternenstaub", "Komet- und Meteorkugeln +50% Schaden", 0xffd0a0,
		[]int{B_KOMET, B_METEOR}, false, []int{R_KOMETENMANTEL, R_STERNENSTAUB}, func(g *Game) { g.mods.typeDmg[B_KOMET] += 0.5; g.mods.typeDmg[B_METEOR] += 0.5 }},
	{"Spiegelkabinett", "Spiegel- oder Echokugel + Spiegelscherbe oder Echostein", "+15% Mehrfachschuss", 0xc0e0ff,
		[]int{B_SPIEGEL, B_ECHO}, false, []int{R_SPIEGELSCHERBE, R_ECHOSTEIN}, func(g *Game) { g.mods.multi += 0.15 }},
	{"Bienenstock", "Schwarm- oder Sporenkugel + Bienenkönigin", "Schwarm- und Sporenkugeln +50% Schaden", 0xffd040,
		[]int{B_SCHWARM, B_SPORE}, false, []int{R_BIENENKOENIGIN}, func(g *Game) { g.mods.typeDmg[B_SCHWARM] += 0.5; g.mods.typeDmg[B_SPORE] += 0.5 }},
	{"Scharfschütze", "Lanzen- oder Laserkugel + Zielfernrohr", "+12% kritische Treffer", 0xff6060,
		[]int{B_LANZE, B_LASER}, false, []int{R_ZIELFERNROHR}, func(g *Game) { g.mods.crit += 0.12 }},
	{"Goldrausch", "Schatz- oder Juwelkugel + Goldene Gans oder Glückstaler", "+30% Punkte, +30% Erz", cYellow,
		[]int{B_SCHATZ, B_JUWEL}, false, []int{R_GOLDGANS, R_GLUECKSTALER}, func(g *Game) { g.mods.points += 0.3; g.mods.ore += 0.3 }},
	{"Schwarzes Loch", "Leerenkugel + Schwarze Perle", "Leerenkugeln +60% Schaden", 0x8040ff,
		[]int{B_VOID}, false, []int{R_SCHWARZEPERLE}, func(g *Game) { g.mods.typeDmg[B_VOID] += 0.6 }},
	{"Doppelgänger", "Zwillings- oder Klonkugel + Zwillingsstern", "+20% Mehrfachschuss", 0x60e0e0,
		[]int{B_ZWILLING, B_KLON}, false, []int{R_ZWILLINGSSTERN}, func(g *Game) { g.mods.multi += 0.2 }},
	{"Elementar-Trio", "Feuer-, Frost- und Blitzkugel zugleich", "+15% Schaden für alle Kugeln", 0xff80c0,
		[]int{B_FIRE, B_FROST, B_LIGHT}, true, nil, func(g *Game) { g.mods.dmg *= 1.15 }},
	{"Bergmannsglück", "Bohr- und Hammerkugel zugleich", "+40% Erz, +10% Schaden", 0xc0a070,
		[]int{B_DRILL, B_HAMMER}, true, nil, func(g *Game) { g.mods.ore += 0.4; g.mods.dmg *= 1.1 }},
}

func (g *Game) hasBase(b int) bool {
	for _, s := range g.loadout {
		if s.v.base == b {
			return true
		}
	}
	return false
}

func (g *Game) synActive(s *Synergy) bool {
	okB := s.allBalls
	for _, b := range s.balls {
		if s.allBalls {
			okB = okB && g.hasBase(b)
		} else if g.hasBase(b) {
			okB = true
		}
	}
	if !okB {
		return false
	}
	if len(s.relics) == 0 {
		return true
	}
	for _, r := range s.relics {
		if g.rel(r) {
			return true
		}
	}
	return false
}

// applySynergies: called at the end of recalc; announces new ones
func (g *Game) applySynergies() {
	if g.synOn == nil {
		g.synOn = map[int]bool{}
	}
	for i := range synergies {
		s := &synergies[i]
		on := g.synActive(s)
		if on {
			s.apply(g)
			if !g.synOn[i] && g.st != ST_TITLE {
				g.bannerEv, g.bannerEvT, g.bannerCol = "SYNERGIE: "+s.name, 2.2, s.col
				g.toast(s.name+": "+s.desc, s.col)
				if g.meta.Syn == nil {
					g.meta.Syn = map[string]bool{}
				}
				g.meta.Syn[s.name] = true
			}
		}
		g.synOn[i] = on
	}
}

// renderSynPage: book tab listing all synergies
func (g *Game) renderSynPage(bx, cy, bw, ch int, tip func(string, string, uint32)) {
	n := 0
	for _, s := range synergies {
		if g.meta.Syn[s.name] {
			n++
		}
	}
	drawTextC(fbW/2, cy, fmt.Sprintf("Entdeckt: %d / %d  ·  aktiv im Run: grün", n, len(synergies)), cGrey3, 1)
	cols := 2
	rowH := 32
	cw := (bw - 30) / cols
	per := maxi(1, (ch-12)/rowH)
	for i, s := range synergies {
		x := bx + 10 + (i/per)*(cw+10)
		y := cy + 12 + (i%per)*rowH
		if i/per >= cols {
			break
		}
		known := g.meta.Syn[s.name]
		on := g.synOn[i] && g.w != nil
		rc := uint32(0x2a2a2a)
		if on {
			rc = 0x40c040
		} else if known {
			rc = scaleC(s.col, 0.5)
		}
		rectLine(x, y, cw, rowH-4, rc)
		nm, nc := "???", uint32(0x5a5a5a)
		if known {
			nm, nc = s.name, s.col
		}
		drawText(x+8, y+4, nm, nc, 1)
		drawText(x+8, y+15, clip(s.need, cw-16), cGrey2, 1)
		if known && inRect(in.mx, in.my, x, y, cw, rowH-4) {
			tip(s.name, s.need+" · "+s.desc, s.col)
		}
	}
}
