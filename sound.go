package main

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// ---------------- save ----------------
type Meta struct {
	Souls   int            `json:"souls"`
	Up      map[string]int `json:"up"`
	Best    int            `json:"best"`
	Runs    int            `json:"runs"`
	Wins    int            `json:"wins"`
	FoundB  []int          `json:"foundBalls"`
	FoundA  []int          `json:"foundArtifacts"`
	FoundX  []int          `json:"foundBosses"`
	BestE   int            `json:"bestEndless"`
	TutDone bool           `json:"tutorialDone"`
	Name    string         `json:"name"`
	Prof    Profile        `json:"profile"`
	SeenVer string         `json:"seenVersion"`
	CatVer  int            `json:"catalogVersion"`
	Set     *Settings      `json:"settings"`
}

func savePath() string {
	d, err := os.UserConfigDir()
	if err != nil {
		d = "."
	}
	return filepath.Join(d, "Pixelgruft", "save.json")
}

func (g *Game) loadMeta() {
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
const catalogVersion = 3

func (g *Game) saveMeta() {
	p := savePath()
	os.MkdirAll(filepath.Dir(p), 0755)
	b, _ := json.MarshalIndent(g.meta, "", "  ")
	os.WriteFile(p, b, 0644)
}
