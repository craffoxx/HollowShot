package main

import (
	_ "embed"
	"encoding/binary"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

// ---------------- mixer ----------------
const mixRate = 44100

var mixRateF = float64(mixRate)

type voice struct {
	data []float32
	pos  float64
	step float64
	vol  float32
	loop bool
}

var (
	voices     []*voice
	musicCur   *voice
	musicOld   *voice
	musicFade  float32 = 1
	musicVol   float32 = 0.42
	sfxVol     float32 = 0.65
	masterVol  float32 = 0.8
	musicOff   bool
	audioOn    bool // true when an output device is running
	lastPlayed = map[*float32]int64{}
	mixClock   int64
)

// playSound starts a sound effect; identical sounds are rate-limited
func playSound(s []float32) { playSoundV(s, 1, 1) }

func playSoundV(s []float32, vol, pitch float64) {
	if !audioOn || muted || len(s) == 0 {
		return
	}
	key := &s[0]
	if t, ok := lastPlayed[key]; ok && mixClock-t < mixRate/25 {
		return
	}
	lastPlayed[key] = mixClock
	if len(voices) >= 28 {
		voices = voices[1:]
	}
	voices = append(voices, &voice{data: s, step: pitch, vol: float32(vol)})
}

func setMusic(s []float32) {
	if !audioOn {
		return
	}
	if musicCur != nil && len(s) > 0 && len(musicCur.data) > 0 && &musicCur.data[0] == &s[0] {
		return
	}
	musicOld = musicCur
	musicCur = &voice{data: s, step: 1, vol: 1, loop: true}
	musicFade = 0
}

// mixInto fills a 16-bit buffer with the current sound mix
func mixInto(out []int16) {
	for i := range out {
		var acc float32
		// music with crossfade
		if musicFade < 1 {
			musicFade += 1.0 / (mixRate * 0.8)
			if musicFade >= 1 {
				musicFade = 1
				musicOld = nil
			}
		}
		if !musicOff {
			if v := musicCur; v != nil && len(v.data) > 0 {
				acc += v.data[int(v.pos)] * musicVol * musicFade
				v.pos++
				if int(v.pos) >= len(v.data) {
					v.pos = 0
				}
			}
			if v := musicOld; v != nil && len(v.data) > 0 {
				acc += v.data[int(v.pos)] * musicVol * (1 - musicFade)
				v.pos++
				if int(v.pos) >= len(v.data) {
					v.pos = 0
				}
			}
		}
		for _, v := range voices {
			p := int(v.pos)
			if p < len(v.data) {
				acc += v.data[p] * v.vol * sfxVol
				v.pos += v.step
			}
		}
		// master volume + soft clip
		acc = float32(math.Tanh(float64(acc*masterVol) * 1.1))
		out[i] = int16(acc * 30000)
	}
	mixClock += int64(len(out))
	alive := voices[:0]
	for _, v := range voices {
		if int(v.pos) < len(v.data) {
			alive = append(alive, v)
		}
	}
	voices = alive
}

// ---------------- chiptune synthesis ----------------
func noteFreq(n float64) float64 { return 440 * math.Pow(2, (n-69)/12) }

type osc int

const (
	oPulse12 osc = iota
	oPulse25
	oPulse50
	oTri
	oNoise
	oNoiseP // periodic ("metallic") noise
	oSine
)

// render a tone with pitch slide (f0 -> f1), ADSR-ish envelope, optional vibrato
func tone(buf []float32, start int, dur float64, f0, f1 float64, o osc, vol float64, vib float64) {
	n := int(dur * mixRate)
	ph := 0.0
	lfsr := uint16(1)
	noiseVal := 1.0
	nph := 0.0
	att, rel := int(0.003*mixRateF), int(math.Min(0.03, dur*0.3)*mixRate)
	for i := 0; i < n && start+i < len(buf); i++ {
		if start+i < 0 {
			continue
		}
		t := float64(i) / float64(n)
		f := f0 * math.Pow(f1/f0, t)
		if vib > 0 && float64(i) > 0.12*mixRate {
			f *= 1 + vib*math.Sin(float64(i)/mixRate*2*math.Pi*5.5)
		}
		ph += f / mixRate
		ph -= math.Floor(ph)
		var s float64
		switch o {
		case oPulse12, oPulse25, oPulse50:
			duty := []float64{0.125, 0.25, 0.5}[o]
			if ph < duty {
				s = 1
			} else {
				s = -1
			}
		case oTri:
			s = 4*math.Abs(ph-0.5) - 1
			s = math.Round(s*8) / 8 // 4-bit steps like the NES triangle
		case oNoise, oNoiseP:
			nph += f / mixRate
			for nph >= 1 {
				nph--
				tap := uint16(1)
				if o == oNoiseP {
					tap = 6
				}
				b := (lfsr ^ (lfsr >> tap)) & 1
				lfsr = (lfsr >> 1) | (b << 14)
				noiseVal = float64(lfsr&1)*2 - 1
			}
			s = noiseVal
		case oSine:
			s = math.Sin(ph * 2 * math.Pi)
		}
		env := 1.0
		if i < att {
			env = float64(i) / float64(att)
		}
		if i > n-rel {
			env *= float64(n-i) / float64(rel)
		}
		buf[start+i] += float32(s * env * vol)
	}
}

// percussive tone: exponential decay envelope
func perc(buf []float32, start int, dur, f0, f1 float64, o osc, vol, decay float64) {
	n := int(dur * mixRate)
	tmp := make([]float32, n)
	tone(tmp, 0, dur, f0, f1, o, vol, 0)
	for i := 0; i < n && start+i < len(buf); i++ {
		if start+i >= 0 {
			buf[start+i] += tmp[i] * float32(math.Exp(-float64(i)/mixRate*decay))
		}
	}
}

func sfx(dur float64, f func(b []float32)) []float32 {
	b := make([]float32, int(dur*mixRate))
	f(b)
	return b
}

var (
	sndPick, sndBoom, sndHurt, sndClear, sndUnlock []float32
	sndShoot, sndHit, sndBreak, sndZap, sndRoar    []float32
	sndSelect, sndCoin                             []float32
	sndGlass, sndSoft                              []float32
)

func initSounds() {
	sndShoot = sfx(0.09, func(b []float32) { perc(b, 0, 0.09, 1250, 500, oPulse25, 0.35, 18) })
	sndHit = sfx(0.035, func(b []float32) {
		perc(b, 0, 0.035, 2400, 1800, oPulse12, 0.12, 60)
		perc(b, 0, 0.03, 6000, 6000, oNoise, 0.06, 80)
	})
	sndBreak = sfx(0.08, func(b []float32) { perc(b, 0, 0.08, 3000, 900, oNoise, 0.22, 35) })
	sndGlass = sfx(0.2, func(b []float32) {
		perc(b, 0, 0.2, 4200, 2600, oSine, 0.16, 20)
		perc(b, 0, 0.05, 7000, 7000, oNoise, 0.06, 60)
	})
	sndSoft = sfx(0.07, func(b []float32) { perc(b, 0, 0.07, 900, 300, oNoise, 0.25, 40) })
	sndBoom = sfx(0.6, func(b []float32) {
		perc(b, 0, 0.6, 900, 120, oNoise, 0.6, 6)
		perc(b, 0, 0.35, 140, 40, oPulse50, 0.35, 9)
	})
	sndZap = sfx(0.14, func(b []float32) {
		perc(b, 0, 0.14, 7000, 2500, oNoiseP, 0.25, 20)
		for k := 0; k < 4; k++ {
			perc(b, k*int(0.03*mixRateF), 0.03, 1600+rand.Float64()*900, 900, oPulse12, 0.14, 40)
		}
	})
	sndPick = sfx(0.22, func(b []float32) {
		for k, n := range []float64{84, 88, 91, 96} {
			tone(b, k*int(0.045*mixRateF), 0.06, noteFreq(n), noteFreq(n), oPulse50, 0.22, 0)
		}
	})
	sndCoin = sfx(0.18, func(b []float32) {
		tone(b, 0, 0.05, noteFreq(83), noteFreq(83), oPulse25, 0.22, 0)
		tone(b, int(0.05*mixRateF), 0.13, noteFreq(88), noteFreq(88), oPulse25, 0.22, 0)
	})
	sndUnlock = sfx(0.45, func(b []float32) {
		for k, n := range []float64{72, 76, 79, 84, 88, 91} {
			tone(b, k*int(0.05*mixRateF), 0.12, noteFreq(n), noteFreq(n), oPulse25, 0.2, 0.01)
		}
	})
	sndClear = sfx(1.3, func(b []float32) {
		mel := []float64{72, 76, 79, 84, 79, 84}
		dur := []float64{0.12, 0.12, 0.12, 0.25, 0.12, 0.5}
		t := 0.0
		for k, n := range mel {
			tone(b, int(t*mixRate), dur[k], noteFreq(n), noteFreq(n), oPulse50, 0.24, 0.012)
			tone(b, int(t*mixRate), dur[k], noteFreq(n-12), noteFreq(n-12), oTri, 0.3, 0)
			t += dur[k]
		}
	})
	sndHurt = sfx(0.4, func(b []float32) {
		perc(b, 0, 0.4, 420, 90, oPulse50, 0.35, 5)
		perc(b, 0, 0.2, 1200, 300, oNoise, 0.25, 12)
	})
	sndRoar = sfx(1.1, func(b []float32) {
		tone(b, 0, 1.1, 90, 55, oPulse25, 0.3, 0.05)
		perc(b, 0, 1.1, 400, 150, oNoiseP, 0.35, 2.5)
	})
	sndSelect = sfx(0.06, func(b []float32) { perc(b, 0, 0.06, 1320, 1320, oPulse50, 0.2, 25) })
}

// ---------------- procedural chiptune composer ----------------
type trackDef struct {
	bpm   float64
	root  int
	scale []int
	prog  []int
	drive int
	seed  int64
	duty  osc
}

var (
	scMinor  = []int{0, 2, 3, 5, 7, 8, 10}
	scMajor  = []int{0, 2, 4, 5, 7, 9, 11}
	scPhrygD = []int{0, 1, 4, 5, 7, 8, 10}
	scDorian = []int{0, 2, 3, 5, 7, 9, 10}
	scLydian = []int{0, 2, 4, 6, 7, 9, 11}
	scHarm   = []int{0, 2, 3, 5, 7, 8, 11}
)

const (
	MUS_TITLE = iota
	MUS_ACT1
	MUS_ACT2
	MUS_BOSS
	MUS_SHOP
	MUS_MOSS // one track per biome, same order as BI_*
	MUS_CRYSTAL
	MUS_MUSH
	MUS_FROST
	MUS_MAGMA
	MUS_VOID
	MUS_ULT
	NMUS
)

var musDefs = [NMUS]trackDef{
	{96, 57, scMinor, []int{0, 5, 2, 6}, 0, 11, oPulse25},
	{128, 62, scDorian, []int{0, 5, 6, 4}, 1, 21, oPulse50},
	{138, 64, scMinor, []int{0, 3, 5, 4}, 1, 33, oPulse25},
	{162, 60, scPhrygD, []int{0, 1, 0, 6}, 2, 47, oPulse50},
	{112, 65, scMajor, []int{0, 4, 5, 3}, 0, 5, oPulse25},
	{104, 60, scDorian, []int{0, 3, 4, 3}, 0, 101, oPulse25}, // moss: calm, earthy
	{132, 67, scLydian, []int{0, 1, 4, 5}, 1, 202, oPulse12}, // crystal: bright, glassy
	{118, 58, scDorian, []int{0, 2, 5, 4}, 1, 303, oPulse50}, // mushrooms: bouncy
	{96, 62, scMinor, []int{0, 5, 3, 4}, 0, 404, oPulse12},   // frost: slow, cold
	{150, 57, scHarm, []int{0, 5, 4, 4}, 2, 505, oPulse50},   // magma: driving
	{124, 55, scPhrygD, []int{0, 1, 6, 1}, 1, 606, oPulse25}, // void: eerie
	{176, 57, scHarm, []int{0, 1, 4, 5}, 2, 707, oPulse50},   // ultimate boss
}

var musCache [NMUS][]float32
var customMusic [][]float32

func scaleNote(def trackDef, deg, oct int) int {
	n := len(def.scale)
	o := deg / n
	d := deg % n
	if d < 0 {
		d += n
		o--
	}
	return def.root + def.scale[d] + 12*(o+oct)
}

func renderTrack(def trackDef) []float32 {
	r := rand.New(rand.NewSource(def.seed))
	bars := 16
	step := 60 / def.bpm / 4
	stepN := step * mixRate
	total := int(float64(bars*16) * stepN)
	buf := make([]float32, total+mixRate)
	at := func(s int) int { return int(float64(s) * stepN) }
	// melody phrases: A (4 bars) and B (4 bars), form A A B A
	rhythms := [][]int{{4, 2, 2, 4, 4}, {2, 2, 2, 2, 8}, {3, 3, 2, 4, 4}, {8, 4, 4}, {2, 2, 4, 2, 2, 4}, {6, 2, 4, 4}}
	makePhrase := func() [][2]int { // (step offset, degree) per note; degree -99 = rest
		var notes [][2]int
		deg := 7 + r.Intn(3)
		for bar := 0; bar < 4; bar++ {
			rh := rhythms[r.Intn(len(rhythms))]
			pos := 0
			for _, l := range rh {
				chordRoot := def.prog[bar%len(def.prog)]
				if r.Float64() < 0.5 {
					// move to a chord tone
					tones := []int{chordRoot, chordRoot + 2, chordRoot + 4}
					target := tones[r.Intn(3)] + 7
					deg += clampi(target-deg, -2, 2)
				} else {
					deg += []int{-1, 1, -2, 2, 0}[r.Intn(5)]
				}
				deg = clampi(deg, 4, 13)
				if r.Float64() < 0.1 && pos > 0 {
					notes = append(notes, [2]int{bar*16 + pos, -99})
				} else {
					notes = append(notes, [2]int{bar*16 + pos, deg})
				}
				notes = append(notes, [2]int{-l, 0}) // length marker
				pos += l
			}
		}
		return notes
	}
	A, B := makePhrase(), makePhrase()
	form := [][][2]int{A, A, B, A}
	for sec, ph := range form {
		base := sec * 64
		for k := 0; k+1 < len(ph); k += 2 {
			p, d := ph[k][0], ph[k][1]
			l := -ph[k+1][0]
			if d == -99 {
				continue
			}
			if sec == 1 && k >= len(ph)-2 {
				d = 7 // resolve to the tonic at the end of A'
			}
			f := noteFreq(float64(scaleNote(def, d, 0)))
			tone(buf, at(base+p), float64(l)*step*0.92, f, f, def.duty, 0.16, 0.008)
		}
	}
	for bar := 0; bar < bars; bar++ {
		chord := def.prog[bar%len(def.prog)]
		b0 := bar * 16
		// bass (triangle)
		bassPat := []int{0, 3, 6, 8, 11, 14}
		if def.drive == 0 {
			bassPat = []int{0, 6, 8, 12}
		}
		for i, s := range bassPat {
			deg := chord
			if i%3 == 2 {
				deg = chord + 4
			}
			f := noteFreq(float64(scaleNote(def, deg, -2)))
			tone(buf, at(b0+s), step*2.2, f, f, oTri, 0.3, 0)
		}
		// arpeggio (thin pulse)
		arp := []int{0, 2, 4, 2}
		for s := 0; s < 16; s++ {
			if def.drive == 0 && s%2 == 1 {
				continue
			}
			f := noteFreq(float64(scaleNote(def, chord+arp[s%4], -1)))
			tone(buf, at(b0+s), step*0.9, f, f, oPulse12, 0.055, 0)
		}
		// drums (noise channel)
		var kick, snare, hat []int
		switch def.drive {
		case 0:
			kick, snare, hat = []int{0}, []int{8}, []int{4, 12}
		case 1:
			kick, snare, hat = []int{0, 8, 10}, []int{4, 12}, []int{0, 2, 4, 6, 8, 10, 12, 14}
		default:
			kick, snare = []int{0, 3, 6, 8, 11, 14}, []int{4, 12}
			for s := 0; s < 16; s++ {
				hat = append(hat, s)
			}
		}
		for _, s := range kick {
			perc(buf, at(b0+s), 0.12, 150, 45, oSine, 0.45, 18)
		}
		for _, s := range snare {
			perc(buf, at(b0+s), 0.14, 2500, 1500, oNoise, 0.2, 20)
		}
		for _, s := range hat {
			perc(buf, at(b0+s), 0.03, 9000, 9000, oNoise, 0.06, 90)
		}
		if bar%4 == 3 && def.drive > 0 { // fill
			for s := 12; s < 16; s++ {
				perc(buf, at(b0+s), 0.08, 3000, 1200, oNoise, 0.15, 25)
			}
		}
	}
	// seamless loop: fold the tail back onto the start
	tail := buf[total:]
	for i := range tail {
		buf[i] += tail[i]
	}
	buf = buf[:total]
	// normalise
	peak := float32(0.001)
	for _, v := range buf {
		if v > peak {
			peak = v
		} else if -v > peak {
			peak = -v
		}
	}
	for i := range buf {
		buf[i] = buf[i] / peak * 0.8
	}
	return buf
}

var musMu sync.Mutex

func music(id int) []float32 {
	musMu.Lock()
	defer musMu.Unlock()
	if musCache[id] == nil {
		musCache[id] = renderTrack(musDefs[id])
	}
	return musCache[id]
}

// prewarmMusic renders all tracks in the background so level starts don't stutter
func prewarmMusic() {
	for id := 0; id < NMUS; id++ {
		music(id)
	}
}

// ---------------- embedded level song (8-bit mu-law, 32 kHz) ----------------
//
//go:embed song.adp
var songAdp []byte // IMA ADPCM, 4 bit per sample (half the size of the old mu-law file)

var (
	songData []float32
	songMu   sync.Mutex
	songOnce sync.Once
)

func songReady() []float32 {
	songMu.Lock()
	defer songMu.Unlock()
	return songData
}

var adpIdx = [16]int{-1, -1, -1, -1, 2, 4, 6, 8, -1, -1, -1, -1, 2, 4, 6, 8}
var adpStep = [89]int{7, 8, 9, 10, 11, 12, 13, 14, 16, 17, 19, 21, 23, 25, 28, 31, 34, 37, 41, 45, 50, 55, 60, 66, 73, 80, 88, 97, 107, 118, 130, 143, 157, 173, 190, 209, 230, 253, 279, 307, 337, 371, 408, 449, 494, 544, 598, 658, 724, 796, 876, 963, 1060, 1166, 1282, 1411, 1552, 1707, 1878, 2066, 2272, 2499, 2749, 3024, 3327, 3660, 4026, 4428, 4871, 5358, 5894, 6484, 7132, 7845, 8630, 9493, 10442, 11487, 12635, 13899, 15289, 16818, 18500, 20350, 22385, 24623, 27086, 29794, 32767}

func decodeSong() {
	b := songAdp
	if len(b) < 12 || string(b[:4]) != "PGA1" {
		return
	}
	rate := float64(binary.LittleEndian.Uint32(b[4:]))
	if rate < 1000 || rate > 192000 {
		return // broken header
	}
	n := minI(int(binary.LittleEndian.Uint32(b[8:])), (len(b)-12)*2)
	src := make([]float32, n)
	pred, idx := 0, 0
	for k := 0; k < n; k++ {
		code := int(b[12+k/2]>>(4*(k&1))) & 15
		step := adpStep[idx]
		dq := step >> 3
		if code&4 != 0 {
			dq += step
		}
		if code&2 != 0 {
			dq += step >> 1
		}
		if code&1 != 0 {
			dq += step >> 2
		}
		if code&8 != 0 {
			pred -= dq
		} else {
			pred += dq
		}
		pred = clampi(pred, -32768, 32767)
		idx = clampi(idx+adpIdx[code], 0, 88)
		src[k] = float32(pred) / 32768 * 0.9
	}
	m := int(float64(n) * mixRateF / rate)
	out := make([]float32, m)
	ratio := rate / mixRateF
	for i := range out {
		p := float64(i) * ratio
		j := int(p)
		f := float32(p - float64(j))
		if j+1 < n {
			out[i] = src[j]*(1-f) + src[j+1]*f
		} else if j < n {
			out[i] = src[j]
		}
	}
	songMu.Lock()
	songData = out
	songMu.Unlock()
}

// ---------------- custom music: WAV files in a "musik" folder next to the exe ----------------
func loadCustomMusic() {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	dir := filepath.Join(filepath.Dir(exe), "musik")
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	var names []string
	for _, e := range entries {
		if strings.HasSuffix(strings.ToLower(e.Name()), ".wav") {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	for _, n := range names {
		if s := loadWav(filepath.Join(dir, n)); len(s) > 0 {
			customMusic = append(customMusic, s)
		}
	}
}

func loadWav(path string) []float32 {
	b, err := os.ReadFile(path)
	if err != nil || len(b) < 44 || string(b[0:4]) != "RIFF" || string(b[8:12]) != "WAVE" {
		return nil
	}
	var ch, bits, format int
	var rate int
	var data []byte
	p := 12
	for p+8 <= len(b) {
		id := string(b[p : p+4])
		sz := int(binary.LittleEndian.Uint32(b[p+4:]))
		body := b[p+8 : minI(len(b), p+8+sz)]
		switch id {
		case "fmt ":
			if len(body) >= 16 {
				format = int(binary.LittleEndian.Uint16(body[0:]))
				ch = int(binary.LittleEndian.Uint16(body[2:]))
				rate = int(binary.LittleEndian.Uint32(body[4:]))
				bits = int(binary.LittleEndian.Uint16(body[14:]))
			}
		case "data":
			data = body
		}
		p += 8 + sz + sz%2
	}
	if (format != 1 && format != 0xFFFE) || ch < 1 || rate <= 0 || data == nil || (bits != 8 && bits != 16 && bits != 24) {
		return nil
	}
	bps := bits / 8
	frames := len(data) / (bps * ch)
	mono := make([]float32, frames)
	for i := 0; i < frames; i++ {
		var sum float32
		for c := 0; c < ch; c++ {
			o := (i*ch + c) * bps
			switch bits {
			case 8:
				sum += (float32(data[o]) - 128) / 128
			case 16:
				sum += float32(int16(binary.LittleEndian.Uint16(data[o:]))) / 32768
			case 24:
				v := int32(data[o]) | int32(data[o+1])<<8 | int32(int8(data[o+2]))<<16
				sum += float32(v) / 8388608
			}
		}
		mono[i] = sum / float32(ch)
	}
	if rate == mixRate {
		return mono
	}
	n := int(float64(frames) * mixRate / float64(rate))
	out := make([]float32, n)
	for i := range out {
		src := float64(i) * float64(rate) / mixRate
		j := int(src)
		f := float32(src - float64(j))
		if j+1 < frames {
			out[i] = mono[j]*(1-f) + mono[j+1]*f
		} else if j < frames {
			out[i] = mono[j]
		}
	}
	return out
}

// ---------------- music selection ----------------
func (g *Game) updateMusic() {
	if !audioOn {
		return
	}
	id := MUS_TITLE
	st := g.st
	if (st == ST_SETTINGS && g.setRet != ST_TITLE) || (st == ST_BOOK && g.bookRet != ST_TITLE) {
		st = ST_PAUSE // menus opened from a run keep the run's music
	}
	switch st {
	case ST_PLAY, ST_PAUSE, ST_INV, ST_REWARD, ST_SWAP, ST_DOORS:
		if g.w == nil {
			break
		}
		if g.boss != nil && !g.boss.dead {
			id = MUS_BOSS
			if g.boss.ult {
				id = MUS_ULT
			}
		} else {
			id = MUS_MOSS + clampi(g.bi, 0, BI_VOID)
		}
	case ST_MERCHANT:
		id = MUS_SHOP
	case ST_BOOK:
		if g.bookRet != ST_TITLE && g.w != nil {
			return
		}
	}
	base := float32(g.set.Music) / 100 * 0.5
	if g.st == ST_PAUSE || g.st == ST_INV || g.st == ST_BOOK || g.st == ST_SETTINGS {
		base *= 0.5
	}
	musicVol = base
	sfxVol = float32(g.set.Sfx) / 100 * 0.75
	masterVol = float32(g.set.Master) / 100
	if id >= MUS_MOSS && id <= MUS_VOID {
		if len(customMusic) > 0 {
			setMusic(customMusic[(g.floor-1+len(customMusic))%len(customMusic)])
			return
		}
		if g.set.LevelSong {
			songOnce.Do(func() { go decodeSong() }) // decoded only when it is wanted
		}
		if sd := songReady(); g.set.LevelSong && len(sd) > 0 {
			setMusic(sd)
			musicVol = base * 0.85
			return
		}
	}
	setMusic(music(id))
}
