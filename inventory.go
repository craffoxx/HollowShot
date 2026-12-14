package main

import (
	"fmt"
	"math"
)

// ---------------- inventory limits & prices ----------------
const (
	maxArts  = 10
	stackMax = 5
)

type ArtStack struct {
	a *Artifact
	n int
}

var ballPrice = [NRAR]int{12, 22, 40, 70, 120}
var artPrice = [NRAR]int{10, 20, 35, 60, 100}

func sellBall(sl Slot) int { return ballPrice[sl.v.rarity]*2/5 + 2*(sl.lvl-1) }
func sellArt(st ArtStack) int {
	return artPrice[st.a.rarity] * 2 / 5 * st.n
}

var quiverArt *Artifact

func addQuiver() {
	quiverArt = &Artifact{id: len(artCatalog), name: "Multiplikator-Kristall", effects: []Effect{{S_MULTMAX, 0.5}}, rarity: RAR_UNCOMMON, col: rarInfo[RAR_UNCOMMON].col, stack: true, kind: -1}
	artCatalog = append(artCatalog, quiverArt)
}

// recalc rebuilds all modifiers from scratch: meta upgrades, permanent level rewards, artifacts
func (g *Game) recalc() {
	m := g.ups
	f := func(id string) float64 { return float64(m[id]) }
	g.mods = Mods{dmg: 1 + 0.035*f("power"), life: 1 + 0.04*f("life"), points: 0.06 * f("start"), maxMult: 4 + 0.15*f("eff"),
		multGain: 1 + 0.04*f("gain"), startMult: 1 + 0.05*f("startm"), corr: 1 - 0.04*f("purge"),
		speed: 1 + 0.03*f("speed"), rate: math.Pow(0.96, f("rate")), sight: 7 + m["torch"],
		multi: 0.02 * f("multi"), crit: 0.02 * f("crit"), boss: 0.03 * f("boss"), status: 0.06 * f("status"),
		expl: 0.2 * f("expl"), chain: 0.03 * f("chain"), ore: 0.06 * f("ore"), split: f("split"),
		combo: 0.1 * f("combo"), maxBalls: m["balls"], dashMul: 1}
	for r, n := range g.perm {
		for k := 0; k < n; k++ {
			g.permEffect(r)
		}
	}
	for _, st := range g.arts {
		for k := 0; k < st.n; k++ {
			g.applyArtifact(st.a)
		}
	}
	g.recalcRelics()
	g.applyResonances()
	g.applySynergies()
	g.applyMastery()
	g.maxHearts = maxi(1, 3+minI(m["heart"], 2)+g.extraHearts+g.mods.hearts+g.devHearts)
	if g.rel(R_SCHICKSALSMASKE) || g.dm(DM_GLASS) {
		g.maxHearts = 1
	}
	if g.dm(DM_GLASS) {
		g.mods.dmg *= 1.6
	}
	if g.cu(5) {
		g.maxHearts = maxi(1, g.maxHearts-1)
	}
	if g.cu(10) {
		g.mods.dmg *= 0.85
	}
	g.hearts = minI(g.hearts, g.maxHearts)
	if g.sel >= len(g.loadout) {
		g.sel = maxi(0, len(g.loadout)-1)
	}
}

func (g *Game) hasArt(a *Artifact) int {
	for i, st := range g.arts {
		if st.a == a {
			return i
		}
	}
	return -1
}

// gainArtifact adds an artifact; returns false if the inventory was full (swap dialog opens)
func (g *Game) gainArtifact(a *Artifact) bool {
	if a == nil {
		return true
	}
	g.markArt(a)
	if a.neg > 0 && g.hasParia() {
		a = purifiedArt(a)
		g.toast("Die Paria-Kugel läutert: "+a.name, 0xff4060)
	}
	if i := g.hasArt(a); i >= 0 {
		if a.stack && g.arts[i].n < stackMax {
			g.arts[i].n++
			g.recalc()
			g.toast(fmt.Sprintf("%s x%d", a.name, g.arts[i].n), a.col)
			return true
		}
		if !a.stack {
			return true
		}
		g.splitters += sellArt(ArtStack{a, 1})
		g.toast("Köcher voll - verkauft", cGrey3)
		return true
	}
	if len(g.arts) >= maxArts {
		g.openSwap(nil, a)
		return false
	}
	heal := 0
	for _, e := range a.effects {
		if e.stat == S_HEARTS && e.amt > 0 {
			heal += int(e.amt)
		}
	}
	g.arts = append(g.arts, ArtStack{a, 1})
	g.recalc()
	g.hearts = minI(g.hearts+heal, g.maxHearts)
	g.toast("Artefakt: "+a.name, rarInfo[a.rarity].col)
	return true
}

// addBall: same ball again levels it up; full inventory opens the swap dialog
func (g *Game) addBall(v *BallVar, announce bool) bool {
	g.markBall(v)
	if v.neg > 0 && g.hasParia() {
		v = purifiedBall(v)
		g.toast("Die Paria-Kugel läutert: "+v.name, 0xff4060)
	}
	for k, sl := range g.loadout {
		if sl.v == v {
			if g.loadout[k].lvl < 5 {
				g.loadout[k].lvl++
				if g.loadout[k].lvl == 5 {
					g.offerEvolution(k)
				}
				g.recalc()
			}
			if announce {
				g.toast(fmt.Sprintf("%s: Stufe %d", v.name, g.loadout[k].lvl), rarInfo[v.rarity].col)
			}
			return true
		}
	}
	if len(g.loadout) >= maxSlots {
		if announce {
			g.openSwap(v, nil)
		}
		return false
	}
	g.loadout = append(g.loadout, Slot{v, 1, false})
	g.recalc()
	if announce {
		g.toast(rarInfo[v.rarity].name+": "+v.name, rarInfo[v.rarity].col)
	}
	return true
}

func (g *Game) sellBallAt(i int) {
	if i < 0 || i >= len(g.loadout) || len(g.loadout) <= 1 {
		g.toast("Du brauchst mindestens eine Kugel", cGrey3)
		return
	}
	v := sellBall(g.loadout[i])
	g.splitters += v
	g.toast(fmt.Sprintf("%s verkauft: +%d Splitter", g.loadout[i].v.name, v), cPink)
	playSound(sndCoin)
	g.loadout = append(g.loadout[:i], g.loadout[i+1:]...)
	g.recalc()
	playSound(sndPick)
}

func (g *Game) sellArtAt(i int) {
	if i < 0 || i >= len(g.arts) {
		return
	}
	st := g.arts[i]
	one := ArtStack{st.a, 1}
	v := sellArt(one)
	g.splitters += v
	if st.n > 1 {
		g.arts[i].n--
	} else {
		g.arts = append(g.arts[:i], g.arts[i+1:]...)
	}
	g.toast(fmt.Sprintf("%s verkauft: +%d Splitter", st.a.name, v), cPink)
	playSound(sndCoin)
	g.recalc()
	playSound(sndPick)
}

// ---------------- swap dialog ----------------
func (g *Game) openSwap(v *BallVar, a *Artifact) {
	g.swapBall, g.swapArt = v, a
	if g.st != ST_SWAP {
		g.swapPrev = g.st
		if g.swapPrev == ST_REWARD {
			g.swapPrev = ST_PLAY
		}
	}
	g.st = ST_SWAP
	g.lockInput()
}

func (g *Game) closeSwap() {
	g.swapBall, g.swapArt = nil, nil
	g.st = g.swapPrev
	if after := g.swapAfter; after != nil {
		g.swapAfter = nil
		after()
	}
}

// swap: replace item i with the pending item (old item is sold); i = -1 sells the new item
func (g *Game) doSwap(i int) {
	if g.swapBall != nil {
		v := g.swapBall
		if i < 0 {
			p := ballPrice[v.rarity] * 2 / 5
			g.splitters += p
			g.toast(fmt.Sprintf("%s verkauft: +%d Splitter", v.name, p), cPink)
		} else {
			g.markBall(v)
			g.splitters += sellBall(g.loadout[i])
			g.toast("Ersetzt: "+g.loadout[i].v.name, cGrey3)
			g.loadout[i] = Slot{v, 1, false}
			g.recalc() // ball synergies and resonances change
		}
	} else if a := g.swapArt; a != nil {
		if i < 0 {
			p := sellArt(ArtStack{a, 1})
			g.splitters += p
			g.toast(fmt.Sprintf("%s verkauft: +%d Splitter", a.name, p), cPink)
		} else {
			g.markArt(a)
			g.splitters += sellArt(g.arts[i])
			g.toast("Ersetzt: "+g.arts[i].a.name, cGrey3)
			g.arts[i] = ArtStack{a, 1}
			g.recalc()
		}
	}
	playSound(sndPick)
	g.closeSwap()
}

func (g *Game) ownsBall(v *BallVar) bool {
	for _, sl := range g.loadout {
		if sl.v == v {
			return true
		}
	}
	return false
}
