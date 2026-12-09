package main

import "math"

// Item graphics: every ball gets a texture from its type (pattern), its main
// trait (colour + overlay motif); every artifact an icon from its name.

// drawBallTex draws ball v at (cx, cy) with radius r (screen pixels)
// drawBallTexOld: the pre-1.22 look (kept for reference, unused)
func drawBallTexOld(cx, cy, r float64, v *BallVar, t float64) {
	if v == nil {
		ballSprite(cx, cy, r, cWhite)
		return
	}
	l := v.look
	c1, c2, c3 := l.c1, l.c2, l.c3
	if v.base == B_PRISM {
		c1 = ballColor(B_PRISM, t)
	}
	fillCircle(cx, cy, r+1, cBlack)
	fillCircle(cx, cy, r, scaleC(c1, 0.62))
	fillCircle(cx-r*0.18, cy-r*0.18, r*0.78, c1)
	if r < 3.2 {
		// tiny: just a coloured dot with an accent spot
		fillRect(int(cx), int(cy), 1, 1, c2)
		return
	}
	px := func(x, y float64, c uint32) {
		s := math.Max(1, r/5)
		fillRect(int(cx+x*r-s/2), int(cy+y*r-s/2), int(s+0.5), int(s+0.5), c)
	}
	// ---- base pattern (ball type) ----
	switch l.pat {
	case B_DIR: // chevrons
		for k := -1; k <= 1; k += 2 {
			for i := -3; i <= 3; i++ {
				f := float64(i) / 6
				px(f*0.9+float64(k)*0.25, math.Abs(f)*0.7-0.2, c2)
			}
		}
	case B_LIGHT: // zigzag bolt
		pts := [][2]float64{{-0.1, -0.7}, {0.2, -0.2}, {-0.15, 0}, {0.15, 0.5}}
		for i := 0; i+1 < len(pts); i++ {
			for s := 0.0; s <= 1; s += 0.2 {
				px(pts[i][0]+(pts[i+1][0]-pts[i][0])*s, pts[i][1]+(pts[i+1][1]-pts[i][1])*s, c3)
			}
		}
	case B_POISON: // bubbles
		for _, b := range [][3]float64{{-0.35, 0.2, 0.22}, {0.25, -0.25, 0.17}, {0.25, 0.35, 0.13}} {
			fillCircle(cx+b[0]*r, cy+b[1]*r, b[2]*r, c2)
			fillRect(int(cx+(b[0]-b[2]*0.3)*r), int(cy+(b[1]-b[2]*0.3)*r), 1, 1, c3)
		}
	case B_BOMB: // dark shell, fuse with spark
		fillCircle(cx, cy+r*0.1, r*0.7, mix(c1, cBlack, 0.55))
		fillRect(int(cx+r*0.25), int(cy-r*1.05), maxi(1, int(r/4)), int(r*0.45), 0x8a6a3a)
		if int(t*10)%2 == 0 {
			fillRect(int(cx+r*0.2), int(cy-r*1.25), maxi(2, int(r/3)), maxi(2, int(r/3)), cYellow)
		}
	case B_DRILL: // spiral groove
		for a := 0.0; a < 9; a += 0.45 {
			rr := 0.12 + a/12
			px(math.Cos(a+t*4)*rr, math.Sin(a+t*4)*rr, c2)
		}
	case B_SPLIT: // two halves
		for y := -r; y <= r; y++ {
			hw := math.Sqrt(math.Max(0, r*r-y*y)) * 0.8
			fillRect(int(cx), int(cy+y), int(hw), 1, c2)
		}
		fillRect(int(cx), int(cy-r), 1, int(2*r), cBlack)
	case B_FROST: // crystal star
		for k := 0; k < 3; k++ {
			a := float64(k) * math.Pi / 3
			for s := -0.7; s <= 0.7; s += 0.17 {
				px(math.Cos(a)*s, math.Sin(a)*s, c3)
			}
		}
	case B_FIRE: // flame tongue
		for y := -0.7; y <= 0.6; y += 0.12 {
			w := (0.6 - math.Abs(y+0.05)) * 0.6 * (1 + 0.15*math.Sin(t*12+y*8))
			for x := -w; x <= w; x += 0.15 {
				c := c2
				if math.Abs(x) < w*0.45 && y > -0.2 {
					c = cYellow
				}
				px(x, y, c)
			}
		}
	case B_GHOST: // hollow ring and eyes
		fillCircle(cx, cy, r*0.6, mix(c1, cWhite, 0.4))
		fillCircle(cx, cy, r*0.35, scaleC(c1, 0.75))
		px(-0.25, -0.1, cBlack)
		px(0.25, -0.1, cBlack)
	case B_VOID: // black hole with stars
		fillCircle(cx, cy, r*0.75, 0x080010)
		for k := 0; k < 4; k++ {
			a := t*2 + float64(k)*1.57
			px(math.Cos(a)*0.5, math.Sin(a)*0.5, c3)
		}
	case B_PRISM: // facets
		for k := 0; k < 4; k++ {
			a := float64(k)*math.Pi/2 + t
			fillCircle(cx+math.Cos(a)*r*0.4, cy+math.Sin(a)*r*0.4, r*0.25, ballColor(B_PRISM, t+float64(k)*0.4))
		}
	default:
		if nt := newTypeOf[l.pat]; nt != nil {
			drawMotif(nt.motif, cx, cy, r, c1, c2, c3, t, px)
		}
	case B_PARIA: // dark core with a red eye and cracks
		fillCircle(cx, cy, r*0.8, 0x2a0610)
		fillCircle(cx, cy, r*0.32, cRedL)
		fillCircle(cx, cy, r*0.14, cBlack)
		for _, a := range []float64{0.6, 2.4, 4.1} {
			for s := 0.45; s < 0.95; s += 0.15 {
				px(math.Cos(a+s*0.4)*s, math.Sin(a+s*0.4)*s, 0xff4060)
			}
		}
	}
	// ---- overlay motif (main trait) ----
	switch l.mark {
	case T_SCHARF, T_PRAEZISE: // spikes / crosshair
		for k := 0; k < 8; k++ {
			a := float64(k) * math.Pi / 4
			fillRect(int(cx+math.Cos(a)*(r+1))-1, int(cy+math.Sin(a)*(r+1))-1, 2, 2, c3)
		}
	case T_ZAEH, T_GROSS, T_SCHWER: // thick armoured band
		for x := -r; x <= r; x++ {
			if math.Abs(x) < r*0.9 {
				fillRect(int(cx+x), int(cy+r*0.15), 1, maxi(1, int(r/4)), mix(c2, cBlack, 0.3))
			}
		}
	case T_GIERIG, T_BILLIG, T_LEUCHTEND: // sparkle
		if int(t*3+r)%3 != 0 {
			px(0.35, -0.4, cWhite)
			px(0.5, -0.4, cWhite)
			px(0.42, -0.55, cWhite)
			px(0.42, -0.25, cWhite)
		}
	case T_EWIG, T_SUCHEND: // orbiting dot
		a := t * 3
		fillRect(int(cx+math.Cos(a)*(r+2)), int(cy+math.Sin(a)*(r+2)*0.6), 2, 2, c3)
	case T_KOSMISCH: // stars
		for _, p := range [][2]float64{{-0.4, -0.3}, {0.3, 0.1}, {-0.1, 0.45}, {0.45, -0.45}} {
			px(p[0], p[1], cWhite)
		}
	case T_VAMPIR, T_BLUTIG: // drip
		fillRect(int(cx-r*0.1), int(cy+r*0.55), maxi(1, int(r/4)), int(r*0.55), 0xb01020)
	case T_BRUECHIG, T_INSTABIL: // cracks
		for s := -0.6; s <= 0.6; s += 0.15 {
			px(s, math.Sin(s*9)*0.15, cBlack)
		}
	case T_STUMPF, T_WERTLOS, T_TEUER: // rust spots
		px(-0.3, 0.3, 0x6a3a1a)
		px(0.35, 0.15, 0x6a3a1a)
		px(0.05, -0.45, 0x6a3a1a)
	case T_VERDERBT, T_GIFTIG: // ooze spots
		px(-0.4, -0.2, 0x5a1a5a)
		px(0.3, 0.4, 0x5a1a5a)
	case T_FLINK, T_FLUECHTIG, T_TRAEGE: // speed lines on the left
		for k := -1; k <= 1; k++ {
			fillRect(int(cx-r*0.85), int(cy+float64(k)*r*0.35), int(r*0.5), 1, mix(c3, cBlack, 0.3))
		}
	case T_GELADEN, T_EXPLOSIV: // little sparks
		if int(t*8)%2 == 0 {
			px(-0.8, -0.6, cYellow)
			px(0.8, 0.5, cYellow)
		}
	case T_SPALTEND: // second small ball
		fillCircle(cx+r*0.9, cy+r*0.7, r*0.3+1, cBlack)
		fillCircle(cx+r*0.9, cy+r*0.7, r*0.3, c1)
	case T_LAEUTERND, T_RIESENTOETER: // halo
		for a := 0.0; a < 6.28; a += 0.5 {
			fillRect(int(cx+math.Cos(a)*r*0.7), int(cy-r*1.15+math.Sin(a)*r*0.2), 1, 1, cYellow)
		}
	}
	// glossy highlight
	fillRect(int(cx-r*0.45), int(cy-r*0.5), maxi(1, int(r/3)), maxi(1, int(r/3)), cWhite)
}

// ---------------- artifact icons (10 x 10) ----------------
// K outline, 1 main colour, 2 shade, 3 light, G accent (rarity), W white
var artIcons = [NICON][]string{
	IC_RING:      {"...KKKK...", "..KGGGGK..", "...KGGK...", "..K1111K..", ".K1KKKK1K.", "K1K....K1K", "K1K....K2K", ".K2KKKK2K.", "..K2222K..", "...KKKK..."},
	IC_AMULET:    {"K........K", ".K......K.", "..K....K..", "...K..K...", "...K11K...", "..K1GG1K..", ".K1GWGG1K.", ".K1GGGG1K.", "..K1GG1K..", "...KKKK..."},
	IC_CROWN:     {"K...K...K.", "KK.KGK.KK.", "K1KK1KK1K.", "K11K1K11K.", "K11111111K", "K1G11G11GK", "K11111111K", "K22222222K", "KKKKKKKKKK", ".........."},
	IC_SKULL:     {"..KKKKKK..", ".K111111K.", "K11111111K", "K1KK11KK1K", "K1KK11KK1K", "K11111111K", ".K11KK11K.", "..K1KK1K..", "..K1K1K1..", "..KKKKKK.."},
	IC_CHALICE:   {"KKKKKKKKK.", "K1GGGGG1K.", "K1111111K.", ".K11111K..", "..K111K...", "...K1K....", "...K1K....", "..K111K...", ".K22222K..", ".KKKKKKK.."},
	IC_DAGGER:    {"........KK", ".......K3K", "......K3K.", ".....K3K..", "....K3K...", ".KK.K3K...", ".KGK1K....", "..K1GK....", ".K2KKGK...", "KKK..KK..."},
	IC_MIRROR:    {"..KKKKKK..", ".K111111K.", "K1333331K.", "K13WW331K.", "K1333331K.", ".K111111K.", "..KKG1KK..", "....K1K...", "....K2K...", "....KKK..."},
	IC_TOOTH:     {".KKKKKKK..", "K3333331K.", "K3W33331K.", "K3333311K.", ".K33331K..", ".K3311K...", ".K311K....", "..K11K....", "..K1K.....", "...KK....."},
	IC_RUNESTONE: {"..KKKKKK..", ".K222222K.", "K22GGG222K", "K22G2G222K", "K222G2222K", "K22G2G222K", "K22GGG222K", "K22222222K", ".K222222K.", "..KKKKKK.."},
	IC_FEATHER:   {"......KKK.", ".....K331K", "....K3311K", "...K3311K.", "..K3311K..", ".K3111K...", ".K311K....", "K2GKK.....", "KGK.......", "KK........"},
	IC_COIN:      {"..KKKKKK..", ".K111111K.", "K11333311K", "K13G11311K", "K13GG1311K", "K13G11311K", "K11333311K", "K21111112K", ".K222222K.", "..KKKKKK.."},
	IC_LANTERN:   {"....KK....", "...K..K...", "..KKKKKK..", "..K1111K..", ".K1GWGG1K.", ".K1GGWG1K.", ".K1GGGG1K.", "..K1111K..", "..KKKKKK..", ".........."},
	IC_CHAIN:     {".KKK......", "K1.1K.....", "K1.1KKK...", ".KKK1.1K..", "...K1.1KKK", "...KKKK1.1", "......K1.1", "......KKKK", "......KG..", ".......K.."},
	IC_MASK:      {".KKKKKKKK.", "K11111111K", "K1KK11KK1K", "K1KK11KK1K", "K11111111K", "K11G11G11K", ".K111111K.", ".K11KK11K.", "..K1111K..", "...KKKK..."},
	IC_HOURGLASS: {"KKKKKKKKKK", ".K333333K.", "..KGGGGK..", "...KGGK...", "....KK....", "...K33K...", "..K3GG3K..", ".KGGGGGGK.", "KKKKKKKKKK", ".........."},
	IC_EYE:       {"..........", "...KKKK...", ".KK1111KK.", "K11WGGW11K", "K1WGKKGW1K", "K1WGKKGW1K", "K11WGGW11K", ".KK1111KK.", "...KKKK...", ".........."},
	IC_HEART:     {".KK...KK..", "K11K.K11K.", "K131K1111K", "K13111111K", "K11111111K", ".K111111K.", "..K1111K..", "...K11K...", "....KK....", ".........."},
	IC_BOOK:      {".KKKKKKKK.", "K111111W1K", "K1GGGG1W1K", "K1G11G1W1K", "K1GGGG1W1K", "K111111W1K", "K111111W1K", "K222222W2K", ".KKKKKKKK.", ".........."},
	IC_HORN:      {"..........", "KK........", "K3K.......", "K31K......", ".K31KK..KK", ".K311KKK1K", "..K311111K", "...K2111GK", "....KK2GGK", "......KKKK"},
	IC_SCEPTER:   {"...KKKK...", "..KGWGGK..", "..KGGGGK..", "...KKKK...", "....K1K...", "....K1K...", "....K1K...", "....K2K...", "....K2K...", "....KKK..."},
	IC_POTION:    {"....KK....", "...K33K...", "...KMMK...", "..K1111K..", ".K131111K.", "K11111111K", "K1G1111G1K", "K11111111K", ".K222222K.", "..KKKKKK.."},
	IC_MUSHROOM:  {"..KKKKKK..", ".K11W111K.", "K1W111W11K", "K11111111K", "KKKKKKKKKK", "...KWWK...", "...KW3K...", "...KW3K...", "..KKKKKK..", ".........."},
	IC_KEY:       {".KKK......", "K1G1K.....", "K1.1K.....", "K111K.....", ".KK1KKKKKK", "...K111111", "...KKKK1K1", "......K1KK", "......KK..", ".........."},
	IC_CRYSTAL:   {"....KK....", "...K33K...", "..K3W31K..", "..K3311K..", ".K331111K.", ".K311111K.", ".K311112K.", "..K1112K..", "...K12K...", "....KK...."},
}

// drawArtIcon draws an artifact icon centred at (cx, cy); s = pixel size of one icon cell
// artT: animation clock for artifact icons (set every frame)
var artT float64

func drawArtIcon(cx, cy, s int, a *Artifact) {
	if a == nil {
		return
	}
	c1 := a.c1
	pal := map[byte]uint32{'K': cBlack, '1': c1, '2': shade(c1, -50), '3': mix(c1, cWhite, 0.45), 'G': a.c2, 'W': cWhite, 'M': 0x8a5a2e}
	t := artT + float64(a.id%17)*0.37 // every artifact moves a little out of step
	// big icons are smoothed with Scale2x / Scale3x: round edges and clean
	// diagonals instead of chunky blocks, drawn with one screen pixel per cell
	k := 1
	if s >= 3 {
		k = 3
	} else if s == 2 {
		k = 2
	}
	ic := artIconScaled(a.icon%NICON, k)
	n := len(ic)
	ps := 1
	if k == 1 {
		ps = s
	}
	size := n * ps
	x0, y0 := cx-size/2, cy-size/2
	if s >= 2 {
		y0 += int(math.Round(math.Sin(t*2.2) * 0.8)) // floats gently
	}
	if a.rarity >= RAR_EPIC && s >= 2 {
		blendCircle(float64(cx), float64(cy), float64(size)*0.55+math.Sin(t*3), rarInfo[a.rarity].col, 0.18)
	}
	at := func(x, y int) byte {
		if y < 0 || y >= n || x < 0 || x >= len(ic[y]) {
			return '.'
		}
		return ic[y][x]
	}
	fill := func(ch byte) bool { return ch != '.' && ch != 'K' }
	// soft drop shadow
	if s >= 2 {
		for y := 0; y < n; y++ {
			for x := 0; x < len(ic[y]); x++ {
				if ic[y][x] != '.' && at(x-1, y-1) == '.' {
					blendRect(x0+(x+1)*ps, y0+(y+1)*ps, ps, ps, cBlack, 0.4)
				}
			}
		}
	}
	sweep := (math.Mod(t*0.7, 2.2)*1.6 - 0.2) * float64(n)
	for y := 0; y < n; y++ {
		for x := 0; x < len(ic[y]); x++ {
			ch := ic[y][x]
			if ch == '.' {
				continue
			}
			c := pal[ch]
			if ch == 'K' {
				// the outline takes a dark tint of the item, softer than pure black
				c = mix(cBlack, c1, 0.18)
			} else {
				// light from the top left: bright rim, dark rim, gentle gradient
				switch {
				case !fill(at(x-1, y)) || !fill(at(x, y-1)):
					c = mix(c, cWhite, 0.3)
				case !fill(at(x+1, y)) || !fill(at(x, y+1)):
					c = mix(c, cBlack, 0.3)
				}
				c = mix(c, cBlack, math.Max(0, float64(x+y)/float64(2*n)-0.45)*0.5)
				if d := math.Abs(float64(x+y) - sweep); d < float64(k) && s >= 2 {
					c = mix(c, cWhite, 0.5*(1-d/float64(k)))
				}
			}
			fillRect(x0+x*ps, y0+y*ps, ps, ps, c)
		}
	}
	if a.rarity >= RAR_LEGEND && s >= 2 && int(t*10)%10 < 4 {
		q := int(t * 2.5)
		sx, sy := x0+((q*7)%n)*ps, y0+((q*3)%n)*ps
		fillRect(sx, sy-1, 1, 3, cWhite)
		fillRect(sx-1, sy, 3, 1, cWhite)
	}
	if a.pur > 0 { // purified by the Paria ball: little red eye mark
		fillRect(x0+size-3, y0, 3, 3, cRedL)
	}
}

var artScaled = map[int][]string{}

// artIconScaled: icon smoothed with Scale2x (k=2) or Scale3x (k=3)
func artIconScaled(icon, k int) []string {
	if k == 1 {
		return artIcons[icon]
	}
	if r, ok := artScaled[icon*4+k]; ok {
		return r
	}
	src := artIcons[icon]
	at := func(x, y int) byte {
		if y < 0 || y >= len(src) || x < 0 || x >= len(src[y]) || x >= 10 {
			return '.'
		}
		return src[y][x]
	}
	out := make([][]byte, 10*k)
	for i := range out {
		out[i] = make([]byte, 10*k)
	}
	for y := 0; y < 10; y++ {
		for x := 0; x < 10; x++ {
			A, B, C := at(x-1, y-1), at(x, y-1), at(x+1, y-1)
			D, E, F := at(x-1, y), at(x, y), at(x+1, y)
			G, H, I := at(x-1, y+1), at(x, y+1), at(x+1, y+1)
			var e []byte
			if k == 2 {
				e = []byte{E, E, E, E}
				if B != H && D != F {
					if D == B {
						e[0] = D
					}
					if B == F {
						e[1] = F
					}
					if D == H {
						e[2] = D
					}
					if H == F {
						e[3] = F
					}
				}
			} else {
				e = []byte{E, E, E, E, E, E, E, E, E}
				if B != H && D != F {
					if D == B {
						e[0] = D
					}
					if (D == B && E != C) || (B == F && E != A) {
						e[1] = B
					}
					if B == F {
						e[2] = F
					}
					if (D == B && E != G) || (D == H && E != A) {
						e[3] = D
					}
					if (B == F && E != I) || (H == F && E != C) {
						e[5] = F
					}
					if D == H {
						e[6] = D
					}
					if (D == H && E != I) || (H == F && E != G) {
						e[7] = H
					}
					if H == F {
						e[8] = F
					}
				}
			}
			for j, ch := range e {
				out[y*k+j/k][x*k+j%k] = ch
			}
		}
	}
	r := make([]string, len(out))
	for i := range out {
		r[i] = string(out[i])
	}
	artScaled[icon*4+k] = r
	return r
}

// drawMotif: base pattern of the hand-made ball types (one per type)
func drawMotif(m int, cx, cy, r float64, c1, c2, c3 uint32, t float64, px func(x, y float64, c uint32)) {
	line := func(x0, y0, x1, y1 float64, c uint32) {
		for s := 0.0; s <= 1; s += 0.12 {
			px(x0+(x1-x0)*s, y0+(y1-y0)*s, c)
		}
	}
	ring := func(rr float64, c uint32, step float64) {
		for a := 0.0; a < 6.283; a += step {
			px(math.Cos(a)*rr, math.Sin(a)*rr, c)
		}
	}
	switch m {
	case 0: // boomerang
		line(-0.5, 0.4, 0, -0.3, c3)
		line(0, -0.3, 0.5, 0.4, c3)
	case 1: // zigzag
		line(-0.6, 0.2, -0.2, -0.3, c3)
		line(-0.2, -0.3, 0.2, 0.3, c3)
		line(0.2, 0.3, 0.6, -0.2, c3)
	case 2: // spiral
		for a := 0.0; a < 10; a += 0.5 {
			px(math.Cos(a+t*3)*a/15, math.Sin(a+t*3)*a/15, c3)
		}
	case 3: // spring bands
		for y := -0.5; y <= 0.5; y += 0.33 {
			line(-0.5, y, 0.5, y+0.12, c2)
		}
	case 4: // wave
		for x := -0.7; x <= 0.7; x += 0.12 {
			px(x, math.Sin(x*7+t*6)*0.25, c3)
		}
	case 5: // rocket nose
		line(-0.5, 0.5, 0.5, -0.5, c3)
		px(0.35, -0.5, cWhite)
		px(-0.5, 0.35, cYellow)
	case 6: // heavy dots
		fillCircle(cx-r*0.25, cy+r*0.2, r*0.22, c2)
		fillCircle(cx+r*0.3, cy-r*0.15, r*0.18, c2)
	case 7: // dashed ring
		ring(0.55, c3, 0.9)
	case 8: // pendulum bar
		line(0, -0.6, math.Sin(t*5)*0.4, 0.4, c3)
	case 9: // orbit
		ring(0.55, c2, 0.5)
		px(math.Cos(t*4)*0.55, math.Sin(t*4)*0.55, cWhite)
	case 10: // horseshoe
		for a := 0.0; a <= math.Pi; a += 0.3 {
			px(math.Cos(a)*0.45, -math.Sin(a)*0.45+0.1, c3)
		}
		px(-0.45, 0.35, cWhite)
		px(0.45, 0.35, cWhite)
	case 11: // concentric rings
		ring(0.3, c3, 0.6)
		ring(0.62, c2, 0.4)
	case 12: // comet tail
		for k := 0.0; k < 0.8; k += 0.12 {
			px(-k, k*0.6, mix(c3, c1, k))
		}
	case 13: // pulse rings
		ring(0.2+math.Mod(t, 0.5), c3, 0.5)
	case 14: // shards
		line(-0.4, -0.2, -0.1, 0.4, c3)
		line(0.1, -0.5, 0.4, 0.1, c3)
	case 15: // drips
		for _, x := range []float64{-0.35, 0, 0.35} {
			line(x, -0.2, x, 0.3+0.15*math.Sin(t*4+x*9), c3)
		}
	case 16: // diamond
		line(0, -0.55, 0.4, 0, c3)
		line(0.4, 0, 0, 0.55, c3)
		line(0, 0.55, -0.4, 0, c3)
		line(-0.4, 0, 0, -0.55, c3)
	case 17: // hammer
		line(-0.5, -0.35, 0.5, -0.35, c3)
		line(0, -0.35, 0, 0.55, c2)
	case 18: // lance
		line(-0.7, 0.3, 0.7, -0.3, c3)
	case 19: // cross
		line(-0.6, 0, 0.6, 0, c3)
		line(0, -0.6, 0, 0.6, c3)
	case 20: // echo arcs
		for k := 1; k <= 3; k++ {
			for a := -0.8; a <= 0.8; a += 0.3 {
				px(math.Cos(a)*float64(k)*0.22, math.Sin(a)*float64(k)*0.22, c3)
			}
		}
	case 21: // cracks
		line(-0.6, -0.2, 0, 0.1, cBlack)
		line(0, 0.1, 0.5, -0.3, cBlack)
		line(0, 0.1, 0.2, 0.6, cBlack)
	case 22: // roots
		line(0, -0.6, 0, 0.2, c2)
		line(0, 0.2, -0.4, 0.55, c2)
		line(0, 0.2, 0.4, 0.55, c2)
	case 23: // spores
		for _, p := range [][2]float64{{-0.4, -0.2}, {0.3, -0.4}, {0.1, 0.3}, {-0.25, 0.45}, {0.45, 0.2}} {
			px(p[0], p[1], c3)
		}
	case 24: // bubble shine
		ring(0.6, c3, 0.5)
		px(-0.3, -0.35, cWhite)
		px(-0.4, -0.2, cWhite)
	case 25: // mouth
		o := 0.4 + 0.3*math.Abs(math.Sin(t*8))
		for a := o; a < 6.283-o; a += 0.4 {
			px(math.Cos(a)*0.55, math.Sin(a)*0.55, cBlack)
		}
		px(0.1, -0.35, cBlack)
	case 26: // twin copies
		fillCircle(cx-r*0.3, cy, r*0.25, c3)
		fillCircle(cx+r*0.3, cy, r*0.25, c2)
	case 27: // mirror stripes
		line(-0.5, 0.5, 0.5, -0.5, cWhite)
		line(-0.2, 0.6, 0.6, -0.2, c3)
	case 28: // lens
		fillCircle(cx, cy, r*0.35, cBlack)
		fillCircle(cx, cy, r*0.18, c3)
	case 29: // gear teeth
		for k := 0; k < 8; k++ {
			a := float64(k)*math.Pi/4 + t*6
			px(math.Cos(a)*0.65, math.Sin(a)*0.65, cWhite)
		}
		ring(0.3, c2, 0.6)
	case 30: // firework rays
		for k := 0; k < 6; k++ {
			a := float64(k) * math.Pi / 3
			px(math.Cos(a)*0.5, math.Sin(a)*0.5, []uint32{cRedL, cYellow, cGreen, cTeal, cPink, cWhite}[k])
		}
	case 31: // hail dots
		for k := 0; k < 4; k++ {
			px(-0.45+float64(k)*0.3, math.Mod(t*2+float64(k)*0.3, 1)-0.5, c3)
		}
	case 32: // crater
		fillCircle(cx+r*0.15, cy+r*0.15, r*0.35, c2)
		ring(0.35, c3, 0.7)
	case 33: // dice dots
		for _, p := range [][2]float64{{-0.35, -0.35}, {0.35, -0.35}, {0, 0}, {-0.35, 0.35}, {0.35, 0.35}} {
			px(p[0], p[1], cBlack)
		}
	case 34: // clock
		ring(0.55, c2, 0.5)
		line(0, 0, 0, -0.45, cBlack)
		line(0, 0, math.Cos(t)*0.35, math.Sin(t)*0.35, cBlack)
	case 35: // web
		for k := 0; k < 4; k++ {
			a := float64(k) * math.Pi / 4
			line(-math.Cos(a)*0.6, -math.Sin(a)*0.6, math.Cos(a)*0.6, math.Sin(a)*0.6, c3)
		}
	case 36: // anchor
		line(0, -0.5, 0, 0.45, c3)
		line(-0.3, -0.3, 0.3, -0.3, c3)
		for a := 0.3; a <= 2.8; a += 0.4 {
			px(math.Cos(a)*0.4, math.Sin(a)*0.25+0.2, c3)
		}
	case 37: // turret barrel
		fillCircle(cx, cy, r*0.35, c2)
		line(0, 0, 0.7, -0.2, cBlack)
	case 38: // mine X
		line(-0.45, -0.45, 0.45, 0.45, cBlack)
		line(-0.45, 0.45, 0.45, -0.45, cBlack)
		px(0, 0, cRedL)
	case 39: // planet band
		for x := -0.8; x <= 0.8; x += 0.12 {
			px(x, x*0.3, c3)
		}
	case 40: // plasma arcs
		for k := 0; k < 3; k++ {
			a := t*5 + float64(k)*2.1
			line(0, 0, math.Cos(a)*0.6, math.Sin(a)*0.6, c3)
		}
	case 41: // two halves
		for y := -r; y <= r; y++ {
			hw := math.Sqrt(math.Max(0, r*r-y*y)) * 0.8
			fillRect(int(cx-hw), int(cy+y), int(hw), 1, c2)
		}
	case 42: // shot pellets
		for _, p := range [][2]float64{{-0.3, -0.3}, {0.3, -0.3}, {0, 0.3}} {
			fillCircle(cx+p[0]*r, cy+p[1]*r, r*0.15, c3)
		}
	case 43: // down arrow
		line(0, -0.55, 0, 0.5, c3)
		line(-0.35, 0.15, 0, 0.5, c3)
		line(0.35, 0.15, 0, 0.5, c3)
	case 44: // coin
		fillCircle(cx, cy, r*0.45, cYellow)
		line(0, -0.3, 0, 0.3, 0x8a6a1a)
	case 45: // bee stripes
		for _, y := range []float64{-0.3, 0.05, 0.4} {
			line(-0.55, y, 0.55, y, cBlack)
		}
	case 47: // fuse
		line(0, 0.1, 0.35, -0.45, c3)
		if int(t*6)%2 == 0 {
			px(0.4, -0.5, cYellow)
		}
	case 48: // wings
		line(-0.6, -0.1, 0, 0.2, c3)
		line(0.6, -0.1, 0, 0.2, c3)
		line(-0.4, -0.35, 0, 0.2, c2)
		line(0.4, -0.35, 0, 0.2, c2)
	case 49: // cloud + bolt
		line(-0.5, -0.2, 0.5, -0.2, c2)
		line(0.1, -0.2, -0.15, 0.15, cYellow)
		line(-0.15, 0.15, 0.15, 0.15, cYellow)
		line(0.15, 0.15, -0.1, 0.55, cYellow)
	case 50: // snow rings
		ring(0.3, c3, 0.5)
		ring(0.55, c2, 0.4)
	case 51: // coil
		for y := -0.5; y <= 0.5; y += 0.25 {
			line(-0.35, y, 0.35, y+0.1, c3)
		}
	case 52: // ice crystal
		for k := 0; k < 3; k++ {
			a := float64(k) * math.Pi / 3
			line(-math.Cos(a)*0.55, -math.Sin(a)*0.55, math.Cos(a)*0.55, math.Sin(a)*0.55, c3)
		}
	case 53: // sparkle
		line(-0.5, 0, 0.5, 0, c3)
		line(0, -0.5, 0, 0.5, c3)
		px(0.3, 0.3, cWhite)
		px(-0.3, -0.3, cWhite)
	case 54: // drips
		for _, x := range []float64{-0.35, 0, 0.35} {
			line(x, -0.3, x, 0.2+math.Sin(t*4+x*5)*0.15, cYellow)
		}
	case 55: // waves
		for y := -0.3; y <= 0.4; y += 0.35 {
			for x := -0.6; x <= 0.6; x += 0.1 {
				px(x, y+math.Sin(x*8+t*5)*0.08, c3)
			}
		}
	case 46: // beacon
		for k := 0; k < 4; k++ {
			a := float64(k)*math.Pi/2 + t*2
			line(math.Cos(a)*0.2, math.Sin(a)*0.2, math.Cos(a)*0.65, math.Sin(a)*0.65, cWhite)
		}
	}
}
