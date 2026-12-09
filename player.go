package main

import "math"

// The player: a little miner with a helmet lamp, moved with WASD (side view
// with gravity), who shoots the balls towards the mouse with a slingshot.
// g.lx / g.ly is the centre of the body - everything that hurts the player
// (projectiles, hazards, corruption, boss contact) already uses that point.

const (
	plHalfW = 0.45
	plHalfH = 0.95
	plSpeed = 13.0
	plAcc   = 90.0
	// dodge dash
	plDashSpeed = 42.0
	plDashCD    = 1.0
)

// boxFree: is the player's body free of rock at this centre position?
func (g *Game) boxFree(x, y float64) bool {
	w := g.w
	x0, x1 := int(math.Floor(x-plHalfW)), int(math.Floor(x+plHalfW))
	y0, y1 := int(math.Floor(y-plHalfH)), int(math.Floor(y+plHalfH-0.001))
	for yy := y0; yy <= y1; yy++ {
		for xx := x0; xx <= x1; xx++ {
			if !w.in(xx, yy) || (w.mat[w.idx(xx, yy)] != EMPTY && w.mat[w.idx(xx, yy)] != WATER) {
				return false
			}
		}
	}
	return true
}

// unstick moves the player out of rock (e.g. after a boss restored pixels)
func (g *Game) unstick() {
	if g.boxFree(g.lx, g.ly) {
		return
	}
	for r := 0.5; r < 10; r += 0.5 {
		for k := 0; k < 16; k++ {
			a := -math.Pi/2 + float64(k)*math.Pi/8
			x, y := g.lx+math.Cos(a)*r, g.ly+math.Sin(a)*r
			if g.boxFree(x, y) {
				g.lx, g.ly = x, y
				g.pvx, g.pvy = 0, 0
				return
			}
		}
	}
}

// updatePlayer: free movement in all directions through the revealed caves
// (like the old launcher, but fluid). Rock blocks the way - shoot it away.
func (g *Game) updatePlayer(dt float64) {
	g.unstick()
	dx, dy := 0.0, 0.0
	if g.held(ACT_LEFT) || in.keys[0x25] {
		dx--
	}
	if g.held(ACT_RIGHT) || in.keys[0x27] {
		dx++
	}
	if g.held(ACT_UP) || in.keys[0x26] {
		dy--
	}
	if g.held(ACT_DOWN) || in.keys[0x28] {
		dy++
	}
	if l := math.Hypot(dx, dy); l > 0 {
		sp := plSpeed * (1 + 0.03*float64(g.ups["move"]))
		dx, dy = dx/l*sp, dy/l*sp
	}
	approach := func(v, want float64) float64 {
		if d := want - v; math.Abs(d) <= plAcc*dt {
			return want
		} else {
			return v + math.Copysign(plAcc*dt, d)
		}
	}
	g.pvx, g.pvy = approach(g.pvx, dx), approach(g.pvy, dy)
	// dodge dash: short burst with a moment of invulnerability
	g.dashCD -= dt
	if g.pressed(ACT_DASH) && g.dashCD <= 0 {
		ddx, ddy := dx, dy
		if ddx == 0 && ddy == 0 {
			wx, wy := g.screenToWorld(in.mx, in.my)
			ddx, ddy = wx-g.lx, wy-g.ly
		}
		if l := math.Hypot(ddx, ddy); l > 0.01 {
			g.dashDX, g.dashDY = ddx/l, ddy/l
			g.dashT, g.dashCD = 0.16, plDashCD*g.mods.dashMul*(1-0.06*float64(g.ups["dash"]))
			g.invuln = math.Max(g.invuln, 0.3)
			playSoundV(sndSelect, 0.5, 1.6)
		}
	}
	if g.dashT > 0 {
		g.dashT -= dt
		g.pvx, g.pvy = g.dashDX*plDashSpeed, g.dashDY*plDashSpeed
		if len(g.parts) < 1400 {
			g.parts = append(g.parts, Part{g.lx, g.ly, 0, 0, 0.25, 0.25, 0, 3, cWhite, g.selColor()})
		}
	}
	// face the mouse: the miner always looks where he shoots
	if wx, _ := g.screenToWorld(in.mx, in.my); wx < g.lx {
		g.facing = -1
	} else {
		g.facing = 1
	}
	steps := int(math.Ceil(math.Max(math.Abs(g.pvx), math.Abs(g.pvy)) * dt / 0.3))
	if steps < 1 {
		steps = 1
	}
	sdt := dt / float64(steps)
	for s := 0; s < steps; s++ {
		if nx := g.lx + g.pvx*sdt; g.boxFree(nx, g.ly) {
			g.lx = nx
		} else {
			g.pvx = 0
		}
		if ny := g.ly + g.pvy*sdt; g.boxFree(g.lx, ny) {
			g.ly = ny
		} else {
			g.pvy = 0
		}
	}
	moving := math.Hypot(g.pvx, g.pvy) > 0.5
	g.onGround = !g.boxFree(g.lx, g.ly+0.1) // standing on rock: walk animation, else hover
	if moving {
		g.walkAnim += dt * math.Hypot(g.pvx, g.pvy) * 0.9
		if !g.onGround && len(g.parts) < 1400 && int(g.time*30)%2 == 0 {
			// jetpack exhaust
			bx := g.lx - float64(g.facing)*0.7
			g.parts = append(g.parts, Part{bx, g.ly + 0.6, -g.pvx * 0.2, 6 - g.pvy*0.2, 0.35, 0.35, 0, 2, cYellow, cOrange})
		}
	} else {
		g.walkAnim = 0
	}
	// the camera follows the miner (middle mouse drag still pans freely)
	if !g.dragging {
		k := math.Min(1, dt*7)
		tx, ty := g.cameraTarget()
		g.camX += (tx - g.camX) * k
		g.camY += (ty - g.camY) * k
	}
}

// player sprite rows (8 x 12, facing right); legs are swapped per frame
var plBody = []string{
	"..KKKK..",
	".KYYYYK.",
	"KYYYYYWK",
	"KKKKKKKK",
	".KSSKSK.",
	".KSSSSK.",
	"..KBBK..",
	".KBBBBK.",
	".KBbBBK.",
	".KMMMMK.",
}
var plLegs = [][2]string{
	{".KMKKMK.", ".KnKKnK."}, // standing
	{"KMK..KMK", "Kn....nK"}, // stride
	{".KMKKMK.", "..KnnK.."}, // passing
	{"KMK.KMK.", "Kn..Kn.."}, // jump / fall
}

func (g *Game) drawPlayer(sx, sy float64) {
	if g.invuln > 0 && int(g.time*10)%2 == 0 {
		return
	}
	z := g.zoom
	u := maxi(1, int(math.Round(z/4)))
	frame := 0
	switch {
	case !g.onGround:
		frame = 3
		if g.walkAnim == 0 {
			frame = 0
		}
	case g.walkAnim > 0:
		frame = 1 + int(g.walkAnim*2)%2
	}
	p := g.prof()
	flip := g.facing < 0
	w := 10 * u
	x0 := int(sx) - w/2
	y0 := int(sy+plHalfH*z) - 14*u
	drawAvatarA(int(sx), int(sy+plHalfH*z), u, p, frame, flip, !g.onGround && g.walkAnim > 0, g.time, false)
	// arm with slingshot, pointing at the mouse (or along the slingshot pull)
	a := math.Atan2(float64(in.my)-(sy-z*0.2), float64(in.mx)-sx)
	if g.aiming {
		if aa, _, ok := g.slingAim(); ok {
			a = aa
		}
	}
	shX, shY := sx, sy-z*0.15
	l := float64(4 * u)
	if g.recoil > 0 {
		l -= float64(u)
	}
	hx, hy := shX+math.Cos(a)*l, shY+math.Sin(a)*l
	thick(int(shX), int(shY), int(hx), int(hy), u+2, cBlack)
	thick(int(shX), int(shY), int(hx), int(hy), u, races[p.Race%len(races)].skins[p.Skin%len(races[p.Race%len(races)].skins)])
	// fork of the slingshot with the selected ball in it
	pa := a + math.Pi/2
	for _, sd := range []float64{-1, 1} {
		fx, fy := hx+math.Cos(pa)*float64(u)*1.5*sd, hy+math.Sin(pa)*float64(u)*1.5*sd
		tx, ty := fx+math.Cos(a)*float64(u)*1.5, fy+math.Sin(a)*float64(u)*1.5
		fork, tip := uint32(0x6a4424), uint32(0x6a4424)
		if s := p.skinOf(SK_SLING); s != nil {
			fork, tip = s.sling[0], s.sling[1]
		}
		thick(int(hx), int(hy), int(fx), int(fy), u, fork)
		thick(int(fx), int(fy), int(tx), int(ty), u, tip)
	}
	ballSprite(hx+math.Cos(a)*float64(u), hy+math.Sin(a)*float64(u), math.Max(1.5, float64(u)*0.9), g.selColor())
	// lamp glow in front of the helmet
	lx := float64(x0) + float64(w) - float64(u)
	if flip {
		lx = float64(x0) + float64(u)
	}
	ly := float64(y0) + 2.5*float64(u)
	blendRect(int(lx)-u*3, int(ly)-u*2, u*6, u*4, lampCols[p.Lamp%len(lampCols)], 0.12)
}

func plPal(ch byte) uint32 {
	switch ch {
	case 'S':
		return 0xe8b48a
	case 'n':
		return 0x5a3a1e
	}
	return sprPal[ch]
}
