package main

import (
	"fmt"
	"math"
	"sort"
	"strconv"
)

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
	for base := 0; base < NB; base++ {
		if _, s := g.mastery(base); s > 0 {
			g.mods.typeDmg[base] += 0.04 * float64(s)
		}
	}
}

// restartRun: "again" from the end screen, same mode as before
func (g *Game) restartRun() {
	playSound(sndPick)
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
