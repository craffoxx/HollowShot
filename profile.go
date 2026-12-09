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
	SkHat   int  `json:"skHat,omitempty"` // monthly skins (set id, 0 = none)
	SkTop   int  `json:"skTop,omitempty"`
	SkPants int  `json:"skPants,omitempty"`
	SkBoots int  `json:"skBoots,omitempty"`
	SkSling int  `json:"skSling,omitempty"`
	SkPack  int  `json:"skPack,omitempty"`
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

// fine detail pixels in half-cell resolution (x2), drawn after smoothing.
// They are stored in the same map with an offset so the cache keeps them.
const fineOff = 500

func (a avatar) fine(fx, fy int, c uint32) { a[[2]int{fx + fineOff, fy + fineOff}] = c }

func isFine(k [2]int) bool { return k[0] >= fineOff/2 }

// cellIs: the cell exists and has colour c
func (a avatar) cellIs(x, y int, c uint32) bool { v, ok := a[[2]int{x, y}]; return ok && v == c }

// fillRow sets pixels x0..x1 on row y
func (a avatar) row(y, x0, x1 int, c uint32) {
	for x := x0; x <= x1; x++ {
		a.set(x, y, c)
	}
}

// buildAvatar: frame 0 stand, 1/2 walk, 3 hover; facing right.
// v1.25 layout: big head (rows 0-6) with a readable face and two eyes,
// small body (rows 7-10), legs (rows 11-13); colours are softened a little.
func buildAvatar(p *Profile, frame int, t float64) avatar {
	a := avatar{}
	kD := uint32(0x1e1a26) // deliberate dark details (visor, patch, teeth)
	rc := p.Race % len(races)
	skin := races[rc].skins[p.Skin%len(races[rc].skins)]
	skinD := shade(skin, -38)
	hair := soft(palCols[p.HairCol%len(palCols)].c)
	hairD := shade(hair, -35)
	hatC := soft(palCols[p.HatCol%len(palCols)].c)
	hatD := shade(hatC, -40)
	top := soft(palCols[p.TopCol%len(palCols)].c)
	topD := shade(top, -36)
	pants := soft(palCols[p.Pants%len(palCols)].c)
	boots := shade(soft(palCols[p.Boots%len(palCols)].c), -25)
	if s := p.skinOf(SK_PANTS); s != nil {
		pants = s.pants
	}
	if s := p.skinOf(SK_BOOTS); s != nil {
		boots = s.boots
	}
	eye := eyeCols[p.EyeCol%len(eyeCols)].c
	blink := avBlink(t) && p.Eyes%len(eyeNames) != 3 && rc != 9
	lamp := lampCols[p.Lamp%len(lampCols)]
	metal, metalL := uint32(0x8a8a9a), uint32(0xc4c4d0)
	gold, white := uint32(0xe8c040), uint32(0xeeeeee)
	rect := func(x, y, w, h int, c uint32) {
		for yy := 0; yy < h; yy++ {
			a.row(y+yy, x, x+w-1, c)
		}
	}
	pattern := func(y0 int, rows []string, cols map[rune]uint32) {
		for r, line := range rows {
			for x, ch := range line {
				if c, ok := cols[ch]; ok {
					a.set(x, y0+r, c)
				}
			}
		}
	}

	// ---- legs ----
	if rc == 11 { // ghost: wavy tail instead of legs
		w := int(t*6) % 2
		a.row(11, 3, 7, skin)
		a.row(12, 3+w, 6+w, skin)
		a.set(4+2*w, 13, skin)
	} else {
		legs := [4][3]string{
			{"...PPPPP..", "...PP.PP..", "...BB.BB.."},
			{"...PPPPP..", "..PP...PP.", ".BB.....BB"},
			{"...PPPPP..", "....PPP...", "....BBB..."},
			{"...PPPPP..", "..PP..PP..", ".BB..BB..."},
		}
		pattern(11, legs[frame%4][:], map[rune]uint32{'P': pants, 'B': boots})
	}
	// ---- torso ----
	rect(3, 7, 5, 4, top)
	a.row(10, 3, 7, topD)
	switch p.Top % len(topNames) {
	case 0: // shirt with a light collar
		a.set(5, 7, shade(top, 40))
	case 1: // dungarees
		rect(3, 9, 5, 2, pants)
		a.row(10, 3, 7, shade(pants, -20))
		a.set(4, 7, pants)
		a.set(6, 7, pants)
		a.set(4, 8, pants)
		a.set(6, 8, pants)
	case 2: // armour
		a.row(7, 4, 6, metalL)
		a.row(8, 3, 7, metal)
		a.set(5, 8, metalL)
	case 3: // robe down to the boots
		rect(3, 11, 5, 2, top)
		a.row(12, 3, 7, topD)
		a.row(9, 3, 7, gold)
	case 4: // vest over a white shirt
		a.set(5, 7, white)
		a.set(5, 8, white)
		a.set(5, 9, white)
	case 5: // hoodie: hood behind the head, pocket
		for y := 4; y <= 7; y++ {
			a.set(2, y, top)
		}
		a.row(10, 4, 6, topD)
	case 6: // tunic with belt
		a.row(9, 3, 7, shade(soft(0x8a5430), -10))
		a.set(5, 9, gold)
	case 7: // long coat
		a.set(3, 11, top)
		a.set(7, 11, top)
		a.set(3, 12, topD)
		a.set(7, 12, topD)
		a.set(4, 7, topD)
	}
	if s := p.skinOf(SK_BOOTS); s != nil && s.legs != nil && rc != 11 {
		s.legs(a, t)
	}
	if s := p.skinOf(SK_TOP); s != nil {
		s.top(a, t)
	}
	// ---- head: rounded, 7 wide ----
	a.row(1, 3, 7, skin)
	rect(2, 2, 7, 4, skin)
	a.row(6, 3, 7, skin)
	a.row(6, 3, 4, skinD)                  // jaw shadow at the back
	a.set(6, 6, shade(skin, -55))          // mouth
	a.set(8, 5, mix(skin, 0xff8080, 0.25)) // cheek
	// ---- race features ----
	switch rc {
	case 2: // elf: long pointy ear
		a.set(1, 3, skin)
		a.set(0, 2, skin)
		a.set(1, 4, skinD)
	case 3: // orc: tusk and heavy jaw
		a.row(6, 3, 8, skin)
		a.set(7, 6, white)
		a.set(8, 6, skinD)
	case 4: // goblin: big ear and long nose
		a.set(1, 3, skin)
		a.set(0, 2, skin)
		a.set(1, 4, skinD)
		a.set(9, 4, skin)
	case 5: // lizardfolk: snout and back spikes
		a.set(9, 4, skin)
		a.set(9, 5, skinD)
		a.set(1, 2, skinD)
		a.set(1, 4, skinD)
	case 6: // skeleton: grinning teeth
		a.row(5, 5, 8, white)
		a.set(6, 5, kD)
		a.set(8, 5, kD)
	case 7: // cat folk: ears and whiskers
		a.set(3, 0, skin)
		a.set(7, 0, skin)
		a.set(9, 4, white)
		a.set(9, 5, white)
	case 9: // robot: antenna
		a.set(5, 0, metal)
		a.set(5, -1, metal)
		a.set(5, -2, cRedL)
	}
	// ---- hair ----
	pilz := rc == 10
	if !pilz {
		switch p.Hair % len(hairNames) {
		case 1: // short
			a.row(1, 3, 7, hair)
			a.row(2, 2, 6, hair)
			a.set(2, 3, hair)
		case 2: // long
			a.row(1, 3, 7, hair)
			a.row(2, 2, 7, hair)
			for y := 3; y <= 8; y++ {
				a.set(2, y, hair)
				a.set(1, y, hairD)
			}
		case 3: // mohawk
			a.row(1, 4, 6, hair)
			a.row(0, 4, 6, hair)
			a.set(5, -1, hairD)
			a.set(2, 2, hairD)
		case 4: // ponytail
			a.row(1, 3, 7, hair)
			a.row(2, 2, 6, hair)
			a.set(1, 3, hair)
			a.set(1, 4, hair)
			a.set(0, 5, hairD)
		case 5: // curls
			a.row(0, 3, 7, hair)
			a.row(1, 2, 8, hairD)
			a.set(3, 1, hair)
			a.set(5, 1, hair)
			a.set(7, 1, hair)
			a.set(2, 2, hair)
			a.set(2, 3, hairD)
		case 6: // side parting with fringe
			a.row(1, 3, 7, hair)
			a.row(2, 2, 5, hair)
			a.set(7, 2, hair)
			a.set(8, 2, hairD)
		case 7: // spiky
			a.row(1, 3, 7, hair)
			a.row(2, 2, 6, hairD)
			a.set(3, 0, hair)
			a.set(5, 0, hair)
			a.set(7, 0, hair)
			a.set(4, -1, hairD)
			a.set(6, -1, hairD)
		}
	} else {
		// mushroom folk: a big spotted cap instead of hair
		hc := soft(palCols[p.HairCol%len(palCols)].c)
		a.row(-1, 4, 6, hc)
		a.row(0, 2, 8, hc)
		a.row(1, 1, 9, hc)
		a.row(2, 1, 9, shade(hc, -30))
		a.set(5, 0, white)
		a.set(3, 1, white)
		a.set(8, 1, white)
	}
	// ---- beard ----
	if !pilz {
		switch p.Beard % len(beardNames) {
		case 1: // stubble
			a.row(6, 5, 7, mix(skin, hair, 0.45))
		case 2: // moustache
			a.row(5, 5, 8, hair)
			a.set(5, 5, hairD)
		case 3: // goatee
			a.set(6, 6, hair)
			a.set(6, 7, hairD)
		case 4: // full beard
			a.row(5, 6, 8, hair)
			a.row(6, 3, 7, hair)
			a.row(7, 4, 6, hairD)
		case 5: // dwarven beard down to the belt
			a.row(5, 6, 8, hair)
			a.row(6, 3, 8, hair)
			for y := 7; y <= 10; y++ {
				a.row(y, 4, 7, hair)
				a.set(6, y, hairD)
			}
		}
	}
	// ---- eyes: far eye at x 5, near eye at x 7, two pixels tall ----
	eyes := func(cTop, cBot uint32) {
		for _, ex := range []int{5, 7} {
			a.set(ex, 3, cTop)
			a.set(ex, 4, cBot)
		}
	}
	dark := mix(eye, kD, 0.5)
	switch p.Eyes % len(eyeNames) {
	case 0: // dots
		eyes(dark, eye)
	case 1: // big
		eyes(white, eye)
		a.set(8, 3, white)
		a.set(4, 3, white)
	case 2: // slit
		a.set(5, 4, eye)
		a.set(7, 4, eye)
		a.set(5, 3, skinD)
		a.set(7, 3, skinD)
	case 3: // glowing
		eyes(lamp, mix(lamp, white, 0.5))
		a.set(8, 4, mix(lamp, skin, 0.5))
	case 4: // eye patch
		a.set(5, 3, dark)
		a.set(5, 4, eye)
		a.set(7, 3, kD)
		a.set(7, 4, kD)
		a.row(2, 2, 8, kD)
	case 5: // glasses
		eyes(dark, eye)
		a.set(4, 3, metal)
		a.set(6, 3, metal)
		a.set(8, 3, metal)
		a.set(4, 4, metal)
		a.set(8, 4, metal)
	case 6: // sunglasses
		a.row(3, 4, 8, kD)
		a.set(5, 4, kD)
		a.set(7, 4, kD)
		a.set(8, 3, 0x5a5a6a)
	case 7: // tired
		eyes(skinD, eye)
	}
	if blink {
		for _, ex := range []int{5, 7} {
			if a[[2]int{ex, 4}] == eye || a[[2]int{ex, 4}] == mix(lamp, white, 0.5) {
				a.set(ex, 3, skin)
				a.set(ex, 4, skinD)
			}
		}
	}
	if rc == 6 { // skeleton: dark sockets regardless of eye style
		eyes(kD, 0x5a1a2a)
	}
	if rc == 9 { // robot visor
		a.row(3, 4, 8, kD)
		a.row(4, 4, 8, kD)
		a.row(4, 5, 7, eye)
	}
	// ---- headgear ----
	if s := p.skinOf(SK_HAT); s != nil {
		s.hat(a, t)
	} else if !pilz {
		switch p.Hat % len(hatNames) {
		case 0: // miner helmet with lamp
			a.row(0, 3, 7, hatC)
			a.row(1, 2, 8, hatC)
			a.row(2, 1, 9, hatD)
			a.set(8, 1, lamp)
			a.set(4, 0, shade(hatC, 40))
		case 2: // hood
			a.row(0, 3, 7, hatC)
			a.row(1, 2, 8, hatC)
			for y := 2; y <= 7; y++ {
				a.set(2, y, hatC)
			}
			a.set(1, 4, hatD)
			a.set(8, 2, hatD)
		case 3: // wizard hat
			a.set(8, -3, hatC)
			a.set(7, -2, hatC)
			a.row(-1, 5, 6, hatC)
			a.row(0, 4, 6, hatC)
			a.row(1, 3, 7, hatC)
			a.set(5, 1, gold)
			a.row(2, 1, 9, hatD)
		case 4: // crown
			a.row(1, 3, 7, gold)
			a.set(3, 0, gold)
			a.set(5, 0, gold)
			a.set(7, 0, gold)
			a.set(5, 1, cRedL)
		case 5: // viking helmet with horns
			a.row(0, 3, 7, metal)
			a.row(1, 2, 8, metalL)
			a.set(1, 1, white)
			a.set(1, 0, white)
			a.set(9, 1, white)
			a.set(9, 0, white)
		case 6: // headband
			a.row(2, 2, 8, hatC)
			a.set(1, 3, hatC)
			a.set(0, 4, hatD)
		case 7: // pirate hat
			a.row(0, 3, 7, hatC)
			a.row(1, 2, 8, hatC)
			a.row(2, 1, 9, hatD)
			a.set(5, 1, white)
		case 8: // top hat
			rect(3, -2, 5, 3, hatC)
			a.row(0, 3, 7, cRedL)
			a.row(1, 2, 8, hatD)
		case 9: // chef's hat
			a.row(-1, 3, 7, white)
			a.row(0, 2, 8, white)
			a.row(1, 3, 7, 0xd8d8d8)
		case 10: // flower wreath
			for x := 2; x <= 8; x++ {
				a.set(x, 1, []uint32{gold, cRedL, white, cPink}[x%4])
			}
		case 11: // knight helmet (covers the face)
			rect(2, 0, 7, 6, metal)
			a.row(0, 3, 7, metalL)
			a.row(3, 4, 8, kD)
			a.set(5, -1, cRedL)
			a.set(4, -1, cRedL)
		case 12: // beanie with bobble
			a.row(0, 3, 7, hatC)
			a.row(1, 2, 8, hatC)
			a.row(2, 2, 8, hatD)
			a.set(5, -1, white)
		}
	}
	if rc == 8 { // demon horns above everything
		a.set(3, 0, 0xe8e0c0)
		a.set(3, -1, 0xe8e0c0)
		a.set(7, 0, 0xe8e0c0)
		a.set(8, -1, 0xe8e0c0)
	}
	avDetails(a, p, frame, rc, skin, hair, top, pants, boots, eye, blink)
	return a
}

// avDetails: fine pixels at half-cell size - eyes with whites and lashes,
// brows, a smile, hair shine, folds, buttons, belt, soles
func avDetails(a avatar, p *Profile, frame, rc int, skin, hair, top, pants, boots, eye uint32, blink bool) {
	skinD := shade(skin, -38)
	helm := p.Hat%len(hatNames) == 11 && p.SkHat == 0
	face := !helm && rc != 6 && rc != 9
	if face {
		// eyes look forward: white on the inner side, pupil and lash
		if e := p.Eyes % len(eyeNames); (e == 0 || e == 1 || e == 7) && !blink {
			dark := mix(eye, 0x1e1a26, 0.6)
			for _, ex := range []int{5, 7} {
				if !a.cellIs(ex, 4, eye) {
					continue
				}
				fx := 2 * ex
				a.fine(fx, 7, 0xf4f0ea)
				a.fine(fx, 8, 0xf4f0ea)
				a.fine(fx+1, 6, dark)
				a.fine(fx+1, 7, eye)
				a.fine(fx+1, 8, dark)
				a.fine(fx+1, 9, eye)
				if e != 1 {
					a.fine(fx, 6, skin)
					a.fine(fx, 9, skin)
				}
			}
		}
		// brows on skin or hair
		browC := shade(hair, -45)
		if p.Hair%len(hairNames) == 0 {
			browC = shade(skin, -60)
		}
		for _, ex := range []int{5, 7} {
			if a.cellIs(ex, 2, skin) || a.cellIs(ex, 2, hair) {
				a.fine(2*ex, 5, browC)
				a.fine(2*ex+1, 5, browC)
			}
		}
		// small smile instead of a block mouth (if no beard covers it)
		if b := p.Beard % len(beardNames); b == 0 || b == 1 || b == 3 {
			if a.cellIs(6, 6, shade(skin, -55)) {
				a.set(6, 6, skin)
			}
			mc := shade(skin, -70)
			a.fine(11, 12, mc)
			a.fine(12, 13, mc)
			a.fine(13, 13, mc)
			a.fine(14, 12, mc)
		}
		a.fine(16, 9, shade(skin, -22))           // nose
		a.fine(17, 11, mix(skin, 0xff7070, 0.35)) // blush
		if a.cellIs(2, 4, skin) {
			a.fine(5, 8, skinD) // ear
			a.fine(5, 9, skinD)
		}
	}
	// hair shine and strands
	if p.Hair%len(hairNames) != 0 && rc != 10 {
		for x := 1; x <= 8; x++ {
			for y := -1; y <= 2; y++ {
				if a.cellIs(x, y, hair) {
					if (x+y)%2 == 0 {
						a.fine(2*x, 2*y, mix(hair, cWhite, 0.3))
					}
					a.fine(2*x+1, 2*y+1, shade(hair, -30))
				}
			}
		}
	}
	// clothes (only the editor clothes, skins bring their own details)
	if p.SkTop == 0 {
		tp := p.Top % len(topNames)
		fold := shade(top, -28)
		if tp != 2 && tp != 1 {
			a.fine(9, 14, fold) // V collar
			a.fine(10, 15, fold)
			a.fine(11, 15, fold)
			a.fine(12, 14, fold)
			a.fine(7, 18, fold) // folds
			a.fine(14, 18, fold)
		}
		if tp == 0 || tp == 7 {
			bc := mix(top, cWhite, 0.55)
			a.fine(10, 17, bc)
			a.fine(10, 19, bc)
		}
		if tp == 4 {
			a.fine(11, 16, 0x5a5a6a)
			a.fine(11, 18, 0x5a5a6a)
		}
		if tp == 0 || tp == 5 || tp == 7 {
			for fx := 6; fx <= 15; fx++ {
				a.fine(fx, 20, 0x4a3222)
			}
			a.fine(10, 20, 0xe8c040)
			a.fine(11, 20, 0xe8c040)
		}
		if tp == 2 { // armour rivets
			a.fine(7, 17, 0xe8e8f0)
			a.fine(14, 17, 0xe8e8f0)
		}
	}
	// legs: knees and soles
	for x := 0; x <= 10; x++ {
		if a.cellIs(x, 12, pants) && p.SkPants == 0 {
			a.fine(2*x, 24, shade(pants, 18))
		}
		if a.cellIs(x, 13, boots) {
			a.fine(2*x, 27, shade(boots, -40))
			a.fine(2*x+1, 27, shade(boots, -40))
			a.fine(2*x, 26, mix(boots, cWhite, 0.3))
		}
	}
	// hand: knuckle line
	for y := 10; y <= 11; y++ {
		if a.cellIs(8, y, skin) {
			a.fine(17, 2*y+1, skinD)
		}
	}
}

// soft: takes the edge off loud colours (a little greyer and darker)
func soft(c uint32) uint32 {
	g := (cr(c) + cg(c) + cb(c)) / 3
	return scaleC(mix(c, rgb(g, g, g), 0.22), 0.92)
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
	if u < 2 {
		// tiny: plain blocks with a black ring
		for k := range a {
			if isFine(k) {
				continue
			}
			for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				n := [2]int{k[0] + d[0], k[1] + d[1]}
				if _, ok := a[n]; !ok {
					fillRect(px(n[0]), y0+n[1]*u, u, u, cBlack)
				}
			}
		}
		for k, c := range a {
			if !isFine(k) {
				fillRect(px(k[0]), y0+k[1]*u, u, u, c)
			}
		}
		return
	}
	// soft shadow on the ground
	for k := 0; k < u; k++ {
		hw := float64(4*u) * math.Sqrt(1-math.Pow(float64(2*k-u+1)/float64(u+1), 2))
		blendRect(cx-int(hw), footY+k-u/2, int(2*hw), 1, cBlack, 0.3)
	}
	g := smoothAvatar(avKey(p, frame, flying, t, arms), a, flip)
	// every cell is split in two halves (Scale2x): round heads, clean
	// diagonals; the edges of the halves follow the cell size exactly
	for gy, row := range g.c {
		cy0 := y0 + (g.y0*2+gy)*u/2
		cy1 := y0 + (g.y0*2+gy+1)*u/2
		for gx, c := range row {
			if c == 0 {
				continue
			}
			vx := g.x0*2 + gx // flipped already in smoothAvatar
			cx0 := x0 + vx*u/2
			cx1 := x0 + (vx+1)*u/2
			fillRect(cx0, cy0, cx1-cx0, cy1-cy0, c&0xffffff)
		}
	}
	// a tiny catchlight in each eye makes the face readable
	rc := p.Race % len(races)
	if e := p.Eyes % len(eyeNames); e != 3 && e != 4 && e != 6 && rc != 6 && rc != 9 && !avBlink(t) && u >= 3 {
		ec := eyeCols[p.EyeCol%len(eyeCols)].c
		for _, ex := range []int{5, 7} {
			if c, ok := a[[2]int{ex, 4}]; !ok || c != ec {
				continue
			}
			sx := ex
			if flip {
				sx = 9 - ex
			}
			fillRect(x0+(2*sx+1)*u/2, y0+(2*3+1)*u/2, maxi(1, u/3), maxi(1, u/3), cWhite)
		}
	}
}

type avGrid struct {
	x0, y0 int
	c      [][]uint32 // 0 = empty, colours are stored with bit 24 set
}

var avSmooth = map[string]avGrid{}

// smoothAvatar: outline, Scale2x and a fine rim light on the sprite map
func smoothAvatar(key string, a avatar, flip bool) avGrid {
	key += fmt.Sprint(flip)
	if r, ok := avSmooth[key]; ok {
		return r
	}
	minX, minY, maxX, maxY := 99, 99, -99, -99
	for k := range a {
		if isFine(k) {
			continue
		}
		minX, maxX = minI(minX, k[0]), maxi(maxX, k[0])
		minY, maxY = minI(minY, k[1]), maxi(maxY, k[1])
	}
	minX, minY, maxX, maxY = minX-1, minY-1, maxX+1, maxY+1
	W, H := maxX-minX+1, maxY-minY+1
	const set = 1 << 24
	outline := uint32(set | 0x120e16)
	src := make([][]uint32, H)
	for y := range src {
		src[y] = make([]uint32, W)
	}
	for k, c := range a {
		if isFine(k) {
			continue
		}
		x := k[0]
		if flip {
			x = 9 - x
		}
		src[k[1]-minY][x-(map[bool]int{false: minX, true: 9 - maxX}[flip])] = set | c
	}
	for y := 0; y < H; y++ {
		for x := 0; x < W; x++ {
			if src[y][x] != 0 && src[y][x] != outline {
				continue
			}
			for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				nx, ny := x+d[0], y+d[1]
				if nx >= 0 && ny >= 0 && nx < W && ny < H && src[ny][nx] != 0 && src[ny][nx] != outline {
					src[y][x] = outline
				}
			}
		}
	}
	at := func(x, y int) uint32 {
		if x < 0 || y < 0 || x >= W || y >= H {
			return 0
		}
		return src[y][x]
	}
	out := make([][]uint32, 2*H)
	for y := range out {
		out[y] = make([]uint32, 2*W)
	}
	for y := 0; y < H; y++ {
		for x := 0; x < W; x++ {
			B, D, E, F, Hh := at(x, y-1), at(x-1, y), at(x, y), at(x+1, y), at(x, y+1)
			e := [4]uint32{E, E, E, E}
			if B != Hh && D != F {
				if D == B {
					e[0] = D
				}
				if B == F {
					e[1] = F
				}
				if D == Hh {
					e[2] = D
				}
				if Hh == F {
					e[3] = F
				}
			}
			out[2*y][2*x], out[2*y][2*x+1], out[2*y+1][2*x], out[2*y+1][2*x+1] = e[0], e[1], e[2], e[3]
		}
	}
	// fine rim light on top edges, a touch of shade on the bottom edges
	for y := range out {
		for x, c := range out[y] {
			if c == 0 || c == outline {
				continue
			}
			if y > 0 && (out[y-1][x] == outline || out[y-1][x] == 0) {
				out[y][x] = set | mix(c&0xffffff, cWhite, 0.18)
			} else if y < len(out)-1 && (out[y+1][x] == outline || out[y+1][x] == 0) {
				out[y][x] = set | mix(c&0xffffff, cBlack, 0.18)
			}
		}
	}
	x0 := minX
	if flip {
		x0 = 9 - maxX
	}
	// fine details on top (only inside the sprite, never on the outline)
	for k, c := range a {
		if !isFine(k) {
			continue
		}
		fx, fy := k[0]-fineOff, k[1]-fineOff
		if flip {
			fx = 19 - fx
		}
		gx, gy := fx-2*x0, fy-2*minY
		if gy < 0 || gy >= len(out) || gx < 0 || gx >= len(out[gy]) {
			continue
		}
		if v := out[gy][gx]; v != 0 && v != outline {
			out[gy][gx] = set | c
		}
	}
	r := avGrid{x0, minY, out}
	if len(avSmooth) > 300 {
		avSmooth = map[string]avGrid{}
	}
	avSmooth[key] = r
	return r
}

// avBlink: the character blinks for a moment every few seconds
func avBlink(t float64) bool { return math.Mod(t, 3.7) < 0.13 }

func avKey(p *Profile, frame int, flying bool, t float64, arms bool) string {
	return fmt.Sprintf("%v|%d|%v|%v|%d|%d|%d|%v", *p, frame, flying, arms, int(math.Round(math.Sin(t*14))), int(t*6)%2, int(t*20)%2, avBlink(t))
}

// cachedAvatar: building and shading the sprite is costly, so finished
// sprites are kept per profile, pose and animation step
var avCache = map[string]avatar{}

func cachedAvatar(p *Profile, frame int, flying bool, t float64, arms bool) avatar {
	key := avKey(p, frame, flying, t, arms)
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
	if s := p.skinOf(SK_PACK); s != nil {
		s.pack(a, flying, t)
		return
	}
	fc := flameCols[p.Flame%len(flameCols)]
	if p.Flame%len(flameCols) == 6 {
		fc = [2]uint32{ballColor(B_PRISM, t), ballColor(B_PRISM, t+0.4)}
	}
	flap := int(math.Round(math.Sin(t * 14))) // wing beat
	rect := func(x, y, w, h int, c uint32) {
		x++ // the body starts at x = 3 since v1.25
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
			a.set(x+1, y+cl[1]-1, wd) // feather tips / membrane edge
		}
		if kind == 3 {
			a.set(-1, 4-flap, wd) // claw at the wing tip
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
	// skin slot machine right below the character
	set := currentSkinSet()
	sy := y + h + 8
	sh := 34
	shov := inRect(in.mx, in.my, x, sy, w, sh)
	sacc := set.col
	if shov || (g.meta.Tokens > 0 && int(g.ttime*2)%2 == 0) {
		sacc = cYellow
	}
	boxT(x, sy, w, sh, "SKIN-AUTOMAT", sacc)
	for k := 0; k < 3; k++ {
		rx := x + 8 + k*15
		fillRect(rx, sy+9, 13, 17, 0xf0ead8)
		drawSlotIcon(rx+6, sy+17, 1, (int(g.ttime*1.5)+k*2)%(NSK+1), set.col)
	}
	drawText(x+56, sy+10, clip(set.name, w-60), set.col, 1)
	tc := uint32(0x9c9c9c)
	if g.meta.Tokens > 0 {
		tc = cYellow
	}
	drawText(x+56, sy+21, fmt.Sprintf("Token: %d", g.meta.Tokens), tc, 1)
	if shov && in.lPress {
		g.st = ST_SLOTS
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
		keep := *p // country and worn skins stay, only the look is rolled
		*p = randomProfile()
		p.Country = keep.Country
		p.SkHat, p.SkTop, p.SkPants, p.SkBoots, p.SkSling, p.SkPack = keep.SkHat, keep.SkTop, keep.SkPants, keep.SkBoots, keep.SkSling, keep.SkPack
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
	// monthly skins from the slot machine: only parts you own can be chosen
	drawText(lx, rowY()+4, "Skins aus dem Skin-Automaten:", 0x9fe4ff, 1)
	row++
	for s := 0; s < NSK; s++ {
		opts, ids := []string{"Aus"}, []int{0}
		for _, set := range skinSets {
			if g.ownsSkin(set.id, s) {
				opts, ids = append(opts, set.parts[s]), append(ids, set.id)
			}
		}
		cur := 0
		for i, id := range ids {
			if id == *p.skinPtr(s) {
				cur = i
			}
		}
		x, y := label(skSlotNames[s], s%2)
		if len(opts) == 1 {
			drawText(x+4, y+2, "Skin-Automat", 0x5a6a6a, 1)
		} else if g.chooser(x, y, cw-86, &cur, opts) {
			*p.skinPtr(s) = ids[cur]
			changed = true
		}
		if s%2 == 1 {
			row++
		}
	}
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
		if isFine(k) {
			out[k] = c
			continue
		}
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
	top = soft(top)
	if s := p.skinOf(SK_TOP); s != nil {
		top = s.topC
	}
	a.set(8, 8, top)
	a.set(8, 9+sw, top)
	a.set(8, 10+sw, skin)
}
