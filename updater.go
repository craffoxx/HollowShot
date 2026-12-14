package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// Self-update via GitHub releases: at start the game asks GitHub for the
// newest release; if its tag is newer than gameVersion the title screen
// offers the update, downloads the new exe next to the old one and swaps it.
const (
	gameVersion = "1.27.1-beta"
	updRepo     = "craffoxx/HollowShot" // "owner/repo" - empty = updates disabled
)

var upd struct {
	mu       sync.Mutex
	latest   string
	assetURL string
	state    int // 0 idle, 1 available, 2 downloading, 3 ready, 4 error, 5 declined, 6 applying
	msg      string
	got      int64
	total    int64
	tmp      string
	check    string // result of the last check, shown in the patch notes box
	checkAt  time.Time
	checking bool
}

func updCheck() {
	upd.mu.Lock()
	if updRepo == "" || upd.checking || upd.state != 0 {
		upd.mu.Unlock()
		return
	}
	upd.checking, upd.checkAt, upd.check = true, time.Now(), "Suche nach Updates..."
	upd.mu.Unlock()
	go func() {
		msg := ""
		if !updFromRelease() {
			msg = updFromBranch()
		}
		upd.mu.Lock()
		upd.checking = false
		if msg == "" && upd.state == 0 {
			msg = "Aktuell - kein Update"
		}
		upd.check = msg
		upd.mu.Unlock()
	}()
}

// updRecheck: while the title screen is open, look again every 5 minutes
func updRecheck() {
	upd.mu.Lock()
	due := time.Since(upd.checkAt) > 5*time.Minute
	upd.mu.Unlock()
	if due {
		updCheck()
	}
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
				return true
			}
		}
	}
	return false // no newer release: the main branch decides
}

// updFromBranch: version.txt + Hollowshot.exe on the main branch
func updFromBranch() string {
	raw := "https://raw.githubusercontent.com/" + updRepo + "/main/"
	resp, err := httpc.Get(raw + "version.txt")
	if err != nil {
		return "Update-Prüfung: keine Verbindung"
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Sprintf("Update-Prüfung: Fehler %d", resp.StatusCode)
	}
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 64))
	ver := strings.TrimSpace(string(b))
	if ver != "" && versionNewer(ver, gameVersion) {
		updFound(ver, raw+"Hollowshot.exe")
	}
	return ""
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

// updDownload fetches the new exe into the temp folder (not the game
// folder: OneDrive or a virus scanner there can block the file), with a
// progress bar and a stall check
func updDownload() {
	upd.mu.Lock()
	if upd.state != 1 {
		upd.mu.Unlock()
		return
	}
	upd.state, upd.msg, upd.got, upd.total = 2, "Lade Update...", 0, 0
	url := upd.assetURL
	upd.mu.Unlock()
	go func() {
		tmp := filepath.Join(os.TempDir(), "Hollowshot_update.exe")
		var last string
		for try := 0; try < 3; try++ {
			if last = updFetch(url, tmp); last == "" {
				break
			}
		}
		upd.mu.Lock()
		defer upd.mu.Unlock()
		if last != "" {
			os.Remove(tmp)
			upd.state, upd.msg = 4, last
			return
		}
		upd.tmp = tmp
		upd.state, upd.msg = 3, "Update geladen - Neustart..."
	}()
}

type progReader struct {
	r    io.Reader
	tick chan struct{}
}

func (p progReader) Read(b []byte) (int, error) {
	n, err := p.r.Read(b)
	if n > 0 {
		upd.mu.Lock()
		upd.got += int64(n)
		upd.mu.Unlock()
		select {
		case p.tick <- struct{}{}:
		default:
		}
	}
	return n, err
}

// updFetch downloads url into tmp, returns "" or a short error for the player
func updFetch(url, tmp string) string {
	upd.mu.Lock()
	upd.got, upd.total = 0, 0
	upd.mu.Unlock()
	resp, err := httpDownload.Get(url)
	if err != nil {
		return "Keine Verbindung zu GitHub"
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Sprintf("Server antwortet %d", resp.StatusCode)
	}
	upd.mu.Lock()
	upd.total = resp.ContentLength
	upd.mu.Unlock()
	f, err := os.Create(tmp)
	if err != nil {
		return "Kein Schreibzugriff: " + filepath.Dir(tmp)
	}
	// no data for 15 seconds: give up instead of hanging forever
	tick, done := make(chan struct{}, 1), make(chan struct{})
	stalled := false
	go func() {
		for {
			select {
			case <-tick:
			case <-done:
				return
			case <-time.After(15 * time.Second):
				stalled = true
				resp.Body.Close()
				return
			}
		}
	}()
	n, err := io.Copy(f, progReader{io.LimitReader(resp.Body, 200<<20), tick})
	close(done)
	f.Close()
	if stalled {
		return "Download hängt (keine Daten)"
	}
	if err != nil {
		return "Download abgebrochen"
	}
	if resp.ContentLength > 0 && n != resp.ContentLength {
		return "Download unvollständig"
	}
	head := make([]byte, 2)
	r, err := os.Open(tmp)
	if err != nil {
		return "Datei blockiert (Virenscanner?)"
	}
	r.Read(head)
	r.Close()
	if string(head) != "MZ" {
		return "Download ist keine gültige Exe"
	}
	// checksum published next to the exe: a damaged or foreign file is refused
	if want := updWantSum(); want != "" && strings.Contains(url, "raw.githubusercontent") {
		f, err := os.Open(tmp)
		if err != nil {
			return "Datei blockiert (Virenscanner?)"
		}
		h := sha256.New()
		io.Copy(h, f)
		f.Close()
		if hex.EncodeToString(h.Sum(nil)) != want {
			return "Prüfsumme falsch - Download beschädigt"
		}
	}
	return ""
}

// updWantSum: SHA-256 of the new exe from the repository ("" if unknown)
func updWantSum() string {
	resp, err := httpc.Get("https://raw.githubusercontent.com/" + updRepo + "/main/Hollowshot.exe.sha256")
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return ""
	}
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 200))
	f := strings.Fields(string(b))
	if len(f) == 0 || len(f[0]) != 64 {
		return ""
	}
	return strings.ToLower(f[0])
}

// updModal: the update question on start, then progress / error / restart.
// Returns true while it covers the title screen.
func (g *Game) updModal(mx, my int, click, enter bool) bool {
	upd.mu.Lock()
	st, latest, msg, got, total := upd.state, upd.latest, upd.msg, upd.got, upd.total
	upd.mu.Unlock()
	if st == 0 || st >= 5 {
		return false
	}
	blendRect(0, 0, fbW, fbH, cBlack, 0.65)
	w, h := 300, 104
	x, y := (fbW-w)/2, (fbH-h)/2
	boxT(x, y, w, h, "UPDATE", cYellow)
	two := func(a, b string) (bool, bool) {
		ra := button{x + w/2 - 110, y + h - 26, 100, 16, a}
		rb := button{x + w/2 + 10, y + h - 26, 100, 16, b}
		return btn(ra, true), btn(rb, false)
	}
	in.mx, in.my, in.lPress = mx, my, click
	switch st {
	case 1:
		hd, q := updLine(latest)
		drawTextC(fbW/2, y+18, hd, cWhite, 1)
		drawTextC(fbW/2, y+34, versionLabel(gameVersion)+"  ->  "+versionLabel(latest), cYellow, 1)
		drawTextC(fbW/2, y+50, q, cGrey3, 1)
		yes, no := two("JA", "NEIN")
		if yes || enter {
			updDownload()
		} else if no || in.press[0x1B] {
			upd.mu.Lock()
			upd.state = 5
			upd.mu.Unlock()
		}
	case 2:
		drawTextC(fbW/2, y+22, msg, cWhite, 1)
		p := 0.0
		if total > 0 {
			p = float64(got) / float64(total)
		}
		segBar(x+20, y+42, w-40, 8, p, cYellow, 0)
		drawTextC(fbW/2, y+60, fmt.Sprintf("%.1f / %.1f MB", float64(got)/1e6, float64(total)/1e6), cGrey3, 1)
	case 3:
		drawTextC(fbW/2, y+40, msg, cGreen, 1)
		g.saveMeta()
		upd.mu.Lock()
		upd.state = 6
		upd.mu.Unlock()
		updApply() // swaps the exe and restarts the game
	case 4:
		drawTextC(fbW/2, y+22, "Update fehlgeschlagen:", cRedL, 1)
		drawTextC(fbW/2, y+38, clip(msg, w-20), cWhite, 1)
		retry, later := two("ERNEUT", "SPÄTER")
		if retry {
			upd.mu.Lock()
			upd.state = 1
			upd.mu.Unlock()
			updDownload()
		} else if later {
			upd.mu.Lock()
			upd.state = 5
			upd.mu.Unlock()
		}
	}
	return true
}

// renderUpdate: permanent patch notes box in the bottom right corner;
// after "Nein" it also offers the update again
func (g *Game) renderUpdate() {
	w, h := 196, 118
	x, y := fbW-w-6, fbH-h-20
	upd.mu.Lock()
	st, latest := upd.state, upd.latest
	upd.mu.Unlock()
	if st == 5 && btn(button{x, y - 20, w, 16, "UPDATE " + versionLabel(latest) + " LADEN"}, true) {
		upd.mu.Lock()
		upd.state = 1
		upd.mu.Unlock()
	}
	updRecheck()
	upd.mu.Lock()
	cm := upd.check
	upd.mu.Unlock()
	if cm != "" && st != 5 {
		cc := uint32(0x80a080)
		if strings.HasPrefix(cm, "Update-Prüfung") {
			cc = cRedL
		}
		drawText(x+w-textW(cm, 1), y-11, cm, cc, 1)
	}
	hov := inRect(in.mx, in.my, x, y, w, h)
	col := uint32(0xc8a040)
	if hov {
		col = cYellow
	}
	boxT(x, y, w, h, "PATCHNOTES "+versionLabel(gameVersion), col)
	yy := y + 12
	for _, l := range notesWrapped(w - 14) {
		if yy > y+h-22 {
			drawText(x+7, y+h-11, "... klicken für mehr", col, 1)
			break
		}
		drawText(x+7, yy, l, 0xd0d8da, 1)
		yy += 10
	}
	if hov && in.lPress {
		g.notesOpen = true
		g.lockInput()
	}
}

// notesWrapped: the current version's notes re-wrapped for the small box
func notesWrapped(width int) []string {
	if len(changelog) == 0 {
		return nil
	}
	var paras []string
	for _, l := range changelog[0].lines {
		if strings.HasPrefix(l, "  ") && len(paras) > 0 {
			paras[len(paras)-1] += " " + strings.TrimSpace(l)
		} else {
			paras = append(paras, l)
		}
	}
	var out []string
	for _, p := range paras {
		for i, l := range wrap(p, width-8, 1) {
			if i == 0 {
				out = append(out, "· "+l)
			} else {
				out = append(out, "  "+l)
			}
		}
	}
	return out
}

// updLine: a different greeting for every new version
func updLine(ver string) (string, string) {
	lines := [][2]string{
		{"Aus der Tiefe dringt frisches Gestein!", "Jetzt hinabsteigen?"},
		{"Die Gruft hat sich verändert...", "Neue Gänge freilegen?"},
		{"Der Schmied hat neue Kugeln gegossen!", "Ins Gepäck damit?"},
		{"Etwas regt sich unter deinen Füßen.", "Nachsehen?"},
		{"Die Bosse haben trainiert. Du auch?", "Update holen?"},
		{"Ein Bote aus der Oberwelt ist da!", "Sein Paket annehmen?"},
		{"Frische Pixel, frisch aus dem Fels!", "Jetzt einsammeln?"},
		{"Die Höhle hat umgebaut.", "Willst du sehen, was neu ist?"},
		{"Neue Splitter funkeln im Dunkeln!", "Aufheben?"},
		{"Die Fäulnis hat Konkurrenz bekommen.", "Herausfinden, welche?"},
	}
	h := 0
	for _, c := range ver {
		h = h*31 + int(c)
	}
	l := lines[(h%len(lines)+len(lines))%len(lines)]
	return l[0], l[1]
}
