package main

import (
	"fmt"
	"math"
)

// ---------------- settings (saved in the save file) ----------------
const (
	ACT_UP = iota
	ACT_DOWN
	ACT_LEFT
	ACT_RIGHT
	ACT_SLOT1
	ACT_SLOT2
	ACT_SLOT3
	ACT_PREV
	ACT_NEXT
	ACT_INV
	ACT_PAUSE
	ACT_CENTER
	ACT_INFO
	ACT_MUTE
	ACT_DASH
	NACT
)

var actNames = [NACT]string{"Hoch", "Runter", "Links", "Rechts", "Kugel 1", "Kugel 2", "Kugel 3",
	"Vorherige Kugel", "Nächste Kugel", "Inventar", "Pause-Menü", "Kamera zur Figur", "Pixel-Info (halten)", "Ton stumm", "Ausweich-Dash"}

var defaultKeys = [NACT]int{'W', 'S', 'A', 'D', '1', '2', '3', 'Q', 'E', 'I', 0x1B, 'F', 0x11, 'M', 0x20}

type Settings struct {
	Master     int       `json:"master"`
	Music      int       `json:"music"`
	Sfx        int       `json:"sfx"`
	LevelSong  bool      `json:"levelSong"`
	MusV       int       `json:"musicVersion"`
	Pack       int       `json:"pack"`
	Shake      bool      `json:"shake"`
	Particles  int       `json:"particles"`
	Scanlines  bool      `json:"scanlines"`
	Fullscreen bool      `json:"fullscreen"`
	Zoom       int       `json:"zoom"`
	SwapMouse  bool      `json:"swapMouse"`
	Hints      bool      `json:"hints"`
	Keys       [NACT]int `json:"keys"`
	Valid      bool      `json:"valid"`
	Muted      bool      `json:"muted"`
	MusicOff   bool      `json:"musicOff"`
}

func defaultSettings() *Settings {
	return &Settings{Master: 80, Music: 70, Sfx: 80, LevelSong: false, MusV: 1, Shake: true, Particles: 1, Zoom: 8, Hints: true, Keys: defaultKeys, Valid: true}
}

func (g *Game) held(a int) bool    { return in.keys[g.set.Keys[a]&0xff] }
func (g *Game) pressed(a int) bool { return in.press[g.set.Keys[a]&0xff] }

// mouse with optional button swap
func (g *Game) mouseL() (held, press bool) {
	if g.set.SwapMouse {
		return in.r, in.rPress
	}
	return in.l, in.lPress
}
func (g *Game) mouseR() (held, press bool) {
	if g.set.SwapMouse {
		return in.l, in.lPress
	}
	return in.r, in.rPress
}

func partMul(g *Game) float64 { return []float64{0.35, 1, 1.7}[clampi(g.set.Particles, 0, 2)] }

func vkName(vk int) string {
	switch {
	case vk >= 'A' && vk <= 'Z', vk >= '0' && vk <= '9':
		return string(rune(vk))
	case vk >= 0x70 && vk <= 0x7B:
		return fmt.Sprintf("F%d", vk-0x6F)
	case vk >= 0x60 && vk <= 0x69:
		return fmt.Sprintf("Num %d", vk-0x60)
	}
	names := map[int]string{0x1B: "Esc", 0x20: "Leertaste", 0x09: "Tab", 0x0D: "Enter", 0x08: "Rücktaste", 0x10: "Shift", 0x11: "Strg",
		0x12: "Alt", 0x14: "Feststell", 0x25: "Pfeil links", 0x26: "Pfeil hoch", 0x27: "Pfeil rechts", 0x28: "Pfeil runter",
		0x2D: "Einfg", 0x2E: "Entf", 0x24: "Pos1", 0x23: "Ende", 0x21: "Bild hoch", 0x22: "Bild runter",
		0xBA: "Ü", 0xBB: "+", 0xBC: ",", 0xBD: "-", 0xBE: ".", 0xBF: "#", 0xC0: "Ö", 0xDB: "ß", 0xDC: "^", 0xDD: "´", 0xDE: "Ä", 0xE2: "<"}
	if n, ok := names[vk]; ok {
		return n
	}
	return fmt.Sprintf("Taste %d", vk)
}

// ---------------- texture packs (applied to the world's cell colours) ----------------
var packNames = []string{"Klassik", "Gameboy", "Monochrom", "Pastell", "Neon", "Sepia", "Glatt", "Mitternacht"}

func lum(c uint32) float64 {
	return (0.299*float64(cr(c)) + 0.587*float64(cg(c)) + 0.114*float64(cb(c))) / 255
}

func packColor(c uint32, pack int, empty bool) uint32 {
	switch pack {
	case 1: // Gameboy: 4 greens
		gb := []uint32{0x0f380f, 0x306230, 0x8bac0f, 0x9bbc0f}
		l := lum(c)
		if empty {
			return gb[0]
		}
		return gb[clampi(int(l*4.2), 0, 3)]
	case 2: // monochrome
		v := int(math.Round(lum(c)*6)) * 255 / 6
		return rgb(v, v, v)
	case 3: // pastel
		return mix(c, 0xf4e6f0, 0.38)
	case 4: // neon
		if empty {
			return mix(c, 0x05030a, 0.8)
		}
		r, gg, b := float64(cr(c)), float64(cg(c)), float64(cb(c))
		m := (r + gg + b) / 3
		k := 1.8
		return rgb(int(m+(r-m)*k+20), int(m+(gg-m)*k+20), int(m+(b-m)*k+20))
	case 5: // sepia
		l := lum(c)
		return rgb(int(l*255+30), int(l*215+15), int(l*160))
	case 7: // midnight: cold, dark
		return rgb(int(float64(cr(c))*0.55), int(float64(cg(c))*0.65), int(float64(cb(c))*0.9+18))
	}
	return c
}

func (g *Game) repaintAll() {
	if g.w == nil {
		return
	}
	for i := range g.w.col {
		g.paint(i)
	}
}

// ---------------- settings screen ----------------
func (g *Game) openSettings(ret State) {
	g.setRet, g.setTab, g.bindWait = ret, 0, -1
	g.st = ST_SETTINGS
}

func (g *Game) slider(x, y, w int, v *int) bool {
	segBar(x, y+2, w, 5, float64(*v)/100, cYellow, 0)
	drawText(x+w+8, y+1, fmt.Sprintf("%d%%", *v), cWhite, 1)
	if in.l && inRect(in.mx, in.my, x-4, y-3, w+8, 15) {
		nv := clampi(int(math.Round(float64(in.mx-x)/float64(w)*100/5))*5, 0, 100)
		if nv != *v {
			*v = nv
			return true
		}
	}
	return false
}

func (g *Game) toggle(x, y int, v *bool) bool {
	t := "AUS"
	c := uint32(cGrey2)
	if *v {
		t, c = "AN", cGreen
	}
	if smallBtn(x, y, 50, t, c, true) {
		*v = !*v
		playSound(sndSelect)
		return true
	}
	return false
}

func (g *Game) chooser(x, y, w int, v *int, opts []string) bool {
	ch := false
	if smallBtn(x, y, 14, "<", cWhite, true) {
		*v = (*v - 1 + len(opts)) % len(opts)
		ch = true
	}
	drawTextC(x+w/2, y+2, opts[*v], cYellow, 1)
	if smallBtn(x+w-14, y, 14, ">", cWhite, true) {
		*v = (*v + 1) % len(opts)
		ch = true
	}
	if ch {
		playSound(sndSelect)
	}
	return ch
}

func (g *Game) renderSettings() {
	if g.w != nil && g.setRet != ST_TITLE {
		g.renderPlay()
		blendRect(0, 0, fbW, fbH, cBlack, 0.88)
	} else {
		g.crtBackdrop()
		blendRect(0, 0, fbW, fbH, cBlack, 0.55)
	}
	s := g.set
	bx, by, bw, bh := 20, 12, fbW-40, fbH-24
	boxT(bx, by, bw, bh, "EINSTELLUNGEN", cYellow)
	tabs := []string{"AUDIO", "GRAFIK", "STEUERUNG"}
	tw := 110
	for k, t := range tabs {
		x := bx + 14 + k*(tw+6)
		hov := inRect(in.mx, in.my, x, by+12, tw, 15)
		c := uint32(cGrey2)
		if k == g.setTab {
			c = cYellow
		} else if hov {
			c = cWhite
		}
		rectLine(x, by+12, tw, 15, c)
		drawTextC(x+tw/2, by+16, t, c, 1)
		if hov && in.lPress && g.bindWait < 0 {
			g.setTab = k
			playSound(sndSelect)
		}
	}
	changed := false
	escUsed := false
	lx := bx + 24
	cx := bx + bw/2 - 10
	y := by + 42
	row := func(label string) int {
		drawText(lx, y+2, label, cWhite, 1)
		yy := y
		y += 22
		return yy
	}
	switch g.setTab {
	case 0:
		changed = g.slider(cx, row("Gesamtlautstärke"), 180, &s.Master) || changed
		changed = g.slider(cx, row("Musik"), 180, &s.Music) || changed
		changed = g.slider(cx, row("Sound-Effekte"), 180, &s.Sfx) || changed
		ly := row("Musik in den Leveln")
		lv := 0
		if !s.LevelSong {
			lv = 1
		}
		if g.chooser(cx, ly, 180, &lv, []string{"Song", "Biom-Musik"}) {
			s.LevelSong = lv == 0
			changed = true
		}
		yy := row("Sounds an")
		on := !muted
		if g.toggle(cx, yy, &on) {
			muted = !on
			s.Muted = muted
			changed = true
		}
		yy = row("Musik an")
		mon := !musicOff
		if g.toggle(cx, yy, &mon) {
			musicOff = !mon
			s.MusicOff = musicOff
			changed = true
		}
		if len(customMusic) > 0 {
			drawText(lx, y+4, fmt.Sprintf("%d eigene WAV-Datei(en) im Ordner 'musik' gefunden - sie ersetzen die Level-Musik.", len(customMusic)), cGrey3, 1)
		} else {
			drawText(lx, y+4, "Eigene Musik: WAV-Dateien in den Ordner 'musik' neben der exe legen.", cGrey2, 1)
		}
	case 1:
		py := row("Texturpaket")
		if g.chooser(cx, py, 180, &s.Pack, packNames) {
			g.repaintAll()
			changed = true
		}
		// preview strip of the pack
		for k, m := range []uint8{DIRT, MOSS, STONE, HARD, ORE, CRYSTAL, MAGMA, CORRUPT, SHARD} {
			c := packColor(matTex[m][1], s.Pack, false)
			fillRect(cx+200+k*10, py, 9, 9, c)
			rectLine(cx+199+k*10, py-1, 11, 11, cBlack)
		}
		yy := row("Vollbild")
		fs := s.Fullscreen
		if g.toggle(cx, yy, &fs) {
			s.Fullscreen = fs
			toggleFullscreen()
			changed = true
		}
		changed = g.toggle(cx, row("Bildschirm wackeln"), &s.Shake) || changed
		changed = g.chooser(cx, row("Partikel"), 180, &s.Particles, []string{"Wenig", "Normal", "Viel"}) || changed
		changed = g.toggle(cx, row("CRT-Scanlines im Spiel"), &s.Scanlines) || changed
		zy := row("Standard-Zoom")
		zi := clampi((s.Zoom-2)/2, 0, 6)
		if g.chooser(cx, zy, 180, &zi, []string{"Extrem weit", "Sehr weit", "Weit", "Normal", "Nah", "Näher", "Sehr nah"}) {
			s.Zoom = 2 + zi*2
			g.zoom = float64(s.Zoom)
			changed = true
		}
		changed = g.toggle(cx, row("Tipps beim Levelstart"), &s.Hints) || changed
	case 2:
		col := 0
		for a := 0; a < NACT; a++ {
			x := lx + col*((bw-48)/2)
			yy := by + 42 + (a/2)*19
			col = (a + 1) % 2
			_ = col
			x = lx + (a%2)*((bw-48)/2)
			drawText(x, yy+2, actNames[a], cWhite, 1)
			label := vkName(s.Keys[a])
			c := uint32(cYellow)
			if g.bindWait == a {
				label, c = "Taste drücken...", cOrange
				if int(blinkT*4)%2 == 0 {
					c = cWhite
				}
			}
			if smallBtn(x+130, yy, 120, label, c, g.bindWait < 0 || g.bindWait == a) && g.bindWait < 0 {
				g.bindWait = a
				g.bindSkip = true
			}
		}
		yy := by + 42 + ((NACT+1)/2)*19 + 6
		drawText(lx, yy+2, "Maustasten tauschen", cWhite, 1)
		changed = g.toggle(lx+130, yy, &s.SwapMouse) || changed
		if smallBtn(lx+(bw-48)/2+130, yy, 120, "Standard", cWhite, g.bindWait < 0) {
			s.Keys = defaultKeys
			s.SwapMouse = false
			changed = true
		}
		drawText(lx, yy+22, "Maus: Rechts ziehen = zielen, Loslassen = Schuss, Links = Schuss zum Zeiger.", cGrey2, 1)
		drawText(lx, yy+33, "Pfeiltasten bewegen die Kamera immer, Tab öffnet immer das Inventar.", cGrey2, 1)
		// waiting for a key
		if g.bindWait >= 0 {
			if g.bindSkip {
				g.bindSkip = false
			} else {
				for k := 1; k < 256; k++ {
					if in.press[k] && k != 0x01 && k != 0x02 {
						if k == 0x1B {
							escUsed = true
						}
						if k == 0x1B && g.bindWait != ACT_PAUSE {
							g.bindWait = -1 // cancel
							break
						}
						// swap if the key is used elsewhere
						for b := 0; b < NACT; b++ {
							if s.Keys[b] == k {
								s.Keys[b] = s.Keys[g.bindWait]
							}
						}
						s.Keys[g.bindWait] = k
						g.bindWait = -1
						changed = true
						playSound(sndSelect)
						break
					}
				}
			}
		}
	}
	if changed {
		g.dirtySet = true
	}
	// delete the save game - only after confirming twice
	if g.delStep == 0 {
		if btn(button{bx + 16, by + bh - 26, 150, 17, "SPIELSTAND LÖSCHEN"}, false) {
			g.delStep = 1
			playSound(sndSelect)
		}
	}
	if g.delStep > 0 {
		blendRect(0, 0, fbW, fbH, cBlack, 0.75)
		mw, mh := 330, 92
		mx, my := fbW/2-mw/2, fbH/2-mh/2
		title, l1, l2, yes := "SPIELSTAND LÖSCHEN?", "Seelen, Seelenschmiede, Sammlung, Bestiarium", "und Rekorde werden gelöscht.", "JA, LÖSCHEN"
		if g.delStep == 2 {
			title, l1, l2, yes = "LETZTE WARNUNG", "Das kann nicht rückgängig gemacht werden.", "Wirklich alles endgültig löschen?", "ENDGÜLTIG LÖSCHEN"
		}
		boxT(mx, my, mw, mh, title, cRedL)
		drawTextC(fbW/2, my+18, l1, cWhite, 1)
		drawTextC(fbW/2, my+30, l2, cWhite, 1)
		if btn(button{mx + 20, my + mh - 30, 140, 17, yes}, false) {
			if g.delStep == 1 {
				g.delStep = 2
				playSound(sndHurt)
			} else {
				g.deleteSave()
			}
			return
		}
		if btn(button{mx + mw - 140, my + mh - 30, 120, 17, "ABBRECHEN"}, true) || in.press[0x1B] {
			g.delStep = 0
		}
		return
	}
	if btn(button{bx + bw - 120, by + bh - 26, 104, 17, "ZURÜCK"}, true) || (in.press[0x1B] && g.bindWait < 0 && !escUsed) {
		g.saveMeta()
		g.dirtySet = false
		g.st = g.setRet
	}
}

// deleteSave wipes all progress (settings are kept) and returns to the title
func (g *Game) deleteSave() {
	set := g.meta.Set
	g.meta = Meta{Up: map[string]int{}, Set: set}
	g.set = set
	g.saveMeta()
	deleteRun(g) // a stored run must not survive the wipe
	g.initFound()
	g.delStep = 0
	g.tut = nil
	g.w, g.boss = nil, nil
	g.balls, g.projs, g.hazards = nil, nil, nil
	g.st = ST_TITLE
	g.toast("Spielstand gelöscht", cRedL)
	playSound(sndBoom)
}

// toggleMute (M): everything off, or everything back on; remembered
func (g *Game) toggleMute() {
	off := !(muted && musicOff)
	muted, musicOff = off, off
	g.set.Muted, g.set.MusicOff = off, off
	g.saveMeta()
	if off {
		g.toast("Ton aus (M)", cGrey3)
	} else {
		g.toast("Ton an (M)", cGrey3)
	}
}
