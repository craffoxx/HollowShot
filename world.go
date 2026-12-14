package main

import (
	"math"
	"math/rand"
)

const (
	EMPTY = iota
	BEDROCK
	DIRT
	STONE
	HARD
	ORE
	CRYSTAL
	WOOD
	MUSH
	ICE
	MAGMA
	OBSID
	CORRUPT
	UPGRADE
	CHEST
	CHESTCORE
	GOLDEN
	CURSE
	MOSS
	BONE
	NEST
	BONUS
	SHARD
	BLOOM
	BUMPER
	ICICLE
	LAVA
	BARREL
	DOORW
	SWITCH
	GAS
	SAND
	FOSSIL
	HEARTC
	WATER
	NMAT
)

type MatDef struct {
	name    string
	hp      float64
	val     float64
	col     uint32
	flam    float64
	special bool
	soft    bool
}

var mats = [NMAT]MatDef{
	EMPTY:     {"", 0, 0, 0, 0, false, false},
	BEDROCK:   {"Grundgestein", 0, 0, rgb(34, 30, 40), 0, false, false},
	DIRT:      {"Erde", 1, 1, rgb(112, 76, 50), 0.05, false, true},
	STONE:     {"Stein", 3, 1, rgb(98, 100, 112), 0, false, true},
	HARD:      {"Hartfels", 7, 2, rgb(64, 64, 80), 0, false, false},
	ORE:       {"Golderz", 4, 10, rgb(226, 180, 64), 0, false, false},
	CRYSTAL:   {"Kristall", 5, 15, rgb(110, 214, 255), 0, false, false},
	WOOD:      {"Wurzelholz", 2, 1, rgb(142, 94, 52), 0.55, false, true},
	MUSH:      {"Pilzfleisch", 2, 2, rgb(190, 92, 164), 0.4, false, true},
	ICE:       {"Eis", 2, 1, rgb(172, 222, 242), 0, false, true},
	MAGMA:     {"Magmafels", 8, 3, rgb(176, 64, 32), 0, false, false},
	OBSID:     {"Obsidian", 22, 6, rgb(46, 26, 68), 0, false, false},
	CORRUPT:   {"Fäulnis", 4, 1, rgb(120, 28, 112), 0, false, false},
	UPGRADE:   {"Runenpixel", 3, 15, rgb(70, 255, 170), 0, true, false},
	CHEST:     {"Truhe", 6, 3, rgb(124, 72, 30), 0.1, false, false},
	CHESTCORE: {"Truhenschloss", 10, 40, rgb(255, 214, 90), 0, true, false},
	GOLDEN:    {"Goldener Pixel", 0, 0, rgb(255, 232, 80), 0, true, false},
	CURSE:     {"Fluchpixel", 3, 4, rgb(210, 24, 44), 0, true, false},
	MOSS:      {"Moos", 1, 1, rgb(62, 124, 52), 0.45, false, true},
	BONE:      {"Knochen", 4, 2, rgb(212, 202, 182), 0.05, false, false},
	NEST:      {"Fäulnisnest", 30, 30, rgb(200, 60, 180), 0, true, false},
	BONUS:     {"Bonuspixel", 6, 20, rgb(255, 255, 255), 0, true, false},
	SHARD:     {"Splitter", 4, 2, rgb(255, 120, 220), 0, true, false},
	BLOOM:     {"Moosblüte", 1, 25, rgb(255, 150, 200), 0.3, false, true},
	BUMPER:    {"Sprungpilz", 0, 0, rgb(255, 90, 160), 0, true, false},
	ICICLE:    {"Eiszapfen", 2, 2, rgb(200, 240, 255), 0, false, true},
	LAVA:      {"Lava", 0, 0, rgb(255, 110, 30), 0, false, false},
	WATER:     {"Wasser", 0, 0, rgb(60, 140, 230), 0, false, false},
	BARREL:    {"Sprengfass", 2, 5, rgb(200, 60, 40), 0.6, false, false},
	DOORW:     {"Steintür", 0, 0, rgb(150, 140, 120), 0, true, false},
	SWITCH:    {"Schalter", 1, 10, rgb(255, 220, 60), 0, true, false},
	GAS:       {"Gasblase", 1, 2, rgb(160, 230, 110), 0.9, false, true},
	SAND:      {"Geröll", 1, 1, rgb(180, 150, 110), 0, false, true},
	FOSSIL:    {"Fossil", 3, 5, rgb(236, 226, 196), 0, false, false},
	HEARTC:    {"Herz der Höhle", 12, 50, rgb(255, 60, 110), 0, true, false},
}

type Spec struct {
	m             uint8
	sc, thr, a, b float64
}

type Biome struct {
	name   string
	w, h   int
	layers [3]uint8
	specs  []Spec
	cave   float64
	bg     uint32
	over   map[uint8][3]uint32
	corr   float64
	accent uint32
}

var biomes = []Biome{
	{"Moosgruft", 260, 170, [3]uint8{DIRT, STONE, HARD}, []Spec{{MOSS, .05, .63, 0, .55}, {WOOD, .09, .72, 0, .5}, {ORE, .14, .74, .08, 1}}, .645, 0x1e231e, nil, 1, cGreen},
	{"Kristallminen", 320, 210, [3]uint8{STONE, STONE, HARD}, []Spec{{CRYSTAL, .11, .73, .12, 1}, {ORE, .14, .75, 0, 1}}, .65, 0x1a1c28, map[uint8][3]uint32{STONE: tri(0x7a86a8, 0x5a6688, 0x3a4466), HARD: tri(0x4a5070, 0x363a56, 0x22263a)}, 1.1, cTeal},
	{"Pilzdickicht", 380, 250, [3]uint8{DIRT, STONE, HARD}, []Spec{{MUSH, .04, .585, 0, 1}, {WOOD, .08, .69, 0, .8}, {ORE, .14, .76, 0, 1}, {MOSS, .06, .66, 0, .5}}, .635, 0x231a24, map[uint8][3]uint32{DIRT: tri(0x7a4a62, 0x5e3448, 0x3e2030)}, 1.2, cPink},
	{"Frosttiefe", 440, 290, [3]uint8{ICE, STONE, HARD}, []Spec{{ICE, .05, .6, .2, 1}, {CRYSTAL, .11, .75, 0, 1}, {ORE, .14, .76, 0, 1}}, .645, 0x182028, map[uint8][3]uint32{STONE: tri(0x9ab0c8, 0x7890aa, 0x506880), HARD: tri(0x5a6e8c, 0x44566e, 0x2e3a4c)}, 1.3, 0x9fd4ea},
	{"Magmakern", 500, 330, [3]uint8{STONE, MAGMA, HARD}, []Spec{{OBSID, .06, .735, .2, 1}, {MAGMA, .05, .6, 0, .5}, {ORE, .13, .73, 0, 1}}, .65, 0x261612, map[uint8][3]uint32{STONE: tri(0x7a524a, 0x5e3e38, 0x3e2622), HARD: tri(0x5a3430, 0x442422, 0x2a1414)}, 1.45, cOrange},
	{"Die Leere", 560, 370, [3]uint8{BONE, HARD, HARD}, []Spec{{OBSID, .06, .715, .1, 1}, {CRYSTAL, .1, .74, 0, 1}, {ORE, .13, .74, 0, 1}}, .66, 0x141018, map[uint8][3]uint32{HARD: tri(0x4a4260, 0x363048, 0x221e30)}, 1.65, 0xa070d0},
}

type World struct {
	W, H       int
	mat        []uint8
	hp         []float32
	noise      []uint8
	rev        []uint8
	frozen     []uint8
	poison     []float32
	burn       []float32
	col        []uint32
	mcol       [NMAT]uint32
	tex        [NMAT][3]uint32
	pList      []int32
	bList      []int32
	inP        []bool
	inB        []bool
	cList      []int32
	bg         uint32
	gx, gy     int
	ex, ey     int
	sx, sy     int
	nests      int
	portals    []portal
	fossil     bool
	hx, hy     int
	heartCells []int
	gates      [][]int
	switchGate map[int]int
	gateCell   map[int]bool
	shape      int
	nestPos    [][2]int
	runePos    [][2]int
	chestPos   [][2]int
	hpMult     float64
}

// ---- noise ----
func hash2(x, y, s int32) float64 {
	h := uint32(x)*374761393 + uint32(y)*668265263 + uint32(s)*2246822519
	h = (h ^ (h >> 13)) * 1274126177
	h ^= h >> 16
	return float64(h) / 4294967296.0
}
func vnoise(x, y float64, s int32) float64 {
	x0, y0 := math.Floor(x), math.Floor(y)
	fx, fy := x-x0, y-y0
	sx, sy := fx*fx*(3-2*fx), fy*fy*(3-2*fy)
	ix, iy := int32(x0), int32(y0)
	a := hash2(ix, iy, s)
	b := hash2(ix+1, iy, s)
	c := hash2(ix, iy+1, s)
	d := hash2(ix+1, iy+1, s)
	return a + (b-a)*sx + (c-a)*sy + (a-b-c+d)*sx*sy
}
func fbm(x, y float64, s int32) float64 {
	sum, amp, f, norm := 0.0, 0.5, 1.0, 0.0
	for o := int32(0); o < 4; o++ {
		sum += amp * vnoise(x*f, y*f, s+o*101)
		norm += amp
		amp *= 0.5
		f *= 2
	}
	return sum / norm
}

func (w *World) idx(x, y int) int { return y*w.W + x }
func (w *World) in(x, y int) bool { return x >= 0 && y >= 0 && x < w.W && y < w.H }

func (w *World) set(x, y int, m uint8) {
	if !w.in(x, y) || x == 0 || y == 0 || x == w.W-1 || y == w.H-1 {
		return
	}
	i := w.idx(x, y)
	w.mat[i] = m
	w.hp[i] = float32(mats[m].hp * w.hpMult)
}

func genWorld(bi, lvl, W, H, obj int, elite bool) *World {
	b := biomes[bi]
	n := W * H
	w := &World{W: W, H: H, mat: make([]uint8, n), hp: make([]float32, n), noise: make([]uint8, n),
		rev: make([]uint8, n), frozen: make([]uint8, n), poison: make([]float32, n), burn: make([]float32, n),
		col: make([]uint32, n), inP: make([]bool, n), inB: make([]bool, n), bg: b.bg, gx: -1, gy: -1, ex: -1, ey: -1}
	w.hpMult = deepGrowth(1.055, lvl, 61, 0.03)
	if elite {
		w.hpMult *= 1.25
	}
	for m := 0; m < NMAT; m++ {
		w.tex[m] = matTex[m]
		if c, ok := b.over[uint8(m)]; ok {
			w.tex[m] = c
		}
		w.mcol[m] = w.tex[m][1]
	}
	s := int32(rand.Intn(1 << 30))
	for y := 0; y < H; y++ {
		d := float64(y) / float64(H)
		for x := 0; x < W; x++ {
			i := y*W + x
			w.noise[i] = uint8(rand.Intn(256))
			if x == 0 || y == 0 || x == W-1 || y == H-1 {
				w.mat[i] = BEDROCK
				continue
			}
			fx, fy := float64(x), float64(y)
			t := d + (fbm(fx*.03, fy*.03, s)-.5)*.42
			m := b.layers[0]
			if t > .3 {
				m = b.layers[1]
			}
			if t > .66 {
				m = b.layers[2]
			}
			for k, sp := range b.specs {
				if d < sp.a || d > sp.b {
					continue
				}
				thr := sp.thr
				if sp.m == ORE {
					thr -= d * 0.05
					if obj == OBJ_ORE {
						thr -= 0.02
					}
				}
				if fbm(fx*sp.sc*1.3, fy*sp.sc*1.3, s+int32(k*977+13)) > thr {
					m = sp.m
				}
			}
			if y > 9 && fbm(fx*.065, fy*.095, s+5555) > b.cave {
				m = EMPTY
			}
			w.mat[i] = m
		}
	}
	if obj >= 0 && obj != OBJ_TUTORIAL {
		w.shape = pickShape(obj)
		shapeWorld(w, w.shape)
	}
	// launch chamber
	w.sx, w.sy = W/2, 9
	for dy := -7; dy <= 7; dy++ {
		for dx := -8; dx <= 8; dx++ {
			if float64(dx*dx)/64+float64(dy*dy)/49 <= 1 {
				w.set(w.sx+dx, w.sy+dy, EMPTY)
			}
		}
	}
	far := func(x, y int, r float64) bool {
		if math.Hypot(float64(x-w.sx), float64(y-w.sy)) < r {
			return false
		}
		for _, p := range [][2]int{{w.gx, w.gy}, {w.ex, w.ey}} {
			if p[0] >= 0 && math.Hypot(float64(x-p[0]), float64(y-p[1])) < r {
				return false
			}
		}
		for _, p := range w.nestPos {
			if math.Hypot(float64(x-p[0]), float64(y-p[1])) < r {
				return false
			}
		}
		return true
	}
	switch obj {
	case OBJ_GOLD:
		w.gx = 20 + rand.Intn(W-40)
		w.gy = H - 12 - rand.Intn(int(float64(H)*0.1)+1)
		for dy := -6; dy <= 6; dy++ {
			for dx := -6; dx <= 6; dx++ {
				d := math.Hypot(float64(dx), float64(dy))
				x, y := w.gx+dx, w.gy+dy
				if abs(dx)+abs(dy) <= 2 {
					w.set(x, y, GOLDEN)
				} else if d < 3.6 {
					w.set(x, y, EMPTY)
				} else if d < 5.6 {
					w.set(x, y, OBSID)
				}
			}
		}
	case OBJ_EXIT:
		w.ex = 15 + rand.Intn(W-30)
		w.ey = H - 10 - rand.Intn(int(float64(H)*0.12)+1)
		for dy := -5; dy <= 5; dy++ {
			for dx := -6; dx <= 6; dx++ {
				d := float64(dx*dx)/36 + float64(dy*dy)/25
				if d <= 1 {
					w.set(w.ex+dx, w.ey+dy, EMPTY)
				} else if d <= 1.6 && rand.Intn(3) > 0 {
					w.set(w.ex+dx, w.ey+dy, HARD)
				}
			}
		}
	case OBJ_PURGE:
		nn := minI(2+lvl/6, 6)
		for k, tries := 0, 0; k < nn && tries < 400; tries++ {
			x := 8 + rand.Intn(W-16)
			y := int(float64(H)*0.3) + rand.Intn(int(float64(H)*0.62))
			if !far(x, y, 22) {
				continue
			}
			for dy := -4; dy <= 5; dy++ {
				for dx := -4; dx <= 5; dx++ {
					if math.Hypot(float64(dx)-0.5, float64(dy)-0.5) < 4.2 && w.in(x+dx, y+dy) {
						i := w.idx(x+dx, y+dy)
						if w.mat[i] != BEDROCK && x+dx > 0 && y+dy > 0 && x+dx < W-1 && y+dy < H-1 {
							w.mat[i] = CORRUPT
							w.cList = append(w.cList, int32(i))
						}
					}
				}
			}
			for dy := 0; dy < 2; dy++ {
				for dx := 0; dx < 2; dx++ {
					w.set(x+dx, y+dy, NEST)
				}
			}
			w.nestPos = append(w.nestPos, [2]int{x, y})
			k++
		}
		w.nests = len(w.nestPos)
	}
	area := float64(W*H) / (100 * 62) // map size relative to the first level
	need := 0.0
	if obj >= 0 && obj != OBJ_BOSS {
		need = objNeed(obj, lvl, &Game{mods: Mods{maxMult: 4}})
	}
	if obj >= 0 {
		// chests
		nc := 1 + int(area/3)
		if obj == OBJ_CHESTS {
			nc = int(need) + 2 + int(area/4)
		}
		for k, tries := 0, 0; k < nc && tries < 500; tries++ {
			x := 12 + rand.Intn(W-24)
			y := int(float64(H)*0.15) + rand.Intn(int(float64(H)*0.7))
			if !far(x, y, 24) || x+10 >= W-2 || y+8 >= H-2 {
				continue
			}
			for dy := -1; dy <= 7; dy++ {
				for dx := -1; dx <= 9; dx++ {
					m := uint8(EMPTY)
					if dy >= 0 && dy < 7 && dx >= 0 && dx < 9 {
						m = CHEST
						if dx >= 3 && dx <= 5 && dy >= 2 && dy <= 4 {
							m = CHESTCORE
						}
						if dy == 1 && dx > 0 && dx < 8 {
							m = BONE
						}
					}
					w.set(x+dx, y+dy, m)
				}
			}
			w.chestPos = append(w.chestPos, [2]int{x + 3, y + 2})
			k++
		}
		nr := int(5 * math.Pow(area, 0.8))
		ymin := 16
		if obj == OBJ_RUNES {
			nr = int(need) + 3 + int(area)
			ymin = H * 35 / 100
		}
		for k := 0; k < nr; k++ {
			x := 3 + rand.Intn(W-6)
			y := ymin + rand.Intn(H-ymin-4)
			if far(x, y, 8) {
				w.runePos = append(w.runePos, [2]int{x, y})
				for dy := 0; dy < 2; dy++ {
					for dx := 0; dx < 2; dx++ {
						w.set(x+dx, y+dy, UPGRADE)
					}
				}
			}
		}
		for k := 0; k < int(8*area); k++ {
			x, y := 4+rand.Intn(W-8), 14+rand.Intn(H-18)
			if far(x, y, 6) {
				w.set(x, y, SHARD)
				if rand.Intn(2) == 0 {
					w.set(x+1, y, SHARD)
				}
			}
		}
		for k := 0; k < 1+rand.Intn(3); k++ {
			x, y := 6+rand.Intn(W-12), 20+rand.Intn(H-26)
			if far(x, y, 10) {
				for dy := 0; dy < 2; dy++ {
					for dx := 0; dx < 2; dx++ {
						w.set(x+dx, y+dy, BONUS)
					}
				}
			}
		}
		for k := 0; k < int(5*area)+lvl/2; k++ {
			x := 3 + rand.Intn(W-6)
			y := int(float64(H)*0.2) + rand.Intn(int(float64(H)*0.78))
			if m := w.mat[w.idx(x, y)]; far(x, y, 10) && !mats[m].special && m != CORRUPT {
				w.set(x, y, CURSE)
			}
		}
	}
	for i := 0; i < n; i++ {
		w.hp[i] = float32(mats[w.mat[i]].hp * w.hpMult)
	}
	placeGoal2(w, obj)
	decorateBiome(w, bi)
	decorateObjects(w, lvl)
	decorateRooms(w)
	placeGoal3(w, obj)
	return w
}

// boss arena: a big open cavern with rock pillars as cover
func genArena(bi, lvl int) *World {
	act := minI((lvl-1)/5, 5)
	AW, AH := 130+act*24, 84+act*14
	if lvl%10 == 0 { // ultimate bosses get a bigger stage
		AW, AH = AW*115/100, AH*115/100
	}
	w := genWorld(bi, lvl, AW, AH, -1, false)
	cx, cy := AW/2, AH/2+4
	rx, ry := float64(AW)/2-9, float64(AH)/2-10
	for y := 1; y < w.H-1; y++ {
		for x := 1; x < w.W-1; x++ {
			d := math.Pow(float64(x-cx)/rx, 2) + math.Pow(float64(y-cy)/ry, 2)
			if d <= 1 {
				w.set(x, y, EMPTY)
			}
			if d <= 1.3 {
				w.rev[w.idx(x, y)] = 1
			}
		}
	}
	for k := 0; k < 9+act*3; k++ {
		px := cx - int(rx*0.8) + rand.Intn(int(rx*1.6))
		py := cy - int(ry*0.7) + rand.Intn(int(ry*1.4))
		if math.Hypot(float64(px-cx), float64(py-(cy-int(ry)+6))) < 10 {
			continue
		}
		r := 1.5 + rand.Float64()*1.5
		for dy := -3; dy <= 3; dy++ {
			for dx := -3; dx <= 3; dx++ {
				if math.Hypot(float64(dx), float64(dy)) <= r {
					w.set(px+dx, py+dy, HARD)
				}
			}
		}
	}
	for k := 0; k < 4; k++ {
		x := cx - 40 + rand.Intn(80)
		y := cy - 20 + rand.Intn(40)
		for dy := 0; dy < 2; dy++ {
			for dx := 0; dx < 2; dx++ {
				w.set(x+dx, y+dy, UPGRADE)
			}
		}
	}
	w.sx, w.sy = cx, cy-int(ry)+7
	w.gx, w.gy = cx, cy+int(ry*0.35)
	for i := range w.hp {
		w.hp[i] = float32(mats[w.mat[i]].hp * w.hpMult)
	}
	return w
}

func tri(a, b, c uint32) [3]uint32 { return [3]uint32{a, b, c} }

// retro palette textures: light, base, dark
var matTex = [NMAT][3]uint32{
	BEDROCK:   tri(0x3a3a3a, 0x262626, 0x141414),
	DIRT:      tri(0x9a4a26, 0x7a3a1e, 0x5a2814),
	STONE:     tri(0x8a8a8a, 0x6b6b6b, 0x4a4a4a),
	HARD:      tri(0x565656, 0x424242, 0x2e2e2e),
	ORE:       tri(0xf0d050, 0xe8c43a, 0x8a7a2c),
	CRYSTAL:   tri(0x9fe4ff, 0x47a7c9, 0x2a6a84),
	WOOD:      tri(0xa0602a, 0x7a4420, 0x4e2a12),
	MUSH:      tri(0xe88ac0, 0xb0508a, 0x6e2a58),
	ICE:       tri(0xe0f4ff, 0x9fd4ea, 0x6aa4c0),
	MAGMA:     tri(0xff8a3a, 0xc8481e, 0x6e2010),
	OBSID:     tri(0x5a3a7a, 0x2e1e42, 0x160e22),
	CORRUPT:   tri(0xc050c0, 0x7a2a8a, 0x3e1048),
	UPGRADE:   tri(0xa8ffd0, 0x3ad08a, 0x1a7a4a),
	CHEST:     tri(0xb06a2a, 0x7a4420, 0x3e2210),
	CHESTCORE: tri(0xfff0a0, 0xe8c43a, 0x8a6a1c),
	GOLDEN:    tri(0xfffbd0, 0xffe050, 0xc89a20),
	CURSE:     tri(0xff6a6a, 0xc02020, 0x5a0a0a),
	MOSS:      tri(0x8ad05a, 0x5aa83c, 0x2f6a25),
	BONE:      tri(0xf0eadc, 0xcfc6b0, 0x8e8670),
	NEST:      tri(0xffa0f0, 0xd040c0, 0x5a1050),
	BONUS:     tri(0xffffff, 0xffd84a, 0xff6a2a),
	SHARD:     tri(0xffd0f4, 0xe060c8, 0x7a2a8a),
	BLOOM:     tri(0xffe0f0, 0xff90c8, 0x5aa83c),
	BUMPER:    tri(0xffb0d8, 0xff4aa0, 0x8a1a5a),
	ICICLE:    tri(0xffffff, 0xc8f0ff, 0x7ab8d8),
	LAVA:      tri(0xffe060, 0xff7a20, 0xc0300c),
	WATER:     tri(0x5ab0ff, 0x1e64d0, 0x0a2468),
	BARREL:    tri(0xff8a5a, 0xc83a28, 0x5a1a10),
	DOORW:     tri(0xc8bea0, 0x968c78, 0x5a5448),
	SWITCH:    tri(0xfff6b0, 0xffd83a, 0x8a6a10),
	GAS:       tri(0xe0ffc0, 0xa0e070, 0x5a8a3a),
	SAND:      tri(0xd8c098, 0xb0966e, 0x7a6448),
	FOSSIL:    tri(0xfff8e0, 0xe8dcb8, 0xa89a70),
	HEARTC:    tri(0xffa0c0, 0xff3a70, 0x8a0a30),
}

// 4x4 cell patterns: 0 base, 1 light, 2 dark
var patterns = [][4]string{
	{"0000", "0000", "0000", "0000"}, // 0 plain
	{"0000", "0200", "0000", "0002"}, // 1 speck
	{"1000", "0020", "0010", "2000"}, // 2 rough
	{"1110", "2222", "1011", "2222"}, // 3 brick
	{"1000", "0100", "0012", "0021"}, // 4 diagonal
	{"0110", "0120", "0000", "2000"}, // 5 nugget
	{"0000", "2222", "0000", "2222"}, // 6 plank
	{"0202", "2020", "0202", "2020"}, // 7 check
}

var matPat = [NMAT]int{BEDROCK: 2, DIRT: 1, STONE: 3, HARD: 2, ORE: 5, CRYSTAL: 4, WOOD: 6, MUSH: 1, ICE: 4, MAGMA: 2,
	OBSID: 4, CORRUPT: 7, UPGRADE: 5, CHEST: 6, CHESTCORE: 5, GOLDEN: 4, CURSE: 7, MOSS: 1, BONE: 3, NEST: 7, BONUS: 4, SHARD: 4, BLOOM: 5, BUMPER: 5, ICICLE: 4, LAVA: 7, WATER: 1, BARREL: 3, DOORW: 3, SWITCH: 5, GAS: 1, SAND: 1, FOSSIL: 3, HEARTC: 5}
