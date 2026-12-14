package main

import (
	"fmt"
	"math"
)

// Tutorial level: a guided practice cave that introduces the core mechanics
// step by step. It starts automatically on the very first game and can be
// replayed from the title menu. Nothing in it costs hearts or counts as a run.

type tutStep struct {
	title string
	lines []string
}

var tutSteps = []tutStep{
	{"Willkommen bei Hollowshot!", []string{
		"Der kleine Gräber bist du. Deine Kugeln zerstören Pixel,",
		"jeder zerstörte Pixel bringt Punkte. Los geht's!"}},
	{"Bewegen", []string{
		"Mit W, A, S, D bewegst du dich in alle Richtungen durch freie Höhlen.",
		"Fels blockiert dich - schieß dir den Weg frei. Flieg ein Stück herum!"}},
	{"Schleuder", []string{
		"RECHTSKLICK gedrückt halten, nach hinten ziehen und loslassen:",
		"die Kugel fliegt in die Gegenrichtung - je weiter gezogen, desto schneller."}},
	{"Direktschuss", []string{
		"LINKSKLICK schießt direkt in Richtung Maus.",
		"Gedrückt halten = Dauerfeuer. Feuere 8 Kugeln ab."}},
	{"Pixel-Info", []string{
		"Halte STRG und fahre mit der Maus über einen Pixel:",
		"ein Fenster zeigt, was er ist und was er kann."}},
	{"Kugeln wechseln", []string{
		"Du hast zwei neue Kugeln bekommen (Leiste unten).",
		"Wechsle mit 1, 2, 3 (oder Q/E) und schieße mit einer neuen Kugel."}},
	{"Kombo", []string{
		"Viel Zerstörung in kurzer Zeit erhöht die KOMBO (oben links). Punkte = Pixelwert x Kombo.",
		"Erreiche x1,25! Tipp: Die Bombenkugel zerstört viel auf einmal."}},
	{"Runen", []string{
		"Grüne Runen verbessern eine deiner Kugeln um eine Stufe.",
		"Zerstöre die markierte Rune!"}},
	{"Splitter", []string{
		"Pinke Splitter sind die Währung für den Händler.",
		"Sammle die markierten Splitter ein."}},
	{"Truhe", []string{
		"Truhen enthalten Splitter. Zerstöre das goldene Schloss",
		"in der Mitte der markierten Truhe."}},
	{"Inventar", []string{
		"Du hast ein Artefakt erhalten! Drücke I (oder Tab), um dein Inventar",
		"zu sehen - dort kannst du auch verkaufen. Danach wieder schließen."}},
	{"Fäulnis", []string{
		"Lila Fäulnis breitet sich aus. Berührt sie dich, kostet das ein Herz.",
		"Zerstöre das pinke Nest, aus dem sie wächst!"}},
	{"Bosskampf", []string{
		"Ein Boss! Blinkende Kreise markieren Einschläge: weich mit WASD",
		"rechtzeitig aus. Besiege den kleinen Schleimkönig!"}},
	{"Geschafft!", []string{
		"Im Run wählst du Türen mit Zielen und Belohnungen, alle 5 Stufen kommt",
		"ein Boss, Händler verkaufen Kugeln und Artefakte. Mit Seelen verbesserst",
		"du dich dauerhaft in der Seelenschmiede. Esc: Pause-Menü mit allen Büchern."}},
}

const (
	TS_WELCOME = iota
	TS_MOVE
	TS_SLING
	TS_LEFT
	TS_CTRL
	TS_SWITCH
	TS_COMBO
	TS_RUNE
	TS_SHARD
	TS_CHEST
	TS_INV
	TS_CORRUPT
	TS_BOSS
	TS_DONE
)

type Tutorial struct {
	step       int
	t          float64 // time in the current step
	doneT      float64 // > 0: step solved, short pause before the next one
	slung      bool
	invOpened  bool
	ctrlT      float64
	shots0     int
	splinters0 int
	chests0    int
	lx0, ly0   float64
	tx, ty     float64 // marked target (world), tx < 0 = none
	runeX      int
	runeY      int
}

func (g *Game) startTutorial() {
	g.noRunSave = true                                 // keep a stored run untouched
	g.daily, g.weekly, g.endless = false, false, false // never inherit a challenge
	g.newRun()
	g.noRunSave = false
	// the tutorial always starts with just the basic ball and no artifacts
	g.loadout = g.loadout[:1]
	g.sel = 0
	g.arts = nil
	g.recalc()
	g.hearts = g.maxHearts
	g.tut = &Tutorial{tx: -1}
	g.door = Door{obj: OBJ_TUTORIAL, biome: 0, reward: R_SHARDS, reward2: -1}
	g.floor = 1
	g.loadLevel()
	g.banner = 0
	g.st = ST_PLAY
	g.tutEnter(TS_WELCOME)
	playSound(sndUnlock)
}

func genTutorial() *World {
	w := genWorld(0, 1, 96, 64, -1, false)
	// a roomy practice chamber in the middle of the map
	w.sx, w.sy = 48, 22
	for dy := -9; dy <= 9; dy++ {
		for dx := -13; dx <= 13; dx++ {
			if float64(dx*dx)/169+float64(dy*dy)/81 <= 1 {
				w.set(w.sx+dx, w.sy+dy, EMPTY)
			}
		}
	}
	// no exit portal or golden pixel in the tutorial
	w.ex, w.ey, w.gx, w.gy = -100, -100, -100, -100
	return w
}

func (g *Game) tutEnter(step int) {
	t := g.tut
	t.step, t.t, t.doneT = step, 0, 0
	t.tx = -1
	t.shots0, t.splinters0, t.chests0 = g.shots, g.splitters, g.chests
	t.lx0, t.ly0 = g.lx, g.ly
	w := g.w
	switch step {
	case TS_SWITCH:
		for _, b := range []int{B_BOMB, B_FIRE} {
			if v := plainBall(b); v != nil {
				g.addBall(v, false)
			}
		}
	case TS_RUNE:
		x, y := g.tutSpot(14, 0)
		t.runeX, t.runeY = x, y
		for dy := 0; dy < 3; dy++ {
			for dx := 0; dx < 3; dx++ {
				w.set(x+dx, y+dy, UPGRADE)
			}
		}
		g.tutReveal(x+1, y+1)
		t.tx, t.ty = float64(x)+1.5, float64(y)+1.5
	case TS_SHARD:
		x, y := g.tutSpot(14, math.Pi)
		for dy := 0; dy < 2; dy++ {
			for dx := 0; dx < 3; dx++ {
				w.set(x+dx, y+dy, SHARD)
			}
		}
		g.tutReveal(x+1, y)
		t.tx, t.ty = float64(x)+1.5, float64(y)+1
	case TS_CHEST:
		x, y := g.tutSpot(16, math.Pi/2)
		x -= 4
		for dy := 0; dy < 7; dy++ {
			for dx := 0; dx < 9; dx++ {
				m := uint8(CHEST)
				if dx >= 3 && dx <= 5 && dy >= 2 && dy <= 4 {
					m = CHESTCORE
				}
				if dy == 1 && dx > 0 && dx < 8 {
					m = BONE
				}
				w.set(x+dx, y+dy, m)
			}
		}
		g.tutReveal(x+4, y+3)
		t.tx, t.ty = float64(x)+4.5, float64(y)+3.5
	case TS_INV:
		owned := map[int]bool{quiverArt.id: true}
		if a := randomArtOf(RAR_UNCOMMON, owned); a != nil {
			g.gainArtifact(a)
		}
		t.invOpened = false
	case TS_CORRUPT:
		x, y := g.tutSpot(18, -math.Pi/2+0.6)
		for dy := -3; dy <= 4; dy++ {
			for dx := -3; dx <= 4; dx++ {
				if math.Hypot(float64(dx)-0.5, float64(dy)-0.5) < 3.6 {
					g.corrupt(w.idx(clampi(x+dx, 1, w.W-2), clampi(y+dy, 1, w.H-2)))
				}
			}
		}
		for dy := 0; dy < 2; dy++ {
			for dx := 0; dx < 2; dx++ {
				w.set(x+dx, y+dy, NEST)
			}
		}
		g.nestsLeft = 1
		g.corrOn = true
		g.corrStart = g.time
		g.tutReveal(x, y)
		t.tx, t.ty = float64(x)+1, float64(y)+1
	case TS_BOSS:
		// clean up the corruption and open an arena around the launcher
		for i, m := range w.mat {
			if m == CORRUPT {
				w.mat[i] = EMPTY
				g.paint(i)
			}
		}
		g.corrOn, g.corrStart = false, 1e9
		cx, cy := g.lx, g.ly-4
		for yy := -14; yy <= 14; yy++ {
			for xx := -20; xx <= 20; xx++ {
				if float64(xx*xx)/400+float64(yy*yy)/196 <= 1 {
					x, y := int(cx)+xx, int(cy)+yy
					if w.in(x, y) && x > 0 && y > 0 && x < w.W-1 && y < w.H-1 {
						i := w.idx(x, y)
						if w.mat[i] != BEDROCK {
							w.mat[i] = EMPTY
						}
						w.rev[i] = 1
						g.paint(i)
					}
				}
			}
		}
		w.gx, w.gy = int(cx), int(cy)-6
		g.bossKind = tutorialBoss()
		g.spawnBoss()
		b := g.boss
		b.hp, b.max = 450, 450
		b.abil = []int{AB_SLAM, AB_METEOR}
		b.timeLeft = 600
		w.gx, w.gy = -100, -100
	case TS_DONE:
		playSound(sndClear)
		g.spark(g.lx, g.ly, cYellow, 40)
	}
}

func tutorialBoss() int {
	for i, d := range bossDefs {
		if d.name == "Schleimkönig Grollo" {
			return i
		}
	}
	return 0
}

func plainBall(base int) *BallVar {
	for _, v := range ballCatalog {
		if v.base == base && len(v.traits) == 0 {
			return v
		}
	}
	return nil
}

// tutSpot: a solid spot at distance d from the launcher (into the rock)
func (g *Game) tutSpot(d, ang float64) (int, int) {
	w := g.w
	for k := 0; k < 24; k++ {
		a := ang + float64(k)*0.26*float64(1-2*(k%2))
		x := int(g.lx + math.Cos(a)*d)
		y := int(g.ly + math.Sin(a)*d*0.8)
		if x > 3 && y > 3 && x < w.W-12 && y < w.H-10 && w.mat[w.idx(x, y)] != EMPTY {
			return x, y
		}
	}
	return clampi(int(g.lx)+int(d), 4, w.W-12), clampi(int(g.ly)+4, 4, w.H-10)
}

func (g *Game) tutReveal(x, y int) {
	w := g.w
	for dy := -5; dy <= 5; dy++ {
		for dx := -5; dx <= 5; dx++ {
			if w.in(x+dx, y+dy) {
				i := w.idx(x+dx, y+dy)
				w.rev[i] = 1
				g.paint(i)
			}
		}
	}
}

// tutUpdate runs every frame of the tutorial and checks the current step
func (g *Game) tutUpdate(dt float64) {
	t := g.tut
	if t == nil {
		return
	}
	t.t += dt
	g.hearts = g.maxHearts // no penalty while learning
	if t.doneT > 0 {
		t.doneT -= dt
		if t.doneT <= 0 && t.step < TS_DONE {
			g.tutEnter(t.step + 1)
		}
		return
	}
	if t.t < 0.8 {
		return
	}
	solved := false
	w := g.w
	switch t.step {
	case TS_WELCOME:
		solved = t.t > 6 || in.press[0x0D]
	case TS_SLING:
		solved = t.slung
	case TS_MOVE:
		solved = math.Hypot(g.lx-t.lx0, g.ly-t.ly0) > 6
	case TS_LEFT:
		solved = g.shots-t.shots0 >= 8
	case TS_COMBO:
		solved = g.mult >= 1.25
	case TS_CTRL:
		if in.keys[0x11] {
			wx, wy := g.screenToWorld(in.mx, in.my)
			if ix, iy := int(wx), int(wy); w.in(ix, iy) && w.rev[w.idx(ix, iy)] != 0 && w.mat[w.idx(ix, iy)] != EMPTY {
				t.ctrlT += dt
			}
		}
		solved = t.ctrlT > 0.8
	case TS_SWITCH:
		if g.sel == 0 {
			t.shots0 = g.shots
		}
		solved = g.sel != 0 && g.shots > t.shots0
	case TS_RUNE:
		solved = true
		for dy := 0; dy < 3; dy++ {
			for dx := 0; dx < 3; dx++ {
				if w.in(t.runeX+dx, t.runeY+dy) && w.mat[w.idx(t.runeX+dx, t.runeY+dy)] == UPGRADE {
					solved = false
				}
			}
		}
	case TS_SHARD:
		solved = g.splitters-t.splinters0 >= 4
	case TS_CHEST:
		solved = g.chests > t.chests0
	case TS_INV:
		solved = t.invOpened
	case TS_CORRUPT:
		solved = g.nestsLeft <= 0
	case TS_BOSS:
		solved = g.boss == nil || g.boss.dead
	case TS_DONE:
		if in.press[0x0D] {
			g.endTutorial(true)
		}
		return
	}
	if solved {
		t.doneT = 1.3
		t.tx = -1
		playSound(sndUnlock)
		g.spark(g.lx, g.ly, cGreen, 16)
	}
}

func (g *Game) endTutorial(finished bool) {
	if finished {
		g.meta.TutDone = true
		g.saveMeta()
	}
	g.tut = nil
	g.boss = nil
	g.w = nil
	g.balls, g.projs, g.hazards = nil, nil, nil
	g.st = ST_TITLE
}

func (g *Game) inTutorial() bool { return g.tut != nil && g.door.obj == OBJ_TUTORIAL }

// drawTutorial: instruction panel, progress and a marker for the current target
func (g *Game) drawTutorial() {
	t := g.tut
	if t == nil {
		return
	}
	st := tutSteps[t.step]
	// target marker with bouncing arrow (or an arrow at the screen edge)
	if t.tx >= 0 && t.doneT <= 0 {
		sx, sy := g.w2s(t.tx, t.ty)
		bob := math.Sin(g.ttime*6) * 3
		if sx > 10 && sy > 60 && sx < float64(fbW-10) && sy < float64(fbH-70) {
			g.ringLine(sx, sy, 10+math.Sin(g.ttime*5)*2, cYellow, 1)
			ax, ay := int(sx), int(sy-22+bob)
			for k := 0; k < 6; k++ {
				fillRect(ax-k-1, ay+k-1, 2*k+3, 1, cBlack)
				fillRect(ax-k, ay+k, 2*k+1, 1, cYellow)
			}
			fillRect(ax-2, ay-8, 5, 8, cBlack)
			fillRect(ax-1, ay-7, 3, 7, cYellow)
		} else {
			cx, cy := float64(fbW)/2, float64(fbH)/2
			a := math.Atan2(sy-cy, sx-cx)
			ex := clampf(cx+math.Cos(a)*float64(fbW), 20, float64(fbW-20))
			ey := clampf(cy+math.Sin(a)*float64(fbH), 70, float64(fbH-80))
			for k := 0; k < 8; k++ {
				px, py := ex-math.Cos(a)*float64(k), ey-math.Sin(a)*float64(k)
				fillRect(int(px)-k/2-1, int(py)-k/2-1, k+3, k+3, cBlack)
				fillRect(int(px)-k/2, int(py)-k/2, k+1, k+1, cYellow)
			}
			drawTextC(int(ex), int(ey)+10, "Ziel", cYellow, 1)
		}
	}
	// panel
	pw := 0
	for _, l := range st.lines {
		pw = maxi(pw, textW(l, 1))
	}
	pw = maxi(pw, textW(st.title, 2)) + 28
	ph := 34 + len(st.lines)*10
	if t.step == TS_WELCOME || t.step == TS_DONE {
		ph += 20
	}
	px, py := fbW/2-pw/2, 54
	if g.boss != nil && !g.boss.dead {
		py = 100
	}
	col := uint32(cYellow)
	if t.doneT > 0 {
		col = cGreen
	}
	boxT(px, py, pw, ph, fmt.Sprintf("TUTORIAL  %d/%d", t.step+1, len(tutSteps)), col)
	title := st.title
	if t.doneT > 0 {
		title = "Erledigt!"
	}
	drawTextC(fbW/2, py+10, title, col, 2)
	for i, l := range st.lines {
		drawTextC(fbW/2, py+28+i*10, l, cWhite, 1)
	}
	// step dots
	dw := len(tutSteps) * 7
	for k := range tutSteps {
		c := uint32(0x3a3a3a)
		if k < t.step || (k == t.step && t.doneT > 0) {
			c = cGreen
		} else if k == t.step {
			c = cYellow
		}
		fillRect(fbW/2-dw/2+k*7, py+ph-6, 5, 3, c)
	}
	switch t.step {
	case TS_WELCOME:
		if t.doneT <= 0 && smallBtn(fbW/2-30, py+ph-22, 60, "WEITER", cYellow, true) {
			t.doneT = 0.4
		}
	case TS_DONE:
		if smallBtn(fbW/2-50, py+ph-22, 100, "ZUM TITEL", cYellow, true) {
			g.endTutorial(true)
		}
	case TS_COMBO:
		drawTextC(fbW/2, py+ph+4, fmt.Sprintf("Kombo jetzt: x%.2f / x1,25", g.mult), cGrey3, 1)
	case TS_LEFT:
		drawTextC(fbW/2, py+ph+4, fmt.Sprintf("%d / 8", minI(8, g.shots-t.shots0)), cGrey3, 1)
	}
	if t.step != TS_DONE {
		drawText(8, fbH-12, "Esc: Tutorial verlassen", 0x8a8a8a, 1)
	}
}
