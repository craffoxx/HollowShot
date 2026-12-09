package main

import "math"

// Ball look v1.22: every ball is drawn from its name. The ball type (the
// back half of the name) gives the core motif, the main trait (the front
// half) an animated decoration, the second trait a small orbiting spark and
// rare balls a glow. All motifs move a little.

// how fast the core motif turns, per type (default: a slow wobble)
var coreSpin = map[int]float64{
	B_DRILL: 5, B_SPIRAL: 3, B_SAEGE: 7, B_VOID: 2.5, B_PRISM: 1, B_TRABANT: 2, B_BOOM: 6,
	B_TELE: 1.5, B_SCHWARM: 1, B_PLASMA: 2, B_GUMMI: 1.5, B_LAWINE: 4, B_GEWITTER: 0.5,
}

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
	ph := float64(v.id%23) * 0.41 // every ball moves a little out of step
	if v.has(T_INSTABIL) {
		cx += math.Sin(t*31+ph) * r * 0.06
		cy += math.Cos(t*27+ph) * r * 0.06
	}
	// rare balls glow
	if v.rarity >= RAR_EPIC && r >= 4 {
		gc := rarInfo[v.rarity].col
		blendCircle(cx, cy, r+2+math.Sin(t*3+ph)*0.8, gc, 0.25)
	}
	// body: outline, dark side, lit side, rim light, moving highlight
	fillCircle(cx, cy, r+1, cBlack)
	fillCircle(cx, cy, r, scaleC(c1, 0.55))
	fillCircle(cx-r*0.14, cy-r*0.14, r*0.82, c1)
	if r < 3.2 {
		fillRect(int(cx), int(cy), 1, 1, c3)
		return
	}
	for a := 0.3; a < 1.4; a += 0.12 {
		fillRect(int(cx+math.Cos(a)*r*0.86), int(cy+math.Sin(a)*r*0.86), 1, 1, mix(c1, c3, 0.45))
	}
	hx := -0.38 + 0.06*math.Sin(t*1.7+ph)
	fillRect(int(cx+hx*r), int(cy-0.42*r), maxi(1, int(r/4)), maxi(1, int(r/5)), mix(c1, cWhite, 0.75))

	// core motif, turned by its spin
	spin := coreSpin[v.base]
	ang := math.Sin(t*1.3+ph) * 0.18
	if spin != 0 {
		ang = t * spin
	}
	ca, sa := math.Cos(ang), math.Sin(ang)
	px := func(x, y float64, c uint32) {
		rx, ry := x*ca-y*sa, x*sa+y*ca
		s := math.Max(1, r/5)
		fillRect(int(cx+rx*r-s/2), int(cy+ry*r-s/2), int(s+0.5), int(s+0.5), c)
	}
	ln := func(x0, y0, x1, y1 float64, c uint32) {
		for s := 0.0; s <= 1; s += 0.14 {
			px(x0+(x1-x0)*s, y0+(y1-y0)*s, c)
		}
	}
	drawCore(v.base, cx, cy, r, c1, c2, c3, t, ph, px, ln)

	// main trait decoration
	if l.mark >= 0 {
		drawTraitMark(l.mark, cx, cy, r, c1, c2, c3, t, ph)
	}
	// second trait: a small spark circling the ball in its colour
	if len(v.traits) > 1 {
		second := -1
		for _, tr := range v.traits {
			if tr != l.mark {
				second = tr
				break
			}
		}
		if second >= 0 {
			a := t*2.2 + ph
			sx, sy := cx+math.Cos(a)*(r+1.5), cy+math.Sin(a)*(r+1.5)
			fillRect(int(sx)-1, int(sy)-1, 2, 2, cBlack)
			fillRect(int(sx), int(sy), maxi(1, int(r/5)), maxi(1, int(r/5)), traitCol[second])
		}
	}
	// legendary: a sparkle that wanders around the rim
	if v.rarity == RAR_LEGEND && r >= 4 {
		a := t*0.9 + ph
		sx, sy := cx+math.Cos(a)*r*0.9, cy+math.Sin(a)*r*0.9
		if int(t*8+ph)%3 != 0 {
			fillRect(int(sx)-1, int(sy), 3, 1, cWhite)
			fillRect(int(sx), int(sy)-1, 1, 3, cWhite)
		}
	}
}

// drawCore: the motif of the ball type
func drawCore(base int, cx, cy, r float64, c1, c2, c3 uint32, t, ph float64, px func(x, y float64, c uint32), ln func(x0, y0, x1, y1 float64, c uint32)) {
	switch base {
	case B_BASIC: // pebble: speckles
		for _, p := range [][2]float64{{-0.3, 0.1}, {0.2, -0.2}, {0.1, 0.35}, {-0.1, -0.4}, {0.4, 0.15}} {
			px(p[0], p[1], c2)
		}
	case B_DIR: // chevron that pulses forward
		o := math.Mod(t*1.5+ph, 1) * 0.3
		ln(-0.45, 0.25-o, 0, -0.2-o, c3)
		ln(0, -0.2-o, 0.45, 0.25-o, c3)
		ln(-0.45, 0.55-o, 0, 0.1-o, c2)
		ln(0, 0.1-o, 0.45, 0.55-o, c2)
	case B_LIGHT: // bolt that flickers
		c := c3
		if int(t*12+ph)%5 == 0 {
			c = cYellow
		}
		ln(-0.1, -0.7, 0.2, -0.15, c)
		ln(0.2, -0.15, -0.15, 0.05, c)
		ln(-0.15, 0.05, 0.15, 0.6, c)
	case B_POISON: // rising bubbles
		for k := 0; k < 3; k++ {
			y := 0.5 - math.Mod(t*0.6+float64(k)*0.33+ph, 1)*1.0
			x := -0.3 + float64(k)*0.3 + math.Sin(t*3+float64(k))*0.06
			fillCircle(cx+x*r, cy+y*r, r*(0.12+0.05*float64(k%2)), c2)
			px(x-0.04, y-0.04, c3)
		}
	case B_BOMB: // dark shell, fuse with a spark
		fillCircle(cx, cy+r*0.1, r*0.66, mix(c1, cBlack, 0.6))
		fillRect(int(cx+r*0.22), int(cy-r*1.02), maxi(1, int(r/4)), int(r*0.45), 0x8a6a3a)
		if int(t*10+ph)%2 == 0 {
			fillRect(int(cx+r*0.17), int(cy-r*1.25), maxi(2, int(r/3)), maxi(2, int(r/3)), cYellow)
		}
	case B_DRILL: // spiral groove (turns)
		for a := 0.0; a < 9; a += 0.45 {
			rr := 0.12 + a/12
			px(math.Cos(a)*rr, math.Sin(a)*rr, c2)
		}
	case B_SPLIT: // two halves that breathe apart
		gap := 0.05 + 0.05*math.Sin(t*3+ph)
		for y := -0.8; y <= 0.8; y += 0.16 {
			px(-gap-0.02, y*0.9, cBlack)
			px(gap+0.02, y*0.9, cBlack)
		}
		ln(0.15, -0.5, 0.5, 0, c2)
	case B_FROST: // six-armed crystal
		for k := 0; k < 3; k++ {
			a := float64(k) * math.Pi / 3
			ln(-math.Cos(a)*0.65, -math.Sin(a)*0.65, math.Cos(a)*0.65, math.Sin(a)*0.65, c3)
		}
	case B_FIRE: // flickering flame
		for y := -0.7; y <= 0.6; y += 0.12 {
			w := (0.6 - math.Abs(y+0.05)) * 0.6 * (1 + 0.2*math.Sin(t*13+y*8+ph))
			for x := -w; x <= w; x += 0.15 {
				c := c2
				if math.Abs(x) < w*0.45 && y > -0.2 {
					c = cYellow
				}
				px(x, y, c)
			}
		}
	case B_GHOST: // hollow face that blinks
		fillCircle(cx, cy, r*0.58, mix(c1, cWhite, 0.4))
		fillCircle(cx, cy+r*0.08, r*0.3, scaleC(c1, 0.75))
		if int(t*1.5+ph)%4 != 0 {
			px(-0.25, -0.12, cBlack)
			px(0.25, -0.12, cBlack)
		}
	case B_VOID: // black hole with an accretion ring
		fillCircle(cx, cy, r*0.6, 0x060010)
		for k := 0; k < 6; k++ {
			a := float64(k) * 1.047
			px(math.Cos(a)*0.72, math.Sin(a)*0.3, mix(c3, cPink, 0.4))
		}
	case B_PRISM: // facets
		for k := 0; k < 4; k++ {
			a := float64(k) * math.Pi / 2
			px(math.Cos(a)*0.4, math.Sin(a)*0.4, ballColor(B_PRISM, t+float64(k)*0.4))
		}
	case B_PARIA: // dark core with a red eye that looks around
		fillCircle(cx, cy, r*0.8, 0x2a0610)
		ex, ey := math.Cos(t*0.8+ph)*r*0.12, math.Sin(t*1.1+ph)*r*0.08
		fillCircle(cx+ex, cy+ey, r*0.32, cRedL)
		fillCircle(cx+ex*1.4, cy+ey*1.4, r*0.14, cBlack)
	default:
		if nt := newTypeOf[base]; nt != nil {
			drawMotif(nt.motif, cx, cy, r, c1, c2, c3, t+ph, px)
		}
	}
}

// drawTraitMark: the animated decoration of the main trait (name prefix)
func drawTraitMark(m int, cx, cy, r float64, c1, c2, c3 uint32, t, ph float64) {
	dot := func(x, y float64, c uint32) {
		s := maxi(1, int(r/5))
		fillRect(int(x)-s/2, int(y)-s/2, s, s, c)
	}
	rim := func(a, d float64) (float64, float64) { return cx + math.Cos(a)*r*d, cy + math.Sin(a)*r*d }
	tc := traitCol[m]
	switch m {
	case T_SCHARF: // thorns, turning slowly
		for k := 0; k < 8; k++ {
			x, y := rim(float64(k)*math.Pi/4+t*0.6, 1.15)
			dot(x, y, c3)
		}
	case T_PRAEZISE: // crosshair that tightens
		d := 1.2 - 0.12*math.Sin(t*4+ph)
		for k := 0; k < 4; k++ {
			x, y := rim(float64(k)*math.Pi/2, d)
			dot(x, y, cRedL)
		}
	case T_ZAEH: // rivets
		for k := 0; k < 4; k++ {
			x, y := rim(float64(k)*math.Pi/2+math.Pi/4, 0.62)
			dot(x, y, mix(c2, cBlack, 0.3))
		}
	case T_GROSS: // heavy outer ring
		for a := 0.0; a < 6.283; a += 0.25 {
			x, y := rim(a, 1.0)
			dot(x, y, mix(c2, cBlack, 0.2))
		}
	case T_SCHWER, T_STUMPF: // dull band
		for x := -0.8; x <= 0.8; x += 0.2 {
			dot(cx+x*r, cy+r*0.3, mix(c2, cBlack, 0.4))
		}
	case T_FLINK: // speed streaks circling fast
		for k := 0; k < 3; k++ {
			a := t*7 + float64(k)*2.09 + ph
			for s := 0.0; s < 0.6; s += 0.2 {
				x, y := rim(a-s, 1.2)
				dot(x, y, mix(tc, cWhite, s))
			}
		}
	case T_TRAEGE: // snail shell spiral
		for a := 0.0; a < 7; a += 0.6 {
			x, y := cx+math.Cos(a+t*0.5)*r*a/11, cy+math.Sin(a+t*0.5)*r*a/11
			dot(x, y, c2)
		}
	case T_BILLIG, T_TEUER: // a shine that sweeps across
		o := math.Mod(t*0.8+ph, 2) - 1
		for k := -3; k <= 3; k++ {
			f := float64(k) / 6
			dot(cx+(o+f*0.3)*r, cy+f*r, mix(c1, cWhite, 0.8))
		}
	case T_GIERIG: // coin glint
		if int(t*3+ph)%3 == 0 {
			x, y := rim(-0.8, 0.5)
			fillRect(int(x)-1, int(y), 3, 1, cYellow)
			fillRect(int(x), int(y)-1, 1, 3, cYellow)
		}
		dot(cx+r*0.35, cy+r*0.35, cYellow)
	case T_WERTLOS: // rust spots
		for _, p := range [][2]float64{{-0.4, 0.3}, {0.3, 0.45}, {0.45, -0.2}} {
			dot(cx+p[0]*r, cy+p[1]*r, 0x7a4a2a)
		}
	case T_GIFTIG: // a drop that drips
		y := 0.9 + math.Mod(t*1.2+ph, 1)*0.7
		dot(cx, cy+r*y, tc)
		dot(cx-r*0.3, cy+r*0.85, tc)
	case T_BRENNEND: // flame halo on top
		for k := -2; k <= 2; k++ {
			h := 0.25 + 0.15*math.Sin(t*14+float64(k)*1.7+ph)
			x, y := rim(-math.Pi/2+float64(k)*0.35, 1.0+h)
			dot(x, y, []uint32{cYellow, cOrange}[(k+4)%2])
		}
	case T_EISIG: // frost sparkles that twinkle
		for k := 0; k < 5; k++ {
			if int(t*5+float64(k)*1.3+ph)%3 == 0 {
				continue
			}
			x, y := rim(float64(k)*1.256+ph, 1.1)
			dot(x, y, 0xe0f8ff)
		}
	case T_EXPLOSIV: // a small fuse spark on the rim
		x, y := rim(-math.Pi/4, 1.05)
		fillRect(int(x), int(y), maxi(1, int(r/4)), maxi(1, int(r/4)), 0x8a6a3a)
		if int(t*12+ph)%2 == 0 {
			dot(x+r*0.15, y-r*0.15, cYellow)
		}
	case T_GELADEN: // crackling arcs
		if int(t*9+ph)%2 == 0 {
			a := math.Floor(t*9+ph) * 2.3
			x0, y0 := rim(a, 0.95)
			x1, y1 := rim(a+0.5, 1.3)
			line(int(x0), int(y0), int(x1), int(y1), cYellow)
		}
	case T_SPALTEND, T_BRUECHIG: // cracks
		c := mix(c2, cBlack, 0.4)
		if m == T_BRUECHIG {
			c = 0x5a5a5a
		}
		line(int(cx-r*0.1), int(cy-r*0.7), int(cx+r*0.15), int(cy-r*0.1), c)
		line(int(cx+r*0.15), int(cy-r*0.1), int(cx-r*0.05), int(cy+r*0.5), c)
	case T_VAMPIR, T_BLUTIG: // fangs / blood drops
		if m == T_VAMPIR {
			dot(cx-r*0.2, cy+r*0.45, cWhite)
			dot(cx+r*0.2, cy+r*0.45, cWhite)
		}
		y := 0.95 + math.Mod(t+ph, 1)*0.6
		dot(cx+r*0.25, cy+r*y, cRedL)
	case T_SUCHEND: // an eye that looks around
		fillCircle(cx, cy, r*0.3, cWhite)
		fillCircle(cx+math.Cos(t*1.5+ph)*r*0.12, cy+math.Sin(t*1.9+ph)*r*0.1, r*0.14, cBlack)
	case T_LEUCHTEND: // pulsing glow
		blendCircle(cx, cy, r*(1.3+0.2*math.Sin(t*4+ph)), 0xfff0a0, 0.22)
	case T_LAEUTERND: // halo above
		for a := 0.0; a < 6.283; a += 0.45 {
			dot(cx+math.Cos(a)*r*0.6, cy-r*1.25+math.Sin(a)*r*0.18+math.Sin(t*3+ph)*1, 0xfff8d0)
		}
	case T_RIESENTOETER: // tiny crown
		for k := -1; k <= 1; k++ {
			dot(cx+float64(k)*r*0.3, cy-r*(1.05+0.15*float64(1-absI(k))), cYellow)
		}
		dot(cx, cy-r*0.95, cYellow)
	case T_EWIG: // a light running along an infinity loop
		for k := 0; k < 3; k++ {
			a := t*2.5 + float64(k)*0.25 + ph
			dot(cx+math.Sin(a)*r*0.55, cy+math.Sin(2*a)*r*0.22, mix(tc, cWhite, float64(k)*0.3))
		}
	case T_KOSMISCH: // orbiting stars
		for k := 0; k < 3; k++ {
			x, y := rim(t*1.4+float64(k)*2.09+ph, 1.25)
			dot(x, y, []uint32{cWhite, 0xb0a0ff, 0xffe0a0}[k])
		}
	case T_VERDERBT: // pulsing purple veins
		c := mix(cPurple, c1, 0.4+0.3*math.Sin(t*3+ph))
		line(int(cx-r*0.6), int(cy+r*0.2), int(cx), int(cy-r*0.1), c)
		line(int(cx), int(cy-r*0.1), int(cx+r*0.5), int(cy+r*0.4), c)
	case T_WIRR: // wobbly dots
		for k := 0; k < 4; k++ {
			dot(cx+math.Sin(t*5+float64(k)*2+ph)*r*0.5, cy+math.Cos(t*4+float64(k)*1.3)*r*0.5, c3)
		}
	case T_INSTABIL: // warning stripe (the body already jitters)
		if int(t*6+ph)%2 == 0 {
			dot(cx, cy, cOrange)
		}
	case T_FLUECHTIG: // flickering, half there
		for k := 0; k < 6; k++ {
			if int(t*10+float64(k)+ph)%3 == 0 {
				dot(cx+math.Cos(float64(k))*r*0.5, cy+math.Sin(float64(k)*1.7)*r*0.5, cBlack)
			}
		}
	case T_LANZE: // lance tip pointing forward
		x, y := rim(-math.Pi/4, 1.1+0.1*math.Sin(t*5+ph))
		line(int(cx), int(cy), int(x), int(y), 0xe0d090)
		dot(x, y, cWhite)
	case T_KREUZ: // a cross that flashes
		c := mix(tc, cWhite, 0.5+0.5*math.Sin(t*4+ph))
		line(int(cx-r*0.55), int(cy), int(cx+r*0.55), int(cy), c)
		line(int(cx), int(cy-r*0.55), int(cx), int(cy+r*0.55), c)
	case T_HAMMER: // hammer head
		fillRect(int(cx-r*0.45), int(cy-r*0.25), int(r*0.9), maxi(2, int(r*0.3)), 0xa0a0b0)
		fillRect(int(cx-r*0.08), int(cy+r*0.05), maxi(1, int(r*0.16)), int(r*0.5), 0x7a5a3a)
	case T_WUCHT2: // shock cracks around the rim
		for k := 0; k < 4; k++ {
			x0, y0 := rim(float64(k)*1.57+0.4, 0.75)
			x1, y1 := rim(float64(k)*1.57+0.5, 1.15+0.08*math.Sin(t*6+ph))
			line(int(x0), int(y0), int(x1), int(y1), mix(c2, cBlack, 0.3))
		}
	case T_QUER: // two shards circling
		for k := 0; k < 2; k++ {
			x, y := rim(t*3+float64(k)*math.Pi+ph, 1.3)
			fillRect(int(x)-1, int(y)-1, 2, 2, 0x9ad0ff)
		}
	case T_MOND: // a small moon in orbit
		x, y := rim(t*2+ph, 1.45)
		fillCircle(x, y, math.Max(1, r*0.22), 0xd8e0ff)
		fillCircle(x+r*0.06, y-r*0.05, math.Max(0.5, r*0.16), 0x8a90b0)
	case T_FEUERSPUR: // embers falling behind
		for k := 0; k < 3; k++ {
			f := math.Mod(t*1.5+float64(k)*0.33+ph, 1)
			if f < 0.8 {
				dot(cx-r*(0.9+f*0.8), cy+r*(0.4+f*0.5), []uint32{cYellow, cOrange, cRedL}[k])
			}
		}
	}
}

func absI(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
