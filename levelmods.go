package main

import (
	"math"
)

// Door modifiers (risk for an extra reward), special levels and random
// events in the middle of a level.

const (
	MOD_NONE = iota
	MOD_DARK
	MOD_UNSTABLE
	MOD_GOLD
	MOD_HASTE
	MOD_SINGLE
	MOD_FRAGILE
	MOD_REGROW
	MOD_TURBO
	NMOD
)

var modInfo = [NMOD]struct {
	name, desc string
	col        uint32
}{
	{},
	{"Finsternis", "Du siehst nur wenige Felder weit", 0x8a8aff},
	{"Instabil", "Die Decke bröckelt ständig", 0xc0a070},
	{"Goldrausch", "Doppelte Punkte, doppelte Fäulnis", cYellow},
	{"Hast", "30% weniger Zeit (sonst schnellere Fäulnis)", cOrange},
	{"Sparflamme", "Höchstens 3 Kugeln gleichzeitig im Feld", 0xf0d070},
	{"Zerbrechlich", "Jeder Abprall kostet deine Kugeln Lebenszeit", 0xa0e0f0},
	{"Nachwachsen", "Zerstörte Pixel wachsen nach 7 s nach", 0x7ac85a},
	{"Turbo", "Alles läuft 25% schneller", 0xff6a4a},
}

const (
	EV_QUAKE = iota
	EV_CRYSTALRAIN
	EV_GOLDRUSH
	EV_FLOOD
	EV_BLACKOUT
	EV_SWARM
	NEV
)

var eventNames = []string{"ERDBEBEN!", "KRISTALLREGEN!", "GOLDRAUSCH!", "FÄULNISFLUT!", "STROMAUSFALL!", "FLEDERMAUSSCHWARM!"}

var eventCols = []uint32{0xc0a070, 0x9fe4ff, cYellow, cPink, 0x8080a0, 0x8a5ab0}

// decorateDoors adds modifiers and special doors to a fresh door offer
func (g *Game) decorateDoors(pickR func() int) {
	next := g.floor + 1
	if next < 3 || len(g.doors) < 3 {
		return
	}
	for k := range g.doors {
		d := &g.doors[k]
		if !d.elite && g.rnd() < 0.4 {
			d.mod = 1 + g.rndN(NMOD-1)
			d.reward2 = pickR()
		}
		if d.mod == 0 && g.rnd() < 0.35 { // one twist per door keeps the card readable
			d.dyn = 1 + g.rndN(NDYN-1)
		}
	}
	if g.rnd() < 0.1 {
		g.doors[2] = Door{obj: OBJ_VAULT, biome: g.doors[2].biome, reward: R_SHARDS, reward2: -1}
	}
	if next >= 4 && g.rnd() < 0.08 {
		g.doors[1] = Door{obj: OBJ_ARENA, biome: g.doors[1].biome, reward: R_RELIC, reward2: -1}
	}
	if !g.noMerch && g.rnd() < 0.08 {
		g.doors[0] = Door{obj: OBJ_MERCH, biome: g.doors[0].biome, reward: R_SHARDS, reward2: -1}
	}
	g.noMerch = false
}

// levelModStart: applied at the end of loadLevel
func (g *Game) levelModStart() {
	g.evT, g.evKind, g.evGold, g.evQuake, g.modT = -1, -1, 0, 0, 0
	if g.door.obj == OBJ_BOSS || g.door.obj == OBJ_TUTORIAL || g.door.obj == OBJ_VAULT || g.door.obj == OBJ_MERCH {
		g.door.dyn = 0
	}
	g.dynStart()
	if g.dm(DM_DARK) && g.door.obj != OBJ_BOSS && g.door.obj != OBJ_TUTORIAL {
		g.door.mod = MOD_DARK
	}
	d := g.door
	if d.obj == OBJ_VAULT {
		w := g.w
		for i, m := range w.mat {
			if m == STONE || m == DIRT || m == HARD || m == ICE || m == MAGMA || m == BONE {
				switch r := g.rnd(); {
				case r < 0.07:
					w.mat[i] = ORE
				case r < 0.1:
					w.mat[i] = CRYSTAL
				case r < 0.104:
					w.mat[i] = SHARD
				}
				w.hp[i] = float32(mats[w.mat[i]].hp * w.hpMult)
				g.paint(i)
			}
		}
		g.objNeed, g.objTime, g.corrStart = 0, 40, 1e9
		return
	}
	if g.cu(8) && g.objTime > 0 && d.obj != OBJ_SURVIVE && d.obj != OBJ_BOSS && d.obj != OBJ_DEFEND {
		g.objTime *= 0.85
	}
	if d.mod == MOD_HASTE {
		if g.objTime > 0 && d.obj != OBJ_SURVIVE && d.obj != OBJ_DEFEND {
			g.objTime *= 0.7
		}
	}
	if d.obj != OBJ_BOSS && d.obj != OBJ_TUTORIAL && (g.floor >= 2 && (g.rnd() < 0.85 || g.cu(7)) || g.dm(DM_STORM)) {
		g.evT = 12 + g.rnd()*20
		if g.dm(DM_STORM) {
			g.evT = 6
		}
		g.evKind = g.rndN(NEV)
	}
}

// corrMul: corruption speed factor of modifiers and events
func (g *Game) modCorrMul() float64 {
	f := 1.0
	if g.cu(4) {
		f *= 1.25
	}
	switch g.door.mod {
	case MOD_GOLD:
		f *= 2
	case MOD_HASTE:
		if g.door.obj == OBJ_SURVIVE || g.objTime <= 0 {
			f *= 1.5
		}
	}
	return f
}

// modValMul: point factor of modifiers and events
func (g *Game) modValMul() float64 {
	f := 1.0
	if g.door.mod == MOD_GOLD {
		f *= 2
	}
	if g.evGold > 0 {
		f *= 2
	}
	return f
}

type crumbleCell struct {
	i int
	t float64
}

func (g *Game) levelModTick(dt float64) {
	d := g.door
	if d.obj == OBJ_BOSS || d.obj == OBJ_TUTORIAL {
		return
	}
	if len(g.crumble) > 0 {
		w := g.w
		keep := g.crumble[:0]
		for _, c := range g.crumble {
			c.t -= dt
			x, y := float64(c.i%w.W)+0.5, float64(c.i/w.W)+0.5
			if g.rnd() < 0.5 && len(g.parts) < 1400 {
				g.parts = append(g.parts, Part{x + g.rnd() - 0.5, y + 0.5, 0, 2, 0.4, 0.4, 20, 1, mats[w.mat[c.i]].col, cGrey1})
			}
			if c.t <= 0 {
				if m := w.mat[c.i]; m != EMPTY && m != BEDROCK && !mats[m].special {
					g.dropCell(c.i)
				}
				continue
			}
			keep = append(keep, c)
		}
		g.crumble = keep
	}
	g.goal2Tick(dt)
	g.dynTick(dt)
	if len(g.regrow) > 0 {
		g.regrowTick()
	}
	g.evGold -= dt
	g.evDark -= dt
	if g.evT > 0 {
		g.evT -= dt
		if g.evT <= 0 {
			g.startEvent(g.evKind)
			// more events can follow in the same level
			if g.rnd() < 0.6 || g.dm(DM_STORM) || g.cu(7) && g.rnd() < 0.8 {
				g.evT = 18 + g.rnd()*18
				if g.dm(DM_STORM) {
					g.evT = 9 + g.rnd()*6
				}
				g.evKind = g.rndN(NEV)
			}
		}
	}
	// unstable ceiling / earthquake: rock falls down near the player
	every := 0.0
	if d.mod == MOD_UNSTABLE {
		every = 2.5
	}
	if g.evQuake > 0 {
		g.evQuake -= dt
		every = 0.15
		g.shake = math.Max(g.shake, 2.5)
	}
	if every > 0 {
		g.modT += dt
		if g.modT >= every {
			g.modT = 0
			g.dropNearPlayer()
		}
	}
}

func (g *Game) startEvent(k int) {
	w := g.w
	g.toast(eventNames[k], eventCols[k])
	g.bannerEv, g.bannerEvT = eventNames[k], 2.5
	g.bannerCol = eventCols[k]
	switch k {
	case EV_BLACKOUT:
		g.evDark = 12
	case EV_SWARM:
		for n := 0; n < 4+g.floor/4; n++ {
			g.spawnEnemy(EN_BAT, 10)
		}
	case EV_QUAKE:
		g.evQuake = 3.5
		playSound(sndBoom)
	case EV_CRYSTALRAIN:
		for n := 0; n < 18; n++ {
			x := g.lx + (g.rnd()-0.5)*30
			y := g.ly - 12 - g.rnd()*10
			if w.in(int(x), int(y)) && w.mat[w.idx(int(x), int(y))] == EMPTY {
				g.falls = append(g.falls, fallObj{x, y, g.rnd() * 4, CRYSTAL})
			}
		}
	case EV_GOLDRUSH:
		g.evGold = 20
		playSound(sndCoin)
	case EV_FLOOD:
		for n, tries := 0, 0; n < 4 && tries < 200; tries++ {
			a := g.rnd() * 6.283
			r := 15 + g.rnd()*10
			x, y := int(g.lx+math.Cos(a)*r), int(g.ly+math.Sin(a)*r)
			if !w.in(x, y) {
				continue
			}
			for dy := -1; dy <= 1; dy++ {
				for dx := -1; dx <= 1; dx++ {
					g.corrupt(w.idx(x+dx, y+dy))
				}
			}
			n++
		}
		if g.time < g.corrStart {
			g.corrStart = g.time
		}
	}
}

// dropNearPlayer lets a piece of ceiling above the player come loose
func (g *Game) dropNearPlayer() {
	w := g.w
	for tries := 0; tries < 30; tries++ {
		x := int(g.lx) + g.rndN(17) - 8
		for y := int(g.ly) - 1; y > int(g.ly)-14 && y > 1; y-- {
			if !w.in(x, y) {
				break
			}
			i := w.idx(x, y)
			m := w.mat[i]
			if m == EMPTY {
				continue
			}
			if m == BEDROCK || mats[m].special || m == LAVA || m == BUMPER {
				break
			}
			if w.mat[i+w.W] == EMPTY {
				// crumbles for a moment before it falls - you can see it coming
				g.crumble = append(g.crumble, crumbleCell{i, 1.0})
				return
			}
			break
		}
	}
}

// doorBadge: small readable label on a door card (dark box, coloured frame)
func doorBadge(x, y, cw, row int, name string, col uint32) {
	tw := minI(textW(name, 1)+8, cw-8)
	bx, by := x+cw-tw-4, y+6+row*15
	fillRect(bx-1, by-1, tw+2, 13, cBlack)
	fillRect(bx, by, tw, 11, 0x14141c)
	rectLine(bx-1, by-1, tw+2, 13, readable(col))
	drawTextC(bx+tw/2, by+2, clip(name, tw-6), readable(col), 1)
}

// drawDoorDyn: living-cave badge under the modifier badge
func drawDoorDyn(x, y, cw int, dyn int, row int) {
	if dyn > 0 {
		doorBadge(x, y, cw, row, dynInfo[dyn].name, dynInfo[dyn].col)
	}
}

// drawDoorMod: modifier badge on a door card
func drawDoorMod(x, y, cw int, mod int) {
	if mod > 0 {
		doorBadge(x, y, cw, 0, modInfo[mod].name, modInfo[mod].col)
	}
}

// readable: brightens dark colours so text stays legible on black
func readable(c uint32) uint32 {
	l := 0.3*float64(cr(c)) + 0.59*float64(cg(c)) + 0.11*float64(cb(c))
	if l < 150 {
		return mix(c, cWhite, math.Min(0.6, (150-l)/200+0.15))
	}
	return c
}
