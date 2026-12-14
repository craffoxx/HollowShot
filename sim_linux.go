//go:build linux

package main

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"math/rand"
	"os"
	"runtime"
	"runtime/debug"
	"runtime/pprof"
	"sort"
	"strings"
	"time"
)

func quitGame()         {}
func toggleFullscreen() {}

func shot(name string) {
	img := image.NewRGBA(image.Rect(0, 0, fbW*2, fbH*2))
	for y := 0; y < fbH*2; y++ {
		for x := 0; x < fbW*2; x++ {
			c := fb[(y/2)*fbW+x/2]
			img.Set(x, y, color.RGBA{uint8(c >> 16), uint8(c >> 8), uint8(c), 255})
		}
	}
	f, _ := os.Create(name)
	png.Encode(f, img)
	f.Close()
}

// test bot: relocates towards the objective and fires at it
func main() {
	if os.Getenv("INVTEST") != "" {
		resizeFB(640, 380)
		g := newGame()
		g.newRun()
		g.pickDoor(0)
		g.addBall(ballCatalog[150], false)
		g.addBall(pariaBall, false)
		for k := 0; k < 7; k++ {
			g.gainArtifact(artCatalog[k*37])
		}
		g.gainArtifact(quiverArt)
		g.gainArtifact(quiverArt)
		g.st = ST_INV
		in.mx, in.my = 330, 250
		g.render()
		shot("/tmp/bag.png")
		return
	}
	if os.Getenv("ITEMSHEET") != "" {
		itemSheet()
		return
	}
	if os.Getenv("BOSSBOT") != "" {
		bossBot()
		return
	}
	if os.Getenv("BATCH") != "" {
		batchMain()
		return
	}
	if fz := os.Getenv("FUZZ"); fz != "" {
		fuzz()
		return
	}
	if os.Getenv("SPLITTEST") != "" {
		g := newGame()
		resizeFB(640, 380)
		g.newRun()
		g.pickDoor(0)
		var split *BallVar
		for _, v := range ballCatalog {
			if v.base == B_SPLIT && len(v.traits) == 0 {
				split = v
			}
		}
		g.spawnBall(Slot{split, 3, false}, g.lx, g.ly+2, 1.2)
		maxN := 0
		for f := 0; f < 600; f++ {
			g.update(1.0 / 60)
			if len(g.balls) > maxN {
				maxN = len(g.balls)
			}
			if f%20 == 0 {
				hist := map[float64]int{}
				for _, b := range g.balls {
					hist[b.share]++
				}
				fmt.Printf("f=%3d n=%2d anteile=%v\n", f, len(g.balls), hist)
			}
		}
		fmt.Println("Teilkugel: max. gleichzeitige Kugeln aus 1 Schuss =", maxN)
		return
	}
	if v := os.Getenv("DEEPPERF"); v != "" {
		resizeFB(640, 380)
		var lv, ob int
		fmt.Sscan(v, &lv, &ob)
		g := newGame()
		g.newRun()
		g.floor = lv - 1
		g.endless = true
		g.door = Door{obj: ob, biome: 2, reward: R_SHARDS, reward2: -1}
		g.floor++
		g.loadLevel()
		g.st = ST_PLAY
		worst, at, maxSteps := 0.0, 0, 0
		for f := 0; f < 60*150 && g.st == ST_PLAY; f++ {
			g.hearts = g.maxHearts
			g.camX, g.camY = g.lx, g.ly
			a := float64(f) * 0.37
			in.mx, in.my = int(float64(fbW)/2+math.Cos(a)*80), int(float64(fbH)/2+math.Sin(a)*80)
			in.l = true
			before := g.corrN
			t0 := time.Now()
			g.update(1.0 / 60)
			if d := time.Since(t0).Seconds() * 1000; d > worst {
				worst, at = d, f
			}
			in.endFrame()
			_ = before
			if g.corrN > maxSteps {
				maxSteps = g.corrN
			}
		}
		fmt.Printf("Stufe %d Ziel %d: max update %.1fms bei Frame %d, Fäulnis max %d Zellen\n", lv, ob, worst, at, maxSteps)
		return
	}
	if os.Getenv("COMBOTEST") != "" {
		resizeFB(640, 380)
		g := newGame()
		g.newRun()
		g.door = Door{obj: OBJ_COMBO, biome: 0, reward: R_SHARDS, reward2: -1}
		g.floor = 8
		g.loadLevel()
		g.st = ST_PLAY
		fmt.Printf("Ziel x%.1f, Zeit %.0fs, braucht ca. %d Pixel, vorhanden %d\n", g.objNeed, g.objTime, g.comboPixelsNeeded(), g.comboPixelsLeft())
		// wipe almost everything: the objective becomes impossible
		for i, m := range g.w.mat {
			if m != BEDROCK && m != EMPTY && rand.Float64() < 0.99 {
				g.w.mat[i] = EMPTY
			}
		}
		h0 := g.hearts
		for f := 0; f < 90; f++ {
			g.update(1.0 / 60)
		}
		fmt.Printf("nach Leerräumen: Herzen %d -> %d, Pixel jetzt %d, Zeit %.0fs\n", h0, g.hearts, g.comboPixelsLeft(), g.objTime)
		// time-out path
		g.objTime = 0.01
		g.invuln = 0
		h1 := g.hearts
		g.update(1.0 / 60)
		fmt.Printf("Zeit abgelaufen: Herzen %d -> %d, neue Zeit %.0fs\n", h1, g.hearts, g.objTime)
		return
	}
	if os.Getenv("DAILYTEST") != "" {
		resizeFB(640, 380)
		sig := func() string {
			g := newGame()
			g.startDaily()
			out := fmt.Sprintf("mod=%s doors=", dailyMods[g.dailyMod].name)
			for _, d := range g.doors {
				out += fmt.Sprintf("%d/%d ", d.obj, d.biome)
			}
			g.pickDoor(0)
			h := 0
			for _, m := range g.w.mat {
				h = h*31 + int(m)
			}
			return out + fmt.Sprintf("world=%d hearts=%d spl=%d", h, g.maxHearts, g.splitters)
		}
		a := sig()
		rand.Float64()
		b := sig()
		fmt.Println(a)
		fmt.Println("gleich:", a == b)
		g := newGame()
		g.meta.SeenVer = gameVersion
		g.st = ST_TITLE
		g.render()
		shot("/tmp/daily.png")
		return
	}
	if os.Getenv("ACHTEST") != "" {
		resizeFB(640, 380)
		g := newGame()
		g.meta.SeenVer = gameVersion
		g.newRun()
		g.floor, g.mult = 11, 5.2
		g.checkAch(EV_TICK)
		g.render()
		shot("/tmp/ach0.png")
		g.meta.Title, g.meta.Frame = "Legende", cPink
		g.openBook(BOOK_ACH, ST_TITLE)
		g.render()
		shot("/tmp/ach1.png")
		fmt.Println("freigeschaltet:", len(g.meta.Ach), "pop:", g.achPop)
		g.st = ST_TITLE
		g.render()
		shot("/tmp/ach2.png")
		return
	}
	if os.Getenv("CURSETEST") != "" {
		resizeFB(640, 380)
		g := newGame()
		g.meta.SeenVer = gameVersion
		g.meta.CurseMax, g.meta.Curse = 6, 5
		g.newRun()
		fmt.Println("fluch", g.curse, "herzen", g.maxHearts, "splitter", g.splitters)
		deleteRun(g)
		g.st = ST_TITLE
		in.mx, in.my = fbW/2-150, 240
		g.render()
		shot("/tmp/curse.png")
		return
	}
	if os.Getenv("INTROTEST") != "" {
		resizeFB(640, 380)
		g := newGame()
		g.meta.SeenVer = gameVersion
		g.newRun()
		g.floor = 4
		g.offerDoors()
		g.pickDoor(0)
		for f := 0; f < 80; f++ {
			g.update(1.0 / 60)
		}
		g.render()
		shot("/tmp/intro.png")
		deleteRun(g)
		return
	}
	if os.Getenv("ENDTEST") != "" {
		resizeFB(640, 380)
		g := newGame()
		g.meta.SeenVer = gameVersion
		g.meta.Name = "Test"
		g.newRun()
		g.addBall(ballCatalog[B_FIRE], false)
		g.addBall(ballCatalog[B_FROST], false)
		g.addBall(ballCatalog[B_LIGHT], false)
		for i, sl := range g.loadout {
			g.dmgBy[sl.v] = float64(1000 * (i + 1))
		}
		for f := 0; f < 13; f++ {
			g.path = append(g.path, pathStep{[]int{0, 1, 2, 3, OBJ_VAULT}[f%5], f / 5, 40 + float64(f), f < 12})
		}
		g.floor, g.totalScore, g.lastHurt = 13, 123456, "Ein Schleim hat dich erwischt!"
		g.st = ST_OVER
		in.mx, in.my = fbW/2-214+8+16*4+5, 225
		g.render()
		shot("/tmp/end.png")
		fmt.Println("synergien:", g.synOn)
		g.openBook(BOOK_SYN, ST_TITLE)
		g.render()
		shot("/tmp/syn.png")
		deleteRun(g)
		return
	}
	if os.Getenv("ACHCSV") != "" {
		f, _ := os.Create(os.Getenv("ACHCSV"))
		fmt.Fprintln(f, "api_name;name;description")
		for _, a := range achList {
			fmt.Fprintf(f, "ACH_%s;%s;%s\n", a.id, a.name, a.desc)
		}
		f.Close()
		return
	}
	if os.Getenv("NAMES") != "" {
		newGame()
		for _, b := range []int{B_FIRE, B_FROST, B_POISON, B_SAEURE, B_BOMB, B_BOOM, B_MINE, B_LIGHT, B_SCHOCK, B_PRISM, B_KOMET, B_METEOR, B_SPIEGEL, B_ECHO, B_SCHWARM, B_SPORE, B_LANZE, B_LASER, B_SCHATZ, B_JUWEL, B_VOID, B_ZWILLING, B_KLON, B_DRILL, B_HAMMER} {
			fmt.Print(ballCatalog[b].name, " | ")
		}
		fmt.Println()
		for _, r := range []int{R_EWIGEFLAMME, R_FROSTSIEGEL, R_FROSTKERN, R_GIFTPHIOLE, R_SPRENGMEISTER, R_DONNERHORN, R_PRISMENSTEIN, R_KOMETENMANTEL, R_STERNENSTAUB, R_SPIEGELSCHERBE, R_ECHOSTEIN, R_BIENENKOENIGIN, R_ZIELFERNROHR, R_GOLDGANS, R_GLUECKSTALER, R_SCHWARZEPERLE, R_ZWILLINGSSTERN} {
			fmt.Print(relics[r].name, " | ")
		}
		return
	}
	if os.Getenv("TRAPTEST") != "" {
		resizeFB(640, 380)
		tot, el, en := 0, 0, 0
		for k := 0; k < 10; k++ {
			g := newGame()
			g.newRun()
			g.floor = 7
			g.offerDoors()
			g.pickDoor(1)
			for f := 0; f < 60; f++ {
				g.update(1.0 / 60)
			}
			tot += len(g.traps)
			for _, e := range g.enemies {
				en++
				if e.elite {
					el++
				}
			}
			if k == 0 {
				g.zoom = 4
				g.render()
				shot("/tmp/trap.png")
			}
			deleteRun(g)
		}
		fmt.Println("fallen/level", float64(tot)/10, "gegner", en, "elite", el)
		return
	}
	if os.Getenv("DEMOTEST") != "" {
		resizeFB(640, 380)
		g := newGame()
		g.meta.SeenVer = gameVersion
		g.st = ST_TITLE
		for f := 0; f < 60*31; f++ {
			g.update(1.0 / 60)
			in.endFrame()
		}
		fmt.Println("demo läuft:", g.demo != nil)
		for f := 0; f < 60*90 && g.demo != nil; f++ {
			g.update(1.0 / 60)
			in.endFrame()
		}
		g.render()
		shot("/tmp/demo.png")
		fmt.Println("stufe", g.demo.g.floor, "st", g.demo.g.st, "lauf gespeichert?", loadRunInfo() != nil)
		userInput++
		g.update(1.0 / 60)
		fmt.Println("nach Taste beendet:", g.demo == nil, "st", g.st)
		return
	}
	if os.Getenv("SWEEP") != "" {
		resizeFB(640, 380)
		g := newGame()
		g.meta.SeenVer = gameVersion
		g.meta.Name = "Craffox"
		g.meta.CurseMax = 3
		g.meta.Stat = map[string]int{"kill": 321, "boss": 12, "px": 2500000, "time": 40000}
		g.meta.Mast = map[string]int{"0": 900, "8": 200, "7": 1200}
		shots := []string{}
		snap := func(n string) {
			g.render()
			p := "/tmp/sw_" + n + ".png"
			shot(p)
			shots = append(shots, p)
		}
		g.st = ST_TITLE
		snap("title")
		g.openLeaderboard()
		lb.tab = 2
		snap("lb")
		g.openBook(BOOK_STATS, ST_TITLE)
		snap("stats")
		g.st = ST_SHOP
		snap("shop")
		g.daily = false
		g.newRun()
		g.pickDoor(0)
		for f := 0; f < 30; f++ {
			g.update(1.0 / 60)
		}
		g.showCards("ARTEFAKT", "Wähle eins", g.artCards(3, 0), nil)
		snap("cards")
		g.skipCards()
		g.st = ST_PAUSE
		snap("pause")
		g.openSettings(ST_TITLE)
		snap("settings")
		deleteRun(g)
		fmt.Println(strings.Join(shots, " "))
		return
	}
	if os.Getenv("NEWENTEST") != "" {
		resizeFB(640, 380)
		g := newGame()
		g.newRun()
		g.floor = 8
		g.offerDoors()
		g.pickDoor(1)
		g.enemies = nil
		sp := g.spawnEnemy(EN_SPIDER, 4)
		gl := g.spawnEnemy(EN_GOLEM, 4)
		ch := g.spawnEnemy(EN_SLIME, 4)
		ch.champ, ch.elite = "Grimmzahn", true
		for _, e := range []*Enemy{sp, gl, ch} {
			if e != nil {
				e.x, e.y = g.lx+float64(rand.Intn(9)-4), g.ly-2
			}
		}
		g.invuln = 999
		for f := 0; f < 240; f++ {
			g.update(1.0 / 60)
			in.endFrame()
		}
		g.zoom = 7
		g.render()
		shot("/tmp/newen.png")
		fmt.Println("projs", len(g.projs), "hazards", len(g.hazards), "gegner", len(g.enemies))
		g.damageEnemy(ch, 1e9)
		fmt.Println("nach Champion: st", g.st, "karten", len(g.cards), g.cardTitle)
		for k := 0; k < NEV; k++ {
			g.startEvent(k)
		}
		fmt.Println("events ok, dunkel", g.evDark, "gegner", len(g.enemies))
		deleteRun(g)
		return
	}
	if os.Getenv("BOOMPERF") != "" {
		resizeFB(640, 360)
		demoMode = true
		f, _ := os.Create("/tmp/boom.prof")
		pprof.StartCPUProfile(f)
		var tu, tr time.Duration
		frames := 0
		worst := time.Duration(0)
		for run := 0; run < 4; run++ {
			rand.Seed(int64(77 + run))
			g := newGame()
			g.newRun()
			g.floor = 6 + run*5
			g.door = Door{obj: OBJ_POINTS, biome: run, reward: R_SHARDS, reward2: -1}
			g.loadLevel()
			g.st = ST_PLAY
			g.dev.rapid = true
			bv := plainBall(B_BOMB)
			if run > 0 && run < 3 {
				bv = plainBall([]int{0, B_MINE, B_BOOM}[run])
			}
			if run == 3 {
				for _, v := range ballCatalog {
					if v.has(T_EXPLOSIV) && v.base == B_SPLIT {
						bv = v
					}
				}
			}
			g.loadout = []Slot{{bv, 5, false}}
			g.sel = 0
			for k := 0; k < 900 && g.st == ST_PLAY; k++ {
				g.hearts = g.maxHearts
				g.objNeed = 1e12
				g.banner = 0
				if k%2 == 0 {
					g.fireCD = 0
					g.fireAt(g.rnd()*6.283, 1)
				}
				if k%4 == 0 {
					for e := 0; e < 4; e++ {
						g.explode(g.lx+(g.rnd()-0.5)*40, g.ly+(g.rnd()-0.5)*30, 3, 6, cOrange)
					}
				}
				t0 := time.Now()
				g.update(1.0 / 60)
				t1 := time.Now()
				g.render()
				t2 := time.Now()
				in.endFrame()
				tu += t1.Sub(t0)
				tr += t2.Sub(t1)
				if t2.Sub(t0) > worst {
					worst = t2.Sub(t0)
				}
				frames++
			}
			fmt.Println("run", run, "t", g.time, "score", g.score, "st", g.st, "balls", len(g.balls), "parts", len(g.parts), "falls", len(g.falls))
		}
		pprof.StopCPUProfile()
		fmt.Printf("frames %d  update %.2fms  render %.2fms  worst %.1fms\n", frames, float64(tu.Microseconds())/1000/float64(frames), float64(tr.Microseconds())/1000/float64(frames), float64(worst.Microseconds())/1000)
		return
	}
	if os.Getenv("PERF") != "" {
		resizeFB(640, 360)
		demoMode = true
		var ms0, ms1 runtime.MemStats
		runtime.ReadMemStats(&ms0)
		f, _ := os.Create("/tmp/cpu.prof")
		pprof.StartCPUProfile(f)
		var tu, tr time.Duration
		frames := 0
		worst := time.Duration(0)
		for run := 0; run < 6; run++ {
			g := newGame()
			g.newRun()
			g.floor = []int{3, 7, 11, 14, 17, 22}[run]
			g.offerDoors()
			g.pickDoor(0)
			bot := &simBot{}
			for k := 0; k < 1800 && g.st == ST_PLAY; k++ {
				bot.step(g, 1.0/60)
				t0 := time.Now()
				g.update(1.0 / 60)
				t1 := time.Now()
				g.render()
				t2 := time.Now()
				in.endFrame()
				tu += t1.Sub(t0)
				tr += t2.Sub(t1)
				if t2.Sub(t0) > worst {
					worst = t2.Sub(t0)
				}
				frames++
			}
		}
		pprof.StopCPUProfile()
		runtime.ReadMemStats(&ms1)
		fmt.Printf("alloc/frame %.1f KB, GCs %d\n", float64(ms1.TotalAlloc-ms0.TotalAlloc)/1024/float64(frames), ms1.NumGC-ms0.NumGC)
		mf, _ := os.Create("/tmp/mem.prof")
		pprof.Lookup("allocs").WriteTo(mf, 0)
		mf.Close()
		fmt.Printf("frames %d  update %.2fms  render %.2fms  worst %.1fms\n", frames, float64(tu.Microseconds())/1000/float64(frames), float64(tr.Microseconds())/1000/float64(frames), float64(worst.Microseconds())/1000)
		return
	}
	if os.Getenv("LOADTIME") != "" {
		resizeFB(640, 360)
		demoMode = true
		g := newGame()
		g.newRun()
		g.endless = true
		for _, f := range []int{2, 5, 9, 14, 19, 25, 35, 45} {
			worst := time.Duration(0)
			for k := 0; k < 4; k++ {
				g.floor = f - 1
				g.offerDoors()
				t0 := time.Now()
				g.pickDoor(k % len(g.doors))
				if d := time.Since(t0); d > worst {
					worst = d
				}
			}
			fmt.Printf("Stufe %d: Laden max %v (Welt %dx%d)\n", f, worst.Round(time.Millisecond), g.w.W, g.w.H)
		}
		return
	}
	if os.Getenv("DEVTEST") != "" {
		resizeFB(640, 380)
		devEnabled = true
		g := newGame()
		g.meta.SeenVer = gameVersion
		g.newRun()
		g.pickDoor(0)
		g.update(1.0 / 60)
		g.dev.open = true
		g.dev.rar = -1
		var shots []string
		for t := 0; t < len(devTabs); t++ {
			g.dev.tab = t
			g.render()
			p := fmt.Sprintf("/tmp/dev%d.png", t)
			shot(p)
			shots = append(shots, p)
		}
		// use some cheats
		g.dev.god, g.dev.dmg10 = true, true
		g.devCheat()
		g.addBall(ballCatalog[50], true)
		g.gainArtifact(artCatalog[10])
		g.spawnEnemy(EN_GOLEM, 6)
		g.dev.open = false
		for f := 0; f < 300; f++ {
			g.update(1.0 / 60)
			in.endFrame()
		}
		fmt.Println("herzen", g.hearts, "/", g.maxHearts, "cheated", g.cheated, "kugeln", len(g.loadout), "artefakte", len(g.arts))
		g.bossKind = 3
		g.door = Door{obj: OBJ_BOSS, biome: 0, reward: R_SHARDS, reward2: -1}
		g.loadLevel()
		fmt.Println("boss", g.boss != nil, bossDefs[g.boss.kind].name)
		deleteRun(g)
		fmt.Println(strings.Join(shots, " "))
		return
	}
	if os.Getenv("WEEKTEST") != "" {
		resizeFB(640, 380)
		g := newGame()
		g.meta.SeenVer = gameVersion
		g.st = ST_TITLE
		g.render()
		shot("/tmp/week0.png")
		g.startWeekly()
		fmt.Println("weekly", g.weekly, "mods", dailyMods[g.dailyMod].name, dailyMods[g.dailyMod2].name, "fluch", g.curse, "herzen", g.maxHearts, "board", g.lbBoard(), boardSuffix(3))
		g.pickDoor(0)
		for f := 0; f < 600; f++ {
			g.update(1.0 / 60)
			in.endFrame()
		}
		fmt.Println("ghost samples", len(g.ghostRec[g.floor]))
		deleteRun(g)
		g.openLeaderboard()
		lb.tab = 3
		g.render()
		shot("/tmp/week1.png")
		return
	}
	if os.Getenv("ITEMJSON") != "" {
		newGame()
		type jb struct {
			N string   `json:"n"`
			R string   `json:"r"`
			B string   `json:"b"`
			T []string `json:"t"`
			F []string `json:"f"`
		}
		type ja struct {
			N string   `json:"n"`
			R string   `json:"r"`
			E []string `json:"e"`
			F []string `json:"f"`
		}
		var out struct {
			Balls []jb `json:"balls"`
			Arts  []ja `json:"arts"`
		}
		bvs := append([]*BallVar{}, ballCatalog...)
		sort.SliceStable(bvs, func(i, j int) bool { return bvs[i].base < bvs[j].base })
		seen := map[string]string{}
		for _, v := range bvs {
			if v.retired {
				continue
			}
			e := jb{N: v.name, R: rarInfo[v.rarity].name, B: ballDefs[v.base].name + " – " + ballDefs[v.base].desc, T: []string{}, F: []string{}}
			key := fmt.Sprint(v.base)
			tr := append([]int{}, v.traits...)
			sort.Ints(tr)
			for _, t := range tr {
				e.T = append(e.T, traitSign(t)+traits[t].desc)
				key += fmt.Sprintf(",%d", t)
				for _, d := range baseDup[v.base] {
					if d == t {
						e.F = append(e.F, "Effekt doppelt mit Grundeffekt: "+traits[t].desc)
					}
				}
			}
			if o, ok := seen[key]; ok {
				e.F = append(e.F, "gleiche Effekte wie "+o)
			}
			seen[key] = v.name
			out.Balls = append(out.Balls, e)
		}
		aseen := map[string]string{}
		for _, a := range artCatalog {
			lines := strings.Split(a.desc(), "\n")
			e := ja{N: a.name, R: rarInfo[a.rarity].name, E: lines, F: []string{}}
			key := strings.Join(lines, "|")
			if o, ok := aseen[key]; ok {
				e.F = append(e.F, "gleiche Effekte wie "+o)
			}
			aseen[key] = a.name
			out.Arts = append(out.Arts, e)
		}
		b, _ := json.Marshal(out)
		os.WriteFile(os.Getenv("ITEMJSON"), b, 0644)
		fb, fa := 0, 0
		for _, x := range out.Balls {
			if len(x.F) > 0 {
				fb++
			}
		}
		for _, x := range out.Arts {
			if len(x.F) > 0 {
				fa++
			}
		}
		fmt.Println("kugeln", len(out.Balls), "flag", fb, "artefakte", len(out.Arts), "flag", fa)
		return
	}
	if os.Getenv("RANKTEST") != "" {
		resizeFB(640, 380)
		g := newGame()
		g.meta.Name = "Craffox"
		g.newRun()
		g.floor, g.totalScore, g.lbSent = 12, 50000, true
		g.lastHurt = "Herabstürzendes Geröll von der Decke"
		g.meta.Name = ""
		g.endRun()
		g.meta.Name, g.lbSent = "Craffox", true
		lb.submitOK, lb.submitMsg = true, "In der Online-Bestenliste eingetragen!"
		lb.submitAt = time.Now().Add(-time.Second)
		lb.tab, lb.fetched = 0, time.Now()
		lb.lists[0] = []lbEntry{{name: "Anna", score: 90000}, {name: "Craffox", score: 70000}, {name: "Ben", score: 40000}}
		g.st = ST_OVER
		g.render()
		shot("/tmp/rank.png")
		r, _ := g.rankLine()
		fmt.Println(r, "|", g.deathLine)
		return
	}
	if os.Getenv("DAILYFAIR") != "" {
		sig := func(maxed bool, weekly bool) string {
			g := newGame()
			if maxed {
				for _, u := range metaUps {
					g.meta.Up[u.id] = u.max
				}
				g.meta.Mast = map[string]int{}
				for b := 0; b < NB; b++ {
					g.meta.Mast[fmt.Sprint(b)] = 99999
				}
				g.meta.CurseMax, g.meta.Curse = 10, 7
			} else {
				g.meta.Up = map[string]int{}
				g.meta.Mast = nil
				g.meta.CurseMax, g.meta.Curse = 0, 0
			}
			if weekly {
				g.startWeekly()
			} else {
				g.startDaily()
			}
			sl := ""
			for _, s := range g.loadout {
				sl += s.v.name + ";"
			}
			return fmt.Sprintf("herzen=%d spl=%d fluch=%d mods=%+v slots=%s", g.maxHearts, g.splitters, g.curse, g.mods, sl)
		}
		for _, wk := range []bool{false, true} {
			a, b := sig(false, wk), sig(true, wk)
			fmt.Println("woche", wk, "gleich:", a == b)
			if a != b {
				fmt.Println(a)
				fmt.Println(b)
			}
		}
		return
	}
	if os.Getenv("LUCKTEST") != "" {
		resizeFB(640, 360)
		demoMode = true
		play := func(seedNoise int64) (string, time.Duration) {
			g := newGame()
			g.startDaily()
			g.pickDoor(0)
			rand.Seed(seedNoise) // different "real" randomness per player
			bot := &simBot{}
			t0 := time.Now()
			n := 0
			for k := 0; k < 1200 && g.st == ST_PLAY; k++ {
				bot.step(g, 1.0/60)
				g.update(1.0 / 60)
				g.render()
				in.endFrame()
				n++
			}
			// the 5th crit roll and an enemy-kind pick right after must not depend on the player
			g.luckN = nil
			a := []float64{}
			for i := 0; i < 5; i++ {
				a = append(a, g.rnd())
			}
			return fmt.Sprintf("%.4f", a), time.Since(t0) / time.Duration(maxi(n, 1))
		}
		a, t1 := play(1)
		b, t2 := play(99)
		fmt.Println("gleiche Würfe:", a == b, a, "frame", t1, t2)
		return
	}
	if os.Getenv("CATDUMP") != "" {
		newGame()
		for _, v := range ballCatalog {
			fmt.Printf("%d|%s|%d|%v\n", v.id, v.name, v.rarity, v.retired)
		}
		return
	}
	if os.Getenv("NEWBALLTEST") != "" {
		resizeFB(640, 380)
		demoMode = true
		for b := B_ZUENDER; b < NB; b++ {
			g := newGame()
			g.newRun()
			g.pickDoor(0)
			var v *BallVar
			for _, x := range ballCatalog {
				if x.base == b && len(x.traits) == 0 {
					v = x
				}
			}
			sl := Slot{v, 3, false}
			px0 := g.mined
			for k := 0; k < 6; k++ {
				g.spawnBall(sl, g.lx, g.ly, -math.Pi/2+float64(k)*0.4)
			}
			water := 0
			for f := 0; f < 400; f++ {
				if b == B_ZUENDER && f == 40 {
					g.detonateZuender()
				}
				if b == B_WASSER && f == 120 {
					g.zoom = 8
					g.render()
					shot("/tmp/water.png")
				}
				g.update(1.0 / 60)
				in.endFrame()
			}
			for _, m := range g.w.mat {
				if m == WATER {
					water++
				}
			}
			fmt.Printf("%-16s Pixel %5d  Wasser %d\n", ballDefs[b].name, g.mined-px0, water)
		}
		// evolution + resonance
		g := newGame()
		g.newRun()
		g.pickDoor(0)
		g.loadout = []Slot{{plainBall(B_DRILL), 4, false}, {plainBall(B_FIRE), 1, false}, {plainBall(B_LAVA), 1, false}}
		g.loadout[0].lvl++
		g.offerEvolution(0)
		g.recalc()
		g.update(1.0 / 60)
		fmt.Println("Entwicklung angeboten:", g.st == ST_REWARD, g.cardTitle, "Resonanz Feuer:", g.resonance[TAG_FIRE])
		if len(g.cards) > 0 {
			g.pickCard(0)
		}
		fmt.Println("entwickelt:", g.loadout[0].evo, "feuert Typ", ballDefs[slotBase(g.loadout[0])].name)
		g.render()
		shot("/tmp/reso.png")
		return
	}
	if os.Getenv("FIXTEST") != "" {
		g := newGame()
		g.meta.TutDone, g.meta.Runs, g.meta.SeenVer, g.meta.Name = true, 5, gameVersion, ""
		g.newRun()
		g.floor = 4
		g.offerDoors()
		_, err1 := os.Stat(runSavePath())
		g.startDaily()
		g.won = true
		w0 := g.meta.Wins
		g.endRun()
		_, err2 := os.Stat(runSavePath())
		fmt.Println("normaler Run gespeichert:", err1 == nil, "nach Tages-Sieg noch da:", err2 == nil, "Siege unverändert:", g.meta.Wins == w0)
		g.ups = map[string]int{"balls": 3}
		g.recalc()
		fmt.Println("maxBalls mit Kugelvorrat 3:", g.maxBalls())
		os.WriteFile(savePath(), []byte("{kaputt"), 0644)
		g2 := newGame()
		_, err3 := os.Stat(savePath() + ".beschaedigt")
		fmt.Println("kaputte Datei gesichert:", err3 == nil, "Seelen", g2.meta.Souls)
		os.WriteFile(savePath(), []byte(`{"profile":{"set":true,"hat":-5,"race":-2},"settings":{"valid":true,"pack":99}}`), 0644)
		g3 := newGame()
		g3.render()
		fmt.Println("negativ bereinigt:", g3.meta.Prof.Hat, g3.meta.Prof.Race, "pack", g3.set.Pack)
		return
	}
	if os.Getenv("STARTSHOT") != "" {
		resizeFB(640, 380)
		g := newGame()
		g.meta.TutDone, g.meta.Runs, g.meta.SeenVer = true, 5, gameVersion
		g.meta.Curse = 3
		g.newRun()
		g.floor = 7
		g.door = Door{obj: OBJ_DEFEND, biome: 1, reward: R_SHARDS, reward2: -1, dyn: DYN_WIND}
		g.loadLevel()
		g.st = ST_PLAY
		for f := 0; f < 40; f++ {
			g.update(1.0 / 60)
		}
		g.render()
		shot("/tmp/start.png")
		return
	}
	if os.Getenv("FLIPTEST") != "" {
		resizeFB(400, 200)
		newGame()
		fillRect(0, 0, fbW, fbH, 0x1a2024)
		p := defaultProfile()
		drawAvatar(80, 170, 10, &p, 0, false, false, 1)
		drawAvatar(250, 170, 10, &p, 0, true, false, 1)
		if os.Getenv("FLIPTEST") == "2" {
			fillRect(0, 0, fbW, fbH, 0x1a2024)
			for k, id := range []int{1, 2} {
				q := defaultProfile()
				for s := 0; s < NSK; s++ {
					*q.skinPtr(s) = id
				}
				drawAvatar(70+k*140, 175, 9, &q, 0, false, false, 1.4)
			}
			q := defaultProfile()
			q.Hair, q.Hat, q.Beard = 7, 1, 0
			drawAvatar(350, 175, 9, &q, 0, false, false, 1.4)
		}
		shot("/tmp/flip.png")
		a := cachedAvatar(&p, 0, false, 1, true)
		for y := -2; y < 14; y++ {
			l := ""
			for x := -2; x < 11; x++ {
				if c, ok := a[[2]int{x, y}]; ok {
					l += fmt.Sprintf("%06x ", c)
				} else {
					l += "...... "
				}
			}
			fmt.Println(l)
		}
		return
	}
	if os.Getenv("SLOTTEST") != "" {
		resizeFB(640, 380)
		g := newGame()
		g.meta.Runs, g.meta.SeenVer, g.meta.TutDone = 5, gameVersion, true
		g.meta.Tokens = 40
		g.st = ST_TITLE
		g.render()
		shot("/tmp/s_title.png")
		g.st = ST_SLOTS
		g.render()
		shot("/tmp/s_slot0.png")
		souls0 := g.meta.Souls
		wins := 0
		for spin := 0; spin < 30; spin++ {
			g.slotSpin()
			for f := 0; g.slot.spinning && f < 400; f++ {
				g.ttime += 1.0 / 60
				g.render()
				if spin == 0 && f == 60 {
					shot("/tmp/s_slot1.png")
				}
			}
			if g.slot.prize < NSK {
				wins++
			}
		}
		g.render()
		shot("/tmp/s_slot2.png")
		own := 0
		for s := 0; s < NSK; s++ {
			if g.ownsSkin(currentSkinSet().id, s) {
				own++
			}
		}
		fmt.Println("token left", g.meta.Tokens, "part rolls", wins, "owned", own, "souls +", g.meta.Souls-souls0)
		p := g.prof()
		for s := 0; s < NSK; s++ {
			*p.skinPtr(s) = currentSkinSet().id
		}
		g.st = ST_PROFILE
		g.render()
		shot("/tmp/s_prof.png")
		// token drops
		n := 0
		for k := 0; k < 2000; k++ {
			g.floor = 5
			t0 := g.meta.Tokens
			g.tokenDrop()
			if g.meta.Tokens > t0 {
				n++
			}
		}
		fmt.Println("drop rate", float64(n)/2000)
		return
	}
	if os.Getenv("AVSHEET") != "" {
		resizeFB(640, 380)
		newGame()
		rand.Seed(5)
		fillRect(0, 0, fbW, fbH, 0x1a2024)
		for i := 0; i < 8; i++ {
			p := randomProfile()
			if os.Getenv("AVSHEET") == "2" {
				p = defaultProfile()
				p.Race, p.Hat, p.Hair, p.Eyes, p.Beard, p.TopCol = i%12, []int{0, 1, 2, 4, 5, 1, 12, 3}[i], i%8, []int{0, 1, 0, 5, 0, 7, 0, 1}[i], []int{0, 0, 2, 0, 4, 0, 1, 0}[i], i*2
			}
			x := 40 + i*76
			drawAvatar(x, 120, 5, &p, 0, false, false, 1)
			drawAvatar(x, 220, 4, &p, 1, true, false, 1.3)
			drawAvatar(x-12, 300, 2, &p, 2, false, false, 1.6)
			drawAvatar(x+14, 300, 2, &p, 0, false, true, 1.6)
			drawAvatar(x, 350, 1, &p, 0, false, false, 1.6)
		}
		shot("/tmp/av0.png")
		return
	}
	if os.Getenv("ARTSHEET") != "" {
		resizeFB(640, 380)
		newGame()
		for frame := 0; frame < 2; frame++ {
			artT = float64(frame)*0.9 + 1
			fillRect(0, 0, fbW, fbH, 0x10181a)
			seen := map[int]bool{}
			i := 0
			for _, a := range artCatalog {
				key := a.icon*10 + a.rarity
				if i >= 30 || seen[a.icon] && i < 24 || seen[key] {
					continue
				}
				seen[a.icon], seen[key] = true, true
				x, y := 8+(i%6)*104, 10+(i/6)*52
				drawArtIcon(x+16, y+18, 2, a)
				drawArtIcon(x+44, y+18, 1, a)
				drawText(x+56, y+8, clip(a.name, 46), rarInfo[a.rarity].col, 1)
				i++
			}
			for k := 0; k < 6; k++ {
				v := ballCatalog[60+k*31]
				drawBallTex(float64(24+k*104), 300, 11, v, artT)
				drawBallTex(float64(52+k*104), 300, 5, v, artT)
			}
			drawArtIcon(320, 350, 3, artCatalog[5])
			shot(fmt.Sprintf("/tmp/art%d.png", frame))
		}
		return
	}
	if os.Getenv("LOOKSHEET") != "" {
		resizeFB(640, 380)
		newGame()
		for frame := 0; frame < 2; frame++ {
			fillRect(0, 0, fbW, fbH, 0x10181a)
			// one ball per main trait plus a few rare ones
			seen := map[int]bool{}
			i := 0
			for _, v := range ballCatalog {
				if i >= 40 || v.look.mark < 0 || seen[v.look.mark] {
					continue
				}
				seen[v.look.mark] = true
				x, y := 8+(i%5)*126, 10+(i/5)*46
				drawBallTex(float64(x+14), float64(y+14), 11, v, float64(frame)*0.35+1)
				drawText(x+30, y+6, clip(v.name, 94), rarInfo[v.rarity].col, 1)
				drawText(x+30, y+16, clip(traits[v.look.mark].adj, 94), cGrey3, 1)
				i++
			}
			shot(fmt.Sprintf("/tmp/look%d.png", frame))
		}
		return
	}
	if os.Getenv("QUIPS") != "" {
		for _, c := range []string{"Herabstürzendes Geröll von der Decke", "Du bist in die Lava geraten!", "Pfeilfalle", "Spinnennetz", "Einschlag von Glutherz", "Feuerball von Glutherz", "Glutherz hat dich überrannt!", "Die Fäulnis hat dich erwischt!", "xyz"} {
			fmt.Printf("%-40s -> %s\n", c, deathQuip(c))
		}
		return
	}
	if os.Getenv("UPDCHECK") != "" {
		updCheck()
		time.Sleep(6 * time.Second)
		fmt.Println("state", upd.state, "latest", upd.latest, "check", upd.check, "url", upd.assetURL)
		return
	}
	if os.Getenv("UPDTEST") != "" {
		resizeFB(640, 380)
		g := newGame()
		g.meta.SeenVer = gameVersion
		g.st = ST_TITLE
		g.render()
		shot("/tmp/upd0.png")
		updFound("9.0.0-beta", "x")
		g.render()
		shot("/tmp/upd1.png")
		upd.state, upd.got, upd.total = 2, 7e6, 18e6
		g.render()
		shot("/tmp/upd2.png")
		upd.state = 5
		g.render()
		shot("/tmp/upd3.png")
		g.notesOpen = true
		g.render()
		shot("/tmp/upd4.png")
		return
	}
	if os.Getenv("TUTTEST") != "" {
		tutTest()
		return
	}
	if os.Getenv("PROFTEST") != "" {
		resizeFB(640, 380)
		g := newGame()
		g.meta.Name = "Dennis"
		g.meta.Runs, g.meta.SeenVer = 5, "1.3.0-beta"
		g.st = ST_TITLE
		g.render()
		shot("/tmp/p_changelog.png")
		g.meta.SeenVer = gameVersion
		in.mx, in.my = 0, 0
		g.render()
		shot("/tmp/p_title.png")
		g.st = ST_PROFILE
		g.nameEdit = "Dennis"
		for i := 0; i < 4; i++ {
			g.time = float64(i)*2.1 + 0.3
			*g.prof() = randomProfile()
			g.render()
			shot(fmt.Sprintf("/tmp/p_prof%d.png", i))
		}
		// sheet: every race x several random looks
		resizeFB(640, 380)
		fillRect(0, 0, fbW, fbH, 0x10181a)
		for r := range races {
			for k := 0; k < 6; k++ {
				p := randomProfile()
				p.Race = r
				p.Skin = k % len(races[r].skins)
				drawAvatar(30+r*50, 60+k*58, 4, &p, k%4, k%2 == 1, k%3 == 0, float64(k))
			}
		}
		shot("/tmp/p_sheet.png")
		// leaderboard with avatars
		lb.lists[0] = nil
		for i := 0; i < 25; i++ {
			pr := randomProfile()
			e := lbEntry{name: fmt.Sprintf("Spieler%d", i), score: 90000 - i*3100, stage: 30 - i, note: "normal"}
			enc := encodeProfile(&pr)
			e.prof = decodeProfile(enc)
			e.prof.Country = pr.Country
			if *e.prof != pr {
				fmt.Println("ROUNDTRIP FEHLER", enc)
			}
			e.cc = countries[pr.Country].code
			lb.lists[0] = append(lb.lists[0], e)
		}
		lb.fetched = time.Now()
		g.st = ST_LB
		g.render()
		shot("/tmp/p_lb.png")
		*g.prof() = randomProfile()
		g.prof().Pack = 2
		g.newRun()
		g.door = Door{obj: 0, biome: 1, reward: R_SHARDS, reward2: -1}
		g.floor++
		g.loadLevel()
		g.st = ST_PLAY
		for i := 0; i < 260; i++ {
			in.keys[0x44] = i > 230
			g.update(1.0 / 60)
		}
		in.keys[0x44] = false
		g.render()
		shot("/tmp/p_game.png")
		g.zoom = 2
		g.render()
		shot("/tmp/p_zoom2.png")
		return
	}
	if os.Getenv("FORGETEST") != "" {
		resizeFB(640, 380)
		g := newGame()
		g.meta.Souls = 340
		g.meta.Up = map[string]int{"power": 3, "start": 20, "heart": 1, "eff": 7}
		g.st = ST_SHOP
		in.mx, in.my = 100, 100
		g.render()
		shot("/tmp/f_forge.png")
		g.forgeCat = 3
		g.meta.Up["revive"] = 1
		g.render()
		shot("/tmp/f_forge2.png")
		return
	}
	if os.Getenv("MERCHTEST") != "" {
		resizeFB(640, 380)
		g := newGame()
		g.newRun()
		g.splitters = 90
		for g.st != ST_MERCHANT {
			g.openShop(nil)
		}
		for k, o := range g.offers {
			if o.art != nil && o.art.stack {
				g.buy(k)
				g.buy(k)
				fmt.Println("Kristall-Kaeufe:", g.arts, "sold:", g.offers[k].sold)
			}
		}
		g.render()
		in.mx, in.my = 640-232-10-((640-232-30)/2)-0, 160
		// hover the middle ball
		in.mx, in.my = 10+92+60+30, 170
		g.render()
		shot("/tmp/m_shop.png")
		in.mx, in.my = 157, 78
		g.render()
		shot("/tmp/m_shop2.png")
		return
	}
	if os.Getenv("BOSSALL") != "" {
		bossAll()
		return
	}
	if os.Getenv("PARIATEST") != "" {
		g := newGame()
		resizeFB(640, 380)
		g.newRun()
		g.pickDoor(0)
		for _, neg := range []int{0, 5, 10} {
			g.negCache = neg
			b := g.spawnBall(Slot{ballCatalog[NB-1], 1, false}, g.lx, g.ly, 1)
			b2 := g.spawnBall(Slot{ballCatalog[B_BASIC], 1, false}, g.lx, g.ly, 1)
			fmt.Printf("Nachteile %2d: Paria %.2f Schaden/Treffer  (Kiesel %.2f)\n", neg, g.bd(b), g.bd(b2))
		}
		return
	}
	if os.Getenv("MUSTEST") != "" {
		for id := MUS_MOSS; id < NMUS; id++ {
			t0 := time.Now()
			b := music(id)
			fmt.Printf("track %d: %.0fs, render %v\n", id, float64(len(b))/mixRateF, time.Since(t0).Round(time.Millisecond))
			f, _ := os.Create(fmt.Sprintf("/tmp/mus%d.wav", id))
			n := len(b)
			hdr := []byte("RIFF")
			le := func(v uint32, k int) {
				for i := 0; i < k; i++ {
					hdr = append(hdr, byte(v>>(8*i)))
				}
			}
			le(uint32(36+n*2), 4)
			hdr = append(hdr, []byte("WAVEfmt ")...)
			le(16, 4)
			le(1, 2)
			le(1, 2)
			le(uint32(mixRate), 4)
			le(uint32(mixRate*2), 4)
			le(2, 2)
			le(16, 2)
			hdr = append(hdr, []byte("data")...)
			le(uint32(n*2), 4)
			for _, v := range b {
				le(uint32(uint16(int16(v*30000))), 2)
			}
			f.Write(hdr)
			f.Close()
		}
		return
	}
	if os.Getenv("SONGTEST") != "" {
		t0 := time.Now()
		decodeSong()
		raw, _ := os.ReadFile("/home/claude/adpcmtool/song.raw")
		var sig, noise float64
		for i := 1000; i < len(songData)-1000 && i*2+1 < len(raw); i++ {
			o := float64(int16(binary.LittleEndian.Uint16(raw[i*2:]))) / 32768 * 0.9
			d := float64(songData[i]) - o
			sig += o * o
			noise += d * d
		}
		fmt.Printf("song: %d samples (%.0fs), decode %v, SNR %.1f dB\n", len(songData), float64(len(songData))/mixRateF, time.Since(t0).Round(time.Millisecond), 10*math.Log10(sig/noise))
		g := newGame()
		resizeFB(640, 380)
		for k := 0; k < 30; k++ {
			g.update(1.0 / 60)
		}
		for tab := 0; tab < 3; tab++ {
			g.openSettings(ST_TITLE)
			g.setTab = tab
			g.render()
			shot(fmt.Sprintf("/tmp/s_set%d.png", tab))
		}
		return
	}
	if os.Getenv("AUDIOTEST") != "" {
		initSounds()
		for id := 0; id < NMUS; id++ {
			t0 := time.Now()
			m := music(id)
			var sum, peak float64
			for _, v := range m {
				sum += float64(v * v)
				if math.Abs(float64(v)) > peak {
					peak = math.Abs(float64(v))
				}
			}
			fmt.Printf("track %d: %.1fs long, render %v, rms %.3f peak %.2f\n", id, float64(len(m))/mixRateF, time.Since(t0).Round(time.Millisecond), math.Sqrt(sum/float64(len(m))), peak)
			writeWav(fmt.Sprintf("/tmp/mus%d.wav", id), m)
		}
		audioOn = true
		setMusic(music(MUS_ACT1))
		buf := make([]int16, 512)
		clip := 0
		for k := 0; k < 400; k++ {
			if k%3 == 0 {
				playSoundV(sndHit, 0.7, 0.9)
				playSound(sndBreak)
				playSound(sndShoot)
			}
			if k%40 == 0 {
				playSound(sndBoom)
				playSound(sndZap)
			}
			mixInto(buf)
			for _, v := range buf {
				if v > 29500 || v < -29500 {
					clip++
				}
			}
		}
		fmt.Println("mixer ok, voices", len(voices), "near-clip samples", clip)
		return
	}
	if os.Getenv("ENEMYTEST") != "" {
		resizeFB(640, 380)
		for _, ob := range []int{OBJ_TIME, OBJ_ARENA} {
			for bi := 0; bi < 3; bi++ {
				rand.Seed(int64(500 + ob*10 + bi))
				g := newGame()
				g.meta.TutDone, g.meta.Runs, g.meta.SeenVer = true, 5, gameVersion
				g.newRun()
				g.floor = 9
				g.door = Door{obj: ob, biome: []int{BI_MOSS, BI_MUSH, BI_VOID}[bi], reward: R_SHARDS, reward2: -1}
				g.loadLevel()
				g.st = ST_PLAY
				start := len(g.enemies)
				kinds := map[int]int{}
				for _, e := range g.enemies {
					kinds[e.kind]++
				}
				hurts := 0
				for f := 0; f < 60*90 && g.st == ST_PLAY && !g.objDone; f++ {
					h := g.hearts
					if f%20 == 0 {
						tx, ty, ok := g.target()
						a := float64(f) * 0.7
						if ok {
							a = math.Atan2(ty-g.ly, tx-g.lx)
						}
						g.fireAt(a, 1)
						g.fireCD = 0
					}
					g.update(1.0 / 60)
					if g.hearts < h {
						hurts++
					}
					g.hearts = g.maxHearts
					if f == 60*8 && bi == 1 && ob == OBJ_ARENA {
						g.banner = 0
						g.enemies = append(g.enemies, &Enemy{kind: EN_BAT, x: g.lx + 5, y: g.ly - 3, hp: 1, max: 1, r: 0.7},
							&Enemy{kind: EN_SLIME, x: g.lx - 5, y: g.ly, hp: 1, max: 2, r: 1, size: 2},
							&Enemy{kind: EN_WORM, x: g.lx + 2, y: g.ly + 4, hp: 1, max: 1, r: 0.8, seg: [][2]float64{{g.lx + 3, g.ly + 4}, {g.lx + 4, g.ly + 4}, {g.lx + 5, g.ly + 5}, {g.lx + 6, g.ly + 5}}})
						for _, e := range g.enemies {
							i := g.w.idx(int(e.x), int(e.y))
							g.w.rev[i] = 1
						}
						g.camX, g.camY = g.lx, g.ly
						g.render()
						shot("/tmp/enemies.png")
					}
				}
				fmt.Printf("%-10s %-14s Gegner start %d %v  danach %d  Welle %d  Treffer abbekommen %d  fertig %v\n", objInfo[ob].name, biomes[g.bi].name, start, kinds, len(g.enemies), g.arenaWave, hurts, g.objDone)
			}
		}
		return
	}
	if os.Getenv("GOALTEST") != "" {
		resizeFB(640, 380)
		for _, ob := range []int{OBJ_ESCAPE, OBJ_RISE, OBJ_DRILL, OBJ_HEART, OBJ_DESCENT, OBJ_DEFEND, OBJ_SHOTS, OBJ_ROOMS} {
			rand.Seed(int64(400 + ob))
			g := newGame()
			g.meta.TutDone, g.meta.Runs, g.meta.SeenVer = true, 5, gameVersion
			g.newRun()
			g.floor = 7
			g.door = Door{obj: ob, biome: 1, reward: R_SHARDS, reward2: -1}
			g.loadLevel()
			g.st = ST_PLAY
			for f := 0; f < 60*40 && g.st == ST_PLAY; f++ {
				g.hearts = g.maxHearts
				if f%40 == 0 {
					tx, ty, _ := g.target()
					g.fireAt(math.Atan2(ty-g.ly, tx-g.lx), 1)
					g.fireCD = 0
				}
				g.update(1.0 / 60)
				if f == 60*6 {
					g.banner = 0
					g.render()
					shot(fmt.Sprintf("/tmp/goal%d.png", ob))
				}
			}
			p, txt := g.objProgress()
			fmt.Printf("%-15s nach 40s: %.0f%% %s  st=%d\n", objInfo[ob].name, p*100, txt, g.st)
			// force completion paths
			switch ob {
			case OBJ_ESCAPE, OBJ_RISE, OBJ_DESCENT, OBJ_ROOMS:
				g.lx, g.ly = float64(g.w.ex)+0.5, float64(g.w.ey)+0.5
			case OBJ_DEFEND:
				g.objTime = 0
			case OBJ_SHOTS:
				for _, i := range g.w.heartCells {
					g.damage(i, 1e9)
				}
			case OBJ_DRILL:
				g.drillY = g.objNeed
			case OBJ_HEART:
				for _, i := range g.w.heartCells {
					g.damage(i, 1e9)
				}
			}
			for f := 0; f < 10 && g.st == ST_PLAY; f++ {
				g.update(1.0 / 60)
			}
			fmt.Println("  abgeschlossen:", g.objDone)
		}
		return
	}
	if os.Getenv("DYNTEST") != "" {
		resizeFB(640, 380)
		for k := 1; k < NDYN+NMOD-1; k++ {
			rand.Seed(int64(900 + k))
			g := newGame()
			g.meta.TutDone, g.meta.Runs, g.meta.SeenVer = true, 5, gameVersion
			g.newRun()
			g.floor = 8
			d := Door{obj: OBJ_POINTS, biome: 2, reward: R_SHARDS, reward2: -1}
			name := ""
			if k < NDYN {
				d.dyn, name = k, dynInfo[k].name
			} else {
				d.mod = k - NDYN + 1
				name = modInfo[d.mod].name
			}
			g.door = d
			g.loadLevel()
			g.st = ST_PLAY
			hurts := 0
			for f := 0; f < 60*30 && g.st == ST_PLAY; f++ {
				if g.hearts < g.maxHearts {
					hurts++
				}
				g.hearts = g.maxHearts
				if f%30 == 0 {
					tx, ty, _ := g.target()
					g.fireAt(math.Atan2(ty-g.ly, tx-g.lx)+g.rnd()-0.5, 1)
					g.fireCD = 0
				}
				g.update(1.0 / 60)
				if f == 60*12 {
					g.banner = 0
					g.render()
					shot(fmt.Sprintf("/tmp/dyn%d.png", k))
				}
			}
			p, _ := g.objProgress()
			fmt.Printf("%-20s 30s: Punkte %.0f%%  Treffer %d  Kugeln %d  regrow %d\n", name, p*100, hurts, len(g.balls), len(g.regrow))
		}
		return
	}
	if os.Getenv("DOORTEST") != "" {
		resizeFB(640, 380)
		g := newGame()
		g.meta.TutDone, g.meta.Runs, g.meta.SeenVer = true, 5, gameVersion
		g.newRun()
		g.floor = 6
		g.offerDoors()
		g.doors[1] = Door{obj: OBJ_COMBO, biome: 5, reward: R_SPEED, reward2: R_DMG, elite: true}
		g.doors[0] = Door{obj: OBJ_CHESTS, biome: 4, reward: R_RELIC, reward2: R_LIFE, mod: MOD_HASTE}
		g.doors[2] = Door{obj: OBJ_VAULT, biome: 3, reward: R_SHARDS, reward2: -1}
		if os.Getenv("DOORDYN") != "" {
			g.doors[0] = Door{obj: OBJ_SURVIVE, biome: 2, reward: R_SPEED, reward2: R_DMG, elite: true, dyn: DYN_GRAV}
			g.doors[1] = Door{obj: OBJ_SHOTS, biome: 5, reward: R_LIFE, reward2: R_DMG, mod: MOD_REGROW}
			g.doors[2] = Door{obj: OBJ_HEART, biome: 5, reward: R_DMG, reward2: -1, dyn: DYN_CAVEIN}
		}
		g.lockUntil = 0
		g.render()
		shot("/tmp/doors.png")
		for _, dd := range []Door{{obj: OBJ_VAULT, biome: 1, reward: R_SHARDS, reward2: -1}, {obj: OBJ_EXIT, biome: 0, reward: R_SHARDS, reward2: -1, mod: MOD_DARK}} {
			g.door = dd
			g.floor++
			g.loadLevel()
			g.st = ST_PLAY
			for f := 0; f < 300; f++ {
				g.hearts = g.maxHearts
				g.update(1.0 / 60)
			}
			g.banner = 0
			g.render()
			shot(fmt.Sprintf("/tmp/door_%d.png", dd.obj))
			fmt.Println(objInfo[dd.obj].name, "mod", dd.mod, "st", g.st, "objTime", g.objTime)
		}
		for k := 0; k < 4; k++ {
			g.door = Door{obj: OBJ_EXIT, biome: k, reward: R_SHARDS, reward2: -1}
			g.loadLevel()
			g.st = ST_PLAY
			g.startEvent(k)
			for f := 0; f < 240; f++ {
				g.hearts = g.maxHearts
				g.update(1.0 / 60)
			}
			fmt.Println("Ereignis", eventNames[k], "falls", len(g.falls), "gold", g.evGold, "corr", g.corrN)
		}
		return
	}
	if os.Getenv("SHAPETEST") != "" {
		resizeFB(640, 380)
		for sh := 0; sh < len(shapeNames); sh++ {
			rand.Seed(int64(300 + sh))
			forceShape = sh
			g := newGame()
			g.meta.TutDone, g.meta.Runs = true, 5
			g.newRun()
			g.floor = 12
			g.door = Door{obj: OBJ_EXIT, biome: sh % len(biomes), reward: R_SHARDS, reward2: -1}
			g.loadLevel()
			w := g.w
			fillRect(0, 0, fbW, fbH, cBlack)
			sc := math.Min(float64(fbW)/float64(w.W), float64(fbH-20)/float64(w.H))
			for y := 0; y < w.H; y++ {
				for x := 0; x < w.W; x++ {
					m := w.mat[w.idx(x, y)]
					c := uint32(0x101418)
					if m != EMPTY {
						c = w.tex[m][1]
					}
					fillRect(int(float64(x)*sc), 20+int(float64(y)*sc), int(sc+1), int(sc+1), c)
				}
			}
			for _, p := range w.portals {
				fillCircle(p.x*sc, 20+p.y*sc, 3, p.col)
			}
			drawText(4, 4, fmt.Sprintf("%s  %dx%d  Fossil:%v", shapeNames[sh], w.W, w.H, w.fossil), cWhite, 1)
			shot(fmt.Sprintf("/tmp/shape%d.png", sh))
			fmt.Println(shapeNames[sh], "Pixel", g.levelPixels(), "Ziel", g.objNeed)
		}
		return
	}
	if os.Getenv("OBJTEST") != "" {
		resizeFB(640, 380)
		for k := 0; k < 4; k++ {
			rand.Seed(int64(200 + k))
			g := newGame()
			g.meta.TutDone, g.meta.Runs = true, 5
			g.newRun()
			g.floor = 6 + k*3
			g.door = Door{obj: OBJ_TIME, biome: k, reward: R_SHARDS, reward2: -1}
			g.loadLevel()
			g.st = ST_PLAY
			w := g.w
			cnt := map[uint8]int{}
			for _, m := range w.mat {
				cnt[m]++
			}
			fmt.Printf("Feld %dx%d: Fässer %d Gas %d Geröll %d Türen %d Schalter %d Portale %d\n", w.W, w.H, cnt[BARREL]/4, cnt[GAS], cnt[SAND], cnt[DOORW], cnt[SWITCH], len(w.portals))
			// reveal everything for the screenshot
			for i := range w.rev {
				w.rev[i] = 1
				g.paint(i)
			}
			// open the switch, blow a barrel, undermine scree
			for i, m := range w.mat {
				if m == SWITCH {
					g.damage(i, 1e9)
					break
				}
			}
			for i, m := range w.mat {
				if m == BARREL {
					g.lx, g.ly = float64(i%w.W)+0.5, float64(i/w.W)-6
					g.damage(i, 1e9)
					break
				}
			}
			for f := 0; f < 120; f++ {
				g.hearts = g.maxHearts
				g.update(1.0 / 60)
			}
			c2 := 0
			for _, m := range w.mat {
				if m == DOORW {
					c2++
				}
			}
			fmt.Println("  Türen nach Schalter:", c2, "Herzen", g.hearts)
			if len(w.portals) > 0 {
				g.zoom = 6
				g.banner = 0
				g.camX, g.camY = w.portals[0].x, w.portals[0].y
				g.render()
				shot(fmt.Sprintf("/tmp/obj%d.png", k))
			}
		}
		return
	}
	if os.Getenv("BIOMETEST") != "" {
		resizeFB(640, 380)
		for bi := 0; bi < len(biomes); bi++ {
			rand.Seed(int64(100 + bi))
			g := newGame()
			g.meta.TutDone, g.meta.Runs = true, 5
			g.newRun()
			g.floor = 6
			g.door = Door{obj: OBJ_TIME, biome: bi, reward: R_SHARDS, reward2: -1}
			g.loadLevel()
			g.st = ST_PLAY
			count := func(m uint8) int {
				n := 0
				for _, x := range g.w.mat {
					if x == m {
						n++
					}
				}
				return n
			}
			c0 := [4]int{count(MOSS) + count(BLOOM), count(BUMPER), count(ICICLE), count(LAVA)}
			if bi == BI_MAGMA {
				w := g.w
				sumY := func() int {
					n := 0
					for i, m := range w.mat {
						if m == LAVA {
							n += i / w.W
						}
					}
					return n
				}
				for i, m := range w.mat {
					if m == LAVA && w.mat[i+w.W] != LAVA {
						x, y := i%w.W, i/w.W
						for k := 1; k < 12 && y+k < w.H-1; k++ {
							for dx := -1; dx <= 1; dx++ {
								w.set(x+dx, y+k, EMPTY)
							}
						}
						break
					}
				}
				y0 := sumY()
				for f := 0; f < 120; f++ {
					g.biomeTick(1.0 / 60)
				}
				fmt.Println("  lava fließt:", sumY()-y0, "Zeilen nach unten")
			}
			t0 := time.Now()
			maxFalls := 0
			for f := 0; f < 60*25 && g.st == ST_PLAY; f++ {
				g.hearts = g.maxHearts
				if f%25 == 0 {
					g.fireAt(float64(f)*0.53, 1)
					g.fireCD = 0
				}
				g.update(1.0 / 60)
				if len(g.falls) > maxFalls {
					maxFalls = len(g.falls)
				}
				if f == 60*12 {
					g.zoom = 3
					g.camX, g.camY = g.lx, g.ly+20
					g.render()
					shot(fmt.Sprintf("/tmp/bio%d.png", bi))
				}
			}
			fmt.Println("  status", g.st, "zeit", g.time, "dug", len(g.dug))
			c1 := [4]int{count(MOSS) + count(BLOOM), count(BUMPER), count(ICICLE), count(LAVA)}
			fmt.Printf("%-14s moos %d->%d bumper %d icicle %d->%d lava %d->%d falls(max) %d grav %d mined %d %.1fs\n",
				biomes[bi].name, c0[0], c1[0], c0[1], c0[2], c1[2], c0[3], c1[3], maxFalls, g.gravDir, g.mined, time.Since(t0).Seconds())
		}
		return
	}
	if os.Getenv("CAMPAIGN") != "" {
		campaignMain()
		return
	}
	if os.Getenv("RUNSAVETEST") != "" {
		resizeFB(640, 380)
		g := newGame()
		g.meta.Runs, g.meta.TutDone, g.meta.SeenVer = 3, true, gameVersion
		g.newRun()
		g.floor, g.splitters, g.bossKills = 7, 99, 1
		g.addBall(ballCatalog[150], false)
		g.loadout[0].lvl = 4
		g.gainArtifact(artCatalog[12])
		g.gainArtifact(artCatalog[200])
		g.recalc()
		g.offerDoors()
		g2 := newGame()
		r := g2.runSaved
		fmt.Println("gespeichert:", r != nil)
		g2.st = ST_TITLE
		g2.meta.Runs, g2.meta.TutDone, g2.meta.SeenVer = 3, true, gameVersion
		g2.render()
		shot("/tmp/rs_title.png")
		ok := g2.continueRun(r)
		fmt.Println("fortgesetzt:", ok, "stufe", g2.floor, "splitter", g2.splitters, "kugeln", len(g2.loadout), "lvl0", g2.loadout[0].lvl, "artefakte", len(g2.arts), "herzen", g2.hearts, g2.maxHearts, "st", g2.st, "tueren", len(g2.doors))
		g2.endRun()
		fmt.Println("nach Tod gelöscht:", loadRunInfo() == nil)
		return
	}
	if os.Getenv("RELICTEST") != "" {
		resizeFB(640, 380)
		for _, boss := range []bool{false, true} {
			for k := 0; k < NREL; k++ {
				rand.Seed(int64(k))
				g := newGame()
				g.newRun()
				g.floor = 4
				ob := OBJ_TIME
				if boss {
					g.floor, ob = 5, OBJ_BOSS
				}
				var art *Artifact
				for _, a := range artCatalog {
					if a.kind == k && len(a.effects) == 0 {
						art = a
					}
				}
				g.gainArtifact(art)
				g.recalc()
				g.door = Door{obj: ob, biome: 1, reward: R_SHARDS, reward2: -1}
				g.loadLevel()
				g.st = ST_PLAY
				sl := g.loadout[0]
				m0, sp0 := g.mined, g.splitters
				hurts := 0
				for f := 0; f < 60*15 && g.st == ST_PLAY; f++ {
					if f%30 == 0 {
						a := float64(f) * 0.41
						if g.boss != nil {
							a = math.Atan2(g.boss.y-g.ly, g.boss.x-g.lx)
						}
						g.slingNow = f%60 == 0
						g.fireAt(a, 1)
						g.slingNow = false
						g.fireCD = 0
					}
					if f%200 == 100 {
						g.invuln = 0
						if !g.hurt("test") {
							hurts++
						}
						g.hearts = g.maxHearts
					}
					if f == 300 {
						g.dashT, g.dashCD = 0.16, 1
					}
					g.update(1.0 / 60)
					_ = sl
				}
				bh := 0.0
				if g.boss != nil {
					bh = g.boss.hp
				}
				fmt.Printf("%v %-20s pixel=%5d splitter=%+4d balls=%3d hearts=%d/%d bossHP=%.0f st=%d\n", boss, relics[k].name, g.mined-m0, g.splitters-sp0, len(g.balls), g.hearts, g.maxHearts, bh, g.st)
			}
		}
		return
	}
	if os.Getenv("BALLSHEET") != "" {
		resizeFB(640, 380)
		buildBallCatalog()
		fillRect(0, 0, fbW, fbH, 0x10181a)
		i := 0
		for _, v := range ballCatalog {
			if len(v.traits) != 0 {
				continue
			}
			x, y := 10+(i%6)*105, 8+(i/6)*37
			drawBallTex(float64(x+12), float64(y+12), 10, v, 0.7)
			drawText(x+26, y+8, clip(v.name, 78), cWhite, 1)
			i++
		}
		shot("/tmp/ballsheet.png")
		return
	}
	if os.Getenv("TYPETEST") != "" {
		resizeFB(640, 380)
		for _, boss := range []bool{false, true} {
			for t := 0; t < NB; t++ {
				rand.Seed(int64(t))
				g := newGame()
				g.newRun()
				g.floor = 4
				ob := OBJ_SURVIVE
				if boss {
					g.floor = 5
					ob = OBJ_BOSS
				}
				g.door = Door{obj: ob, biome: 1, reward: R_SHARDS, reward2: -1}
				g.loadLevel()
				g.st = ST_PLAY
				var bv *BallVar
				for _, v := range ballCatalog {
					if v.base == t && len(v.traits) == 0 {
						bv = v
					}
				}
				sl := Slot{bv, 3, false}
				g.loadout = []Slot{sl}
				g.sel = 0
				m0 := g.mined
				bhp := 0.0
				if g.boss != nil {
					bhp = g.boss.hp
				}
				maxB := 0
				for f := 0; f < 60*8 && g.st == ST_PLAY; f++ {
					g.hearts = g.maxHearts
					if f%45 == 0 {
						a := float64(f) * 0.37
						if g.boss != nil {
							a = math.Atan2(g.boss.y-g.ly, g.boss.x-g.lx) + (rand.Float64()-0.5)*0.6
						}
						g.spawnBall(sl, g.lx, g.ly, a)
					}
					g.update(1.0 / 60)
					if len(g.balls) > maxB {
						maxB = len(g.balls)
					}
					if f == 200 && t >= B_BOOM && !boss {
						g.render()
					}
				}
				bd := 0.0
				if g.boss != nil {
					bd = bhp - g.boss.hp
				}
				fmt.Printf("%v %-18s pixel=%5d bossdmg=%7.0f maxballs=%d st=%d\n", boss, ballDefs[t].name, g.mined-m0, bd, maxB, g.st)
			}
		}
		return
	}
	if os.Getenv("DUMP") != "" {
		buildBallCatalog()
		buildRelicCatalog()
		fb, _ := os.Create("/tmp/balls.tsv")
		for i, v := range ballCatalog {
			fmt.Fprintf(fb, "%d\t%s\t%s\t%d\t%s\n", i, v.name, rarInfo[v.rarity].name, v.base, strings.ReplaceAll(v.desc(), "\n", " | "))
		}
		fb.Close()
		fa, _ := os.Create("/tmp/arts.tsv")
		for i, a := range artCatalog {
			fmt.Fprintf(fa, "%d\t%s\t%s\t%s\n", i, a.name, rarInfo[a.rarity].name, strings.ReplaceAll(a.desc(), "\n", " | "))
		}
		fa.Close()
		return
	}
	if os.Getenv("CATALOG") != "" {
		buildBallCatalog()
		buildRelicCatalog()
		var rb, ra [NRAR]int
		names := map[string]bool{}
		for _, v := range ballCatalog {
			rb[v.rarity]++
			names[v.name] = true
		}
		an := map[string]bool{}
		for _, a := range artCatalog {
			ra[a.rarity]++
			an[a.name] = true
		}
		fmt.Println("balls", len(ballCatalog), "unique names", len(names), "by rarity", rb)
		if os.Getenv("RANKS") != "" {
			for r := 0; r < NRAR; r++ {
				var lo, hi *BallVar
				for _, v := range ballCatalog {
					if v.rarity == r && v.base != B_PARIA {
						if lo == nil || v.power < lo.power {
							lo = v
						}
						if hi == nil || v.power > hi.power {
							hi = v
						}
					}
				}
				fmt.Printf("  %-12s weakest %.2f %-44s strongest %.2f %s\n", rarInfo[r].name, lo.power, lo.name, hi.power, hi.name)
			}
			for r := 0; r < NRAR; r++ {
				var lo, hi *Artifact
				for _, a := range artCatalog {
					if a.rarity == r && !a.stack {
						if lo == nil || a.power < lo.power {
							lo = a
						}
						if hi == nil || a.power > hi.power {
							hi = a
						}
					}
				}
				fmt.Printf("  %-12s %.2f [%s]  ..  %.2f [%s]\n", rarInfo[r].name, lo.power, strings.ReplaceAll(lo.desc(), "\n", "; "), hi.power, strings.ReplaceAll(hi.desc(), "\n", "; "))
			}
		}
		fmt.Println("arts ", len(artCatalog), "unique names", len(an), "by rarity", ra)
		for _, i := range []int{0, 12, 13, 20, 50, 120, 200, 299} {
			v := ballCatalog[i]
			fmt.Printf("  B%-3d %-12s neg=%d %s | %s\n", i, rarInfo[v.rarity].name, v.neg, v.name, v.desc())
		}
		for _, i := range []int{0, 7, 100, 250, 299} {
			a := artCatalog[i]
			fmt.Printf("  A%-3d %-12s %s | %s\n", i, rarInfo[a.rarity].name, a.name, a.desc())
		}
		return
	}
	initSounds()
	resizeFB(640, 380)
	g := newGame()
	g.meta.Up["arsenal"] = 2
	for k := 0; k < 60; k++ {
		g.update(1.0 / 60)
	}
	g.render()
	shot("/tmp/s_title.png")
	g.newRun()
	g.render()
	shot("/tmp/s_doors0.png")
	if pk := os.Getenv("PACK"); pk != "" {
		g.set.Pack = int(pk[0] - '0')
	}
	if bt := os.Getenv("BOSSTEST"); bt != "" {
		act := int(bt[0] - '0')
		for k := 0; k < 3+act*2; k++ {
			g.addBall(randomBallOf(rollRarity(0.5)), false)
		}
		for k := range g.loadout {
			g.loadout[k].lvl = 1 + act
		}
		g.mods.dmg += 0.3 * float64(act)
		g.mods.maxBalls += act * 2
		g.floor = act*5 - 1
		g.offerDoors()
	}
	dt := 1.0 / 60
	shots := map[int]bool{}
	hard := os.Getenv("HARD") != ""
	if v := os.Getenv("START"); v != "" {
		fmt.Sscan(v, &g.floor)
		g.endless = g.floor >= 20
		g.offerDoors()
	}
	for g.st != ST_WIN && g.st != ST_OVER {
		if g.st == ST_DOORS {
			if g.floor >= simMaxLv() {
				fmt.Printf("== Stufe %d erreicht, endless=%v, Seelen-Vorschau=%d\n", g.floor, g.endless, g.floor*3+g.bossKills*15+g.chests+int(20*math.Log10(1+g.totalScore/10000)))
				return
			}
			if g.floor == 3 {
				g.render()
				shot("/tmp/s_doors.png")
			}
			k := rand.Intn(len(g.doors))
			// force variety in screenshots
			for i, d := range g.doors {
				if d.obj == []int{OBJ_POINTS, OBJ_TIME, OBJ_ORE, OBJ_RUNES, OBJ_CHESTS, OBJ_SURVIVE, OBJ_COMBO, OBJ_EXIT, OBJ_GOLD, OBJ_PURGE}[g.floor%10] {
					k = i
				}
			}
			g.pickDoor(k)
			fmt.Printf("level %2d %-13s map=%3dx%-3d need=%-8.0f ", g.floor, objInfo[g.door.obj].name, g.w.W, g.w.H, g.objNeed)
			startFrame := 0
			done := false
			for t := 0; t < 60*150 && !done; t++ {
				startFrame++
				if g.st == ST_REWARD {
					g.pickCard(0)
				}
				if g.st == ST_SWAP {
					if len(shots) == 3 {
						g.render()
						shot("/tmp/s_swap.png")
					}
					g.doSwap(-1)
				}
				if g.st == ST_PLAY {
					w := g.w
					tx, ty, ok := g.target()
					if !ok {
						tx, ty = float64(w.W/2), float64(w.H)
					}
					if t%150 == 0 {
						best, bd := -1, 1e18
						for i := range w.mat {
							if w.mat[i] == EMPTY && w.rev[i] != 0 {
								x, y := float64(i%w.W), float64(i/w.W)
								if math.Hypot(x-g.lx, y-g.ly) > jumpRange-1 {
									continue
								}
								d := math.Hypot(x-tx, y-ty)
								if g.door.obj == OBJ_BOSS {
									d = math.Abs(math.Hypot(x-tx, y-ty) - 18)
								}
								if d < bd {
									bd, best = d, i
								}
							}
						}
						if best >= 0 {
							sx, sy := g.w2s(float64(best%w.W)+0.5, float64(best/w.W)+0.5)
							g.camX, g.camY = float64(best%w.W)+0.5, float64(best/w.W)+0.5
							sx, sy = g.w2s(float64(best%w.W)+0.5, float64(best/w.W)+0.5)
							in.mx, in.my = int(sx), int(sy)
							g.lx, g.ly = float64(best%w.W)+0.5, float64(best/w.W)+0.5
							_, _ = sx, sy
						}
					} else {
						g.camX, g.camY = g.lx, g.ly
						a := math.Atan2(ty-g.ly, tx-g.lx) + (rand.Float64()-0.5)*1.2
						in.mx, in.my = int(float64(fbW)/2+math.Cos(a)*80), int(float64(fbH)/2+math.Sin(a)*80)
						in.l = true
					}
					best, bc := 0, -1.0
					for k, sl := range g.loadout {
						if c := basePower[sl.v.base] + float64(sl.lvl); c > bc {
							best, bc = k, c
						}
					}
					g.sel = best
					if !hard {
						g.hearts = g.maxHearts
					}
				}
				lv := g.floor
				t0 := time.Now()
				g.update(dt)
				ud := time.Since(t0).Seconds() * 1000
				perfU += ud
				perfN++
				if ud > perfMax {
					perfMax = ud
				}
				if ud > 12 && os.Getenv("SPIKES") != "" {
					fmt.Printf("\n  SPIKE %.1fms t=%d obj=%d balls=%d parts=%d haz=%d proj=%d corr=%d pend=%d lines=%d rings=%d\n", ud, t, g.door.obj, len(g.balls), len(g.parts), len(g.hazards), len(g.projs), g.corrN, len(g.pendX), len(g.lines), len(g.rings))
				}
				if t%60 == 0 {
					t1 := time.Now()
					g.render()
					perfR += time.Since(t1).Seconds() * 1000
					perfRN++
				}
				if len(g.balls) > perfBalls {
					perfBalls = len(g.balls)
				}
				if len(g.projs) > perfProj {
					perfProj = len(g.projs)
				}
				key := lv*10 + g.door.obj
				if os.Getenv("NOSHOT") != "" {
					key = -1
				}
				if key >= 0 && t == 40 && (lv == 1 || lv == 8 || lv == 14) && g.st == ST_PLAY {
					g.render()
					shot(fmt.Sprintf("/tmp/s_banner%02d.png", lv))
				}
				if key >= 0 && t == 60*25 && !shots[key] && g.st == ST_PLAY {
					shots[key] = true
					g.render()
					shot(fmt.Sprintf("/tmp/s_l%02d_%d.png", lv, g.door.obj))
				}
				if key >= 0 && (t == 60*8 || t == 60*40) && g.door.obj == OBJ_BOSS && g.st == ST_PLAY {
					g.render()
					shot(fmt.Sprintf("/tmp/s_boss%d_%d.png", lv, t/60))
				}
				in.endFrame()
				in.l = false
				if g.st == ST_DOORS || g.st == ST_MERCHANT || g.st == ST_WIN || g.st == ST_OVER || g.floor != lv {
					done = true
				}
			}
			if !done {
				fmt.Printf("TIMEOUT score=%.0f/%.0f cnt=%d mult=%.1f ", g.score, g.objNeed, g.objCount, g.bestMult)
				if g.boss != nil {
					fmt.Printf("bossHP=%.0f/%.0f ", g.boss.hp, g.boss.max)
				}
				// force completion
				g.st = ST_PLAY
				g.levelComplete()
				for g.st == ST_REWARD {
					g.pickCard(0)
				}
			}
			if os.Getenv("BOSSTEST") != "" && g.door.obj == OBJ_BOSS {
				fmt.Printf("t=%3ds hearts=%d\n", startFrame/60, g.hearts)
				return
			}
			fmt.Printf("t=%3ds score=%.0f best=x%.1f | update %.2fms (max %.1f) render %.1fms balls<=%d proj<=%d\n", startFrame/60, g.score, g.bestMult,
				perfU/math.Max(1, float64(perfN)), perfMax, perfR/math.Max(1, float64(perfRN)), perfBalls, perfProj)
			perfU, perfMax, perfR, perfN, perfRN, perfBalls, perfProj = 0, 0, 0, 0, 0, 0, 0
		} else if g.st == ST_REWARD {
			g.pickCard(0)
		} else if g.st == ST_SWAP {
			g.doSwap(-1)
		} else if g.st == ST_MERCHANT {
			if g.floor == 4 {
				g.render()
				shot("/tmp/s_merchant.png")
			}
			for k, o := range g.offers {
				if o.ball != nil && len(g.loadout) >= maxSlots && g.splitters+10 >= o.price {
					worst := 0
					for i, sl := range g.loadout {
						if sl.v.rarity < g.loadout[worst].v.rarity {
							worst = i
						}
					}
					if g.loadout[worst].v.rarity < o.ball.rarity {
						g.sellBallAt(worst)
					}
				}
				g.buy(k)
			}
			g.st = ST_DOORS
			if a := g.shopAfter; a != nil {
				g.shopAfter = nil
				a()
			}
		} else {
			g.update(dt)
		}
	}
	g.render()
	shot("/tmp/s_end.png")
	for k, nm := range []string{"tut", "pix", "balls", "arts"} {
		g.openBook(k, ST_TITLE)
		g.bookPage = 0
		g.render()
		shot("/tmp/s_book_" + nm + ".png")
	}
	g.st = ST_PAUSE
	g.render()
	shot("/tmp/s_pausemenu.png")
	fmt.Println("END state", g.st, "level", g.floor)
}

func writeWav(path string, s []float32) {
	b := make([]byte, 44+len(s)*2)
	copy(b, "RIFF")
	binary.LittleEndian.PutUint32(b[4:], uint32(36+len(s)*2))
	copy(b[8:], "WAVEfmt ")
	binary.LittleEndian.PutUint32(b[16:], 16)
	binary.LittleEndian.PutUint16(b[20:], 1)
	binary.LittleEndian.PutUint16(b[22:], 1)
	binary.LittleEndian.PutUint32(b[24:], mixRate)
	binary.LittleEndian.PutUint32(b[28:], mixRate*2)
	binary.LittleEndian.PutUint16(b[32:], 2)
	binary.LittleEndian.PutUint16(b[34:], 16)
	copy(b[36:], "data")
	binary.LittleEndian.PutUint32(b[40:], uint32(len(s)*2))
	for i, v := range s {
		binary.LittleEndian.PutUint16(b[44+i*2:], uint16(int16(v*30000)))
	}
	os.WriteFile(path, b, 0644)
}

// fuzz: random input across every game state, catching panics with a stack trace
func fuzz() {
	initSounds()
	resizeFB(640, 380)
	keys := []int{0x1B, 'I', 0x09, '1', '2', '3', 'Q', 'E', 'F', 'M', 'W', 'A', 'S', 'D', 0x0D, 0x20, 0x11, 0x25, 0x27}
	total := 0
	states := map[State]int{}
	deadline := time.Now().Add(4 * time.Minute)
	for seed := int64(1); time.Now().Before(deadline); seed++ {
		rand.Seed(seed)
		func() {
			g := newGame()
			g.meta.Souls = 9999
			frame := 0
			defer func() {
				if r := recover(); r != nil {
					fmt.Printf("PANIC seed=%d frame=%d state=%d floor=%d: %v\n%s\n", seed, frame, g.st, g.floor, r, debugStack())
					os.Exit(1)
				}
			}()
			for frame = 0; frame < 4000; frame++ {
				// random input
				if rand.Intn(4) == 0 {
					in.mx, in.my = rand.Intn(fbW), rand.Intn(fbH)
				}
				if rand.Intn(10) == 0 {
					in.l = !in.l
					in.lPress = in.l
				}
				if rand.Intn(15) == 0 {
					in.r = !in.r
					in.rPress = in.r
				}
				if rand.Intn(20) == 0 {
					k := keys[rand.Intn(len(keys))]
					in.press[k] = true
					in.keys[k] = rand.Intn(2) == 0
				}
				if rand.Intn(40) == 0 {
					in.wheel = rand.Intn(3) - 1
				}
				// nudge progress so deep states are reached
				if g.st == ST_DOORS && g.floor < 2 && rand.Intn(3) == 0 {
					g.floor = rand.Intn(44)
					g.endless = g.floor >= 20
				}
				// stress every ability on every boss type
				if g.st == ST_PLAY && g.boss != nil && !g.boss.dead && rand.Intn(120) == 0 {
					g.execAbility(g.boss, rand.Intn(NAB))
				}
				if g.st == ST_PLAY && rand.Intn(900) == 0 {
					g.levelComplete()
				}
				if g.st == ST_PLAY && rand.Intn(500) == 0 {
					if rand.Intn(2) == 0 {
						g.addBall(ballCatalog[rand.Intn(len(ballCatalog))], true)
					} else {
						g.gainArtifact(artCatalog[rand.Intn(len(artCatalog))])
					}
				}
				if g.st == ST_PLAY && rand.Intn(2500) == 0 && g.boss != nil {
					g.boss.timeLeft = 1
				}
				if g.st == ST_PLAY && rand.Intn(1500) == 0 {
					g.addBonus(rand.Intn(NBON), 5)
				}
				if rand.Intn(1200) == 0 && (g.st == ST_TITLE || g.st == ST_PAUSE) {
					g.openSettings(g.st)
					g.setTab = rand.Intn(3)
				}
				if g.st == ST_SETTINGS && rand.Intn(200) == 0 {
					g.setTab = rand.Intn(3)
					g.set.Pack = rand.Intn(len(packNames))
					g.repaintAll()
				}
				if rand.Intn(1500) == 0 && g.st == ST_PAUSE {
					g.openBook(rand.Intn(5), ST_PAUSE)
					g.bookPage = rand.Intn(3)
				}
				if g.st == ST_PLAY && rand.Intn(3000) == 0 {
					g.hurt("fuzz")
				}
				if g.st == ST_PLAY && rand.Intn(400) == 0 {
					g.splitters += 50
				}
				g.update(1.0 / 60)
				g.updateMusic()
				g.render()
				in.endFrame()
				states[g.st]++
				total++
			}
		}()
	}
	fmt.Printf("fuzz ok: %d frames, states visited: %v\n", total, states)
}

func debugStack() string { return string(debug.Stack()) }

// bossAll: fights every boss once with a simple bot (no damage taken) and
// reports kill time; screenshots at 6 s and during the first ultimate.
func bossAll() {
	resizeFB(640, 380)
	only := -1
	if v := os.Getenv("ONLY"); v != "" {
		fmt.Sscan(v, &only)
	}
	for k := range bossDefs {
		if only >= 0 && k != only {
			continue
		}
		g := newGame()
		g.newRun()
		tier := 1 + k%3
		if bossDefs[k].ult {
			tier = 1 + 2*(k%2)
		}
		for i := 0; i < 2+tier; i++ {
			g.addBall(randomBallOf(rollRarity(0.5)), false)
		}
		for i := range g.loadout {
			g.loadout[i].lvl = 1 + tier
		}
		g.mods.dmg += 0.35 * float64(tier)
		g.mods.maxBalls += tier * 2
		g.floor = 5*(tier+1) - 1
		if bossDefs[k].ult {
			g.floor = 10*((tier+1)/2) - 1
		}
		g.offerDoors()
		g.bossKind = k
		g.pickDoor(0)
		if g.boss == nil {
			g.update(1.0 / 60)
		}
		dt := 1.0 / 60
		ultShot := false
		t := 0
		casts := map[int]int{}
		lastCast := -1
		for ; t < 60*150 && g.st == ST_PLAY; t++ {
			b := g.boss
			w := g.w
			if b != nil && b.castA >= 0 && b.castA != lastCast {
				casts[b.castA]++
			}
			if b != nil {
				lastCast = b.castA
			}
			if t%120 == 0 && b != nil {
				best, bd := -1, 1e18
				for i := range w.mat {
					if w.mat[i] == EMPTY && w.rev[i] != 0 {
						x, y := float64(i%w.W), float64(i/w.W)
						d := math.Abs(math.Hypot(x-b.x, y-b.y) - 18)
						if d < bd {
							bd, best = d, i
						}
					}
				}
				if best >= 0 {
					g.lx, g.ly = float64(best%w.W)+0.5, float64(best/w.W)+0.5
				}
			}
			g.camX, g.camY = g.lx, g.ly
			if b != nil {
				a := math.Atan2(b.y-g.ly, b.x-g.lx) + (rand.Float64()-0.5)*0.5
				in.mx, in.my = int(float64(fbW)/2+math.Cos(a)*80), int(float64(fbH)/2+math.Sin(a)*80)
				in.l = true
			}
			g.hearts = g.maxHearts
			g.update(dt)
			if t == 360 || (!ultShot && b != nil && b.castA >= 0 && isUlt(b.castA) && b.castT < 1.2) {
				g.render()
				if t == 360 {
					shot(fmt.Sprintf("/tmp/b_%02d.png", k))
				} else {
					ultShot = true
					shot(fmt.Sprintf("/tmp/b_%02d_ult.png", k))
				}
			}
			in.endFrame()
			in.l = false
		}
		res := "BESIEGT"
		if g.st == ST_PLAY {
			res = fmt.Sprintf("lebt %.0f%%", 100*g.boss.hp/g.boss.max)
		}
		var cs []string
		for a, n := range casts {
			cs = append(cs, fmt.Sprintf("%s:%d", abilDefs[a].name, n))
		}
		sort.Strings(cs)
		fmt.Printf("%2d %-24s %-9s tier=%d hp=%6.0f t=%3ds %-10s %s\n", k, bossDefs[k].name, archInfo[bossDefs[k].arch].name, g.bossTier(), bossHP(g.bossTier(), bossDefs[k].ult), t/60, res, strings.Join(cs, " "))
	}
}

func simMaxLv() int {
	n := 36
	if v := os.Getenv("MAXLV"); v != "" {
		fmt.Sscan(v, &n)
	}
	return n
}

var perfU, perfMax, perfR float64
var perfN, perfRN, perfBalls, perfProj int

// tutTest plays through the tutorial with simulated mouse and keyboard input
func tutTest() {
	resizeFB(640, 380)
	initSounds()
	g := newGame()
	g.meta.Runs, g.meta.TutDone = 0, false
	g.set.Keys = defaultKeys
	g.st = ST_TITLE
	in.press[0x0D] = true
	g.render() // title: Enter starts the tutorial on the very first game
	in.endFrame()
	if g.tut == nil {
		fmt.Println("FEHLER: erster Start hat kein Tutorial gestartet")
		return
	}
	dt := 1.0 / 60
	shotStep := -1
	center := func() { g.camX, g.camY = g.lx, g.ly }
	scr := func(x, y float64) (int, int) { sx, sy := g.w2s(x, y); return int(sx), int(sy) }
	nearEmpty := func(tx, ty, d float64) (float64, float64) {
		w := g.w
		best, bd := -1, 1e18
		for i := range w.mat {
			if w.mat[i] == EMPTY && w.rev[i] != 0 {
				x, y := float64(i%w.W)+0.5, float64(i/w.W)+0.5
				if dd := math.Abs(math.Hypot(x-tx, y-ty) - d); dd < bd {
					bd, best = dd, i
				}
			}
		}
		return float64(best%w.W) + 0.5, float64(best/w.W) + 0.5
	}
	for f := 0; f < 60*400 && g.tut != nil; f++ {
		t := g.tut
		if t.step != shotStep && t.t > 1.0 {
			shotStep = t.step
			center()
			g.render()
			shot(fmt.Sprintf("/tmp/tut_%02d.png", t.step))
			fmt.Printf("Schritt %2d %-24s erreicht nach %5.1fs\n", t.step+1, tutSteps[t.step].title, float64(f)/60)
		}
		if g.st == ST_INV {
			g.st = ST_PLAY
		}
		if g.st == ST_SWAP {
			g.doSwap(-1)
		}
		center()
		in.l, in.r, in.lPress, in.rPress = false, false, false, false
		in.keys[0x11] = false
		in.keys['D'], in.keys['A'], in.keys['W'] = false, false, false
		if t.doneT <= 0 && t.t > 0.9 {
			lsx, lsy := scr(g.lx, g.ly)
			switch t.step {
			case TS_WELCOME:
				in.press[0x0D] = true
			case TS_SLING:
				ph := int(t.t*60) % 40
				in.r = ph < 30
				in.rPress = ph == 0
				in.mx, in.my = lsx+ph*2, lsy+ph
			case TS_MOVE:
				in.keys['D'] = int(t.t*2)%4 != 3
				in.keys['A'] = int(t.t*2)%4 == 3
				if int(t.t*60)%50 == 0 {
					in.press['W'] = true
					in.keys['W'] = true
				}
			case TS_LEFT, TS_COMBO, TS_SWITCH:
				if t.step == TS_SWITCH || (t.step == TS_COMBO && g.sel == 0) {
					in.press['2'] = true
				}
				a := t.t * 1.7
				in.mx, in.my = lsx+int(math.Cos(a)*80), lsy+int(math.Sin(a)*80)
				in.l = true
			case TS_CTRL:
				w := g.w
			found:
				for r := 2.0; r < 30; r++ {
					for _, d := range [][2]float64{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
						x, y := int(g.lx+r*d[0]), int(g.ly+r*d[1])
						if w.in(x, y) && w.mat[w.idx(x, y)] != EMPTY {
							w.rev[w.idx(x, y)] = 1
							in.mx, in.my = scr(float64(x)+0.5, float64(y)+0.5)
							break found
						}
					}
				}
				in.keys[0x11] = true
			case TS_RUNE, TS_SHARD, TS_CHEST, TS_CORRUPT:
				if t.tx >= 0 {
					if math.Hypot(g.lx-t.tx, g.ly-t.ty) > 9 {
						g.lx, g.ly = nearEmpty(t.tx, t.ty, 6)
						center()
						lsx, lsy = scr(g.lx, g.ly)
					}
					in.mx, in.my = scr(t.tx, t.ty)
					in.l = true
				}
			case TS_INV:
				in.press['I'] = true
			case TS_BOSS:
				if b := g.boss; b != nil && !b.dead {
					in.mx, in.my = scr(b.x, b.y)
					in.l = true
				}
			case TS_DONE:
				center()
				g.render()
				shot("/tmp/tut_13.png")
				in.press[0x0D] = true
			}
		}
		g.update(dt)
		if t.step == TS_SWITCH && f%120 == 0 {
			fmt.Printf("   switch sel=%d loadout=%d shots=%d/%d balls=%d st=%d aiming=%v fireCD=%.2f\n", g.sel, len(g.loadout), g.shots, t.shots0, len(g.balls), g.st, g.aiming, g.fireCD)
		}
		if t.step == TS_COMBO && f%300 == 0 {
			fmt.Printf("   kombo x%.2f best x%.2f balls=%d shots=%d mined=%d st=%d\n", g.mult, g.bestMult, len(g.balls), g.shots, g.mined, g.st)
		}
		in.endFrame()
	}
	fmt.Println("Tutorial beendet:", g.tut == nil, "Status", g.st, "TutDone", g.meta.TutDone)
}

func itemSheet() {
	resizeFB(960, 600)
	newGame()
	for page := 0; page < 2; page++ {
		for i := range fb {
			fb[i] = 0x1c1c1c
		}
		for k := 0; k < 40; k++ {
			x := 6 + (k%4)*238
			y := 6 + (k/4)*59
			box(x, y, 232, 55, 0)
			if page == 0 {
				v := ballCatalog[(k*6+1)%len(ballCatalog)]
				if k < 13 {
					v = ballCatalog[k]
				}
				drawBallTex(float64(x+20), float64(y+22), 13, v, 0.3)
				drawText(x+40, y+8, clip(v.name, 188), rarInfo[v.rarity].col, 1)
				for i, t := range v.traits {
					drawText(x+40, y+19+i*9, clip(traitSign(t)+traits[t].desc, 188), map[bool]uint32{true: cGreen, false: cRedL}[traits[t].power > 0], 1)
				}
			} else {
				a := artCatalog[(k*9+2)%len(artCatalog)]
				drawArtIcon(x+20, y+22, 3, a)
				drawText(x+40, y+8, clip(a.name, 188), rarInfo[a.rarity].col, 1)
				for i, l := range strings.Split(a.desc(), "\n") {
					if i < 3 {
						c := uint32(cGreen)
						if strings.HasPrefix(l, "-") {
							c = cRedL
						}
						drawText(x+40, y+19+i*9, clip(l, 188), c, 1)
					}
				}
			}
		}
		shot(fmt.Sprintf("/tmp/items%d.png", page))
	}
	// statistics
	pos, neg, mix := 0, 0, 0
	for _, v := range ballCatalog {
		np, nn := 0, 0
		for _, t := range v.traits {
			if traits[t].power > 0 {
				np++
			} else {
				nn++
			}
		}
		switch {
		case nn == 0:
			pos++
		case np == 0:
			neg++
		default:
			mix++
		}
	}
	names := map[string]bool{}
	for _, v := range ballCatalog {
		names[v.name] = true
	}
	effB := map[string]bool{}
	for _, v := range ballCatalog {
		tr := append([]int(nil), v.traits...)
		sort.Ints(tr)
		k := fmt.Sprint(tr)
		if len(tr) == 0 {
			k = fmt.Sprint("b", v.base)
		}
		effB[k] = true
	}
	fmt.Printf("Kugeln mit einzigartigen Effekten: %d\n", len(effB))
	effA := map[string]bool{}
	for _, a := range artCatalog {
		var ks []string
		for _, e := range a.effects {
			ks = append(ks, fmt.Sprintf("%d%v", e.stat, e.amt > 0))
		}
		sort.Strings(ks)
		effA[strings.Join(ks, ",")] = true
	}
	fmt.Printf("Artefakte mit einzigartigen Effekten: %d\n", len(effA))
	fmt.Printf("Kugeln: %d (Namen einzigartig: %d) positiv/ohne=%d negativ=%d gemischt=%d\n", len(ballCatalog), len(names), pos, neg, mix)
	pos, neg, mix = 0, 0, 0
	an := map[string]bool{}
	for _, a := range artCatalog {
		an[a.name] = true
		np := len(a.effects) - a.neg
		switch {
		case a.neg == 0:
			pos++
		case np == 0:
			neg++
		default:
			mix++
		}
	}
	fmt.Printf("Artefakte: %d (Namen einzigartig: %d) positiv=%d verflucht=%d gemischt=%d\n", len(artCatalog), len(an), pos, neg, mix)
}
