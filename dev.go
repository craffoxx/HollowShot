package main

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
)

// Developer / cheat tool. Only available when a file "dev.txt" lies next to
// the exe (or the game is started with -dev). F10 opens the panel.
// Runs where cheats were used never reach the online boards or achievements.

type devState struct {
	open               bool
	tab, page          int
	god, rapid, noCorr bool
	dmg10, fast, gold  bool
	rar                int // rarity filter for item lists, -1 = all
	sel                int
	nextObj, nextBiome int
	msg                string
	msgT               float64
}

var devEnabled = func() bool {
	for _, a := range os.Args[1:] {
		if a == "-dev" || a == "--dev" {
			return true
		}
	}
	if exe, err := os.Executable(); err == nil {
		if _, err := os.Stat(filepath.Join(filepath.Dir(exe), "dev.txt")); err == nil {
			return true
		}
	}
	return os.Getenv("HOLLOWSHOT_DEV") != ""
}()

var devTabs = []string{"SPIELER", "KUGELN", "ARTEFAKTE", "GEGNER", "LEVEL", "META"}

func (g *Game) devSay(s string) {
	g.dev.msg, g.dev.msgT = s, 2.5
	playSound(sndSelect)
}

// devCheat marks the run so it stays off the boards
func (g *Game) devCheat() {
	if g.st == ST_PLAY || g.w != nil {
		g.cheated = true
	}
}

// devTick runs every frame: hotkey and the permanent cheats
func (g *Game) devTick(dt float64) {
	if !devEnabled {
		return
	}
	if in.press[0x79] { // F10
		g.dev.open = !g.dev.open
		in.press[0x79] = false
		g.lockInput()
	}
	if g.dev.msgT > 0 {
		g.dev.msgT -= dt
	}
	if g.st != ST_PLAY {
		return
	}
	d := &g.dev
	if d.god {
		g.hearts = g.maxHearts
		g.invuln = math.Max(g.invuln, 0.1)
	}
	if d.rapid {
		g.fireCD = 0
	}
	if d.noCorr {
		g.corrStart = 1e9
	}
	if d.gold {
		g.splitters = maxi(g.splitters, 999)
	}
}

func (g *Game) devToggle(x, y int, label string, v *bool) {
	c := "AUS"
	if *v {
		c = "AN"
	}
	if btn(button{x, y, 150, 15, label + ": " + c}, *v) {
		*v = !*v
		g.devCheat()
		g.devSay(label + " " + c)
	}
}

func (g *Game) devBtn(x, y, w int, label string) bool {
	if btn(button{x, y, w, 15, label}, false) {
		g.devCheat()
		return true
	}
	return false
}

// renderDev draws the panel on top of everything; returns true while open
func (g *Game) renderDev() bool {
	if !devEnabled {
		return false
	}
	d := &g.dev
	if d.msgT > 0 {
		drawTextC(fbW/2+1, 61, d.msg, cBlack, 1)
		drawTextC(fbW/2, 60, d.msg, cGreen, 1)
	}
	if !d.open {
		return false
	}
	w, h := minI(600, fbW-20), minI(330, fbH-20)
	x, y := (fbW-w)/2, (fbH-h)/2
	blendRect(0, 0, fbW, fbH, cBlack, 0.5)
	fillRect(x, y, w, h, 0x0c1012)
	boxT(x, y, w, h, "ENTWICKLER-TOOL  (F10 schließt)", cGreen)
	tw := (w - 20) / len(devTabs)
	for i, t := range devTabs {
		if btn(button{x + 10 + i*tw, y + 12, tw - 4, 15, t}, d.tab == i) {
			d.tab, d.page = i, 0
		}
	}
	cx, cy, cw := x+10, y+34, w-20
	ch := h - 44
	inRun := g.st == ST_PLAY && g.w != nil
	switch d.tab {
	case 0:
		if !inRun {
			drawTextC(fbW/2, cy+60, "Starte zuerst einen Run.", cGrey3, 1)
			break
		}
		g.devToggle(cx, cy, "Gottmodus", &d.god)
		g.devToggle(cx, cy+18, "Dauerfeuer", &d.rapid)
		g.devToggle(cx, cy+36, "Schaden x10", &d.dmg10)
		g.devToggle(cx, cy+54, "Keine Fäulnis", &d.noCorr)
		g.devToggle(cx, cy+72, "Unendlich Splitter", &d.gold)
		g.devToggle(cx, cy+90, "Doppeltes Tempo", &d.fast)
		x2 := cx + 170
		if g.devBtn(x2, cy, 150, "Herzen auffüllen") {
			g.hearts = g.maxHearts
		}
		if g.devBtn(x2, cy+18, 150, "+1 Herz (max)") {
			g.devHearts++
			g.recalc()
			g.hearts = g.maxHearts
		}
		if g.devBtn(x2, cy+36, 150, "+500 Splitter") {
			g.splitters += 500
		}
		if g.devBtn(x2, cy+54, 150, "Karte aufdecken") {
			for i := range g.w.rev {
				g.w.rev[i] = 1
			}
		}
		if g.devBtn(x2, cy+72, 150, "Alle Kugeln +1 Stufe") {
			for i := range g.loadout {
				g.loadout[i].lvl = minI(g.loadout[i].lvl+1, 9)
			}
			g.recalc()
		}
		if g.devBtn(x2, cy+90, 150, "Inventar leeren") {
			g.arts = nil
			g.recalc()
		}
		x3 := cx + 340
		if g.devBtn(x3, cy, 150, "Punkte x10") {
			g.totalScore *= 10
			g.score *= 10
		}
		if g.devBtn(x3, cy+18, 150, "Multiplikator max") {
			g.recent = 1e9
		}
		if g.devBtn(x3, cy+36, 150, "Sterben (Test)") {
			d.god = false
			g.hearts = 1
			g.invuln = 0
			g.hurt("Entwickler-Test")
		}
		drawText(cx, cy+120, fmt.Sprintf("Stufe %d · Herzen %d/%d · Splitter %d · Kugeln %d · Artefakte %d · Biom %s",
			g.floor, g.hearts, g.maxHearts, g.splitters, len(g.loadout), len(g.arts), biomes[g.bi].name), cGrey3, 1)
	case 1, 2:
		g.devItemList(cx, cy, cw, ch, d.tab == 1, inRun)
	case 3:
		if !inRun {
			drawTextC(fbW/2, cy+60, "Starte zuerst einen Run.", cGrey3, 1)
			break
		}
		for k, n := range enemyNames {
			yy := cy + k*18
			drawText(cx, yy+4, n, cWhite, 1)
			if g.devBtn(cx+110, yy, 70, "normal") {
				g.spawnEnemy(k, 6)
			}
			if g.devBtn(cx+184, yy, 70, "Elite") {
				if e := g.spawnEnemy(k, 6); e != nil {
					e.elite = true
					e.hp *= 3
				}
			}
			if g.devBtn(cx+258, yy, 80, "Champion") {
				if e := g.spawnEnemy(k, 6); e != nil {
					e.champ, e.elite = champNames[0], true
					e.hp *= 10
					e.max = e.hp
					e.r *= 1.5
					e.size = 1
				}
			}
		}
		if g.devBtn(cx+360, cy, 150, "Alle Gegner töten") {
			for _, e := range g.enemies {
				if !e.dead {
					g.damageEnemy(e, 1e12)
				}
			}
		}
		if g.devBtn(cx+360, cy+18, 150, "Boss sofort besiegen") && g.boss != nil && !g.boss.dead {
			g.killBoss()
			d.open = false
		}
		drawText(cx, cy+100, "Boss bekämpfen (Klick startet den Kampf sofort):", cGrey3, 1)
		bw := (cw - 8) / 4
		per := 4 * ((ch - 118) / 17)
		pages := (len(bossDefs) + per - 1) / per
		for i := d.page * per; i < len(bossDefs) && i < (d.page+1)*per; i++ {
			k := i - d.page*per
			bd := bossDefs[i]
			if btn(button{cx + (k%4)*(bw+2), cy + 112 + (k/4)*17, bw, 15, clip(bd.name, bw-8)}, false) {
				g.devCheat()
				g.bossKind = i
				g.door = Door{obj: OBJ_BOSS, biome: g.bi, reward: R_SHARDS, reward2: -1}
				g.loadLevel()
				d.open = false
			}
		}
		g.devPager(cx, y+h-22, cw, pages)
	case 4:
		drawText(cx, cy+4, fmt.Sprintf("Stufe: %d", g.floor), cWhite, 1)
		if g.devBtn(cx+80, cy, 30, "-") {
			g.floor = maxi(1, g.floor-1)
		}
		if g.devBtn(cx+114, cy, 30, "+") {
			g.floor++
		}
		if g.devBtn(cx+148, cy, 40, "+5") {
			g.floor += 5
		}
		if inRun && g.devBtn(cx+200, cy, 140, "Level abschließen") {
			g.levelComplete()
			d.open = false
		}
		if !inRun && g.devBtn(cx+200, cy, 140, "Run ab Stufe starten") {
			f := g.floor
			g.daily, g.weekly = false, false
			g.newRun()
			g.floor = maxi(0, f-1)
			g.offerDoors()
			g.cheated = true
			d.open = false
		}
		drawText(cx, cy+24, "Nächstes Level: Ziel", cGrey3, 1)
		ow := (cw - 8) / 5
		for o := 0; o < NOBJ; o++ {
			if o == OBJ_TUTORIAL {
				continue
			}
			k := o
			if o > OBJ_TUTORIAL {
				k--
			}
			if btn(button{cx + (k%5)*(ow+2), cy + 36 + (k/5)*17, ow, 15, clip(objInfo[o].name, ow-6)}, d.nextObj == o) {
				d.nextObj = o
			}
		}
		yy := cy + 36 + 4*17 + 6
		drawText(cx, yy, "Biom", cGrey3, 1)
		bw := (cw - 8) / len(biomes)
		for b := range biomes {
			if btn(button{cx + b*(bw+2), yy + 12, bw, 15, clip(biomes[b].name, bw-6)}, d.nextBiome == b) {
				d.nextBiome = b
			}
		}
		if inRun && g.devBtn(cx, yy+34, 200, "Dieses Level jetzt laden") {
			g.bossKind = -1
			g.door = Door{obj: d.nextObj, biome: d.nextBiome, reward: R_SHARDS, reward2: -1}
			g.loadLevel()
			d.open = false
		}
		drawText(cx, yy+58, "Ereignis auslösen:", cGrey3, 1)
		ew := (cw - 8) / 3
		for k := 0; k < NEV; k++ {
			if inRun && btn(button{cx + (k%3)*(ew+2), yy + 70 + (k/3)*17, ew, 15, eventNames[k]}, false) {
				g.devCheat()
				g.startEvent(k)
				d.open = false
			}
		}
	case 5:
		col := func(i int) int { return cx + i*(cw/3) }
		bw := cw/3 - 8
		if g.devBtn(col(0), cy, bw, "+10.000 Seelen") {
			g.meta.Souls += 10000
			g.saveMeta()
		}
		if g.devBtn(col(0), cy+18, bw, "Seelenschmiede maxen") {
			for _, u := range metaUps {
				g.meta.Up[u.id] = u.max
			}
			g.saveMeta()
		}
		if g.devBtn(col(0), cy+36, bw, "Seelenschmiede leeren") {
			g.meta.Up = map[string]int{}
			g.saveMeta()
		}
		if g.devBtn(col(0), cy+54, bw, "Fluch-Stufen alle frei") {
			g.meta.CurseMax = len(curses)
			g.saveMeta()
		}
		if g.devBtn(col(1), cy, bw, "Sammlung komplett") {
			for _, v := range ballCatalog {
				g.markBall(v)
			}
			for _, a := range artCatalog {
				g.markArt(a)
			}
			for _, s := range synergies {
				if g.meta.Syn == nil {
					g.meta.Syn = map[string]bool{}
				}
				g.meta.Syn[s.name] = true
			}
			g.saveMeta()
		}
		if g.devBtn(col(1), cy+18, bw, "Alle Erfolge freischalten") {
			if g.meta.Ach == nil {
				g.meta.Ach = map[string]bool{}
			}
			for _, a := range achList {
				g.meta.Ach[a.id] = true
			}
			g.saveMeta()
		}
		if g.devBtn(col(1), cy+36, bw, "Erfolge zurücksetzen") {
			g.meta.Ach = map[string]bool{}
			g.meta.Title, g.meta.Frame = "", 0
			g.saveMeta()
		}
		if g.devBtn(col(1), cy+54, bw, "Meisterschaft max") {
			if g.meta.Mast == nil {
				g.meta.Mast = map[string]int{}
			}
			for b := 0; b < NB; b++ {
				g.meta.Mast[fmt.Sprint(b)] = mastStars[len(mastStars)-1]
			}
			g.saveMeta()
		}
		if g.devBtn(col(0), cy+72, bw, "Seelen auf 0") {
			g.meta.Souls = 0
			g.saveMeta()
		}
		if g.devBtn(col(1), cy+72, bw, "Meisterschaft zurücksetzen") {
			g.meta.Mast = map[string]int{}
			g.saveMeta()
			if g.w != nil {
				g.recalc()
			}
		}
		if g.devBtn(col(2), cy+72, bw, "Fluch-Stufen zurücksetzen") {
			g.meta.Curse, g.meta.CurseMax = 0, 0
			g.saveMeta()
		}
		if g.devBtn(col(2), cy, bw, "Tutorial zurücksetzen") {
			g.meta.TutDone = false
			g.saveMeta()
		}
		if g.devBtn(col(2), cy+18, bw, "Tages-Run zurücksetzen") {
			g.meta.DailyDay, g.meta.DailyTries, g.meta.DailyBest = 0, 0, 0
			g.saveMeta()
		}
		if g.devBtn(col(2), cy+36, bw, "Patchnotes erneut zeigen") {
			g.meta.SeenVer = ""
			g.saveMeta()
		}
		if g.devBtn(col(2), cy+54, bw, "Demo-Modus starten") && g.st == ST_TITLE {
			d.open = false
			g.startDemo()
		}
		drawText(cx, cy+100, fmt.Sprintf("Seelen %d · Runs %d · Siege %d · Rekord %d · Erfolge %d/%d", g.meta.Souls, g.meta.Runs, g.meta.Wins, g.meta.Best, len(g.meta.Ach), len(achList)), cGrey3, 1)
		drawText(cx, cy+116, "Hinweis: Runs mit Cheats landen nicht in der Online-Bestenliste.", cGrey2, 1)
	}
	return true
}

func (g *Game) devPager(x, y, w, pages int) {
	d := &g.dev
	if pages <= 1 {
		return
	}
	if btn(button{x, y, 40, 15, "<"}, false) && d.page > 0 {
		d.page--
	}
	drawTextC(x+w/2, y+4, fmt.Sprintf("Seite %d / %d", d.page+1, pages), cGrey3, 1)
	if btn(button{x + w - 40, y, 40, 15, ">"}, false) && d.page < pages-1 {
		d.page++
	}
	if in.wheel != 0 {
		d.page = clampi(d.page-in.wheel, 0, pages-1)
	}
}

// devItemList: every ball or artifact, filterable by rarity; click = take it
func (g *Game) devItemList(cx, cy, cw, ch int, balls, inRun bool) {
	d := &g.dev
	rw := (cw - 8) / 6
	for r := -1; r < NRAR; r++ {
		name := "ALLE"
		col := uint32(cWhite)
		if r >= 0 {
			name, col = strings.ToUpper(rarInfo[r].name), rarInfo[r].col
		}
		if btn(button{cx + (r+1)*(rw+2), cy, rw, 15, clip(name, rw-6)}, d.rar == r) {
			d.rar, d.page, d.sel = r, 0, 0
		}
		_ = col
	}
	type it struct {
		name string
		rar  int
		v    *BallVar
		a    *Artifact
		take func()
	}
	var list []it
	if balls {
		for _, v := range ballCatalog {
			v := v
			if v.retired {
				continue
			}
			list = append(list, it{v.name, v.rarity, v, nil, func() {
				if !g.addBall(v, true) {
					g.devSay("Kein Platz: " + v.name)
				}
			}})
		}
	} else {
		for _, a := range artCatalog {
			a := a
			list = append(list, it{a.name, a.rarity, nil, a, func() { g.gainArtifact(a); g.recalc() }})
		}
	}
	var shown []it
	for _, e := range list {
		if d.rar < 0 || e.rar == d.rar {
			shown = append(shown, e)
		}
	}
	// left: list in two columns, right: details of the hovered entry
	lw := cw * 56 / 100
	cols := 2
	iw := (lw - 4) / cols
	rows := (ch - 60) / 15
	per := rows * cols
	pages := (len(shown) + per - 1) / per
	d.page = clampi(d.page, 0, maxi(0, pages-1))
	if d.sel >= len(shown) {
		d.sel = 0
	}
	for i := d.page * per; i < len(shown) && i < (d.page+1)*per; i++ {
		k := i - d.page*per
		e := shown[i]
		x := cx + (k/rows)*(iw+4)
		y := cy + 20 + (k%rows)*15
		hov := inRect(in.mx, in.my, x, y, iw, 14)
		if hov {
			d.sel = i
		}
		if hov || d.sel == i {
			fillRect(x, y, iw, 14, 0x203028)
		}
		g.drawClip(x+4, y+3, e.name, iw-8, rarInfo[e.rar].col)
		if hov && in.lPress {
			if !inRun {
				g.devSay("Starte zuerst einen Run.")
			} else {
				g.devCheat()
				e.take()
				g.devSay("Erhalten: " + e.name)
			}
		}
	}
	if len(shown) > 0 {
		e := shown[d.sel]
		dx, dw := cx+lw+8, cw-lw-8
		dh := ch - 44
		rc := rarInfo[e.rar].col
		fillRect(dx, cy+20, dw, dh, 0x10161a)
		rectLine(dx, cy+20, dw, dh, scaleC(rc, 0.6))
		yy := cy + 26
		if e.v != nil {
			drawBallTex(float64(dx+16), float64(yy+10), 9, e.v, g.ttime)
		} else {
			drawArtIcon(dx+16, yy+10, 2, e.a)
		}
		for i, l := range wrap(e.name, dw-40, 1) {
			if i < 2 {
				drawText(dx+32, yy+i*10, l, rc, 1)
			}
		}
		drawText(dx+32, yy+21, rarInfo[e.rar].name, cGrey3, 1)
		yy += 36
		var stats [][2]string
		var desc string
		if v := e.v; v != nil {
			bd := ballDefs[v.base]
			stats = [][2]string{
				{"Kugelart", bd.name},
				{"Stärke", fmt.Sprintf("%.2f", v.power)},
				{"Tempo", fmt.Sprintf("%.0f", bd.speed)},
				{"Eigenschaften", fmt.Sprintf("%d (%d negativ)", len(v.traits), v.neg)},
				{"ID", fmt.Sprint(v.id)},
			}
			if _, st := g.mastery(v.base); st > 0 {
				stats = append(stats, [2]string{"Meisterschaft", fmt.Sprintf("%d Sterne", st)})
			}
			desc = v.desc()
		} else {
			a := e.a
			kind := "Normales Artefakt"
			if a.kind >= 0 && a.kind < NREL {
				kind = "Relikt: " + relics[a.kind].name
			}
			stats = [][2]string{
				{"Art", kind},
				{"Effekte", fmt.Sprint(len(a.effects))},
				{"Stapelbar", map[bool]string{true: "ja", false: "nein"}[a.stack]},
				{"ID", fmt.Sprint(a.id)},
			}
			desc = a.desc()
		}
		for _, st := range stats {
			drawText(dx+6, yy, st[0], cGrey3, 1)
			drawText(dx+dw-6-textW(clip(st[1], dw/2), 1), yy, clip(st[1], dw/2), cWhite, 1)
			yy += 10
		}
		yy += 4
		fillRect(dx+6, yy, dw-12, 1, 0x304048)
		yy += 5
		for _, para := range strings.Split(desc, "\n") {
			c := uint32(0xd0d8da)
			if strings.HasPrefix(para, "+ ") || strings.HasPrefix(para, "* ") {
				c = 0x9af07a
			} else if strings.HasPrefix(para, "- ") {
				c = cRedL
			}
			for _, l := range wrap(para, dw-12, 1) {
				if yy > cy+20+dh-10 {
					break
				}
				drawText(dx+6, yy, l, c, 1)
				yy += 10
			}
		}
	}
	drawText(cx, cy+ch-36, fmt.Sprintf("%d Einträge · Klick = ins Spiel holen", len(shown)), cGrey2, 1)
	g.devPager(cx, cy+ch-22, cw, pages)
}
