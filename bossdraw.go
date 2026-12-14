package main

import (
	"math"
	"math/rand"
)

// Boss rendering: every archetype is drawn from the boss's own colours and
// decorated with horns, crowns, wings, halos, spikes, maws or extra eyes.

func (g *Game) drawBoss() {
	b := g.boss
	d := bossDefs[b.kind]
	z := g.zoom
	sc := 1.0
	if b.intro > 0 {
		sc = clampf(1-b.intro/introLen, 0.15, 1)
	}
	casting := b.castA >= 0
	flash := b.hurt > 0 || (b.roar > 0 && int(b.roar*12)%2 == 0) ||
		(casting && isUlt(b.castA) && int(b.castT*12)%2 == 0) || (b.dashN > 0 && !b.dashing && int(b.dashT*16)%2 == 0)
	col, col2 := d.col, d.col2
	if b.enrageT > 0 || b.rage {
		col = mix(col, cRedL, 0.3+0.2*math.Sin(b.anim*12))
	}
	if flash {
		col = cWhite
	}
	sx, sy := g.w2s(b.x, b.y)
	r := b.r * z * sc
	bob := math.Sin(b.anim*3) * z * 0.25
	lx, ly := g.w2s(g.lx, g.ly)
	look := math.Atan2(ly-sy, lx-sx)
	eye := func(ex, ey, er float64, iris uint32) {
		fillCircle(ex, ey, er+1, cBlack)
		fillCircle(ex, ey, er, cWhite)
		px, py := ex+math.Cos(look)*er*0.35, ey+math.Sin(look)*er*0.35
		fillCircle(px, py, er*0.55, iris)
		fillCircle(px, py, er*0.25, cBlack)
		fillRect(int(ex-er*0.45), int(ey-er*0.5), maxi(1, int(er/4)), maxi(1, int(er/4)), cWhite)
	}

	// ---- telegraphs of the current cast and running effects ----
	if casting {
		switch b.castA {
		case U_RESTORE:
			cx, cy := g.w2s(b.castX, b.castY)
			rr := b.castR * z
			c := uint32(cRedL)
			if int(b.castT*10)%2 == 0 {
				c = cYellow
			}
			for t := 0.0; t < 6.283; t += 0.12 {
				if int(t/0.12)%2 == 0 {
					fillRect(int(cx+math.Cos(t+b.anim)*rr)-1, int(cy+math.Sin(t+b.anim)*rr)-1, 3, 3, c)
				}
			}
			blendRect(int(cx-rr), int(cy-rr), int(rr*2), int(rr*2), c, 0.06+0.06*math.Sin(b.castT*20))
		case AB_LASER:
			a := math.Atan2(b.castY-b.y, b.castX-b.x)
			ex, ey := g.w2s(b.x+math.Cos(a)*60, b.y+math.Sin(a)*60)
			if int(b.castT*20)%2 == 0 {
				line(int(sx), int(sy), int(ex), int(ey), cRedL)
			}
		case U_HOLE, U_PRISON:
			cx, cy := g.w2s(b.castX, b.castY)
			g.ringLine(cx, cy, (2+b.castT*4)*z, col2, 1)
		}
	}
	if b.holeT > 0 {
		hx, hy := g.w2s(b.holeX, b.holeY)
		hr := 3.5 * z
		for k := 0; k < 3; k++ {
			g.ringLine(hx, hy, hr*(1.4+float64(k)*0.7+math.Mod(b.anim*2, 0.7)), scaleC(col2, 0.8-0.2*float64(k)), 1)
		}
		fillCircle(hx, hy, hr+2, col2)
		fillCircle(hx, hy, hr, cBlack)
	}
	if b.pullT > 0 {
		pr := (6 + math.Mod(-b.anim*10, 10)) * z
		g.ringLine(sx, sy, r+pr, scaleC(col2, 0.6), 1)
	}
	// ultimate aura
	if b.ult {
		g.ringLine(sx, sy, r+(5+math.Sin(b.anim*4))*z*0.6, scaleC(col2, 0.7), 1)
		if rand.Float64() < 0.5 && len(g.parts) < 1400 {
			a := rand.Float64() * 6.283
			g.parts = append(g.parts, Part{b.x + math.Cos(a)*b.r, b.y + math.Sin(a)*b.r, math.Cos(a) * 3, math.Sin(a) * 3, 0.6, 0.6, -2, 2, col2, cWhite})
		}
	}

	switch b.arch {
	case A_BEAST:
		g.decoBack(b, sx, sy+bob, r, col, col2)
		body := col
		fillCircle(sx, sy+bob, r+2, cBlack)
		fillCircle(sx, sy+bob, r, scaleC(body, 0.75))
		fillCircle(sx-r*0.12, sy-r*0.12+bob, r*0.86, body)
		for k := 0; k < 9; k++ {
			a := float64(k)*0.7 + 0.3
			mx, my := sx+math.Cos(a)*r*0.7, sy-math.Abs(math.Sin(a))*r*0.75+bob
			c := col2
			if flash {
				c = cWhite
			}
			fillCircle(mx, my, r*0.2, c)
			fillRect(int(mx), int(my), maxi(1, int(z/3)), maxi(1, int(z/2)), scaleC(c, 1.3))
		}
		if b.phase == 1 || d.deco&D_TEETH != 0 {
			maw(sx, sy+r*0.25+bob, r*1.1, r*0.45)
			eye(sx, sy-r*0.2+bob, r*0.32, cRedL)
		} else {
			eye(sx, sy-r*0.05+bob, r*0.38, cYellow)
		}
		g.decoFront(b, sx, sy+bob, r, col, col2)
	case A_EYE:
		g.decoBack(b, sx, sy, r, col, col2)
		mv := math.Atan2(b.vy, b.vx)
		g.bigEye(sx, sy, r, col, col2, b.phase == 1, look, mv, b.anim)
		g.decoFront(b, sx, sy, r, col, col2)
	case A_WORM:
		for i := len(b.segs) - 1; i >= 0; i-- {
			s := b.segs[i]
			px, py := g.w2s(s.x, s.y)
			rr := s.r * z * sc * (1 - float64(i)*0.012)
			c := col
			if b.phase == 1 && !flash {
				c = mix(col, col2, 0.35)
			}
			fillCircle(px, py, rr+1, cBlack)
			fillCircle(px, py, rr, scaleC(c, 0.7))
			for dy := -rr * 0.6; dy <= rr*0.6; dy++ {
				hw := rr*0.6 - math.Abs(dy)
				fillRect(int(px-hw), int(py+dy), int(hw*2)+1, 1, c)
			}
			fillRect(int(px-rr*0.2), int(py-rr*0.5), maxi(1, int(rr/3)), maxi(1, int(rr/3)), col2)
			if i%2 == 0 {
				a := math.Atan2(s.y-b.y, s.x-b.x) + math.Pi/2
				ext := 1.0
				if d.deco&D_SPIKES != 0 {
					ext = 1.5
				}
				for _, sd := range []float64{1, -1} {
					ex, ey := px+sd*math.Cos(a)*rr*ext, py+sd*math.Sin(a)*rr*ext
					fillRect(int(ex)-2, int(ey)-2, 4, 4, cBlack)
					fillRect(int(ex)-1, int(ey)-1, 3, 3, col2)
				}
			}
		}
		fillCircle(sx, sy, r+2, cBlack)
		fillCircle(sx, sy, r+1, scaleC(col, 0.7))
		fillCircle(sx, sy, r*0.8, col)
		open := 0.35 + 0.25*math.Sin(b.anim*10)
		for _, sd := range []float64{-1, 1} {
			a := b.ang + sd*open
			for t := 0.0; t < r*1.4; t++ {
				a2 := a - sd*t/(r*1.4)*0.9
				px, py := sx+math.Cos(a2)*(r*0.6+t), sy+math.Sin(a2)*(r*0.6+t)
				fillRect(int(px)-1, int(py)-1, 3, 3, cBlack)
				fillRect(int(px), int(py), 2, 2, col2)
			}
		}
		for _, sd := range []float64{-1, 1} {
			a := b.ang + sd*0.9
			fillRect(int(sx+math.Cos(a)*r*0.45)-2, int(sy+math.Sin(a)*r*0.45)-2, 4, 4, cRedL)
		}
		g.decoFront(b, sx, sy, r, col, col2)
	case A_HANDS:
		hot := 0.5 + 0.5*math.Sin(b.anim*6)
		glow := mix(col2, cYellow, hot*0.5)
		if b.phase == 1 {
			glow = mix(cRedL, col2, hot)
		}
		g.decoBack(b, sx, sy+bob, r, col, col2)
		for _, h := range b.segs {
			if !h.alive {
				continue
			}
			hx, hy := g.w2s(h.x, h.y)
			hr := h.r * z * sc
			c := scaleC(col, 1.15)
			if h.hurt > 0 {
				c = cWhite
			}
			// arm bone to the head
			for t := 0.2; t < 0.85; t += 0.07 {
				px, py := sx+(hx-sx)*t, sy+(hy-sy)*t+math.Sin(t*math.Pi)*z*1.5
				fillRect(int(px)-2, int(py)-2, 4, 4, cBlack)
				fillRect(int(px)-1, int(py)-1, 3, 3, scaleC(col, 0.8))
			}
			fillRect(int(hx-hr)-1, int(hy-hr*0.7)-1, int(hr*2)+2, int(hr*1.6)+2, cBlack)
			fillRect(int(hx-hr), int(hy-hr*0.7), int(hr*2), int(hr*1.6), c)
			fillRect(int(hx-hr), int(hy-hr*0.7), int(hr*2), maxi(1, int(z/3)), scaleC(c, 1.3))
			for f := 0; f < 4; f++ {
				fx := hx - hr + float64(f)*hr/2 + hr/8
				fillRect(int(fx)-1, int(hy+hr*0.9)-1, int(hr/3)+2, int(hr*0.6)+2, cBlack)
				fillRect(int(fx), int(hy+hr*0.9), int(hr/3), int(hr*0.6), c)
				fillRect(int(fx), int(hy+hr*0.2), int(hr/3), maxi(1, int(z/3)), glow)
			}
			if h.mode == 1 && int(h.st*12)%2 == 0 {
				g.ringLine(hx, hy, hr+3, col2, 2)
			}
		}
		fillRect(int(sx-r)-1, int(sy-r+bob)-1, int(r*2)+2, int(r*2)+2, cBlack)
		fillRect(int(sx-r), int(sy-r+bob), int(r*2), int(r*2), col)
		fillRect(int(sx-r), int(sy-r+bob), int(r*2), maxi(1, int(z/2)), scaleC(col, 1.4))
		fillRect(int(sx-r), int(sy+r*0.75+bob), int(r*2), int(r*0.25), scaleC(col, 0.7))
		for _, sd := range []float64{-1, 1} {
			fillRect(int(sx+sd*r*0.45-r*0.25), int(sy-r*0.3+bob), int(r*0.5), int(r*0.22), glow)
		}
		for k := 0; k < 4; k++ {
			fillRect(int(sx-r*0.5+float64(k)*r*0.28), int(sy+r*0.25+bob), maxi(1, int(r*0.14)), int(r*0.4), glow)
		}
		if b.phase == 1 && rand.Float64() < 0.5 && len(g.parts) < 1400 {
			g.parts = append(g.parts, Part{b.x + (rand.Float64()-0.5)*b.r*2, b.y - b.r, 0, -6, 0.5, 0.5, -6, 3, cYellow, col2})
		}
		g.decoFront(b, sx, sy+bob, r, col, col2)
	case A_CORE:
		pulse := 1 + 0.08*math.Sin(b.anim*6)
		for _, e := range b.segs {
			if !e.alive {
				continue
			}
			ex, ey := g.w2s(e.x, e.y)
			for t := 0.15; t < 0.9; t += 0.08 {
				px, py := sx+(ex-sx)*t, sy+(ey-sy)*t+math.Sin(t*10+b.anim*4)*z*0.4
				fillRect(int(px)-1, int(py)-1, 3, 3, scaleC(col, 0.5))
			}
			er := e.r * z * sc
			if e.hurt > 0 {
				fillCircle(ex, ey, er+2, cWhite)
			}
			eye(ex, ey, er, col2)
		}
		rr := r * pulse
		g.decoBack(b, sx, sy, rr, col, col2)
		fillCircle(sx-rr*0.35, sy-rr*0.25, rr*0.7+2, cBlack)
		fillCircle(sx+rr*0.35, sy-rr*0.25, rr*0.7+2, cBlack)
		for dy := 0.0; dy < rr*1.2; dy++ {
			hw := rr * (1.05 - dy/(rr*1.2))
			fillRect(int(sx-hw)-1, int(sy+dy-rr*0.2), int(hw*2)+2, 1, cBlack)
		}
		fillCircle(sx-rr*0.35, sy-rr*0.25, rr*0.7, col)
		fillCircle(sx+rr*0.35, sy-rr*0.25, rr*0.7, col)
		for dy := 0.0; dy < rr*1.15; dy++ {
			hw := rr * (1.0 - dy/(rr*1.15))
			fillRect(int(sx-hw), int(sy+dy-rr*0.2), int(hw*2), 1, col)
		}
		for k := 0; k < 5; k++ {
			a := float64(k)*1.2 + 0.4
			line(int(sx), int(sy), int(sx+math.Cos(a)*rr*0.8), int(sy+math.Sin(a)*rr*0.7), scaleC(col2, 0.7))
		}
		if b.phase == 1 {
			eye(sx, sy, rr*0.45, cRedL)
		} else {
			g.ringLine(sx, sy, rr+4, scaleC(col2, 0.6), 1)
		}
		g.decoFront(b, sx, sy, rr, col, col2)
	case A_SLIME:
		gx, gy := sx, sy
		hy := b.hop * z
		// shadow on the ground while hopping
		if hy > 1 {
			fillEllipse(gx, gy+r*0.7, r*(1-hy/(20*z)), r*0.25, 0x101010)
		}
		sy2 := sy - hy
		sq := 0.0
		if b.mode == 0 {
			sq = math.Min(1, b.st*1.5)
		}
		rx, ry := r*(1+0.18*sq), r*(0.82-0.12*sq)
		if hy > 1 {
			rx, ry = r*0.9, r*1.0
		}
		cy := sy2 + r*0.82 - ry
		g.decoBack(b, gx, cy, r, col, col2)
		fillEllipse(gx, cy, rx+2, ry+2, cBlack)
		fillEllipse(gx, cy, rx, ry, scaleC(col, 0.8))
		fillEllipse(gx-rx*0.08, cy-ry*0.12, rx*0.86, ry*0.78, col)
		// something swallowed inside
		fillRect(int(gx+rx*0.25), int(cy+ry*0.15), maxi(2, int(r*0.22)), maxi(2, int(r*0.22)), scaleC(col2, 0.9))
		fillRect(int(gx-rx*0.55), int(cy-ry*0.55), maxi(2, int(rx*0.25)), maxi(2, int(ry*0.18)), mix(col, cWhite, 0.7))
		for _, sd := range []float64{-1, 1} {
			ex, ey := gx+sd*rx*0.3, cy-ry*0.05
			fillRect(int(ex-r*0.09)-1, int(ey-r*0.16)-1, int(r*0.18)+2, int(r*0.3)+2, cBlack)
			fillRect(int(ex-r*0.09), int(ey-r*0.16), int(r*0.18), int(r*0.3), 0x101010)
			fillRect(int(ex-r*0.05), int(ey-r*0.14), maxi(1, int(r*0.07)), maxi(1, int(r*0.07)), cWhite)
		}
		if b.phase == 1 {
			maw(gx, cy+ry*0.35, rx*0.7, ry*0.3)
		}
		g.decoFront(b, gx, cy-ry*0.25, r, col, col2)
	case A_TWINS:
		if len(b.segs) > 0 && b.segs[0].alive {
			p := b.segs[0]
			px, py := g.w2s(p.x, p.y)
			pc := mix(col, cWhite, 0.15)
			if p.hurt > 0 {
				pc = cWhite
			}
			pl := math.Atan2(ly-py, lx-px)
			g.bigEye(px, py, p.r*z*sc, pc, col, b.phase == 1, pl, math.Atan2(py-sy, px-sx)+math.Pi/2, b.anim+1)
		}
		g.decoBack(b, sx, sy, r, col, col2)
		g.bigEye(sx, sy, r, col, col2, b.phase == 1 || b.guards() == 0, look, math.Atan2(b.vy, b.vx), b.anim)
		g.decoFront(b, sx, sy, r, col, col2)
	case A_PLANT:
		vine := scaleC(0x2a6a2a, 0.9)
		for _, h := range b.segs {
			if !h.alive {
				continue
			}
			hx, hy := g.w2s(h.x, h.y)
			n := 14
			for k := 1; k < n; k++ {
				t := float64(k) / float64(n)
				px := sx + (hx-sx)*t + math.Sin(t*math.Pi*2+b.anim*3)*z*0.6
				py := sy + (hy-sy)*t + math.Cos(t*math.Pi*2+b.anim*3)*z*0.6
				fillRect(int(px)-2, int(py)-2, 4, 4, cBlack)
				fillRect(int(px)-1, int(py)-1, 3, 3, vine)
			}
			hc := col2
			if h.hurt > 0 {
				hc = cWhite
			}
			ha := math.Atan2(hy-sy, hx-sx)
			fillCircle(hx, hy, z*0.9+1, cBlack)
			fillCircle(hx, hy, z*0.9, scaleC(col, 0.9))
			for _, sd := range []float64{-0.6, 0, 0.6} {
				for t := 0.0; t < z*1.6; t++ {
					a := ha + sd + sd*t/(z*3)
					fillRect(int(hx+math.Cos(a)*(z*0.6+t))-1, int(hy+math.Sin(a)*(z*0.6+t))-1, 3, 3, cBlack)
					fillRect(int(hx+math.Cos(a)*(z*0.6+t)), int(hy+math.Sin(a)*(z*0.6+t)), 2, 2, hc)
				}
			}
		}
		g.decoBack(b, sx, sy, r, col, col2)
		for k := 0; k < 8; k++ {
			a := float64(k)*0.785 + math.Sin(b.anim*2)*0.1
			px, py := sx+math.Cos(a)*r*0.85, sy+math.Sin(a)*r*0.85
			fillCircle(px, py, r*0.42+1, cBlack)
			pc := col2
			if flash {
				pc = cWhite
			}
			fillCircle(px, py, r*0.42, pc)
			fillCircle(px-r*0.08, py-r*0.08, r*0.2, mix(pc, cWhite, 0.4))
		}
		fillCircle(sx, sy, r*0.7+2, cBlack)
		fillCircle(sx, sy, r*0.7, col)
		if b.phase == 1 || d.deco&D_TEETH != 0 {
			fillCircle(sx, sy, r*0.45, 0x3a0808)
			for k := 0; k < 10; k++ {
				a := float64(k) * 0.628
				fillRect(int(sx+math.Cos(a)*r*0.4)-1, int(sy+math.Sin(a)*r*0.4)-1, maxi(2, int(z/2)), maxi(2, int(z/2)), cWhite)
			}
		} else {
			fillCircle(sx-r*0.15, sy-r*0.15, r*0.25, mix(col, cWhite, 0.4))
		}
		g.decoFront(b, sx, sy, r, col, col2)
	}

	// shield / mirror overlays
	if b.shieldT > 0 {
		for k := 0; k < 6; k++ {
			a0 := float64(k)*1.047 + b.anim
			a1 := a0 + 1.047
			rr := r + 4
			thick(int(sx+math.Cos(a0)*rr), int(sy+math.Sin(a0)*rr), int(sx+math.Cos(a1)*rr), int(sy+math.Sin(a1)*rr), 2, 0x9fe4ff)
		}
	}
	if b.mirrorT > 0 {
		g.ringLine(sx, sy, r+3+math.Sin(b.anim*15), cWhite, 1)
	}
	if b.slow > 0 {
		g.ringLine(sx, sy, r+3, 0x9fe4ff, 2)
	}
	if b.poison > 0 && rand.Float64() < 0.3 {
		g.burst(b.x+(rand.Float64()-0.5)*b.r, b.y, 1, 0xb0ff70, cGreen, 4, -6, 0.6, 3)
	}
	// minions
	for _, m := range b.mins {
		mx, my := g.w2s(m.x, m.y)
		mr := m.r * z
		c := col2
		if m.hurt > 0 {
			c = cWhite
		}
		if m.shoot {
			for dy := -mr; dy <= mr; dy++ {
				hw := mr - math.Abs(dy)
				fillRect(int(mx-hw)-1, int(my+dy), int(hw*2)+3, 1, cBlack)
			}
			for dy := -mr + 1; dy <= mr-1; dy++ {
				hw := mr - 1 - math.Abs(dy)
				fillRect(int(mx-hw), int(my+dy), int(hw*2)+1, 1, mix(c, col, 0.3))
			}
			eye(mx, my, mr*0.4, cRedL)
			continue
		}
		fillCircle(mx, my, mr+1, cBlack)
		fillCircle(mx, my, mr, c)
		fillRect(int(mx-mr*0.4), int(my-mr*0.3), maxi(2, int(mr*0.4)), maxi(2, int(mr*0.4)), cWhite)
		fillRect(int(mx+mr*0.1), int(my-mr*0.3), maxi(2, int(mr*0.4)), maxi(2, int(mr*0.4)), cWhite)
		fillRect(int(mx-mr*0.3), int(my-mr*0.2), maxi(1, int(mr*0.2)), maxi(1, int(mr*0.2)), cBlack)
		fillRect(int(mx+mr*0.2), int(my-mr*0.2), maxi(1, int(mr*0.2)), maxi(1, int(mr*0.2)), cBlack)
	}
	// ability name above the boss
	if b.labelT > 0 && b.label != "" {
		ty := int(sy - r - 22)
		tw := textW(b.label, 1)
		lc := col2
		if lum(lc) < 0.3 {
			lc = cWhite
		}
		fillRect(int(sx)-tw/2-4, ty-3, tw+8, 13, cBlack)
		drawTextC(int(sx), ty, b.label, lc, 1)
	}
}

// maw: dark mouth with two rows of teeth
func maw(cx, cy, w, h float64) {
	fillRect(int(cx-w/2)-1, int(cy)-1, int(w)+2, int(h)+2, cBlack)
	fillRect(int(cx-w/2), int(cy), int(w), int(h), 0x3a0808)
	for k := 0; k < 6; k++ {
		tx := cx - w/2 + float64(k)*w/6
		fillRect(int(tx)+1, int(cy), maxi(2, int(w/10)), maxi(2, int(h*0.33)), cWhite)
		fillRect(int(tx)+int(w/12), int(cy+h*0.72), maxi(2, int(w/10)), maxi(2, int(h*0.28)), cWhite)
	}
}

// bigEye: a giant eyeball with veins and trailing tendrils; turns into a
// toothy maw in its second phase
func (g *Game) bigEye(ex, ey, er float64, sclera, iris uint32, mawOpen bool, look, mv, anim float64) {
	z := g.zoom
	tc := scaleC(iris, 0.6)
	for k := -2; k <= 2; k++ {
		a := mv + math.Pi + float64(k)*0.32
		for t := 0.0; t < er*1.2; t += 1.5 {
			wob := math.Sin(t*0.25+anim*8+float64(k)) * er * 0.1
			px := ex + math.Cos(a)*(er*0.8+t) + math.Cos(a+math.Pi/2)*wob
			py := ey + math.Sin(a)*(er*0.8+t) + math.Sin(a+math.Pi/2)*wob
			s := maxi(2, int(z*0.5*(1-t/(er*1.3))))
			fillRect(int(px)-s/2-1, int(py)-s/2-1, s+2, s+2, cBlack)
			fillRect(int(px)-s/2, int(py)-s/2, s, s, tc)
		}
	}
	fillCircle(ex, ey, er+2, cBlack)
	fillCircle(ex, ey, er, scaleC(sclera, 0.85))
	fillCircle(ex-er*0.1, ey-er*0.1, er*0.88, sclera)
	for k := 0; k < 7; k++ {
		a := float64(k)*0.9 + 0.2
		x0, y0 := ex+math.Cos(a)*er*0.95, ey+math.Sin(a)*er*0.95
		x1, y1 := ex+math.Cos(a+0.3)*er*0.6, ey+math.Sin(a+0.3)*er*0.6
		line(int(x0), int(y0), int(x1), int(y1), mix(sclera, cRedL, 0.6))
	}
	if mawOpen {
		mx, my := ex+math.Cos(look)*er*0.35, ey+math.Sin(look)*er*0.35
		fillCircle(mx, my, er*0.62+1, cBlack)
		fillCircle(mx, my, er*0.62, 0x3a0808)
		for k := 0; k < 12; k++ {
			a := float64(k)*0.5236 + anim
			fillRect(int(mx+math.Cos(a)*er*0.55)-1, int(my+math.Sin(a)*er*0.55)-1, maxi(2, int(er/6)), maxi(2, int(er/6)), cWhite)
		}
		return
	}
	px, py := ex+math.Cos(look)*er*0.4, ey+math.Sin(look)*er*0.4
	fillCircle(px, py, er*0.5+1, cBlack)
	fillCircle(px, py, er*0.5, iris)
	fillCircle(px, py, er*0.24, cBlack)
	fillRect(int(px-er*0.3), int(py-er*0.3), maxi(1, int(er/5)), maxi(1, int(er/5)), cWhite)
}

func (g *Game) decoBack(b *Boss, sx, sy, r float64, col, col2 uint32) {
	dc := bossDefs[b.kind].deco
	if dc&D_WINGS != 0 {
		flap := math.Sin(b.anim*9) * 0.35
		for _, sd := range []float64{-1, 1} {
			rootX, rootY := sx+sd*r*0.5, sy-r*0.1
			var tips [4][2]float64
			for k := 0; k < 4; k++ {
				a := -0.9 + float64(k)*0.45 + flap
				l := r * (2.0 - float64(k)*0.25)
				tips[k] = [2]float64{rootX + sd*math.Cos(a)*l, rootY + math.Sin(a)*l}
			}
			for k := 0; k < 3; k++ {
				for t := 0.0; t <= 1; t += 0.08 {
					tx := tips[k][0] + (tips[k+1][0]-tips[k][0])*t
					ty := tips[k][1] + (tips[k+1][1]-tips[k][1])*t
					line(int(rootX), int(rootY), int(tx), int(ty), scaleC(col, 0.55))
				}
			}
			for k := 0; k < 4; k++ {
				thick(int(rootX), int(rootY), int(tips[k][0]), int(tips[k][1]), 2, col2)
			}
		}
	}
	if dc&D_HALO != 0 {
		for t := 0.0; t < 6.283; t += 0.15 {
			px, py := sx+math.Cos(t+b.anim)*r*0.85, sy-r*1.45+math.Sin(t+b.anim)*r*0.22
			fillRect(int(px)-2, int(py)-2, 4, 4, cBlack)
			fillRect(int(px)-1, int(py)-1, 3, 3, col2)
		}
	}
}

func (g *Game) decoFront(b *Boss, sx, sy, r float64, col, col2 uint32) {
	dc := bossDefs[b.kind].deco
	z := g.zoom
	if dc&D_SPIKES != 0 && b.arch != A_WORM {
		for k := 0; k < 10; k++ {
			a := float64(k)*0.628 + 0.3
			if math.Sin(a) < -0.6 && dc&D_CROWN != 0 {
				continue
			}
			x0, y0 := sx+math.Cos(a)*r*0.95, sy+math.Sin(a)*r*0.95
			x1, y1 := sx+math.Cos(a)*r*1.35, sy+math.Sin(a)*r*1.35
			thick(int(x0), int(y0), int(x1), int(y1), 3, cBlack)
			thick(int(x0), int(y0), int(x1), int(y1), 1, mix(col2, cWhite, 0.3))
		}
	}
	if dc&D_HORNS != 0 {
		for _, sd := range []float64{-1, 1} {
			for t := 0.0; t < r; t++ {
				px := sx + sd*(r*0.6+t*0.5)
				py := sy - r*0.6 - t*0.9
				fillRect(int(px)-2, int(py)-2, 4, 4, cBlack)
				fillRect(int(px)-1, int(py)-1, 3, 3, 0xcfc6b0)
			}
		}
	}
	if dc&D_CROWN != 0 {
		cw, ch := r*1.1, r*0.45
		cx, cy := sx-cw/2, sy-r*0.95-ch
		fillRect(int(cx)-1, int(cy+ch*0.4)-1, int(cw)+2, int(ch*0.6)+2, cBlack)
		fillRect(int(cx), int(cy+ch*0.4), int(cw), int(ch*0.6), cYellow)
		for k := 0; k < 3; k++ {
			px := cx + float64(k)*cw/2
			for dy := 0.0; dy < ch*0.5; dy++ {
				hw := (ch*0.5 - dy) * 0.4
				fillRect(int(px-hw)-1, int(cy+dy), int(hw*2)+2, 1, cBlack)
				fillRect(int(px-hw), int(cy+dy), int(hw*2), 1, cYellow)
			}
		}
		fillRect(int(sx)-maxi(1, int(z/2)), int(cy+ch*0.55), maxi(2, int(z)), maxi(2, int(z*0.8)), cRedL)
	}
	if dc&D_TEETH != 0 && (b.arch == A_WORM || b.arch == A_HANDS || b.arch == A_CORE || b.arch == A_SLIME) {
		maw(sx, sy+r*0.35, r*0.9, r*0.3)
	}
	if dc&D_EYES != 0 {
		for k := 0; k < 5; k++ {
			a := -2.6 + float64(k)*0.5
			ex, ey := sx+math.Cos(a)*r*0.62, sy+math.Sin(a)*r*0.62
			er := math.Max(1.5, r*0.11)
			fillCircle(ex, ey, er+1, cBlack)
			fillCircle(ex, ey, er, cYellow)
			fillRect(int(ex), int(ey), maxi(1, int(er*0.6)), maxi(1, int(er*0.6)), cBlack)
		}
	}
}

// darkness ability: everything outside a small light around the launcher
// and the balls fades to black
func (g *Game) drawDarkness() {
	b := g.boss
	f := 0.0
	if b != nil && !b.dead && b.darkT > 0 {
		f = math.Min(1, math.Min(b.darkT, 5.5-b.darkT)*2)
	}
	if (g.door.mod == MOD_DARK || g.evDark > 0) && g.st == ST_PLAY {
		f = math.Max(f, 0.93)
	}
	if f <= 0 {
		return
	}
	lx, ly := g.w2s(g.lx, g.ly)
	type light struct{ x, y, r2 float64 }
	lights := []light{{lx, ly, 64 * 64}}
	for _, bl := range g.balls {
		x, y := g.w2s(bl.x, bl.y)
		lights = append(lights, light{x, y, 22 * 22})
		if len(lights) > 24 {
			break
		}
	}
	// light map: only the bounding box of each light is visited
	if len(darkBuf) != fbW*fbH {
		darkBuf = make([]float32, fbW*fbH)
	}
	for i := range darkBuf {
		darkBuf[i] = 0
	}
	for _, l := range lights {
		r := math.Sqrt(l.r2)
		x0, x1 := maxi(0, int(l.x-r)), minI(fbW-1, int(l.x+r))
		y0, y1 := maxi(0, int(l.y-r)), minI(fbH-1, int(l.y+r))
		for y := y0; y <= y1; y++ {
			dy := float64(y) - l.y
			for x := x0; x <= x1; x++ {
				dx := float64(x) - l.x
				if d2 := dx*dx + dy*dy; d2 < l.r2 {
					if v := float32(1 - d2/l.r2); v > darkBuf[y*fbW+x] {
						darkBuf[y*fbW+x] = v
					}
				}
			}
		}
	}
	ff := float32(f)
	for i, lit := range darkBuf {
		k := 1 - ff*(1-min32(1, lit*1.6))*0.92
		if k < 1 {
			c := fb[i]
			fb[i] = uint32(float32((c>>16)&255)*k)<<16 | uint32(float32((c>>8)&255)*k)<<8 | uint32(float32(c&255)*k)
		}
	}
}

var darkBuf []float32

func min32(a, b float32) float32 {
	if a < b {
		return a
	}
	return b
}

// drawDarkThreats: in a dark level the dangers stay visible - glowing eyes
// of cave dwellers, embers on falling rocks, sparks on dart traps
func (g *Game) drawDarkThreats() {
	if !(g.door.mod == MOD_DARK || g.evDark > 0) || g.st != ST_PLAY {
		return
	}
	s := int(math.Max(1, g.zoom*0.25))
	for _, e := range g.enemies {
		if e.dead {
			continue
		}
		x, y := g.w2s(e.x, e.y)
		fillRect(int(x)-2*s, int(y)-s, s, s, 0xff3030)
		fillRect(int(x)+s, int(y)-s, s, s, 0xff3030)
	}
	for _, f := range g.falls {
		x, y := g.w2s(f.x, f.y)
		fillRect(int(x)-s, int(y)-s, 2*s, 2*s, 0xffa040)
	}
	for _, t := range g.traps {
		x, y := g.w2s(float64(t.x)+0.5, float64(t.y)+0.5)
		if int(g.time*3+float64(t.x))%2 == 0 {
			fillRect(int(x)-s/2, int(y)-s/2, s, s, 0xffd060)
		}
	}
	for _, p := range g.projs {
		x, y := g.w2s(p.x, p.y)
		fillRect(int(x)-s, int(y)-s, 2*s, 2*s, 0xff6060)
	}
}
