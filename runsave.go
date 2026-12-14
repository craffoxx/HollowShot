package main

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// Run save: the current run is stored every time the door selection opens
// (between levels). "WEITERSPIELEN" on the title screen continues from there.

type runSlot struct {
	ID, Lvl int
	Evo     bool `json:",omitempty"`
}

type runArt struct {
	ID, N int
}

type RunSave struct {
	Ver         int             `json:"ver"`
	Floor       int             `json:"floor"`
	Endless     bool            `json:"endless"`
	Curse       int             `json:"curse"`
	Cheated     bool            `json:"cheated"`
	Path        [][4]float64    `json:"path"`   // obj, biome, time, done
	Dmg         map[int]float64 `json:"damage"` // ball id -> damage
	Won         bool            `json:"won"`
	Hearts      int             `json:"hearts"`
	ExtraHearts int             `json:"extraHearts"`
	Splitters   int             `json:"splitters"`
	Loadout     []runSlot       `json:"loadout"`
	Sel         int             `json:"sel"`
	Arts        []runArt        `json:"arts"`
	Perm        []int           `json:"perm"`
	TotalScore  float64         `json:"totalScore"`
	Mined       int             `json:"mined"`
	Shots       int             `json:"shots"`
	Chests      int             `json:"chests"`
	BossKills   int             `json:"bossKills"`
	RunTime     float64         `json:"runTime"`
	Rerolls     int             `json:"rerolls"`
	BossSeen    []int           `json:"bossSeen"`
	PendBonus   int             `json:"pendBonus"`
	ShopDone    bool            `json:"shopDone"`
	Revived     bool            `json:"revived"`
	Doors       [][7]int        `json:"doors"`   // obj, biome, reward, reward2, elite, mod, dyn
	Phoenix     bool            `json:"phoenix"` // phoenix feather used this act
}

func runSavePath() string { return filepath.Join(filepath.Dir(savePath()), "run.json") }

func (g *Game) saveRun() {
	if demoMode {
		return
	}
	if g.tut != nil || g.noRunSave || g.hearts <= 0 || g.daily {
		return
	}
	r := RunSave{Ver: catalogVersion, Floor: g.floor, Endless: g.endless, Curse: g.curse, Cheated: g.cheated, Won: g.won, Hearts: g.hearts,
		ExtraHearts: g.extraHearts, Splitters: g.splitters, Sel: g.sel, TotalScore: g.totalScore,
		Mined: g.mined, Shots: g.shots, Chests: g.chests, BossKills: g.bossKills, RunTime: g.runTime,
		Rerolls: g.rerolls, PendBonus: g.pendBonus, ShopDone: g.shopDone, Revived: g.revived, Perm: g.perm[:]}
	for _, p := range g.path {
		dn := 0.0
		if p.done {
			dn = 1
		}
		r.Path = append(r.Path, [4]float64{float64(p.obj), float64(p.bi), p.t, dn})
	}
	r.Dmg = map[int]float64{}
	for v, d := range g.dmgBy {
		r.Dmg[v.id] += d
	}
	for _, sl := range g.loadout {
		r.Loadout = append(r.Loadout, runSlot{sl.v.id, sl.lvl, sl.evo})
	}
	for _, st := range g.arts {
		r.Arts = append(r.Arts, runArt{st.a.id, st.n})
	}
	for k := range g.bossSeen {
		r.BossSeen = append(r.BossSeen, k)
	}
	for _, d := range g.doors {
		el := 0
		if d.elite {
			el = 1
		}
		r.Doors = append(r.Doors, [7]int{d.obj, d.biome, d.reward, d.reward2, el, d.mod, d.dyn})
	}
	r.Phoenix = g.rs.phoenix
	b, err := json.Marshal(r)
	if err != nil {
		return
	}
	os.MkdirAll(filepath.Dir(runSavePath()), 0755)
	tmp := runSavePath() + ".tmp"
	if os.WriteFile(tmp, b, 0644) == nil {
		os.Rename(tmp, runSavePath())
	}
	g.runSaved = &r
}

// loadRunInfo reads the stored run (nil if there is none or it is outdated)
func loadRunInfo() *RunSave {
	b, err := os.ReadFile(runSavePath())
	if err != nil {
		return nil
	}
	var r RunSave
	if json.Unmarshal(b, &r) != nil || r.Ver != catalogVersion || len(r.Loadout) == 0 {
		return nil
	}
	return &r
}

func deleteRun(g *Game) {
	if demoMode {
		return
	}
	os.Remove(runSavePath())
	g.runSaved = nil
}

// continueRun restores the stored run and opens the door selection
func (g *Game) continueRun(r *RunSave) bool {
	g.daily, g.weekly = false, false
	g.newRun()
	g.loadout = nil
	for _, s := range r.Loadout {
		if s.ID < 0 || s.ID >= len(ballCatalog) {
			continue
		}
		g.loadout = append(g.loadout, Slot{ballCatalog[s.ID], maxi(1, s.Lvl), s.Evo})
	}
	if len(g.loadout) == 0 {
		return false
	}
	g.arts = nil
	for _, a := range r.Arts {
		if a.ID >= 0 && a.ID < len(artCatalog) {
			g.arts = append(g.arts, ArtStack{artCatalog[a.ID], maxi(1, a.N)})
		}
	}
	// the Paria ball keeps turning drawbacks into boons
	if g.hasParia() {
		for k := range g.loadout {
			g.loadout[k].v = purifiedBall(g.loadout[k].v)
		}
		for k := range g.arts {
			g.arts[k].a = purifiedArt(g.arts[k].a)
		}
	}
	for k := 0; k < len(g.perm) && k < len(r.Perm); k++ {
		g.perm[k] = r.Perm[k]
	}
	g.floor, g.endless, g.won = r.Floor, r.Endless, r.Won
	g.curse = r.Curse
	g.cheated = r.Cheated
	g.path = nil
	for _, p := range r.Path {
		g.path = append(g.path, pathStep{int(p[0]), int(p[1]), p[2], p[3] > 0})
	}
	g.dmgBy = map[*BallVar]float64{}
	for id, d := range r.Dmg {
		if id >= 0 && id < len(ballCatalog) {
			g.dmgBy[ballCatalog[id]] += d
		} else if pariaBall != nil && id == pariaBall.id {
			g.dmgBy[pariaBall] += d
		}
	}
	g.recalc()
	g.extraHearts, g.splitters = r.ExtraHearts, r.Splitters
	g.sel = minI(r.Sel, len(g.loadout)-1)
	g.totalScore, g.mined, g.shots, g.chests = r.TotalScore, r.Mined, r.Shots, r.Chests
	g.bossKills, g.runTime, g.rerolls = r.BossKills, r.RunTime, r.Rerolls
	g.pendBonus, g.shopDone, g.revived = r.PendBonus, r.ShopDone, r.Revived
	g.bossSeen = map[int]bool{}
	for _, k := range r.BossSeen {
		g.bossSeen[k] = true
	}
	g.recalc()
	g.hearts = minI(maxi(1, r.Hearts), g.maxHearts)
	g.rs.phoenix = r.Phoenix
	g.offerDoors()
	// the same doors as when the run was saved: no rerolling by reloading
	if len(r.Doors) > 0 {
		g.doors = nil
		for _, d := range r.Doors {
			if d[0] >= 0 && d[0] < NOBJ {
				g.doors = append(g.doors, Door{obj: d[0], biome: d[1], reward: d[2], reward2: d[3], elite: d[4] == 1, mod: d[5], dyn: d[6]})
			}
		}
	}
	g.saveRun()
	return true
}
