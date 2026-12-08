package main

import "fmt"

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
	drawTextC(fbW/2+off+2, y+18, d.name, cBlack, 3)
	drawTextC(fbW/2+off, y+16, d.name, nc, 3)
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
