package main

// A more human-like test bot for balance statistics: it walks with WASD
// (breadth-first path search through the caves), dodges telegraphed impacts,
// projectiles, corruption and bosses, and aims with the mouse. Hearts are
// real - no refills, no teleports.

import (
	"fmt"
	"math/rand"
	"os"
	"sort"
	"strings"
)

func simRun(seed int64, maxLv int) runResult {
	rand.Seed(seed)
	g := newGame()
	lastSimGame = g
	g.set.Keys = defaultKeys
	g.meta.TutDone = true
	if os.Getenv("FORGEMAX") != "" {
		for _, u := range metaUps {
			g.meta.Up[u.id] = u.max
		}
	}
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
	demoMode = true // no meta progress between test runs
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
