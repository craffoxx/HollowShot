package main

import (
	"fmt"
	"math"
)

// renderBag: the inventory as a leather bag - balls rest in three sewn
// pouches, artifacts lie inside on the cloth. Left click selects a ball,
// right click twice sells an item.
func (g *Game) renderBag() {
	blendRect(0, 0, fbW, fbH, cBlack, 0.7)
	bw, bh := minI(fbW-40, 420), minI(fbH-50, 280)
	bx, by := fbW/2-bw/2, fbH/2-bh/2+10
	leather, dark, light := uint32(0x7a4a26), uint32(0x4a2a14), uint32(0x9a6a3a)
	tick := g.ttime
	// strap handle
	for a := math.Pi; a <= 2*math.Pi; a += 0.02 {
		x := float64(fbW/2) + math.Cos(a)*float64(bw)*0.32
		y := float64(by) + 4 + math.Sin(a)*34
		fillRect(int(x)-3, int(y)-3, 7, 7, cBlack)
		fillRect(int(x)-2, int(y)-2, 5, 5, dark)
	}
	// bag body with rounded bottom
	for y := 0; y < bh; y++ {
		inset := 0
		if d := bh - y; d < 18 {
			inset = 18 - int(math.Sqrt(float64(18*18-(18-d)*(18-d))))
		}
		fillRect(bx+inset-2, by+y, bw-2*inset+4, 1, cBlack)
		c := leather
		if (y/3)%5 == 0 {
			c = shade(leather, -6)
		}
		fillRect(bx+inset, by+y, bw-2*inset, 1, c)
	}
	fillRect(bx-2, by-2, bw+4, 2, cBlack)
	// stitching around the edge
	for x := bx + 8; x < bx+bw-8; x += 6 {
		fillRect(x, by+6, 3, 1, light)
		fillRect(x, by+bh-14, 3, 1, light)
	}
	for y := by + 6; y < by+bh-14; y += 6 {
		fillRect(bx+6, y, 1, 3, light)
		fillRect(bx+bw-7, y, 1, 3, light)
	}
	// open flap with buckle at the top
	fw := bw - 60
	fx := fbW/2 - fw/2
	fillRect(fx-2, by-14, fw+4, 22, cBlack)
	fillRect(fx, by-12, fw, 18, dark)
	fillRect(fx, by-12, fw, 2, leather)
	drawTextC(fbW/2, by-7, "TASCHE", 0xe8c890, 2)
	fillRect(fbW/2-7, by+5, 14, 10, cBlack)
	fillRect(fbW/2-6, by+6, 12, 8, cYellow)
	fillRect(fbW/2-3, by+8, 6, 4, dark)

	// inside: dark cloth
	ix, iy, iw, ih := bx+16, by+24, bw-32, bh-60
	fillRect(ix-1, iy-1, iw+2, ih+2, cBlack)
	fillRect(ix, iy, iw, ih, 0x2a1a24)
	for y := iy; y < iy+ih; y += 4 {
		fillRect(ix, y, iw, 1, 0x241520)
	}
	tt, td, tc := "", "", uint32(0)
	sellHint := ""
	// ---- ball pouches ----
	drawText(ix+8, iy+5, fmt.Sprintf("KUGELN %d/%d", len(g.loadout), maxSlots), 0xe8c890, 1)
	pw := 52
	for i := 0; i < maxSlots; i++ {
		px, py := ix+10+i*(pw+8), iy+18
		fillRect(px-1, py-1, pw+2, 54, cBlack)
		fillRect(px, py, pw, 52, dark)
		fillRect(px, py, pw, 3, leather)
		for x := px + 3; x < px+pw-3; x += 5 {
			fillRect(x, py+49, 2, 1, light)
		}
		if g.sel == i && i < len(g.loadout) {
			rectLine(px-2, py-2, pw+4, 56, cYellow)
		}
		if i >= len(g.loadout) {
			drawTextC(px+pw/2, py+22, "leer", 0x6a4a3a, 1)
			continue
		}
		sl := g.loadout[i]
		hov := inRect(in.mx, in.my, px, py, pw, 52)
		lift := 0.0
		if hov {
			lift = 3
		}
		drawBallTex(float64(px+pw/2), float64(py+22)-lift+math.Sin(tick*2+float64(i))*1, 12, sl.v, tick)
		for l := 0; l < sl.lvl; l++ {
			fillRect(px+pw/2-sl.lvl*4+l*8+1, py+40, 6, 4, cYellow)
		}
		fillRect(px, py+50, pw, 2, rarInfo[sl.v.rarity].col)
		if hov {
			tt, td, tc = sl.v.name, fmt.Sprintf("Stufe %d · %s\n%s", sl.lvl, rarInfo[sl.v.rarity].name, sl.v.desc()), rarInfo[sl.v.rarity].col
			sellHint = fmt.Sprintf("Linksklick: auswählen · Rechtsklick 2x: verkaufen (+%d)", sellBall(sl))
			if in.lPress {
				g.sel = i
				playSound(sndSelect)
			}
			if in.rPress {
				if g.sellArmed == 100+i && g.ttime < g.sellArmT {
					g.sellBallAt(i)
					g.sellArmed = -1
					return
				}
				g.sellArmed, g.sellArmT = 100+i, g.ttime+1.5
			}
		}
	}
	// splitters and drawbacks on the right
	g.splitterLabel(ix+iw-60, iy+22)
	neg := fmt.Sprintf("%d Nachteile", g.negCache)
	drawText(ix+iw-8-textW(neg, 1), iy+36, neg, cRedL, 1)
	if g.hasParia() {
		p := fmt.Sprintf("Paria: +%d%%", g.parCache*30)
		drawText(ix+iw-8-textW(p, 1), iy+48, p, 0xff4060, 1)
	}
	// ---- artifacts lying in the bag ----
	ay := iy + 80
	drawText(ix+8, ay-4, fmt.Sprintf("ARTEFAKTE %d/%d", len(g.arts), maxArts), 0xe8c890, 1)
	cols := 5
	cw := (iw - 20) / cols
	for i := 0; i < maxArts; i++ {
		cx := ix + 10 + (i%cols)*cw
		cy := ay + 8 + (i/cols)*42
		fillRect(cx+2, cy, cw-4, 38, 0x3a2430)
		rectLine(cx+2, cy, cw-4, 38, 0x4a3040)
		if i >= len(g.arts) {
			continue
		}
		st := g.arts[i]
		hov := inRect(in.mx, in.my, cx+2, cy, cw-4, 38)
		lift := 0
		if hov {
			lift = 2
			rectLine(cx+2, cy, cw-4, 38, rarInfo[st.a.rarity].col)
		}
		// slight tilt as if tossed in: offset by index
		off := (i*7)%5 - 2
		drawArtIcon(cx+cw/2+off, cy+17-lift, 2, st.a)
		fillRect(cx+4, cy+35, cw-8, 1, rarInfo[st.a.rarity].col)
		if st.a.stack {
			drawText(cx+cw-16, cy+26, fmt.Sprintf("x%d", st.n), cWhite, 1)
		}
		if st.a.neg > 0 {
			drawText(cx+6, cy+3, "!", cRedL, 1)
		}
		if hov {
			tt, td, tc = st.a.name, rarInfo[st.a.rarity].name+"\n"+st.a.desc(), rarInfo[st.a.rarity].col
			sellHint = fmt.Sprintf("Rechtsklick 2x: verkaufen (+%d)", sellArt(ArtStack{st.a, 1}))
			if in.rPress {
				if g.sellArmed == i && g.ttime < g.sellArmT {
					g.sellArtAt(i)
					g.sellArmed = -1
					return
				}
				g.sellArmed, g.sellArmT = i, g.ttime+1.5
			}
		}
	}
	if g.sellArmed >= 0 && g.ttime < g.sellArmT {
		sellHint = "Nochmal Rechtsklick zum Verkaufen"
	}
	if sellHint != "" {
		drawTextC(fbW/2, by+bh-30, sellHint, 0xe8c890, 1)
	}
	if btn(button{fbW/2 - 60, by + bh + 6, 120, 16, "ZURÜCK"}, true) {
		g.st = g.invRet
	}
	if tt != "" {
		g.tooltip(in.mx+10, in.my+10, tt, td, tc)
	}
}
