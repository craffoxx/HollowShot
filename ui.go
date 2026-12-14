package main

import (
	"fmt"
	"math"
	"math/rand"
	"strings"
	"time"
)

const (
	uiNone = iota
	uiHotbar
	uiMinimap
	uiPanel
)

const slotS, slotG = 26, 6

func (g *Game) selColor() uint32 {
	if g.sel < len(g.loadout) {
		v := g.loadout[g.sel].v
		if v.base == B_PRISM {
			return ballColor(B_PRISM, g.time)
		}
		return v.look.c1
	}
	return cWhite
}

func hotbarW() int    { return maxi(maxSlots*(slotS+slotG)-slotG, 240) }
func hotbarX() int    { return fbW/2 - hotbarW()/2 }
func hotbarBoxY() int { return fbH - 56 }
func hotbarY() int    { return hotbarBoxY() + 16 }

func (g *Game) slotAt(x, y int) int {
	hx, hy := hotbarX(), hotbarY()
	if y < hy || y >= hy+slotS || x < hx {
		return -1
	}
	k := (x - hx) / (slotS + slotG)
	if k >= maxSlots || (x-hx)%(slotS+slotG) >= slotS {
		return -1
	}
	return k
}

func (g *Game) minimapRect() (int, int, int, int) {
	// minimap grows with the field so bigger levels are visibly bigger
	mw := clampi(64+(g.w.W-100)*110/320, 64, 174)
	mh := mw * g.w.H / g.w.W
	return fbW - mw - 10, 62, mw, mh
}

func (g *Game) uiHit() int {
	x, y := in.mx, in.my
	if g.w == nil {
		return uiNone
	}
	if inRect(x, y, hotbarX()-8, hotbarBoxY()-1, hotbarW()+16, 58) {
		return uiHotbar
	}
	mx, my, mw, mh := g.minimapRect()
	if inRect(x, y, mx-2, my-2, mw+4, mh+4) {
		return uiMinimap
	}
	if inRect(x, y, 3, 3, fbW-6, 46) {
		return uiPanel
	}
	return uiNone
}

// ---------------- world render ----------------
var colIdx, rowIdx []int

func (g *Game) prepBuffers() {
	if !fbResized && len(g.vign) == fbW*fbH {
		return
	}
	fbResized = false
	colIdx = make([]int, fbW+2)
	rowIdx = make([]int, fbH+2)
	g.vign = make([]float32, fbW*fbH)
	for y := 0; y < fbH; y++ {
		for x := 0; x < fbW; x++ {
			dx := (float64(x) - float64(fbW)/2) / (float64(fbW) / 2)
			dy := (float64(y) - float64(fbH)/2) / (float64(fbH) / 2)
			g.vign[y*fbW+x] = float32(clampf(1.08-(dx*dx+dy*dy)*0.22, 0.6, 1.05))
		}
	}
	g.lmW, g.lmH = fbW/4+2, fbH/4+2
	g.lm = make([]float32, g.lmW*g.lmH)
}

// sub-pixel detail textures (8x8 inside one world pixel):
// l light, d dark, a accent, h/o slightly lighter/darker
const (
	DET_ROCK = iota
	DET_SOFT
	DET_ORE
	DET_CRYSTAL
	DET_WOOD
	DET_LIQUID
	DET_PLAIN
)

var detailPat = [...][8]string{
	DET_ROCK:    {"........", ".hh.....", ".h......", "......o.", ".....oo.", "..l.....", "........", "o......."},
	DET_SOFT:    {"........", "...o....", ".......h", ".h......", "....o...", "........", "..o...h.", "........"},
	DET_ORE:     {"........", ".aa.....", ".al.....", "......o.", ".....aa.", ".....al.", "..o.....", "........"},
	DET_CRYSTAL: {"ll......", "l.......", "..l.....", "...l....", "........", ".......o", "......oo", ".....ooo"},
	DET_WOOD:    {"........", "oooo.ooo", "........", "...h....", "ooo.oooo", "........", "......h.", "oo.oooo."},
	DET_LIQUID:  {"..hh....", ".h..h...", "........", "......ll", ".....l..", "........", "...oo...", "..o..o.."},
	DET_PLAIN:   {"h.......", "........", "........", "........", "........", "........", "........", ".......o"},
}

var crackPat = [8]string{"...x....", "...xx...", "....x...", "....xx..", "x....x..", ".x......", "..x.....", "........"}

var matDetail = [NMAT]int{BEDROCK: DET_ROCK, DIRT: DET_SOFT, STONE: DET_ROCK, HARD: DET_ROCK, ORE: DET_ORE, CRYSTAL: DET_CRYSTAL,
	WOOD: DET_WOOD, MUSH: DET_SOFT, ICE: DET_CRYSTAL, MAGMA: DET_LIQUID, OBSID: DET_CRYSTAL, CORRUPT: DET_LIQUID, UPGRADE: DET_ORE,
	CHEST: DET_WOOD, CHESTCORE: DET_ORE, GOLDEN: DET_ORE, CURSE: DET_LIQUID, MOSS: DET_SOFT, BONE: DET_ROCK, NEST: DET_LIQUID,
	BONUS: DET_ORE, SHARD: DET_CRYSTAL, BLOOM: DET_CRYSTAL, BUMPER: DET_PLAIN, ICICLE: DET_CRYSTAL, LAVA: DET_LIQUID,
	BARREL: DET_WOOD, DOORW: DET_ROCK, SWITCH: DET_ORE, GAS: DET_SOFT, SAND: DET_SOFT, FOSSIL: DET_ROCK, HEARTC: DET_CRYSTAL, WATER: DET_LIQUID}

func (g *Game) renderWorld() {
	w := g.w
	z := g.zoom
	// shake is kept gentle: capped and scaled down
	sh := math.Min(g.shake, 5) * 0.4
	if !g.set.Shake {
		sh = 0
	}
	ox := math.Round((rand.Float64() - 0.5) * sh * 2)
	oy := math.Round((rand.Float64() - 0.5) * sh * 2)
	cx, cy := g.camX+ox/z, g.camY+oy/z
	for x := 0; x <= fbW+1; x++ {
		colIdx[x] = int(math.Floor(cx + (float64(x-1)-float64(fbW)/2)/z))
	}
	for y := 0; y <= fbH+1; y++ {
		rowIdx[y] = int(math.Floor(cy + (float64(y-1)-float64(fbH)/2)/z))
	}
	// colIdx[x+1] is the cell of screen pixel x
	outline := z >= 2
	bevel := z >= 4
	grain := z >= 4
	edge := maxi(1, int(z)/4)
	zi := int(z)
	var sub [64]int
	for k := range sub {
		sub[k] = minI(7, k*8/maxi(1, zi))
	}
	isOpen := func(x, y int) bool {
		if x < 0 || y < 0 || x >= w.W || y >= w.H {
			return false
		}
		i := y*w.W + x
		return w.mat[i] == EMPTY && w.rev[i] != 0
	}
	isSolid := func(x, y int) bool {
		if x < 0 || y < 0 || x >= w.W || y >= w.H {
			return true
		}
		return w.mat[y*w.W+x] != EMPTY
	}
	tglint := int(g.time * 10)
	uy := 0
	for y := 0; y < fbH; y++ {
		wy := rowIdx[y+1]
		row := fb[y*fbW : (y+1)*fbW]
		if rowIdx[y] != wy {
			uy = 0
		} else {
			uy++
		}
		if wy < 0 || wy >= w.H {
			for x := range row {
				row[x] = 0x080808
			}
			continue
		}
		top := rowIdx[y] != wy
		bot := rowIdx[y+2] != wy
		base := wy * w.W
		ux, lastWx := 0, -99
		var c0, cHi, cLo, cTop, cBot, cSide, cBg, cEdgeHi, cEdgeLo, cL, cD, cA uint32
		var det *[8]string
		var flipX, flipY, cracked, corners bool
		var shift int
		var oU, oD, oL, oR, solid, nearRock bool
		var m uint8
		var i int
		for x := 0; x < fbW; x++ {
			wx := colIdx[x+1]
			if wx < 0 || wx >= w.W {
				row[x] = 0x080808
				lastWx = -99
				continue
			}
			if wx != lastWx {
				// new cell: work out its colours and open sides once
				lastWx, ux = wx, 0
				i = base + wx
				m = w.mat[i]
				c0 = w.col[i]
				solid = m != EMPTY && w.rev[i] != 0
				if solid {
					if mats[m].special && (tglint+int(w.noise[i]))%9 == 0 {
						c0 = mix(c0, w.tex[m][0], 0.6)
					}
					if m == WATER && (int(g.time*4)+wx+wy*3)%7 == 0 {
						c0 = w.tex[m][0] // ripples run across the water
					}
					oU, oD, oL, oR = isOpen(wx, wy-1), isOpen(wx, wy+1), isOpen(wx-1, wy), isOpen(wx+1, wy)
					corners = (oU || oD) && (oL || oR)
					cHi, cLo = shade(c0, 9), shade(c0, -9)
					cTop, cBot, cSide = mix(c0, cWhite, 0.3), scaleC(c0, 0.6), scaleC(c0, 0.78)
					cEdgeHi, cEdgeLo = shade(c0, 12), scaleC(c0, 0.86)
					det = &detailPat[matDetail[m]]
					nz := w.noise[i]
					flipX, flipY = nz&4 != 0, nz&8 != 0
					shift = 0
					if matDetail[m] == DET_LIQUID {
						shift = int(g.time*3) + wx
					}
					cL, cD, cA = mix(c0, w.tex[m][0], 0.55), scaleC(c0, 0.72), w.tex[m][0]
					cracked = false
					if mh := mats[m].hp * w.hpMult; mh > 0 && m != GOLDEN && float64(w.hp[i]) < mh*0.6 {
						cracked = true
					}
					cBg = w.bg
				} else if w.rev[i] != 0 && m == EMPTY && grain {
					// air next to rock is a little darker: the cave gets depth
					nearRock = isSolid(wx, wy-1) || isSolid(wx-1, wy) || isSolid(wx+1, wy) || isSolid(wx, wy+1)
					cLo = scaleC(c0, 0.88)
				} else {
					nearRock = false
				}
			} else {
				ux++
			}
			c := c0
			if solid {
				if grain {
					// a small hand-made texture inside every pixel, mirrored per cell
					px, py := sub[ux&63], sub[uy&63]
					if flipX {
						px = 7 - px
					}
					if flipY && shift == 0 {
						py = 7 - py
					}
					switch det[py][(px+shift)&7] {
					case 'l':
						c = cL
					case 'd':
						c = cD
					case 'a':
						c = cA
					case 'h':
						c = cHi
					case 'o':
						c = cLo
					}
					if cracked && crackPat[py][px] == 'x' {
						c = scaleC(c0, 0.45)
					}
				}
				left := colIdx[x] != wx
				right := colIdx[x+2] != wx
				if bevel {
					// every pixel keeps a faint bevel so you can still count the blocks,
					// surfaces facing the cave get the real light
					if ux == 0 || uy == 0 {
						c = cEdgeHi
					} else if ux == zi-1 || uy == zi-1 {
						c = cEdgeLo
					}
					switch {
					case oU && uy < edge:
						c = cTop
					case oD && uy >= zi-edge:
						c = cBot
					case oL && ux < edge/2+1:
						c = mix(c, cTop, 0.5)
					case oR && ux >= zi-edge/2-1:
						c = cSide
					}
					// round off outer corners
					if corners && ((oU && oL && ux+uy < edge) || (oU && oR && zi-1-ux+uy < edge) ||
						(oD && oL && ux+zi-1-uy < edge) || (oD && oR && 2*zi-2-ux-uy < edge)) {
						c = cBg
					}
				}
				if outline && c != cBg {
					if (left && oL) || (right && oR) || (top && oU) || (bot && oD) {
						c = cBlack
					}
				}
			} else if nearRock {
				c = cLo
			}
			row[x] = c
		}
	}
}

func maxi(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func (g *Game) w2s(x, y float64) (float64, float64) {
	return math.Floor((x-g.camX)*g.zoom + float64(fbW)/2), math.Floor((y-g.camY)*g.zoom + float64(fbH)/2)
}

type light struct{ x, y, r, i float64 }

// banded, dithered lighting for a retro look
func (g *Game) applyLighting(lights []light) {
	for i := range g.lm {
		g.lm[i] = 0.55
	}
	for _, l := range lights {
		r := l.r / 4
		lx, ly := l.x/4, l.y/4
		x0, x1 := clampi(int(lx-r), 0, g.lmW-1), clampi(int(lx+r), 0, g.lmW-1)
		y0, y1 := clampi(int(ly-r), 0, g.lmH-1), clampi(int(ly+r), 0, g.lmH-1)
		for y := y0; y <= y1; y++ {
			for x := x0; x <= x1; x++ {
				dx, dy := float64(x)+0.5-lx, float64(y)+0.5-ly
				d := math.Sqrt(dx*dx+dy*dy) / r
				if d < 1 {
					g.lm[y*g.lmW+x] += float32(l.i * (1 - d))
				}
			}
		}
	}
	// the bands only ever darken to 50% or 75%: done with bit masks instead
	// of a float multiply per colour channel
	for y := 0; y < fbH; y++ {
		lrow := (y >> 2) * g.lmW
		row := fb[y*fbW : y*fbW+fbW]
		vrow := g.vign[y*fbW : y*fbW+fbW]
		for x := range row {
			f := g.lm[lrow+(x>>2)] * vrow[x]
			if f >= 0.925 {
				continue
			}
			c := row[x]
			if f < 0.675 {
				row[x] = c >> 1 & 0x7f7f7f
			} else {
				row[x] = c>>1&0x7f7f7f + c>>2&0x3f3f3f
			}
		}
	}
}

func (g *Game) renderPlay() {
	g.prepBuffers()
	g.renderWorld()
	w := g.w
	z := g.zoom
	var lights []light
	lsx, lsy := g.w2s(g.lx, g.ly)
	lights = append(lights, light{lsx, lsy, 70 + 6*z, 0.75})
	for _, b := range g.balls {
		sx, sy := g.w2s(b.x, b.y)
		lights = append(lights, light{sx, sy, 20 + 5*z, 0.5})
	}
	for _, r := range g.rings {
		sx, sy := g.w2s(r.x, r.y)
		lights = append(lights, light{sx, sy, r.r * z * 3, 0.8 * r.life / r.max})
	}
	for _, p := range g.projs {
		sx, sy := g.w2s(p.x, p.y)
		lights = append(lights, light{sx, sy, 3 * z, 0.5})
	}
	if tx, ty, ok := g.target(); ok {
		sx, sy := g.w2s(tx, ty)
		if ix, iy := int(tx), int(ty); w.in(ix, iy) && w.rev[w.idx(ix, iy)] != 0 {
			lights = append(lights, light{sx, sy, 12 * z, 0.7})
		}
	}
	g.applyLighting(lights)

	// exit portal
	if (g.door.obj == OBJ_EXIT || g.door.obj == OBJ_ESCAPE || g.door.obj == OBJ_RISE) && w.rev[w.idx(w.ex, w.ey)] != 0 {
		g.drawPortal(g.w2s(float64(w.ex)+0.5, float64(w.ey)+0.5))
	}
	// particles
	for _, p := range g.parts {
		sx, sy := g.w2s(p.x, p.y)
		t := 1 - p.life/p.max
		sz := int(math.Max(1, math.Round(p.size*z/8)))
		fillRect(int(sx)-sz/2, int(sy)-sz/2, sz, sz, mix(p.c, p.c2, t))
	}
	// rings
	for _, r := range g.rings {
		sx, sy := g.w2s(r.x, r.y)
		t := 1 - r.life/r.max
		rad := r.r * z * (0.3 + t)
		switch r.kind {
		case 0: // explosion fireball
			if t < 0.12 {
				fillCircle(sx, sy, rad*1.1, cWhite)
			} else if t < 0.55 {
				fillCircle(sx, sy, rad, cOrange)
				fillCircle(sx, sy, rad*0.65, cYellow)
				fillCircle(sx, sy, rad*0.3, cWhite)
			}
			g.ringLine(sx, sy, rad*1.25, mix(cYellow, cRedL, t), 3)
		case 2: // frost
			g.ringLine(sx, sy, rad, mix(cWhite, 0x9fe4ff, t), 2)
			for k := 0; k < 6; k++ {
				a := float64(k) * 1.047
				fillRect(int(sx+math.Cos(a)*rad)-1, int(sy+math.Sin(a)*rad)-1, 3, 3, cWhite)
			}
		default:
			g.ringLine(sx, sy, rad, mix(r.c, cWhite, 1-t), 2)
		}
	}
	// lines (bolts, beams)
	for _, l := range g.lines {
		flick := l.w
		if l.w > 1 && rand.Intn(3) == 0 {
			flick--
		}
		for k := 0; k+3 < len(l.pts); k += 2 {
			x0, y0 := g.w2s(l.pts[k], l.pts[k+1])
			x1, y1 := g.w2s(l.pts[k+2], l.pts[k+3])
			thick(int(x0), int(y0), int(x1), int(y1), flick+2, cBlack)
			thick(int(x0), int(y0), int(x1), int(y1), flick+1, l.c)
			line(int(x0), int(y0), int(x1), int(y1), l.c2)
		}
	}
	// projectiles
	for _, p := range g.projs {
		sx, sy := g.w2s(p.x, p.y)
		r := math.Max(2, z*0.45)
		if p.hom > 0 {
			tx, ty := g.w2s(p.x-p.vx*0.06, p.y-p.vy*0.06)
			thick(int(tx), int(ty), int(sx), int(sy), 2, p.c2)
		}
		fillCircle(sx, sy, r+1, cBlack)
		if p.bounce > 0 {
			fillRect(int(sx-r), int(sy-r), int(r*2), int(r*2), p.c2)
		} else {
			fillCircle(sx, sy, r, p.c2)
		}
		fillCircle(sx-r*0.2, sy-r*0.2, r*0.55, p.c1)
	}
	// telegraphed impact zones
	for _, h := range g.hazards {
		sx, sy := g.w2s(h.x, h.y)
		rad := h.r * z
		f := 1 - h.t/h.max
		c := h.c
		if int(h.t*(6+10*f))%2 == 0 {
			c = cYellow
		}
		g.ringLine(sx, sy, rad, c, 2)
		g.ringLine(sx, sy, rad*f, c, 1)
		line(int(sx-rad*0.4), int(sy), int(sx+rad*0.4), int(sy), c)
		line(int(sx), int(sy-rad*0.4), int(sx), int(sy+rad*0.4), c)
	}
	// boss
	if g.boss != nil && !g.boss.dead {
		g.drawBoss()
	}
	// slingshot aim line (only while right-dragging)
	if g.aiming {
		if a, p, ok := g.slingAim(); ok {
			c := g.selColor()
			ln := 6 + 10*(p-1)/0.6
			for t := 1.5; t < ln; t += 1.2 {
				px, py := g.w2s(g.lx+math.Cos(a)*t, g.ly+math.Sin(a)*t)
				s := int(math.Max(2, z*0.3))
				fillRect(int(px)-s/2-1, int(py)-s/2-1, s+2, s+2, cBlack)
				fillRect(int(px)-s/2, int(py)-s/2, s, s, c)
			}
			// pull indicator: little elastic towards the mouse
			line(int(lsx), int(lsy), in.mx, in.my, scaleC(c, 0.5))
		}
	}
	g.drawPlayer(lsx, lsy)
	// balls
	g.drawFalls()
	g.drawPortals()
	g.drawDrill()
	g.drawGoal3()
	g.drawLavaLine()
	for _, b := range g.balls {
		g.drawBall(b)
	}
	g.drawEnemies()
	g.drawTraps()
	g.drawGhost()
	g.drawFloats()
	// objective pointer
	if tx, ty, ok := g.target(); ok {
		gsx, gsy := g.w2s(tx, ty)
		if gsx < 0 || gsy < 0 || gsx >= float64(fbW) || gsy >= float64(fbH) {
			dx, dy := gsx-float64(fbW)/2, gsy-float64(fbH)/2
			ang := math.Atan2(dy, dx)
			ex := clampf(float64(fbW)/2+math.Cos(ang)*float64(fbW), 176, float64(fbW)-140)
			ey := clampf(float64(fbH)/2+math.Sin(ang)*float64(fbH), 104, float64(fbH)-84)
			rot := 0
			switch {
			case math.Abs(dx) > math.Abs(dy) && dx > 0:
				rot = 3
			case math.Abs(dx) > math.Abs(dy):
				rot = 1
			case dy < 0:
				rot = 2
			}
			bob := int(math.Sin(g.time*6) * 2)
			drawSprite(int(ex)-7, int(ey)-7+bob, sprArrow, 2, rot)
		}
	}
	g.drawDarkness()
	g.drawDarkThreats()
	if g.hurtFlash > 0 && int(g.time*20)%2 == 0 {
		rectLine(0, 0, fbW, fbH, cRedL)
		rectLine(1, 1, fbW-2, fbH-2, cRedL)
	}
	g.drawHeat()
	g.renderHUD()
	g.drawBossIntro()
}

func thick(x0, y0, x1, y1, w int, c uint32) {
	for o := 0; o < w; o++ {
		d := o - w/2
		line(x0+d, y0, x1+d, y1, c)
		line(x0, y0+d, x1, y1+d, c)
	}
}

func (g *Game) ringLine(sx, sy, rad float64, c uint32, w int) {
	for a := 0.0; a < 6.283; a += 1.0 / math.Max(rad, 2) {
		fillRect(int(sx+math.Cos(a)*rad)-w/2, int(sy+math.Sin(a)*rad)-w/2, w, w, c)
	}
}

func fillEllipse(cx, cy, rx, ry float64, c uint32) {
	for y := int(cy - ry - 1); y <= int(cy+ry+1); y++ {
		for x := int(cx - rx - 1); x <= int(cx+rx+1); x++ {
			dx, dy := (float64(x)+0.5-cx)/rx, (float64(y)+0.5-cy)/ry
			if dx*dx+dy*dy <= 1 {
				pset(x, y, c)
			}
		}
	}
}

func (g *Game) drawBall(b *Ball) {
	z := g.zoom
	sx, sy := g.w2s(b.x, b.y)
	c := b.v.look.c1
	if b.t == B_PRISM {
		c = ballColor(B_PRISM, g.time+b.age)
	}
	br := math.Max(2, z*0.75)
	if b.ck != CK_NONE {
		g.drawChild(b, sx, sy, br)
		return
	}
	if b.scale > 0 {
		br *= b.scale
	}
	if b.maxAge-b.age < 1 && int(g.time*14)%2 == 0 {
		return
	}
	// afterimage trail
	for k := 0; k < b.tn; k++ {
		idx := (b.ti - b.tn + k + len(b.trail)) % len(b.trail)
		p := b.trail[idx]
		f := float64(k+1) / float64(b.tn+1)
		tx, ty := g.w2s(p[0], p[1])
		if b.t == B_GHOST {
			if k%2 == 0 {
				fillCircle(tx, ty, br*f, scaleC(c, 0.35*f))
			}
			continue
		}
		if k >= b.tn-5 {
			fillCircle(tx, ty, br*(0.25+0.55*f), scaleC(c, 0.15+0.45*f))
		}
	}
	switch b.t {
	case B_VOID:
		rr := (1.6 + 0.45*float64(b.lvl)) * z
		pulse := 1 + 0.08*math.Sin(g.time*10)
		fillCircle(sx, sy, rr*0.55*pulse+2, cPurple)
		fillCircle(sx, sy, rr*0.55*pulse+1, cPink)
		fillCircle(sx, sy, rr*0.55*pulse, 0x050008)
		for k := 0; k < 3; k++ {
			a := g.time*4 + float64(k)*2.09
			pset(int(sx+math.Cos(a)*rr*0.3), int(sy+math.Sin(a)*rr*0.3), cPink)
		}
		return
	case B_GHOST:
		r := int(br)
		for dy := -r; dy <= r; dy++ {
			for dx := -r; dx <= r; dx++ {
				if dx*dx+dy*dy <= r*r && (dx+dy+int(g.time*10))%2 == 0 {
					pset(int(sx)+dx, int(sy)+dy, c)
				}
			}
		}
		fillRect(int(sx)-r/2, int(sy)-1, 2, 2, cBlack)
		fillRect(int(sx)+r/2-1, int(sy)-1, 2, 2, cBlack)
		return
	case B_LIGHT:
		if int(g.time*20)%3 == 0 {
			c = cWhite
		}
	case B_SPLIT:
		if b.share > 0 {
			br *= math.Max(0.35, math.Sqrt(b.share))
		}
		br *= 1 + 0.08*math.Sin(g.time*12+b.age*3)
	case B_BOMB:
		if b.charges <= 1 && int(g.time*10)%2 == 0 {
			c = cWhite
		}
	}
	// squash & stretch
	rx, ry := br, br
	if b.squash > 0 {
		if b.sqAxis == 0 {
			rx, ry = br*(1-b.squash*0.5), br*(1+b.squash*0.35)
		} else {
			rx, ry = br*(1+b.squash*0.35), br*(1-b.squash*0.5)
		}
	}
	if b.squash < 0.15 {
		// the ball's own texture
		drawBallTex(sx, sy, br, b.v, g.time+b.age)
	} else {
		fillEllipse(sx, sy, rx+1, ry+1, cBlack)
		fillEllipse(sx, sy, rx, ry, scaleC(c, 0.6))
		fillEllipse(sx-rx*0.15, sy-ry*0.15, rx*0.78, ry*0.78, c)
		hs := int(math.Max(1, br/3))
		fillRect(int(sx-rx*0.45), int(sy-ry*0.5), hs, hs, cWhite)
	}
	if newTypeOf[b.t] != nil {
		g.drawNewExtra(b, sx, sy, br)
	}
	switch b.t {
	case B_DIR:
		a := math.Atan2(b.vy, b.vx)
		for k := 0; k < 3; k++ {
			px, py := sx+math.Cos(a)*(br*0.2+float64(k)), sy+math.Sin(a)*(br*0.2+float64(k))
			pset(int(px), int(py), cWhite)
		}
	case B_BOMB:
		fillRect(int(sx)-1, int(sy-ry)-3, 2, 3, cBlack)
		if int(g.time*16)%2 == 0 {
			fillRect(int(sx)-1, int(sy-ry)-5, 3, 3, cYellow)
		} else {
			fillRect(int(sx), int(sy-ry)-5, 2, 2, cWhite)
		}
	case B_DRILL:
		for k := 0; k < 6; k++ {
			a := b.spin*1.5 + float64(k)*1.047
			px, py := sx+math.Cos(a)*(br+1), sy+math.Sin(a)*(br+1)
			fillRect(int(px)-1, int(py)-1, 2, 2, cWhite)
		}
	case B_FROST:
		for k := 0; k < 3; k++ {
			a := g.time*3 + float64(k)*2.09
			fillRect(int(sx+math.Cos(a)*(br+3))-1, int(sy+math.Sin(a)*(br+3))-1, 2, 2, cWhite)
		}
	case B_LIGHT:
		for k := 0; k < 2; k++ {
			a := rand.Float64() * 6.283
			line(int(sx), int(sy), int(sx+math.Cos(a)*(br+4)), int(sy+math.Sin(a)*(br+4)), cWhite)
		}
	}
}

func (g *Game) drawPortal(sx, sy float64) {
	z := g.zoom
	r := 3.2 * z
	for k := 3; k >= 0; k-- {
		rr := r * (1 - float64(k)*0.2)
		c := []uint32{cWhite, 0x9fe4ff, cTeal, cTealD}[k]
		fillEllipse(sx, sy, rr*0.7, rr, c)
	}
	fillEllipse(sx, sy, r*0.35, r*0.55, 0x0a1a20)
	for k := 0; k < 8; k++ {
		a := g.time*2 + float64(k)*0.785
		rr := r * (0.9 + 0.15*math.Sin(g.time*5+float64(k)))
		fillRect(int(sx+math.Cos(a)*rr*0.75)-1, int(sy+math.Sin(a)*rr)-1, 3, 3, cWhite)
	}
	if rand.Float64() < 0.3 && len(g.parts) < 1500 {
		g.parts = append(g.parts, Part{float64(g.w.ex) + 0.5 + (rand.Float64()-0.5)*4, float64(g.w.ey) + 3, 0, -6, 0.8, 0.8, -2, 2, cWhite, cTeal})
	}
}

func (g *Game) renderHUD() {
	w := g.w
	b := biomes[g.bi]
	oi := objInfo[g.door.obj]
	// ---- top status bar ----
	box(3, 3, fbW-6, 44, 0)
	drawText(11, 9, "PUNKTE", cGrey3, 1)
	drawText(11, 21, hudScore(g.score), cWhite, 2)
	// combo multiplier
	mc := uint32(cWhite)
	switch {
	case g.mult >= 4:
		mc = cRedL
	case g.mult >= 3:
		mc = cOrange
	case g.mult >= 2:
		mc = cYellow
	}
	drawText(106, 9, "KOMBO", cGrey3, 1)
	drawText(106, 21, fmt.Sprintf("x%.1f", g.mult), mc, 2)
	if g.comboN > 0 {
		f := clampf((g.mult-g.mods.startMult)/math.Max(0.1, g.mods.maxMult-g.mods.startMult), 0, 1)
		fillRect(106, 38, int(52*f), 2, mc)
	}
	if inRect(in.mx, in.my, 100, 3, 66, 44) {
		defer g.tooltip(in.mx+10, in.my+12, "KOMBO-MULTIPLIKATOR", fmt.Sprintf("Aktuell x%.1f, Maximum x%.1f. Alle Punkte werden damit multipliziert.\nSteigt, je mehr Pixel du in kurzer Zeit zerstörst: viele Kugeln gleichzeitig, Explosionen, Gift, Feuer, Ketten. Fällt bei Pause langsam ab.", g.mult, g.mods.maxMult), cYellow)
	}
	if inRect(in.mx, in.my, 3, 3, 96, 44) {
		defer g.tooltip(in.mx+10, in.my+12, "PUNKTE", "Jeder zerstörte Pixel bringt Punkte (Materialwert x Kombo). Erz, Kristall und Nester sind besonders viel wert.", cWhite)
	}
	// objective
	ox := 172
	ow := fbW - 172 - 150
	drawText(ox, 9, "ZIEL:", cGrey3, 1)
	drawText(ox+34, 9, clip(oi.name, ow-34), oi.col, 1)
	if g.door.elite {
		drawText(ox+ow-textW("ELITE", 1), 9, "ELITE", cRedL, 1)
	}
	prog, txt := g.objProgress()
	segBar(ox+2, 22, ow-4, 5, prog, oi.col, 0)
	if txt != "" {
		drawText(ox, 33, clip(txt, ow), cWhite, 1)
	}
	// level / hearts / splitters
	rx := fbW - 144
	drawText(rx, 9, g.stageName(), cWhite, 1)
	drawText(rx, 20, clip(b.name, 136), b.accent, 1)
	if g.maxHearts <= 8 {
		for k := 0; k < g.maxHearts; k++ {
			s := sprHeart
			if k >= g.hearts {
				s = sprHeartE
			}
			drawSprite(rx+k*9, 32, s, 1, 0)
		}
	} else {
		// many hearts: one heart with a counter
		drawSprite(rx, 32, sprHeart, 1, 0)
		drawText(rx+11, 33, fmt.Sprintf("%d / %d", g.hearts, g.maxHearts), cRedL, 1)
	}
	sp := fmt.Sprint(g.splitters)
	drawText(fbW-12-textW(sp, 1), 33, sp, cPink, 1)
	drawSprite(fbW-24-textW(sp, 1), 32, sprGem, 1, 0)

	// ---- boss bar ----
	ty0 := 54
	if bo := g.boss; bo != nil && !bo.dead {
		d := bossDefs[bo.kind]
		bw := minI(300, fbW-300)
		bx := fbW/2 - bw/2
		guarded := bo.arch == A_HANDS || bo.arch == A_CORE || bo.arch == A_TWINS || bo.arch == A_PLANT
		title := g.bossName(g.boss)
		if bo.ult {
			title = "ULTIMATIV: " + d.name
		}
		tcol := d.col2
		if lum(tcol) < 0.3 {
			tcol = cWhite
		}
		boxT(bx-10, 56, bw+20, 30+boolI(guarded)*8, title, tcol)
		segBar(bx, 66, bw-40, 6, clampf(bo.hp/bo.max, 0, 1), cRedL, 0)
		ts := fmt.Sprintf("%d:%02d", int(math.Max(0, bo.timeLeft))/60, int(math.Max(0, bo.timeLeft))%60)
		tc := uint32(cWhite)
		if bo.rage {
			ts, tc = "WUT!", cRedL
		} else if bo.timeLeft < 20 && int(g.time*4)%2 == 0 {
			tc = cRedL
		}
		drawText(bx+bw-32, 66, ts, tc, 1)
		if guarded && len(bo.segs) > 0 {
			pw := (bw - 40) / len(bo.segs)
			for i, s := range bo.segs {
				f := 0.0
				if s.alive {
					f = s.hp / s.max
				}
				segBar(bx+i*pw+2, 77, pw-6, 2, f, tcol, 0)
			}
		}
		// active boss effects
		var fx []string
		for _, e := range []struct {
			on bool
			t  string
		}{{bo.shieldT > 0, "SCHILD"}, {bo.mirrorT > 0, "SPIEGEL"}, {bo.healT > 0, "HEILT"}, {bo.enrageT > 0, "BLUTRAUSCH"},
			{bo.freezeT > 0, "KUGELN VERLANGSAMT"}, {bo.pullT > 0, "SOG"}, {bo.holeT > 0, "SCHWARZES LOCH"}, {bo.darkT > 0, "FINSTERNIS"}} {
			if e.on {
				fx = append(fx, e.t)
			}
		}
		yb := 56 + 30 + boolI(guarded)*8 + 3
		if len(fx) > 0 {
			t := strings.Join(fx, " · ")
			drawTextC(fbW/2, yb, t, cYellow, 1)
			yb += 11
		}
		// ultimate warning banner
		if bo.castA >= 0 && isUlt(bo.castA) {
			t := "!! " + strings.ToUpper(abilDefs[bo.castA].name) + " !!"
			c := uint32(cRedL)
			if int(bo.castT*8)%2 == 0 {
				c = cYellow
			}
			tw := textW(t, 2) + 24
			box(fbW/2-tw/2, yb, tw, 30, c)
			drawTextC(fbW/2, yb+5, t, c, 2)
			segBar(fbW/2-tw/2+8, yb+22, tw-16, 2, clampf(bo.castT/bo.castMax, 0, 1), c, 0)
			drawTextC(fbW/2, yb+34, abilDefs[bo.castA].desc, cWhite, 1)
		}
		ty0 = 96
	}

	// ---- minimap ----
	mx, my, mw, mh := g.minimapRect()
	boxT(mx-5, my-5, mw+10, mh+10, "KARTE", cGrey3)
	for yy := 0; yy < mh; yy++ {
		wy := yy * w.H / mh
		for xx := 0; xx < mw; xx++ {
			wx := xx * w.W / mw
			i := wy*w.W + wx
			c := w.col[i]
			if w.mat[i] == CORRUPT && g.corrOn {
				c = cPurple
			}
			pset(mx+xx, my+yy, c)
		}
	}
	vx0, vy0 := g.screenToWorld(0, 0)
	vx1, vy1 := g.screenToWorld(fbW, fbH)
	rx2, ry2 := mx+int(vx0*float64(mw)/float64(w.W)), my+int(vy0*float64(mh)/float64(w.H))
	rwid, rh := int((vx1-vx0)*float64(mw)/float64(w.W)), int((vy1-vy0)*float64(mh)/float64(w.H))
	// keep the view frame inside the minimap when zoomed far out
	ex, ey := minI(rx2+rwid, mx+mw-1), minI(ry2+rh, my+mh-1)
	rx2, ry2 = maxi(rx2, mx), maxi(ry2, my)
	if ex > rx2 && ey > ry2 {
		rectLine(rx2, ry2, ex-rx2, ey-ry2, cWhite)
	}
	if tx, ty, ok := g.target(); ok {
		gx, gy := mx+int(tx)*mw/w.W, my+int(ty)*mh/w.H
		fillRect(gx-2, gy-2, 5, 5, cBlack)
		if int(g.time*3)%2 == 0 {
			fillRect(gx-1, gy-1, 3, 3, oi.col)
		}
	}
	fillRect(mx+int(g.lx)*mw/w.W-1, my+int(g.ly)*mh/w.H-1, 3, 3, cWhite)

	// ---- active bonus effects & corruption ----
	by := 54
	for k := 0; k < NBON; k++ {
		if g.bonus[k] <= 0 {
			continue
		}
		bi := bonusInfo[k]
		boxT(5, by+4, 150, 20, bi.name, bi.col)
		drawText(12, by+10, clip(bi.desc, 136), cWhite, 1)
		segBar(12, by+19, 136, 1, clampf(g.bonus[k]/40, 0, 1), bi.col, 0)
		by += 28
	}
	if g.door.obj != OBJ_BOSS && (g.corrOn || g.corrStart < 1e8) {
		if !g.corrOn {
			drawText(8, by+4, fmt.Sprintf("Fäulnis in %.0fs", math.Max(0, g.corrStart-g.time)), cGrey2, 1)
		} else {
			drawText(8, by+4, fmt.Sprintf("Fäulnis: %d", g.corrN), cPink, 1)
		}
		by += 11
	}
	if m := g.door.mod; m > 0 {
		drawText(8, by+4, modInfo[m].name, modInfo[m].col, 1)
		by += 11
	}
	if g.evGold > 0 {
		drawText(8, by+4, fmt.Sprintf("Goldrausch: %.0fs", g.evGold), cYellow, 1)
		by += 11
	}
	if g.bannerEvT > 0 {
		bc := g.bannerCol
		if bc == 0 {
			bc = cWhite
		}
		drawTextC(fbW/2+2, 122, g.bannerEv, cBlack, 3)
		drawTextC(fbW/2, 120, g.bannerEv, bc, 3)
	}
	if n := g.negCache; n > 0 {
		drawSprite(8, by+3, sprSkull, 1, 0)
		drawText(18, by+4, fmt.Sprintf("%d Nachteile", n), cRedL, 1)
	}

	// ---- ball bar ----
	hx, hy := hotbarX(), hotbarY()
	g.drawResonances(hx-8, hotbarBoxY()-14)
	box(hx-8, hotbarBoxY(), hotbarW()+16, 50, 0)
	if g.sel < len(g.loadout) {
		sl := g.loadout[g.sel]
		nm := sl.v.name
		if sl.evo {
			nm = evoName[slotBase(sl)] + " (" + sl.v.name + ")"
		}
		g.drawClip(hx+maxSlots*(slotS+slotG)+4, hy+2, nm, hotbarW()-maxSlots*(slotS+slotG)-4, rarInfo[sl.v.rarity].col)
		drawText(hx+maxSlots*(slotS+slotG)+4, hy+12, fmt.Sprintf("Stufe %d  ·  %s", sl.lvl, rarInfo[sl.v.rarity].name), cGrey3, 1)
	}
	cnt := fmt.Sprintf("KUGELN %d/%d", g.rootBalls(), g.maxBalls())
	drawText(hx+maxSlots*(slotS+slotG)+4, hy+24, cnt, cWhite, 1)
	dxp := hx + maxSlots*(slotS+slotG) + 4 + textW(cnt, 1) + 10
	dc := uint32(cTeal)
	if g.dashCD > 0 {
		dc = cGrey2
	}
	drawText(dxp, hy+24, "DASH", dc, 1)
	segBar(dxp, hy+33, textW("DASH", 1), 1, clampf(1-g.dashCD/plDashCD, 0, 1), dc, 0)
	hov := -1
	if g.uiHit() == uiHotbar {
		hov = g.slotAt(in.mx, in.my)
	}
	for t := 0; t < maxSlots; t++ {
		sx := hx + t*(slotS+slotG)
		sy := hy
		bc := uint32(cGrey2)
		if t == g.sel {
			bc = cYellow
		} else if t == hov {
			bc = cWhite
		}
		fillRect(sx-1, sy-1, slotS+2, slotS+2, bc)
		fillRect(sx, sy, slotS, slotS, 0x101010)
		drawText(sx+2, sy+2, fmt.Sprint(t+1), cGrey2, 1)
		if t >= len(g.loadout) {
			continue
		}
		sl := g.loadout[t]
		rc := rarInfo[sl.v.rarity].col
		fillRect(sx, sy+slotS-2, slotS, 2, rc)
		drawBallTex(float64(sx)+13, float64(sy)+12, 7, sl.v, g.time)
		if sl.v.neg > 0 {
			fillRect(sx+slotS-5, sy+2, 3, 3, cRedL)
		}
		for l := 0; l < sl.lvl; l++ {
			fillRect(sx+3+l*4, sy+slotS-6, 3, 2, cYellow)
		}
		if t == g.sel {
			cursor(sx+slotS/2-2, sy-8, cYellow)
		}
	}
	if hov >= 0 && hov < len(g.loadout) {
		v := g.loadout[hov].v
		d := rarInfo[v.rarity].name + " · Stufe " + fmt.Sprint(g.loadout[hov].lvl) + "\n" + v.desc()
		if v.base == B_PARIA {
			d += fmt.Sprintf("\nAktuell: %d Nachteile/Läuterungen = +%d%% Schaden", g.parCache, g.parCache*30)
		}
		g.tooltip(hx+hov*(slotS+slotG), hotbarBoxY()-6, v.name+"  ["+fmt.Sprint(hov+1)+"]", d, rarInfo[v.rarity].col)
	}
	// ---- level banner ----
	if g.banner > 0 && (g.boss == nil || g.boss.intro <= 0) && (g.banner > 0.4 || int(g.banner*20)%2 == 0) {
		t1 := fmt.Sprintf("STUFE %d", g.floor)
		t2 := oi.goal
		if pr, tx := g.objProgress(); tx != "" && g.door.obj >= OBJ_POINTS {
			_ = pr
			t2 += ": " + tx
		}
		if g.door.obj == OBJ_BOSS {
			t1 = bossDefs[g.boss.kind].name
			t2 = fmt.Sprintf("ist erwacht! Besiege ihn in %.0f Sekunden", g.boss.timeLeft)
		}
		t3 := ""
		if g.door.obj != OBJ_BOSS {
			pv := fmt.Sprintf("%.1f", g.depthV)
			if g.depthV >= 1000 {
				pv = fmtNum(g.depthV)
			}
			t3 = fmt.Sprintf("Feld %dx%d  ·  %s Pixel  ·  Pixelwert x", g.w.W, g.w.H, fmtNum(float64(g.levelPixels()))) + pv
			if g.w.shape > 0 {
				t3 = shapeNames[g.w.shape] + "  ·  " + t3
			}
		}
		t4 := ""
		if g.door.obj != OBJ_BOSS && g.door.obj != OBJ_TUTORIAL && g.bi < len(biomeRule) {
			t4 = biomes[g.bi].name + ": " + biomeRule[g.bi]
		}
		// compact, readable banner near the top: a coloured name, then the
		// effect in light grey, one effect per line
		type bl struct {
			lab, s string
			c      uint32
		}
		var lines []bl
		maxW := mini2(fbW-60, 420)
		add := func(lab, s string, c uint32) {
			for i, l := range wrap(lab+s, maxW, 1) {
				if i == 0 && lab != "" {
					lines = append(lines, bl{lab, l[len(lab):], c})
				} else {
					lines = append(lines, bl{"", l, c})
				}
			}
		}
		if g.door.obj == OBJ_BOSS {
			add("", t2, 0xe8e8e8)
		} else {
			add("", oi.goal, 0xe8e8e8)
		}
		if d := g.door; d.mod > 0 {
			add(modInfo[d.mod].name+": ", modInfo[d.mod].desc, readable(modInfo[d.mod].col))
		}
		if d := g.door; d.dyn > 0 {
			add(dynInfo[d.dyn].name+": ", dynInfo[d.dyn].desc, readable(dynInfo[d.dyn].col))
		}
		if t4 != "" {
			add(biomes[g.bi].name+": ", biomeRule[g.bi], readable(biomes[g.bi].accent))
		}
		bw := textW(t1, 2) + 40
		for _, l := range lines {
			bw = maxi(bw, textW(l.lab+l.s, 1)+28)
		}
		if t3 != "" {
			bw = maxi(bw, textW(t3, 1)+28)
		}
		bh := 30 + len(lines)*12
		if t3 != "" {
			bh += 12
		}
		bby := 76
		boxT(fbW/2-bw/2, bby, bw, bh, oi.name, readable(oi.col))
		drawTextC(fbW/2, bby+9, t1, cWhite, 2)
		for i, l := range lines {
			w := textW(l.lab+l.s, 1)
			x := fbW/2 - w/2
			y := bby + 27 + i*12
			if l.lab != "" {
				drawText(x, y, l.lab, l.c, 1)
				x += textW(l.lab, 1)
			}
			drawText(x, y, l.s, 0xd8d8d8, 1)
		}
		if t3 != "" {
			drawTextC(fbW/2, bby+27+len(lines)*12, t3, 0x8c8c8c, 1)
		}
		bby += bh - 60
		if g.floor == 2 && g.set.Hints {
			hint := "Tipp: Viel Zerstörung in kurzer Zeit = höhere KOMBO = mehr Punkte"
			box(fbW/2-textW(hint, 1)/2-10, bby+60, textW(hint, 1)+20, 17, 0)
			drawTextC(fbW/2, bby+65, hint, cYellow, 1)
		}
		if g.floor == 1 && g.set.Hints {
			hint := "WASD bewegen · Linksklick schießen · Rechtsklick ziehen = Schleuder · I: Inventar"
			if g.padOn {
				hint = "L-Stick bewegen · R-Stick zielen · RT/A schießen · B Dash · LB/RB Kugel · Y Inventar"
			}
			box(fbW/2-textW(hint, 1)/2-10, bby+60, textW(hint, 1)+20, 17, 0)
			drawTextC(fbW/2, bby+65, hint, cGrey3, 1)
		}
	}
	if g.tut != nil {
		g.drawTutorial()
		ty0 += 80
	}
	g.pixelInfo()
	// ---- toasts ----
	n := len(g.toasts)
	start := maxi(0, n-3)
	for k := start; k < n; k++ {
		t := g.toasts[k]
		if t.life < 0.3 && int(t.life*20)%2 == 0 {
			continue
		}
		tw := textW(t.text, 1)
		y := ty0 + (k-start)*20
		box(fbW/2-tw/2-10, y, tw+20, 17, 0)
		drawTextC(fbW/2, y+5, t.text, t.c, 1)
	}
}

// pixelInfo: hold Ctrl and hover a revealed pixel to see what it does
func (g *Game) pixelInfo() {
	if !g.held(ACT_INFO) || g.uiHit() != uiNone {
		return
	}
	w := g.w
	wx, wy := g.screenToWorld(in.mx, in.my)
	ix, iy := int(wx), int(wy)
	if !w.in(ix, iy) {
		return
	}
	i := w.idx(ix, iy)
	sx, sy := g.w2s(float64(ix), float64(iy))
	rectLine(int(sx)-1, int(sy)-1, int(g.zoom)+2, int(g.zoom)+2, cYellow)
	if w.rev[i] == 0 {
		g.tooltip(in.mx+12, in.my+12, "???", "Noch nicht freigelegt.", cGrey3)
		return
	}
	m := w.mat[i]
	if m == EMPTY {
		g.tooltip(in.mx+12, in.my+12, "Hohlraum", "Freier Raum - hier kannst du laufen und springen.", cGrey3)
		return
	}
	desc := ""
	for _, mi := range matInfo {
		if mi.m == m {
			desc = mi.desc
		}
	}
	md := mats[m]
	info := "Unzerstörbar"
	if md.hp > 0 {
		mh := md.hp * w.hpMult
		info = fmt.Sprintf("Härte %.0f/%.0f  ·  %.0f Punkte", math.Max(0, float64(w.hp[i])), mh, md.val*10*g.mult*(1+g.mods.points))
	}
	if m == GOLDEN {
		info = fmt.Sprintf("Goldader: %.0f / %.0f", math.Max(0, g.goldHP), g.goldMax)
	}
	st := ""
	if w.frozen[i] != 0 {
		st += "\nGefroren: nimmt dreifachen Schaden."
	}
	if w.poison[i] > 0 {
		st += "\nVergiftet."
	}
	if w.burn[i] > 0 {
		st += "\nBrennt."
	}
	g.tooltip(in.mx+12, in.my+12, md.name, info+"\n"+desc+st, w.tex[m][0])
}

func boolI(b bool) int {
	if b {
		return 1
	}
	return 0
}

// ---------------- path choice ----------------
func (g *Game) doorRects() [][4]int {
	n := len(g.doors)
	cw, ch := 150, 236
	gap := 16
	for cw*n+gap*(n-1) > fbW-20 {
		cw -= 10
	}
	x0 := fbW/2 - (cw*n+gap*(n-1))/2
	y0 := fbH/2 - ch/2 + 24
	var r [][4]int
	for k := 0; k < n; k++ {
		r = append(r, [4]int{x0 + k*(cw+gap), y0, cw, ch})
	}
	return r
}

func (g *Game) renderDoors() {
	if g.w != nil {
		g.renderPlay()
		blendRect(0, 0, fbW, fbH, cBlack, 0.88)
	} else {
		g.crtBackdrop()
		blendRect(0, 0, fbW, fbH, cBlack, 0.35)
	}
	next := g.floor + 1
	t := "WÄHLE DEINEN WEG"
	if next%5 == 0 {
		t = "DER BOSS WARTET"
	}
	drawBlockText(fbW/2, 14, t, 3, 0x24383c)
	sub := fmt.Sprintf("Stufe %d  ·  %s", next, g.nextBossHint(next))
	drawTextC(fbW/2, 44, sub, cWhite, 1)
	for k, r := range g.doorRects() {
		d := g.doors[k]
		oi := objInfo[d.obj]
		hov := inRect(in.mx, in.my, r[0], r[1], r[2], r[3])
		x, y, cw, ch := r[0], r[1], r[2], r[3]
		if hov {
			y -= 4
		}
		acc := scaleC(oi.col, 0.6)
		if hov {
			acc = oi.col
		}
		box(x, y, cw, ch, acc)
		// stone archway with glowing portal of the biome
		bm := biomes[d.biome]
		ax, ay, aw, ah := x+cw/2-24, y+12, 48, 58
		fillRect(ax-1, ay-1, aw+2, ah+2, cBlack)
		fillRect(ax, ay, aw, ah, cGrey2)
		for yy := 0; yy < ah; yy += 6 {
			off := (yy / 6 % 2) * 6
			for xx := -off; xx < aw; xx += 12 {
				rectLine(ax+maxi(xx, 0), ay+yy, minI(12, aw-maxi(xx, 0)), 6, cGrey1)
			}
		}
		ix, iy, iw, ih := ax+8, ay+10, aw-16, ah-10
		fillRect(ix-1, iy-1, iw+2, ih+1, cBlack)
		fillEllipse(float64(ix+iw/2), float64(iy+iw/2), float64(iw)/2, float64(iw)/2, bm.bg)
		fillRect(ix, iy+iw/2, iw, ih-iw/2, bm.bg)
		glowC := oi.col
		for yy := iy + 4; yy < iy+ih; yy += 3 {
			ww := int(float64(iw-6) * (0.5 + 0.5*math.Sin(g.ttime*3+float64(yy)*0.3)))
			fillRect(ix+iw/2-ww/2, yy, ww, 1, scaleC(glowC, 0.5))
		}
		switch d.obj {
		case OBJ_BOSS:
			drawSprite(ix+iw/2-7, iy+ih/2-6, sprSkull, 2, 0)
		case OBJ_GOLD:
			drawSprite(ix+iw/2-7, iy+ih/2-6, sprStar, 3, 0)
		case OBJ_PURGE:
			drawSprite(ix+iw/2-8, iy+ih/2-6, sprSlime, 2, 0)
		case OBJ_POINTS, OBJ_TIME, OBJ_COMBO:
			drawSprite(ix+iw/2-7, iy+ih/2-6, sprCoin, 2, 0)
		case OBJ_ORE, OBJ_RUNES:
			drawSprite(ix+iw/2-7, iy+ih/2-6, sprGem, 2, 0)
		case OBJ_CHESTS:
			drawSprite(ix+iw/2-9, iy+ih/2-6, sprChest, 2, 0)
		case OBJ_SURVIVE:
			drawSprite(ix+iw/2-8, iy+ih/2-6, sprSlime, 2, 0)
		default:
			drawSprite(ix+iw/2-7, iy+ih/2-6, sprArrow, 2, 0)
		}
		ty := y + 78
		drawTextC(x+cw/2, ty, oi.name, readable(oi.col), 1)
		if d.obj == OBJ_BOSS {
			drawTextC(x+cw/2, ty+11, bm.name, 0xc8c8c8, 1)
		} else {
			dw, dh := levelDims(g.floor + 1)
			drawTextC(x+cw/2, ty+11, fmt.Sprintf("%s · %dx%d", bm.name, dw, dh), 0xc8c8c8, 1)
		}
		// texts flow downwards, so long goals never overlap the reward
		yy := ty + 24
		for _, l := range wrap(oi.goal, cw-12, 1) {
			drawTextC(x+cw/2, yy, l, cWhite, 1)
			yy += 9
		}
		yy += 3
		fillRect(x+6, yy, cw-12, 1, cGrey1)
		yy += 6
		drawTextC(x+cw/2, yy, "Belohnung", 0xa8a8a8, 1)
		yy += 11
		ri := rewardInfo[d.reward]
		if d.obj == OBJ_MERCH {
			ri.name, ri.desc, ri.col = "Händlerbesuch", "Kaufen, verkaufen, neu würfeln", cPink
		}
		drawTextC(x+cw/2, yy, ri.name, readable(ri.col), 1)
		yy += 11
		for _, l := range wrap(ri.desc, cw-12, 1) {
			drawTextC(x+cw/2, yy, l, 0xd0d0d0, 1)
			yy += 9
		}
		if d.reward2 >= 0 {
			yy += 2
			r2 := rewardInfo[d.reward2]
			drawTextC(x+cw/2, yy, "+ "+r2.name, readable(r2.col), 1)
			yy += 11
		}
		// level rule and living cave: name and what they do, readable in the card
		for _, e := range []struct {
			on         bool
			name, desc string
			col        uint32
		}{
			{d.mod > 0, modInfo[d.mod].name, modInfo[d.mod].desc, modInfo[d.mod].col},
			{d.dyn > 0, dynInfo[d.dyn].name, dynInfo[d.dyn].desc, dynInfo[d.dyn].col},
		} {
			if !e.on {
				continue
			}
			yy += 4
			drawTextC(x+cw/2, yy, e.name, readable(e.col), 1)
			yy += 10
			for _, l := range wrap(e.desc, cw-12, 1) {
				drawTextC(x+cw/2, yy, l, 0xd0d0d0, 1)
				yy += 9
			}
		}
		if d.elite {
			fillRect(x+cw-38, y+6, 34, 11, cRed)
			rectLine(x+cw-39, y+5, 36, 13, cBlack)
			drawTextC(x+cw-21, y+8, "ELITE", cWhite, 1)
		}
		drawDoorMod(x, y, cw, d.mod)
		row := 0
		if d.mod > 0 || d.elite {
			row = 1
		}
		drawDoorDyn(x, y, cw, d.dyn, row)
		if yy < y+ch-16 {
			drawTextC(x+cw/2, y+ch-12, fmt.Sprintf("[%d]", k+1), 0x9c9c9c, 1)
		}
		if hov && in.lPress {
			g.pickDoor(k)
			return
		}
	}
	if len(g.doors) > 1 {
		drawTextC(fbW/2, fbH-16, "Elite-Ebenen und Modifikatoren sind härter, geben aber zwei Belohnungen", 0xc0c0c0, 1)
	}
}

// tooltip: if y is in lower half it is the bottom edge
func (g *Game) tooltip(x, y int, title, desc string, c uint32) {
	w := 214
	lines := wrap(desc, w-18, 1)
	h := 24 + len(lines)*9
	if y > fbH/2 {
		y -= h
	}
	x = clampi(x, 6, fbW-6-w)
	y = clampi(y, 6, fbH-6-h)
	box(x, y, w, h, c)
	drawText(x+7, y+6, clip(title, w-14), c, 1)
	lc := uint32(cGrey3)
	for k, l := range lines {
		// boons green, drawbacks red (wrapped lines keep the colour)
		if strings.HasPrefix(l, "* ") {
			lc = 0xf0d060
		} else if strings.HasPrefix(l, "+ ") {
			lc = 0x8ad870
		} else if strings.HasPrefix(l, "- ") {
			lc = 0xf07070
		} else if k == 0 {
			lc = cGrey3
		}
		drawText(x+7, y+18+k*9, l, lc, 1)
	}
}

// ---------------- menus ----------------
type button struct {
	x, y, w, h int
	label      string
}

// 8-bit menu button: framed window, blinking cursor on hover
func btn(b button, primary bool) bool {
	hov := inRect(in.mx, in.my, b.x, b.y, b.w, b.h)
	acc := uint32(0)
	if primary {
		acc = cYellow
	}
	box(b.x, b.y, b.w, b.h, acc)
	tc := uint32(cWhite)
	if hov {
		tc = cYellow
		cursor(b.x+7, b.y+(b.h-5)/2, cYellow)
	}
	drawTextC(b.x+b.w/2+2, b.y+(b.h-7)/2, b.label, tc, 1)
	if hov && in.lPress {
		playSound(sndSelect)
	}
	return hov && in.lPress
}

type Floater struct {
	x, y, vx, vy float64
	kind, col    int
}

func (g *Game) updateMenus(dt float64) {
	switch g.st {
	case ST_REWARD:
		for k := 0; k < len(g.cards); k++ {
			if in.press[0x31+k] {
				g.pickCard(k)
				return
			}
		}
		if in.press[0x58] && g.skippable() {
			g.skipCards()
			return
		}
	case ST_PAUSE:
		if in.press[0x1B] || g.pressed(ACT_PAUSE) {
			g.st = ST_PLAY
		}
	case ST_INV:
		if in.press[0x1B] || g.pressed(ACT_INV) || in.press[0x09] {
			g.st = g.invRet
		}
	case ST_HELP, ST_SHOP:
		if in.press[0x1B] {
			g.st = ST_TITLE
		}
	case ST_DOORS:
		for k := 0; k < len(g.doors); k++ {
			if in.press[0x31+k] {
				g.pickDoor(k)
				return
			}
		}
	}
	if g.pressed(ACT_MUTE) && g.st != ST_SETTINGS && g.st != ST_PROFILE { // not while typing a name
		g.toggleMute()
	}
	if len(g.floaters) == 0 {
		for k := 0; k < 16; k++ {
			a := rand.Float64() * 6.283
			s := 8 + rand.Float64()*14
			g.floaters = append(g.floaters, Floater{rand.Float64() * float64(fbW), rand.Float64() * float64(fbH), math.Cos(a) * s, math.Sin(a) * s, k % 6, rand.Intn(NB - 1)})
		}
	}
	for i := range g.floaters {
		f := &g.floaters[i]
		f.x += f.vx * dt
		f.y += f.vy * dt
		if f.x < 4 || f.x > float64(fbW-16) {
			f.vx = -f.vx
		}
		if f.y < 4 || f.y > float64(fbH-16) {
			f.vy = -f.vy
		}
	}
}

func (g *Game) render() {
	if devEnabled && g.dev.open {
		// the game below stays visible but must not react to clicks
		saved := in
		in.l, in.lPress, in.r, in.rPress, in.m, in.wheel = false, false, false, false, false, 0
		in.mx, in.my = -999, -999
		in.press = [256]bool{}
		g.renderMain()
		in = saved
		g.renderDev()
		return
	}
	g.renderMain()
	g.renderDev()
}

func (g *Game) renderMain() {
	if g.demo != nil {
		g.renderDemo()
		return
	}
	defer g.drawLockBar()
	defer g.drawPadCursor()
	defer g.drawAchPop(0)
	switch g.st {
	case ST_PLAY:
		g.renderPlay()
		if g.set.Scanlines {
			g.scanlines()
		}
	case ST_SETTINGS:
		g.renderSettings()
	case ST_REWARD:
		g.renderPlay()
		g.renderCards()
	case ST_PAUSE:
		g.renderPlay()
		g.renderPauseMenu()
	case ST_INV:
		g.renderPlay()
		g.renderPause()
	case ST_BOOK:
		g.renderBook()
	case ST_DOORS:
		g.renderDoors()
	case ST_MERCHANT:
		g.renderMerchant()
	case ST_SWAP:
		g.renderSwap()
	default:
		g.crtBackdrop()
		switch g.st {
		case ST_TITLE:
			g.renderTitle()
		case ST_SHOP:
			g.renderShop()
		case ST_HELP:
			g.renderHelp()
		case ST_OVER, ST_WIN:
			g.renderEnd()
		case ST_LB:
			g.renderLeaderboard()
		case ST_PROFILE:
			g.renderProfile()
		case ST_SLOTS:
			g.renderSlots()
		}
		g.scanlines()
	}
}

const crtBase = 0x4c6e74

func (g *Game) crtBackdrop() {
	for y := 0; y < fbH; y++ {
		row := fb[y*fbW : (y+1)*fbW]
		dy := (float64(y) - float64(fbH)/2) / float64(fbH)
		for x := range row {
			dx := (float64(x) - float64(fbW)/2) / float64(fbW)
			v := 1 - (dx*dx+dy*dy)*1.1
			row[x] = scaleC(crtBase, clampf(v, 0.55, 1))
		}
	}
	for _, f := range g.floaters {
		x, y := int(f.x), int(f.y)
		switch f.kind {
		case 0:
			drawSprite(x, y, sprCoin, 2, 0)
		case 1:
			drawSprite(x, y, sprGem, 2, 0)
		case 2:
			drawSprite(x, y, sprSkull, 2, 0)
		case 3:
			drawSprite(x, y, sprSlime, 2, 0)
		case 4:
			ballSprite(f.x+6, f.y+6, 5, ballDefs[f.col].col)
		default:
			drawSprite(x, y, sprRune, 2, 0)
		}
	}
}

func (g *Game) scanlines() {
	for y := 1; y < fbH; y += 2 {
		row := fb[y*fbW : (y+1)*fbW]
		for x, c := range row {
			row[x] = scaleC(c, 0.86)
		}
	}
}

func (g *Game) renderTitle() {
	if !g.achInit {
		g.achInit = true
		g.checkAch(EV_TICK) // unlock what older saves already earned
		for id, ok := range g.meta.Ach {
			if ok {
				steamUnlock(id)
			}
		}
	}
	if upd.state >= 1 && upd.state <= 4 || g.notesOpen || g.changelogPending() {
		// the title stays visible but inert while a popup is open
		mx, my, click := in.mx, in.my, in.lPress
		enter := in.press[0x0D]
		in.mx, in.my, in.lPress = -999, -999, false
		in.press[0x0D], in.press[0x20] = false, false
		defer func() {
			in.mx, in.my = mx, my
			if g.updModal(mx, my, click, enter) {
				return
			}
			g.renderChangelog(mx, my, click, enter)
		}()
	}
	sc := 7
	if fbW < 600 {
		sc = 5
	}
	ty := fbH/2 - 9*sc - 30
	drawBlockText(fbW/2, ty, "HOLLOW", sc, 0x24383c)
	drawBlockText(fbW/2, ty+9*sc, "SHOT", sc, 0x24383c)
	tw := textW("SHOT", sc)
	if int(g.ttime*2)%2 == 0 {
		drawSprite(fbW/2+tw/2-2, ty+9*sc+sc, sprStar, 2, 0)
	}
	by := ty + 18*sc + 10
	bw, bh := 132, 16
	x0 := fbW/2 - bw/2
	if r := g.runSaved; r != nil {
		// a stored run: continue it, or start over with the small button
		if btn(button{x0, by, bw, bh, fmt.Sprintf("WEITER (STUFE %d)", r.Floor+1)}, true) || in.press[0x0D] || in.press[0x20] {
			if !g.continueRun(r) {
				deleteRun(g)
				g.newRun()
			}
			playSound(sndPick)
			return
		}
		if smallBtn(x0+bw+6, by, 44, "NEU", cRedL, true) {
			if g.confirmNew {
				g.confirmNew = false
				g.daily, g.weekly = false, false
				g.newRun()
				playSound(sndPick)
				return
			}
			g.confirmNew = true
		}
		if g.confirmNew {
			drawText(x0+bw+56, by+4, "Nochmal klicken: Run verwerfen", cRedL, 1)
		}
	} else if g.renderCurseSel(x0-96, by); btn(button{x0, by, bw, bh, "NEUER RUN"}, true) || in.press[0x0D] || in.press[0x20] {
		if !g.meta.TutDone && g.meta.Runs == 0 {
			g.startTutorial() // very first game: learn the basics first
		} else {
			g.daily, g.weekly = false, false
			g.newRun()
		}
		playSound(sndPick)
		return
	}
	if btn(button{x0, by + 19, bw, bh, "BESTENLISTE"}, false) {
		g.openLeaderboard()
	}
	if btn(button{x0, by + 38, bw, bh, "SAMMLUNG"}, false) {
		g.openBook(BOOK_BALLS, ST_TITLE)
	}
	if btn(button{x0, by + 57, bw, bh, "SEELENSCHMIEDE"}, false) {
		g.st = ST_SHOP
	}
	if btn(button{x0, by + 76, bw, bh, "TUTORIAL"}, false) {
		g.startTutorial()
		playSound(sndPick)
		return
	}
	if btn(button{x0, by + 95, bw, bh, "EINSTELLUNGEN"}, false) {
		g.openSettings(ST_TITLE)
	}
	if btn(button{x0, by + 114, bw, bh, "BEENDEN"}, false) {
		quitGame()
	}
	drawTextC(fbW/2, by+136, fmt.Sprintf("Seelen %d  ·  Rekord Stufe %d  ·  Siege %d", g.meta.Souls, g.meta.Best, g.meta.Wins), cWhite, 1)
	drawText(6, 6, "Enter Start  ·  F11 Vollbild  ·  M Ton", 0x9fb4b8, 1)
	g.renderUpdate()
	g.renderDailyBox()
	g.renderProfileBox()
}

type metaUp struct {
	id, name, desc string
	max, base      int
	growth         float64
	cat            int
}

// Seelenschmiede categories (tabs)
var metaCats = []string{"Angriff", "Elemente & Bosse", "Kombo & Punkte", "Überleben", "Ausrüstung & Handel"}

// Seelenschmiede: permanent upgrades. Costs grow exponentially per level -
// maxing everything takes several hundred runs (see cost).
var metaUps = []metaUp{
	// Angriff
	{"power", "Wucht", "+3,5% Schaden für alle Kugeln", 20, 15, 1.18, 0},
	{"rate", "Schnellfeuer", "+4% Feuerrate", 10, 25, 1.22, 0},
	{"crit", "Scharfblick", "+2% Chance auf kritische Treffer (dreifacher Schaden)", 10, 30, 1.25, 0},
	{"multi", "Doppelschuss", "+2% Chance auf eine Extrakugel pro Schuss", 10, 35, 1.25, 0},
	{"speed", "Schwung", "+3% Kugeltempo", 10, 20, 1.22, 0},
	{"life", "Ausdauer", "+4% Haltbarkeit aller Kugeln", 15, 20, 1.2, 0},
	{"sling", "Schleuderkunst", "+6% Schaden für Schleuderschüsse (Rechtsklick)", 10, 20, 1.22, 0},
	{"brood", "Brutpflege", "+8% Schaden für Begleiter wie Splitter, Bienen und Klone", 10, 25, 1.22, 0},
	// Elemente & Bosse
	{"status", "Alchemie", "+6% Gift-, Feuer- und Froststärke", 10, 25, 1.22, 1},
	{"expl", "Sprengkunde", "+0,2 Explosionsradius", 8, 30, 1.25, 1},
	{"chain", "Blitzableiter", "+3% Chance auf Kettenblitze", 8, 35, 1.25, 1},
	{"boss", "Bossjäger", "+3% Schaden gegen Bosse", 15, 25, 1.2, 1},
	{"bosstime", "Zeitgewinn", "+4 Sekunden im Bosskampf, bevor die Raserei beginnt", 8, 40, 1.3, 1},
	{"bounty", "Kopfgeld", "+3 Splitter für jeden besiegten Boss", 10, 30, 1.22, 1},
	// Kombo & Punkte
	{"start", "Punkte-Talent", "+6% Punkte aus allem, was zerbricht", 20, 15, 1.18, 2},
	{"eff", "Kettenkünstler", "+0,15 maximaler Multiplikator", 15, 25, 1.2, 2},
	{"gain", "Anheizer", "+4% schnellerer Kombo-Aufbau", 15, 20, 1.2, 2},
	{"startm", "Frühstart", "+0,05 Start-Multiplikator jeder Ebene", 10, 35, 1.25, 2},
	{"combo", "Langer Atem", "Die Kombo verfällt langsamer", 10, 25, 1.22, 2},
	{"ore", "Erzkunde", "+6% Wert von Erz und Kristall", 10, 20, 1.2, 2},
	// Überleben
	{"heart", "Zähigkeit", "+1 Kernherz", 2, 250, 2.6, 3},
	{"invuln", "Schutzschimmer", "+0,2 s Unverwundbarkeit nach Treffern", 5, 60, 1.35, 3},
	{"revive", "Zweite Chance", "Einmal pro Run nach dem letzten Herz mit 1 Herz weiter", 1, 900, 1, 3},
	{"dash", "Sprinter", "Dein Dash lädt 6% schneller", 8, 25, 1.25, 3},
	{"move", "Leichtfuß", "+3% Lauf- und Fluggeschwindigkeit", 8, 20, 1.25, 3},
	{"purge", "Reinheit", "Die Fäulnis wächst 4% langsamer", 10, 25, 1.25, 3},
	{"torch", "Fackel", "+1 Sichtradius beim Graben", 6, 20, 1.35, 3},
	// Ausrüstung & Handel
	{"balls", "Kugelvorrat", "+1 Kugel gleichzeitig im Feld", 5, 100, 1.7, 4},
	{"arsenal", "Arsenal", "Starte jeden Run mit einer zusätzlichen Kugel", 2, 200, 3, 4},
	{"relic", "Startrelikt", "Starte mit einem Artefakt (seltener je Stufe)", 3, 350, 2.5, 4},
	{"luck", "Glück", "Bessere Seltenheit bei Funden und Händlern", 3, 150, 2.2, 4},
	{"split", "Splitterfund", "+1 Splitter pro abgeschlossener Ebene", 10, 20, 1.22, 4},
	{"gold", "Startkapital", "+5 Splitter zu Beginn eines Runs", 10, 15, 1.25, 4},
	{"shop", "Handelsgeschick", "Händlerpreise -3%", 10, 30, 1.25, 4},
	{"reroll", "Würfelglück", "Neu-Würfeln beim Händler kostet 1 Splitter weniger", 4, 40, 1.4, 4},
	{"souls", "Seelensammler", "+3% Seelen am Ende eines Runs", 10, 60, 1.3, 4},
}

// cost: base x2.5 and +0.12 growth on top of the table values, so maxing
// everything takes several hundred runs (about 190,000 souls)
func (u metaUp) cost(l int) int {
	return int(math.Round(float64(u.base) * 2.5 * math.Pow(u.growth+0.12, float64(l))))
}

func (g *Game) renderShop() {
	drawBlockText(fbW/2, 8, "SEELENSCHMIEDE", 2, 0x24383c)
	s := fmt.Sprintf("%d Seelen", g.meta.Souls)
	done, all := 0, 0
	for _, u := range metaUps {
		done += minI(g.meta.Up[u.id], u.max)
		all += u.max
	}
	drawSprite(fbW/2-textW(s, 1)/2-12, 32, sprSkull, 1, 0)
	drawTextC(fbW/2, 32, s, cWhite, 1)
	drawTextC(fbW/2, 42, fmt.Sprintf("Fortschritt %d/%d  ·  %d%%", done, all, done*100/maxi(all, 1)), cGrey3, 1)
	// category tabs
	tw := (fbW - 20 - 4*4) / len(metaCats)
	for c, name := range metaCats {
		x := 10 + c*(tw+4)
		cd, ca := 0, 0
		for _, u := range metaUps {
			if u.cat == c {
				cd += minI(g.meta.Up[u.id], u.max)
				ca += u.max
			}
		}
		hov := inRect(in.mx, in.my, x, 54, tw, 22)
		acc := uint32(cGrey1)
		if c == g.forgeCat {
			acc = cYellow
		} else if hov {
			acc = cWhite
		}
		box(x, 54, tw, 22, acc)
		tc := uint32(cGrey3)
		if c == g.forgeCat {
			tc = cYellow
		}
		drawTextC(x+tw/2, 58, name, tc, 1)
		segBar(x+6, 69, tw-12, 2, float64(cd)/float64(maxi(ca, 1)), cGreen, 0)
		if hov && in.lPress && c != g.forgeCat {
			g.forgeCat = c
			playSound(sndSelect)
		}
	}
	if in.press[0x09] {
		g.forgeCat = (g.forgeCat + 1) % len(metaCats)
	}
	// upgrade cards of the chosen category
	cols, gap := 3, 6
	cw := (fbW - 20 - (cols-1)*gap) / cols
	ch := 56
	k := 0
	for i := range metaUps {
		u := &metaUps[i]
		if u.cat != g.forgeCat {
			continue
		}
		x := 10 + (k%cols)*(cw+gap)
		y := 82 + (k/cols)*(ch+5)
		k++
		l := g.meta.Up[u.id]
		hov := inRect(in.mx, in.my, x, y, cw, ch)
		acc := uint32(0)
		if l >= u.max {
			acc = cGreen
		}
		if hov {
			acc = cYellow
		}
		box(x, y, cw, ch, acc)
		drawText(x+6, y+5, clip(u.name, cw-12), cWhite, 1)
		for j, ln := range wrap(u.desc, cw-12, 1) {
			if j < 2 {
				drawText(x+6, y+16+j*9, ln, cGrey3, 1)
			}
		}
		segBar(x+6, y+37, cw-12, 2, float64(minI(l, u.max))/float64(u.max), cYellow, 0)
		if l < u.max {
			c := u.cost(l)
			cc := uint32(cYellow)
			if c > g.meta.Souls {
				cc = cRedL
			}
			drawText(x+6, y+44, fmt.Sprintf("Stufe %d/%d", l, u.max), cGrey3, 1)
			cs := fmt.Sprintf("%d Seelen", c)
			drawText(x+cw-7-textW(cs, 1), y+44, cs, cc, 1)
			if hov && in.lPress {
				if c <= g.meta.Souls {
					g.meta.Souls -= c
					g.meta.Up[u.id] = l + 1
					g.saveMeta()
					g.checkAch(EV_TICK)
					playSound(sndPick)
				} else {
					playSound(sndHurt)
				}
			}
		} else {
			drawText(x+6, y+44, "MAXIMAL", cGreen, 1)
		}
	}
	drawTextC(fbW/2, fbH-46, "Klick auf ein Upgrade = kaufen  ·  Tab = nächste Kategorie", cGrey2, 1)
	if btn(button{fbW/2 - 60, fbH - 30, 120, 16, "ZURÜCK"}, true) || in.press[0x1B] {
		g.st = ST_TITLE
	}
}

func (g *Game) renderHelp() {
	drawBlockText(fbW/2, 12, "ANLEITUNG", 3, 0x24383c)
	bw := minI(fbW-24, 600)
	bx := fbW/2 - bw/2
	box(bx, 44, bw, 98, 0)
	txt := []string{
		"W/A/S/D: Figur in alle Richtungen durch freie Höhlen bewegen. Linksklick schießt zur Maus,",
		"Rechtsklick halten + ziehen = Schleuder in Gegenrichtung (Links halten = Dauerfeuer).",
		"Mittelklick: Kamera · Mausrad: Zoom · 1-3, Q/E: Kugel · I/Tab: Inventar",
		"Jeder zerstörte Pixel bringt Punkte. Viel Zerstörung in kurzer Zeit = höhere KOMBO.",
		"Zufällige Ziele: Punktejagd, Zeitdruck, Erzrausch, Runenjagd, Schatzsuche,",
		"Belagerung, Kettenmeister, Ausgang, Goldader, Säuberung. Alle 5 Ebenen ein Boss.",
		"Max. 3 Kugeln & 10 Artefakte. Splitter (pink) sammeln, beim Händler einkaufen.",
		"Bosse haben ein Zeitlimit - danach Raserei und Herzverlust alle 8 Sekunden.",
	}
	for k, t := range txt {
		drawText(bx+8, 51+k*11, t, cWhite, 1)
	}
	short := []string{"Viel Ausdauer", "Gerade Linien, hoher Schaden", "Blitze in nahe Pixel", "Gift breitet sich aus",
		"Explodiert bei Aufprall", "Bohrt durch Gestein", "Teilt sich bei Treffern", "Friert ein, 3x Schaden",
		"Brand, stark bei Holz", "Gleitet durch alles", "Schwarzes Loch", "Rotierende Laser", "Stärker durch Nachteile"}
	box(bx, 150, bw, ((len(short)+1)/2)*13+26, 0)
	colW := bw / 2
	drawText(bx+8, 157+((len(short)+1)/2)*13, fmt.Sprintf("... und %d weitere Kugelarten mit eigenen Mechaniken - siehe Sammlung.", NB-len(short)), cGrey3, 1)
	for i := 0; i < len(short); i++ {
		t := i
		if i == len(short)-1 {
			t = B_PARIA
		}
		x := bx + 8 + (i%2)*colW
		y := 157 + (i/2)*13
		ballSprite(float64(x)+4, float64(y)+3, 3.5, ballColor(t, g.ttime))
		drawText(x+12, y, ballDefs[t].name, ballColor(t, g.ttime), 1)
		drawText(x+104, y, short[i], cGrey3, 1)
	}
	if btn(button{fbW/2 - 60, fbH - 28, 120, 16, "ZURÜCK"}, true) {
		g.st = ST_TITLE
	}
}

func minI(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func (g *Game) renderEnd() {
	if g.st == ST_WIN {
		drawBlockText(fbW/2, 30, "SIEG", 6, 0x24383c)
		drawTextC(fbW/2, 84, fmt.Sprintf("Der Gipfel ist bezwungen: %d Stufen, %d Bosse.", g.floor, g.bossKills), cWhite, 1)
	} else if g.endless {
		drawBlockText(fbW/2, 30, "ENDE", 6, 0x24383c)
		drawTextC(fbW/2, 84, fmt.Sprintf("Im Endlosmodus bis Stufe %d vorgedrungen (Rekord %d).", g.floor, g.meta.BestE), cWhite, 1)
	} else {
		drawBlockText(fbW/2, 30, "ENDE", 6, 0x24383c)
		drawTextC(fbW/2, 84, g.deathLine, cYellow, 1)
	}
	g.renderSummary(100)
	// online leaderboard
	lb.mu.Lock()
	msg, ok := lb.submitMsg, lb.submitOK
	lb.mu.Unlock()
	if g.meta.Name == "" && !g.lbSent && g.totalScore >= 1 {
		drawTextC(fbW/2, 284, "Name für die Online-Bestenliste:", cWhite, 1)
		if textField(fbW/2-110, 296, 140, &g.nameEdit, true) || btn(button{fbW/2 + 36, 296, 74, 17, "EINTRAGEN"}, false) {
			if n := cleanName(g.nameEdit); n != "" {
				g.meta.Name = n
				g.saveMeta()
				g.lbSent = true
				lbSubmit(n, g.totalScore, g.floor, g.lbBoard(), g.myCC(), g.prof())
			}
		}
	} else if msg != "" {
		c := uint32(cGrey3)
		if ok {
			c = cGreen
		}
		drawTextC(fbW/2, 290, msg, c, 1)
	}
	if r, c := g.rankLine(); r != "" {
		drawTextC(fbW/2, 302, r, c, 1)
		if r == "Platz wird ermittelt..." {
			lb.mu.Lock()
			late := time.Since(lb.submitAt) > 2*time.Second
			lb.mu.Unlock()
			if late {
				lbFetch() // does nothing while a fetch is still running
			}
		}
	}
	s := fmt.Sprintf("+%d Seelen", g.lastSouls)
	drawSprite(fbW/2-textW(s, 2)/2-14, 256, sprSkull, 2, 0)
	drawText(fbW/2-textW(s, 2)/2+4, 256, s, cWhite, 2)
	if btn(button{fbW/2 - 136, 322, 132, 16, "ZUM TITEL"}, true) || (in.press[0x0D] && g.meta.Name != "") {
		g.st = ST_TITLE
	}
	if btn(button{fbW/2 + 4, 322, 132, 16, g.keyHint("NOCHMAL [R]", "NOCHMAL (Y)")}, false) || (in.press[0x52] && g.meta.Name != "") {
		g.restartRun()
	}
}

func (g *Game) renderCards() {
	blendRect(0, 0, fbW, fbH, cBlack, 0.6)
	tw := maxi(textW(g.cardTitle, 2), textW(g.cardSub, 1))
	box(fbW/2-tw/2-12, 22, tw+24, 36, cYellow)
	drawTextC(fbW/2, 30, g.cardTitle, cYellow, 2)
	drawTextC(fbW/2, 46, g.cardSub, cGrey3, 1)
	n := len(g.cards)
	gap := 10
	// as wide as the screen allows, so descriptions need fewer lines
	cw, ch := minI(200, (fbW-20-gap*(n-1))/maxi(n, 1)), 186
	x0 := fbW/2 - (cw*n+gap*(n-1))/2
	// cards grow with their text (but stay on screen; very long texts are cut)
	maxLines := (fbH - 66 - 100) / 9
	need := 0
	for _, c := range g.cards {
		nl := len(wrap(c.desc, cw-14, 1)) + len(wrap(c.title, cw-10, 1))
		need = maxi(need, minI(nl, maxLines))
	}
	ch = maxi(ch, 96+need*9)
	y0 := maxi(62, fbH/2-ch/2+20)
	if y0+ch > fbH-4 {
		y0 = fbH - 4 - ch
	}
	var cardTip *Card
	defer func() {
		if cardTip != nil { // the whole text when a card had to be shortened
			g.tooltip(in.mx+12, in.my+12, cardTip.title, cardTip.desc, cardTip.col)
		}
	}()
	for k, c := range g.cards {
		x := x0 + k*(cw+gap)
		hov := inRect(in.mx, in.my, x, y0, cw, ch)
		yy := y0
		acc := scaleC(c.col, 0.6)
		if hov {
			yy -= 4
			acc = c.col
		}
		box(x, yy, cw, ch, acc)
		fillRect(x+cw/2-18, yy+12, 36, 36, 0x1a1a1a)
		rectLine(x+cw/2-19, yy+11, 38, 38, cBlack)
		if c.bv != nil {
			drawBallTex(float64(x+cw/2), float64(yy+30), 12, c.bv, g.ttime)
		} else if c.art != nil {
			drawArtIcon(x+cw/2, yy+30, 3, c.art)
		} else if c.ball >= 0 {
			ballSprite(float64(x+cw/2), float64(yy+30), 10, ballColor(c.ball, g.ttime))
		} else {
			for dy := -10; dy <= 10; dy++ {
				hw := 10 - abs(dy)
				fillRect(x+cw/2-hw-1, yy+30+dy, hw*2+3, 1, cBlack)
			}
			for dy := -9; dy <= 9; dy++ {
				hw := 9 - abs(dy)
				fillRect(x+cw/2-hw, yy+30+dy, hw*2+1, 1, c.col)
			}
			for dy := -4; dy <= 0; dy++ {
				hw := 4 + dy
				fillRect(x+cw/2-hw-2, yy+28+dy, hw*2+1, 1, shade(c.col, 60))
			}
		}
		tl := wrap(c.title, cw-10, 1)
		for li, l := range tl {
			drawTextC(x+cw/2, yy+54+li*9, l, c.col, 1)
		}
		ly := yy + 56 + len(tl)*9
		drawTextC(x+cw/2, ly, c.sub, cGrey2, 1)
		dl := wrap(c.desc, cw-14, 1)
		room := (yy + ch - 18 - (ly + 14)) / 9
		cut := false
		if len(dl) > room && room > 0 {
			dl = dl[:room]
			dl[room-1] = clip(dl[room-1]+"..", cw-14)
			cut = true
		}
		if cut && hov {
			cardTip = &c
		}
		for li, l := range dl {
			lc := uint32(cWhite)
			if len(l) > 1 && l[0] == '-' && l[1] == ' ' {
				lc = cRedL
			} else if len(l) > 1 && l[0] == '+' && l[1] == ' ' {
				lc = 0x9af07a
			}
			drawTextC(x+cw/2, ly+14+li*9, l, lc, 1)
		}
		drawTextC(x+cw/2, yy+ch-13, fmt.Sprintf("[%d]", k+1), cGrey2, 1)
		if hov && in.lPress {
			g.pickCard(k)
			return
		}
	}
	if g.skippable() {
		bw, by := 120, minI(y0+ch+8, fbH-22)
		bx := fbW/2 - bw/2
		hov := inRect(in.mx, in.my, bx, by, bw, 18)
		col := uint32(cGrey2)
		if hov {
			col = cWhite
		}
		box(bx, by, bw, 18, col)
		drawTextC(fbW/2, by+5, g.keyHint("ÜBERSPRINGEN [X]", "ÜBERSPRINGEN (X)"), col, 1)
		if hov && in.lPress {
			g.skipCards()
		}
	}
}

func fmtNum(v float64) string {
	if v >= 1e12 || v <= -1e12 || math.IsNaN(v) || math.IsInf(v, 0) {
		return fmtBig(v)
	}
	n := int64(v)
	s := fmt.Sprintf("%d", n)
	out := ""
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 && c != '-' {
			out += "."
		}
		out += string(c)
	}
	return out
}

// fmtBig: huge values (endless mode) as short German number words, beyond
// that in scientific notation - int64 would overflow at about 9.2e18
func fmtBig(v float64) string {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return "∞"
	}
	names := []string{"Bio.", "Brd.", "Trio.", "Trd.", "Quad.", "Qard."}
	e := 12.0
	for _, nm := range names {
		if math.Abs(v) < math.Pow(10, e+3) {
			return strings.Replace(fmt.Sprintf("%.2f %s", v/math.Pow(10, e), nm), ".", ",", 1)
		}
		e += 3
	}
	return strings.Replace(fmt.Sprintf("%.2e", v), ".", ",", 1)
}

// ---------------- inventory / merchant / swap screens ----------------

// small inline 8-bit button
func mini2(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func smallBtn(x, y, w int, label string, c uint32, enabled bool) bool {
	hov := enabled && inRect(in.mx, in.my, x, y, w, 11)
	fillRect(x-1, y-1, w+2, 13, cBlack)
	bc := uint32(cGrey2)
	if hov {
		bc = nesWhite
	}
	rectLine(x, y, w, 11, bc)
	tc := c
	if !enabled {
		tc = cGrey1
	} else if hov {
		tc = cYellow
	}
	drawTextC(x+w/2, y+2, label, tc, 1)
	return hov && in.lPress
}

func (g *Game) itemIcon(x, y int, v *BallVar, a *Artifact, heal bool) {
	switch {
	case v != nil:
		drawBallTex(float64(x)+4, float64(y)+4, 4, v, g.ttime)
	case heal:
		drawSprite(x, y, sprHeart, 1, 0)
	case a != nil:
		drawArtIcon(x+4, y+4, 1, a)
	}
}

// inventory panel: balls + artifacts with sell buttons. sell=true shows sell buttons.
func (g *Game) drawInventory(x, y, w int, sell bool) (int, string, string, uint32) {
	tipT, tipD, tipC := "", "", uint32(0)
	drawText(x, y, fmt.Sprintf("Kugeln %d/%d", len(g.loadout), maxSlots), cGrey3, 1)
	y += 11
	for i := 0; i < maxSlots; i++ {
		fillRect(x, y+i*12+10, w, 1, 0x2c2c2c)
		if i >= len(g.loadout) {
			drawText(x+12, y+i*12+1, "- leer -", cGrey1, 1)
			continue
		}
		sl := g.loadout[i]
		g.itemIcon(x, y+i*12, sl.v, nil, false)
		drawText(x+12, y+i*12+1, clip(fmt.Sprintf("%s  Stufe %d", sl.v.name, sl.lvl), w-64), rarInfo[sl.v.rarity].col, 1)
		if inRect(in.mx, in.my, x, y+i*12, w-50, 11) {
			tipT, tipD, tipC = sl.v.name, rarInfo[sl.v.rarity].name+"\n"+sl.v.desc(), rarInfo[sl.v.rarity].col
		}
		if sell && smallBtn(x+w-46, y+i*12, 46, fmt.Sprintf("+%d", sellBall(sl)), cPink, len(g.loadout) > 1) {
			g.sellBallAt(i)
			return y, "", "", 0
		}
	}
	y += maxSlots*12 + 6
	drawText(x, y, fmt.Sprintf("Artefakte %d/%d", len(g.arts), maxArts), cGrey3, 1)
	y += 11
	for i := 0; i < maxArts; i++ {
		fillRect(x, y+i*12+10, w, 1, 0x2c2c2c)
		if i >= len(g.arts) {
			continue
		}
		st := g.arts[i]
		g.itemIcon(x, y+i*12, nil, st.a, false)
		name := st.a.name
		if st.a.stack {
			name += fmt.Sprintf(" x%d/%d", st.n, stackMax)
		}
		col := rarInfo[st.a.rarity].col
		name = clip(name, w-70)
		drawText(x+12, y+i*12+1, name, col, 1)
		if st.a.neg > 0 {
			drawText(x+16+textW(name, 1), y+i*12+1, "!", cRedL, 1)
		}
		if inRect(in.mx, in.my, x, y+i*12, w-50, 11) {
			tipT, tipD, tipC = st.a.name, rarInfo[st.a.rarity].name+"\n"+st.a.desc(), col
		}
		if sell && smallBtn(x+w-46, y+i*12, 46, fmt.Sprintf("+%d", sellArt(ArtStack{st.a, 1})), cPink, true) {
			g.sellArtAt(i)
			return y, "", "", 0
		}
	}
	return y + maxArts*12, tipT, tipD, tipC
}

func (g *Game) splitterLabel(cx, y int) {
	s := fmt.Sprintf("%d Splitter", g.splitters)
	drawSprite(cx-textW(s, 1)/2-11, y-1, sprGem, 1, 0)
	drawText(cx-textW(s, 1)/2, y, s, cPink, 1)
}

func (g *Game) renderPause() { g.renderBag() }

func (g *Game) renderSwap() {
	if g.w != nil {
		g.renderPlay()
		blendRect(0, 0, fbW, fbH, cBlack, 0.88)
	} else {
		g.crtBackdrop()
	}
	bw := minI(fbW-30, 360)
	isBall := g.swapBall != nil
	n := len(g.arts)
	if isBall {
		n = len(g.loadout)
	}
	bh := 110 + n*14
	bx, by := fbW/2-bw/2, fbH/2-bh/2
	box(bx, by, bw, bh, cRedL)
	drawTextC(fbW/2, by+7, "INVENTAR VOLL", cRedL, 2)
	var name, desc string
	var col uint32
	var sellNew int
	if isBall {
		v := g.swapBall
		name, desc, col = v.name, v.desc(), rarInfo[v.rarity].col
		sellNew = ballPrice[v.rarity] * 2 / 5
	} else if a := g.swapArt; a != nil {
		name, desc, col = a.name, a.desc(), rarInfo[a.rarity].col
		sellNew = sellArt(ArtStack{a, 1})
	}
	drawTextC(fbW/2, by+26, "Neu: "+name, col, 1)
	lines := wrap(desc, bw-20, 1)
	if len(lines) > 3 {
		lines = lines[:3]
	}
	for i, l := range lines {
		drawTextC(fbW/2, by+37+i*9, l, cGrey3, 1)
	}
	y := by + 68
	drawText(bx+10, y, "Ersetzen (altes Item wird verkauft):", cGrey2, 1)
	y += 12
	tt, td, tc := "", "", uint32(0)
	for i := 0; i < n; i++ {
		var nm string
		var c uint32
		var val int
		if isBall {
			sl := g.loadout[i]
			nm, c, val = fmt.Sprintf("%s  Stufe %d", sl.v.name, sl.lvl), rarInfo[sl.v.rarity].col, sellBall(sl)
			g.itemIcon(bx+10, y, sl.v, nil, false)
			if inRect(in.mx, in.my, bx+10, y, bw-80, 12) {
				tt, td, tc = sl.v.name, sl.v.desc(), c
			}
		} else {
			st := g.arts[i]
			nm, c, val = st.a.name, rarInfo[st.a.rarity].col, sellArt(st)
			g.itemIcon(bx+10, y, nil, st.a, false)
			if inRect(in.mx, in.my, bx+10, y, bw-80, 12) {
				tt, td, tc = st.a.name, st.a.desc(), c
			}
		}
		drawText(bx+22, y+1, clip(nm, bw-100), c, 1)
		if smallBtn(bx+bw-70, y, 60, fmt.Sprintf("tauschen +%d", val), cPink, true) {
			g.doSwap(i)
			return
		}
		y += 14
	}
	if btn(button{fbW/2 - 80, by + bh - 24, 160, 16, fmt.Sprintf("NEUES VERKAUFEN +%d", sellNew)}, false) {
		g.doSwap(-1)
		return
	}
	if tt != "" {
		g.tooltip(in.mx+10, in.my+10, tt, td, tc)
	}
}

// clip shortens text to fit maxw pixels
func clip(t string, maxw int) string {
	if textW(t, 1) <= maxw {
		return t
	}
	r := []rune(t)
	for len(r) > 1 && textW(string(r)+"..", 1) > maxw {
		r = r[:len(r)-1]
	}
	return string(r) + ".."
}

// hudScore keeps the score at 7 characters so it never runs into the combo display
func hudScore(v float64) string {
	switch {
	case v >= 1e15:
		return fmt.Sprintf("%.1e", v)
	case v >= 1e12:
		return fmt.Sprintf("%.2fT", v/1e12)
	case v >= 1e9:
		return fmt.Sprintf("%.2fB", v/1e9)
	case v >= 1e7:
		return fmt.Sprintf("%.2fM", v/1e6)
	}
	return fmt.Sprintf("%07d", int(v))
}

// drawLockBar: shows that choices are briefly locked after a level
func (g *Game) drawLockBar() {
	switch g.st {
	case ST_REWARD, ST_DOORS, ST_MERCHANT, ST_SWAP:
	default:
		return
	}
	if !g.inputLocked() {
		return
	}
	f := clampf(1-(g.lockUntil-g.ttime)/0.6, 0, 1)
	if g.needRelease && f >= 1 {
		drawTextC(fbW/2, fbH-44, "Maustaste loslassen", cGrey3, 1)
		return
	}
	w := 120
	fillRect(fbW/2-w/2-1, fbH-41, w+2, 5, cBlack)
	fillRect(fbW/2-w/2, fbH-40, int(float64(w)*f), 3, cYellow)
}
