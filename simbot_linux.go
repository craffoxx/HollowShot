package main

// A more human-like test bot for balance statistics: it walks with WASD
// (breadth-first path search through the caves), dodges telegraphed impacts,
// projectiles, corruption and bosses, and aims with the mouse. Hearts are
// real - no refills, no teleports.

import (
	"fmt"
	"math"
	"math/rand"
	"os"
	"sort"
	"strings"
)

type simBot struct {
	path       [][2]int
	pathT      float64
	goalX      float64
	goalY      float64
	aimX, aimY float64
	scanT      float64
	digA       float64
}

// bfs over cells where the miner's body fits; returns the path to the
// reachable cell closest to (gx, gy)
func (b *simBot) plan(g *Game, gx, gy float64) {
	w := g.w
	W, H := w.W, w.H
	sx, sy := int(g.lx), int(g.ly)
	if !w.in(sx, sy) {
		return
	}
	prev := make([]int32, W*H)
	for i := range prev {
		prev[i] = -2
	}
	q := []int32{int32(sy*W + sx)}
	prev[sy*W+sx] = -1
	best, bd := sy*W+sx, math.Hypot(float64(sx)-gx, float64(sy)-gy)
	for n := 0; n < len(q) && n < 40000; n++ {
		c := int(q[n])
		cx, cy := c%W, c/W
		for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			nx, ny := cx+d[0], cy+d[1]
			if nx < 1 || ny < 1 || nx >= W-1 || ny >= H-1 {
				continue
			}
			ni := ny*W + nx
			if prev[ni] != -2 || !g.boxFree(float64(nx)+0.5, float64(ny)+0.5) {
				continue
			}
			prev[ni] = int32(c)
			q = append(q, int32(ni))
			if dd := math.Hypot(float64(nx)-gx, float64(ny)-gy); dd < bd {
				bd, best = dd, ni
			}
		}
	}
	var p [][2]int
	for c := best; c >= 0 && len(p) < 4000; c = int(prev[c]) {
		p = append(p, [2]int{c % W, c / W})
		if prev[c] == -1 {
			break
		}
	}
	for i, j := 0, len(p)-1; i < j; i, j = i+1, j-1 {
		p[i], p[j] = p[j], p[i]
	}
	b.path = p
}

func nearestCell(g *Game, ok func(m uint8) bool, maxR int) (float64, float64, bool) {
	w := g.w
	cx, cy := int(g.lx), int(g.ly)
	for r := 1; r <= maxR; r++ {
		for k := 0; k < 8*r; k++ {
			a := float64(k) / float64(8*r) * 2 * math.Pi
			x, y := cx+int(math.Cos(a)*float64(r)), cy+int(math.Sin(a)*float64(r))
			if w.in(x, y) && ok(w.mat[w.idx(x, y)]) {
				return float64(x) + 0.5, float64(y) + 0.5, true
			}
		}
	}
	return 0, 0, false
}

func (b *simBot) step(g *Game, dt float64) {
	w := g.w
	for _, k := range []int{'W', 'A', 'S', 'D'} {
		in.keys[k] = false
	}
	in.l = false
	g.camX, g.camY = g.lx, g.ly
	g.dragging = false
	solid := func(m uint8) bool { return m != EMPTY && m != BEDROCK }

	// ---- goal and aim ----
	b.scanT -= dt
	if b.scanT <= 0 {
		b.scanT = 1.0
		gx, gy, ok := g.target()
		bo := g.boss
		switch {
		case bo != nil && !bo.dead:
			// keep a fighting distance around the boss
			a := math.Atan2(g.ly-bo.y, g.lx-bo.x)
			gx, gy, ok = bo.x+math.Cos(a)*(bo.r+12), bo.y+math.Sin(a)*(bo.r+12), true
		case g.door.obj == OBJ_ORE:
			gx, gy, ok = nearestCell(g, func(m uint8) bool { return m == ORE || m == CRYSTAL }, 60)
		case g.door.obj == OBJ_SURVIVE:
			gx, gy, ok = g.lx, g.ly, true
		}
		if !ok {
			gx, gy, ok = nearestCell(g, solid, 40)
		}
		if ok {
			b.goalX, b.goalY = gx, gy
			b.plan(g, gx, gy)
		}
	}
	// aim: boss (guards first), objective target, corruption close by, else rock
	ax, ay := b.goalX, b.goalY
	if bo := g.boss; bo != nil && !bo.dead {
		ax, ay = bo.x, bo.y
		bd := 1e9
		for _, s := range bo.segs {
			if s.alive && s.max > 0 {
				if d := math.Hypot(s.x-g.lx, s.y-g.ly); d < bd {
					bd, ax, ay = d, s.x, s.y
				}
			}
		}
	} else if tx, ty, ok := g.target(); ok && math.Hypot(tx-g.lx, ty-g.ly) < 30 {
		ax, ay = tx, ty
	} else if cx, cy, ok := nearestCell(g, func(m uint8) bool { return m == CORRUPT }, 12); ok {
		ax, ay = cx, cy
	} else if rx, ry, ok := nearestCell(g, solid, 25); ok {
		b.digA += dt * 0.7
		ax, ay = rx+math.Cos(b.digA)*3, ry+math.Sin(b.digA)*3
	}
	// a little spread digs tunnels wide enough to walk through
	aa := math.Atan2(ay-g.ly, ax-g.lx) + math.Sin(g.time*5)*0.35
	ad := math.Hypot(ax-g.lx, ay-g.ly)
	_ = ad
	// full-power slingshot with left held = fast autofire (what a good player does)
	in.r, in.rPress = true, false
	if !g.aiming {
		lsx, lsy := g.w2s(g.lx, g.ly)
		in.mx, in.my = int(lsx), int(lsy)
		in.rPress = true
	} else {
		in.mx = g.aimSX - int(math.Cos(aa)*80)
		in.my = g.aimSY - int(math.Sin(aa)*80)
		in.l = true
	}

	// ---- movement: follow the path ----
	mx, my := 0.0, 0.0
	for len(b.path) > 0 {
		p := b.path[0]
		if math.Hypot(float64(p[0])+0.5-g.lx, float64(p[1])+0.5-g.ly) < 0.9 {
			b.path = b.path[1:]
			continue
		}
		mx, my = float64(p[0])+0.5-g.lx, float64(p[1])+0.5-g.ly
		break
	}
	// ---- dodging overrides the path ----
	dx, dy := 0.0, 0.0
	for _, h := range g.hazards {
		if h.t < 1.1 {
			d := math.Hypot(g.lx-h.x, g.ly-h.y)
			if d < h.r+2.5 {
				f := (h.r + 2.5 - d) / (h.r + 2.5)
				if d < 0.01 {
					dx += f
				} else {
					dx += (g.lx - h.x) / d * f * 3
					dy += (g.ly - h.y) / d * f * 3
				}
			}
		}
	}
	for _, p := range g.projs {
		rx, ry := g.lx-p.x, g.ly-p.y
		d := math.Hypot(rx, ry)
		if d < 8 && rx*p.vx+ry*p.vy > 0 {
			// sidestep perpendicular to the projectile's path
			px, py := -p.vy, p.vx
			if px*rx+py*ry < 0 {
				px, py = -px, -py
			}
			l := math.Hypot(px, py) + 1e-9
			dx += px / l * (8 - d) / 8 * 2
			dy += py / l * (8 - d) / 8 * 2
		}
	}
	for _, bd := range g.bossBodies() {
		d := math.Hypot(g.lx-bd.x, g.ly-bd.y)
		lim := bd.r + 5
		if bd.part >= 1000 {
			lim = 4
		}
		if d < lim && d > 0.01 {
			dx += (g.lx - bd.x) / d * (lim - d) / lim * 3
			dy += (g.ly - bd.y) / d * (lim - d) / lim * 3
		}
	}
	// read telegraphs like a player: sidestep a charge that is winding up,
	// leave the spot a hand is about to slam, keep away from a worm's head
	if bo := g.boss; bo != nil && !bo.dead {
		if bo.dashN > 0 || bo.dashing {
			ax, ay := g.lx-bo.x, g.ly-bo.y
			l := math.Hypot(ax, ay) + 1e-9
			px, py := -ay/l, ax/l
			if math.Sin(bo.anim) < 0 {
				px, py = -px, -py
			}
			dx += px * 3
			dy += py * 3
			if bo.dashing && l < bo.r+10 && g.dashCD <= 0 {
				in.press[0x20] = true
			}
		}
		for _, h := range bo.segs {
			if bo.arch == A_HANDS && h.alive && (h.mode == 1 || h.mode == 2) {
				d := math.Hypot(g.lx-h.tx, g.ly-h.ty)
				if d < h.r+4 {
					dx += (g.lx - h.tx) / (d + 0.1) * 3
					dy += (g.ly - h.ty) / (d + 0.1) * 3
				}
			}
		}
		if bo.arch == A_WORM {
			d := math.Hypot(g.lx-bo.x, g.ly-bo.y)
			if d < 12 {
				dx += (g.lx - bo.x) / (d + 0.1) * 3
				dy += (g.ly - bo.y) / (d + 0.1) * 3
			}
		}
	}
	for yy := -4; yy <= 4; yy++ {
		for xx := -4; xx <= 4; xx++ {
			x, y := int(g.lx)+xx, int(g.ly)+yy
			if w.in(x, y) && w.mat[w.idx(x, y)] == CORRUPT {
				d := math.Max(0.5, math.Hypot(float64(xx), float64(yy)))
				dx -= float64(xx) / d / d
				dy -= float64(yy) / d / d
			}
		}
	}
	if math.Hypot(dx, dy) > 0.3 {
		mx, my = dx, dy
		if math.Hypot(dx, dy) > 1.2 && g.dashCD <= 0 {
			in.press[0x20] = true // dodge dash
		}
	}
	if mx < -0.3 {
		in.keys['A'] = true
	}
	if mx > 0.3 {
		in.keys['D'] = true
	}
	if my < -0.3 {
		in.keys['W'] = true
	}
	if my > 0.3 {
		in.keys['S'] = true
	}
}

type runResult struct {
	floor      int
	reached    bool
	cause      string
	causeObj   string
	bosses     int
	time       float64
	score      float64
	levelTime  map[string][]float64
	bossHearts []string
}

// simRun plays one run up to maxLv; returns how far it got
var lastSimGame *Game

func simRun(seed int64, maxLv int) runResult {
	rand.Seed(seed)
	g := newGame()
	lastSimGame = g
	g.set.Keys = defaultKeys
	g.meta.TutDone = true
	g.newRun()
	res := runResult{levelTime: map[string][]float64{}}
	b := &simBot{}
	dt := 1.0 / 60
	levelT := 0.0
	for step := 0; step < 60*60*120; step++ {
		switch g.st {
		case ST_DOORS:
			if g.floor >= maxLv {
				res.reached = true
				res.floor = g.floor
				res.bosses, res.score = g.bossKills, g.totalScore
				return res
			}
			g.pickDoor(rand.Intn(len(g.doors)))
			b = &simBot{}
			levelT = 0
			if g.door.obj == OBJ_BOSS {
				res.bossHearts = append(res.bossHearts, fmt.Sprintf("%d/%d", g.hearts, g.maxHearts))
			}
		case ST_REWARD:
			// prefer artifacts/balls that are not pure downside: pick the first card
			if strings.HasPrefix(g.cardTitle, "DER GIPFEL") {
				res.reached = true
				res.floor = g.floor
				res.bosses, res.score = g.bossKills, g.totalScore
				return res
			}
			g.pickCard(rand.Intn(len(g.cards)))
		case ST_SWAP:
			g.doSwap(-1)
		case ST_MERCHANT:
			for k, o := range g.offers {
				if o.heal || (o.art != nil) || (o.ball != nil && len(g.loadout) < maxSlots) {
					g.buy(k)
				}
			}
			g.st = ST_DOORS
			if a := g.shopAfter; a != nil {
				g.shopAfter = nil
				a()
			}
		case ST_OVER, ST_WIN:
			res.floor = g.floor
			res.bosses, res.score = g.bossKills, g.totalScore
			if res.cause == "" {
				res.cause = g.lastHurt
			}
			res.causeObj = objInfo[g.door.obj].name
			return res
		case ST_PLAY:
			b.step(g, dt)
			if os.Getenv("BOTDBG") != "" && int(levelT*60)%300 == 0 {
				fmt.Printf("  t=%3.0f lv=%d obj=%s pos=%.0f,%.0f goal=%.0f,%.0f path=%d balls=%d score=%.0f mult=%.2f hearts=%d keys=%v%v%v%v\n", levelT, g.floor, objInfo[g.door.obj].name, g.lx, g.ly, b.goalX, b.goalY, len(b.path), len(g.balls), g.score, g.mult, g.hearts, in.keys['W'], in.keys['A'], in.keys['S'], in.keys['D'])
			}
			lv := g.floor
			g.update(dt)
			in.endFrame()
			levelT += dt
			res.time += dt
			if g.st != ST_PLAY && g.floor == lv && (g.st == ST_REWARD || g.st == ST_DOORS || g.st == ST_MERCHANT) {
				on := objInfo[g.door.obj].name
				res.levelTime[on] = append(res.levelTime[on], levelT)
			}
			// a level that takes longer than 6 minutes counts as lost (stuck)
			if levelT > 360 && g.st == ST_PLAY {
				res.floor = g.floor
				res.cause = "zu langsam (6 min)"
				res.causeObj = objInfo[g.door.obj].name
				res.bosses, res.score = g.bossKills, g.totalScore
				return res
			}
		default:
			g.st = ST_PLAY
		}
	}
	res.floor = g.floor
	res.cause = "Abbruch"
	return res
}

func batchMain() {
	resizeFB(640, 380)
	n, from, maxLv := 100, 1, 20
	fmt.Sscan(os.Getenv("BATCH"), &n)
	if v := os.Getenv("FROM"); v != "" {
		fmt.Sscan(v, &from)
	}
	for k := 0; k < n; k++ {
		seed := int64(from + k)
		r := simRun(seed, maxLv)
		lt := []string{}
		for o, ts := range r.levelTime {
			for _, t := range ts {
				lt = append(lt, fmt.Sprintf("%s=%.0f", o, t))
			}
		}
		sort.Strings(lt)
		fmt.Printf("HEARTS %s\n", strings.Join(r.bossHearts, " "))
		fmt.Printf("RUN seed=%d reached=%v floor=%d bosses=%d time=%.0f score=%.0f cause=%q obj=%q levels=%s\n",
			seed, r.reached, r.floor, r.bosses, r.time, r.score, r.cause, r.causeObj, strings.Join(lt, ","))
	}
}

// bossBot: every normal boss once on level 5 with the human-like bot
func bossBot() {
	resizeFB(640, 380)
	wins := 0
	for _, k := range normalBosses {
		rand.Seed(int64(k) + 7)
		g := newGame()
		g.set.Keys = defaultKeys
		g.meta.TutDone = true
		g.newRun()
		g.floor = 4
		g.offerDoors()
		g.bossKind = k
		g.pickDoor(0)
		b := &simBot{}
		t := 0.0
		dmgTaken := map[string]int{}
		h := g.hearts
		for g.st == ST_PLAY && t < 200 {
			b.step(g, 1.0/60)
			g.update(1.0 / 60)
			in.endFrame()
			t += 1.0 / 60
			if g.hearts < h {
				dmgTaken[g.lastHurt]++
				h = g.hearts
			}
		}
		res := "verloren"
		left := 0.0
		if g.boss != nil {
			left = g.boss.hp / g.boss.max * 100
		}
		if g.st != ST_PLAY && g.st != ST_OVER {
			res, left = "SIEG", 0
			wins++
		} else if g.st == ST_PLAY {
			res = "Zeit"
		}
		fmt.Printf("%-24s %-9s %-8s t=%3.0fs Boss-HP übrig %3.0f%%  Treffer: %v\n", bossDefs[k].name, archInfo[bossDefs[k].arch].name, res, t, left, dmgTaken)
	}
	fmt.Printf("Siege: %d / %d\n", wins, len(normalBosses))
}

// campaign: many runs in a row with one save file; souls are spent in the
// Seelenschmiede between runs like a player would
func campaignMain() {
	resizeFB(640, 380)
	n := 500
	fmt.Sscan(os.Getenv("CAMPAIGN"), &n)
	os.Remove(savePath())
	os.Remove(runSavePath())
	weight := map[string]float64{"heart": 6, "balls": 3, "power": 2.2, "life": 1.6, "boss": 1.6, "invuln": 1.6,
		"relic": 2, "arsenal": 2, "rate": 1.3, "luck": 1.4, "bosstime": 1.3, "souls": 1.2, "revive": 4, "dash": 1.2, "move": 1.2}
	reached := 0
	for k := 0; k < n; k++ {
		r := simRun(int64(9000+k), 20)
		g := lastSimGame
		if g.st != ST_OVER && g.st != ST_WIN {
			if r.reached {
				g.won = true
			}
			g.endRun()
		}
		if r.reached {
			reached++
		}
		souls := g.lastSouls
		// spend souls: best value per cost first
		bought := 0
		for {
			best, bv := -1, 0.0
			for i, u := range metaUps {
				l := g.meta.Up[u.id]
				if l >= u.max || u.cost(l) > g.meta.Souls {
					continue
				}
				w := weight[u.id]
				if w == 0 {
					w = 1
				}
				if v := w / float64(u.cost(l)); v > bv {
					best, bv = i, v
				}
			}
			if best < 0 {
				break
			}
			u := metaUps[best]
			g.meta.Souls -= u.cost(g.meta.Up[u.id])
			g.meta.Up[u.id]++
			bought++
		}
		g.saveMeta()
		lv := 0
		for _, u := range metaUps {
			lv += minI(g.meta.Up[u.id], u.max)
		}
		fmt.Printf("CRUN %d floor=%d reached=%v score=%.0f souls=+%d upgrades=%d (+%d) cause=%q\n",
			k+1, r.floor, r.reached, r.score, souls, lv, bought, r.cause)
	}
	fmt.Printf("CAMPAIGN %d runs, reached 20: %d\n", n, reached)
}
