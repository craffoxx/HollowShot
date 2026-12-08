package main

import (
	"math"
	"math/rand"
)

// Level shapes and hand-built special rooms.

const (
	SH_CAVE = iota
	SH_SHAFT
	SH_HALL
	SH_MAZE
	SH_ISLANDS
	SH_CHASM
)

var shapeNames = []string{"Höhle", "Tiefer Schacht", "Säulenhalle", "Labyrinth", "Schwebende Inseln", "Klüfte"}

// pickShape: islands remove a lot of rock, so not for point/combo goals
var forceShape = -1 // tests only

func pickShape(obj int) int {
	if forceShape >= 0 {
		return forceShape
	}
	if rand.Float64() < 0.4 {
		return SH_CAVE
	}
	for {
		s := 1 + rand.Intn(5)
		if s == SH_ISLANDS && (obj == OBJ_POINTS || obj == OBJ_TIME || obj == OBJ_COMBO) {
			continue
		}
		return s
	}
}

// shapeWorld reshapes the freshly generated cave (before anything is placed)
func shapeWorld(w *World, shape int) {
	W, H := w.W, w.H
	clear := func(x, y int) {
		if x > 0 && y > 0 && x < W-1 && y < H-1 {
			w.mat[y*W+x] = EMPTY
		}
	}
	solid := func(x, y int, m uint8) {
		if x > 0 && y > 0 && x < W-1 && y < H-1 && w.mat[y*W+x] == EMPTY {
			w.mat[y*W+x] = m
		}
	}
	rock := uint8(STONE)
	for _, m := range w.mat[W*H/2 : W*H/2+W] {
		if m != EMPTY && m != BEDROCK {
			rock = m
			break
		}
	}
	switch shape {
	case SH_SHAFT:
		// a winding shaft from top to bottom, side caves branch off
		cx := float64(W / 2)
		for y := 10; y < H-3; y++ {
			cx += (rand.Float64() - 0.5) * 2
			cx = math.Max(8, math.Min(float64(W-9), cx))
			r := 3 + int(2*math.Sin(float64(y)*0.13))
			for dx := -r; dx <= r; dx++ {
				clear(int(cx)+dx, y)
			}
			if y%9 == 0 {
				dir := []int{-1, 1}[rand.Intn(2)]
				l := 6 + rand.Intn(10)
				for k := 0; k < l; k++ {
					clear(int(cx)+dir*(r+k), y)
					clear(int(cx)+dir*(r+k), y+1)
				}
			}
		}
	case SH_HALL:
		// a huge hall in the middle with stone pillars
		x0, x1 := W/6, W*5/6
		y0, y1 := H/3, H*2/3
		for y := y0; y < y1; y++ {
			for x := x0; x < x1; x++ {
				e := math.Min(math.Min(float64(x-x0), float64(x1-x)), math.Min(float64(y-y0), float64(y1-y)))
				if e > 1 || rand.Float64() < 0.5 {
					clear(x, y)
				}
			}
		}
		for x := x0 + 6; x < x1-4; x += 9 + rand.Intn(4) {
			pw := 2 + rand.Intn(2)
			for y := y0; y < y1; y++ {
				for dx := 0; dx < pw; dx++ {
					solid(x+dx, y, HARD)
				}
			}
		}
	case SH_MAZE:
		// corridors on a grid (depth-first maze), walls of the normal rock
		cs := 7
		gw, gh := (W-4)/cs, (H-14)/cs
		if gw < 3 || gh < 3 {
			return
		}
		for y := 12; y < H-2; y++ {
			for x := 2; x < W-2; x++ {
				if w.mat[y*W+x] == EMPTY {
					w.mat[y*W+x] = rock
				}
			}
		}
		seen := make([]bool, gw*gh)
		cell := func(cx, cy int) {
			for dy := 1; dy < cs-2; dy++ {
				for dx := 1; dx < cs-2; dx++ {
					clear(2+cx*cs+dx, 12+cy*cs+dy)
				}
			}
		}
		stack := [][2]int{{gw / 2, 0}}
		seen[gw/2] = true
		cell(gw/2, 0)
		for len(stack) > 0 {
			c := stack[len(stack)-1]
			var nb [][2]int
			for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				nx, ny := c[0]+d[0], c[1]+d[1]
				if nx >= 0 && ny >= 0 && nx < gw && ny < gh && !seen[ny*gw+nx] {
					nb = append(nb, [2]int{nx, ny})
				}
			}
			if len(nb) == 0 {
				stack = stack[:len(stack)-1]
				continue
			}
			n := nb[rand.Intn(len(nb))]
			seen[n[1]*gw+n[0]] = true
			cell(n[0], n[1])
			// open the wall between c and n
			ax, ay := 2+c[0]*cs+cs/2, 12+c[1]*cs+cs/2
			bx, by := 2+n[0]*cs+cs/2, 12+n[1]*cs+cs/2
			for t := 0.0; t <= 1; t += 0.05 {
				x, y := int(float64(ax)+float64(bx-ax)*t), int(float64(ay)+float64(by-ay)*t)
				for d := -1; d <= 1; d++ {
					clear(x+d, y)
					clear(x, y+d)
				}
			}
			stack = append(stack, n)
		}
		// connect the maze to the launch chamber
		for y := 9; y < 14; y++ {
			for d := -1; d <= 1; d++ {
				clear(W/2+d, y)
			}
		}
	case SH_ISLANDS:
		// big open space with floating rock islands
		for y := 14; y < H-3; y++ {
			for x := 3; x < W-3; x++ {
				clear(x, y)
			}
		}
		n := W * H / 900
		for k := 0; k < n; k++ {
			cx, cy := 6+rand.Intn(W-12), 18+rand.Intn(H-24)
			rx, ry := 4+rand.Intn(7), 3+rand.Intn(4)
			for dy := -ry; dy <= ry; dy++ {
				for dx := -rx; dx <= rx; dx++ {
					if float64(dx*dx)/float64(rx*rx)+float64(dy*dy)/float64(ry*ry) <= 1 {
						solid(cx+dx, cy+dy, rock)
					}
				}
			}
		}
	case SH_CHASM:
		// long horizontal chasms across the level
		for y := 18; y < H-6; y += 14 + rand.Intn(8) {
			yy := float64(y)
			for x := 2; x < W-2; x++ {
				yy += (rand.Float64() - 0.5) * 1.2
				h := 2 + int(2*math.Sin(float64(x)*0.09)+2)
				for dy := 0; dy < h; dy++ {
					clear(x, int(yy)+dy)
				}
			}
		}
	}
}

// ---------------- special rooms ----------------

func decorateRooms(w *World) {
	kinds := rand.Perm(4)
	n := 1 + rand.Intn(2)
	for _, k := range kinds[:n] {
		for tries := 0; tries < 200; tries++ {
			x, y := 6+rand.Intn(w.W-30), 20+rand.Intn(w.H-34)
			if math.Hypot(float64(x+10-w.sx), float64(y+6-w.sy)) < 28 || !roomFree(w, x, y, 22, 14) {
				continue
			}
			switch k {
			case 0:
				roomDome(w, x, y)
			case 1:
				roomRuin(w, x, y)
			case 2:
				roomMine(w, x, y)
			case 3:
				roomFossil(w, x, y)
			}
			break
		}
	}
}

// roomFree: no bedrock or special pixels in the area
func roomFree(w *World, x, y, rw, rh int) bool {
	for dy := -1; dy <= rh; dy++ {
		for dx := -1; dx <= rw; dx++ {
			if !w.in(x+dx, y+dy) || x+dx < 1 || y+dy < 1 || x+dx >= w.W-1 || y+dy >= w.H-1 {
				return false
			}
			m := w.mat[w.idx(x+dx, y+dy)]
			if m == BEDROCK || mats[m].special {
				return false
			}
		}
	}
	return true
}

// crystal dome: round cavern lined with crystal, a crystal cluster inside
func roomDome(w *World, x, y int) {
	cx, cy := x+11, y+7
	for dy := -7; dy <= 7; dy++ {
		for dx := -11; dx <= 11; dx++ {
			d := float64(dx*dx)/121 + float64(dy*dy)/49
			switch {
			case d <= 0.62:
				w.set(cx+dx, cy+dy, EMPTY)
			case d <= 1:
				w.set(cx+dx, cy+dy, CRYSTAL)
			}
		}
	}
	for dy := 2; dy <= 5; dy++ {
		for dx := -(5 - dy); dx <= 5-dy; dx++ {
			w.set(cx+dx, cy+dy, CRYSTAL)
		}
	}
	w.set(cx, cy+1, BONUS)
}

// ruin: brick walls, pillars, a trapped altar (barrels and a curse)
func roomRuin(w *World, x, y int) {
	for dy := 0; dy < 12; dy++ {
		for dx := 0; dx < 20; dx++ {
			m := uint8(EMPTY)
			if dy == 0 || dy == 11 || dx == 0 || dx == 19 {
				m = OBSID
				if (dx+dy)%3 == 0 {
					m = BONE
				}
			}
			w.set(x+dx, y+dy, m)
		}
	}
	for _, px := range []int{5, 14} {
		for dy := 1; dy < 11; dy++ {
			w.set(x+px, y+dy, BONE)
		}
	}
	// entrances on both sides
	for dy := 8; dy <= 10; dy++ {
		w.set(x, y+dy, EMPTY)
		w.set(x+19, y+dy, EMPTY)
	}
	// altar with treasure, guarded by barrels
	for dx := 8; dx <= 11; dx++ {
		w.set(x+dx, y+10, OBSID)
	}
	w.set(x+9, y+9, SHARD)
	w.set(x+10, y+9, UPGRADE)
	for _, d := range [][2]int{{7, 9}, {7, 10}, {12, 9}, {12, 10}} {
		w.set(x+d[0], y+d[1], BARREL)
	}
	w.set(x+9, y+1, CURSE)
	w.set(x+10, y+1, CURSE)
}

// abandoned mine: a long tunnel with wooden supports, rails and ore carts
func roomMine(w *World, x, y int) {
	for dx := 0; dx < 22; dx++ {
		for dy := 0; dy < 6; dy++ {
			w.set(x+dx, y+dy, EMPTY)
		}
		w.set(x+dx, y+6, HARD) // rails bed
		if dx%5 == 0 {
			for dy := 0; dy < 6; dy++ {
				w.set(x+dx, y+dy, WOOD)
			}
			for k := -1; k <= 1; k++ {
				w.set(x+dx+k, y, WOOD)
			}
		}
	}
	// ore carts
	for _, cxx := range []int{3, 13} {
		for dx := 0; dx < 3; dx++ {
			w.set(x+cxx+dx, y+5, WOOD)
			w.set(x+cxx+dx, y+4, ORE)
			w.set(x+cxx+dx, y+3, ORE)
		}
		w.set(x+cxx+1, y+2, ORE)
	}
	w.set(x+19, y+5, SHARD)
}

// fossil: a skeleton embedded in rock; uncover it without breaking it
func roomFossil(w *World, x, y int) {
	shape := []string{
		"......XX......",
		".....XXXX.....",
		"..X.X.XX.X.X..",
		".XXXXXXXXXXXX.",
		"..X.X.XX.X.X..",
		"......XX......",
		"....XX..XX....",
		"...XX....XX...",
	}
	for dy, row := range shape {
		for dx, c := range row {
			if c == 'X' {
				w.set(x+4+dx, y+3+dy, FOSSIL)
			}
		}
	}
	w.fossil = true
}

// fossilCheck: reward once every fossil pixel is uncovered and none broken
func (g *Game) fossilCheck() {
	w := g.w
	if !w.fossil || g.fossilDone {
		return
	}
	n, open := 0, 0
	for i, m := range w.mat {
		if m != FOSSIL {
			continue
		}
		n++
		for _, o := range []int{1, -1, w.W, -w.W} {
			if w.mat[i+o] == EMPTY {
				open++
				break
			}
		}
	}
	if g.fossilBroken || n == 0 {
		return
	}
	if open == n {
		g.fossilDone = true
		g.splitters += 30
		g.totalScore += 2000 * g.depthV
		g.toast("Fossil freigelegt! +30 Splitter", cYellow)
		playSound(sndUnlock)
	}
}
