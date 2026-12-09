package main

import (
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Online leaderboard (dreamlo.com, free tier: top 25, plain http).
// Score = total points of a run, "seconds" field = reached stage.
const (
	dlBase = "http://dreamlo.com/lb/"
)

// boards: 0 = runs up to stage 20, 1 = endless mode, 2 = daily challenge
// (daily names carry "~MMDD" so every day starts fresh)
var (
	dlPrivate = [4]string{"2X_eziDTGUiQn59-YuRmXgY6FdaLctQUewaJTqxMZLFw", "jLt5aRfetEW5S1GvEzBAWwCOVveznfYUWSbsjqQ2CX5Q", "ATe2jJaYbkawJCLypxfVpQDx1TmqOwfUeaNH4KtnMRQw", "T2lOBEIunEi-WdIr0sIXmAm4rigk8ca0y2H1jMagyFvw"}
	dlPublic  = [4]string{"6b1181f28f40bba05085a0c7", "6b1856c28f40bd1a407eba76", "6b185c968f40bd1a407ec89f", "6b1922bd8f40bd1a407fdf4e"}
)

func daySuffix() string { return fmt.Sprintf("~%04d", today()%10000) }

func boardSuffix(board int) string {
	if board == 3 {
		return fmt.Sprintf("~W%04d", thisWeek()%10000)
	}
	return daySuffix()
}

func (g *Game) lbBoard() int {
	if g.weekly {
		return 3
	}
	if g.daily {
		return 2
	}
	if g.endless {
		return 1
	}
	return 0
}

type lbEntry struct {
	name  string
	score int
	stage int
	note  string
	cc    string
	prof  *Profile
}

var lb struct {
	mu        sync.Mutex
	tab       int
	lists     [4][]lbEntry
	submitAt  time.Time
	loading   bool
	err       string
	fetched   time.Time
	submitMsg string
	submitOK  bool
}

var httpc = &http.Client{Timeout: 8 * time.Second}

// lbFetch loads the list in the background
func lbFetch() {
	lb.mu.Lock()
	if lb.loading {
		lb.mu.Unlock()
		return
	}
	lb.loading, lb.err = true, ""
	board := lb.tab
	lb.mu.Unlock()
	go func() {
		entries, err := lbGet(board)
		lb.mu.Lock()
		defer lb.mu.Unlock()
		lb.loading = false
		if err != nil {
			lb.err = "Keine Verbindung zur Bestenliste"
			return
		}
		lb.lists[board], lb.fetched = entries, time.Now()
	}()
}

func lbGet(board int) ([]lbEntry, error) {
	resp, err := httpc.Get(dlBase + dlPublic[board] + "/pipe")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(io.LimitReader(resp.Body, 1<<16))
	if err != nil {
		return nil, err
	}
	var out []lbEntry
	for _, line := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		f := strings.Split(strings.TrimSpace(line), "|")
		if len(f) < 3 {
			continue
		}
		sc, _ := strconv.Atoi(f[1])
		st, _ := strconv.Atoi(f[2])
		e := lbEntry{name: strings.ReplaceAll(f[0], "+", " "), score: sc, stage: st}
		if len(f) > 3 {
			e.note = f[3]
			parts := strings.Split(e.note, "-")
			e.note = parts[0]
			if len(parts) > 1 {
				e.cc = parts[1]
			}
			if len(parts) > 2 {
				e.prof = decodeProfile(parts[2])
				if e.prof != nil {
					e.prof.Country = len(countries) - 1
					for ci, c := range countries {
						if c.code == e.cc {
							e.prof.Country = ci
						}
					}
				}
			}
		}
		// old game versions sent endless runs to the normal board
		if board == 0 && (e.note == "endlos" || e.stage > 20) {
			continue
		}
		if board >= 2 {
			k := strings.LastIndex(e.name, "~")
			if k < 0 || e.name[k:] != boardSuffix(board) {
				continue
			}
			e.name = e.name[:k]
		}
		out = append(out, e)
	}
	return out, nil
}

var boardNames = []string{"BIS STUFE 20", "ENDLOS", "HEUTE", "WOCHE"}

// rankLine: the place of this run in its online board, for the end screen
func (g *Game) rankLine() (string, uint32) {
	if g.cheated {
		return "Run mit Cheats - nicht in der Bestenliste", cGrey2
	}
	if !g.lbSent || g.meta.Name == "" {
		return "", 0
	}
	board := g.lbBoard()
	lb.mu.Lock()
	defer lb.mu.Unlock()
	if !lb.submitOK {
		return "", 0
	}
	if lb.tab != board || !lb.fetched.After(lb.submitAt) {
		return "Platz wird ermittelt...", cGrey3
	}
	me := cleanName(g.meta.Name)
	run := int(math.Min(g.totalScore, 2147483647))
	rank, best := 1, 0
	for i, e := range lb.lists[board] {
		if e.score > run {
			rank++
		}
		if e.name == me && best == 0 {
			best = i + 1
		}
	}
	name := boardNames[board]
	if rank > 25 {
		s := "Nicht in den Top 25 (" + name + ")"
		if best > 0 {
			s += fmt.Sprintf(" · Dein Bestwert: Platz %d", best)
		}
		return s, cGrey3
	}
	s := fmt.Sprintf("PLATZ %d in %s", rank, name)
	col := uint32(cYellow)
	if best > 0 && best < rank {
		s += fmt.Sprintf(" · Dein Bestwert: Platz %d", best)
		col = cWhite
	}
	return s, col
}

// lbSubmit sends the result of a run in the background
func lbSubmit(name string, score float64, stage int, board int, cc string, look *Profile) {
	name = cleanName(name)
	if name == "" || score < 1 || demoMode {
		return
	}
	sc := int(math.Min(score, 2147483647))
	note := []string{"normal", "endlos", "daily", "weekly"}[board]
	if board >= 2 {
		lbCleanDaily(board)
		name += boardSuffix(board)
	}
	if len(cc) != 2 || cc == "--" {
		cc = "XX"
	}
	note += "-" + cc + "-" + encodeProfile(look)
	lb.mu.Lock()
	lb.submitMsg, lb.submitOK = "Wird eingetragen...", false
	lb.submitAt = time.Now()
	lb.mu.Unlock()
	go func() {
		u := fmt.Sprintf("%s%s/add/%s/%d/%d/%s", dlBase, dlPrivate[board], url.PathEscape(name), sc, stage, note)
		resp, err := httpc.Get(u)
		lb.mu.Lock()
		if err != nil {
			lb.submitMsg, lb.submitOK = "Bestenliste nicht erreichbar", false
			lb.mu.Unlock()
			return
		}
		resp.Body.Close()
		lb.submitMsg, lb.submitOK = "In der Online-Bestenliste eingetragen!", true
		lb.tab = board
		lb.mu.Unlock()
		lbFetch()
	}()
}

// lbCleanDaily removes yesterday's entries so the 25 places stay free
func lbCleanDaily(board int) {
	go func() {
		resp, err := httpc.Get(dlBase + dlPublic[board] + "/pipe")
		if err != nil {
			return
		}
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<16))
		resp.Body.Close()
		for _, line := range strings.Split(strings.TrimSpace(string(b)), "\n") {
			n := strings.Split(line, "|")[0]
			if k := strings.LastIndex(n, "~"); n != "" && (k < 0 || n[k:] != boardSuffix(board)) {
				if r, err := httpc.Get(dlBase + dlPrivate[board] + "/delete/" + n); err == nil {
					r.Body.Close()
				}
			}
		}
	}()
}

// cleanName keeps names safe for the leaderboard URL
func cleanName(s string) string {
	var b strings.Builder
	n := 0
	for _, r := range strings.TrimSpace(s) {
		if n >= 14 {
			break
		}
		if r == '*' || r == '~' || r == '/' || r == '\\' || r == '|' || r == '?' || r == '#' || r == '%' || r < 32 {
			continue
		}
		b.WriteRune(r)
		n++
	}
	return strings.TrimSpace(b.String())
}

// textField: single line text input; returns true when Enter was pressed
func textField(x, y, w int, s *string, active bool) bool {
	box(x, y, w, 17, map[bool]uint32{true: cYellow, false: cGrey2}[active])
	if active {
		for _, r := range in.chars {
			if len([]rune(*s)) < 14 && r != '*' && r != '/' && r != '|' {
				*s += string(r)
			}
		}
		if in.press[0x08] && len(*s) > 0 {
			rs := []rune(*s)
			*s = string(rs[:len(rs)-1])
		}
	}
	t := *s
	if active && int(blinkT*2)%2 == 0 {
		t += "_"
	}
	drawText(x+6, y+5, t, cWhite, 1)
	return active && in.press[0x0D]
}

// renderLeaderboard: title menu screen with the online top 25
func (g *Game) renderLeaderboard() {
	bx, by, bw, bh := 30, 12, fbW-60, fbH-24
	boxT(bx, by, bw, bh, "ONLINE-BESTENLISTE", cYellow)
	drawText(bx+14, by+16, "Dein Name:", cGrey3, 1)
	if textField(bx+80, by+11, 140, &g.nameEdit, true) || btn(button{bx + 228, by + 11, 70, 17, "SPEICHERN"}, false) {
		if n := cleanName(g.nameEdit); n != "" {
			g.meta.Name = n
			g.nameEdit = n
			g.saveMeta()
			playSound(sndPick)
		}
	}
	if g.meta.Name == "" {
		drawText(bx+306, by+16, "Ohne Namen wird nichts eingetragen", cRedL, 1)
	}
	// tabs: runs up to stage 20 / endless mode
	for t, name := range []string{"BIS STUFE 20", "ENDLOS", "HEUTE", "WOCHE"} {
		tx := fbW/2 - 224 + t*114
		lb.mu.Lock()
		cur := lb.tab
		lb.mu.Unlock()
		hov := inRect(in.mx, in.my, tx, by+32, 106, 15)
		acc := uint32(cGrey1)
		if t == cur {
			acc = cYellow
		} else if hov {
			acc = cWhite
		}
		box(tx, by+32, 106, 15, acc)
		tc := uint32(cGrey3)
		if t == cur {
			tc = cYellow
		}
		drawTextC(tx+53, by+36, name, tc, 1)
		if hov && in.lPress && t != cur {
			lb.mu.Lock()
			lb.tab = t
			lb.mu.Unlock()
			g.lbScroll = 0
			playSound(sndSelect)
			lbFetch()
		}
	}
	lb.mu.Lock()
	entries := append([]lbEntry(nil), lb.lists[lb.tab]...)
	loading, err := lb.loading, lb.err
	lb.mu.Unlock()
	y := by + 54
	drawText(bx+20, y, "PLATZ", cGrey2, 1)
	drawText(bx+80, y, "NAME", cGrey2, 1)
	drawText(bx+bw-310, y, "LAND", cGrey2, 1)
	drawText(bx+bw-250, y, "STUFE", cGrey2, 1)
	drawText(bx+bw-150, y, "PUNKTE", cGrey2, 1)
	y += 12
	fillRect(bx+14, y-2, bw-28, 1, cGrey1)
	switch {
	case loading && len(entries) == 0:
		drawTextC(fbW/2, y+40, "Lade Bestenliste...", cGrey3, 1)
	case err != "" && len(entries) == 0:
		drawTextC(fbW/2, y+40, err, cRedL, 1)
	case len(entries) == 0:
		drawTextC(fbW/2, y+40, "Noch keine Einträge - sei der Erste!", cGrey3, 1)
	}
	rowH := 17
	maxRows := (by + bh - 34 - y) / rowH
	maxScroll := maxi(0, len(entries)-maxRows)
	g.lbScroll = maxi(0, minI(maxScroll, g.lbScroll-in.wheel))
	if maxScroll > 0 {
		drawTextC(fbW/2, by+bh-21, fmt.Sprintf("Mausrad: Platz %d-%d von %d", g.lbScroll+1, minI(len(entries), g.lbScroll+maxRows), len(entries)), cGrey2, 1)
	}
	for j := 0; j < maxRows && g.lbScroll+j < len(entries); j++ {
		i := g.lbScroll + j
		e := entries[i]
		ry := y + j*rowH + 4
		c := uint32(cWhite)
		switch i {
		case 0:
			c = cYellow
		case 1:
			c = 0xd0d0e0
		case 2:
			c = 0xd09060
		}
		if strings.EqualFold(e.name, g.meta.Name) && g.meta.Name != "" {
			fillRect(bx+14, ry-6, bw-28, rowH, 0x2a3a2a)
		}
		drawText(bx+24, ry, fmt.Sprintf("%2d.", i+1), c, 1)
		if e.prof != nil {
			drawAvatar(bx+60, ry+11, 1, e.prof, 0, false, false, g.time)
		} else {
			drawTextC(bx+60, ry, "?", cGrey2, 1)
		}
		drawText(bx+80, ry, clip(e.name, bw-400), c, 1)
		if e.cc != "" {
			drawText(bx+bw-306, ry, clip(e.cc, 30), c, 1)
		}
		st := fmt.Sprint(e.stage)
		if e.note == "endlos" {
			st += " ∞"
		}
		drawText(bx+bw-250, ry, strings.ReplaceAll(st, "∞", "E"), c, 1)
		drawText(bx+bw-150, ry, fmtNum(float64(e.score)), c, 1)
	}
	if btn(button{bx + 14, by + bh - 26, 104, 17, "AKTUALISIEREN"}, false) {
		lbFetch()
	}
	if btn(button{bx + bw - 120, by + bh - 26, 104, 17, "ZURÜCK"}, true) || in.press[0x1B] {
		g.st = ST_TITLE
	}
}

func (g *Game) openLeaderboard() {
	g.nameEdit = g.meta.Name
	g.st = ST_LB
	lbFetch()
}

// myCC: country code of the local profile for leaderboard entries
func (g *Game) myCC() string {
	return countries[g.prof().Country%len(countries)].code
}

const b62 = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ_."

func profFields(p *Profile) []*int {
	return []*int{&p.Country, &p.Race, &p.Skin, &p.Hair, &p.HairCol, &p.Beard, &p.Hat, &p.HatCol,
		&p.Eyes, &p.EyeCol, &p.Top, &p.TopCol, &p.Pants, &p.Boots, &p.Pack, &p.Flame, &p.Lamp}
}

// encodeProfile packs the look into 17 base-64 characters for dreamlo
// (the country is restored from the separate country code)
func encodeProfile(p *Profile) string {
	if p == nil {
		return ""
	}
	q := *p
	q.Country = 0 // carried by the country code instead
	var b []byte
	for _, f := range profFields(&q) {
		b = append(b, b62[(*f%64+64)%64])
	}
	return string(b)
}

func decodeProfile(s string) *Profile {
	p := &Profile{Set: true}
	fs := profFields(p)
	if len(s) != len(fs) {
		return nil
	}
	for i, f := range fs {
		v := strings.IndexByte(b62, s[i])
		if v < 0 {
			return nil
		}
		*f = v
	}
	if p.Race >= len(races) {
		p.Race = 0
	}
	return p
}
