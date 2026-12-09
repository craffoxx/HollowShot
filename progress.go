//go:debug randseednop=0

package main

import (
	"fmt"
	"math"
	"math/bits"
	"math/rand"
	"sort"
	"strconv"
	"time"
)

// ---- achieve ----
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
	if g.tut != nil || demoMode || g.cheated {
		return
	}
	if g.meta.Ach == nil {
		g.meta.Ach = map[string]bool{}
	}
	var got []string
	for _, a := range achList {
		if g.meta.Ach[a.id] || !a.check(g, ev) {
			continue
		}
		g.meta.Ach[a.id] = true
		got = append(got, a.name)
		steamUnlock(a.id)
	}
	if len(got) > 2 {
		// many at once (old progress): one combined banner instead of a long queue
		g.achPop = append(g.achPop, fmt.Sprintf("%d Erfolge auf einmal! (Sammlung > Erfolge)", len(got)))
	} else {
		g.achPop = append(g.achPop, got...)
	}
	if len(got) > 0 {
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

// ---- curse ----
// Curse levels: unlocked by winning, every level adds a handicap on top of
// the previous ones and +15% souls.
var curses = []string{
	"Bosse haben 25% mehr Leben",
	"Höhlenbewohner schon ab Stufe 1",
	"Händler 25% teurer, 10 Splitter weniger zum Start",
	"Die Fäulnis wächst 25% schneller",
	"Ein Herz weniger",
	"Boss-Fähigkeiten kommen 15% öfter",
	"Mehr Zufallsereignisse",
	"15% weniger Zeit für Ziele",
	"Höhlenbewohner haben doppelt so viel Leben",
	"Alle Kugeln machen 15% weniger Schaden",
}

func (g *Game) cu(n int) bool { return g.curse >= n }

func (g *Game) curseSouls() float64 { return 1 + 0.15*float64(g.curse) }

// renderCurseSel: small selector next to the NEW RUN button
func (g *Game) renderCurseSel(x, y int) {
	if g.meta.CurseMax <= 0 {
		return
	}
	c := clampi(g.meta.Curse, 0, g.meta.CurseMax)
	col := uint32(cGrey3)
	if c > 0 {
		col = 0xc050f0
	}
	if btn(button{x, y, 14, 15, "<"}, false) && c > 0 {
		c--
	}
	drawTextC(x+44, y+4, fmt.Sprintf("FLUCH %d", c), col, 1)
	if btn(button{x + 74, y, 14, 15, ">"}, false) && c < g.meta.CurseMax {
		c++
	}
	if c != g.meta.Curse {
		g.meta.Curse = c
		g.saveMeta()
		playSound(sndSelect)
	}
	if inRect(in.mx, in.my, x, y, 88, 15) {
		d := "Kein Fluch. Gewinne mit Fluch X, um Fluch X+1 freizuschalten."
		if c > 0 {
			d = fmt.Sprintf("+%d%% Seelen", 15*c)
			for i := 0; i < c; i++ {
				d += " · " + curses[i]
			}
		}
		g.tooltip(in.mx+12, in.my, fmt.Sprintf("Fluch-Stufe %d / %d", c, g.meta.CurseMax), d, 0xc050f0)
	}
}

// ---- daily ----
// Daily challenge: same seed and twist for everyone on a calendar day,
// no soul forge upgrades, own online board.
const (
	DM_GLASS = iota
	DM_GOLD
	DM_DARK
	DM_HORDE
	DM_BOSS
	DM_STORM
	NDM
)

var dailyMods = [NDM]struct{ name, desc string }{
	{"Glaskanone", "Nur 1 Herz, aber +60% Schaden"},
	{"Goldfieber", "Start mit 90 Splittern, Händler billiger"},
	{"Finsternis", "Jedes Level liegt im Dunkeln"},
	{"Die Horde", "Doppelt so viele Höhlenbewohner"},
	{"Wütende Bosse", "Bosse sind 25% schneller"},
	{"Ereignissturm", "In jedem Level jagt ein Ereignis das nächste"},
}

func today() int {
	t := time.Now()
	return t.Year()*10000 + int(t.Month())*100 + t.Day()
}

func dailyModOf(day int) int {
	return int(uint32(day)*2654435761>>8) % NDM
}

func (g *Game) dm(k int) bool {
	return g.daily && g.dailyMod == k || g.weekly && g.dailyMod2 == k
}

// thisWeek: year*100 + ISO week number
func thisWeek() int {
	y, w := time.Now().ISOWeek()
	return y*100 + w
}

// startWeekly: two twists at once, curse level 3, one seed for the whole week
func (g *Game) startWeekly() {
	wk := thisWeek()
	g.daily, g.weekly = true, true
	g.dailyDay = 90000000 + wk
	g.dailyMod = dailyModOf(wk * 7)
	g.dailyMod2 = (g.dailyMod + 1 + int(uint32(wk)*2246822519>>9)%(NDM-1)) % NDM
	rand.Seed(int64(g.dailyDay))
	g.newRun()
	g.curse = 3
	g.recalc()
	g.hearts = g.maxHearts
	if g.dm(DM_GOLD) {
		g.splitters = 90
	}
	if g.meta.WeekKey != wk {
		g.meta.WeekKey, g.meta.WeekTries, g.meta.WeekBest = wk, 0, 0
	}
	g.meta.WeekTries++
	g.saveMeta()
	g.toast("Wochen-Herausforderung: "+dailyMods[g.dailyMod].name+" + "+dailyMods[g.dailyMod2].name, 0xc050f0)
}

// dailySeed makes level layouts and door offers identical for everyone
func (g *Game) dailySeed(salt int) {
	if g.daily {
		rand.Seed(int64(g.dailyDay)*1000 + int64(g.floor)*13 + int64(salt))
	}
}

func (g *Game) startDaily() {
	g.daily, g.weekly = true, false
	g.dailyDay = today()
	g.dailyMod = dailyModOf(g.dailyDay)
	rand.Seed(int64(g.dailyDay))
	g.newRun()
	if g.dm(DM_GOLD) {
		g.splitters = 90
	}
	if g.meta.DailyDay != g.dailyDay {
		g.meta.DailyDay, g.meta.DailyTries, g.meta.DailyBest = g.dailyDay, 0, 0
	}
	g.meta.DailyTries++
	g.saveMeta()
	g.toast("Tages-Herausforderung: "+dailyMods[g.dailyMod].name, cOrange)
}

// renderDailyBox: daily and weekly challenge in the bottom left of the title
func (g *Game) renderDailyBox() {
	w, h := 150, 114
	x, y := 6, fbH-h-20
	day, wk := today(), thisWeek()
	k := dailyModOf(day)
	boxT(x, y, w, h, fmt.Sprintf("TAGES-RUN %02d.%02d.", day%100, day/100%100), 0xd07030)
	g.drawClip(x+8, y+12, dailyMods[k].name+": "+dailyMods[k].desc, w-16, cOrange)
	info := "Noch nicht gespielt"
	if g.meta.DailyDay == day && g.meta.DailyTries > 0 {
		info = fmt.Sprintf("%dx · Best %s", g.meta.DailyTries, fmtNum(float64(g.meta.DailyBest)))
	}
	drawText(x+8, y+23, clip(info, w-16), cGrey3, 1)
	if btn(button{x + 8, y + 35, w - 16, 14, "TAG STARTEN"}, false) {
		g.lockInput()
		g.startDaily()
	}
	y2 := y + 58
	m1 := dailyModOf(wk * 7)
	m2 := (m1 + 1 + int(uint32(wk)*2246822519>>9)%(NDM-1)) % NDM
	fillRect(x+4, y2-4, w-8, 1, 0x403040)
	drawText(x+8, y2, fmt.Sprintf("WOCHE %d", wk%100), 0xc050f0, 1)
	g.drawClip(x+8, y2+11, dailyMods[m1].name+" + "+dailyMods[m2].name+" + Fluch 3", w-16, 0xd090ff)
	wi := "Noch nicht gespielt"
	if g.meta.WeekKey == wk && g.meta.WeekTries > 0 {
		wi = fmt.Sprintf("%dx · Best %s", g.meta.WeekTries, fmtNum(float64(g.meta.WeekBest)))
	}
	drawText(x+8, y2+22, clip(wi, w-16), cGrey3, 1)
	if btn(button{x + 8, y2 + 34, w - 16, 14, "WOCHE STARTEN"}, false) {
		g.lockInput()
		g.startWeekly()
	}
}

// ---- journal ----
const introLen = 2.8

// Boss preview while the boss appears, plus the boss journal data
// (kills and best time per boss, stored in meta stats).

func fmtClock(s float64) string {
	return fmt.Sprintf("%d:%02d", int(s)/60, int(s)%60)
}

func (g *Game) bossBest(k int) (kills int, best float64) {
	return g.meta.Stat[fmt.Sprintf("bk%d", k)], float64(g.meta.Stat[fmt.Sprintf("bt%d", k)]) / 10
}

func (g *Game) recordBossKill(k int) {
	g.stat(fmt.Sprintf("bk%d", k), 1)
	key := fmt.Sprintf("bt%d", k)
	t := int(g.bossFightT * 10)
	if old := g.meta.Stat[key]; old == 0 || t < old {
		g.meta.Stat[key] = maxi(1, t)
		if old != 0 {
			g.toast("Neue Bestzeit: "+fmtClock(g.bossFightT), cYellow)
		}
	}
}

// drawBossIntro: wide banner with name, kind and abilities while the boss rises
func (g *Game) drawBossIntro() {
	b := g.boss
	if b == nil || b.dead || b.intro <= 0 {
		return
	}
	d := bossDefs[b.kind]
	t := introLen - b.intro
	a := clampf(t/0.25, 0, 1) * clampf(b.intro/0.35, 0, 1)
	h := int(86 * a)
	y := fbH/2 - 60
	blendRect(0, y+43-h/2, fbW, h, cBlack, 0.75)
	if a < 0.6 {
		return
	}
	fillRect(0, y, fbW, 1, d.col)
	fillRect(0, y+86, fbW, 1, d.col)
	off := int((1 - clampf(t/0.4, 0, 1)) * 200)
	nc := uint32(cWhite)
	if d.ult {
		nc = cYellow
		drawTextC(fbW/2, y+6, "ULTIMATIVER ENDBOSS", cRedL, 1)
	}
	drawTextC(fbW/2+off+2, y+18, g.bossName(b), cBlack, 3)
	drawTextC(fbW/2+off, y+16, g.bossName(b), nc, 3)
	if b.variant != "" {
		drawTextC(fbW/2, y+6, "VARIANTE · neue Fähigkeit: "+abilDefs[b.abil[len(b.abil)-1]].name, cOrange, 1)
	}
	drawTextC(fbW/2-off, y+44, archInfo[d.arch].name+" · "+d.title, d.col2, 1)
	ab := ""
	for i, k := range d.abil {
		if i >= 3 {
			break
		}
		if ab != "" {
			ab += "  ·  "
		}
		ab += abilDefs[k].name
	}
	drawTextC(fbW/2, y+58, ab, cGrey3, 1)
	info := "Zum ersten Mal!"
	if n, best := g.bossBest(b.kind); n > 0 {
		info = fmt.Sprintf("Besiegt %dx  ·  Bestzeit %s", n, fmtClock(best))
	}
	drawTextC(fbW/2, y+72, info, cGrey2, 1)
}

// ---- synergy ----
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

// ---- extras ----
// Ball mastery: damage dealt with a ball type earns mastery points; every
// star gives that ball type +4% damage for good.
var mastStars = []int{150, 450, 1000, 2000, 4000}

func (g *Game) mastery(base int) (pts, stars int) {
	pts = g.meta.Mast[strconv.Itoa(base)]
	for _, s := range mastStars {
		if pts >= s {
			stars++
		}
	}
	return
}

// gainMastery: called at the end of a run
func (g *Game) gainMastery() {
	if g.meta.Mast == nil {
		g.meta.Mast = map[string]int{}
	}
	per := map[int]float64{}
	for v, d := range g.dmgBy {
		per[v.base] += d
	}
	for base, d := range per {
		_, before := g.mastery(base)
		g.meta.Mast[strconv.Itoa(base)] += int(12 * math.Log10(1+d))
		if _, after := g.mastery(base); after > before {
			g.toast(fmt.Sprintf("Meisterschaft: %s jetzt %d Sterne (+%d%% Schaden)", ballDefs[base].name, after, 4*after), cYellow)
		}
	}
}

func (g *Game) applyMastery() {
	if g.daily { // daily and weekly runs: same conditions for everyone
		return
	}
	for base := 0; base < NB; base++ {
		if _, s := g.mastery(base); s > 0 {
			g.mods.typeDmg[base] += 0.04 * float64(s)
		}
	}
}

// restartRun: "again" from the end screen, same mode as before
func (g *Game) restartRun() {
	playSound(sndPick)
	if g.weekly {
		g.startWeekly()
		return
	}
	if g.daily {
		g.startDaily()
		return
	}
	g.newRun()
}

// renderStatsPage: book tab with lifetime numbers and ball mastery
func (g *Game) renderStatsPage(bx, cy, bw, ch int, tip func(string, string, uint32)) {
	st := g.meta.Stat
	t := st["time"]
	rows := [][2]string{
		{"Runs gespielt", fmt.Sprint(g.meta.Runs)},
		{"Siege", fmt.Sprint(g.meta.Wins)},
		{"Rekord-Stufe", fmt.Sprint(g.meta.Best)},
		{"Rekord Endlos", fmt.Sprint(g.meta.BestE)},
		{"Fluch-Stufe frei", fmt.Sprint(g.meta.CurseMax)},
		{"Spielzeit", fmt.Sprintf("%d:%02d h", t/3600, t/60%60)},
		{"Bosse besiegt", fmt.Sprint(st["boss"])},
		{"Höhlenbewohner besiegt", fmt.Sprint(st["kill"])},
		{"Pixel zerstört", fmtNum(float64(st["px"]))},
		{"Kugeln abgefeuert", fmtNum(float64(st["shots"]))},
		{"Truhen geöffnet", fmt.Sprint(st["chests"])},
		{"Seelen verdient", fmtNum(float64(st["souls"]))},
		{"Tages-Runs", fmt.Sprint(st["daily"])},
		{"Erfolge", fmt.Sprintf("%d / %d", len(g.meta.Ach), len(achList))},
	}
	w := bw/2 - 20
	boxT(bx+10, cy+2, w, ch-6, "LEBENSZEIT", cGrey3)
	for k, r := range rows {
		y := cy + 14 + k*13
		drawText(bx+20, y, r[0], cGrey3, 1)
		drawText(bx+10+w-10-textW(r[1], 1), y, r[1], cWhite, 1)
	}
	mx := bx + bw/2
	boxT(mx, cy+2, w, ch-6, "KUGEL-MEISTERSCHAFT", cGrey3)
	type mb struct{ base, pts, stars int }
	var list []mb
	for b := 0; b < NB; b++ {
		if p, s := g.mastery(b); p > 0 {
			list = append(list, mb{b, p, s})
		}
	}
	sort.Slice(list, func(i, j int) bool { return list[i].pts > list[j].pts })
	if len(list) == 0 {
		drawTextC(mx+w/2, cy+60, "Beende einen Run, um", cGrey2, 1)
		drawTextC(mx+w/2, cy+71, "Meisterschaft zu sammeln.", cGrey2, 1)
	}
	maxRows := (ch - 22) / 13
	for i, e := range list {
		if i >= maxRows {
			break
		}
		y := cy + 14 + i*13
		drawText(mx+10, y, clip(ballDefs[e.base].name, w-90), ballDefs[e.base].col, 1)
		for s := 0; s < len(mastStars); s++ {
			c := uint32(0x303030)
			if s < e.stars {
				c = cYellow
			}
			fillRect(mx+w-62+s*10, y+1, 7, 7, c)
		}
		if inRect(in.mx, in.my, mx+6, y-2, w-12, 12) {
			next := "Höchste Stufe erreicht"
			if e.stars < len(mastStars) {
				next = fmt.Sprintf("Nächster Stern bei %d Punkten", mastStars[e.stars])
			}
			tip(ballDefs[e.base].name, fmt.Sprintf("%d Meisterschaftspunkte · +%d%% Schaden · %s", e.pts, 4*e.stars, next), ballDefs[e.base].col)
		}
	}
}

// ---- summary ----
// Run summary on the end screen: damage per ball, cause of death and the
// path through the doors.
type pathStep struct {
	obj, bi int
	t       float64
	done    bool
}

func (g *Game) renderSummary(y int) {
	// left: numbers
	m := int(g.runTime)
	rows := [][2]string{
		{"Stufe", g.stageName()},
		{"Punkte", fmtNum(g.totalScore)},
		{"Bosse besiegt", fmt.Sprint(g.bossKills)},
		{"Zerstörte Pixel", fmtNum(float64(g.mined))},
		{"Truhen", fmt.Sprint(g.chests)},
		{"Zeit", fmt.Sprintf("%d:%02d", m/60, m%60)},
	}
	lx, w := fbW/2-214, 208
	boxT(lx, y, w, 104, "RUN", cGrey3)
	for k, r := range rows {
		drawText(lx+8, y+10+k*11, r[0], cGrey3, 1)
		drawText(lx+w-8-textW(r[1], 1), y+10+k*11, r[1], cWhite, 1)
	}
	cause := g.lastHurt
	if g.st == ST_WIN || g.won {
		cause = "Niemand - Sieg!"
	} else if cause == "" {
		cause = "Die Fäulnis"
	}
	drawText(lx+8, y+80, "Gefallen durch:", cGrey3, 1)
	g.drawClip(lx+8, y+90, cause, w-16, cRedL)

	// right: damage per ball
	rx := fbW/2 + 6
	boxT(rx, y, w, 104, "SCHADEN PRO KUGEL", cGrey3)
	type dv struct {
		v *BallVar
		d float64
	}
	var list []dv
	total := 0.0
	for v, d := range g.dmgBy {
		list = append(list, dv{v, d})
		total += d
	}
	sort.Slice(list, func(i, j int) bool { return list[i].d > list[j].d })
	if len(list) == 0 {
		drawTextC(rx+w/2, y+44, "Kein Schaden verursacht", cGrey2, 1)
	}
	for i, e := range list {
		if i >= 5 {
			break
		}
		yy := y + 12 + i*18
		drawBallTex(float64(rx+13), float64(yy+5), 5, e.v, g.ttime)
		col := rarInfo[e.v.rarity].col
		g.drawClip(rx+24, yy, e.v.name, w-70, col)
		p := e.d / total
		ps := fmt.Sprintf("%.0f%%", p*100)
		drawText(rx+w-8-textW(ps, 1), yy, ps, cWhite, 1)
		fillRect(rx+24, yy+9, w-34, 3, 0x202020)
		fillRect(rx+24, yy+9, int(float64(w-34)*p), 3, col)
	}

	// bottom: path through the doors (the newest 26 levels)
	py := y + 110
	boxT(lx, py, w*2+12, 32, "DEIN WEG", cGrey3)
	steps := g.path
	first := 0
	if len(steps) > 26 {
		first = len(steps) - 26
	}
	var tipS *pathStep
	tipN := 0
	for i := first; i < len(steps); i++ {
		s := steps[i]
		x := lx + 8 + (i-first)*16
		c := scaleC(mats[biomes[s.bi%len(biomes)].layers[0]].col, 0.55)
		if s.obj == OBJ_BOSS {
			c = 0xa02020
		} else if s.obj == OBJ_VAULT || s.obj == OBJ_MERCH || s.obj == OBJ_ARENA {
			c = 0xa08020
		}
		fillRect(x, py+9, 14, 14, c)
		oc := objInfo[s.obj].col
		if !s.done {
			oc = cRedL
		}
		rectLine(x, py+9, 14, 14, oc)
		drawTextC(x+7, py+13, fmt.Sprint((i+1)%100), cWhite, 1)
		if inRect(in.mx, in.my, x, py+9, 14, 14) {
			tipS, tipN = &steps[i], i+1
		}
	}
	if tipS != nil {
		st := "geschafft in " + fmtClock(tipS.t)
		if !tipS.done {
			st = "hier endete der Run"
		}
		g.tooltip(in.mx+10, in.my, fmt.Sprintf("Stufe %d: %s", tipN, objInfo[tipS.obj].name), biomes[tipS.bi%len(biomes)].name+" · "+st, objInfo[tipS.obj].col)
	}
}
