package main

import (
	"fmt"
	"math"
	"math/rand"
)

type State int

const (
	ST_TITLE State = iota
	ST_PLAY
	ST_REWARD
	ST_PAUSE
	ST_OVER
	ST_WIN
	ST_SHOP
	ST_HELP
	ST_DOORS
	ST_SWAP
	ST_MERCHANT
	ST_INV
	ST_BOOK
	ST_SETTINGS
	ST_LB
	ST_PROFILE
	ST_SLOTS
)

const totalLevels = 20

type Mods struct {
	dmg, life, multi, corr, chain, crit, speed, rate float64
	boss, status, expl, split                        float64
	points, maxMult, multGain, startMult, combo, ore float64
	typeDmg                                          [NB]float64
	dashMul                                          float64
	sight, maxBalls, hearts                          int
}

type Slot struct {
	v   *BallVar
	lvl int
	evo bool // evolved into its stronger form (v1.21)
}

const maxSlots = 3

// Part: generic particle (colour fades c -> c2)
type Part struct {
	x, y, vx, vy, life, max, grav, size float64
	c, c2                               uint32
}
type LineFx struct {
	pts       []float64
	c, c2     uint32
	w         int
	life, max float64
}
type Ring struct {
	x, y, r, life, max float64
	c                  uint32
	kind               int // 0 explosion, 1 shockwave ring, 2 frost ring
}
type Toast struct {
	text string
	c    uint32
	life float64
}
type Card struct {
	title, sub, desc string
	col              uint32
	ball             int // base type for the icon, -1 if artifact
	rarity           int
	apply            func()
	bv               *BallVar  // icon: this ball
	art              *Artifact // icon: this artifact
}
type pend struct {
	i   int
	amt float64
}
type pendE struct{ x, y, r, d float64 }

type Game struct {
	st                State
	w                 *World
	floor             int // current level 1..totalLevels
	bi                int // biome index
	door              Door
	doors             []Door
	score, totalScore float64
	mult, bestMult    float64
	comboN            int
	comboT            float64
	recent            float64
	objNeed, objTime  float64
	objCount          int
	hearts, maxHearts int
	invuln            float64
	balls             []*Ball
	lx, ly            float64
	camX, camY, zoom  float64
	loadout           []Slot
	sel               int
	arts              []ArtStack
	perm              [NR]int
	extraHearts       int
	splitters         int
	swapBall          *BallVar
	swapArt           *Artifact
	swapPrev          State
	swapAfter         func()
	offers            []Offer
	shopAfter         func()
	shopMsg           string
	shopMsgUntil      float64
	shopMsgCol        uint32
	shopDone          bool
	foundB, foundA    map[int]bool
	bookTab, bookPage int
	bookRet, invRet   State
	set               *Settings
	setRet            State
	setTab, bindWait  int
	bindSkip          bool
	dirtySet          bool
	negCache          int
	parCache          int
	valMul, critAdd   float64
	bonus             [NBON]float64
	pendBonus         int
	mods              Mods
	time              float64
	lbScroll          int
	corrStart         float64
	corrOn            bool
	corrN             int
	depthV            float64
	comboHold         float64
	comboCheckT       float64
	corrCompT         float64
	corrAcc           float64
	corrSeedT         float64
	goldHP, goldMax   float64
	nestsLeft         int
	boss              *Boss
	projs             []Proj
	hazards           []Hazard
	spawnQ            []*Ball
	rs                relicState
	inBallLoop        bool
	runSaved          *RunSave
	confirmNew        bool
	revived           bool
	forgeCat          int
	pixCount          int
	pixCountW         *World
	falls             []fallObj
	bioT, gravT       float64
	gravDir           int
	dug               []int
	screeT, portalCD  float64
	fossilT           float64
	fossilDone        bool
	fossilBroken      bool
	evT, evGold       float64
	evQuake, modT     float64
	evKind            int
	noMerch           bool
	bannerEv          string
	dynT, windA       float64
	gravDirB, floodY  float64
	coreHP, defendT   float64
	shotsLeft         int
	regrow            []regrowCell
	bannerEvT         float64
	lavaY, lavaT      float64
	drillX, drillY    float64
	drillHP, drillT   float64
	drillStuck        bool
	heartT            float64
	crumble           []crumbleCell
	hitstop, slowmo   float64
	hitstopNext       float64
	boomsFrame        int
	slot              slotState
	quitArm           float64
	bossDmgAcc        float64
	bossDmgT          float64
	floats            []floatText
	comboCallAt       float64
	bannerCol         uint32
	critFloatT        float64
	notesOpen         bool
	daily, weekly     bool
	dailyMod2         int
	dailyDay          int
	dailyMod          int
	ups               map[string]int
	achPop            []string
	achT, achTick     float64
	lvlT              float64
	lvlHurt           bool
	achInit           bool
	curse             int
	bossFightT        float64
	padOn             bool
	padMx, padMy      int
	padFx, padFy      float64
	padAim, padWheel  float64
	synOn             map[int]bool
	dmgBy             map[*BallVar]float64
	path              []pathStep
	traps             []Trap
	demo              *demoState
	idleT             float64
	idleIn            int
	evDark            float64
	dev               devState
	cheated           bool
	devHearts         int
	enemies           []*Enemy
	enemyT            float64
	arenaWave         int
	noRunSave         bool
	slingNow          bool
	pendShots         []pendShot
	objDone           bool
	banner            float64
	fireCD            float64
	statusAcc         float64
	parts             []Part
	lines             []LineFx
	rings             []Ring
	toasts            []Toast
	cards             []Card
	cardTitle         string
	cardSub           string
	afterCards        func()
	shake             float64
	pendD             []pend
	pendX             []pendE
	mined, shots      int
	chests, bossKills int
	bossKind          int
	bossSeen          map[int]bool
	endless           bool
	tut               *Tutorial
	lastHurt          string
	deathLine         string
	heat, heatSnd     float64
	ghostRec          map[int][]int16
	ghostT            float64
	luckN             map[uintptr]int
	evoPending        []int
	resonance         [NTAG]int
	water             bool
	waterT            float64
	lockUntil         float64 // click protection after a level
	needRelease       bool
	delStep           int
	sellArmed         int
	nameEdit          string
	lbSent            bool
	rerolls           int
	boughtHeal        bool
	boughtCrystal     bool
	sellArmT          float64
	pvx, pvy          float64 // player velocity
	onGround          bool
	facing            int
	walkAnim          float64
	dashT, dashCD     float64
	dashDX, dashDY    float64
	runTime           float64
	meta              Meta
	lastSouls         int
	dragging          bool
	dragX, dragY      int
	dragCX, dragCY    float64
	aiming            bool
	aimSX, aimSY      int
	recoil            float64
	lm                []float32
	lmW, lmH          int
	vign              []float32
	ttime             float64
	boomCD            float64
	goldFlash         float64
	hurtFlash         float64
	won               bool
	floaters          []Floater
}

func newGame() *Game {
	g := &Game{st: ST_TITLE, zoom: 8, valMul: 1, pendBonus: -1, sellArmed: -1}
	if len(ballCatalog) == 0 {
		buildBallCatalog()
		buildRelicCatalog()
	}
	g.loadMeta()
	g.initFound()
	g.runSaved = loadRunInfo()
	g.zoom = float64(g.set.Zoom)
	return g
}

const jumpRange = 20

func (g *Game) maxBalls() int {
	n := 10 + g.mods.maxBalls // Seelenschmiede "Kugelvorrat"
	if g.dev.rapid {
		n = 60
	}
	if g.bon(BON_FLUT) {
		n += 6
	}
	if g.door.mod == MOD_SINGLE {
		return 3
	}
	return maxi(2, n)
}

// rootBalls counts fired balls (split pieces don't block new shots)
func (g *Game) rootBalls() int {
	n := 0
	for _, b := range g.balls {
		if !b.child {
			n++
		}
	}
	return n
}

func (g *Game) luck() float64 { return 0.15 * float64(g.ups["luck"]) }
func (g *Game) act() int      { return (g.floor - 1) / 5 }

func (g *Game) toast(s string, c uint32) {
	g.toasts = append(g.toasts, Toast{s, c, 3.2})
	if len(g.toasts) > 5 {
		g.toasts = g.toasts[1:]
	}
}

// ---------------- run setup ----------------
func (g *Game) newRun() {
	if g.daily {
		g.ups = map[string]int{}
	} else {
		g.ups = g.meta.Up
	}
	m := g.ups
	g.curse = 0
	if !g.daily {
		g.curse = clampi(g.meta.Curse, 0, g.meta.CurseMax)
	}
	g.loadout = []Slot{{ballCatalog[B_BASIC], 1, false}}
	g.markBall(ballCatalog[B_BASIC])
	for k := 0; k < minI(m["arsenal"], maxSlots-1); k++ {
		g.addBall(randomBallOf(rollRarity(0)), false)
	}
	g.sel = 0
	g.arts = nil
	g.perm = [NR]int{}
	g.extraHearts = 0
	g.splitters = 15 + 5*m["gold"]
	if g.cu(3) {
		g.splitters -= 10
	}
	g.shopDone = false
	g.bonus = [NBON]float64{}
	g.pendBonus = -1
	g.floor = 0
	g.totalScore = 0
	if l := m["relic"]; l > 0 {
		owned := map[int]bool{quiverArt.id: true}
		if a := randomArtOf(minI(l, RAR_EPIC), owned); a != nil {
			g.gainArtifact(a)
		}
	}
	g.hearts = 99
	g.recalc()
	g.hearts = g.maxHearts
	g.mined, g.shots, g.chests, g.bossKills, g.runTime = 0, 0, 0, 0, 0
	g.dmgBy, g.path = map[*BallVar]float64{}, nil
	g.cheated, g.devHearts = false, 0
	g.ghostRec = map[int][]int16{}
	g.won = false
	g.endless = false
	g.rerolls = 0
	g.revived = false
	g.bossSeen = map[int]bool{}
	g.bossKind = -1
	g.w = nil
	g.offerDoors()
}

func (g *Game) loadLevel() {
	g.hitstop, g.slowmo = 0, 0 // nothing of the last fight carries over
	d := g.door
	g.bi = d.biome
	lvl := g.floor
	g.dailySeed(2)
	g.luckN = nil // fair luck restarts with every level
	g.water = false
	g.lvlT, g.lvlHurt, g.bossFightT = 0, false, 0
	if d.obj == OBJ_BOSS || d.obj == OBJ_ARENA {
		g.w = genArena(g.bi, lvl)
	} else if d.obj == OBJ_TUTORIAL {
		g.w = genTutorial()
		g.objNeed = 0
	} else {
		W, H := levelDims(lvl)
		g.w = genWorld(g.bi, lvl, W, H, d.obj, d.elite)
		g.objNeed = objNeed(d.obj, lvl, g)
		if d.obj == OBJ_ORE {
			n := 0
			for _, m := range g.w.mat {
				if m == ORE || m == CRYSTAL {
					n++
				}
			}
			g.objNeed = math.Max(10, math.Min(g.objNeed, math.Round(float64(n)*0.4)))
		}
	}
	w := g.w
	g.balls, g.parts, g.lines, g.rings, g.projs, g.hazards = nil, nil, nil, nil, nil, nil
	g.falls, g.gravDir, g.gravT, g.bioT, g.dug = nil, 0, 10, 0, nil
	g.fossilDone, g.fossilBroken = false, false
	g.crumble = nil
	g.pendD, g.pendX = nil, nil
	g.boss = nil
	g.objDone = false
	g.lx, g.ly = float64(w.sx)+0.5, float64(w.sy)+0.5
	g.pvx, g.pvy, g.onGround, g.facing, g.walkAnim = 0, 0, false, 1, 0
	g.camX, g.camY = g.lx, g.ly-2
	g.time = 0
	g.corrOn, g.corrAcc, g.corrSeedT = false, 0, 20
	g.score, g.comboN, g.comboT, g.objCount, g.recent = 0, 0, 0, 0, 0
	g.mult, g.bestMult = g.mods.startMult, g.mods.startMult
	g.objTime = 0
	g.comboHold = 0
	g.depthV = depthVal(lvl)
	switch d.obj {
	case OBJ_TIME:
		g.objTime = timeLimit(lvl)
	case OBJ_SURVIVE:
		g.objTime = g.objNeed
	case OBJ_COMBO:
		g.objTime = comboLimit(lvl)
	}
	g.comboCheckT = 1
	switch d.obj {
	case OBJ_PURGE, OBJ_SURVIVE:
		g.corrStart = 3
	case OBJ_BOSS, OBJ_TUTORIAL:
		g.corrStart = 1e9
	default:
		g.corrStart = math.Max(10, 34-1.5*float64(lvl))
	}
	g.goldMax = 80 * math.Pow(1.2, math.Min(float64(lvl-1), 20)) * deepGrowth(1.06, maxi(1, lvl-20), 41, 0.03)
	g.goldHP = g.goldMax
	g.nestsLeft = w.nests
	for i := range w.col {
		g.paint(i)
	}
	g.reveal(int(g.lx), int(g.ly), 14)
	if d.obj == OBJ_BOSS {
		g.spawnBoss()
		if g.hearts < g.maxHearts {
			g.hearts++
			g.toast("Du sammelst Kraft für den Kampf: +1 Herz", cRedL)
		}
	}
	g.banner = 3.5
	g.bonus = [NBON]float64{}
	if g.pendBonus >= 0 {
		g.addBonus(g.pendBonus, 40)
		g.pendBonus = -1
	}
	g.goal2Start()
	g.regrow = nil
	g.relicLevelStart()
	g.evDark = 0
	g.levelModStart()
	g.placeTraps()
	if dc := g.depthCurse(); dc > 0 && g.floor%10 == 1 {
		g.bannerEv, g.bannerEvT, g.bannerCol = "TIEFENFLUCH "+roman(dc), 3, 0xc050f0
		g.toast(fmt.Sprintf("Tiefenfluch %s: Bosse +%d%% Leben, Gegner schneller", roman(dc), 15*dc), 0xc050f0)
	}
	g.spawnLevelEnemies()
	if d.obj == OBJ_ARENA {
		g.corrStart = 1e9
	}
}

func (g *Game) artCards(n, minRar int) []Card {
	var out []Card
	used := map[int]bool{}
	for k := 0; k < n*4 && len(out) < n; k++ {
		r := maxi(rollRarity(g.luck()), minRar)
		owned := map[int]bool{}
		for _, st := range g.arts {
			owned[st.a.id] = true
		}
		a := randomArtOf(r, owned)
		if a == nil || used[a.id] {
			continue
		}
		used[a.id] = true
		aa := a
		out = append(out, Card{title: a.name, sub: "Artefakt · " + rarInfo[a.rarity].name, desc: a.desc(), col: rarInfo[a.rarity].col, ball: -1, rarity: a.rarity, art: aa, apply: func() { g.gainArtifact(aa) }})
	}
	if len(out) == 0 {
		out = append(out, Card{title: "Splitterhaufen", sub: "Schatz", desc: "+25 Splitter", col: cPink, ball: -1, apply: func() { g.splitters += 25 }})
	}
	return out
}

func (g *Game) ballCards(n int) []Card {
	var out []Card
	used := map[int]bool{}
	for k := 0; k < n*4 && len(out) < n; k++ {
		v := randomBallOf(rollRarity(g.luck()))
		if used[v.id] {
			continue
		}
		used[v.id] = true
		vv := v
		sub := "Kugel · " + rarInfo[v.rarity].name
		if len(g.loadout) >= maxSlots {
			sub += " (ersetzt Slot " + fmt.Sprint(g.sel+1) + ")"
		}
		out = append(out, Card{title: v.name, sub: sub, desc: v.desc(), col: rarInfo[v.rarity].col, ball: v.base, rarity: v.rarity, bv: vv, apply: func() { g.addBall(vv, true) }})
	}
	return out
}

func (g *Game) levelComplete() {
	g.dailySeed(3) // same rewards for everyone in the daily run
	if g.objDone || g.st != ST_PLAY || g.door.obj == OBJ_TUTORIAL {
		return
	}
	g.objDone = true
	g.path = append(g.path, pathStep{g.door.obj, g.bi, g.lvlT, true})
	g.relicLevelDone()
	g.tokenDrop()
	g.checkAch(EV_LEVEL)
	playSound(sndClear)
	g.balls, g.projs, g.hazards = nil, nil, nil
	g.spark(g.lx, g.ly, cYellow, 30)
	type cardSet struct {
		t, sub string
		c      []Card
	}
	var sets []cardSet
	for _, r := range []int{g.door.reward, g.door.reward2} {
		if r < 0 {
			continue
		}
		switch g.applyReward(r) {
		case 1:
			sets = append(sets, cardSet{"Belohnung: Artefakt", "Wähle ein Artefakt", g.artCards(3, RAR_COMMON)})
		}
	}
	if g.door.obj != OBJ_BOSS && rand.Float64() < 0.4 {
		bc := g.ballCards(3)
		bc = append(bc, Card{title: "Überspringen", sub: "Keine Kugel", desc: "+5 Splitter", col: cGrey3, ball: -1, apply: func() { g.splitters += 5 }})
		sets = append(sets, cardSet{"Kugel gefunden!", "Wähle eine Kugel oder überspringe", bc})
	}
	if g.door.obj == OBJ_BOSS {
		g.bossKills++
		g.splitters += 3 * g.ups["bounty"]
		g.relicBossKill()
		g.recalc()
		g.hearts = g.maxHearts
		sets = append(sets, cardSet{"Boss-Segen", "Ein mächtiges Artefakt als Lohn", g.artCards(3, RAR_EPIC)})
		g.splitters += 40 + 10*g.act()
		g.pendBonus = rand.Intn(NBON)
	} else if g.door.elite {
		g.pendBonus = rand.Intn(NBON)
	}
	if g.daily && g.floor == totalLevels {
		g.won = true
	}
	finalChoice := g.floor == totalLevels && !g.endless && !g.daily
	if finalChoice {
		sets = append(sets, cardSet{"DER GIPFEL IST ERREICHT", "Beenden oder in die Unendlichkeit hinabsteigen?", []Card{
			{title: "Unendlichkeit", sub: "Endlosmodus", desc: "Spiel endlos weiter. Neue Bosse, alle 10 Stufen ein ultimativer Endboss", col: cPurple, ball: -1, apply: func() {
				g.endless = true
				// the run up to stage 20 also counts for the normal board
				if g.meta.Name != "" {
					lbSubmit(g.meta.Name, g.totalScore, g.floor, 0, g.myCC(), g.prof())
				}
			}},
			{title: "Run beenden", sub: "Sieg", desc: "Beende den Run als Sieger (+120 Seelen)", col: cYellow, ball: -1, apply: func() { g.won = true }},
		}})
	}
	g.saveMeta()
	if sp := 3 + int(g.mods.split); sp > 0 {
		g.splitters += sp
	}
	dailyWin := g.daily && g.won // daily/weekly runs end at the summit
	if len(sets) == 0 {
		if dailyWin {
			g.endRun()
		} else {
			g.afterLevel()
		}
		return
	}
	for k, cs := range sets {
		var after func()
		if k == len(sets)-1 {
			after = g.afterLevel
			if finalChoice || dailyWin {
				after = func() {
					if g.won {
						g.endRun()
					} else {
						g.afterLevel()
					}
				}
			}
		}
		g.showCards(cs.t, cs.sub, cs.c, after)
	}
}

// ---------------- cells ----------------
func (g *Game) paint(i int) {
	w := g.w
	x, y := i%w.W, i/w.W
	m := w.mat[i]
	sh := int(w.noise[(y&^3)*w.W+(x&^3)]) & 3
	v := patterns[matPat[m]][(y+sh)&3][(x+sh)&3] - '0'
	pk := g.set.Pack
	if pk == 6 {
		v = 0
	}
	if w.rev[i] == 0 {
		var c uint32
		switch {
		case m == EMPTY:
			c = 0x0c0c0c
		case mats[m].special:
			c = mix(0x121212, w.tex[m][1], 0.45)
		case m == BEDROCK:
			c = 0x0c0c0c
		default:
			c = mix(0x151515, w.tex[m][1], 0.12)
		}
		if pk != 0 {
			c = scaleC(packColor(c, pk, m == EMPTY), 0.6)
		}
		w.col[i] = c
		return
	}
	if m == EMPTY {
		c := w.bg
		if (x%6 == 0 && y%6 == 3) || (x%6 == 3 && y%6 == 0) {
			c = shade(c, 8)
		}
		w.col[i] = packColor(c, pk, true)
		return
	}
	defer func() { w.col[i] = packColor(w.col[i], pk, false) }()
	c := w.tex[m][v]
	if mh := mats[m].hp * w.hpMult; mh > 0 && m != GOLDEN && float64(w.hp[i]) < mh*0.45 && v != 2 {
		c = w.tex[m][2]
	}
	if w.frozen[i] != 0 {
		c = mix(c, 0xd8f6ff, 0.65)
	}
	if w.poison[i] > 0 {
		if v == 2 {
			c = 0x3a9a20
		} else {
			c = 0x8af04a
		}
	}
	if w.burn[i] > 0 {
		c = []uint32{0xff8a3a, 0xffd040, 0xff4a20}[g.rndN(3)]
	}
	w.col[i] = c
}

func (g *Game) reveal(cx, cy, r int) {
	w := g.w
	for dy := -r; dy <= r; dy++ {
		y := cy + dy
		if y < 0 || y >= w.H {
			continue
		}
		for dx := -r; dx <= r; dx++ {
			x := cx + dx
			if x < 0 || x >= w.W || dx*dx+dy*dy > r*r {
				continue
			}
			i := y*w.W + x
			if w.rev[i] == 0 {
				w.rev[i] = 1
				g.paint(i)
			}
		}
	}
}

func (g *Game) damage(i int, amt float64) {
	w := g.w
	if i < 0 || i >= len(w.mat) {
		return
	}
	m := w.mat[i]
	if m == EMPTY || m == BEDROCK || m == BUMPER || m == DOORW {
		return
	}
	if m == LAVA {
		g.coolLava(i)
		return
	}
	if m == WATER {
		return
	}
	if m == GOLDEN {
		g.goldHP -= amt * 0.5
		g.goldFlash = 0.15
		if g.rnd() < 0.3 {
			g.burst(float64(i%w.W)+0.5, float64(i/w.W)+0.5, 3, cYellow, cWhite, 14, 10, 0.5, 2)
		}
		if g.goldHP <= 0 {
			g.levelComplete()
		}
		return
	}
	if w.frozen[i] != 0 {
		amt *= 3
	}
	if c := g.mods.crit + g.critAdd; c > 0 && g.rnd() < c {
		amt *= 3
		g.relicCrit(i)
		if g.critFloatT < g.time {
			g.critFloatT = g.time + 0.15
			g.addFloat(float64(i%w.W)+0.5, float64(i/w.W), "KRIT!", cOrange, false)
		}
	}
	if m == HEARTC {
		g.heartT = 0 // the heart only heals while you leave it alone
	}
	w.hp[i] -= float32(amt)
	if w.hp[i] <= 0 {
		g.destroy(i)
	} else if w.rev[i] != 0 {
		g.paint(i)
	}
}

func (g *Game) floorMult() float64 { return 1 + 0.07*float64(g.floor-1) }

func (g *Game) destroy(i int) {
	w := g.w
	m := w.mat[i]
	if g.door.mod == MOD_REGROW && !mats[m].special && m != BEDROCK && len(g.regrow) < 4000 {
		g.regrow = append(g.regrow, regrowCell{i, int(m), g.time})
	}
	x, y := i%w.W, i/w.W
	// points: material value x combo multiplier x bonuses
	pv := mats[m].val * g.mult * (1 + g.mods.points) * g.valMul * g.depthV
	if m == ORE || m == CRYSTAL {
		pv *= 1 + g.mods.ore
		if g.door.obj == OBJ_ORE {
			g.objCount++
		}
	}
	if g.bon(BON_GOLD) {
		pv *= 2
	}
	g.score += pv
	g.totalScore += pv
	g.comboN++
	g.recent++
	g.comboT = 1.2 + g.mods.combo
	g.mined++
	wasFrozen := w.frozen[i] != 0
	wasPoisoned := w.poison[i] > 0
	tx := w.tex[m]
	w.mat[i] = EMPTY
	w.hp[i] = 0
	w.poison[i] = 0
	w.burn[i] = 0
	w.frozen[i] = 0
	g.reveal(x, y, g.mods.sight)
	g.paint(i)
	g.relicDestroy(i, int(m), wasPoisoned)
	g.biomeDestroy(i, m)
	g.objDestroy(i, m)
	breakSound(m)
	if len(g.parts) < 1400 && g.rnd() < 0.4*partMul(g) {
		a := g.rnd() * 6.283
		g.parts = append(g.parts, Part{float64(x) + 0.5, float64(y) + 0.5, math.Cos(a) * 8, -4 - g.rnd()*10, 0.8, 0.8, 40, 3, tx[0], tx[2]})
	}
	switch m {
	case UPGRADE:
		g.floodClear(x, y, UPGRADE)
		g.grantRune(float64(x), float64(y))
	case CHESTCORE:
		g.floodClear(x, y, CHESTCORE)
		g.openChest()
	case CURSE:
		g.curseBurst(x, y)
	case SHARD:
		n := 1 + g.floor/6
		g.splitters += n
		playSound(sndCoin)
		g.burst(float64(x)+0.5, float64(y)+0.5, 6, cWhite, cPink, 12, 0, 0.4, 2)
	case BONUS:
		g.floodClear(x, y, BONUS)
		g.addBonus(g.rndN(NBON), 20)
		g.burst(float64(x)+0.5, float64(y)+0.5, 30, cWhite, cYellow, 24, 0, 0.9, 3)
		g.ringFx(float64(x)+0.5, float64(y)+0.5, 5, cYellow, 1)
	case NEST:
		g.floodClear(x, y, NEST)
		g.nestsLeft--
		g.ringFx(float64(x)+1, float64(y)+1, 6, cPink, 1)
		g.burst(float64(x)+1, float64(y)+1, 24, cPink, cPurple, 22, 0, 0.8, 3)
		playSound(sndBoom)
		if g.nestsLeft <= 0 && g.door.obj != OBJ_TUTORIAL {
			g.levelComplete()
		} else if g.nestsLeft > 0 {
			g.toast(fmt.Sprintf("Nest zerstört! Noch %d", g.nestsLeft), cPink)
		} else {
			g.toast("Nest zerstört!", cPink)
		}
	}
	if wasFrozen && len(g.pendD) < 4000 {
		for _, d := range []int{1, -1, w.W, -w.W} {
			g.pendD = append(g.pendD, pend{i + d, 2.5})
		}
		if g.rnd() < 0.35 {
			g.burst(float64(x)+0.5, float64(y)+0.5, 3, cWhite, 0x9fe4ff, 16, 20, 0.4, 2)
		}
	}
	if g.mods.chain > 0 && g.rnd() < g.mods.chain && len(g.pendX) < 40 {
		g.pendX = append(g.pendX, pendE{float64(x) + 0.5, float64(y) + 0.5, 2.2, 2.5})
	}
}

func (g *Game) floodClear(x, y int, m uint8) {
	w := g.w
	st := [][2]int{{x, y}}
	for n := 0; len(st) > 0 && n < 64; n++ {
		p := st[len(st)-1]
		st = st[:len(st)-1]
		for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			nx, ny := p[0]+d[0], p[1]+d[1]
			if w.in(nx, ny) && w.mat[w.idx(nx, ny)] == m {
				j := w.idx(nx, ny)
				w.mat[j] = EMPTY
				w.hp[j] = 0
				g.paint(j)
				st = append(st, [2]int{nx, ny})
			}
		}
	}
}

// burst: n particles radiating from (x,y)
func (g *Game) burst(x, y float64, n int, c, c2 uint32, speed, grav, life, size float64) {
	n = int(math.Ceil(float64(n) * partMul(g)))
	for k := 0; k < n && len(g.parts) < 1600; k++ {
		a := g.rnd() * 6.283
		s := speed * (0.3 + g.rnd()*0.7)
		l := life * (0.6 + g.rnd()*0.4)
		g.parts = append(g.parts, Part{x, y, math.Cos(a) * s, math.Sin(a) * s, l, l, grav, size, c, c2})
	}
}

func (g *Game) spark(x, y float64, c uint32, n int) {
	g.burst(x, y, n, cWhite, c, 18, 20, 0.6, 2)
}

func (g *Game) ringFx(x, y, r float64, c uint32, kind int) {
	if len(g.rings) < 80 {
		g.rings = append(g.rings, Ring{x, y, r, 0.35, 0.35, c, kind})
	}
}

func (g *Game) explode(x, y, r, d float64, c uint32) {
	w := g.w
	ri := int(r) + 1
	cx, cy := int(x), int(y)
	for dy := -ri; dy <= ri; dy++ {
		for dx := -ri; dx <= ri; dx++ {
			dd := math.Hypot(float64(dx), float64(dy))
			if dd <= r && w.in(cx+dx, cy+dy) {
				g.damage(w.idx(cx+dx, cy+dy), d*(1-dd/r*0.5))
			}
		}
	}
	g.bossAreaDamage(x, y, r+1, d*2)
	g.enemyAreaDamage(x, y, r+1, d*2)
	g.projAreaClear(x, y, r+1)
	// with many explosions in one frame only the first few get full effects
	g.boomsFrame++
	if g.boomsFrame <= 4 {
		g.ringFx(x, y, r, c, 0)
		g.burst(x, y, 10, cYellow, cRedL, r*9, 10, 0.45, 3)
		g.burst(x, y, 5, cGrey3, cGrey1, r*3, -6, 0.9, 4)
	} else if g.boomsFrame <= 12 {
		g.burst(x, y, 3, cYellow, cRedL, r*9, 10, 0.35, 3)
	}
	g.shake = math.Min(g.shake+0.8, 4)
	if r >= 2.5 {
		g.hitStop(0.03)
	}
	if g.boomCD <= 0 {
		playSound(sndBoom)
		g.boomCD = 0.25
	}
	g.relicExplode(x, y, r)
}

func (g *Game) addPoison(i int, p float64) {
	w := g.w
	if i < 0 || i >= len(w.mat) {
		return
	}
	m := w.mat[i]
	if m == EMPTY || m == BEDROCK || m == GOLDEN {
		return
	}
	w.poison[i] = float32(math.Min(float64(w.poison[i])+p, 12))
	if !w.inP[i] {
		w.inP[i] = true
		w.pList = append(w.pList, int32(i))
	}
	g.paint(i)
}

func (g *Game) ignite(i int, b float64) {
	w := g.w
	if i < 0 || i >= len(w.mat) {
		return
	}
	m := w.mat[i]
	if m == EMPTY || m == BEDROCK || m == GOLDEN {
		return
	}
	if m == ICE {
		g.damage(i, 2)
		return
	}
	if float64(w.burn[i]) < b {
		w.burn[i] = float32(b)
	}
	if !w.inB[i] {
		w.inB[i] = true
		w.bList = append(w.bList, int32(i))
	}
	g.paint(i)
}

func (g *Game) statusTick() {
	w := g.w
	nb := []int{1, -1, w.W, -w.W}
	pl := w.pList
	w.pList = w.pList[:0:0]
	for _, i32 := range pl {
		i := int(i32)
		p := float64(w.poison[i])
		if w.mat[i] == EMPTY || p < 0.2 {
			w.poison[i] = 0
			w.inP[i] = false
			if w.mat[i] != EMPTY {
				g.paint(i)
			}
			continue
		}
		g.damage(i, p*0.22)
		if w.mat[i] == EMPTY {
			w.inP[i] = false
			continue
		}
		if g.rnd() < 0.04 && len(g.parts) < 1400 {
			g.parts = append(g.parts, Part{float64(i%w.W) + g.rnd(), float64(i / w.W), 0, -3, 0.9, 0.9, -2, 2, 0xb0ff70, 0x2f6a25})
		}
		if p > 0.8 && g.rnd() < 0.35 {
			j := i + nb[g.rndN(4)]
			if j >= 0 && j < len(w.mat) && w.poison[j] < float32(p*0.5) {
				g.addPoison(j, p*0.62)
			}
		}
		w.poison[i] = float32(p * 0.93)
		w.pList = append(w.pList, i32)
	}
	bl := w.bList
	w.bList = w.bList[:0:0]
	for _, i32 := range bl {
		i := int(i32)
		b := float64(w.burn[i])
		m := w.mat[i]
		if m == EMPTY || b < 0.4 {
			w.burn[i] = 0
			w.inB[i] = false
			if m != EMPTY {
				g.paint(i)
			}
			continue
		}
		fl := mats[m].flam
		g.damage(i, 0.35+b*0.18)
		if w.mat[i] == EMPTY {
			w.inB[i] = false
			continue
		}
		if g.rnd() < 0.12 && len(g.parts) < 1400 {
			g.parts = append(g.parts, Part{float64(i%w.W) + g.rnd(), float64(i / w.W), (g.rnd() - 0.5) * 2, -6, 0.6, 0.6, -8, 3, 0xffd040, 0xb8322e})
		}
		j := i + nb[g.rndN(4)]
		if j >= 0 && j < len(w.mat) {
			jm := w.mat[j]
			if jm != EMPTY && g.rnd() < 0.12+mats[jm].flam*0.9 {
				g.ignite(j, b*(0.55+mats[jm].flam))
			}
		}
		w.burn[i] = float32(b * (0.84 + fl*0.25))
		g.paint(i)
		w.bList = append(w.bList, i32)
	}
}

// ---------------- corruption ----------------
func (g *Game) seedCorruption() {
	w := g.w
	n := 2 + g.floor/3
	for k := 0; k < n; k++ {
		x := 3 + g.rndN(w.W-6)
		y := int(float64(w.H)*0.55) + g.rndN(int(float64(w.H)*0.4))
		for dy := -1; dy <= 1; dy++ {
			for dx := -1; dx <= 1; dx++ {
				g.corrupt(w.idx(x+dx, y+dy))
			}
		}
	}
}

func (g *Game) corrupt(i int) {
	w := g.w
	if i < 0 || i >= len(w.mat) {
		return
	}
	x, y := i%w.W, i/w.W
	if x < 1 || y < 1 || x >= w.W-1 || y >= w.H-1 {
		return
	}
	m := w.mat[i]
	if m == BEDROCK || mats[m].special || m == CORRUPT {
		return
	}
	w.mat[i] = CORRUPT
	w.hp[i] = float32(mats[CORRUPT].hp * w.hpMult)
	w.poison[i], w.burn[i], w.frozen[i] = 0, 0, 0
	w.cList = append(w.cList, int32(i))
	if w.rev[i] != 0 {
		g.paint(i)
	}
}

func (g *Game) curseBurst(x, y int) {
	w := g.w
	if g.rel(R_FLUCHBRECHER) {
		g.splitters += 3
		g.burst(float64(x)+0.5, float64(y)+0.5, 10, cPink, 0xa050c0, 14, 0, 0.5, 2)
		return
	}
	for k := 0; k < 10; k++ {
		dx, dy := g.rndN(7)-3, g.rndN(7)-3
		if w.in(x+dx, y+dy) {
			g.corrupt(w.idx(x+dx, y+dy))
		}
	}
	g.burst(float64(x)+0.5, float64(y)+0.5, 14, cRedL, cPurple, 16, 0, 0.6, 3)
	g.toast("Ein Fluch entfesselt Fäulnis!", cRedL)
}

func (g *Game) corrStep() {
	w := g.w
	n := len(w.cList)
	if n == 0 {
		return
	}
	k := g.rndN(n)
	i := int(w.cList[k])
	if w.mat[i] != CORRUPT {
		w.cList[k] = w.cList[n-1]
		w.cList = w.cList[:n-1]
		return
	}
	var j int
	if g.rnd() < 0.18 {
		x, y := i%w.W, i/w.W
		dx, dy := g.lx-float64(x), g.ly-float64(y)
		if math.Abs(dx) > math.Abs(dy) {
			j = i + int(math.Copysign(1, dx))
		} else {
			j = i + int(math.Copysign(1, dy))*w.W
		}
	} else {
		j = i + []int{1, -1, w.W, -w.W}[g.rndN(4)]
	}
	if j < 0 || j >= len(w.mat) {
		return
	}
	jm := w.mat[j]
	if jm == EMPTY || (mats[jm].soft && g.rnd() < 0.1) {
		g.corrupt(j)
	}
}

func (g *Game) hurt(msg string) bool {
	if g.invuln > 0 || g.st != ST_PLAY || g.objDone {
		return false // the level is already won (or over): no late hits
	}
	if g.relicHurt() {
		return false
	}
	g.hearts--
	g.lastHurt = msg
	g.hitStop(0.08)
	g.lvlHurt = true
	g.invuln = 1.4 + 0.2*float64(g.ups["invuln"])
	g.relicHurtAfter()
	g.hurtFlash = 0.5
	g.shake = 5
	playSound(sndHurt)
	g.burst(g.lx, g.ly, 20, cRedL, cRust, 20, 10, 0.7, 3)
	if g.hearts <= 0 && g.ups["revive"] > 0 && !g.revived {
		g.revived = true
		g.hearts = 1
		g.invuln = 2.5
		g.burst(g.lx, g.ly, 30, cWhite, cYellow, 30, -10, 1, 3)
		g.toast("Zweite Chance! Weiter mit 1 Herz.", cYellow)
		return false
	}
	if g.hearts <= 0 {
		g.endRun()
		return true
	}
	g.toast(msg, cRedL)
	return false
}

// ---------------- rewards ----------------
func (g *Game) grantRune(x, y float64) {
	g.burst(x, y, 18, cWhite, cGreen, 20, -4, 0.8, 3)
	g.ringFx(x, y, 3, cGreen, 1)
	playSound(sndPick)
	if g.door.obj == OBJ_RUNES {
		g.objCount++
	}
	var up []int
	for k, sl := range g.loadout {
		if sl.lvl < 5 {
			up = append(up, k)
		}
	}
	if g.rnd() < 0.3 || len(up) == 0 {
		n := 3 + g.floor/4
		g.splitters += n
		g.toast(fmt.Sprintf("Rune: +%d Splitter", n), cPink)
		return
	}
	k := up[g.rndN(len(up))]
	g.loadout[k].lvl++
	if g.loadout[k].lvl == 5 {
		g.offerEvolution(k)
	}
	g.toast(fmt.Sprintf("Rune: %s auf Stufe %d", g.loadout[k].v.name, g.loadout[k].lvl), cGreen)
}

func (g *Game) openChest() {
	g.chests++
	if g.rel(R_GLUECKSKLEE) {
		g.splitters += 15
	}
	playSound(sndUnlock)
	if g.door.obj == OBJ_CHESTS {
		g.objCount++
	}
	n := 18 + g.floor
	g.splitters += n
	g.toast(fmt.Sprintf("Truhe geöffnet: +%d Splitter", n), cPink)
}

func (g *Game) showCards(title, sub string, cards []Card, after func()) {
	if g.st == ST_REWARD {
		prev := g.afterCards
		g.afterCards = func() {
			if prev != nil {
				prev()
			}
			g.showCards(title, sub, cards, after)
		}
		return
	}
	g.cardTitle, g.cardSub, g.cards, g.afterCards = title, sub, cards, after
	g.st = ST_REWARD
	g.lockInput()
}

func (g *Game) pickCard(k int) {
	if k < 0 || k >= len(g.cards) {
		return
	}
	c := g.cards[k]
	after := g.afterCards
	g.cards = nil
	g.afterCards = nil
	g.st = ST_PLAY
	c.apply()
	playSound(sndPick)
	if g.st == ST_SWAP {
		g.swapAfter = after
		return
	}
	if after != nil {
		after()
	}
}

func (g *Game) skippable() bool {
	for _, c := range g.cards {
		if c.art != nil {
			return true
		}
	}
	return false
}

func (g *Game) skipCards() {
	after := g.afterCards
	g.cards, g.afterCards = nil, nil
	g.st = ST_PLAY
	playSound(sndSelect)
	if after != nil {
		after()
	}
}

func (g *Game) endRun() {
	if g.tut != nil {
		// dying or giving up in the tutorial: back to the menu, nothing counts
		g.endTutorial(false)
		return
	}
	g.deathLine = deathQuip(g.lastHurt)
	if !g.daily { // a challenge never touches the stored normal run
		deleteRun(g)
	}
	if g.w != nil && !g.objDone && g.door.obj != OBJ_TUTORIAL {
		g.path = append(g.path, pathStep{g.door.obj, g.bi, g.lvlT, false})
	}
	// souls are scarce: depth and bosses count most, score only with a square root
	souls := g.floor*3 + g.bossKills*15 + g.chests + int(20*math.Log10(1+g.totalScore/1000))
	if g.won || g.endless {
		souls += 60
		if !g.daily { // a daily summit is not a normal win
			g.meta.Wins++
		}
	}
	if g.endless && g.floor > g.meta.BestE {
		g.meta.BestE = g.floor
	}
	souls = int(float64(souls) * (1 + 0.03*float64(g.meta.Up["souls"])))
	if g.rel(R_SEELENKRUG) {
		souls = int(float64(souls) * 1.3)
	}
	souls = int(float64(souls) * g.curseSouls())
	if g.won && !g.daily && g.curse >= g.meta.CurseMax && g.meta.CurseMax < len(curses) {
		g.meta.CurseMax = g.curse + 1
		g.toast(fmt.Sprintf("Fluch-Stufe %d freigeschaltet!", g.meta.CurseMax), 0xc050f0)
	}
	g.lastSouls = souls
	g.stat("souls", souls)
	g.stat("time", int(g.runTime))
	g.stat("shots", g.shots)
	g.stat("chests", g.chests)
	if g.daily {
		g.stat("daily", 1)
	}
	g.gainMastery()
	g.checkAch(EV_END)
	g.stat("px", g.mined)
	g.meta.Souls += souls
	g.meta.Runs++
	if g.floor > g.meta.Best {
		g.meta.Best = g.floor
	}
	g.saveMeta()
	// online leaderboard: total points of the run, stage as second value
	g.lbSent = false
	lb.mu.Lock()
	lb.submitMsg = ""
	lb.mu.Unlock()
	if g.weekly && !g.cheated && g.meta.WeekKey == g.dailyDay-90000000 && int(g.totalScore) > g.meta.WeekBest {
		g.meta.WeekBest = int(g.totalScore)
		g.saveMeta()
	}
	if g.daily && !g.weekly && !g.cheated && g.meta.DailyDay == g.dailyDay && int(g.totalScore) > g.meta.DailyBest {
		g.meta.DailyBest = int(g.totalScore)
		g.meta.Ghost = GhostRun{Day: g.dailyDay, Floors: g.ghostRec}
		g.saveMeta()
	}
	if g.meta.Name != "" && !g.cheated {
		g.lbSent = true
		lbSubmit(g.meta.Name, g.totalScore, g.floor, g.lbBoard(), g.myCC(), g.prof())
	}
	g.nameEdit = ""
	if g.won {
		g.st = ST_WIN
	} else {
		g.st = ST_OVER
		playSound(sndHurt)
	}
}

// ---------------- play update ----------------
func (g *Game) screenToWorld(px, py int) (float64, float64) {
	return g.camX + (float64(px)-float64(fbW)/2)/g.zoom, g.camY + (float64(py)-float64(fbH)/2)/g.zoom
}

func (g *Game) fireAt(a, power float64) {
	if g.sel >= len(g.loadout) || g.rootBalls() >= g.maxBalls() {
		return
	}
	if g.door.obj == OBJ_SHOTS {
		if g.shotsLeft <= 0 {
			return
		}
		g.shotsLeft--
	}
	sl := g.loadout[g.sel]
	n := 1
	if g.bon(BON_SALVE) {
		n = minI(3, g.maxBalls()-g.rootBalls()) // the salvo respects the ball limit
	}
	var fired []*Ball
	for k := 0; k < n; k++ {
		b := g.spawnBall(sl, g.lx, g.ly, a+float64(k-(n-1)/2)*0.2)
		b.vx *= power
		b.vy *= power
		fired = append(fired, b)
	}
	g.shots++
	if g.mods.multi > 0 && g.rnd() < g.mods.multi && g.rootBalls() < g.maxBalls() {
		fired = append(fired, g.spawnBall(sl, g.lx, g.ly, a+0.25))
	}
	g.relicFire(sl, a, g.aiming || g.slingNow, fired)
	g.fireCD = 0.16 * g.mods.rate
	if g.rel(R_KRIEGSTROMMEL) {
		g.fireCD /= 1 + 0.3*math.Max(0, g.mult-1)
	}
	g.recoil = 0.15
	playSoundV(sndShoot, 0.8, 0.95+g.rnd()*0.1)
	g.burst(g.lx+math.Cos(a)*1.2, g.ly+math.Sin(a)*1.2, 6, cWhite, sl.v.look.c1, 14, 0, 0.25, 2)
	if sl.v.has(T_BLUTIG) && g.rnd() < 0.04 {
		g.hurt("Die Blutige Kugel fordert ihren Tribut!")
	}
}

func (g *Game) updatePlay(dt float64) {
	w := g.w
	g.boomsFrame = 0
	if g.door.mod == MOD_TURBO && g.st == ST_PLAY {
		dt *= 1.25
	}
	g.time += dt
	g.runTime += dt
	g.lvlT += dt
	g.achTick += dt
	if g.achTick > 1 {
		g.achTick = 0
		g.checkAch(EV_TICK)
	}
	g.boomCD -= dt
	g.goldFlash -= dt
	g.hurtFlash -= dt
	g.invuln -= dt
	g.fireCD -= dt
	g.recoil -= dt
	if g.st == ST_PLAY {
		g.relicTick(dt)
		if g.door.obj != OBJ_BOSS {
			g.biomeTick(dt)
			g.levelModTick(dt)
		}
		g.bannerEvT -= dt
		g.updateEnemies(dt)
		g.updateTraps(dt)
		g.heatTick(dt)
		g.evoTick()
		if g.water {
			g.waterT += dt
			if g.waterT > 0.08 {
				g.waterT = 0
				g.flowWater()
			}
		}
		g.ghostTick(dt)
	}
	g.banner -= dt
	for k := range g.bonus {
		g.bonus[k] -= dt
	}
	g.negCache = g.negCount()
	g.parCache = g.parCount()
	g.shake = math.Max(0, g.shake-dt*8)

	ui := g.uiHit()
	for k := 0; k < 3; k++ {
		if g.pressed(ACT_SLOT1 + k) {
			g.trySelect(k)
		}
	}
	if n := len(g.loadout); n > 0 && (g.pressed(ACT_PREV) || g.pressed(ACT_NEXT)) {
		d := 1
		if g.pressed(ACT_PREV) {
			d = -1
		}
		g.sel = ((g.sel+d)%n + n) % n
	}
	if g.pressed(ACT_MUTE) {
		g.toggleMute()
	}
	if g.pressed(ACT_CENTER) {
		g.camX, g.camY = g.lx, g.ly
	}
	lHeld, lPressL := g.mouseL()
	rHeld, rPress := g.mouseR()
	if in.wheel != 0 {
		wx, wy := g.screenToWorld(in.mx, in.my)
		step := 2.0
		if g.zoom < 4 || (g.zoom == 4 && in.wheel < 0) {
			step = 1 // fine steps when zoomed far out
		}
		g.zoom = clampf(g.zoom+float64(in.wheel)*step, 2, 14)
		nx, ny := g.screenToWorld(in.mx, in.my)
		g.camX += wx - nx
		g.camY += wy - ny
	}
	if in.m {
		if !g.dragging {
			g.dragging = true
			g.dragX, g.dragY = in.mx, in.my
			g.dragCX, g.dragCY = g.camX, g.camY
		}
		g.camX = g.dragCX - float64(in.mx-g.dragX)/g.zoom
		g.camY = g.dragCY - float64(in.my-g.dragY)/g.zoom
	} else {
		g.dragging = false
	}
	g.updatePlayer(dt)
	g.camX = clampf(g.camX, 0, float64(w.W))
	g.camY = clampf(g.camY, 0, float64(w.H))

	// input: left = shoot at cursor, right-drag = slingshot, space = relocate
	if in.lPress && ui == uiHotbar {
		g.trySelect(g.slotAt(in.mx, in.my))
	} else if in.l && ui == uiMinimap {
		mx, my, mw, mh := g.minimapRect()
		g.camX = float64(in.mx-mx) / float64(mw) * float64(w.W)
		g.camY = float64(in.my-my) / float64(mh) * float64(w.H)
	} else if lPressL && ui == uiNone && !g.aiming && g.detonateZuender() {
		// a click blows up the remote charge instead of firing
		g.fireCD = 0.2
	} else if lHeld && ui == uiNone && g.fireCD <= 0 && !g.aiming {
		wx, wy := g.screenToWorld(in.mx, in.my)
		g.fireAt(math.Atan2(wy-g.ly, wx-g.lx), 1)
	}
	// right-press in a revealed cavity: the launcher appears there; drag back to aim, release to fire
	// right-press anywhere starts the slingshot: drag back, release to fire
	if rPress && ui == uiNone {
		g.aiming = true
		g.aimSX, g.aimSY = in.mx, in.my
	}
	// holding left while aiming keeps firing in the aimed direction
	if g.aiming && rHeld && lHeld && g.fireCD <= 0 {
		if a, p, ok := g.slingAim(); ok {
			g.fireAt(a, p)
		}
	}
	if g.aiming && !rHeld {
		g.aiming = false
		if a, p, ok := g.slingAim(); ok {
			g.slingNow = true
			g.fireAt(a, p)
			g.slingNow = false
			if g.tut != nil {
				g.tut.slung = true
			}
		}
	}

	alive := g.balls[:0]
	g.inBallLoop = true
	for _, b := range g.balls {
		g.updateBall(b, g.bossBallFx(b, dt))
		if !b.dead {
			alive = append(alive, b)
		} else if !b.child && b.ck == CK_NONE {
			g.relicBallEnd(b)
		}
	}
	g.inBallLoop = false
	for k := len(alive); k < len(g.balls); k++ {
		g.balls[k] = nil
	}
	// balls created during the update (splits) join after the loop
	alive = append(alive, g.spawnQ...)
	g.spawnQ = g.spawnQ[:0]
	g.balls = alive
	if g.st != ST_PLAY && g.st != ST_REWARD {
		return
	}

	for iter := 0; iter < 3 && (len(g.pendD) > 0 || len(g.pendX) > 0); iter++ {
		pd := g.pendD
		g.pendD = nil
		for _, p := range pd {
			g.damage(p.i, p.amt)
		}
		px := g.pendX
		g.pendX = nil
		for _, e := range px {
			g.explode(e.x, e.y, e.r, e.d, cOrange)
		}
	}

	g.statusAcc += dt
	for g.statusAcc >= 0.1 {
		g.statusAcc -= 0.1
		g.statusTick()
	}

	// combo multiplier follows the destruction rate of the last seconds
	tau := 1.5 + g.mods.combo
	if !g.bon(BON_FREI) {
		g.recent *= math.Exp(-dt / tau)
		g.comboT -= dt
		if g.comboT <= 0 {
			g.comboN = 0
		}
	}
	g.mult = math.Min(g.mods.maxMult, g.mods.startMult+g.recent/(tau*170)*g.mods.multGain)
	if g.rel(R_EWIGEFLAMME) {
		g.mult = math.Max(g.mult, math.Min(1.5, g.mods.maxMult))
	}
	g.bestMult = math.Max(g.bestMult, g.mult)
	g.checkObjective(dt)
	if g.st != ST_PLAY {
		return
	}
	if g.boss != nil {
		g.updateBoss(dt)
		if g.st != ST_PLAY && g.st != ST_REWARD {
			return
		}
	}
	g.updateProjs(dt)
	if g.st == ST_PLAY {
		g.updateHazards(dt)
	}
	if g.st != ST_PLAY && g.st != ST_REWARD {
		return
	}

	// corruption
	if g.time > g.corrStart {
		if !g.corrOn {
			g.corrOn = true
			if g.door.obj != OBJ_PURGE {
				g.seedCorruption()
				g.toast("Die Fäulnis erwacht in der Tiefe!", cPink)
				playSound(sndHurt)
			}
		}
		emult := 1.0
		if g.door.elite {
			emult = 1.5
		}
		g.corrCompT -= dt
		if g.corrCompT <= 0 {
			g.corrCompT = 0.25
			g.compactCorr()
		}
		rate := 3.7 * math.Pow(1.09, math.Min(float64(g.floor-1), 24)) * (1 + 0.03*math.Max(0, float64(g.floor-25))) * (1 + (g.time-g.corrStart)/90) * (1 + math.Sqrt(float64(g.corrN))/4) * g.mods.corr * biomes[g.bi].corr * emult * g.modCorrMul()
		if g.door.obj == OBJ_PURGE {
			rate *= 0.45
		}
		if g.door.obj == OBJ_SURVIVE {
			rate *= 1.6
		}
		if g.bon(BON_STILLE) {
			rate = 0
		}
		g.corrAcc += rate * dt
		for g.corrAcc >= 1 {
			g.corrAcc--
			g.corrStep()
		}
		g.corrSeedT -= dt
		if g.corrSeedT <= 0 && g.door.obj != OBJ_BOSS {
			g.corrSeedT = math.Max(12, 32-float64(g.floor))
			for tries := 0; tries < 200; tries++ {
				x, y := 2+g.rndN(w.W-4), 2+g.rndN(w.H-4)
				i := w.idx(x, y)
				if w.mat[i] == EMPTY && w.rev[i] != 0 && math.Hypot(float64(x)-g.lx, float64(y)-g.ly) > 25 {
					for dy := -1; dy <= 1; dy++ {
						for dx := -1; dx <= 1; dx++ {
							g.corrupt(w.idx(x+dx, y+dy))
						}
					}
					break
				}
			}
		}
	}
	if g.invuln <= 0 {
		lx, ly := int(g.lx), int(g.ly)
		hit := false
		// cells touching the miner's body (hitbox plus a small margin)
		x0, x1 := int(math.Floor(g.lx-plHalfW-0.2)), int(math.Floor(g.lx+plHalfW+0.2))
		y0, y1 := int(math.Floor(g.ly-plHalfH-0.2)), int(math.Floor(g.ly+plHalfH+0.2))
		for yy := y0; yy <= y1 && !hit; yy++ {
			for xx := x0; xx <= x1; xx++ {
				if w.in(xx, yy) && w.mat[w.idx(xx, yy)] == CORRUPT {
					hit = true
					break
				}
			}
		}
		_, _ = lx, ly
		if hit {
			for dy := -10; dy <= 10; dy++ {
				for dx := -10; dx <= 10; dx++ {
					if dx*dx+dy*dy <= 100 && w.in(lx+dx, ly+dy) {
						j := w.idx(lx+dx, ly+dy)
						if w.mat[j] == CORRUPT {
							w.mat[j] = EMPTY
							g.paint(j)
						}
					}
				}
			}
			g.ringFx(g.lx, g.ly, 10, cRedL, 1)
			if g.hurt("Die Fäulnis hat dich erwischt!") {
				return
			}
		}
	}

	np := g.parts[:0]
	for _, p := range g.parts {
		p.life -= dt
		if p.life > 0 {
			p.vy += p.grav * dt
			p.x += p.vx * dt
			p.y += p.vy * dt
			np = append(np, p)
		}
	}
	g.parts = np
	nl := g.lines[:0]
	for _, l := range g.lines {
		l.life -= dt
		if l.life > 0 {
			nl = append(nl, l)
		}
	}
	g.lines = nl
	nr := g.rings[:0]
	for _, r := range g.rings {
		r.life -= dt
		if r.life > 0 {
			nr = append(nr, r)
		}
	}
	g.rings = nr
	if g.pressed(ACT_PAUSE) || in.press[0x1B] {
		g.st = ST_PAUSE
	} else if g.pressed(ACT_INV) || in.press[0x09] {
		g.invRet = ST_PLAY
		g.st = ST_INV
		if g.tut != nil {
			g.tut.invOpened = true
		}
	}
}

// slingshot: drag back from the press point; returns angle and power
func (g *Game) slingAim() (float64, float64, bool) {
	dx, dy := float64(g.aimSX-in.mx), float64(g.aimSY-in.my)
	d := math.Hypot(dx, dy)
	if d < 6 {
		return 0, 1, false
	}
	return math.Atan2(dy, dx), 1 + 0.6*math.Min(d/70, 1), true
}

func (g *Game) trySelect(k int) {
	if k >= 0 && k < len(g.loadout) {
		g.sel = k
	}
}

// lockInput: after a level ends, choices ignore clicks and number keys for a
// moment (and until a held mouse button is released) - no accidental picks
func (g *Game) lockInput() {
	g.lockUntil = g.ttime + 0.6
	g.needRelease = in.l || in.r
}

func (g *Game) inputLocked() bool {
	return g.ttime < g.lockUntil || g.needRelease
}

func (g *Game) guardInput() {
	if !in.l && !in.r {
		g.needRelease = false
	}
	switch g.st {
	case ST_REWARD, ST_DOORS, ST_MERCHANT, ST_SWAP:
	default:
		return
	}
	if g.inputLocked() {
		in.lPress, in.rPress = false, false
		for k := 0x30; k <= 0x39; k++ {
			in.press[k] = false
		}
		in.press[0x0D], in.press[0x20] = false, false
	}
}

func (g *Game) update(dt float64) {
	g.ttime += dt
	artT = g.ttime
	g.devTick(dt)
	if g.dev.open {
		return
	}
	if g.dev.fast {
		dt *= 2
	}
	g.padUpdate(dt)
	if g.demoTick(dt) {
		return
	}
	if len(g.achPop) > 0 && g.achT > 0 {
		g.achT += dt
	}
	g.guardInput()
	nt := g.toasts[:0]
	for _, t := range g.toasts {
		t.life -= dt
		if t.life > 0 {
			nt = append(nt, t)
		}
	}
	g.toasts = nt
	switch g.st {
	case ST_PLAY:
		if d := g.feelDt(dt); d > 0 {
			g.updatePlay(d)
		}
		g.updateFeel(dt)
	default:
		g.updateMenus(dt)
	}
}

// compactCorr drops dead entries from the corruption list and caches the live count
// (previously dead cells were only removed by chance, so the list kept growing and
// destroyed corruption still accelerated the spread).
func (g *Game) compactCorr() {
	w := g.w
	j := 0
	for _, i := range w.cList {
		if w.mat[i] == CORRUPT {
			w.cList[j] = i
			j++
		}
	}
	w.cList = w.cList[:j]
	g.corrN = j
}

// levelDims: levels grow by 6% per side each level (area x2 at level 7,
// x5 at level 15, the maximum of 420 pixels at level 26) - big enough to feel
// the growth, small enough to cross on foot.
func levelDims(lvl int) (int, int) {
	W := int(math.Min(100*math.Pow(1.06, math.Min(float64(lvl-1), 40)), 420))
	return W, W * 62 / 100
}

func levelAreaX(lvl int) float64 {
	W, H := levelDims(lvl)
	return float64(W*H) / float64(100*62)
}

func (g *Game) stageName() string {
	if g.endless {
		return fmt.Sprintf("STUFE %d · ENDLOS", g.floor)
	}
	return fmt.Sprintf("STUFE %d", g.floor)
}

// nextBossHint: how far away the next boss is
func (g *Game) nextBossHint(next int) string {
	if next%10 == 0 {
		return "Ultimativer Endboss!"
	}
	if next%5 == 0 {
		return "Boss!"
	}
	to := 5 - next%5
	if (next+to)%10 == 0 {
		return fmt.Sprintf("Ultimativer Boss in %d Stufen", to)
	}
	return fmt.Sprintf("Boss in %d Stufen", to)
}

// deepGrowth: exponential growth up to level `knee`, afterwards linear, so
// endless mode keeps getting harder without ever turning into a hard wall
// (and without float/int overflow at very deep levels)
func deepGrowth(base float64, lvl, knee int, lin float64) float64 {
	l := float64(lvl - 1)
	k := float64(knee - 1)
	return math.Pow(base, math.Min(l, k)) * (1 + lin*math.Max(0, l-k))
}

// levelPixels: breakable pixels of the current level (counted once per level)
func (g *Game) levelPixels() int {
	if g.w == nil {
		return 0
	}
	if g.pixCountW == g.w {
		return g.pixCount
	}
	n := 0
	for _, m := range g.w.mat {
		if m != EMPTY && m != BEDROCK {
			n++
		}
	}
	g.pixCountW, g.pixCount = g.w, n
	return n
}
