package main

import "math"

// Retro palette (taken from the reference art: dark grey, rust, orange, teal, mustard)
const (
	cBlack   = 0x0e0e0e
	cBG      = 0x232323
	cGrey1   = 0x3a3a3a
	cGrey2   = 0x6b6b6b
	cGrey3   = 0x9c9c9c
	cWhite   = 0xe8e8e8
	cRust    = 0x8c3b1e
	cOrange  = 0xe8672b
	cYellow  = 0xe8c43a
	cMustard = 0x8a7a2c
	cTeal    = 0x47a7c9
	cTealD   = 0x2a6a84
	cRed     = 0xb8322e
	cRedL    = 0xd8393a
	cGreen   = 0x5aa83c
	cPurple  = 0x8a4ab0
	cPink    = 0xd86aa8
)

var sprPal = map[byte]uint32{
	'K': cBlack, 'W': cWhite, 'w': cGrey3, 'g': cGrey2, 'Y': cYellow, 'O': cOrange, 'R': cRust,
	'r': cRedL, 'B': cTeal, 'b': cTealD, 'G': cGreen, 'P': cPurple, 'p': cPink, 'M': cMustard,
}

type Sprite []string

var (
	sprCoin   = Sprite{"..KKK..", ".KYYYK.", "KYWYYOK", "KYYYYOK", "KYYYOOK", ".KOOOK.", "..KKK.."}
	sprHeart  = Sprite{".KK.KK.", "KrrKrrK", "KrWrrrK", "KrrrrrK", ".KrrrK.", "..KrK..", "...K..."}
	sprHeartE = Sprite{".KK.KK.", "KggKggK", "KgggggK", "KgggggK", ".KgggK.", "..KgK..", "...K..."}
	sprSkull  = Sprite{".KKKKK.", "KWWWWWK", "KWKWKWK", "KWKWKWK", "KWWWWWK", ".KWKWK.", ".KKKKK."}
	sprGem    = Sprite{"..KKK..", ".KBWBK.", "KBBWBBK", "KbBBBbK", ".KbBbK.", "..KbK..", "...K..."}
	sprStar   = Sprite{"..Y..", ".YWY.", "YWWWY", ".YWY.", "..Y.."}
	sprSlime  = Sprite{"..KKKK..", ".KPPPPK.", "KPPPPPPK", "KPWKPWKK", "KPPPPPPK", "KPPPPPPK", ".KKKKKK."}
	sprLaunch = Sprite{"....K....", "...KYK...", "..KYWYK..", ".KYYWYYK.", "KOYYYYYOK", ".KOOYOOK.", "..KOOOK..", "...KOK...", "....K...."}
	sprArrow  = Sprite{"..KKK..", "..KYK..", "..KYK..", "KKKYKKK", ".KYYYK.", "..KYK..", "...K..."}
	sprBolt   = Sprite{"..KKK", ".KYK.", "KYYKK", "KKYYK", ".KYK.", "KYK..", "KK..."}
	sprRune   = Sprite{"KKKKKK", "KGGGGK", "KGWGGK", "KGGWGK", "KGGGGK", "KKKKKK"}
	sprChest  = Sprite{".KKKKKKK.", "KRRRRRRRK", "KMMMMMMMK", "KRRRYRRRK", "KRRRKRRRK", "KKKKKKKKK"}
)

// drawSprite draws with optional rotation (0..3 quarter turns clockwise)
func drawSprite(x, y int, s Sprite, sc int, rot int) {
	h := len(s)
	w := len(s[0])
	for yy := 0; yy < h; yy++ {
		for xx := 0; xx < w; xx++ {
			ch := s[yy][xx]
			if ch == '.' {
				continue
			}
			c := sprPal[ch]
			px, py := xx, yy
			switch rot & 3 {
			case 1:
				px, py = h-1-yy, xx
			case 2:
				px, py = w-1-xx, h-1-yy
			case 3:
				px, py = yy, w-1-xx
			}
			fillRect(x+px*sc, y+py*sc, sc, sc, c)
		}
	}
}

func spriteW(s Sprite, sc int) int { return len(s[0]) * sc }

// ballSprite: round ball with black outline, light spot and shadow side
func ballSprite(cx, cy, r float64, c uint32) {
	fillCircle(cx, cy, r+1, cBlack)
	fillCircle(cx, cy, r, scaleC(c, 0.62))
	fillCircle(cx-r*0.18, cy-r*0.18, r*0.78, c)
	s := math.Max(1, math.Floor(r/3))
	fillRect(int(cx-r*0.45), int(cy-r*0.5), int(s), int(s), cWhite)
}

// blocky 3D title letters (white bevelled blocks with dark extrusion)
func drawBlockText(cx, y int, s string, sc int, ext uint32) {
	w := textW(s, sc)
	x0 := cx - w/2
	depth := maxi(2, sc/2)
	pass := func(dy int, face bool) {
		x := x0
		for _, r := range s {
			g, ok := font[r]
			if !ok {
				g = font['?']
			}
			for gx := 0; gx < 5; gx++ {
				for gy := 0; gy < 7; gy++ {
					if g[gx]&(1<<gy) == 0 {
						continue
					}
					bx, by := x+gx*sc, y+gy*sc+dy
					if !face {
						fillRect(bx-1, by-1, sc+2, sc+2, cBlack)
						continue
					}
					fillRect(bx, by, sc, sc, 0xf2f2f2)
					bb := maxi(1, sc/4)
					fillRect(bx, by+sc-bb, sc, bb, 0xb4bec0)
					fillRect(bx+sc-1, by, 1, sc, 0xd2d8da)
					below := gy < 6 && g[gx]&(1<<(gy+1)) != 0
					if below {
						fillRect(bx, by+sc-bb, sc, bb, 0xe2e6e8)
					}
				}
			}
			x += glyphW(r) * sc
		}
	}
	for d := depth; d >= 1; d-- {
		x := x0
		for _, r := range s {
			g, ok := font[r]
			if !ok {
				g = font['?']
			}
			for gx := 0; gx < 5; gx++ {
				for gy := 0; gy < 7; gy++ {
					if g[gx]&(1<<gy) != 0 {
						fillRect(x+gx*sc, y+gy*sc+d, sc, sc, ext)
					}
				}
			}
			x += glyphW(r) * sc
		}
	}
	pass(depth+1, false)
	pass(0, false)
	for d := depth; d >= 1; d-- {
		x := x0
		for _, r := range s {
			g := font[r]
			for gx := 0; gx < 5; gx++ {
				for gy := 0; gy < 7; gy++ {
					if g[gx]&(1<<gy) != 0 {
						fillRect(x+gx*sc, y+gy*sc+d, sc, sc, ext)
					}
				}
			}
			x += glyphW(r) * sc
		}
	}
	pass(0, true)
}

// 8-bit window (NES dialog style): black panel, thick white frame, rounded corners
const nesWhite = 0xf8f8f8

var blinkT float64

func box(x, y, w, h int, accent uint32) {
	bc := uint32(nesWhite)
	if accent != 0 {
		bc = accent
	}
	fillRect(x-1, y-1, w+2, h+2, cBlack)
	fillRect(x, y, w, h, 0x000000)
	rectLine(x+1, y+1, w-2, h-2, bc)
	rectLine(x+2, y+2, w-4, h-4, bc)
	for _, c := range [][2]int{{x + 1, y + 1}, {x + w - 2, y + 1}, {x + 1, y + h - 2}, {x + w - 2, y + h - 2}} {
		pset(c[0], c[1], cBlack)
	}
	pset(x+3, y+3, bc)
	pset(x+w-4, y+3, bc)
	pset(x+3, y+h-4, bc)
	pset(x+w-4, y+h-4, bc)
}

// titled window: title sits in the top frame
func boxT(x, y, w, h int, title string, col uint32) {
	box(x, y, w, h, 0)
	if title != "" {
		tw := textW(title, 1)
		fillRect(x+8, y, tw+6, 3, cBlack)
		drawText(x+11, y-2, title, col, 1)
	}
}

// 8-bit cursor arrow, blinks
func cursor(x, y int, c uint32) {
	if int(blinkT*3)%2 == 0 {
		drawSprite(x, y, Sprite{"W...", "WW..", "WWW.", "WW..", "W..."}, 1, 0)
	}
}

// segmented bar: black, white frame, chunky blocks
func segBar(x, y, w, h int, frac float64, c, bg uint32) {
	fillRect(x-2, y-2, w+4, h+4, cBlack)
	rectLine(x-1, y-1, w+2, h+2, nesWhite)
	fillRect(x, y, w, h, 0x000000)
	seg := 4
	n := w / seg
	f := int(math.Ceil(clampf(frac, 0, 1) * float64(n)))
	for k := 0; k < n && k < f; k++ {
		fillRect(x+k*seg, y, seg-1, h, c)
		if h > 2 {
			fillRect(x+k*seg, y, seg-1, 1, shade(c, 50))
		}
	}
}
