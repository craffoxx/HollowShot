package main

import (
	"fmt"
	"math"
	"math/rand"
	"time"
)

// Monthly skin sets (v1.26). The parts can only be won in the slot machine
// on the title screen. Tokens drop after every 5th level with 50% chance.
//
// A new month: add a SkinSet with the month key "YYYY-MM" at the end of
// skinSets. The machine always offers the newest set whose month has begun.

const (
	SK_HAT = iota
	SK_TOP
	SK_PANTS
	SK_BOOTS
	SK_SLING
	SK_PACK
	NSK
	SK_SOULS = NSK // slot prize: 100 souls
)

var skSlotNames = [NSK]string{"Hut", "Oberteil", "Hose", "Stiefel", "Schleuder", "Rücken"}

type SkinSet struct {
	id    int    // stable id (saved in profiles), never reuse
	month string // "YYYY-MM": offered from this month on until the next set
	name  string
	col   uint32
	parts [NSK]string // part names
	hat   func(a avatar, t float64)
	top   func(a avatar, t float64)
	pants uint32
	boots uint32
	legs  func(a avatar, t float64) // extra details on legs/boots
	pack  func(a avatar, flying bool, t float64)
	sling [2]uint32 // fork colour, tip colour
	topC  uint32    // sleeve colour
}

var skinSets = []SkinSet{
	{
		id: 1, month: "2026-12", name: "Frostkönig", col: 0x9fe4ff,
		parts: [NSK]string{"Eiskrone", "Königsmantel", "Frosthose", "Pelzstiefel", "Eisschleuder", "Kristallflügel"},
		hat: func(a avatar, t float64) {
			ice, iceL, gem := uint32(0x9fd8ee), uint32(0xe4f8ff), uint32(0x3a7ad8)
			a.row(1, 3, 7, ice)
			a.set(3, 0, iceL)
			a.set(5, 0, iceL)
			a.set(7, 0, iceL)
			a.set(5, -1, iceL)
			a.set(5, 1, gem)
			// facets on the crown, sparkling gem
			for fx := 6; fx <= 15; fx += 2 {
				a.fine(fx, 2, cWhite)
				a.fine(fx+1, 3, 0x7ab8d8)
			}
			a.fine(6, 0, cWhite)
			a.fine(10, 0, cWhite)
			a.fine(14, 0, cWhite)
			a.fine(10, -2, cWhite)
			a.fine(11, 2, 0x8ac0ff)
			if int(t*3)%4 == 0 {
				a.fine(10, 3, cWhite) // glint
			}
		},
		top: func(a avatar, t float64) {
			blue, blueD, fur := uint32(0x3a62a8), uint32(0x2a4880), uint32(0xeef4ff)
			for y := 7; y <= 10; y++ {
				a.row(y, 3, 7, blue)
			}
			a.row(10, 3, 7, blueD)
			a.row(7, 3, 7, fur) // fur collar
			for y := 8; y <= 10; y++ {
				a.set(5, y, fur)
			}
			a.set(4, 9, 0xe8c040)
			// fur texture, snowflake emblem, embroidery
			for fx := 6; fx <= 15; fx++ {
				if fx%2 == 0 {
					a.fine(fx, 15, 0xc8d8ea)
				}
			}
			a.fine(13, 16, cWhite)
			a.fine(12, 17, cWhite)
			a.fine(14, 17, cWhite)
			a.fine(13, 17, 0x9fe4ff)
			a.fine(13, 18, cWhite)
			a.fine(7, 17, 0x5a82c8)
			a.fine(7, 19, 0x5a82c8)
			a.fine(8, 18, 0xe8c040)
			a.fine(9, 18, 0xe8c040)
			for fx := 6; fx <= 15; fx += 3 {
				a.fine(fx, 21, 0x9fc0e8)
			}
		},
		pants: 0x2a3a62, boots: 0xe4eef8,
		legs: func(a avatar, t float64) {
			for x := 0; x <= 10; x++ {
				if a.cellIs(x, 12, 0x2a3a62) {
					a.fine(2*x+1, 24, 0x4a5a8a) // snowflake stitch on the trousers
				}
				if c, ok := a[[2]int{x, 13}]; ok && c == 0xe4eef8 {
					a.fine(2*x, 25, cWhite)
					a.fine(2*x+1, 26, 0xc8d8ea)
					a.set(x, 12, 0xc8d8ea) // fur cuff
					break
				}
			}
		},
		pack: func(a avatar, flying bool, t float64) {
			c1, c2 := uint32(0x9fd8ee), uint32(0xe4f8ff)
			beat := 0
			if flying {
				beat = int(math.Round(math.Sin(t * 10)))
			}
			for i, col := range [][3]int{{2, 5, 6}, {1, 4 - beat, 6}, {0, 3 - beat, 5}, {-1, 4 - 2*beat, 3}} {
				for y := col[1]; y < col[1]+col[2]; y++ {
					c := c1
					if y == col[1] || i == 3 {
						c = c2
					}
					a.set(col[0], y, c)
				}
			}
			if int(t*4)%3 == 0 {
				a.set(0, 4-beat, cWhite)
			}
			// facet lines in the crystals
			for _, c := range [][2]int{{2, 6}, {1, 5 - beat}, {0, 4 - beat}, {2, 8}, {1, 7 - beat}} {
				a.fine(2*c[0], 2*c[1], cWhite)
				a.fine(2*c[0]+1, 2*c[1]+1, 0x6aa8d0)
			}
		},
		sling: [2]uint32{0x9fd8ee, 0xe4f8ff}, topC: 0x3a62a8,
	},
	{
		id: 2, month: "2027-01", name: "Glutschmied", col: 0xff7a2a,
		parts: [NSK]string{"Hörnerhelm", "Obsidianpanzer", "Rußhose", "Magmastiefel", "Glutschleuder", "Schmiedeofen"},
		hat: func(a avatar, t float64) {
			iron, ironL, ember := uint32(0x3a3438), uint32(0x5a5458), uint32(0xff7a2a)
			a.row(0, 3, 7, iron)
			a.row(1, 2, 8, ironL)
			a.set(2, 0, ember)
			a.set(1, -1, ember)
			a.set(8, 0, ember)
			a.set(9, -1, ember)
			a.set(5, 0, emberGlow(t))
			// rivets, glowing horn tips, visor rim
			for _, fx := range []int{7, 11, 15} {
				a.fine(fx, 1, 0x8a8488)
			}
			a.fine(2, -2, 0xffd060)
			a.fine(19, -2, 0xffd060)
			for fx := 4; fx <= 17; fx++ {
				a.fine(fx, 3, 0x2a2428)
			}
		},
		top: func(a avatar, t float64) {
			obs, obsL := uint32(0x2a2428), uint32(0x4a4048)
			for y := 7; y <= 10; y++ {
				a.row(y, 3, 7, obs)
			}
			a.row(7, 4, 6, obsL)
			a.set(4, 8, emberGlow(t))
			a.set(6, 9, emberGlow(t+0.5))
			a.row(10, 3, 7, 0x6a4424)
			a.set(5, 10, 0xe8c040)
			// glowing cracks between the obsidian plates, plate edges
			g1, g2 := emberGlow(t), emberGlow(t+1.3)
			a.fine(8, 16, g1)
			a.fine(9, 17, g1)
			a.fine(9, 18, g2)
			a.fine(13, 17, g2)
			a.fine(12, 18, g1)
			a.fine(13, 19, g2)
			for fx := 6; fx <= 15; fx++ {
				a.fine(fx, 16, map[bool]uint32{true: 0x5a5058, false: 0x2a2428}[fx%3 == 0])
			}
			a.fine(10, 21, 0xffe080)
		},
		pants: 0x3a3034, boots: 0x5a2a1a,
		legs: func(a avatar, t float64) {
			for x := 0; x <= 10; x++ {
				if c, ok := a[[2]int{x, 13}]; ok && c == 0x5a2a1a {
					a.set(x, 13, emberGlow(t+float64(x)))
					a.fine(2*x, 26, 0x3a1a10)
					a.fine(2*x+1, 25, 0xffd060)
				}
				if a.cellIs(x, 12, 0x3a3034) {
					a.fine(2*x, 25, 0x5a4a50) // soot smudge
				}
			}
		},
		pack: func(a avatar, flying bool, t float64) {
			for y := 6; y <= 11; y++ {
				a.set(1, y, 0x3a3438)
				a.set(2, y, 0x4a4448)
			}
			a.set(1, 9, emberGlow(t))
			a.set(2, 9, emberGlow(t+0.3))
			a.set(1, 5, 0x5a5458) // chimney
			for fy := 13; fy <= 21; fy += 2 {
				a.fine(2, fy, 0x2a2428) // grill
				a.fine(5, fy, 0x2a2428)
			}
			a.fine(3, 19, 0xffe080)
			if int(t*5)%2 == 0 {
				a.set(1, 3, 0x8a8a8a)
			} else {
				a.set(0, 2, 0x6a6a6a)
			}
		},
		sling: [2]uint32{0x2a2428, 0xff7a2a}, topC: 0x3a3438,
	},
}

func emberGlow(t float64) uint32 {
	return mix(0xff5a1a, 0xffd060, 0.5+0.5*math.Sin(t*6))
}

func skinSetByID(id int) *SkinSet {
	for i := range skinSets {
		if skinSets[i].id == id {
			return &skinSets[i]
		}
	}
	return nil
}

// currentSkinSet: the newest set whose month has begun
func currentSkinSet() *SkinSet {
	now := time.Now().Format("2006-01")
	var cur *SkinSet
	for i := range skinSets {
		if skinSets[i].month <= now {
			cur = &skinSets[i]
		}
	}
	if cur == nil {
		cur = &skinSets[0]
	}
	return cur
}

func skKey(set, slot int) string { return fmt.Sprintf("%d:%d", set, slot) }

func (g *Game) ownsSkin(set, slot int) bool { return g.meta.Skins[skKey(set, slot)] }

// skinOf: the set worn in a slot (nil = none)
func (p *Profile) skinOf(slot int) *SkinSet {
	id := [NSK]int{p.SkHat, p.SkTop, p.SkPants, p.SkBoots, p.SkSling, p.SkPack}[slot]
	if id == 0 {
		return nil
	}
	return skinSetByID(id)
}

func (p *Profile) skinPtr(slot int) *int {
	return [NSK]*int{&p.SkHat, &p.SkTop, &p.SkPants, &p.SkBoots, &p.SkSling, &p.SkPack}[slot]
}

// tokenDrop: after every 5th level a token with 50% chance
func (g *Game) tokenDrop() {
	if g.floor%5 != 0 || g.cheated || demoMode || g.door.obj == OBJ_TUTORIAL {
		return
	}
	if rand.Float64() < 0.5 {
		g.meta.Tokens++
		g.toast(fmt.Sprintf("Slot-Token gefunden! (%d) - Skin-Automat im Hauptmenü", g.meta.Tokens), cYellow)
		playSound(sndCoin)
		g.saveMeta()
	}
}

// ---------------- slot machine ----------------

type slotState struct {
	spinning bool
	t        float64
	prize    int
	msg      string
	msgCol   uint32
	reel     [3]float64
}

const slotSpinTime = 2.4

func (g *Game) slotSpin() {
	if g.meta.Tokens <= 0 || g.slot.spinning {
		return
	}
	g.meta.Tokens--
	g.slot.spinning, g.slot.t, g.slot.msg = true, 0, ""
	// 40% a part (random of the six, a part you own turns into souls), 60% souls
	g.slot.prize = SK_SOULS
	if rand.Float64() < 0.4 {
		g.slot.prize = rand.Intn(NSK)
	}
	for k := range g.slot.reel {
		g.slot.reel[k] = rand.Float64() * 7
	}
	playSound(sndSelect)
	g.saveMeta()
}

func (g *Game) slotFinish() {
	set := currentSkinSet()
	g.slot.spinning = false
	if g.slot.prize < NSK && !g.ownsSkin(set.id, g.slot.prize) {
		if g.meta.Skins == nil {
			g.meta.Skins = map[string]bool{}
		}
		g.meta.Skins[skKey(set.id, g.slot.prize)] = true
		g.slot.msg = fmt.Sprintf("GEWONNEN: %s (%s)!", set.parts[g.slot.prize], skSlotNames[g.slot.prize])
		g.slot.msgCol = set.col
		playSound(sndClear)
	} else {
		g.meta.Souls += 100
		g.slot.msg = "+100 Seelen"
		if g.slot.prize < NSK {
			g.slot.msg = set.parts[g.slot.prize] + " hast du schon: +100 Seelen"
		}
		g.slot.msgCol = 0xc08aff
		playSound(sndCoin)
	}
	g.saveMeta()
}

// slot symbols: 7 x 7 pixel art, '1' set colour, '2' dark, 'W' white
var slotIcons = [NSK + 1][7]string{
	{".1.1.1.", ".11111.", ".1W1W1.", ".11111.", ".22222.", ".......", "......."}, // hat
	{"11...11", "1111111", ".11W11.", ".11W11.", ".11W11.", ".22222.", "......."}, // top
	{".11111.", ".11111.", ".11.11.", ".11.11.", ".11.11.", ".22.22.", "......."}, // pants
	{".......", ".11....", ".11....", ".11....", ".1111..", ".22222.", "......."}, // boots
	{"1.....1", ".1...1.", "..1W1..", "...1...", "...2...", "...2...", "...2..."}, // slingshot
	{"..111..", ".11111.", ".1W1W1.", ".11111.", ".11111.", ".22222.", "......."}, // pack
	{"...1...", "..111..", ".11W11.", ".1WWW1.", ".11W11.", "..111..", "...2..."}, // soul flame
}

func drawSlotIcon(cx, cy, s, k int, col uint32) {
	if k == SK_SOULS {
		col = 0xb07aff
	}
	pal := map[byte]uint32{'1': col, '2': scaleC(col, 0.55), 'W': cWhite}
	for y, row := range slotIcons[k] {
		for x := 0; x < 7; x++ {
			if c, ok := pal[row[x]]; ok {
				fillRect(cx-7*s/2+x*s, cy-7*s/2+y*s, s, s, c)
			}
		}
	}
}

func (g *Game) renderSlots() {
	set := currentSkinSet()
	bx, by, bw, bh := 14, 10, fbW-28, fbH-20
	boxT(bx, by, bw, bh, "SKIN-AUTOMAT", set.col)
	// days left for this set
	now := time.Now()
	end := time.Date(now.Year(), now.Month()+1, 1, 0, 0, 0, 0, now.Location())
	days := int(math.Ceil(end.Sub(now).Hours() / 24))
	drawTextC(bx+bw/2, by+16, "Set des Monats: "+set.name, set.col, 1)
	drawTextC(bx+bw/2, by+28, fmt.Sprintf("Nur hier erhältlich  ·  noch %d Tage", days), 0xb0b0b0, 1)

	// the machine
	mw, mh := 190, 112
	mx, my := bx+24, by+48
	fillRect(mx-2, my-2, mw+4, mh+4, cBlack)
	fillRect(mx, my, mw, mh, 0x5a1a2a)
	fillRect(mx+4, my+4, mw-8, 18, 0x2a0a14)
	for k := 0; k < 9; k++ {
		on := (int(g.ttime*6)+k)%3 == 0
		if g.slot.spinning {
			on = (int(g.ttime*16)+k)%2 == 0
		}
		c := uint32(0x6a4a2a)
		if on {
			c = 0xffd060
		}
		fillCircle(float64(mx+14+k*20), float64(my+13), 3, c)
	}
	// reels
	rw, rh := 50, 64
	ry := my + 34
	for r := 0; r < 3; r++ {
		rx := mx + 12 + r*(rw+8)
		fillRect(rx-1, ry-1, rw+2, rh+2, cBlack)
		fillRect(rx, ry, rw, rh, 0xf0ead8)
		pos := g.slot.reel[r]
		stop := 0.6 + 0.5*float64(r) // reels stop one after another
		if g.slot.spinning && g.slot.t < stop*slotSpinTime/1.6 {
			pos += g.slot.t * 14
		} else {
			pos = float64(g.slot.prize) // all three show the prize
		}
		base := int(math.Floor(pos))
		frac := pos - float64(base)
		for k := -1; k <= 1; k++ {
			sym := ((base+k)%(NSK+1) + NSK + 1) % (NSK + 1)
			cy := ry + rh/2 + int((float64(k)-frac)*30)
			if cy < ry+6 || cy > ry+rh-6 {
				continue
			}
			drawSlotIcon(rx+rw/2, cy, 3, sym, set.col)
		}
		fillRect(rx, ry, rw, 6, 0xc8c0a8)
		fillRect(rx, ry+rh-6, rw, 6, 0xc8c0a8)
	}
	fillRect(mx+6, ry+rh/2, 4, 1, cRedL)
	fillRect(mx+mw-10, ry+rh/2, 4, 1, cRedL)
	// lever
	lever := 0.0
	if g.slot.spinning && g.slot.t < 0.4 {
		lever = math.Sin(g.slot.t / 0.4 * math.Pi)
	}
	lx := mx + mw + 6
	ly := my + 30 + int(lever*40)
	fillRect(lx, my+40, 4, 50, 0x8a8a9a)
	fillCircle(float64(lx+2), float64(ly), 6, cRedL)
	fillCircle(float64(lx), float64(ly-2), 2, 0xffa0a0)

	if g.slot.spinning {
		g.slot.t += 1.0 / 60
		if g.slot.t >= slotSpinTime {
			g.slotFinish()
		}
	}
	// result and controls
	ty := my + mh + 12
	if g.slot.msg != "" {
		drawTextC(mx+mw/2, ty, g.slot.msg, g.slot.msgCol, 1)
	}
	drawTextC(mx+mw/2, ty+14, fmt.Sprintf("Token: %d", g.meta.Tokens), cYellow, 1)
	can := g.meta.Tokens > 0 && !g.slot.spinning
	if smallBtn(mx+mw/2-50, ty+28, 100, "DREHEN (1 Token)", cYellow, can) || (can && in.press[0x20]) {
		g.slotSpin()
	}
	drawTextC(mx+mw/2, ty+46, "Token: nach jedem 5. Level (50%)", 0x9c9c9c, 1)

	// the set: preview and parts
	px := mx + mw + 40
	pw := bx + bw - 12 - px
	p := *g.prof()
	for s := 0; s < NSK; s++ {
		*p.skinPtr(s) = set.id
	}
	fillRect(px, by+48, 90, 120, 0x16242a)
	drawAvatar(px+45, by+150, 6, &p, 0, false, false, g.ttime)
	drawText(px+100, by+48, "Teile", 0xc8c8c8, 1)
	for s := 0; s < NSK; s++ {
		yy := by + 62 + s*17
		own := g.ownsSkin(set.id, s)
		c := uint32(0x6a6a6a)
		if own {
			c = set.col
		}
		drawSlotIcon(px+108, yy+3, 1, s, c)
		name := set.parts[s]
		if !own {
			name += "  (fehlt)"
		}
		drawText(px+118, yy, clip(name, pw-130), map[bool]uint32{true: cWhite, false: 0x8a8a8a}[own], 1)
		drawText(px+118, yy+8, skSlotNames[s], 0x7a8a8a, 1)
	}
	drawText(px, by+178, "Gewinne: ein Teil des Sets (40%)", 0xb0b0b0, 1)
	drawText(px, by+190, "oder 100 Seelen. Doppelte Teile", 0xb0b0b0, 1)
	drawText(px, by+202, "werden zu 100 Seelen.", 0xb0b0b0, 1)
	drawText(px, by+218, "Anziehen im Charakter-Editor.", 0x7ac8a0, 1)

	if btn(button{bx + bw - 120, by + bh - 26, 104, 17, "ZURÜCK"}, false) || (in.press[0x1B] && !g.slot.spinning) {
		if g.slot.spinning {
			g.slotFinish()
		}
		g.slot.msg = ""
		g.st = ST_TITLE
	}
}
