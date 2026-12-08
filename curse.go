package main

import "fmt"

// Curse levels: unlocked by winning, every level adds a handicap on top of
// the previous ones and +15% souls.
var curses = []string{
	"Bosse haben 25% mehr Leben",
	"Höhlenbewohner schon ab Stufe 1",
	"Händler 25% teurer, 10 Splitter weniger zum Start",
	"Die Fäulnis wächst 25% schneller",
	"Ein Herz weniger",
	"Boss-Fähigkeiten kommen 15% öfter",
	"Mehr Zufallsereignisse",
	"15% weniger Zeit für Ziele",
	"Höhlenbewohner haben doppelt so viel Leben",
	"Alle Kugeln machen 15% weniger Schaden",
}

func (g *Game) cu(n int) bool { return g.curse >= n }

func (g *Game) curseSouls() float64 { return 1 + 0.15*float64(g.curse) }

// renderCurseSel: small selector next to the NEW RUN button
func (g *Game) renderCurseSel(x, y int) {
	if g.meta.CurseMax <= 0 {
		return
	}
	c := clampi(g.meta.Curse, 0, g.meta.CurseMax)
	col := uint32(cGrey3)
	if c > 0 {
		col = 0xc050f0
	}
	if btn(button{x, y, 14, 15, "<"}, false) && c > 0 {
		c--
	}
	drawTextC(x+44, y+4, fmt.Sprintf("FLUCH %d", c), col, 1)
	if btn(button{x + 74, y, 14, 15, ">"}, false) && c < g.meta.CurseMax {
		c++
	}
	if c != g.meta.Curse {
		g.meta.Curse = c
		g.saveMeta()
		playSound(sndSelect)
	}
	if inRect(in.mx, in.my, x, y, 88, 15) {
		d := "Kein Fluch. Gewinne mit Fluch X, um Fluch X+1 freizuschalten."
		if c > 0 {
			d = fmt.Sprintf("+%d%% Seelen", 15*c)
			for i := 0; i < c; i++ {
				d += " · " + curses[i]
			}
		}
		g.tooltip(in.mx+12, in.my, fmt.Sprintf("Fluch-Stufe %d / %d", c, g.meta.CurseMax), d, 0xc050f0)
	}
}
