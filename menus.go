package main

import (
	"fmt"
	"sort"
)

// ---------------- collection (persisted in the save file) ----------------
func (g *Game) markBall(v *BallVar) {
	if v == nil || g.foundB[v.id] {
		return
	}
	g.foundB[v.id] = true
	g.meta.FoundB = append(g.meta.FoundB, v.id)
}

func (g *Game) markArt(a *Artifact) {
	if a == nil || g.foundA[a.id] {
		return
	}
	g.foundA[a.id] = true
	g.meta.FoundA = append(g.meta.FoundA, a.id)
}

func (g *Game) markBoss(k int) {
	for _, x := range g.meta.FoundX {
		if x == k {
			return
		}
	}
	g.meta.FoundX = append(g.meta.FoundX, k)
}

func (g *Game) initFound() {
	g.foundB, g.foundA = map[int]bool{}, map[int]bool{}
	for _, id := range g.meta.FoundB {
		g.foundB[id] = true
	}
	for _, id := range g.meta.FoundA {
		g.foundA[id] = true
	}
}

// ---------------- pause menu ----------------
const (
	BOOK_TUTORIAL = iota
	BOOK_PIXELS
	BOOK_BALLS
	BOOK_ARTS
	BOOK_BOSSES
	BOOK_SYN
	BOOK_ACH
	BOOK_STATS
)

func (g *Game) openBook(tab int, ret State) {
	g.bookTab, g.bookPage, g.bookRet = tab, 0, ret
	g.st = ST_BOOK
}

func (g *Game) renderPauseMenu() {
	blendRect(0, 0, fbW, fbH, cBlack, 0.82)
	items := []string{"WEITER", "INVENTAR", "TUTORIAL", "PIXEL-LEXIKON", "KUGELBUCH", "ARTEFAKTBUCH", "BESTIARIUM", "EINSTELLUNGEN", "AUFGEBEN"}
	armed := g.quitArm > 0 && g.ttime-g.quitArm < 3
	if g.inTutorial() {
		items[8] = "TUTORIAL VERLASSEN"
	} else if armed {
		items[8] = "WIRKLICH AUFGEBEN? (Run endet)"
	}
	bw, bh := 250, 34+len(items)*21
	bx, by := fbW/2-bw/2, fbH/2-bh/2
	boxT(bx, by, bw, bh, "PAUSE", cYellow)
	drawTextC(fbW/2, by+12, fmt.Sprintf("%s  ·  %s Punkte", g.stageName(), fmtNum(g.totalScore)), cGrey3, 1)
	for k, it := range items {
		if !btn(button{bx + 40, by + 26 + k*21, bw - 80, 17, it}, k == 0) {
			continue
		}
		switch k {
		case 0:
			g.st = ST_PLAY
		case 1:
			g.invRet = ST_PAUSE
			g.st = ST_INV
		case 2:
			g.openBook(BOOK_TUTORIAL, ST_PAUSE)
		case 3:
			g.openBook(BOOK_PIXELS, ST_PAUSE)
		case 4:
			g.openBook(BOOK_BALLS, ST_PAUSE)
		case 5:
			g.openBook(BOOK_ARTS, ST_PAUSE)
		case 6:
			g.openBook(BOOK_BOSSES, ST_PAUSE)
		case 7:
			g.openSettings(ST_PAUSE)
		case 8:
			if g.inTutorial() {
				g.endTutorial(false)
			} else if !armed {
				g.quitArm = g.ttime // first click only asks
				playSound(sndPick)
				return
			} else {
				g.quitArm = -10
				g.endRun()
			}
		}
		playSound(sndPick)
		return
	}
}

// ---------------- books ----------------
var matInfo = []struct {
	m    uint8
	desc string
}{
	{DIRT, "Weich, zerbricht sofort."},
	{MOSS, "Weich und brennt sehr gut."},
	{STONE, "Normales Gestein."},
	{HARD, "Zäher Fels, braucht mehrere Treffer."},
	{WOOD, "Wurzeln brennen lichterloh."},
	{MUSH, "Pilzfleisch, brennt gut."},
	{ICE, "Schmilzt sofort durch Feuer."},
	{BONE, "Zäh, findet sich in tiefen Gruften."},
	{MAGMA, "Sehr zäh, viele Punkte."},
	{OBSID, "Extrem zäh, schützt Schätze."},
	{ORE, "Golderz: viele Punkte, zählt für Erzrausch."},
	{CRYSTAL, "Kristall: sehr viele Punkte, zählt für Erzrausch."},
	{SHARD, "Splitter: Währung für den Händler."},
	{UPGRADE, "Rune: verbessert eine Kugel oder gibt Splitter."},
	{CHEST, "Truhenwand: schützt das Schloss."},
	{CHESTCORE, "Truhenschloss: bringt Splitter, zählt für Schatzsuche."},
	{BONUS, "Bonuspixel: löst 20 s einen Bonus-Effekt aus."},
	{GOLDEN, "Goldener Pixel: Ziel der Goldader."},
	{CURSE, "Fluchpixel: entfesselt Fäulnis um sich herum."},
	{BLOOM, "Moosblüte: wächst im Moos nach, viele Punkte."},
	{BUMPER, "Sprungpilz: unzerstörbar, schleudert Kugeln schneller zurück."},
	{ICICLE, "Eiszapfen: fällt herunter, wenn man den Fels darüber zerstört."},
	{LAVA, "Lava: fließt in Gänge und verbrennt dich. Kugeln lassen sie erstarren."},
	{BARREL, "Sprengfass: explodiert gewaltig - nicht danebenstehen!"},
	{GAS, "Gasblase: setzt Giftgas frei, explodiert bei Feuer."},
	{SAND, "Geröll: stürzt herunter, wenn man es untergräbt."},
	{FOSSIL, "Fossil: komplett freilegen, ohne es zu treffen = 30 Splitter."},
	{SWITCH, "Schalter: öffnet die Steintüren einer Schatzkammer."},
	{DOORW, "Steintür: unzerstörbar, nur ein Schalter öffnet sie."},
	{CORRUPT, "Fäulnis: wächst, kriecht auf dich zu, kostet Herzen."},
	{NEST, "Fäulnisnest: Ziel der Säuberung, sehr viele Punkte."},
	{BEDROCK, "Grundgestein: unzerstörbar."},
}

var tutorialPages = []struct {
	title string
	lines []string
}{
	{"Steuerung", []string{
		"Du bist ein kleiner Gräber mit Jetpack: W/A/S/D bewegen dich",
		"in alle Richtungen durch freigelegte Höhlen. Fels blockiert dich.",
		"Linksklick schießt direkt zum Mauszeiger (halten = Dauerfeuer).",
		"Rechtsklick halten und nach hinten ziehen = Schleuder:",
		"die Kugel fliegt in die Gegenrichtung, je weiter, desto schneller.",
		"Zerschieße Pixel, um dir Wege durch die Höhle zu bahnen.",
		"",
		"WASD / Pfeile / Mittelklick ziehen: Kamera  ·  Mausrad: Zoom",
		"1-3 oder Q/E: Kugel wählen  ·  I / Tab: Inventar  ·  Esc: Pause",
		"Strg halten + Maus über einen Pixel: zeigt, was der Pixel macht.",
	}},
	{"Punkte & Kombo", []string{
		"Jeder zerstörte Pixel bringt Punkte. Seltene Pixel sind mehr wert.",
		"Alle Punkte werden mit dem KOMBO-Multiplikator (oben links) multipliziert.",
		"",
		"Die Kombo misst, wie viele Pixel du in den letzten ~1,5 Sekunden zerstört",
		"hast. Je mehr auf einmal zerbricht, desto höher steigt sie. Machst du",
		"Pause, fällt sie langsam zurück auf x1. Der Balken zeigt, wie nah am",
		"Maximum du bist (anfangs x4).",
	}},
	{"Multiplikator aufbauen", []string{
		"- Halte immer möglichst viele Kugeln gleichzeitig im Feld (Anzeige unten).",
		"- Schieße in weiches Gestein (Erde, Moos, Pilze): zerbricht schneller.",
		"- Flächenschaden: Bomben-, Leeren-, Blitz- und Prismakugeln.",
		"- Gift und Feuer breiten sich aus und zerstören dauerhaft weiter.",
		"- Gefrorene Pixel zersplittern in Ketten. Kettenexplosionen helfen.",
		"- Artefakte: höherer max. Multiplikator, Kombo hält länger,",
		"  Multiplikator steigt schneller, Kombo startet höher.",
		"- Belohnungen 'Multiplikator' und 'Kettenglück', Bonus 'Dauerkombo'.",
	}},
	{"Ziele", []string{
		"Vor jeder Ebene wählst du aus drei Türen. Jede hat ein zufälliges",
		"Ziel und eine Belohnung. Elite-Türen sind härter, geben aber zwei.",
		"",
		"Punktejagd · Zeitdruck · Erzrausch · Runenjagd · Schatzsuche",
		"Belagerung · Kettenmeister · Ausgang · Goldader · Säuberung",
		"",
		"Das aktuelle Ziel und der Fortschritt stehen oben in der Leiste.",
		"Ein gelber Pfeil und die Karte zeigen zum Ziel, wenn es einen Ort hat.",
	}},
	{"Fäulnis", []string{
		"Nach kurzer Zeit erwacht die Fäulnis (lila) in der Tiefe.",
		"Sie wächst durch Höhlen und kriecht gezielt auf dich zu.",
		"Erreicht sie ihn, verlierst du ein Herz. Ohne Herzen endet der Run.",
		"Kugeln zerstören Fäulnis. Läuternde Kugeln machen 4x Schaden.",
		"Rote Fluchpixel entfesseln zusätzliche Fäulnis.",
	}},
	{"Kugeln & Artefakte", []string{
		"Du trägst maximal 3 Kugeln und 10 Artefakte.",
		"300 Kugeln und über 400 Artefakte mit Vor- und Nachteilen.",
		"Seltenheit: grau, grün, blau, lila, orange (legendär).",
		"Rote Zeilen sind Nachteile. Die Paria-Kugel wird durch Nachteile stärker.",
		"Grüne Runen in der Welt verbessern deine Kugeln.",
		"Gefundene Items landen dauerhaft im Kugel- und Artefaktbuch.",
	}},
	{"Händler & Splitter", []string{
		"Pinke Splitter-Kristalle liegen in der Welt, Truhen geben mehr.",
		"Verkaufe Items im Inventar für Splitter.",
		"Der Händler kommt fest vor jedem Boss und nach jeder zweiten",
		"Ebene mit 22% Chance - zusätzlich zur normalen Wegwahl.",
		"Jede Ware gibt es nur einmal pro Besuch. Vor Bossen gibt es immer einen",
		"Heiltrank, sonst nur manchmal. Der Kristall ist selten vorrätig.",
	}},
	{"Bosse", []string{
		"Alle 5 Stufen wartet ein zufälliger Boss (über 60 verschiedene).",
		"Alle 10 Stufen: ein ULTIMATIVER Endboss mit doppelt so vielen Fähigkeiten.",
		"Jeder Boss hat eigene Fähigkeiten - der Name erscheint über ihm.",
		"Ultis werden rot angekündigt: Weiche aus, solange die Leiste läuft!",
		"Unter 50% Leben verwandelt er sich. Läuft die Zeit ab: Raserei.",
		"Geschosse kannst du mit deinen Kugeln abfangen.",
		"Besiegte Bosse landen im Bestiarium (Pause-Menü).",
	}},
	{"Endlosmodus", []string{
		"Nach dem Boss auf Stufe 20 kannst du den Run beenden",
		"oder in den Endlosmodus wechseln.",
		"Dort geht es ohne Ende weiter: Felder, Ziele und Bosse",
		"werden immer stärker. Wie weit trägt dein Build?",
		"Seelen gibt es vor allem für Tiefe und besiegte Bosse.",
		"Gib sie in der Seelenschmiede aus (36 dauerhafte Verbesserungen in 5 Kategorien).",
	}},
}

func (g *Game) renderBook() {
	if g.w != nil && g.bookRet != ST_TITLE {
		g.renderPlay()
		blendRect(0, 0, fbW, fbH, cBlack, 0.88)
	} else {
		g.crtBackdrop()
		blendRect(0, 0, fbW, fbH, cBlack, 0.55)
	}
	bx, by, bw, bh := 10, 10, fbW-20, fbH-20
	box(bx, by, bw, bh, 0)
	tabs := []string{"HILFE", "PIXEL", "KUGELN", "ARTEFAKTE", "BOSSE", "SYNERGIEN", "ERFOLGE", "STATISTIK"}
	tw := (bw - 112) / len(tabs)
	for k, t := range tabs {
		x := bx + 10 + k*tw
		hov := inRect(in.mx, in.my, x, by+8, tw-6, 15)
		c := uint32(cGrey2)
		if k == g.bookTab {
			c = cYellow
		} else if hov {
			c = cWhite
		}
		rectLine(x, by+8, tw-6, 15, c)
		drawTextC(x+(tw-6)/2, by+12, t, c, 1)
		if hov && in.lPress {
			g.bookTab, g.bookPage = k, 0
			playSound(sndPick)
		}
	}
	if btn(button{bx + bw - 104, by + 7, 94, 17, "ZURÜCK"}, true) || in.press[0x1B] {
		g.st = g.bookRet
		return
	}
	cy := by + 32
	ch := bh - 32 - 28
	pages := 1
	tip := func(string, string, uint32) {}
	var tipT, tipD string
	var tipC uint32
	tip = func(t, d string, c uint32) { tipT, tipD, tipC = t, d, c }
	switch g.bookTab {
	case BOOK_TUTORIAL:
		pages = len(tutorialPages)
		p := tutorialPages[clampi(g.bookPage, 0, pages-1)]
		drawBlockText(fbW/2, cy+4, p.title, 2, 0x24383c)
		for i, l := range p.lines {
			drawTextC(fbW/2, cy+34+i*14, l, cWhite, 1)
		}
	case BOOK_PIXELS:
		perPage := maxi(1, ch/22)
		pages = (len(matInfo) + perPage - 1) / perPage
		start := g.bookPage * perPage
		for i := start; i < len(matInfo) && i < start+perPage; i++ {
			mi := matInfo[i]
			y := cy + (i-start)*22
			tx := matTex[mi.m]
			pat := patterns[matPat[mi.m]]
			for yy := 0; yy < 4; yy++ {
				for xx := 0; xx < 4; xx++ {
					fillRect(bx+14+xx*4, y+yy*4, 4, 4, tx[pat[yy][xx]-'0'])
				}
			}
			rectLine(bx+13, y-1, 18, 18, cBlack)
			md := mats[mi.m]
			drawText(bx+40, y+1, md.name, tx[0], 1)
			info := "unzerstörbar"
			if md.hp > 0 {
				info = fmt.Sprintf("Härte %.0f  ·  %.0f Punkte", md.hp, md.val*10)
			}
			if mi.m == GOLDEN {
				info = "Ziel-Pixel"
			}
			drawText(bx+40, y+10, info, cGrey2, 1)
			drawText(bx+210, y+5, clip(mi.desc, bw-220), cWhite, 1)
		}
	case BOOK_BALLS, BOOK_ARTS:
		var ids []int
		found := 0
		title := "KUGELBUCH"
		if g.bookTab == BOOK_ARTS {
			title, found = "ARTEFAKTBUCH", len(g.foundA)
			for i := range artCatalog {
				ids = append(ids, i)
			}
		} else {
			for i, v := range ballCatalog {
				if !v.retired { // retired types are hidden from the book
					ids = append(ids, i)
					if g.foundB[i] {
						found++
					}
				}
			}
		}
		n := len(ids)
		drawText(bx+12, cy, fmt.Sprintf("%s  ·  %d von %d gefunden", title, found, n), cWhite, 1)
		cell := 20
		cols := maxi(1, (bw-24)/cell)
		rows := maxi(1, (ch-16)/cell)
		perPage := cols * rows
		pages = (n + perPage - 1) / perPage
		start := g.bookPage * perPage
		// sort by rarity, then id, so the book reads from common to legendary
		sort.SliceStable(ids, func(a, b int) bool {
			if g.bookTab == BOOK_BALLS {
				va, vb := ballCatalog[ids[a]], ballCatalog[ids[b]]
				if va.rarity != vb.rarity {
					return va.rarity < vb.rarity
				}
				return va.power < vb.power
			}
			aa, ab := artCatalog[ids[a]], artCatalog[ids[b]]
			if aa.rarity != ab.rarity {
				return aa.rarity < ab.rarity
			}
			return aa.power < ab.power
		})
		for k := start; k < n && k < start+perPage; k++ {
			id := ids[k]
			i := k - start
			x := bx + 12 + (i%cols)*cell
			y := cy + 14 + (i/cols)*cell
			var rar int
			var known bool
			if g.bookTab == BOOK_BALLS {
				rar, known = ballCatalog[id].rarity, g.foundB[id]
			} else {
				rar, known = artCatalog[id].rarity, g.foundA[id]
			}
			rc := rarInfo[rar].col
			fillRect(x, y, cell-3, cell-3, 0x101010)
			if known {
				rectLine(x, y, cell-3, cell-3, rc)
				if g.bookTab == BOOK_BALLS {
					v := ballCatalog[id]
					drawBallTex(float64(x)+8, float64(y)+8, 6, v, g.ttime)
					if v.neg > 0 {
						fillRect(x+cell-7, y+2, 2, 2, cRedL)
					}
				} else {
					a := artCatalog[id]
					drawArtIcon(x+(cell-3)/2, y+(cell-3)/2, 1, a)
					if a.neg > 0 {
						fillRect(x+cell-7, y+2, 2, 2, cRedL)
					}
				}
			} else {
				rectLine(x, y, cell-3, cell-3, 0x2a2a2a)
				drawTextC(x+(cell-3)/2, y+5, "?", 0x3a3a3a, 1)
			}
			if inRect(in.mx, in.my, x, y, cell-3, cell-3) {
				if !known {
					tip("???", rarInfo[rar].name+"\nNoch nicht gefunden.", rc)
				} else if g.bookTab == BOOK_BALLS {
					v := ballCatalog[id]
					tip(v.name, rarInfo[rar].name+"\n"+v.desc(), rc)
				} else {
					a := artCatalog[id]
					tip(a.name, rarInfo[rar].name+"\n"+a.desc(), rc)
				}
			}
		}
	}
	if g.bookTab == BOOK_BOSSES {
		pages = g.renderBestiary(bx, cy, bw, ch, tip)
	}
	if g.bookTab == BOOK_STATS {
		g.renderStatsPage(bx, cy, bw, ch, tip)
	}
	if g.bookTab == BOOK_SYN {
		g.renderSynPage(bx, cy, bw, ch, tip)
	}
	if g.bookTab == BOOK_ACH {
		pages = g.renderAchPage(bx, cy, bw, ch, g.bookPage, tip)
	}
	// paging
	if pages > 1 {
		py := by + bh - 22
		if g.bookPage > 0 && (btn(button{bx + 12, py, 70, 15, "< ZURÜCK"}, false) || in.press[0x25] || in.wheel > 0) {
			g.bookPage--
		}
		drawTextC(fbW/2, py+4, fmt.Sprintf("Seite %d / %d", g.bookPage+1, pages), cGrey3, 1)
		if g.bookPage < pages-1 && (btn(button{bx + bw - 82, py, 70, 15, "WEITER >"}, false) || in.press[0x27] || in.wheel < 0) {
			g.bookPage++
		}
	}
	if tipT != "" {
		g.tooltip(in.mx+10, in.my+10, tipT, tipD, tipC)
	}
}

// renderBestiary: every boss ever defeated, with type and abilities
func (g *Game) renderBestiary(bx, cy, bw, ch int, tip func(string, string, uint32)) int {
	seen := map[int]bool{}
	for _, k := range g.meta.FoundX {
		seen[k] = true
	}
	cols := 2
	rowH := 34
	perPage := cols * maxi(1, ch/rowH)
	pages := (len(bossDefs) + perPage - 1) / perPage
	g.bookPage = clampi(g.bookPage, 0, pages-1)
	drawTextC(fbW/2, cy, fmt.Sprintf("Besiegt: %d / %d", len(seen), len(bossDefs)), cGrey3, 1)
	cw := (bw - 30) / cols
	start := g.bookPage * perPage
	for i := start; i < len(bossDefs) && i < start+perPage; i++ {
		d := bossDefs[i]
		k := i - start
		x := bx + 10 + (k%cols)*(cw+10)
		y := cy + 12 + (k/cols)*rowH
		known := seen[i]
		rectLine(x, y, cw, rowH-4, 0x2a2a2a)
		if !known {
			drawText(x+30, y+5, "???", 0x4a4a4a, 1)
			if d.ult {
				drawText(x+30, y+15, "Ultimativer Endboss", 0x4a4a4a, 1)
			}
			fillCircle(float64(x+14), float64(y+15), 9, 0x1a1a1a)
			continue
		}
		fillCircle(float64(x+14), float64(y+15), 10, cBlack)
		fillCircle(float64(x+14), float64(y+15), 9, d.col)
		fillCircle(float64(x+12), float64(y+13), 4, d.col2)
		nc := uint32(cWhite)
		if d.ult {
			nc = cYellow
		}
		drawText(x+30, y+4, clip(d.name, cw-36), nc, 1)
		drawText(x+30, y+14, clip(archInfo[d.arch].name+" · "+d.title, cw-36), cGrey2, 1)
		if n, best := g.bossBest(i); n > 0 {
			s := fmt.Sprintf("%dx besiegt · Bestzeit %s", n, fmtClock(best))
			drawText(x+30, y+23, clip(s, cw-36), 0x9af07a, 1)
		}
		if inRect(in.mx, in.my, x, y, cw, rowH-4) {
			desc := ""
			for _, a := range d.abil {
				p := "· "
				if isUlt(a) {
					p = "ULTI: "
				}
				desc += p + abilDefs[a].name + " - " + abilDefs[a].desc + "\n"
			}
			tip(d.name, desc, d.col2)
		}
	}
	return pages
}
