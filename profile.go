package main

import (
	"fmt"
	"math"
	"math/rand"
)

// Player profile: name, country and a fully customisable miner (people,
// skin, hair, beard, headgear, eyes, clothes, jetpack, flame and lamp).
// The same avatar is the playable character.

type Profile struct {
	Country int  `json:"country"`
	Race    int  `json:"race"`
	Skin    int  `json:"skin"`
	Hair    int  `json:"hair"`
	HairCol int  `json:"hairCol"`
	Beard   int  `json:"beard"`
	Hat     int  `json:"hat"`
	HatCol  int  `json:"hatCol"`
	Eyes    int  `json:"eyes"`
	EyeCol  int  `json:"eyeCol"`
	Top     int  `json:"top"`
	TopCol  int  `json:"topCol"`
	Pants   int  `json:"pants"`
	Boots   int  `json:"boots"`
	Pack    int  `json:"pack"`
	Flame   int  `json:"flame"`
	Lamp    int  `json:"lamp"`
	Set     bool `json:"set"`
}

type raceDef struct {
	name  string
	skins []uint32
}

var races = []raceDef{
	{"Mensch", []uint32{0xf0c8a0, 0xe0b088, 0xc89068, 0xa06a48, 0x7a4a30, 0x5a3420}},
	{"Zwerg", []uint32{0xf0c8a0, 0xe0b088, 0xc89068, 0xa06a48, 0x7a4a30}},
	{"Elf", []uint32{0xf8e0c8, 0xe8d0b8, 0xd0e8d0, 0xc8c0e8, 0x9ab0d0}},
	{"Ork", []uint32{0x6a9a4a, 0x5a8a3a, 0x7aa05a, 0x4a6a3a, 0x8a9a5a}},
	{"Goblin", []uint32{0x9ab040, 0x8aa830, 0xb0c050, 0x7a9030}},
	{"Echsenvolk", []uint32{0x4aa06a, 0x3a8a8a, 0x8ab040, 0xb06a3a, 0x6a6ab0}},
	{"Skelett", []uint32{0xf0f0e0, 0xd8d8c8, 0xc0c0b0}},
	{"Katzenvolk", []uint32{0xe8a050, 0x8a8a8a, 0xf0f0f0, 0x4a4a4a, 0xc87a3a}},
	{"Dämon", []uint32{0xc03030, 0x9a2040, 0x7a2a8a, 0xd04a2a}},
	{"Roboter", []uint32{0xa0a8b0, 0x8a8a9a, 0xc8a050, 0x5a7a9a}},
	{"Pilzling", []uint32{0xe8d8c0, 0xd0c0a8, 0xc8b0d0}},
	{"Geist", []uint32{0xd0e8ff, 0xe8e8ff, 0xc0ffe8}},
}

var countries = []struct{ code, name string }{
	{"DE", "Deutschland"}, {"AT", "Österreich"}, {"CH", "Schweiz"}, {"LI", "Liechtenstein"}, {"LU", "Luxemburg"},
	{"NL", "Niederlande"}, {"BE", "Belgien"}, {"FR", "Frankreich"}, {"IT", "Italien"}, {"ES", "Spanien"},
	{"PT", "Portugal"}, {"GB", "Großbritannien"}, {"IE", "Irland"}, {"DK", "Dänemark"}, {"NO", "Norwegen"},
	{"SE", "Schweden"}, {"FI", "Finnland"}, {"IS", "Island"}, {"PL", "Polen"}, {"CZ", "Tschechien"},
	{"SK", "Slowakei"}, {"HU", "Ungarn"}, {"SI", "Slowenien"}, {"HR", "Kroatien"}, {"BA", "Bosnien"},
	{"RS", "Serbien"}, {"RO", "Rumänien"}, {"BG", "Bulgarien"}, {"GR", "Griechenland"}, {"AL", "Albanien"},
	{"MK", "Nordmazedonien"}, {"TR", "Türkei"}, {"UA", "Ukraine"}, {"LT", "Litauen"}, {"LV", "Lettland"},
	{"EE", "Estland"}, {"RU", "Russland"}, {"US", "USA"}, {"CA", "Kanada"}, {"MX", "Mexiko"},
	{"BR", "Brasilien"}, {"AR", "Argentinien"}, {"CL", "Chile"}, {"CO", "Kolumbien"}, {"AU", "Australien"},
	{"NZ", "Neuseeland"}, {"JP", "Japan"}, {"KR", "Südkorea"}, {"CN", "China"}, {"IN", "Indien"},
	{"TH", "Thailand"}, {"VN", "Vietnam"}, {"PH", "Philippinen"}, {"ID", "Indonesien"}, {"ZA", "Südafrika"},
	{"EG", "Ägypten"}, {"MA", "Marokko"}, {"NG", "Nigeria"}, {"KE", "Kenia"}, {"IL", "Israel"},
	{"AE", "Emirate"}, {"SA", "Saudi-Arabien"}, {"IR", "Iran"}, {"KZ", "Kasachstan"}, {"--", "Unbekannt"},
}

var (
	hairNames  = []string{"Keine", "Kurz", "Lang", "Irokese", "Zopf", "Locken", "Scheitel", "Stachelig"}
	beardNames = []string{"Keiner", "Stoppeln", "Schnauzer", "Kinnbart", "Vollbart", "Zwergenbart"}
	hatNames   = []string{"Grubenhelm", "Keine", "Kapuze", "Zauberhut", "Krone", "Wikingerhelm", "Stirnband",
		"Piratenhut", "Zylinder", "Kochmütze", "Blumenkranz", "Ritterhelm", "Wollmütze"}
	eyeNames   = []string{"Punkte", "Groß", "Schlitz", "Leuchtend", "Augenklappe", "Brille", "Sonnenbrille", "Müde"}
	topNames   = []string{"Hemd", "Latzhose", "Rüstung", "Robe", "Weste", "Kapuzenpulli", "Tunika", "Mantel"}
	packNames2 = []string{"Standard", "Rakete", "Engel", "Fledermaus", "Propeller", "Fee", "Fass"}
	flameNames = []string{"Orange", "Blau", "Grün", "Lila", "Pink", "Weiß", "Regenbogen"}
	lampNames  = []string{"Gelb", "Weiß", "Blau", "Grün", "Rot", "Lila"}
)

type namedCol struct {
	name string
	c    uint32
}

var palCols = []namedCol{{"Schwarz", 0x3c3c50}, {"Braun", 0x8a5430}, {"Hellbraun", 0xc08048}, {"Blond", 0xf8d860},
	{"Rot", 0xe83c3c}, {"Orange", 0xff8a2a}, {"Weiß", 0xf4f4f4}, {"Grau", 0xa0a0b4}, {"Blau", 0x3a78ff},
	{"Hellblau", 0x6ad8ff}, {"Grün", 0x4ad04a}, {"Dunkelgrün", 0x2a8a4a}, {"Pink", 0xff6ac0}, {"Lila", 0xa04ae0},
	{"Gelb", 0xffd82a}, {"Bordeaux", 0xa02040}}
var eyeCols = []namedCol{{"Braun", 0x5a3a1a}, {"Blau", 0x3a7ad8}, {"Grün", 0x3a9a4a}, {"Grau", 0x7a8a9a},
	{"Bernstein", 0xf0a82a}, {"Rot", 0xd83030}, {"Violett", 0x9a4ad8}, {"Schwarz", 0x101010}}
var flameCols = [][2]uint32{{cYellow, cOrange}, {0xa0e0ff, 0x3a6ad8}, {0xb0ff80, 0x3a9a2a}, {0xe0a0ff, 0x8a3ab0},
	{0xffb0e0, 0xe03a90}, {cWhite, 0xb0b0c0}, {cYellow, cRedL}}
var lampCols = []uint32{cYellow, cWhite, 0x7ac8ff, 0x8aff8a, 0xff6a5a, 0xc08aff}

func colNames(cs []namedCol) []string {
	var out []string
	for _, c := range cs {
		out = append(out, c.name)
	}
	return out
}

func defaultProfile() Profile {
	return Profile{Country: 0, Race: 0, Skin: 1, Hair: 1, HairCol: 1, Hat: 0, HatCol: 14, Eyes: 0, EyeCol: 0,
		Top: 0, TopCol: 9, Pants: 1, Boots: 1, Set: true}
}

func randomProfile() Profile {
	p := Profile{Set: true}
	p.Country = rand.Intn(len(countries) - 1)
	p.Race = rand.Intn(len(races))
	p.Skin = rand.Intn(len(races[p.Race].skins))
	p.Hair, p.HairCol = rand.Intn(len(hairNames)), rand.Intn(len(palCols))
	p.Beard = rand.Intn(len(beardNames))
	p.Hat, p.HatCol = rand.Intn(len(hatNames)), rand.Intn(len(palCols))
	p.Eyes, p.EyeCol = rand.Intn(len(eyeNames)), rand.Intn(len(eyeCols))
	p.Top, p.TopCol = rand.Intn(len(topNames)), rand.Intn(len(palCols))
	p.Pants, p.Boots = rand.Intn(len(palCols)), rand.Intn(len(palCols))
	p.Pack, p.Flame, p.Lamp = rand.Intn(len(packNames2)), rand.Intn(len(flameCols)), rand.Intn(len(lampCols))
	return p
}

// ---------------- avatar construction ----------------

// avatar pixels in a 10 x 14 body grid (x may go below 0 / above 9 for wings, ears ...)
type avatar map[[2]int]uint32

func (a avatar) set(x, y int, c uint32) { a[[2]int{x, y}] = c }

// fillRow sets pixels x0..x1 on row y
func (a avatar) row(y, x0, x1 int, c uint32) {
	for x := x0; x <= x1; x++ {
		a.set(x, y, c)
	}
}

// buildAvatar: frame 0 stand, 1/2 walk, 3 hover; facing right
func buildAvatar(p *Profile, frame int, t float64) avatar {
	a := avatar{}
	kD := uint32(0x1a1a2a) // deliberate dark details (visor, patch, teeth)
	rc := p.Race % len(races)
	skin := races[rc].skins[p.Skin%len(races[rc].skins)]
	skinD := shade(skin, -40)
	hair := palCols[p.HairCol%len(palCols)].c
	hairD := shade(hair, -35)
	hatC := palCols[p.HatCol%len(palCols)].c
	hatD := shade(hatC, -45)
	top := palCols[p.TopCol%len(palCols)].c
	topD := shade(top, -40)
	pants := palCols[p.Pants%len(palCols)].c
	boots := shade(palCols[p.Boots%len(palCols)].c, -20)
	eye := eyeCols[p.EyeCol%len(eyeCols)].c
	lamp := lampCols[p.Lamp%len(lampCols)]
	metal, metalL := uint32(0x8a8a9a), uint32(0xc8c8d8)
	gold, white := uint32(cYellow), uint32(0xf0f0f0)

	// ---- legs ----
	ghost := rc == 11
	if ghost {
		// wavy tail instead of legs
		w := int(t*6) % 2
		a.row(11, 2, 7, skin)
		a.row(12, 3+w, 6, skin)
		a.set(4+w, 13, skin)
	} else {
		legs := [4][3]string{
			{"..PPPPPP..", "..PP..PP..", "..BB..BB.."},
			{"..PPPPPP..", ".PP....PP.", "BB......BB"},
			{"..PPPPPP..", "...PPPP...", "...BBBB..."},
			{"..PPPPPP..", ".PP..PP...", "BB..BB...."},
		}
		for r, line := range legs[frame%4] {
			for x, ch := range line {
				switch ch {
				case 'P':
					a.set(x, 11+r, pants)
				case 'B':
					a.set(x, 11+r, boots)
				}
			}
		}
	}
	// ---- torso ----
	for y := 8; y <= 10; y++ {
		a.row(y, 2, 7, top)
	}
	a.row(10, 2, 7, topD)
	switch p.Top % len(topNames) {
	case 0: // shirt: collar
		a.row(8, 4, 5, shade(top, 40))
	case 1: // dungarees
		a.row(9, 3, 6, pants)
		a.row(10, 3, 6, shade(pants, -20))
		a.set(3, 8, pants)
		a.set(6, 8, pants)
	case 2: // armour
		a.row(8, 3, 6, metalL)
		a.row(9, 3, 6, metal)
		a.row(10, 3, 6, top)
		a.set(5, 9, metalL)
	case 3: // robe down to the boots
		for y := 11; y <= 12; y++ {
			a.row(y, 2, 7, top)
		}
		a.row(12, 2, 7, topD)
		a.row(10, 3, 6, gold)
	case 4: // vest over a white shirt
		a.row(8, 4, 5, white)
		a.row(9, 4, 5, white)
	case 5: // hoodie: hood behind the head, pocket
		for y := 4; y <= 7; y++ {
			a.set(1, y, top)
		}
		a.set(2, 3, top)
		a.row(10, 4, 5, topD)
	case 6: // tunic with belt
		a.row(10, 3, 6, shade(hair, -30))
		a.set(5, 10, gold)
	case 7: // long coat
		for y := 11; y <= 12; y++ {
			a.set(2, y, top)
			a.set(7, y, top)
		}
		a.row(8, 3, 3, topD)
	}
	// ---- head ----
	for y := 3; y <= 6; y++ {
		a.row(y, 2, 7, skin)
	}
	a.row(7, 3, 6, skinD) // neck / chin
	a.set(2, 6, skinD)
	a.set(7, 6, shade(skin, -60)) // mouth
	// ---- race features (before hair) ----
	switch rc {
	case 2: // elf: long pointy ear at the back
		a.set(1, 5, skin)
		a.set(0, 4, skin)
		a.set(1, 4, skinD)
	case 3: // orc: tusk and heavy jaw
		a.set(7, 6, white)
		a.set(6, 7, skinD)
	case 4: // goblin: big ear and long nose
		a.set(1, 4, skin)
		a.set(0, 3, skin)
		a.set(1, 5, skinD)
		a.set(8, 5, skin)
	case 5: // lizardfolk: snout and back spikes
		a.set(8, 5, skin)
		a.set(8, 6, skinD)
		a.set(2, 4, skinD)
		a.set(1, 5, skinD)
	case 6: // skeleton: teeth
		a.row(6, 4, 7, kD)
		a.set(5, 6, white)
	case 7: // cat folk: ears and whiskers
		a.set(3, 2, skin)
		a.set(6, 2, skin)
		a.set(8, 6, white)
		a.set(8, 5, white)
	case 9: // robot: antenna and screen face
		a.set(5, 1, metal)
		a.set(5, 0, cRedL)
		a.set(5, 2, metal)
	}
	// ---- hair ----
	pilz := rc == 10
	if !pilz {
		switch p.Hair % len(hairNames) {
		case 1: // short
			a.row(3, 2, 7, hair)
			a.set(3, 4, hair)
		case 2: // long
			a.row(3, 2, 7, hair)
			for y := 4; y <= 8; y++ {
				a.set(2, y, hair)
				a.set(1, y, hairD)
			}
		case 3: // mohawk
			a.row(3, 2, 7, hair)
			a.set(4, 2, hair)
			a.set(5, 1, hair)
			a.set(4, 1, hairD)
			a.set(5, 2, hair)
			a.set(3, 2, hairD)
		case 4: // ponytail
			a.row(3, 2, 7, hair)
			a.set(2, 4, hair)
			a.set(1, 5, hair)
			a.set(1, 6, hair)
			a.set(0, 7, hairD)
		case 5: // curls
			a.row(2, 3, 6, hair)
			a.row(3, 2, 7, hairD)
			a.set(3, 3, hair)
			a.set(5, 3, hair)
			a.set(2, 4, hair)
		case 6: // side parting with fringe
			a.row(3, 2, 7, hair)
			a.set(6, 4, hair)
			a.set(5, 4, hairD)
		case 7: // spiky
			a.row(3, 2, 7, hair)
			a.set(3, 2, hair)
			a.set(5, 2, hair)
			a.set(7, 2, hair)
			a.set(4, 1, hairD)
			a.set(6, 1, hairD)
		}
	} else {
		// mushroom folk: a big spotted cap instead of hair
		hc := palCols[p.HairCol%len(palCols)].c
		a.row(1, 3, 6, hc)
		a.row(2, 1, 8, hc)
		a.row(3, 1, 8, shade(hc, -30))
		a.set(4, 1, white)
		a.set(2, 2, white)
		a.set(7, 2, white)
	}
	// ---- beard ----
	switch p.Beard % len(beardNames) {
	case 1:
		a.set(4, 6, hairD)
		a.set(6, 6, hairD)
	case 2:
		a.row(6, 5, 7, hair)
	case 3:
		a.set(6, 7, hair)
		a.set(6, 8, hairD)
	case 4:
		a.row(6, 3, 7, hair)
		a.row(7, 3, 7, hair)
		a.set(6, 5, eye)
	case 5: // dwarven beard down to the belt
		a.row(6, 3, 7, hair)
		for y := 7; y <= 10; y++ {
			a.row(y, 4, 6, hair)
			a.set(5, y, hairD)
		}
	}
	// ---- eyes ----
	switch p.Eyes % len(eyeNames) {
	case 0:
		a.set(6, 5, eye)
	case 1:
		a.set(6, 4, white)
		a.set(6, 5, eye)
	case 2:
		a.set(5, 5, eye)
		a.set(6, 5, eye)
	case 3:
		a.set(6, 5, lamp)
		a.set(7, 5, mix(lamp, skin, 0.5))
	case 4: // eye patch
		a.set(6, 5, kD)
		a.row(4, 2, 7, kD)
	case 5: // glasses
		a.row(5, 4, 7, metal)
		a.set(6, 5, white)
	case 6: // sunglasses
		a.row(5, 4, 7, kD)
	case 7: // tired
		a.set(6, 5, eye)
		a.set(6, 4, skinD)
	}
	if rc == 6 { // skeleton: dark sockets regardless of eye style
		a.set(6, 5, kD)
		a.set(5, 5, 0x5a1a2a)
	}
	if rc == 9 { // robot visor
		a.row(5, 4, 6, eye)
	}
	// ---- headgear ----
	if !pilz {
		switch p.Hat % len(hatNames) {
		case 0: // miner helmet with lamp
			a.row(2, 3, 6, hatC)
			a.set(7, 2, lamp)
			a.row(3, 2, 8, hatD)
		case 2: // hood
			a.row(2, 3, 6, hatC)
			for y := 3; y <= 7; y++ {
				a.set(2, y, hatC)
			}
			a.row(3, 3, 6, hatC)
			a.set(7, 3, hatD)
		case 3: // wizard hat
			a.set(7, -2, hatC)
			a.set(6, -1, hatC)
			a.row(0, 4, 6, hatC)
			a.row(1, 4, 6, hatC)
			a.row(2, 3, 6, hatC)
			a.set(5, 1, gold)
			a.row(3, 1, 8, hatD)
		case 4: // crown
			a.row(2, 3, 6, gold)
			a.set(3, 1, gold)
			a.set(5, 1, gold)
			a.set(6, 1, gold)
			a.set(4, 2, cRedL)
		case 5: // viking helmet with horns
			a.row(2, 3, 6, metal)
			a.row(3, 2, 7, metalL)
			a.set(1, 2, white)
			a.set(1, 1, white)
			a.set(8, 2, white)
			a.set(8, 1, white)
		case 6: // headband
			a.row(4, 2, 7, hatC)
			a.set(1, 5, hatC)
			a.set(0, 6, hatD)
		case 7: // pirate hat
			a.row(1, 3, 6, hatC)
			a.row(2, 2, 7, hatC)
			a.row(3, 1, 8, hatD)
			a.set(5, 2, white)
		case 8: // top hat
			a.row(-1, 3, 6, hatC)
			a.row(0, 3, 6, hatC)
			a.row(1, 3, 6, hatC)
			a.row(2, 3, 6, cRedL)
			a.row(3, 2, 7, hatD)
		case 9: // chef's hat
			a.row(0, 3, 6, white)
			a.row(1, 2, 7, white)
			a.row(2, 3, 6, 0xd8d8d8)
		case 10: // flower wreath
			for x := 2; x <= 7; x++ {
				a.set(x, 3, []uint32{gold, cRedL, white, cPink}[x%4])
			}
		case 11: // knight helmet (covers the face)
			a.row(2, 3, 6, metal)
			for y := 3; y <= 6; y++ {
				a.row(y, 3, 6, metal)
			}
			a.row(5, 4, 7, kD)
			a.row(3, 3, 6, metalL)
			a.set(4, 1, cRedL)
		case 12: // beanie with bobble
			a.row(2, 3, 6, hatC)
			a.row(3, 2, 7, hatD)
			a.set(4, 1, white)
		}
	}
	if rc == 8 { // demon horns above everything
		a.set(3, 2, 0xe8e0c0)
		a.set(3, 1, 0xe8e0c0)
		a.set(6, 2, 0xe8e0c0)
		a.set(7, 1, 0xe8e0c0)
	}
	return a
}

// drawAvatar draws the avatar with its feet at (cx, footY); u = pixel size
func drawAvatar(cx, footY, u int, p *Profile, frame int, flip bool, flying bool, t float64) {
	drawAvatarA(cx, footY, u, p, frame, flip, flying, t, true)
}

// drawAvatarA: arms=false leaves out the front arm (in game the slingshot
// arm is drawn separately)
func drawAvatarA(cx, footY, u int, p *Profile, frame int, flip bool, flying bool, t float64, arms bool) {
	x0 := cx - 5*u
	y0 := footY - 14*u
	px := func(x int) int {
		if flip {
			return x0 + (9-x)*u
		}
		return x0 + x*u
	}
	a := cachedAvatar(p, frame, flying, t, arms)
	// outline: dark ring around the shape for readability (drawn first so
	// the jetpack / wings stay attached to the body)
	for k := range a {
		for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			n := [2]int{k[0] + d[0], k[1] + d[1]}
			if _, ok := a[n]; !ok {
				fillRect(px(n[0]), y0+n[1]*u, u, u, cBlack)
			}
		}
	}
	for k, c := range a {
		fillRect(px(k[0]), y0+k[1]*u, u, u, c)
	}
}

// cachedAvatar: building and shading the sprite is costly, so finished
// sprites are kept per profile, pose and animation step
var avCache = map[string]avatar{}

func cachedAvatar(p *Profile, frame int, flying bool, t float64, arms bool) avatar {
	key := fmt.Sprintf("%v|%d|%v|%v|%d|%d|%d", *p, frame, flying, arms, int(math.Round(math.Sin(t*14))), int(t*6)%2, int(t*20)%2)
	if a, ok := avCache[key]; ok {
		return a
	}
	body := buildAvatar(p, frame, t)
	if arms {
		addArms(body, p, frame)
	}
	pk := avatar{}
	packPixels(pk, p, flying, t)
	for k, c := range pk {
		if _, ok := body[k]; !ok {
			body[k] = c
		}
	}
	a := shadeAvatar(body)
	if len(avCache) > 400 {
		avCache = map[string]avatar{}
	}
	avCache[key] = a
	return a
}

// drawPack: jetpack / wings on the back (left of the body when facing right)
func packPixels(a avatar, p *Profile, flying bool, t float64) {
	fc := flameCols[p.Flame%len(flameCols)]
	if p.Flame%len(flameCols) == 6 {
		fc = [2]uint32{ballColor(B_PRISM, t), ballColor(B_PRISM, t+0.4)}
	}
	flap := int(math.Round(math.Sin(t * 14))) // wing beat
	rect := func(x, y, w, h int, c uint32) {
		for yy := 0; yy < h; yy++ {
			for xx := 0; xx < w; xx++ {
				a.set(x+xx, y+yy, c)
			}
		}
	}
	flame := func(x, y int) {
		if !flying {
			return
		}
		l := 1 + int(t*20)%2
		rect(x, y, 2, l+1, fc[1])
		rect(x, y, 1, l, fc[0])
	}
	switch p.Pack % len(packNames2) {
	case 0: // standard tank
		rect(0, 8, 2, 4, cBlack)
		rect(0, 8, 2, 3, 0x7a7a84)
		rect(0, 8, 2, 1, 0xa8a8b4)
		flame(0, 12)
	case 1: // rocket
		rect(0, 6, 2, 6, cRedL)
		rect(0, 6, 2, 1, cWhite)
		rect(-1, 10, 1, 2, 0x8a1a1a)
		flame(0, 12)
	case 2, 3, 5: // feathered, bat or fairy wings
		kind := p.Pack % len(packNames2)
		wc := map[int]uint32{2: 0xf4f4ff, 3: 0x6a3a7a, 5: 0x9ae8ff}[kind]
		wd := map[int]uint32{2: 0xb8c8e8, 3: 0x3a1a4a, 5: 0xff8ad8}[kind]
		// wing columns from the back outwards: top row, height
		cols := [][2]int{{7, 4}, {6, 4}, {5, 4}, {5, 3}}
		for i, cl := range cols {
			x := 1 - i
			y := cl[0] - flap*(i/2)
			rect(x, y, 1, cl[1], wc)
			a.set(x, y+cl[1]-1, wd) // feather tips / membrane edge
		}
		if kind == 3 {
			a.set(-2, 4-flap, wd) // claw at the wing tip
		}
	case 4: // propeller on the back
		rect(0, 8, 2, 3, 0x6a6a74)
		if int(t*20)%2 == 0 {
			rect(-2, 7, 6, 1, 0xd8d8d8)
		} else {
			rect(0, 5, 1, 6, 0xd8d8d8)
		}
	case 6: // barrel
		rect(0, 7, 2, 5, 0x8a5a2e)
		rect(0, 8, 2, 1, 0x4a3a2a)
		rect(0, 10, 2, 1, 0x4a3a2a)
		flame(0, 12)
	}
}

// ---------------- profile screen ----------------

func (g *Game) prof() *Profile {
	if !g.meta.Prof.Set {
		g.meta.Prof = defaultProfile()
	}
	return &g.meta.Prof
}

// renderProfileBox: small character window in the top right of the title screen
func (g *Game) renderProfileBox() {
	p := g.prof()
	w, h := 150, 56
	x, y := fbW-w-8, 10
	hov := inRect(in.mx, in.my, x, y, w, h)
	acc := uint32(cGrey3)
	if g.meta.Frame != 0 {
		acc = g.meta.Frame
	}
	if hov {
		acc = cYellow
	}
	boxT(x, y, w, h, "CHARAKTER", acc)
	fillRect(x+8, y+8, 32, 42, 0x1a2a2c)
	drawAvatar(x+24, y+48, 3, p, 0, false, false, g.time)
	name := g.meta.Name
	if name == "" {
		name = "Namenlos"
	}
	drawText(x+48, y+12, clip(name, w-52), cWhite, 1)
	c := countries[p.Country%len(countries)]
	drawText(x+48, y+25, clip(c.name, w-52), cGrey3, 1)
	if g.meta.Title != "" {
		drawText(x+48, y+38, clip(g.meta.Title, w-52), cYellow, 1)
	} else {
		drawText(x+48, y+38, races[p.Race%len(races)].name, cGrey3, 1)
	}
	if hov && in.lPress {
		g.nameEdit = g.meta.Name
		g.st = ST_PROFILE
		playSound(sndSelect)
	}
}

func (g *Game) renderProfile() {
	p := g.prof()
	bx, by, bw, bh := 14, 10, fbW-28, fbH-20
	boxT(bx, by, bw, bh, "CHARAKTER & PROFIL", cYellow)
	// big preview on a pedestal, turning around now and then
	pw := 150
	fillRect(bx+12, by+16, pw, bh-60, 0x16242a)
	for k := 0; k < 6; k++ {
		fillRect(bx+12, by+16+(bh-60)*k/6, pw, 1, 0x1c2c32)
	}
	t := g.time
	flip := int(t/3)%2 == 1
	fly := int(t/2)%3 == 2
	frame := 0
	if fly {
		frame = 3
	} else if int(t/1.5)%2 == 1 {
		frame = 1 + int(t*6)%2
	}
	cx := bx + 12 + pw/2
	fy := by + 16 + (bh-60)/2 + 82
	if fly {
		fy -= 8 + int(math.Sin(t*4)*3)
	}
	fillEllipse(float64(cx), float64(by+16+(bh-60)/2+84), 44, 6, 0x0a1214)
	drawAvatar(cx, fy, 10, p, frame, flip, fly, t)
	if smallBtn(bx+12+pw/2-40, by+bh-38, 80, "ZUFÄLLIG", cTeal, true) {
		keep := p.Country // the country stays, only the look is rolled
		*p = randomProfile()
		p.Country = keep
		g.saveMeta()
	}
	// fields
	lx := bx + pw + 26
	cw := (bw - pw - 40) / 2
	row := 0
	rowY := func() int { return by + 18 + row*17 }
	label := func(s string, col int) (int, int) {
		x := lx + col*cw
		drawText(x, rowY()+2, s, cGrey3, 1)
		return x + 78, rowY()
	}
	// name
	x, y := label("Name", 0)
	if textField(x, y-3, 124, &g.nameEdit, true) {
		g.saveName()
	}
	if smallBtn(x+130, y, 50, "OK", cGreen, true) {
		g.saveName()
	}
	row++
	changed := false
	ch := func(col int, s string, v *int, opts []string) {
		x, y := label(s, col)
		if g.chooser(x, y, cw-86, v, opts) {
			changed = true
		}
	}
	cnames := make([]string, len(countries))
	for i, c := range countries {
		cnames[i] = c.name
	}
	rnames := make([]string, len(races))
	for i, r := range races {
		rnames[i] = r.name
	}
	ch(0, "Herkunft", &p.Country, cnames)
	ch(1, "Volk", &p.Race, rnames)
	row++
	skins := make([]string, len(races[p.Race%len(races)].skins))
	for i := range skins {
		skins[i] = fmt.Sprintf("Ton %d", i+1)
	}
	if p.Skin >= len(skins) {
		p.Skin = 0
	}
	ch(0, "Hautton", &p.Skin, skins)
	ch(1, "Augen", &p.Eyes, eyeNames)
	row++
	ch(0, "Frisur", &p.Hair, hairNames)
	ch(1, "Augenfarbe", &p.EyeCol, colNames(eyeCols))
	row++
	ch(0, "Haarfarbe", &p.HairCol, colNames(palCols))
	ch(1, "Bart", &p.Beard, beardNames)
	row++
	ch(0, "Kopf", &p.Hat, hatNames)
	ch(1, "Kopf-Farbe", &p.HatCol, colNames(palCols))
	row++
	ch(0, "Oberteil", &p.Top, topNames)
	ch(1, "Oberteil-F.", &p.TopCol, colNames(palCols))
	row++
	ch(0, "Hose", &p.Pants, colNames(palCols))
	ch(1, "Stiefel", &p.Boots, colNames(palCols))
	row++
	ch(0, "Rücken", &p.Pack, packNames2)
	ch(1, "Flamme", &p.Flame, flameNames)
	row++
	ch(0, "Lampe", &p.Lamp, lampNames)
	row++
	drawText(lx, rowY()+4, "Name und Herkunft erscheinen in der Online-Bestenliste.", 0x7a9a9e, 1)
	if changed {
		g.saveMeta()
	}
	if btn(button{bx + bw - 120, by + bh - 26, 104, 17, "FERTIG"}, true) || in.press[0x1B] {
		g.saveName()
		g.st = ST_TITLE
	}
}

func (g *Game) saveName() {
	if n := cleanName(g.nameEdit); n != "" {
		g.meta.Name = n
		g.nameEdit = n
	}
	g.saveMeta()
}

// shadeAvatar gives every colour region the 3-tone item look: highlight on
// the top edge, shadow on the bottom edge and the back side
func shadeAvatar(a avatar) avatar {
	out := avatar{}
	same := func(x, y int, c uint32) bool { v, ok := a[[2]int{x, y}]; return ok && v == c }
	for k, c := range a {
		x, y := k[0], k[1]
		up, dn := same(x, y-1, c), same(x, y+1, c)
		lf, rt := same(x-1, y, c), same(x+1, y, c)
		switch {
		case !up && (dn || lf || rt):
			out[k] = mix(c, 0xffffff, 0.28)
		case !dn && up:
			out[k] = shade(c, -38)
		case !lf && rt && up:
			out[k] = shade(c, -20)
		default:
			out[k] = c
		}
	}
	return out
}

// addArms: back arm (always) and front arm (only outside the game)
func addArms(a avatar, p *Profile, frame int) {
	rc := p.Race % len(races)
	skin := races[rc].skins[p.Skin%len(races[rc].skins)]
	top := palCols[p.TopCol%len(palCols)].c
	sw := 0
	if frame == 1 {
		sw = 1
	}
	a.set(8, 8, top)
	a.set(8, 9+sw, top)
	a.set(8, 10+sw, skin)
}
