package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// Self-update via GitHub releases: at start the game asks GitHub for the
// newest release; if its tag is newer than gameVersion the title screen
// offers the update, downloads the new exe next to the old one and swaps it.
const (
	gameVersion = "1.13.0-beta"
	updRepo     = "craffoxx/Pixelgruft" // "owner/repo" - empty = updates disabled
)

var upd struct {
	mu       sync.Mutex
	latest   string
	assetURL string
	state    int // 0 idle, 1 available, 2 downloading, 3 ready, 4 error
	msg      string
}

func updCheck() {
	if updRepo == "" {
		return
	}
	go func() {
		if !updFromRelease() {
			updFromBranch()
		}
	}()
}

func updFound(ver, url string) {
	upd.mu.Lock()
	upd.latest, upd.assetURL, upd.state = strings.TrimPrefix(ver, "v"), url, 1
	upd.mu.Unlock()
}

// updFromRelease: newest GitHub release with an .exe asset
func updFromRelease() bool {
	resp, err := httpc.Get("https://api.github.com/repos/" + updRepo + "/releases/latest")
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return false
	}
	var rel struct {
		Tag    string `json:"tag_name"`
		Assets []struct {
			Name string `json:"name"`
			URL  string `json:"browser_download_url"`
		} `json:"assets"`
	}
	if json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&rel) != nil || rel.Tag == "" {
		return false
	}
	if versionNewer(rel.Tag, gameVersion) {
		for _, a := range rel.Assets {
			if strings.HasSuffix(strings.ToLower(a.Name), ".exe") {
				updFound(rel.Tag, a.URL)
				break
			}
		}
	}
	return true
}

// updFromBranch: version.txt + Hollowshot.exe on the main branch
func updFromBranch() {
	raw := "https://raw.githubusercontent.com/" + updRepo + "/main/"
	resp, err := httpc.Get(raw + "version.txt")
	if err != nil {
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return
	}
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 64))
	ver := strings.TrimSpace(string(b))
	if ver != "" && versionNewer(ver, gameVersion) {
		updFound(ver, raw+"Hollowshot.exe")
	}
}

// versionNewer compares dotted versions like "v1.10.0" > "1.9.3"
func versionNewer(a, b string) bool {
	pa := strings.Split(strings.TrimPrefix(a, "v"), ".")
	pb := strings.Split(strings.TrimPrefix(b, "v"), ".")
	for i := 0; i < len(pa) || i < len(pb); i++ {
		var x, y int
		if i < len(pa) {
			x = leadNum(pa[i])
		}
		if i < len(pb) {
			y = leadNum(pb[i])
		}
		if x != y {
			return x > y
		}
	}
	return false
}

// leadNum: leading digits of a version part ("0-beta" -> 0)
func leadNum(s string) int {
	n := 0
	for _, r := range s {
		if r < '0' || r > '9' {
			break
		}
		n = n*10 + int(r-'0')
	}
	return n
}

// versionLabel: "1.3.0-beta" -> "v1.3.0 Beta"
func versionLabel(v string) string {
	v = strings.TrimPrefix(v, "v")
	if i := strings.IndexByte(v, '-'); i >= 0 {
		suf := v[i+1:]
		if suf != "" {
			suf = strings.ToUpper(suf[:1]) + suf[1:]
		}
		return "v" + v[:i] + " " + suf
	}
	return "v" + v
}

// updDownload fetches the new exe next to the running one
func updDownload() {
	upd.mu.Lock()
	if upd.state != 1 {
		upd.mu.Unlock()
		return
	}
	upd.state, upd.msg = 2, "Lade Update..."
	url := upd.assetURL
	upd.mu.Unlock()
	go func() {
		fail := func(m string) {
			upd.mu.Lock()
			upd.state, upd.msg = 4, m
			upd.mu.Unlock()
		}
		exe, err := os.Executable()
		if err != nil {
			fail("Update fehlgeschlagen")
			return
		}
		resp, err := httpDownload.Get(url)
		if err != nil {
			fail("Download fehlgeschlagen")
			return
		}
		defer resp.Body.Close()
		tmp := filepath.Join(filepath.Dir(exe), "Hollowshot_update.exe")
		f, err := os.Create(tmp)
		if err != nil {
			fail("Kein Schreibzugriff im Spielordner")
			return
		}
		n, err := io.Copy(f, io.LimitReader(resp.Body, 200<<20))
		f.Close()
		if err != nil || n < 1<<20 {
			os.Remove(tmp)
			fail("Download unvollständig")
			return
		}
		upd.mu.Lock()
		upd.state, upd.msg = 3, fmt.Sprintf("Update %s geladen - Neustart...", versionLabel(upd.latest))
		upd.mu.Unlock()
	}()
}

// renderUpdate: small update panel on the title screen
func (g *Game) renderUpdate() {
	upd.mu.Lock()
	st, latest, msg := upd.state, upd.latest, upd.msg
	upd.mu.Unlock()
	drawText(6, fbH-12, versionLabel(gameVersion), 0x8aa0a4, 1)
	switch st {
	case 1:
		if btn(button{fbW - 180, fbH - 28, 172, 16, "UPDATE: " + versionLabel(latest)}, true) {
			updDownload()
		}
	case 2, 4:
		drawText(fbW-8-textW(msg, 1), fbH-22, msg, map[bool]uint32{true: cRedL, false: cWhite}[st == 4], 1)
	case 3:
		drawText(fbW-8-textW(msg, 1), fbH-22, msg, cGreen, 1)
		g.saveMeta()
		upd.mu.Lock()
		upd.state = 5 // only once
		upd.mu.Unlock()
		updApply() // swaps the exe and restarts the game
	}
}
