package main

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// ---------------- save ----------------
type Meta struct {
	Souls      int             `json:"souls"`
	Up         map[string]int  `json:"up"`
	Best       int             `json:"best"`
	Runs       int             `json:"runs"`
	Wins       int             `json:"wins"`
	FoundB     []int           `json:"foundBalls"`
	FoundA     []int           `json:"foundArtifacts"`
	FoundX     []int           `json:"foundBosses"`
	BestE      int             `json:"bestEndless"`
	TutDone    bool            `json:"tutorialDone"`
	Name       string          `json:"name"`
	Prof       Profile         `json:"profile"`
	SeenVer    string          `json:"seenVersion"`
	DailyDay   int             `json:"dailyDay"`
	DailyTries int             `json:"dailyTries"`
	DailyBest  int             `json:"dailyBest"`
	WeekKey    int             `json:"weekKey"`
	WeekTries  int             `json:"weekTries"`
	WeekBest   int             `json:"weekBest"`
	Ach        map[string]bool `json:"achievements"`
	Stat       map[string]int  `json:"stats"`
	Title      string          `json:"title"`
	Syn        map[string]bool `json:"synergies"`
	Mast       map[string]int  `json:"mastery"`
	Ghost      GhostRun        `json:"dailyGhost"`
	Curse      int             `json:"curse"`
	CurseMax   int             `json:"curseMax"`
	Frame      uint32          `json:"frame"`
	CatVer     int             `json:"catalogVersion"`
	Set        *Settings       `json:"settings"`
	Tokens     int             `json:"slotTokens"`
	Skins      map[string]bool `json:"skins"`
}

func savePath() string {
	d, err := os.UserConfigDir()
	if err != nil {
		d = "."
	}
	return filepath.Join(d, "Hollowshot", "save.json")
}

// migrateSave moves the save files from the old "Pixelgruft" folder once
func migrateSave() {
	if _, err := os.Stat(savePath()); err == nil {
		return
	}
	d, err := os.UserConfigDir()
	if err != nil {
		return
	}
	old := filepath.Join(d, "Pixelgruft")
	os.MkdirAll(filepath.Dir(savePath()), 0755)
	for _, f := range []string{"save.json", "run.json"} {
		if b, err := os.ReadFile(filepath.Join(old, f)); err == nil {
			os.WriteFile(filepath.Join(filepath.Dir(savePath()), f), b, 0644)
		}
	}
}

func (g *Game) loadMeta() {
	migrateSave()
	g.meta = Meta{Up: map[string]int{}}
	b, err := os.ReadFile(savePath())
	if err == nil {
		json.Unmarshal(b, &g.meta)
	}
	if g.meta.Up == nil {
		g.meta.Up = map[string]int{}
	}
	if g.meta.Set == nil || !g.meta.Set.Valid {
		g.meta.Set = defaultSettings()
	}
	g.set = g.meta.Set
	muted, musicOff = g.set.Muted, g.set.MusicOff
	if g.set.MusV < 1 { // biome music is new: switch it on once
		g.set.LevelSong, g.set.MusV = false, 1
	}
	// the item catalogs were rebuilt: old collection ids no longer match
	if g.meta.CatVer < catalogVersion {
		g.meta.FoundA, g.meta.FoundB, g.meta.CatVer = nil, nil, catalogVersion
	}
	// keys added in later versions are missing in old saves
	for a := 0; a < NACT; a++ {
		if g.set.Keys[a] == 0 {
			g.set.Keys[a] = defaultKeys[a]
		}
	}
}

// catalogVersion: bump whenever the ball/artifact catalogs change
const catalogVersion = 4

func (g *Game) saveMeta() {
	if demoMode {
		return
	}
	p := savePath()
	os.MkdirAll(filepath.Dir(p), 0755)
	b, err := json.MarshalIndent(g.meta, "", "  ")
	if err != nil {
		return
	}
	// write to a temp file and rename it: a crash while saving keeps the old file
	tmp := p + ".tmp"
	if os.WriteFile(tmp, b, 0644) == nil {
		os.Rename(tmp, p)
	}
}
