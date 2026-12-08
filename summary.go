package main

import (
	"fmt"
	"sort"
)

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
	drawText(lx+8, y+90, clip(cause, w-16), cRedL, 1)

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
		drawText(rx+24, yy, clip(e.v.name, w-70), col, 1)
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
