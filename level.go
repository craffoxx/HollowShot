package main

import (
	"fmt"
	"math"
	"math/rand"
)

// ---------------- objectives ----------------
const (
	OBJ_EXIT = iota
	OBJ_GOLD
	OBJ_PURGE
	OBJ_BOSS
	OBJ_POINTS
	OBJ_TIME
	OBJ_ORE
	OBJ_RUNES
	OBJ_CHESTS
	OBJ_SURVIVE
	OBJ_COMBO
	OBJ_TUTORIAL
	OBJ_VAULT
	OBJ_MERCH
	OBJ_ESCAPE
	OBJ_RISE
	OBJ_DRILL
	OBJ_HEART
	OBJ_ARENA
	OBJ_DESCENT
	OBJ_DEFEND
	OBJ_SHOTS
	OBJ_ROOMS
	NOBJ
)

var objInfo = [NOBJ]struct {
	name, goal string
	col        uint32
}{
	{"Ausgang", "Erreiche den Ausgang", cTeal},
	{"Goldader", "Zerstöre den Goldenen Pixel", cYellow},
	{"Säuberung", "Vernichte alle Fäulnisnester", cPink},
	{"Boss", "Besiege den Boss", cRedL},
	{"Punktejagd", "Erreiche die Punktzahl", cWhite},
	{"Zeitdruck", "Punktzahl vor Ablauf der Zeit", cOrange},
	{"Erzrausch", "Zerstöre Erz- und Kristallpixel", cYellow},
	{"Runenjagd", "Sammle grüne Runen", cGreen},
	{"Schatzsuche", "Öffne Truhen", cMustard},
	{"Belagerung", "Überlebe die Fäulnis", cPurple},
	{"Kettenmeister", "Halte die Kombo 2 s lang, bevor die Zeit abläuft", 0x9fe4ff},
	{"Tutorial", "Folge den Anweisungen", cYellow},
	{"Schatzkammer", "40 s plündern, ohne Ziel und ohne Fäulnis", cMustard},
	{"Versteckter Händler", "Ein Händlerbesuch - die Ebene wird übersprungen", cPink},
	{"Flucht", "Die Höhle stürzt ein - grab dich nach oben zum Ausgang", 0xc0a070},
	{"Lavaflut", "Lava steigt von unten - erreiche den Ausgang oben", cOrange},
	{"Bohrmaschine", "Räum der Maschine den Weg frei bis in die Tiefe", 0xd8a030},
	{"Herz der Höhle", "Zerstöre das Kristallherz - es heilt sich selbst", 0xff3a70},
	{"Arena", "Besiege 3 Wellen von Höhlenbewohnern", cRedL},
	{"Abstieg", "Grab dich durch harte Schichten bis zum Ausgang ganz unten", 0x9a8a70},
	{"Verteidigung", "Beschütze den Kristall vor den anstürmenden Gegnern", 0x6ac8ff},
	{"Präzision", "Triff alle Zielkristalle - die Kugeln sind abgezählt", 0xf0d070},
	{"Kammern", "Finde in jeder Kammer den Schalter, der das nächste Tor öffnet", 0xb0a890},
}

// objective goal values for a level. Goals scale with the field size and the
// depth bonus on pixel values, plus a steady extra ramp, so later levels are
// never relatively easier - and keep getting harder in endless mode.
func objNeed(obj, lvl int, g *Game) float64 {
	L := float64(lvl - 1)
	A := levelAreaX(lvl)
	// points: polynomial plus a steady percentage (4,000 at level 1),
	// still growing about 5% per level in endless mode
	pts := 4000 * math.Pow(1+0.3*L, 1.45) * deepGrowth(1.025, lvl, 101, 0.02)
	switch obj {
	case OBJ_POINTS:
		return math.Round(pts/100) * 100
	case OBJ_TIME:
		return math.Round(pts*0.5/100) * 100
	case OBJ_ORE:
		// counting goals grow gently and have caps - in endless mode the
		// pressure comes from tougher rock, corruption and bosses instead
		return math.Round(70 * math.Pow(A, 0.95) * (1 + 0.012*L))
	case OBJ_RUNES:
		return math.Min(40, math.Round(4*math.Pow(A, 0.45)*(1+0.012*L)))
	case OBJ_CHESTS:
		return math.Min(18, math.Round(2*math.Pow(A, 0.4)*(1+0.012*L)))
	case OBJ_SURVIVE:
		return math.Round(math.Min(60*math.Pow(1.04, L), 180))
	case OBJ_COMBO:
		return math.Round(math.Min(1.15+0.035*L, g.mods.maxMult*0.85)*100) / 100
	}
	return 0
}

const comboHoldNeed = 2.0

// comboLimit: time window of the combo objective
func comboLimit(lvl int) float64 { return 120 + 0.5*float64(lvl) }

// comboPixelsNeeded: rough number of pixels that must still be destroyed to
// build the required multiplier up from scratch (rate x build-up time)
func (g *Game) comboPixelsNeeded() int {
	tau := 1.5 + g.mods.combo
	rate := math.Max(0, g.objNeed-g.mods.startMult) * 170 / math.Max(0.1, g.mods.multGain) // pixels per second
	return int(rate * (3*tau + comboHoldNeed))
}

// comboPixelsLeft: destructible pixels still in the level
func (g *Game) comboPixelsLeft() int {
	n := 0
	for _, m := range g.w.mat {
		if m != EMPTY && m != BEDROCK {
			n++
		}
	}
	return n
}

// depthVal: pixels are worth more the deeper you go
func depthVal(lvl int) float64 { return deepGrowth(1.06, lvl, 61, 0.03) }

// timeLimit for the time-pressure objective
func timeLimit(lvl int) float64 { return 68 + 0.5*float64(lvl) }

// ---------------- level rewards ----------------
const (
	R_MULT = iota
	R_POINTS
	R_DMG
	R_LIFE
	R_SPEED
	R_SHARDS
	R_COMBO
	R_UPG
	R_RELIC
	R_HEAL
	NR
)

var rewardInfo = [NR]struct {
	name, desc string
	col        uint32
}{
	{"Multiplikator", "+0.5 max. Multiplikator", 0x9fe4ff},
	{"Punktesegen", "+15% Punkte", cYellow},
	{"Wucht", "+20% Schaden für alle Kugeln", cRedL},
	{"Ausdauer", "+30% Lebensdauer für alle Kugeln", cPink},
	{"Tempo", "+15% Kugeltempo und Feuerrate", 0x9fe4ff},
	{"Splitterbeutel", "Eine Handvoll Splitter", cPink},
	{"Kettenglück", "Kombo hält 0.4s länger", cGreen},
	{"Schmiede", "+1 Stufe für zwei Kugeln", cOrange},
	{"Artefakt", "Wähle 1 von 3 Artefakten", cPurple},
	{"Rast", "+1 Herz", cRedL},
}

type Door struct {
	obj, biome      int
	reward, reward2 int
	elite           bool
	mod             int
	dyn             int // living cave (DYN_*)
}

var actBiomes = [4][2]int{{0, 2}, {1, 3}, {4, 3}, {5, 4}}
var bossBiome = [4]int{0, 1, 4, 5}

func (g *Game) offerDoors() {
	g.dailySeed(1)
	next := g.floor + 1
	act := ((next - 1) / 5) % 4 // biomes cycle in endless mode
	g.doors = nil
	if next%5 == 0 {
		g.bossKind = g.pickBoss(next)
		g.doors = []Door{{OBJ_BOSS, bossBiome[act], R_HEAL, -1, false, 0, 0}}
	} else {
		used := map[int]bool{}
		pickR := func() int {
			for tries := 0; tries < 50; tries++ {
				r := rand.Intn(NR)
				if used[r] || (r == R_HEAL && g.hearts >= g.maxHearts) {
					continue
				}
				used[r] = true
				return r
			}
			return R_SHARDS
		}
		pool := []int{OBJ_EXIT, OBJ_GOLD, OBJ_PURGE, OBJ_POINTS, OBJ_TIME, OBJ_ORE, OBJ_RUNES, OBJ_CHESTS, OBJ_SURVIVE, OBJ_COMBO, OBJ_ESCAPE, OBJ_RISE, OBJ_DRILL, OBJ_HEART, OBJ_DESCENT, OBJ_DEFEND, OBJ_SHOTS, OBJ_ROOMS}
		if next < 4 {
			pool = pool[:10] // the new goals start from level 4
		}
		rand.Shuffle(len(pool), func(a, b int) { pool[a], pool[b] = pool[b], pool[a] })
		for k := 0; k < 3; k++ {
			d := Door{obj: pool[k], biome: actBiomes[act][rand.Intn(2)], reward: pickR(), reward2: -1}
			if next >= 3 && rand.Float64() < math.Min(0.45, 0.1+0.02*float64(next)) {
				d.elite = true
				d.reward2 = pickR()
			}
			g.doors = append(g.doors, d)
		}
		g.decorateDoors(pickR)
	}
	g.st = ST_DOORS
	g.lockInput()
	g.saveRun()
}

// afterLevel: merchant appears in addition to the path choice
func (g *Game) afterLevel() {
	next := g.floor + 1
	if g.floor > 0 && (next%5 == 0 || (g.floor%2 == 0 && rand.Float64() < 0.22)) {
		g.openShop(g.offerDoors)
		return
	}
	g.offerDoors()
}

func (g *Game) pickDoor(k int) {
	if k < 0 || k >= len(g.doors) {
		return
	}
	if g.doors[k].obj == OBJ_MERCH {
		g.noMerch = true
		playSound(sndPick)
		g.openShop(g.offerDoors)
		return
	}
	g.door = g.doors[k]
	g.floor++
	playSound(sndPick)
	g.loadLevel()
	g.st = ST_PLAY
}

func (g *Game) applyReward(r int) int {
	ri := rewardInfo[r]
	msg := "Belohnung: " + ri.name
	switch r {
	case R_MULT, R_POINTS, R_DMG, R_LIFE, R_SPEED, R_COMBO:
		g.perm[r]++
		g.recalc()
	case R_SHARDS:
		n := 20 + g.floor*2
		g.splitters += n
		msg = fmt.Sprintf("Belohnung: +%d Splitter", n)
	case R_UPG:
		for n := 0; n < 2; n++ {
			var up []int
			for k, sl := range g.loadout {
				if sl.lvl < 5 {
					up = append(up, k)
				}
			}
			if len(up) > 0 {
				g.loadout[up[rand.Intn(len(up))]].lvl++
			}
		}
	case R_RELIC:
		return 1
	case R_HEAL:
		if g.hearts < g.maxHearts {
			g.hearts++
		} else {
			g.splitters += 10
		}
	}
	g.toast(msg, ri.col)
	return 0
}

// permanent level rewards, re-applied by recalc
func (g *Game) permEffect(r int) {
	m := &g.mods
	switch r {
	case R_MULT:
		m.maxMult += 0.5
	case R_POINTS:
		m.points += 0.15
	case R_DMG:
		m.dmg += 0.2
	case R_LIFE:
		m.life += 0.3
	case R_SPEED:
		m.speed += 0.15
		m.rate *= 0.87
	case R_COMBO:
		m.combo += 0.4
	}
}

// target returns the world position the current objective points at
func (g *Game) target() (float64, float64, bool) {
	w := g.w
	nearest := func(list [][2]int, m uint8, off float64) (float64, float64, bool) {
		best, bd := -1, 1e18
		for k, p := range list {
			if w.mat[w.idx(p[0], p[1])] != m {
				continue
			}
			d := math.Hypot(float64(p[0])-g.lx, float64(p[1])-g.ly)
			if d < bd {
				bd, best = d, k
			}
		}
		if best < 0 {
			return 0, 0, false
		}
		return float64(list[best][0]) + off, float64(list[best][1]) + off, true
	}
	if x, y, ok := g.goal2Target(); ok {
		return x, y, true
	}
	switch g.door.obj {
	case OBJ_EXIT:
		return float64(w.ex) + 0.5, float64(w.ey) + 0.5, true
	case OBJ_GOLD:
		return float64(w.gx) + 0.5, float64(w.gy) + 0.5, true
	case OBJ_PURGE:
		return nearest(w.nestPos, NEST, 1)
	case OBJ_RUNES:
		return nearest(w.runePos, UPGRADE, 1)
	case OBJ_CHESTS:
		return nearest(w.chestPos, CHESTCORE, 1)
	case OBJ_BOSS:
		if g.boss != nil {
			return g.boss.x, g.boss.y, true
		}
	}
	return 0, 0, false
}

// objective progress 0..1 and a short status text
func (g *Game) objProgress() (float64, string) {
	need := g.objNeed
	if p, s, ok := g.goal2Progress(); ok {
		return p, s
	}
	switch g.door.obj {
	case OBJ_POINTS:
		return g.score / need, fmt.Sprintf("%s / %s", fmtNum(g.score), fmtNum(need))
	case OBJ_TIME:
		return g.score / need, fmt.Sprintf("%s / %s  %ds", fmtNum(g.score), fmtNum(need), int(math.Max(0, g.objTime)))
	case OBJ_ORE, OBJ_RUNES, OBJ_CHESTS:
		return float64(g.objCount) / need, fmt.Sprintf("%d / %.0f", g.objCount, need)
	case OBJ_SURVIVE:
		return 1 - g.objTime/need, fmt.Sprintf("noch %ds", int(math.Max(0, g.objTime)))
	case OBJ_COMBO:
		return math.Min(1, g.mult/need) * (0.5 + 0.5*g.comboHold/comboHoldNeed), fmt.Sprintf("x%.1f / x%.1f · %.1fs halten · %ds", g.mult, need, math.Max(0, comboHoldNeed-g.comboHold), int(math.Max(0, g.objTime)))
	case OBJ_GOLD:
		return 1 - g.goldHP/g.goldMax, "Goldader knacken"
	case OBJ_VAULT:
		return 1 - g.objTime/40, fmt.Sprintf("Plündern! noch %ds", int(math.Max(0, g.objTime)))
	case OBJ_TUTORIAL:
		if g.tut != nil {
			return float64(g.tut.step) / float64(len(tutSteps)-1), fmt.Sprintf("Schritt %d / %d", g.tut.step+1, len(tutSteps))
		}
	case OBJ_PURGE:
		return float64(g.w.nests-g.nestsLeft) / math.Max(1, float64(g.w.nests)), fmt.Sprintf("Nester %d / %d", g.w.nests-g.nestsLeft, g.w.nests)
	case OBJ_EXIT:
		x, y, _ := g.target()
		d := math.Hypot(x-g.lx, y-g.ly)
		return 1 - math.Min(d/float64(g.w.H), 1), fmt.Sprintf("noch %.0f Felder", math.Max(0, d-4))
	case OBJ_BOSS:
		if g.boss != nil {
			return 1 - g.boss.hp/g.boss.max, ""
		}
	}
	return 0, ""
}

// checkObjective runs every frame
func (g *Game) checkObjective(dt float64) {
	g.goal2Check(dt)
	switch g.door.obj {
	case OBJ_POINTS:
		if g.score >= g.objNeed {
			g.levelComplete()
		}
	case OBJ_VAULT:
		g.objTime -= dt
		if g.objTime <= 0 {
			g.levelComplete()
		}
	case OBJ_TIME:
		g.objTime -= dt
		if g.score >= g.objNeed {
			g.levelComplete()
		} else if g.objTime <= 0 {
			g.objTime = 45
			g.hurt("Zeit abgelaufen! +45 Sekunden")
		}
	case OBJ_ORE, OBJ_RUNES, OBJ_CHESTS:
		if float64(g.objCount) >= g.objNeed {
			g.levelComplete()
		}
	case OBJ_SURVIVE:
		g.objTime -= dt
		if g.objTime <= 0 {
			g.levelComplete()
		}
	case OBJ_TUTORIAL:
		g.tutUpdate(dt)
	case OBJ_COMBO:
		// the multiplier has to be held for a moment
		if g.mult >= g.objNeed {
			g.comboHold += dt
			if g.comboHold >= comboHoldNeed {
				g.levelComplete()
				return
			}
		} else {
			g.comboHold = math.Max(0, g.comboHold-dt*2)
		}
		// failing: the time runs out, or there are not enough pixels left to
		// ever reach the multiplier - both cost a heart
		g.objTime -= dt
		g.comboCheckT -= dt
		if g.comboCheckT <= 0 {
			g.comboCheckT = 1
			if g.comboPixelsLeft() < g.comboPixelsNeeded() {
				g.objTime = 45
				g.comboHold = 0
				n := g.fillRock(g.lx, g.ly, 1000, 4)
				g.shake = 6
				playSound(sndRoar)
				g.toast(fmt.Sprintf("Die Höhle wächst nach (%d Pixel)", n), cGrey3)
				g.invuln = 0
				if g.hurt("Kombo unerreichbar - zu wenig Pixel übrig!") {
					return
				}
			}
		}
		if g.objTime <= 0 {
			g.objTime = 45
			g.invuln = 0
			g.hurt("Zeit abgelaufen! +45 Sekunden")
		}
	case OBJ_EXIT:
		w := g.w
		if math.Hypot(g.lx-float64(w.ex)-0.5, g.ly-float64(w.ey)-0.5) < 4 {
			g.levelComplete()
		}
	}
}
