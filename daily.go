//go:debug randseednop=0

package main

import (
	"fmt"
	"math/rand"
	"time"
)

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

func (g *Game) dm(k int) bool { return g.daily && g.dailyMod == k }

// dailySeed makes level layouts and door offers identical for everyone
func (g *Game) dailySeed(salt int) {
	if g.daily {
		rand.Seed(int64(g.dailyDay)*1000 + int64(g.floor)*13 + int64(salt))
	}
}

func (g *Game) startDaily() {
	g.daily = true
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

// renderDailyBox: panel in the bottom left of the title screen
func (g *Game) renderDailyBox() {
	w, h := 196, 82
	x, y := 6, fbH-h-20
	day := today()
	k := dailyModOf(day)
	hov := inRect(in.mx, in.my, x, y, w, h)
	col := uint32(0xd07030)
	if hov {
		col = cOrange
	}
	boxT(x, y, w, h, fmt.Sprintf("TAGES-RUN %02d.%02d.", day%100, day/100%100), col)
	drawText(x+8, y+14, dailyMods[k].name, cOrange, 1)
	for i, l := range wrap(dailyMods[k].desc, w-16, 1) {
		if i < 2 {
			drawText(x+8, y+26+i*10, l, 0xd0d8da, 1)
		}
	}
	info := "Noch nicht gespielt"
	if g.meta.DailyDay == day && g.meta.DailyTries > 0 {
		info = fmt.Sprintf("Versuche %d · Best %s", g.meta.DailyTries, fmtNum(float64(g.meta.DailyBest)))
	}
	drawText(x+8, y+50, clip(info, w-16), cGrey3, 1)
	if btn(button{x + 8, y + h - 20, w - 16, 14, "STARTEN"}, hov) || (hov && in.lPress) {
		g.lockInput()
		g.startDaily()
	}
}
