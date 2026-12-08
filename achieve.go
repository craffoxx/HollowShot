package main

import (
	"fmt"
	"math/bits"
)

// Achievements: checked on events, each one unlocks a title and some a
// profile frame colour.
type Ach struct {
	id, name, desc, title string
	frame                 uint32
	check                 func(g *Game, ev int) bool
}

const (
	EV_TICK = iota
	EV_LEVEL
	EV_BOSS
	EV_END
)

func lvlObj(o int) func(g *Game, ev int) bool {
	return func(g *Game, ev int) bool { return ev == EV_LEVEL && g.door.obj == o }
}

var achList = []Ach{
	{"st2", "Erster Abstieg", "Erreiche Stufe 2", "Höhlenkind", 0, func(g *Game, ev int) bool { return g.floor >= 2 || g.meta.Best >= 2 }},
	{"st5", "Tiefer hinab", "Erreiche Stufe 5", "Gräber", 0, func(g *Game, ev int) bool { return g.floor >= 5 || g.meta.Best >= 5 }},
	{"st10", "Halbzeit", "Erreiche Stufe 10", "Tunnelratte", 0x5aa0e0, func(g *Game, ev int) bool { return g.floor >= 10 || g.meta.Best >= 10 }},
	{"st15", "Kaum noch Licht", "Erreiche Stufe 15", "Lichtloser", 0, func(g *Game, ev int) bool { return g.floor >= 15 || g.meta.Best >= 15 }},
	{"win", "Der Gipfel", "Schließe Stufe 20 ab", "Gipfelstürmer", cYellow, func(g *Game, ev int) bool { return ev == EV_END && (g.won || g.endless) && !g.daily || g.meta.Wins > 0 }},
	{"e30", "Ins Unendliche", "Erreiche Stufe 30 im Endlosmodus", "Grenzgänger", 0xb070f0, func(g *Game, ev int) bool { return g.endless && g.floor >= 30 || g.meta.BestE >= 30 }},
	{"e50", "Kein Boden in Sicht", "Erreiche Stufe 50 im Endlosmodus", "Abgrundwanderer", 0x8040ff, func(g *Game, ev int) bool { return g.endless && g.floor >= 50 || g.meta.BestE >= 50 }},
	{"b1", "Erstes Blut", "Besiege einen Boss", "Bossjäger", 0, func(g *Game, ev int) bool { return ev == EV_BOSS || g.meta.Stat["boss"] > 0 }},
	{"b10", "Trophäenwand", "Besiege insgesamt 10 Bosse", "Trophäensammler", 0xd09060, func(g *Game, ev int) bool { return g.meta.Stat["boss"] >= 10 }},
	{"b50", "Bossschreck", "Besiege insgesamt 50 Bosse", "Schrecken der Tiefe", 0xff5050, func(g *Game, ev int) bool { return g.meta.Stat["boss"] >= 50 }},
	{"bnohit", "Unberührbar", "Besiege einen Boss ohne Treffer", "Unberührbar", 0xffffff, func(g *Game, ev int) bool { return ev == EV_BOSS && !g.lvlHurt }},
	{"bfast", "Kurzer Prozess", "Besiege einen Boss in unter 45 Sekunden", "Blitzschlag", 0x9fe4ff, func(g *Game, ev int) bool { return ev == EV_BOSS && g.bossFightT < 45 }},
	{"barch", "Bestiarium", "Besiege jede Boss-Art einmal", "Kenner der Tiefe", 0x40e0a0, func(g *Game, ev int) bool { return bits.OnesCount(uint(g.meta.Stat["arch"])) >= NARCH }},
	{"c3", "Zerstörung!", "Erreiche einen 3-fach Multiplikator", "Zerstörer", 0, func(g *Game, ev int) bool { return g.mult >= 3 }},
	{"c5", "Legendär!", "Erreiche einen 5-fach Multiplikator", "Legende", cPink, func(g *Game, ev int) bool { return g.mult >= 5 }},
	{"c6", "Göttlich!", "Erreiche einen 6-fach Multiplikator", "Gottgleich", 0xffe080, func(g *Game, ev int) bool { return g.mult >= 6 }},
	{"k100", "Kammerjäger", "Besiege 100 Höhlenbewohner", "Kammerjäger", 0, func(g *Game, ev int) bool { return g.meta.Stat["kill"] >= 100 }},
	{"k1000", "Ausrottung", "Besiege 1000 Höhlenbewohner", "Plage der Plagen", 0x80c040, func(g *Game, ev int) bool { return g.meta.Stat["kill"] >= 1000 }},
	{"px", "Pixelfresser", "Zerstöre 20.000 Pixel in einem Run", "Pixelfresser", 0, func(g *Game, ev int) bool { return g.mined >= 20000 }},
	{"pxm", "Millionär", "Zerstöre insgesamt 1.000.000 Pixel", "Bergwerkskönig", 0xc0a070, func(g *Game, ev int) bool { return g.meta.Stat["px"]+g.mined >= 1000000 }},
	{"fb25", "Sammler", "Entdecke 25 Kugeln", "Sammler", 0, func(g *Game, ev int) bool { return len(g.meta.FoundB) >= 25 }},
	{"fb100", "Kugelkundler", "Entdecke 100 Kugeln", "Kugelkundler", 0x60c0ff, func(g *Game, ev int) bool { return len(g.meta.FoundB) >= 100 }},
	{"fa20", "Reliquienjäger", "Entdecke 20 Artefakte", "Reliquienjäger", 0, func(g *Game, ev int) bool { return len(g.meta.FoundA) >= 20 }},
	{"fa60", "Museumsreif", "Entdecke 60 Artefakte", "Kurator", 0xe0b0ff, func(g *Game, ev int) bool { return len(g.meta.FoundA) >= 60 }},
	{"arsenal", "Volles Arsenal", "Habe 3 Kugeln gleichzeitig dabei", "Waffenmeister", 0, func(g *Game, ev int) bool { return len(g.loadout) >= 3 }},
	{"a10", "Schatzhorter", "Trage 10 Artefakte in einem Run", "Horter", 0xe0c040, func(g *Game, ev int) bool { return len(g.arts) >= 10 }},
	{"rich", "Prall gefüllt", "Besitze 300 Splitter gleichzeitig", "Pfeffersack", 0, func(g *Game, ev int) bool { return g.splitters >= 300 }},
	{"souls", "Seelenhändler", "Verdiene insgesamt 2000 Seelen", "Seelenhändler", 0x9a7aff, func(g *Game, ev int) bool { return g.meta.Stat["souls"] >= 2000 }},
	{"f10", "Lehrling der Schmiede", "Kaufe 10 Seelenschmiede-Stufen", "Lehrling", 0, func(g *Game, ev int) bool { return forgeLevels(g) >= 10 }},
	{"fmax", "Meisterstück", "Maxe eine Verbesserung", "Meisterschmied", 0xff9040, func(g *Game, ev int) bool { return forgeMaxed(g) >= 1 }},
	{"fall", "Vollendet", "Maxe die ganze Seelenschmiede", "Vollendeter", 0xffd700, func(g *Game, ev int) bool { return forgeMaxed(g) >= len(metaUps) }},
	{"d5", "Tagwerk", "Erreiche Stufe 5 im Tages-Run", "Frühaufsteher", 0, func(g *Game, ev int) bool { return g.daily && g.floor >= 5 }},
	{"dwin", "Tagessieger", "Gewinne einen Tages-Run", "Tagessieger", 0xff8030, func(g *Game, ev int) bool { return ev == EV_END && g.daily && g.won }},
	{"glass", "Auf Messers Schneide", "Erreiche Stufe 10 mit nur einem Herz", "Seiltänzer", 0xff4080, func(g *Game, ev int) bool { return g.floor >= 10 && g.maxHearts == 1 }},
	{"lava", "Heiße Sohlen", "Überstehe eine Lavaflut", "Feuerläufer", 0, lvlObj(OBJ_RISE)},
	{"esc", "Gerade noch", "Schaffe eine Flucht", "Entfesselter", 0, lvlObj(OBJ_ESCAPE)},
	{"heart", "Herzlos", "Zerstöre das Herz der Höhle", "Herzbrecher", 0xd02040, lvlObj(OBJ_HEART)},
	{"drill", "Tiefbohrung", "Bring die Bohrmaschine ans Ziel", "Bohrmeister", 0, lvlObj(OBJ_DRILL)},
	{"arena", "Gladiator", "Gewinne eine Arena", "Gladiator", 0xc04040, lvlObj(OBJ_ARENA)},
	{"vault", "Einbrecher", "Plündere eine Schatzkammer", "Einbrecher", 0, lvlObj(OBJ_VAULT)},
	{"syn", "Gute Mischung", "Löse eine Synergie aus", "Alchemist", 0x60e0e0, func(g *Game, ev int) bool { return len(g.meta.Syn) >= 1 }},
	{"syn8", "Meister der Mischung", "Entdecke 8 Synergien", "Großalchemist", 0x30ffd0, func(g *Game, ev int) bool { return len(g.meta.Syn) >= 8 }},
	{"champ", "Championjäger", "Besiege einen Champion", "Championjäger", 0xffc040, func(g *Game, ev int) bool { return g.meta.Stat["champ"] >= 1 }},
	{"r50", "Stammgast", "Spiele 50 Runs", "Stammgast", 0x70b0b0, func(g *Game, ev int) bool { return g.meta.Runs >= 50 }},
	{"tut", "Lernbereit", "Schließe das Tutorial ab", "Schüler", 0, func(g *Game, ev int) bool { return g.meta.TutDone }},
	{"name", "Ich bin ich", "Gib dir einen Namen", "Namhaft", 0, func(g *Game, ev int) bool { return g.meta.Name != "" }},
}

func forgeLevels(g *Game) int {
	n := 0
	for _, u := range metaUps {
		n += minI(g.meta.Up[u.id], u.max)
	}
	return n
}

func forgeMaxed(g *Game) int {
	n := 0
	for _, u := range metaUps {
		if g.meta.Up[u.id] >= u.max {
			n++
		}
	}
	return n
}

func (g *Game) achDone(id string) bool { return g.meta.Ach[id] }

// checkAch runs all locked achievements against an event
func (g *Game) checkAch(ev int) {
	if g.tut != nil || demoMode {
		return
	}
	if g.meta.Ach == nil {
		g.meta.Ach = map[string]bool{}
	}
	got := false
	for _, a := range achList {
		if g.meta.Ach[a.id] || !a.check(g, ev) {
			continue
		}
		g.meta.Ach[a.id] = true
		got = true
		g.achPop = append(g.achPop, a.name)
		steamUnlock(a.id)
	}
	if got {
		g.saveMeta()
	}
}

func (g *Game) stat(k string, n int) {
	if g.meta.Stat == nil {
		g.meta.Stat = map[string]int{}
	}
	g.meta.Stat[k] += n
}

// drawAchPop: slide-in banner for freshly unlocked achievements
func (g *Game) drawAchPop(dt float64) {
	if len(g.achPop) == 0 {
		return
	}
	if g.achT == 0 {
		playSound(sndClear)
		g.achT = 1e-6
	}
	t := g.achT
	w := maxi(170, textW(g.achPop[0], 1)+24)
	x := fbW/2 - w/2
	y := 50
	if t < 0.3 {
		y = int(16 + t/0.3*34)
	} else if t > 3.2 {
		y = int(50 - (t-3.2)/0.3*34)
	}
	if t > 3.5 {
		g.achPop, g.achT = g.achPop[1:], 0
		return
	}
	fillRect(x, y, w, 28, 0x101010)
	box(x, y, w, 28, cYellow)
	drawTextC(fbW/2, y+5, "ERFOLG FREIGESCHALTET", cYellow, 1)
	drawTextC(fbW/2, y+16, g.achPop[0], cWhite, 1)
}

// renderAchPage: book tab with all achievements; click to equip title/frame
func (g *Game) renderAchPage(bx, cy, bw, ch int, page int, tip func(string, string, uint32)) int {
	cols := 2
	rowH := 24
	perCol := (ch - 12) / rowH
	per := perCol * cols
	pages := (len(achList) + per - 1) / per
	done := 0
	for _, a := range achList {
		if g.achDone(a.id) {
			done++
		}
	}
	drawText(bx+14, cy+ch-8, fmt.Sprintf("%d / %d freigeschaltet  ·  Klick: Titel/Rahmen anlegen", done, len(achList)), cGrey3, 1)
	cw := (bw - 30) / cols
	for i := page * per; i < len(achList) && i < (page+1)*per; i++ {
		a := achList[i]
		k := i - page*per
		x := bx + 12 + (k/perCol)*cw
		y := cy + (k%perCol)*rowH
		ok := g.achDone(a.id)
		col, tc := uint32(cGrey1), uint32(cGrey2)
		if ok {
			col, tc = 0x806020, cWhite
			if a.frame != 0 {
				col = a.frame
			}
		}
		hov := inRect(in.mx, in.my, x, y, cw-8, rowH-3)
		eq := ok && (g.meta.Title == a.title || (a.frame != 0 && g.meta.Frame == a.frame))
		if eq {
			fillRect(x, y, cw-8, rowH-3, 0x2a2a18)
		}
		rectLine(x, y, cw-8, rowH-3, map[bool]uint32{true: cYellow, false: col}[hov && ok])
		fillRect(x+3, y+3, 15, 15, col)
		if !ok {
			drawTextC(x+11, y+7, "?", cGrey2, 1)
		}
		drawText(x+24, y+3, a.name, tc, 1)
		drawText(x+24, y+12, clip(a.desc, cw-36), cGrey2, 1)
		if hov {
			r := "Belohnung: Titel \"" + a.title + "\""
			if a.frame != 0 {
				r += " + Rahmenfarbe"
			}
			tip(a.name, a.desc+". "+r, col)
			if ok && in.lPress {
				g.meta.Title = a.title
				if a.frame != 0 {
					g.meta.Frame = a.frame
				}
				g.saveMeta()
				playSound(sndPick)
			}
		}
	}
	return pages
}
