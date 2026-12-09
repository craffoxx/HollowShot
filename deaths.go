package main

import (
	"fmt"
	"math"
	"math/rand"
	"path/filepath"
	"runtime"
	"strings"
)

// Death quips: every cause of death gets a few puns; one is picked at random
// for the end screen.
var deathQuips = []struct {
	keys  []string
	lines []string
}{
	{[]string{"Felsbrocken", "Geröll", "Decke", "eingestürzt"}, []string{
		"Da ist dir wohl die Decke auf den Kopf gefallen.",
		"Das war ein harter Schlag. Ein Steinschlag.",
		"Manchmal ist das Leben ein Brocken zu schwer.",
		"Von oben herab behandelt worden.",
	}},
	{[]string{"Eiszapfen"}, []string{
		"Eiskalt erwischt.",
		"Das war ein spitzer Kommentar von oben.",
		"Cool bleiben hat diesmal nicht gereicht.",
	}},
	{[]string{"Lava"}, []string{
		"Du warst einfach zu heiß auf die Goldader.",
		"Kurz mal die Füße gewärmt... für immer.",
		"Das Leben ist kein Ponyhof, sondern ein Vulkan.",
		"Feuer und Flamme gewesen. Vor allem Flamme.",
	}},
	{[]string{"Fäulnis"}, []string{
		"Faul sein lohnt sich nicht.",
		"Da ist was faul im Staate Höhle.",
		"Von der Fäulnis vernascht.",
		"Wer rastet, der rostet. Wer trödelt, der fault.",
	}},
	{[]string{"Fledermaus"}, []string{
		"Fledermaus gegen Mensch: 1 zu 0.",
		"Da hat's bei dir nicht gefledert.",
		"Du hattest wohl einen Biss zu viel.",
	}},
	{[]string{"Steinwurm"}, []string{
		"Da war der Wurm drin.",
		"Den Wurm hast du nicht kommen sehen.",
		"Steinhart verloren.",
	}},
	{[]string{"Schleim"}, []string{
		"Ausgerutscht und eingeschleimt.",
		"Schleimer kommen weiter. Leider nicht du.",
		"Das war ein glitschiger Abgang.",
	}},
	{[]string{"Spinne", "Netz"}, []string{
		"Im Netz verfangen. Ganz ohne Internet.",
		"Du spinnst wohl! Nein, die Spinne.",
		"Acht Beine, null Mitleid.",
	}},
	{[]string{"Golem"}, []string{
		"Plattgemacht wie ein Pfannkuchen.",
		"Der Golem hatte einfach mehr Gewicht in der Diskussion.",
		"Stein, Papier, Golem. Golem gewinnt.",
	}},
	{[]string{"Sprengfass"}, []string{
		"Das war ein echter Knaller.",
		"Fass ohne Boden, dafür mit Bumm.",
		"Du bist förmlich in die Luft gegangen.",
	}},
	{[]string{"Ranke"}, []string{
		"Von der Natur zurückerobert.",
		"Ranke und schlank... erwürgt.",
		"Grüner Daumen? Eher grüner Würgegriff.",
	}},
	{[]string{"Pfeilfalle", "Pfeil"}, []string{
		"Pfeilgerade ins Aus.",
		"Hättest du mal die Wand nicht ignoriert.",
		"Das war ein Schuss in den Ofen. In deinen.",
	}},
	{[]string{"Feuerball", "Flamme", "brennend"}, []string{
		"Gut durch. Wie bestellt.",
		"Du bist voll entflammt. Leider wörtlich.",
		"Heißer Abgang.",
	}},
	{[]string{"Frost", "Eis"}, []string{
		"Auf Eis gelegt.",
		"Das war ein frostiger Empfang.",
		"Kalte Füße bekommen. Und kalten Rest.",
	}},
	{[]string{"Fäulnisgeschoss"}, []string{
		"Faul getroffen.",
		"Ein Geschoss mit Verfallsdatum.",
	}},
	{[]string{"Bodenschlag", "Einschlag", "Stampf"}, []string{
		"Da hat's ordentlich gerumst.",
		"Den Boden unter den Füßen verloren.",
		"Wer nicht hören will, muss Einschläge fühlen.",
	}},
	{[]string{"überrannt"}, []string{
		"Überrollt wie ein Pixel auf der Autobahn.",
		"Der Boss hatte Vorfahrt.",
	}},
	{[]string{"gelandet"}, []string{
		"Plötzlich hing der Himmel voller Boss.",
		"Eine sehr unsanfte Landung. Für dich.",
	}},
	{[]string{"zerquetscht"}, []string{
		"Flach wie ein 2D-Sprite.",
		"Unter Druck nicht standgehalten.",
	}},
	{[]string{"gebissen"}, []string{
		"Zum Fressen gern gehabt.",
		"Ein Happen für zwischendurch.",
	}},
	{[]string{"Diener"}, []string{
		"Vom Fußvolk überrannt. Peinlich.",
		"Selbst der Laufbursche war schneller.",
	}},
	{[]string{"Raserei"}, []string{
		"Zu lange getrödelt, der Boss ist ausgerastet.",
		"Wer nicht schnell genug ist, den holt die Wut.",
	}},
	{[]string{"Zeit"}, []string{
		"Die Zeit heilt alle Wunden. Deine nicht.",
		"Zu spät! Der Zug ist abgefahren.",
		"Tick, tack, Sack.",
	}},
	{[]string{"Kombo"}, []string{
		"Kombo-Breaker... für dich selbst.",
		"Zu wenig Pixel, zu viel Ehrgeiz.",
	}},
	{[]string{"Bohrmaschine"}, []string{
		"Die Maschine ist am Ende. Du auch.",
		"Gebohrt, aber nicht bewährt.",
	}},
	{[]string{"Blutige"}, []string{
		"Für jede Kugel ein Tropfen. Am Ende war's zu viel.",
		"Blut geleckt und dann verloren.",
	}},
}

var deathGeneric = []string{
	"Das war wohl nichts.",
	"Die Höhle gewinnt immer. Fast immer.",
	"Das nächste Mal klappt's bestimmt.",
	"Game over, aber nicht Spiel vorbei: Nochmal!",
}

// deathQuip picks a pun for the cause of death
func deathQuip(cause string) string {
	for _, q := range deathQuips {
		for _, k := range q.keys {
			if strings.Contains(cause, k) {
				return q.lines[rand.Intn(len(q.lines))]
			}
		}
	}
	return deathGeneric[rand.Intn(len(deathGeneric))]
}

// projCause names what a projectile was
func (g *Game) projCause(p Proj) string {
	if p.src != "" {
		return p.src
	}
	what := []string{"Geschoss", "Fäulnisgeschoss", "Feuerball", "Frostsplitter"}[clampi(p.kind, 0, 3)]
	if g.boss != nil && !g.boss.dead {
		return what + " von " + bossDefs[g.boss.kind].name
	}
	return what
}

// drawClip draws text cut to width w; hovering a cut text shows it in full
func (g *Game) drawClip(x, y int, s string, w int, col uint32) {
	c := clip(s, w)
	drawText(x, y, c, col, 1)
	if c != s && inRect(in.mx, in.my, x, y-2, w, 11) {
		g.tooltip(in.mx+10, in.my+6, s, "", col)
	}
}

// lava warning: heat shimmer at the screen edge and a sizzle when lava is near
func (g *Game) heatTick(dt float64) {
	w := g.w
	if w == nil {
		return
	}
	near := 99.0
	px, py := int(g.lx), int(g.ly)
	for y := py - 5; y <= py+5; y++ {
		for x := px - 5; x <= px+5; x++ {
			if w.in(x, y) && w.mat[w.idx(x, y)] == LAVA {
				if d := math.Hypot(float64(x-px), float64(y-py)); d < near {
					near = d
				}
			}
		}
	}
	if g.door.obj == OBJ_RISE {
		near = math.Min(near, g.lavaY-g.ly)
	}
	target := 0.0
	if near < 6 {
		target = 1 - near/6
	}
	g.heat += (target - g.heat) * math.Min(1, dt*6)
	if g.heat > 0.25 {
		g.heatSnd -= dt
		if g.heatSnd <= 0 {
			g.heatSnd = 0.9 - 0.5*g.heat
			playSoundV(sndSoft, 0.15+0.3*g.heat, 1.6)
		}
	}
}

func (g *Game) drawHeat() {
	if g.heat < 0.05 {
		return
	}
	a := g.heat * (0.35 + 0.15*math.Sin(g.time*9))
	for i := 0; i < 10; i++ {
		f := a * float64(10-i) / 10
		blendRect(i*3, 0, 3, fbH, cOrange, f)
		blendRect(fbW-i*3-3, 0, 3, fbH, cOrange, f)
		blendRect(0, i*3, fbW, 3, cOrange, f*0.6)
		blendRect(0, fbH-i*3-3, fbW, 3, cOrange, f*0.6)
	}
	if g.heat > 0.4 && int(g.time*4)%2 == 0 {
		sx, sy := g.w2s(g.lx, g.ly)
		drawTextC(int(sx), int(sy)-26, "HEISS!", cOrange, 1)
	}
}

// Daily ghost: your best daily run of today replays as a translucent figure
type GhostRun struct {
	Day    int             `json:"day"`
	Floors map[int][]int16 `json:"floors"` // x*4, y*4 every 0.1 s per stage
}

func (g *Game) ghostTick(dt float64) {
	if !g.daily || g.ghostRec == nil {
		return
	}
	g.ghostT += dt
	if g.ghostT < 0.1 {
		return
	}
	g.ghostT = 0
	if len(g.ghostRec[g.floor]) < 2*10*600 {
		g.ghostRec[g.floor] = append(g.ghostRec[g.floor], int16(g.lx*4), int16(g.ly*4))
	}
}

func (g *Game) drawGhost() {
	gh := g.meta.Ghost
	if !g.daily || gh.Day != g.dailyDay {
		return
	}
	pts := gh.Floors[g.floor]
	i := int(g.lvlT*10) * 2
	if i+1 >= len(pts) {
		return
	}
	x, y := float64(pts[i])/4, float64(pts[i+1])/4
	if i+3 < len(pts) { // smooth between samples
		f := g.lvlT*10 - math.Floor(g.lvlT*10)
		x += (float64(pts[i+2])/4 - x) * f
		y += (float64(pts[i+3])/4 - y) * f
	}
	sx, sy := g.w2s(x, y)
	z := g.zoom
	blendRect(int(sx-z*plHalfW), int(sy-z*plHalfH), int(2*z*plHalfW), int(2*z*plHalfH), 0x9fe4ff, 0.35)
	drawTextC(int(sx), int(sy-z*plHalfH)-10, "BESTLEISTUNG", 0x9fe4ff, 1)
}

// Fair luck in daily and weekly runs: every random roll in a level comes
// from a fixed sequence per code location (reset at level start), so the
// n-th roll of the same kind is identical for every player. Chances still
// work (a 20% roll hits evenly every 5th time), only the luck is gone.
var luckKey = map[uintptr]float64{}

func (g *Game) rnd() float64 {
	if !g.daily {
		return rand.Float64()
	}
	pc, _, _, _ := runtime.Caller(1)
	return g.rndAt(pc)
}

func (g *Game) rndAt(pc uintptr) float64 {
	off, ok := luckKey[pc]
	if !ok {
		fr, _ := runtime.CallersFrames([]uintptr{pc}).Next()
		h := uint32(2166136261)
		for _, c := range filepath.Base(fr.File) + fmt.Sprint(fr.Line) {
			h = (h ^ uint32(c)) * 16777619
		}
		off = float64(h%100000) / 100000
		luckKey[pc] = off
	}
	if g.luckN == nil {
		g.luckN = map[uintptr]int{}
	}
	n := g.luckN[pc]
	g.luckN[pc] = n + 1
	v := off + float64(n)*0.6180339887498949
	return v - math.Floor(v)
}

func (g *Game) rndN(n int) int {
	if n <= 0 {
		return 0
	}
	if !g.daily {
		return rand.Intn(n)
	}
	pc, _, _, _ := runtime.Caller(1)
	return minI(int(g.rndAt(pc)*float64(n)), n-1)
}
