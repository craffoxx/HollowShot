package main

import (
	"math"
)

// The 47 hand-made ball types added to the 12 originals (+ Paria).
// Every type has its own mechanic; the bonus effects (traits) turn them
// into the 300 balls of the catalog.

type newBallType struct {
	id           int
	name, desc   string
	col          uint32
	speed, cost  float64
	dmg0, dmgL   float64
	life0, lifeL float64
	power, str   float64
	motif        int
	suffix       []string
	dup          []int // traits that would only repeat the base mechanic
}

// child ball kinds (spawned pieces that ignore the parent mechanic)
const (
	CK_NONE = iota
	CK_SHARD
	CK_BEE
	CK_PELLET
	CK_TIMED
	CK_CLONE
)

var newBallTypes = []newBallType{
	{B_BOOM, "Bumerangkugel", "Fliegt hinaus und kehrt zu dir zurück - auf dem Rückweg durchschlägt sie alles. Dreimal.", 0xd8a040, 46, 30, 2.0, 0.7, 30, 6, 0.9, 1.8, 0, []string{"bumerang", "sichel", "rückkehrer", "wender"}, nil},
	{B_ZICK, "Zickzackkugel", "Springt im Zickzack durch die Höhle und trifft dabei weit gestreut.", 0xe8e040, 44, 22, 1.2, 0.5, 20, 6, 0.6, 1.4, 1, []string{"zacken", "haken", "blitzer", "zickzack"}, []int{T_WIRR}},
	{B_SPIRAL, "Spiralkugel", "Dreht sich in einer immer größer werdenden Spirale nach außen.", 0x40c8b0, 40, 24, 1.1, 0.45, 22, 6, 0.6, 1.4, 2, []string{"spirale", "wirbel", "schnecke", "windung"}, nil},
	{B_HUEPF, "Hüpfkugel", "Wird von der Schwerkraft gezogen und springt wieder hoch - jede Landung erzeugt eine kleine Druckwelle.", 0x8ad84a, 38, 24, 1.1, 0.45, 22, 7, 0.7, 1.5, 3, []string{"hüpfer", "springer", "frosch", "flummi"}, []int{T_SCHWER}},
	{B_SCHLANGE, "Schlangenkugel", "Schlängelt sich in Wellen vorwärts und erwischt so auch Pixel neben ihrer Bahn.", 0x6ab04a, 40, 22, 1.1, 0.45, 20, 6, 0.6, 1.4, 4, []string{"schlange", "welle", "aal", "otter"}, nil},
	{B_RAKETE, "Raketenkugel", "Wird ständig schneller - und je schneller sie ist, desto härter trifft sie.", 0xe84a3a, 26, 34, 1.0, 0.4, 16, 5, 1.0, 1.9, 5, []string{"rakete", "düse", "komet", "geschoss"}, []int{T_FLINK, T_TRAEGE}},
	{B_WUCHT, "Wuchtkugel", "Langsam wie eine Schnecke, aber jeder Treffer zertrümmert auch die Nachbarpixel.", 0x8a7a6a, 15, 34, 4.5, 1.6, 30, 8, 1.0, 2.0, 6, []string{"wucht", "fels", "koloss", "ramme"}, []int{T_FLINK, T_TRAEGE, T_GROSS}},
	{B_TELE, "Teleportkugel", "Springt immer wieder ein Stück nach vorne und reißt am Zielort ein Loch.", 0xb070e8, 34, 36, 1.2, 0.45, 18, 5, 1.1, 2.0, 7, []string{"springer", "phase", "sprung", "riss"}, nil},
	{B_PENDEL, "Pendelkugel", "Schwingt vor und zurück und bearbeitet so immer wieder dieselbe Stelle.", 0xc0a0ff, 40, 24, 1.5, 0.55, 22, 6, 0.7, 1.5, 8, []string{"pendel", "schaukel", "uhrwerk", "taktgeber"}, nil},
	{B_TRABANT, "Trabantkugel", "Umkreist dich in wachsendem Abstand und frisst sich durch alles um dich herum.", 0x6ad8ff, 30, 40, 1.1, 0.45, 99, 0, 1.2, 2.1, 9, []string{"trabant", "mond", "wächter", "satellit"}, nil},
	{B_MAGNET, "Magnetkugel", "Wird von Erz und Kristallen angezogen und richtet daran doppelten Schaden an.", 0xd04040, 40, 28, 1.2, 0.5, 20, 6, 0.8, 1.6, 10, []string{"magnet", "anker", "sucher", "eisen"}, nil},
	{B_GUMMI, "Gummikugel", "Wird mit jedem Abprall schneller und stärker.", 0xff7ab0, 36, 24, 0.9, 0.35, 24, 7, 0.7, 1.5, 11, []string{"gummi", "flummi", "ball", "bounce"}, nil},
	{B_KOMET, "Kometenkugel", "Ihr glühender Schweif schürft das Gestein entlang ihrer Bahn ab.", 0xffb04a, 44, 30, 1.0, 0.4, 18, 6, 0.9, 1.7, 12, []string{"komet", "schweif", "sternschnuppe", "meteor"}, nil},
	{B_SCHOCK, "Schockwellenkugel", "Jeder Treffer sendet eine Druckwelle aus, die einen ganzen Ring beschädigt.", 0x9ad0ff, 40, 34, 1.0, 0.4, 16, 5, 1.0, 1.9, 13, []string{"welle", "puls", "schock", "druck"}, []int{T_GROSS}},
	{B_SPLITTER, "Splitterkugel", "Zersplittert bei jedem Treffer in drei scharfe Splitter, die weiterfliegen.", 0x6ab0d8, 42, 30, 1.0, 0.4, 16, 5, 0.9, 1.8, 14, []string{"splitter", "scherbe", "glas", "dorn"}, nil},
	{B_SAEURE, "Säurekugel", "Ätzt sich bei jedem Treffer senkrecht nach unten durch das Gestein.", 0xa8e830, 40, 28, 1.0, 0.4, 18, 5, 0.8, 1.6, 15, []string{"säure", "ätzer", "tropfen", "lauge"}, nil},
	{B_JUWEL, "Juwelkugel", "Veredelt, was sie trifft: dreifache Punkte, dafür etwas weniger Schaden.", 0x40e8d0, 42, 30, 0.8, 0.3, 20, 6, 0.8, 1.6, 16, []string{"juwel", "edelstein", "smaragd", "saphir"}, []int{T_GIERIG, T_BILLIG}},
	{B_HAMMER, "Hammerkugel", "Schlägt bei jedem Treffer eine breite Schneise quer zur Flugrichtung.", 0xa0a0b0, 34, 30, 1.2, 0.45, 16, 5, 0.9, 1.8, 17, []string{"hammer", "keule", "faust", "amboss"}, nil},
	{B_LANZE, "Lanzenkugel", "Jeder Treffer stößt eine Lanze tief in Flugrichtung ins Gestein.", 0xe0d090, 46, 30, 1.0, 0.4, 16, 5, 0.9, 1.8, 18, []string{"lanze", "speer", "stachel", "pike"}, nil},
	{B_KREUZ, "Kreuzkugel", "Jeder Treffer schlägt ein Kreuz in alle vier Richtungen.", 0xf0f0a0, 40, 30, 1.0, 0.4, 16, 5, 0.9, 1.8, 19, []string{"kreuz", "stern", "kompass", "rose"}, nil},
	{B_ECHO, "Echokugel", "Jeder Treffer hallt einen Moment später an derselben Stelle noch einmal nach.", 0xb0b0ff, 40, 30, 1.1, 0.4, 18, 5, 0.9, 1.7, 20, []string{"echo", "hall", "nachklang", "widerhall"}, nil},
	{B_BEBEN, "Bebenkugel", "Lässt bei jedem Treffer die Erde beben: zufällige Pixel im Umkreis brechen.", 0xa07a4a, 36, 32, 1.0, 0.4, 16, 5, 1.0, 1.8, 21, []string{"beben", "erdstoß", "riss", "grollen"}, nil},
	{B_WURZEL, "Wurzelkugel", "Treibt bei jedem Treffer Wurzeln ins Gestein, die sich ihren Weg suchen.", 0x7a5a2a, 38, 28, 1.0, 0.4, 18, 5, 0.9, 1.7, 22, []string{"wurzel", "ranke", "keim", "trieb"}, nil},
	{B_SPORE, "Sporenkugel", "Verstreut Sporen, die kurz darauf in einer Wolke aufplatzen.", 0xc08ad0, 38, 30, 1.0, 0.4, 18, 5, 0.9, 1.7, 23, []string{"spore", "pilz", "bovist", "schimmel"}, nil},
	{B_BLASE, "Seifenblase", "Schwebt langsam nach oben und zerplatzt beim ersten Kontakt in einer großen Wolke.", 0xe0f4ff, 20, 24, 2.0, 0.8, 1, 0, 0.8, 1.6, 24, []string{"blase", "schaum", "perle", "kuppel"}, []int{T_INSTABIL, T_SCHWER}},
	{B_MAMPF, "Mampfkugel", "Frisst sich durch das Gestein und wird mit jedem Bissen größer.", 0xf0c040, 30, 38, 1.0, 0.4, 26, 7, 1.2, 2.1, 25, []string{"mampfer", "schlinger", "nimmersatt", "fresser"}, nil},
	{B_KLON, "Klonkugel", "Erschafft im Flug immer wieder kurzlebige Kopien von sich selbst.", 0x8ae0c0, 40, 34, 0.9, 0.35, 18, 5, 1.0, 1.9, 26, []string{"klon", "kopie", "doppel", "abbild"}, []int{T_SPALTEND}},
	{B_SPIEGEL, "Spiegelkugel", "Fängt Bossgeschosse in ihrer Nähe ab und schleudert ihre Kraft auf den Boss zurück.", 0x8aa0d8, 40, 34, 1.0, 0.4, 18, 5, 0.9, 1.7, 27, []string{"spiegel", "schild", "reflektor", "glanz"}, nil},
	{B_LASER, "Laserkugel", "Feuert immer wieder einen langen Laserstrahl in Flugrichtung.", 0xff4a6a, 40, 36, 0.9, 0.35, 16, 5, 1.1, 2.0, 28, []string{"laser", "strahl", "linse", "fokus"}, nil},
	{B_SAEGE, "Sägeblattkugel", "Ein rotierendes Sägeblatt, das ständig einen Ring um sich herum zerschneidet.", 0xc8c8d8, 36, 34, 0.9, 0.35, 20, 6, 1.0, 1.9, 29, []string{"säge", "klinge", "zahnrad", "schnitter"}, nil},
	{B_FEUERWERK, "Feuerwerkskugel", "Zündet nach kurzem Flug und zerspringt in acht bunte Funken.", 0xff5ad0, 44, 30, 1.0, 0.4, 14, 4, 1.0, 1.8, 30, []string{"rakete", "funke", "böller", "silvester"}, nil},
	{B_HAGEL, "Hagelkugel", "Lässt im Flug ständig kleine Körner nach unten regnen.", 0xb0d8ff, 40, 30, 0.9, 0.35, 18, 5, 0.9, 1.8, 31, []string{"hagel", "graupel", "wolke", "schauer"}, nil},
	{B_METEOR, "Meteorkugel", "Schwer wie ein Stein vom Himmel: harte Einschläge reißen Krater.", 0x8a5a4a, 40, 34, 1.4, 0.5, 16, 5, 1.0, 1.9, 32, []string{"meteor", "brocken", "einschlag", "krater"}, []int{T_SCHWER}},
	{B_WUERFEL, "Würfelkugel", "Jeder Treffer würfelt einen Zufallseffekt: Explosion, Frost, Feuer, Gift, Blitz oder doppelter Schaden.", 0xf0f0f0, 40, 32, 1.0, 0.4, 18, 5, 1.0, 1.8, 33, []string{"würfel", "zufall", "glück", "los"}, []int{T_KOSMISCH}},
	{B_ZEIT, "Zeitkugel", "Verlangsamt Bossgeschosse in ihrer Nähe fast bis zum Stillstand.", 0xe8d8a0, 36, 36, 1.0, 0.4, 20, 6, 0.9, 1.7, 34, []string{"uhr", "sanduhr", "zeiger", "chronos"}, nil},
	{B_NETZ, "Netzkugel", "Spannt zwischen ihren letzten Treffern Fäden, die alles dazwischen zerschneiden.", 0x6a6a8a, 40, 32, 0.9, 0.35, 18, 5, 1.0, 1.8, 35, []string{"netz", "spinne", "faden", "gespinst"}, nil},
	{B_ANKER, "Ankerkugel", "Bleibt am ersten Ziel haften und zermahlt dort eine Weile alles um sich herum.", 0x5a6a7a, 40, 32, 1.0, 0.4, 99, 0, 1.0, 1.9, 36, []string{"anker", "haken", "klammer", "nagel"}, nil},
	{B_GESCHUETZ, "Geschützkugel", "Setzt sich fest und feuert als kleiner Geschützturm auf alles in der Nähe.", 0x7a8a5a, 40, 38, 1.0, 0.4, 99, 0, 1.1, 2.0, 37, []string{"turm", "kanone", "geschütz", "wache"}, nil},
	{B_MINE, "Minenkugel", "Legt im Flug Minen, die kurz darauf hochgehen.", 0x6a6a4a, 38, 34, 1.0, 0.4, 18, 5, 1.0, 1.9, 38, []string{"mine", "falle", "zünder", "sprengsatz"}, []int{T_EXPLOSIV}},
	{B_PLANET, "Planetenkugel", "Zwei kleine Monde umkreisen sie und beschädigen alles, was sie streifen.", 0x4a8ae8, 38, 34, 1.0, 0.4, 20, 6, 1.0, 1.9, 39, []string{"planet", "welt", "erde", "gaia"}, nil},
	{B_PLASMA, "Plasmakugel", "Verbindet sich mit deinen anderen Kugeln durch Plasmabögen, die alles dazwischen treffen.", 0xd06aff, 40, 34, 0.9, 0.35, 18, 5, 1.0, 1.8, 40, []string{"plasma", "bogen", "äther", "glimmer"}, nil},
	{B_ZWILLING, "Zwillingskugel", "Fliegt als Paar - zwischen beiden Kugeln spannt sich ein schneidender Strahl.", 0xff9a6a, 40, 34, 0.8, 0.3, 18, 5, 1.0, 1.9, 41, []string{"zwilling", "paar", "duo", "gespann"}, nil},
	{B_SCHROT, "Schrotkugel", "Wird mit vier zusätzlichen Schrotkörnern in einem Fächer abgefeuert.", 0x9a8a7a, 44, 30, 1.0, 0.4, 16, 5, 1.0, 1.8, 42, []string{"schrot", "fächer", "salve", "streuer"}, nil},
	{B_SENKBLEI, "Senkbleikugel", "Fällt nach unten und bohrt sich dabei senkrecht durch das Gestein.", 0x5a5a6a, 36, 32, 1.4, 0.5, 18, 5, 0.9, 1.8, 43, []string{"senkblei", "lot", "gewicht", "bleifuß"}, []int{T_SCHWER}},
	{B_SCHATZ, "Schatzkugel", "Findet beim Graben immer wieder Splitter - an Erz und Kristallen besonders oft.", 0xffd860, 40, 34, 0.9, 0.35, 18, 5, 0.9, 1.6, 44, []string{"schatz", "beute", "taler", "dukat"}, nil},
	{B_SCHWARM, "Schwarmkugel", "Entlässt im Flug kleine Bienen, die selbstständig Pixel und Bosse angreifen.", 0xe8c020, 38, 36, 0.9, 0.35, 18, 5, 1.1, 2.0, 45, []string{"schwarm", "biene", "stock", "imme"}, nil},
	{B_ZUENDER, "Fernzünder", "Bleibt scharf, bis du noch einmal klickst - dann explodiert sie. Belohnt gutes Timing.", 0xff8040, 34, 32, 0.6, 0.25, 22, 6, 1.0, 1.9, 47, []string{"zünder", "lunte", "sprengsatz", "zündkapsel"}, []int{T_EXPLOSIV}},
	{B_PHOENIX, "Phönixkugel", "Verglüht am Ende ihrer Zeit - und wird einmal mit frischer Kraft neu geboren.", 0xff9a30, 40, 36, 1.0, 0.4, 20, 6, 1.1, 2.0, 48, []string{"phönix", "asche", "feuervogel", "glut"}, []int{T_EWIG}},
	{B_GEWITTER, "Gewitterkugel", "Lädt sich bei jedem Abprall auf und entlädt sich nach 10 Ladungen in einem Donnerschlag.", 0xe8e060, 40, 34, 0.9, 0.35, 22, 7, 1.0, 1.8, 49, []string{"gewitter", "donner", "sturm", "wolke"}, []int{T_GELADEN}},
	{B_LAWINE, "Lawinenkugel", "Rollt bergab und wird dabei immer größer, schneller und härter.", 0xd8f0ff, 30, 32, 0.8, 0.3, 22, 6, 1.0, 1.8, 50, []string{"lawine", "schneeball", "rollbrocken", "geröll"}, []int{T_SCHWER, T_GROSS}},
	{B_TESLA, "Teslakugel", "Setzt sich als Spule fest. Zwischen deinen Spulen springen Blitze über.", 0x60c8ff, 36, 36, 0.7, 0.3, 30, 6, 1.1, 2.0, 51, []string{"spule", "tesla", "funke", "induktor"}, []int{T_GELADEN}},
	{B_GLETSCHER, "Gletscherkugel", "Lässt bei jedem Treffer Eiswände wachsen, die Bossgeschosse aufhalten.", 0xa8e8ff, 36, 32, 0.9, 0.35, 20, 6, 0.9, 1.7, 52, []string{"gletscher", "eisberg", "frostwall", "firn"}, []int{T_EISIG}},
	{B_REINIGER, "Reinigerkugel", "Wandelt Fäulnis in Punkte und Splitter um, statt sie nur zu zerstören.", 0x80f0c0, 40, 30, 0.9, 0.35, 20, 6, 0.9, 1.7, 53, []string{"reiniger", "läuterer", "heiler", "besen"}, []int{T_LAEUTERND}},
	{B_LAVA, "Lavakugel", "Schmilzt das Gestein unter sich, glühende Tropfen brennen sich nach unten durch.", 0xff6a20, 36, 32, 1.0, 0.4, 18, 5, 1.0, 1.8, 54, []string{"lava", "magma", "glutstrom", "schlacke"}, []int{T_BRENNEND}},
	{B_WASSER, "Wasserkugel", "Flutet Gänge mit Wasser. Frost lässt es gefrieren, Blitz leitet es weiter, Feuer verdampft es.", 0x4a9ae8, 40, 32, 0.7, 0.3, 22, 6, 1.0, 1.8, 55, []string{"welle", "flut", "quelle", "tropfen"}, nil},
	{B_LEIT, "Leitkugel", "Zieht deine anderen Kugeln magisch an und bündelt so ihre Kraft.", 0x40ffa0, 40, 32, 1.0, 0.4, 20, 6, 0.9, 1.7, 46, []string{"leitstern", "bake", "lotse", "funkfeuer"}, nil},
}

var newTypeOf = map[int]*newBallType{}

func init() {
	for i := range newBallTypes {
		t := &newBallTypes[i]
		newTypeOf[t.id] = t
		ballDefs[t.id] = BallDef{t.name, t.col, t.cost, t.speed, t.desc}
		basePower[t.id] = t.power
		baseStrength[t.id] = t.str
		baseSuffix[t.id] = t.suffix
		if len(t.dup) > 0 {
			baseDup[t.id] = t.dup
		}
	}
}

// ---------------- helpers ----------------

// areaDmg damages all cells within radius r (no explosion effects)
func (g *Game) areaDmg(x, y, r, d float64) {
	w := g.w
	ri := int(r) + 1
	cx, cy := int(x), int(y)
	for dy := -ri; dy <= ri; dy++ {
		for dx := -ri; dx <= ri; dx++ {
			fx, fy := float64(cx+dx)+0.5-x, float64(cy+dy)+0.5-y
			if fx*fx+fy*fy <= r*r && w.in(cx+dx, cy+dy) {
				g.damage(w.idx(cx+dx, cy+dy), d)
			}
		}
	}
	g.bossAreaDamage(x, y, r, d*1.5)
	g.enemyAreaDamage(x, y, r, d)
}

// lineDmg damages along a ray; stops at bedrock, the world edge or a boss
func (g *Game) lineDmg(x, y, dx, dy, ln, d float64, c uint32) (float64, float64) {
	w := g.w
	n := math.Hypot(dx, dy)
	if n == 0 {
		return x, y
	}
	dx, dy = dx/n, dy/n
	ex, ey := x, y
	last := -1
	bodies := g.bossBodies()
	for t := 0.0; t < ln; t += 0.5 {
		px, py := x+dx*t, y+dy*t
		ix, iy := int(px), int(py)
		if !w.in(ix, iy) {
			break
		}
		i := w.idx(ix, iy)
		if w.mat[i] == BEDROCK {
			break
		}
		ex, ey = px, py
		if i != last {
			last = i
			g.damage(i, d)
		}
		hit := false
		for _, bo := range bodies {
			if math.Hypot(px-bo.x, py-bo.y) < bo.r {
				g.hitPart(bo.part, d*2)
				hit = true
				break
			}
		}
		if hit {
			break
		}
	}
	// enemies on the ray are hit too
	sl := math.Hypot(ex-x, ey-y)
	for _, e := range g.enemies {
		if e.dead {
			continue
		}
		t := math.Max(0, math.Min(sl, (e.x-x)*dx+(e.y-y)*dy))
		if math.Hypot(x+dx*t-e.x, y+dy*t-e.y) < e.r+0.6 {
			g.damageEnemy(e, d)
		}
	}
	if len(g.lines) < 200 {
		g.lines = append(g.lines, LineFx{pts: []float64{x, y, ex, ey}, c: c, c2: cWhite, w: 2, life: 0.18, max: 0.18})
	}
	return ex, ey
}

// spawnChild creates a small piece that follows its own simple rules
func (g *Game) spawnChild(b *Ball, kind int, x, y, vx, vy, dmg, life, maxAge float64) *Ball {
	if len(g.balls)+len(g.spawnQ) >= 300 {
		return nil
	}
	dmg *= 1 + 0.08*float64(g.ups["brood"])
	c := &Ball{t: b.t, v: b.v, x: x, y: y, vx: vx, vy: vy, lvl: b.lvl, life: life, maxAge: maxAge,
		lastCell: -1, child: true, ck: kind, cd: dmg, scale: 0.45}
	g.spawnQ = append(g.spawnQ, c)
	return c
}

// passMove moves a ball through everything, damaging each new cell
func (g *Game) passMove(b *Ball, nx, ny float64, d float64) {
	w := g.w
	ix, iy := int(nx), int(ny)
	if ix < 1 || iy < 1 || ix >= w.W-1 || iy >= w.H-1 {
		return
	}
	b.x, b.y = nx, ny
	ci := iy*w.W + ix
	if ci != b.lastCell {
		b.lastCell = ci
		if w.mat[ci] != EMPTY && w.mat[ci] != BEDROCK {
			g.damage(ci, d)
			b.life -= 0.25
		}
	}
	if b.bossCD <= 0 {
		for _, bd := range g.bossBodies() {
			if math.Hypot(b.x-bd.x, b.y-bd.y) < bd.r+0.8 {
				b.bossCD = 0.15
				g.hitPart(bd.part, d*1.5)
				break
			}
		}
	}
}

func setSpeed(b *Ball, sp float64) {
	n := math.Hypot(b.vx, b.vy)
	if n > 0 {
		b.vx, b.vy = b.vx/n*sp, b.vy/n*sp
	}
}

// ---------------- hooks ----------------

// newSpawn: shot patterns and start values
func (g *Game) newSpawn(b *Ball, ang float64) {
	sp := math.Hypot(b.vx, b.vy)
	b.ang = ang
	b.sp0 = sp
	L := float64(b.lvl)
	switch b.t {
	case B_BOOM:
		b.charges = 3
	case B_TRABANT:
		b.maxAge = (5 + 0.8*L) * g.mods.life
		b.ax = math.Atan2(b.y-g.ly, b.x-g.lx)
	case B_ANKER, B_GESCHUETZ:
		b.maxAge = 12
	case B_BLASE:
		b.maxAge = 8
	case B_METEOR:
		b.charges = 3
	case B_ZWILLING:
		px, py := -math.Sin(ang)*0.9, math.Cos(ang)*0.9
		tw := *b
		tw.x, tw.y = b.x-px, b.y-py
		b.x, b.y = b.x+px, b.y+py
		tw.child = true
		tw.twin = b
		b.twin = &tw
		g.spawnQ = append(g.spawnQ, &tw)
	case B_SCHROT:
		for k := -2; k <= 2; k++ {
			if k == 0 {
				continue
			}
			a := ang + float64(k)*0.16
			s := sp * (0.9 + g.rnd()*0.2)
			g.spawnChild(b, CK_SHARD, b.x, b.y, math.Cos(a)*s, math.Sin(a)*s, g.bd(b)*0.6, 3, 3)
		}
	}
}

// newMove: returns true if the type moved the ball itself this sub-step
func (g *Game) newMove(b *Ball, s float64) bool {
	switch b.t {
	case B_BOOM:
		if b.phase == 1 {
			dx, dy := g.lx-b.x, g.ly-b.y
			d := math.Hypot(dx, dy)
			if d < 1.5 {
				b.charges--
				if b.charges <= 0 {
					b.dead = true
					return true
				}
				b.phase, b.st = 0, 0
				b.vx, b.vy = math.Cos(b.ang)*b.sp0, math.Sin(b.ang)*b.sp0
				return false
			}
			b.vx, b.vy = dx/d*b.sp0*1.2, dy/d*b.sp0*1.2
			g.passMove(b, b.x+b.vx*s, b.y+b.vy*s, g.bd(b))
			return true
		}
	case B_TRABANT:
		R := math.Min(2+b.age*2, 11)
		b.ax += s * 3.6
		nx, ny := g.lx+math.Cos(b.ax)*R, g.ly+math.Sin(b.ax)*R
		// tangential speed only (keeps the sub-step count small)
		b.vx, b.vy = -math.Sin(b.ax)*R*3.6, math.Cos(b.ax)*R*3.6
		g.passMove(b, nx, ny, g.bd(b)*1.5)
		return true
	case B_MAMPF:
		w := g.w
		nx, ny := b.x+b.vx*s, b.y+b.vy*s
		ix, iy := int(nx), int(ny)
		if !w.in(ix, iy) || w.mat[iy*w.W+ix] == BEDROCK {
			return false // bounce normally off bedrock
		}
		ci := iy*w.W + ix
		if ci != b.lastCell && w.mat[ci] != EMPTY {
			b.n++
			b.scale = math.Min(1.8, 1+float64(b.n)*0.04)
			b.life -= 0.8
		}
		b.lastCell = ci
		b.x, b.y = nx, ny
		if b.timer2 >= 0.08 {
			b.timer2 = 0
			g.areaDmg(b.x, b.y, 0.6+0.05*float64(minI(b.n, 30)), g.bd(b)*0.6)
		}
		return true
	case B_SENKBLEI:
		b.vy = math.Min(b.vy+25*s, 40) // the plumb bob really falls
		if b.vy > 0 {
			w := g.w
			nx, ny := b.x+b.vx*s*0.3, b.y+b.vy*s
			ix, iy := int(nx), int(ny)
			if !w.in(ix, iy) || w.mat[iy*w.W+ix] == BEDROCK {
				return false
			}
			ci := iy*w.W + ix
			if ci != b.lastCell && w.mat[ci] != EMPTY {
				g.damage(ci, g.bd(b)*1.5)
				g.damage(ci-1, g.bd(b)*0.6)
				g.damage(ci+1, g.bd(b)*0.6)
				b.life -= 0.5
				if g.rnd() < 0.4 {
					g.burst(b.x, b.y, 2, cGrey3, cGrey1, 10, 10, 0.3, 2)
				}
			}
			b.lastCell = ci
			b.x, b.y = nx, ny
			return true
		}
	case B_ANKER, B_GESCHUETZ:
		if b.stuck {
			return true
		}
	}
	return false
}

// newTick: steering and continuous effects (once per frame)
func (g *Game) newTick(b *Ball, dt float64) {
	L := float64(b.lvl)
	b.st += dt
	b.timer2 += dt
	sp := math.Hypot(b.vx, b.vy)
	switch b.t {
	case B_BOOM:
		if b.phase == 0 && b.st > 0.9 {
			b.phase = 1
		}
	case B_ZICK:
		if b.st > 0.22 {
			b.st = 0
			b.n++
			a := 0.8
			if b.n%2 == 0 {
				a = -0.8
			}
			b.vx, b.vy = rotate(b.vx, b.vy, a)
		}
	case B_SPIRAL:
		b.vx, b.vy = rotate(b.vx, b.vy, dt*7/(1+b.age*1.2))
	case B_HUEPF:
		b.vy += 45 * dt
	case B_SCHLANGE:
		f := math.Cos(b.ang)
		h := math.Sin(b.ang)
		lat := math.Cos(b.age*11) * b.sp0 * 0.75
		b.vx, b.vy = f*b.sp0-h*lat, h*b.sp0+f*lat
	case B_RAKETE:
		if sp < b.sp0*3 {
			setSpeed(b, sp*(1+1.3*dt))
		}
		if g.rnd() < 0.6 && len(g.parts) < 1400 {
			g.parts = append(g.parts, Part{b.x, b.y, -b.vx * 0.15, -b.vy * 0.15, 0.3, 0.3, 0, 2, cYellow, cRedL})
		}
	case B_TELE:
		if b.st > 0.8 {
			b.st = 0
			w := g.w
			n := math.Hypot(b.vx, b.vy)
			if n > 0 {
				tx, ty := b.x+b.vx/n*5, b.y+b.vy/n*5
				ix, iy := int(tx), int(ty)
				if ix > 1 && iy > 1 && ix < w.W-2 && iy < w.H-2 && w.mat[w.idx(ix, iy)] != BEDROCK {
					g.burst(b.x, b.y, 6, cWhite, 0xb070e8, 12, 0, 0.3, 2)
					b.x, b.y = tx, ty
					g.areaDmg(b.x, b.y, 1.3+0.15*L, g.bd(b)*1.2)
					g.ringFx(b.x, b.y, 1.6, 0xb070e8, 2)
				}
			}
		}
	case B_PENDEL:
		if b.st > 0.7 {
			b.st = 0
			b.vx, b.vy = -b.vx, -b.vy
		}
	case B_MAGNET:
		if b.st > 0.3 {
			b.st = 0
			w := g.w
			best, bd := -1, 1e9
			cx, cy := int(b.x), int(b.y)
			for dy := -12; dy <= 12; dy += 2 {
				for dx := -12; dx <= 12; dx += 2 {
					if !w.in(cx+dx, cy+dy) {
						continue
					}
					i := w.idx(cx+dx, cy+dy)
					if m := w.mat[i]; m == ORE || m == CRYSTAL {
						if d := float64(dx*dx + dy*dy); d < bd {
							best, bd = i, d
						}
					}
				}
			}
			b.target = best
		}
		if b.target >= 0 {
			w := g.w
			tx, ty := float64(b.target%w.W)+0.5, float64(b.target/w.W)+0.5
			a := math.Atan2(ty-b.y, tx-b.x)
			b.vx += math.Cos(a) * sp * 2.5 * dt
			b.vy += math.Sin(a) * sp * 2.5 * dt
			setSpeed(b, sp)
		}
	case B_KOMET:
		if b.timer2 > 0.08 {
			b.timer2 = 0
			w := g.w
			ix, iy := int(b.x), int(b.y)
			for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				if w.in(ix+d[0], iy+d[1]) {
					g.damage(w.idx(ix+d[0], iy+d[1]), g.bd(b)*0.35)
				}
			}
		}
		if g.rnd() < 0.7 && len(g.parts) < 1400 {
			g.parts = append(g.parts, Part{b.x, b.y, -b.vx * 0.05, -b.vy * 0.05, 0.5, 0.5, 0, 2, 0xffe080, cOrange})
		}
	case B_BLASE:
		b.vy -= 14 * dt
		if sp > 26 {
			setSpeed(b, 26)
		}
	case B_KLON:
		if b.st > 1.2 && b.n < 3 {
			b.st = 0
			b.n++
			a := g.rnd() * 6.283
			if c := g.spawnChild(b, CK_CLONE, b.x, b.y, math.Cos(a)*sp, math.Sin(a)*sp, g.bd(b)*0.7, 6, 4); c != nil {
				c.scale = 0.75
				g.burst(b.x, b.y, 5, cWhite, 0x8ae0c0, 12, 0, 0.3, 2)
			}
		}
	case B_SPIEGEL:
		r := 3.0 + 0.3*L
		kept := g.projs[:0]
		hits := 0
		for _, p := range g.projs {
			if math.Hypot(p.x-b.x, p.y-b.y) < r {
				hits++
				g.burst(p.x, p.y, 4, cWhite, 0xd8e8ff, 10, 0, 0.3, 2)
				continue
			}
			kept = append(kept, p)
		}
		g.projs = kept
		if hits > 0 {
			if bo, ok := g.nearestBody(b.x, b.y, 40); ok {
				g.bolt(b.x, b.y, bo.x, bo.y)
				g.hitPart(bo.part, g.bd(b)*2*float64(hits))
			}
		}
	case B_LASER:
		if b.st > 0.45 {
			b.st = 0
			g.lineDmg(b.x, b.y, b.vx, b.vy, 8+2*L, g.bd(b)*0.8, 0xff4a6a)
		}
	case B_SAEGE:
		if b.timer2 > 0.1 {
			b.timer2 = 0
			g.areaDmg(b.x, b.y, 1.5+0.1*L, g.bd(b)*0.35)
		}
	case B_FEUERWERK:
		if b.age > 1.6 || b.life < 2 {
			cols := []uint32{cRedL, cYellow, cGreen, cTeal, cPink, cOrange, cWhite, cPurple}
			for k := 0; k < 8; k++ {
				a := float64(k)*math.Pi/4 + g.rnd()*0.3
				if c := g.spawnChild(b, CK_SHARD, b.x, b.y, math.Cos(a)*30, math.Sin(a)*30, g.bd(b)*0.45, 3, 2.0); c != nil {
					c.col = cols[k]
				}
			}
			g.ringFx(b.x, b.y, 2.5, cPink, 0)
			g.burst(b.x, b.y, 12, cYellow, cPink, 26, 0, 0.5, 2)
			playSoundV(sndBoom, 0.5, 1.4)
			b.dead = true
		}
	case B_HAGEL:
		if b.st > 0.25 {
			b.st = 0
			g.spawnChild(b, CK_PELLET, b.x, b.y+0.5, b.vx*0.2, 10, g.bd(b)*0.6, 1, 3)
		}
	case B_METEOR:
		b.vy += 55 * dt
	case B_ZEIT:
		r := 6.0 + 0.5*L
		for i := range g.projs {
			p := &g.projs[i]
			if math.Hypot(p.x-b.x, p.y-b.y) < r {
				f := math.Max(0.2, 1-4*dt)
				p.vx *= f
				p.vy *= f
			}
		}
		if bo := g.boss; bo != nil && !bo.dead {
			if math.Hypot(bo.x-b.x, bo.y-b.y) < r {
				bo.slow = math.Max(bo.slow, 0.5)
			}
		}
	case B_ANKER:
		if b.stuck && b.timer2 > 0.2 {
			b.timer2 = 0
			g.areaDmg(b.x, b.y, 2+0.15*L, g.bd(b)*0.6)
			g.ringFx(b.x, b.y, 2, 0x8a9aaa, 2)
			if b.st > 2.5+0.3*L {
				b.dead = true
			}
		}
	case B_GESCHUETZ:
		if b.stuck && b.timer2 > 0.25 {
			b.timer2 = 0
			a := g.rnd() * 6.283
			if bo, ok := g.nearestBody(b.x, b.y, 18); ok {
				a = math.Atan2(bo.y-b.y, bo.x-b.x)
			}
			g.spawnChild(b, CK_SHARD, b.x, b.y, math.Cos(a)*40, math.Sin(a)*40, g.bd(b)*0.9, 3, 2)
			g.burst(b.x, b.y, 2, cWhite, cYellow, 10, 0, 0.2, 2)
			if b.st > 3+0.4*L {
				b.dead = true
			}
		}
	case B_MINE:
		if b.st > 0.6 && b.n < 4 {
			b.st = 0
			b.n++
			if c := g.spawnChild(b, CK_TIMED, b.x, b.y, 0, 0, g.bd(b)*0.75, 1, 1.5); c != nil {
				c.cr = 1.25 + 0.08*L
				c.scale = 0.5
			}
		}
	case B_PLANET:
		b.ax += dt * 7
		if b.timer2 > 0.08 {
			b.timer2 = 0
			w := g.w
			for k := 0; k < 2; k++ {
				a := b.ax + float64(k)*math.Pi
				mx, my := b.x+math.Cos(a)*1.9, b.y+math.Sin(a)*1.9
				if w.in(int(mx), int(my)) {
					g.damage(w.idx(int(mx), int(my)), g.bd(b)*0.5)
				}
				g.bossAreaDamage(mx, my, 0.8, g.bd(b)*0.5)
			}
		}
	case B_PLASMA:
		if b.st > 0.3 {
			b.st = 0
			links := 0
			for _, o := range g.balls {
				if o == b || o.dead || o.ck != CK_NONE || links >= 3 {
					continue
				}
				dx, dy := o.x-b.x, o.y-b.y
				if d := math.Hypot(dx, dy); d < 9 && d > 0.5 {
					g.lineDmg(b.x, b.y, dx, dy, d, g.bd(b)*0.3, 0xd06aff)
					links++
				}
			}
		}
	case B_ZWILLING:
		if tw := b.twin; tw != nil && !b.child && b.timer2 > 0.15 {
			b.timer2 = 0
			if tw.dead {
				b.twin = nil
			} else {
				dx, dy := tw.x-b.x, tw.y-b.y
				if d := math.Hypot(dx, dy); d < 7 && d > 0.3 {
					g.lineDmg(b.x, b.y, dx, dy, d, g.bd(b)*0.3, 0xff9a6a)
				}
			}
		}
	case B_SCHWARM:
		if b.st > 1.0 && b.n < 4 {
			b.st = 0
			b.n++
			a := g.rnd() * 6.283
			if c := g.spawnChild(b, CK_BEE, b.x, b.y, math.Cos(a)*20, math.Sin(a)*20, g.bd(b)*0.5, 3, 5); c != nil {
				c.col = cYellow
				c.target = -1
			}
		}
	case B_LEIT:
		for _, o := range g.balls {
			if o == b || o.dead || o.ck != CK_NONE {
				continue
			}
			dx, dy := b.x-o.x, b.y-o.y
			if d := math.Hypot(dx, dy); d < 10 && d > 1 {
				os := math.Hypot(o.vx, o.vy)
				o.vx += dx / d * os * 1.5 * dt
				o.vy += dy / d * os * 1.5 * dt
				setSpeed(o, os)
			}
		}
	}
}

// newHitMul: damage factor for a terrain hit of this ball type
func (g *Game) newHitMul(b *Ball, ci int) float64 {
	switch b.t {
	case B_RAKETE:
		if b.sp0 > 0 {
			return math.Hypot(b.vx, b.vy) / b.sp0
		}
	case B_PENDEL:
		return 1.3
	case B_MAGNET:
		if m := g.w.mat[ci]; m == ORE || m == CRYSTAL {
			return 2
		}
	case B_GUMMI:
		return 1 + 0.06*float64(minI(b.n, 25))
	case B_JUWEL:
		return 0.7
	}
	return 1
}

// newHit: impact mechanic after the normal damage; returns true when the
// ball passes through instead of bouncing
func (g *Game) newHit(b *Ball, ci int, d float64) bool {
	w := g.w
	L := float64(b.lvl)
	x, y := float64(ci%w.W)+0.5, float64(ci/w.W)+0.5
	switch b.t {
	case B_WUCHT:
		for _, o := range []int{1, -1, w.W, -w.W} {
			g.damage(ci+o, d*0.8)
		}
		g.shake = math.Min(g.shake+0.3, 3)
	case B_SCHOCK:
		g.areaDmg(x, y, 2.2+0.15*L, d*0.5)
		g.ringFx(x, y, 2.2, 0x9ad0ff, 2)
	case B_SPLITTER:
		sp := math.Hypot(b.vx, b.vy)
		base := math.Atan2(-b.vy, -b.vx)
		for k := -1; k <= 1; k++ {
			a := base + float64(k)*0.5
			g.spawnChild(b, CK_SHARD, b.x, b.y, math.Cos(a)*sp, math.Sin(a)*sp, d*0.5, 2, 1.5)
		}
	case B_SAEURE:
		for k := 1; k <= 4+b.lvl/2; k++ {
			g.damage(ci+k*w.W, d*(1-float64(k)*0.12))
		}
		g.burst(x, y, 4, 0xd0ff60, 0x5a8a20, 6, 20, 0.6, 2)
	case B_HAMMER:
		px, py := -b.vy, b.vx
		n := math.Hypot(px, py)
		if n > 0 {
			px, py = px/n, py/n
			for k := -2; k <= 2; k++ {
				ix, iy := int(x+px*float64(k)), int(y+py*float64(k))
				if w.in(ix, iy) {
					g.damage(w.idx(ix, iy), d*0.8)
				}
			}
		}
	case B_LANZE:
		g.lineDmg(x, y, b.vx, b.vy, 6+L, d*0.7, 0xe0d090)
	case B_KREUZ:
		for _, dd := range [][2]float64{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			g.lineDmg(x, y, dd[0], dd[1], 3+0.5*L, d*0.6, 0xf0f0a0)
		}
	case B_ECHO:
		if c := g.spawnChild(b, CK_TIMED, x, y, 0, 0, d, 1, 0.5); c != nil {
			c.cr = 1.1
			c.scale = 0.01
		}
	case B_BEBEN:
		for k, n := 0, 0; k < 20 && n < 4; k++ {
			a := g.rnd() * 6.283
			rr := 1 + g.rnd()*(4+0.3*L)
			ix, iy := int(x+math.Cos(a)*rr), int(y+math.Sin(a)*rr)
			if w.in(ix, iy) {
				i := w.idx(ix, iy)
				if w.mat[i] != EMPTY && w.mat[i] != BEDROCK {
					g.damage(i, d*0.8)
					g.burst(float64(ix)+0.5, float64(iy)+0.5, 2, 0xc09a6a, 0x5a3a1a, 8, 10, 0.4, 2)
					n++
				}
			}
		}
		g.shake = math.Min(g.shake+0.4, 3)
	case B_WURZEL:
		cx, cy := ci%w.W, ci/w.W
		for k := 0; k < 6+b.lvl; k++ {
			dd := [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, 1}, {0, -1}}[g.rndN(5)]
			cx, cy = cx+dd[0], cy+dd[1]
			if !w.in(cx, cy) {
				break
			}
			g.damage(w.idx(cx, cy), d*0.7)
			if g.rnd() < 0.5 {
				g.burst(float64(cx)+0.5, float64(cy)+0.5, 1, 0x9a7a3a, 0x4a3a1a, 4, 0, 0.4, 2)
			}
		}
	case B_SPORE:
		if b.n < 4 && g.rnd() < 0.35 {
			b.n++
			if c := g.spawnChild(b, CK_TIMED, b.x, b.y, 0, 0, d*1.5, 1, 1.5); c != nil {
				c.cr = 2 + 0.15*L
				c.col = 0xc08ad0
			}
		}
	case B_BLASE:
		g.areaDmg(b.x, b.y, 3+0.25*L, d*1.2)
		g.ringFx(b.x, b.y, 3, 0xe0f4ff, 0)
		g.burst(b.x, b.y, 14, cWhite, 0x9ad0ff, 20, 0, 0.5, 2)
		b.dead = true
	case B_JUWEL:
		// handled through the value multiplier
	case B_WUERFEL:
		switch g.rndN(6) {
		case 0:
			g.explode(x, y, 1.6, d, cRedL)
		case 1:
			g.areaDmg(x, y, 1.2, d)
			for _, o := range []int{0, 1, -1, w.W, -w.W} {
				if j := ci + o; j >= 0 && j < len(w.mat) && w.mat[j] != EMPTY && w.mat[j] != BEDROCK {
					w.frozen[j] = 1
					g.paint(j)
				}
			}
		case 2:
			g.ignite(ci, 3+L)
		case 3:
			g.addPoison(ci, 3+L)
		case 4:
			a := g.rnd() * 6.283
			tx, ty := x+math.Cos(a)*4, y+math.Sin(a)*4
			g.bolt(x, y, tx, ty)
			if w.in(int(tx), int(ty)) {
				g.damage(w.idx(int(tx), int(ty)), d*2)
			}
		case 5:
			g.damage(ci, d)
		}
	case B_NETZ:
		for k := 0; k < b.nn; k++ {
			p := b.net[k]
			dx, dy := p[0]-x, p[1]-y
			if dd := math.Hypot(dx, dy); dd > 1 && dd < 12 {
				g.lineDmg(x, y, dx, dy, dd, d*0.5, 0xe8e8e8)
			}
		}
		b.net[2], b.net[1] = b.net[1], b.net[0]
		b.net[0] = [2]float64{x, y}
		if b.nn < 3 {
			b.nn++
		}
	case B_ANKER, B_GESCHUETZ:
		if !b.stuck {
			b.stuck = true
			b.vx, b.vy = 0, 0
			b.st, b.timer2 = 0, 0
		}
	case B_SCHATZ:
		ch := 0.06
		if m := w.mat[ci]; m == ORE || m == CRYSTAL {
			ch = 0.4
		}
		if b.n < 6 && g.rnd() < ch {
			b.n++
			g.splitters++
			g.burst(x, y, 6, cPink, cWhite, 14, -6, 0.6, 2)
			if b.n == 1 {
				g.toast("Schatzkugel: +1 Splitter", cPink)
			}
		}
	}
	return false
}

// newBounce: reaction to a bounce off a wall
func (g *Game) newBounce(b *Ball, axis int) {
	sp := math.Hypot(b.vx, b.vy)
	switch b.t {
	case B_HUEPF:
		if axis == 1 && b.vy < 0 {
			g.areaDmg(b.x, b.y+0.8, 1.4, g.bd(b)*0.6)
			g.ringFx(b.x, b.y+0.6, 1.4, 0x8ad84a, 2)
			if b.vy > -18 {
				b.vy = -18
			}
		}
	case B_SCHLANGE:
		b.ang = math.Atan2(b.vy, b.vx)
	case B_GUMMI:
		b.n++
		if sp < b.sp0*2.5 {
			setSpeed(b, sp*1.08)
		}
	case B_PENDEL:
		b.st = 0
	case B_BOOM:
		b.ang = math.Atan2(b.vy, b.vx)
	case B_METEOR:
		if axis == 1 && b.vy < -22 && b.charges > 0 {
			b.charges--
			g.explode(b.x, b.y+0.6, 2.2+0.2*float64(b.lvl), g.bd(b)*1.6, 0x8a5a4a)
			b.vy *= 0.6
		}
	}
}

// newBossHit: extra effect when the ball hits a boss
func (g *Game) newBossHit(b *Ball, d float64) float64 {
	switch b.t {
	case B_RAKETE:
		if b.sp0 > 0 {
			return d * math.Hypot(b.vx, b.vy) / b.sp0
		}
	case B_WUCHT:
		return d * 1.4
	case B_BLASE:
		g.bossAreaDamage(b.x, b.y, 3, d)
		b.dead = true
	case B_ANKER, B_GESCHUETZ:
		if !b.stuck {
			b.stuck = true
			b.vx, b.vy = 0, 0
			b.st, b.timer2 = 0, 0
		}
	}
	return d
}

// ---------------- child pieces ----------------

func (g *Game) updateChild(b *Ball, dt float64) {
	b.age += dt
	if b.age > b.maxAge || b.life <= 0 {
		b.dead = true
		return
	}
	w := g.w
	switch b.ck {
	case CK_TIMED:
		if b.age >= b.maxAge-dt {
			g.areaDmg(b.x, b.y, b.cr, b.cd)
			c := b.col
			if c == 0 {
				c = b.v.look.c1
			}
			g.ringFx(b.x, b.y, b.cr, c, 0)
			g.burst(b.x, b.y, 6, cWhite, c, b.cr*8, 0, 0.35, 2)
			b.dead = true
		}
		return
	case CK_PELLET:
		b.vy += 40 * dt
	case CK_BEE:
		b.st += dt
		if b.st > 0.4 {
			b.st = 0
			tx, ty, ok := 0.0, 0.0, false
			if bo, found := g.nearestBody(b.x, b.y, 10); found {
				tx, ty, ok = bo.x, bo.y, true
			} else {
				for k := 0; k < 12; k++ {
					a := g.rnd() * 6.283
					ix, iy := int(b.x+math.Cos(a)*5), int(b.y+math.Sin(a)*5)
					if w.in(ix, iy) && w.mat[w.idx(ix, iy)] != EMPTY && w.mat[w.idx(ix, iy)] != BEDROCK {
						tx, ty, ok = float64(ix)+0.5, float64(iy)+0.5, true
						break
					}
				}
			}
			if ok {
				a := math.Atan2(ty-b.y, tx-b.x)
				b.vx, b.vy = math.Cos(a)*22, math.Sin(a)*22
			}
		}
	}
	sp := math.Hypot(b.vx, b.vy)
	steps := maxi(1, int(math.Ceil(sp*dt/0.45)))
	s := dt / float64(steps)
	for k := 0; k < steps && !b.dead; k++ {
		nx, ny := b.x+b.vx*s, b.y+b.vy*s
		ix, iy := int(nx), int(ny)
		if !w.in(ix, iy) {
			b.dead = true
			return
		}
		ci := w.idx(ix, iy)
		if m := w.mat[ci]; m != EMPTY {
			if m != BEDROCK {
				g.damage(ci, b.cd)
			}
			b.life--
			if b.ck == CK_PELLET || b.life <= 0 {
				b.dead = true
				g.burst(b.x, b.y, 2, cWhite, b.v.look.c1, 8, 0, 0.2, 2)
				return
			}
			// bounce
			if sol, _ := g.solid(nx, b.y); sol {
				b.vx = -b.vx
			}
			if sol, _ := g.solid(b.x, ny); sol {
				b.vy = -b.vy
			}
			continue
		}
		b.x, b.y = nx, ny
		for _, bo := range g.bossBodies() {
			if math.Hypot(b.x-bo.x, b.y-bo.y) < bo.r+0.4 {
				g.hitPart(bo.part, b.cd*1.5)
				b.dead = true
				return
			}
		}
	}
}

func (g *Game) drawChild(b *Ball, sx, sy, br float64) {
	c := b.col
	if c == 0 {
		c = b.v.look.c1
	}
	switch b.ck {
	case CK_TIMED:
		if b.scale < 0.05 {
			return // invisible echo
		}
		r := math.Max(1.5, br*0.6)
		if int(g.time*10)%2 == 0 {
			fillCircle(sx, sy, r+1, cBlack)
			fillCircle(sx, sy, r, c)
		} else {
			fillCircle(sx, sy, r, cWhite)
		}
		return
	case CK_BEE:
		fillCircle(sx, sy, math.Max(1.5, br*0.4), cBlack)
		fillCircle(sx, sy, math.Max(1, br*0.3), cYellow)
		if int(g.time*20)%2 == 0 {
			pset(int(sx), int(sy-br*0.5), cWhite)
		}
		return
	}
	r := math.Max(1, br*b.scale)
	fillCircle(sx, sy, r+1, cBlack)
	fillCircle(sx, sy, r, c)
}

// drawNewExtra: overlays for some types (moons, saw teeth, anchor ...)
func (g *Game) drawNewExtra(b *Ball, sx, sy, br float64) {
	z := g.zoom
	switch b.t {
	case B_PLANET:
		for k := 0; k < 2; k++ {
			a := b.ax + float64(k)*math.Pi
			mx, my := sx+math.Cos(a)*1.9*z, sy+math.Sin(a)*1.9*z
			fillCircle(mx, my, math.Max(1.5, br*0.35)+1, cBlack)
			fillCircle(mx, my, math.Max(1.5, br*0.35), 0xd0d0d0)
		}
	case B_SAEGE:
		for k := 0; k < 6; k++ {
			a := g.time*14 + float64(k)*math.Pi/3
			pset(int(sx+math.Cos(a)*(br+1.5)), int(sy+math.Sin(a)*(br+1.5)), cWhite)
		}
	case B_ANKER, B_GESCHUETZ:
		if b.stuck {
			r := 2.0 * z
			if b.t == B_GESCHUETZ {
				r = 1.2 * z
			}
			if int(g.time*6)%2 == 0 {
				for k := 0; k < 8; k++ {
					a := float64(k) * math.Pi / 4
					pset(int(sx+math.Cos(a)*r), int(sy+math.Sin(a)*r), b.v.look.c1)
				}
			}
		}
	case B_ZWILLING:
		if tw := b.twin; tw != nil && !b.child && !tw.dead {
			tx, ty := g.w2s(tw.x, tw.y)
			if math.Hypot(tw.x-b.x, tw.y-b.y) < 7 {
				thick(int(sx), int(sy), int(tx), int(ty), 1, 0xffc09a)
			}
		}
	}
}
