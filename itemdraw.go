package main

import "math"

// Item graphics: every ball gets a texture from its type (pattern), its main
// trait (colour + overlay motif); every artifact an icon from its name.

// drawBallTex draws ball v at (cx, cy) with radius r (screen pixels)
func drawBallTex(cx, cy, r float64, v *BallVar, t float64) {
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
	IC_FEATHER:   {"........KK", ".......K3K", "......K31K", ".....K31K.", "....K31K..", "...K31K...", "..K31K....", ".K21K.....", ".KGK......", "K.K......."},
	IC_COIN:      {"..KKKKKK..", ".K111111K.", "K11333311K", "K13G11311K", "K13GG1311K", "K13G11311K", "K11333311K", "K21111112K", ".K222222K.", "..KKKKKK.."},
	IC_LANTERN:   {"....KK....", "...K..K...", "..KKKKKK..", "..K1111K..", ".K1GWGG1K.", ".K1GGWG1K.", ".K1GGGG1K.", "..K1111K..", "..KKKKKK..", ".........."},
	IC_CHAIN:     {".KKK......", "K1.1K.....", "K1.1KKK...", ".KKK1.1K..", "...K1.1KKK", "...KKKK1.1", "......K1.1", "......KKKK", "......KG..", ".......K.."},
	IC_MASK:      {".KKKKKKKK.", "K11111111K", "K1KK11KK1K", "K1KK11KK1K", "K11111111K", "K11G11G11K", ".K111111K.", ".K11KK11K.", "..K1111K..", "...KKKK..."},
	IC_HOURGLASS: {"KKKKKKKKKK", ".K333333K.", "..KGGGGK..", "...KGGK...", "....KK....", "...K33K...", "..K3GG3K..", ".KGGGGGGK.", "KKKKKKKKKK", ".........."},
	IC_EYE:       {"..........", "...KKKK...", ".KK1111KK.", "K11WGGW11K", "K1WGKKGW1K", "K1WGKKGW1K", "K11WGGW11K", ".KK1111KK.", "...KKKK...", ".........."},
	IC_HEART:     {".KK...KK..", "K11K.K11K.", "K131K1111K", "K13111111K", "K11111111K", ".K111111K.", "..K1111K..", "...K11K...", "....KK....", ".........."},
	IC_BOOK:      {".KKKKKKKK.", "K111111W1K", "K1GGGG1W1K", "K1G11G1W1K", "K1GGGG1W1K", "K111111W1K", "K111111W1K", "K222222W2K", ".KKKKKKKK.", ".........."},
	IC_HORN:      {"........KK", ".......K3K", "......K31K", ".....K311K", "..KKK3111K", ".K33311G1K", "K311111GK.", "K2111KKK..", ".K22K.....", "..KK......"},
	IC_SCEPTER:   {"...KKKK...", "..KGWGGK..", "..KGGGGK..", "...KKKK...", "....K1K...", "....K1K...", "....K1K...", "....K2K...", "....K2K...", "....KKK..."},
	IC_POTION:    {"....KK....", "...K33K...", "...KMMK...", "..K1111K..", ".K131111K.", "K11111111K", "K1G1111G1K", "K11111111K", ".K222222K.", "..KKKKKK.."},
	IC_MUSHROOM:  {"..KKKKKK..", ".K11W111K.", "K1W111W11K", "K11111111K", "KKKKKKKKKK", "...KWWK...", "...KW3K...", "...KW3K...", "..KKKKKK..", ".........."},
	IC_KEY:       {".KKK......", "K1G1K.....", "K1.1K.....", "K111K.....", ".KK1KKKKKK", "...K111111", "...KKKK1K1", "......K1KK", "......KK..", ".........."},
	IC_CRYSTAL:   {"....KK....", "...K33K...", "..K3W31K..", "..K3311K..", ".K331111K.", ".K311111K.", ".K311112K.", "..K1112K..", "...K12K...", "....KK...."},
}

// drawArtIcon draws an artifact icon centred at (cx, cy); s = pixel size of one icon cell
func drawArtIcon(cx, cy, s int, a *Artifact) {
	if a == nil {
		return
	}
	ic := artIcons[a.icon%NICON]
	c1 := a.c1
	pal := map[byte]uint32{'K': cBlack, '1': c1, '2': shade(c1, -50), '3': mix(c1, cWhite, 0.45), 'G': a.c2, 'W': cWhite, 'M': 0x8a5a2e}
	x0, y0 := cx-5*s, cy-5*s
	for y, row := range ic {
		for x := 0; x < len(row) && x < 10; x++ {
			ch := row[x]
			if ch == '.' {
				continue
			}
			fillRect(x0+x*s, y0+y*s, s, s, pal[ch])
		}
	}
	if a.pur > 0 { // purified by the Paria ball: little red eye mark
		fillRect(x0+9*s-1, y0, 3, 3, cRedL)
	}
}
