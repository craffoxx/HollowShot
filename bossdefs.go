package main

// Boss catalogue: body archetypes (inspired by classic sandbox boss fights),
// a library of abilities, and 64 bosses (4 originals, 50 new, 10 ultimate).

const (
	A_BEAST = iota // hovering brute that charges
	A_WORM         // segmented burrower
	A_HANDS        // floating head with independent hands
	A_CORE         // pulsing core guarded by orbiting eyes
	A_SLIME        // hopping royal slime
	A_TWINS        // two eyes fighting together
	A_PLANT        // bulb anchored by hooked vines
	A_EYE          // giant flying eye that turns into a maw
	NARCH
)

// decorations
const (
	D_HORNS  = 1 << iota
	D_SPIKES // spikes around the body
	D_CROWN
	D_WINGS
	D_HALO
	D_TEETH // a jagged maw
	D_EYES  // many small eyes
)

// abilities
const (
	AB_FAN = iota
	AB_RING
	AB_SPIRAL
	AB_RAIN
	AB_METEOR
	AB_LASER
	AB_CHARGE
	AB_SUMMON
	AB_SWEEP
	AB_SLAM
	AB_HOMING
	AB_MINES
	AB_CORRUPT
	AB_FIRE
	AB_TELE
	AB_SHIELD
	AB_FREEZE
	AB_PULL
	AB_CLONES
	AB_DARK
	AB_WALLS
	AB_HEAL
	AB_CROSS
	AB_BOUNCE
	U_RESTORE // ultimates from here on
	U_STORM
	U_ENRAGE
	U_HOLE
	U_STARFALL
	U_PRISON
	U_FLOOD
	U_SPLIT
	U_TIME
	U_MIRROR
	NAB
)

type AbilDef struct {
	name, desc string
}

var abilDefs = [NAB]AbilDef{
	AB_FAN:     {"Fächerschuss", "Ein gezielter Fächer aus Geschossen"},
	AB_RING:    {"Ringsalve", "Geschosse in alle Richtungen"},
	AB_SPIRAL:  {"Spiralsturm", "Rotierende Geschossarme"},
	AB_RAIN:    {"Splitterregen", "Geschosse fallen von oben"},
	AB_METEOR:  {"Meteorschlag", "Markierte Einschläge auf dir"},
	AB_LASER:   {"Todesstrahl", "Ein langer Strahl durch deine Position"},
	AB_CHARGE:  {"Sturmangriff", "Mehrere wuchtige Ansturme"},
	AB_SUMMON:  {"Brut rufen", "Beschwört Diener"},
	AB_SWEEP:   {"Weitschlag", "Weitreichender Nahkampfhieb"},
	AB_SLAM:    {"Erdstoß", "Schockwellen rund um den Boss"},
	AB_HOMING:  {"Suchgeschosse", "Geschosse, die dich verfolgen"},
	AB_MINES:   {"Minenfeld", "Verzögerte Sprengfallen"},
	AB_CORRUPT: {"Fäulnissaat", "Verseucht Gestein um dich"},
	AB_FIRE:    {"Flammenwelle", "Feuergeschosse und brennender Fels"},
	AB_TELE:    {"Schattensprung", "Teleportiert sich und feuert"},
	AB_SHIELD:  {"Bollwerk", "Kurz unverwundbar"},
	AB_FREEZE:  {"Frosthauch", "Verlangsamt deine Kugeln"},
	AB_PULL:    {"Sog", "Zieht deine Kugeln an"},
	AB_CLONES:  {"Spiegelbilder", "Schießende Abbilder"},
	AB_DARK:    {"Finsternis", "Verdunkelt die Arena"},
	AB_WALLS:   {"Steinwall", "Errichtet Mauern um dich"},
	AB_HEAL:    {"Regeneration", "Heilt sich (starker Schaden bricht es ab)"},
	AB_CROSS:   {"Kreuzfeuer", "Strahlen kreuzen sich auf dir"},
	AB_BOUNCE:  {"Prallkugeln", "Geschosse, die von Wänden abprallen"},
	U_RESTORE:  {"Pixelwiederherstellung", "Füllt die Höhle um dich wieder mit Fels"},
	U_STORM:    {"Geschossorkan", "Vier Sekunden Kugelhagel"},
	U_ENRAGE:   {"Blutrausch", "Schneller und häufigere Angriffe"},
	U_HOLE:     {"Schwarzes Loch", "Verschlingt Kugeln in der Nähe"},
	U_STARFALL: {"Sternenfall", "Einschläge in der ganzen Arena"},
	U_PRISON:   {"Kerker", "Ringe aus Einschlägen mit kleiner Lücke"},
	U_FLOOD:    {"Fäulnisflut", "Riesige Fäulnisausbreitung"},
	U_SPLIT:    {"Teilung", "Spaltet mächtige Abbilder ab"},
	U_TIME:     {"Zeitraub", "Stiehlt Zeit vom Kampffenster"},
	U_MIRROR:   {"Spiegelschild", "Treffer werden als Geschosse zurückgeworfen"},
}

func isUlt(a int) bool { return a >= U_RESTORE }

type BossDef struct {
	name, title string
	arch        int
	col, col2   uint32
	deco        int
	parts       int // hands / eyes / hooks / worm length (0 = default)
	abil        []int
	ult         bool
}

var archInfo = [NARCH]struct {
	name string
	r    float64
}{
	A_BEAST: {"Bestie", 6}, A_WORM: {"Wurm", 3.2}, A_HANDS: {"Koloss", 5}, A_CORE: {"Kern", 7},
	A_SLIME: {"Schleim", 6.5}, A_TWINS: {"Zwillinge", 4.5}, A_PLANT: {"Gewächs", 5.5}, A_EYE: {"Auge", 5.5},
}

var bossDefs = []BossDef{
	// the four originals
	{"Moosbestie", "Hüter des Waldes", A_BEAST, 0x5a4a32, 0x6aaa3a, 0, 0, []int{AB_RAIN, AB_SUMMON, AB_CHARGE, AB_RING}, false},
	{"Kristallwurm", "Der Grabende", A_WORM, cTeal, cWhite, 0, 18, []int{AB_FAN, AB_HOMING, AB_BOUNCE, AB_CHARGE}, false},
	{"Glutschmied", "Herr der Esse", A_HANDS, 0x4a4a52, cOrange, D_HORNS, 2, []int{AB_FIRE, AB_SLAM, AB_FAN, AB_SWEEP}, false},
	{"Herz der Leere", "Das Pochen im Dunkel", A_CORE, 0x5a2a7a, 0xd8a0ff, 0, 4, []int{AB_SPIRAL, AB_CORRUPT, AB_TELE, AB_SUMMON, AB_DARK}, false},
	// 50 new bosses
	{"Schleimkönig Grollo", "Der Wabbelnde", A_SLIME, 0x2f7fd0, 0x9fd8ff, D_CROWN, 0, []int{AB_SLAM, AB_SUMMON, AB_BOUNCE, AB_RAIN, U_SPLIT}, false},
	{"Starrendes Auge", "Es sieht dich", A_EYE, 0xd8d0c0, 0xc02020, 0, 0, []int{AB_CHARGE, AB_SUMMON, AB_FAN, U_ENRAGE}, false},
	{"Fressender Schlund", "Wurm der Fäulnis", A_WORM, 0x6a3a5a, 0xc87aa0, D_TEETH, 22, []int{AB_CORRUPT, AB_HOMING, AB_CHARGE, U_FLOOD}, false},
	{"Hirn der Fäulnis", "Der Denkende", A_CORE, 0xb05a7a, 0xffb0c8, 0, 6, []int{AB_TELE, AB_CLONES, AB_CORRUPT, AB_DARK, U_TIME}, false},
	{"Bienenkönigin Summa", "Stachel des Stocks", A_BEAST, 0xd0a020, 0x3a2a10, D_WINGS, 0, []int{AB_CHARGE, AB_SUMMON, AB_HOMING, AB_RAIN, U_STARFALL}, false},
	{"Knochenwächter", "Der Kerkermeister", A_HANDS, 0xd8d0b0, 0x8a8070, D_HORNS, 2, []int{AB_SWEEP, AB_SLAM, AB_SPIRAL, U_RESTORE}, false},
	{"Pulsierende Mauer", "Fleisch der Tiefe", A_CORE, 0x9a3a3a, 0xffa080, D_TEETH, 3, []int{AB_LASER, AB_SUMMON, AB_PULL, U_PRISON}, false},
	{"Die Zwillingsaugen", "Zwei Blicke, ein Wille", A_TWINS, 0xd0d0d0, 0xff3030, 0, 0, []int{AB_LASER, AB_FIRE, AB_CHARGE, AB_CROSS, U_STORM}, false},
	{"Eiserner Zerstörer", "Die Maschine", A_WORM, 0x6a6a7a, 0xff4040, D_SPIKES, 30, []int{AB_LASER, AB_HOMING, AB_MINES, AB_CHARGE, U_STARFALL}, false},
	{"Prim der Vierarm", "Stahl und Knochen", A_HANDS, 0x8a8a9a, 0xffd040, D_HORNS, 4, []int{AB_SWEEP, AB_SLAM, AB_LASER, AB_MINES, U_RESTORE}, false},
	{"Blütenschlund", "Die Wilde Blüte", A_PLANT, 0x3a8a3a, 0xff70b0, D_TEETH, 3, []int{AB_FAN, AB_HOMING, AB_SUMMON, AB_WALLS, U_ENRAGE}, false},
	{"Tempelgolem", "Wächter der Sonne", A_HANDS, 0xa06030, 0xffa040, 0, 2, []int{AB_SLAM, AB_LASER, AB_FIRE, AB_SHIELD, U_RESTORE}, false},
	{"Sturmfisch-Herzog", "Herr der Fluten", A_EYE, 0x3a8aa0, 0xa0f0ff, D_WINGS, 0, []int{AB_CHARGE, AB_BOUNCE, AB_RAIN, U_STORM}, false},
	{"Lichtkaiserin", "Tanz der Prismen", A_CORE, 0xf0e0ff, 0xff80ff, D_HALO | D_WINGS, 5, []int{AB_SPIRAL, AB_CROSS, AB_LASER, AB_RING, U_STORM}, false},
	{"Mondkultist", "Rufer der Sterne", A_CORE, 0x3a4a8a, 0x80c0ff, D_HALO, 3, []int{AB_TELE, AB_FIRE, AB_FREEZE, AB_CLONES, U_STARFALL}, false},
	{"Frostkönigin", "Die Eisige", A_BEAST, 0x9fd8f0, 0xffffff, D_CROWN, 0, []int{AB_FREEZE, AB_RAIN, AB_WALLS, AB_RING, U_PRISON}, false},
	{"Kürbisfürst", "Ernte der Nacht", A_BEAST, 0xe07020, 0xffd040, D_TEETH, 0, []int{AB_FIRE, AB_SUMMON, AB_HOMING, AB_CHARGE, U_HOLE}, false},
	{"Gramtanne", "Der Blutende Baum", A_PLANT, 0x2a5a3a, 0xff4040, D_SPIKES, 3, []int{AB_RAIN, AB_MINES, AB_SWEEP, U_RESTORE}, false},
	{"Sandwurm Ruhn", "Unter den Dünen", A_WORM, 0xc0a060, 0xfff0a0, 0, 26, []int{AB_CHARGE, AB_SLAM, AB_MINES, AB_RAIN, U_RESTORE}, false},
	{"Magmaschleim", "Glühende Masse", A_SLIME, 0xc04020, 0xffc040, 0, 0, []int{AB_FIRE, AB_SLAM, AB_METEOR, U_SPLIT}, false},
	{"Geisterschleim", "Der Durchscheinende", A_SLIME, 0x9a9ad0, 0xffffff, D_HALO, 0, []int{AB_TELE, AB_DARK, AB_BOUNCE, AB_CLONES}, false},
	{"Kristallherz", "Facetten des Zorns", A_CORE, 0x40c0c0, 0xe0ffff, D_SPIKES, 4, []int{AB_RING, AB_SHIELD, AB_LASER, AB_HOMING, U_MIRROR}, false},
	{"Schattenauge", "Blick aus dem Nichts", A_EYE, 0x2a1a3a, 0xa040ff, 0, 0, []int{AB_DARK, AB_TELE, AB_LASER, AB_CHARGE, U_HOLE}, false},
	{"Rostschmied", "Der Verbitterte", A_HANDS, 0x7a4a2a, 0xff8030, D_HORNS, 2, []int{AB_SLAM, AB_SWEEP, AB_MINES, AB_FIRE, U_ENRAGE}, false},
	{"Sporenmutter", "Die Keimende", A_BEAST, 0x7a5a8a, 0xd0f060, D_EYES, 0, []int{AB_SUMMON, AB_CORRUPT, AB_RAIN, AB_HEAL, U_FLOOD}, false},
	{"Grottenleviathan", "Schrecken der Tiefe", A_WORM, 0x2a5a8a, 0x60e0ff, D_TEETH, 34, []int{AB_CHARGE, AB_BOUNCE, AB_HOMING, AB_PULL, U_HOLE}, false},
	{"Spinnenkönigin Vexa", "Die Netzweberin", A_PLANT, 0x3a2a2a, 0xff3040, D_EYES, 4, []int{AB_MINES, AB_HOMING, AB_SUMMON, AB_FREEZE, U_PRISON}, false},
	{"Glutphönix", "Aus der Asche", A_BEAST, 0xff6020, 0xfff060, D_WINGS | D_HALO, 0, []int{AB_FIRE, AB_CHARGE, AB_RAIN, AB_HEAL, U_STARFALL}, false},
	{"Steinriese Orgrum", "Der Unerschütterliche", A_HANDS, 0x6a6a6a, 0xa0e060, D_SPIKES, 2, []int{AB_SLAM, AB_WALLS, AB_SWEEP, AB_SHIELD, U_RESTORE}, false},
	{"Leerenwächter", "Hüter des Abgrunds", A_CORE, 0x1a1a3a, 0x8080ff, D_HALO, 6, []int{AB_PULL, AB_LASER, AB_SPIRAL, AB_TELE, U_HOLE}, false},
	{"Zwillingsflammen", "Ewiges Feuer", A_TWINS, 0xff8020, 0xffe060, 0, 0, []int{AB_FIRE, AB_FAN, AB_CHARGE, AB_METEOR, U_ENRAGE}, false},
	{"Eiszwillinge", "Kälte im Doppel", A_TWINS, 0x80c0ff, 0xffffff, 0, 0, []int{AB_FREEZE, AB_LASER, AB_RING, AB_CROSS, U_PRISON}, false},
	{"Fäulniswurm", "Der Zersetzer", A_WORM, 0x6a2a6a, 0xd060d0, 0, 24, []int{AB_CORRUPT, AB_MINES, AB_HOMING, U_FLOOD}, false},
	{"Uhrwerkgolem", "Tick und Tack", A_HANDS, 0xb08a40, 0xfff0a0, 0, 4, []int{AB_SWEEP, AB_CROSS, AB_MINES, AB_SHIELD, U_TIME}, false},
	{"Blutmondauge", "Wenn der Mond rot wird", A_EYE, 0x8a1010, 0xff6060, D_TEETH, 0, []int{AB_CHARGE, AB_SUMMON, AB_SPIRAL, AB_HEAL, U_ENRAGE}, false},
	{"Gallertkönig Blobbo", "Der Unförmige", A_SLIME, 0xa040c0, 0xff90ff, D_CROWN, 0, []int{AB_SLAM, AB_SUMMON, AB_HOMING, AB_PULL, U_SPLIT}, false},
	{"Dornenherz", "Wurzel allen Übels", A_PLANT, 0x5a3a1a, 0x60ff60, D_SPIKES, 3, []int{AB_SWEEP, AB_FAN, AB_WALLS, AB_HEAL, U_RESTORE}, false},
	{"Sternenauge", "Der Himmelsblick", A_EYE, 0x202060, 0xffff80, D_HALO, 0, []int{AB_RAIN, AB_LASER, AB_TELE, AB_HOMING, U_STARFALL}, false},
	{"Mumienpharao", "Der Ewige Herrscher", A_CORE, 0xd0c080, 0x40a0ff, D_CROWN, 4, []int{AB_SUMMON, AB_CORRUPT, AB_CROSS, AB_DARK, U_TIME}, false},
	{"Tiefseequalle", "Die Schwebende", A_PLANT, 0x6060d0, 0xa0ffff, D_HALO, 5, []int{AB_FREEZE, AB_HOMING, AB_PULL, AB_BOUNCE, U_STORM}, false},
	{"Kohlenwurm", "Glut im Gestein", A_WORM, 0x2a2a2a, 0xff7020, D_SPIKES, 28, []int{AB_FIRE, AB_METEOR, AB_CHARGE, U_STARFALL}, false},
	{"Bleicher Henker", "Das letzte Urteil", A_HANDS, 0xc0c0d0, 0xff2020, D_HORNS, 2, []int{AB_SWEEP, AB_CHARGE, AB_CLONES, AB_DARK, U_RESTORE}, false},
	{"Hexenkessel", "Es brodelt", A_SLIME, 0x4a8a4a, 0xd0ff60, D_EYES, 0, []int{AB_CORRUPT, AB_BOUNCE, AB_MINES, AB_HEAL, U_FLOOD}, false},
	{"Gewitterwolke", "Donner und Blitz", A_CORE, 0x6a6a8a, 0xffff40, 0, 3, []int{AB_LASER, AB_CROSS, AB_RAIN, AB_TELE, U_STORM}, false},
	{"Rubinwächter", "Funkelnder Zorn", A_TWINS, 0xa01030, 0xffb0c0, D_SPIKES, 0, []int{AB_RING, AB_SHIELD, AB_LASER, AB_HOMING, U_MIRROR}, false},
	{"Wurzeldrache", "Der Uralte", A_WORM, 0x5a4020, 0x90e040, D_HORNS, 30, []int{AB_WALLS, AB_SWEEP, AB_HOMING, AB_CHARGE, U_RESTORE}, false},
	{"Nachtmahr", "Albtraum in Fleisch", A_EYE, 0x101010, 0x60ffa0, D_WINGS, 0, []int{AB_DARK, AB_CLONES, AB_CHARGE, AB_HOMING, U_TIME}, false},
	{"Gieriger Schatzschlund", "Kein Gold ist sicher", A_BEAST, 0xc09030, 0xfff080, D_TEETH, 0, []int{AB_CHARGE, AB_BOUNCE, AB_SUMMON, AB_SLAM, U_MIRROR}, false},
	{"Pilzkönig Myzel", "Herr der Sporen", A_PLANT, 0xb05a9a, 0xffd0f0, D_CROWN, 4, []int{AB_SUMMON, AB_CORRUPT, AB_RAIN, AB_HEAL, U_FLOOD}, false},
	{"Seelenfresser", "Der Unersättliche", A_CORE, 0x3a0a2a, 0xff60a0, D_TEETH, 5, []int{AB_PULL, AB_SPIRAL, AB_CLONES, AB_HEAL, U_HOLE}, false},
	{"Aschebestie", "Die Verbrannte", A_BEAST, 0x3a3030, 0xff5020, D_HORNS | D_SPIKES, 0, []int{AB_FIRE, AB_SLAM, AB_METEOR, AB_CHARGE, U_ENRAGE}, false},
	{"Koralleneye", "Das Riffauge", A_EYE, 0xf0a090, 0x20a0a0, D_SPIKES, 0, []int{AB_BOUNCE, AB_HOMING, AB_FREEZE, AB_CHARGE, U_PRISON}, false},
	{"Gletscherwurm", "Ewiges Eis", A_WORM, 0xa0d0f0, 0x2060a0, D_SPIKES, 26, []int{AB_FREEZE, AB_RAIN, AB_WALLS, AB_CHARGE, U_RESTORE}, false},
	{"Runenkoloss", "Gemeißelte Macht", A_HANDS, 0x4a5a6a, 0x40ffb0, D_HALO, 2, []int{AB_CROSS, AB_SLAM, AB_SHIELD, AB_LASER, U_MIRROR}, false},
	{"Giftschleim", "Tropfende Gefahr", A_SLIME, 0x60a020, 0xe0ff40, D_SPIKES, 0, []int{AB_CORRUPT, AB_SLAM, AB_RAIN, AB_SUMMON, U_FLOOD}, false},
	{"Schattenzwillinge", "Licht und Dunkel", A_TWINS, 0x202030, 0xe0e0ff, D_HALO, 0, []int{AB_DARK, AB_TELE, AB_SPIRAL, AB_CLONES, U_HOLE}, false},
	{"Würgeranke", "Die Erstickende", A_PLANT, 0x2a6a2a, 0xc0ff40, D_SPIKES, 5, []int{AB_PULL, AB_SWEEP, AB_WALLS, AB_MINES, U_PRISON}, false},
	{"Donnerbestie", "Der Sturmbringer", A_BEAST, 0x4a4a8a, 0xffff60, D_HORNS, 0, []int{AB_LASER, AB_CHARGE, AB_CROSS, AB_RING, U_STORM}, false},
	// ultimate bosses (every 10 levels)
	{"Weltenfresser Omnivor", "ULTIMATIV · Verschlinger der Welten", A_WORM, 0x5a1a4a, 0xff50c0, D_TEETH | D_SPIKES, 40, []int{AB_CHARGE, AB_HOMING, AB_MINES, AB_CORRUPT, AB_LASER, AB_PULL, U_FLOOD, U_HOLE, U_RESTORE}, true},
	{"Mondfürst Selenor", "ULTIMATIV · Herr des Silberlichts", A_CORE, 0x40607a, 0x60ffd0, D_HALO | D_EYES, 6, []int{AB_SPIRAL, AB_LASER, AB_TELE, AB_CLONES, AB_DARK, AB_RING, AB_CROSS, U_STARFALL, U_STORM, U_TIME}, true},
	{"Titanengolem Kragh", "ULTIMATIV · Der Berg, der geht", A_HANDS, 0x8a5a2a, 0xffb040, D_HORNS | D_SPIKES, 4, []int{AB_SLAM, AB_SWEEP, AB_LASER, AB_WALLS, AB_SHIELD, AB_METEOR, U_RESTORE, U_ENRAGE, U_PRISON}, true},
	{"Urschleim Gaia", "ULTIMATIV · Mutter allen Schleims", A_SLIME, 0x30a060, 0xc0ff80, D_CROWN | D_EYES, 0, []int{AB_SLAM, AB_SUMMON, AB_BOUNCE, AB_HEAL, AB_CORRUPT, AB_RAIN, AB_MINES, U_SPLIT, U_FLOOD, U_RESTORE}, true},
	{"Allsehendes Auge", "ULTIMATIV · Nichts entgeht ihm", A_EYE, 0xe0e0f0, 0xff2060, D_HALO | D_WINGS, 0, []int{AB_CHARGE, AB_LASER, AB_CROSS, AB_HOMING, AB_SUMMON, AB_DARK, AB_TELE, U_ENRAGE, U_STORM, U_MIRROR}, true},
	{"Doppelgestirn", "ULTIMATIV · Sonne und Mond", A_TWINS, 0xffd040, 0x6040ff, D_HALO, 0, []int{AB_FIRE, AB_FREEZE, AB_LASER, AB_CHARGE, AB_RING, AB_CROSS, AB_METEOR, U_STORM, U_STARFALL, U_PRISON}, true},
	{"Weltenbaum Yggrath", "ULTIMATIV · Wurzel aller Höhlen", A_PLANT, 0x3a6a2a, 0xff60ff, D_CROWN | D_SPIKES, 5, []int{AB_SWEEP, AB_FAN, AB_WALLS, AB_SUMMON, AB_HEAL, AB_MINES, AB_HOMING, U_RESTORE, U_ENRAGE, U_PRISON}, true},
	{"Höllenfürst Balgor", "ULTIMATIV · Flamme der Unterwelt", A_BEAST, 0x8a1a10, 0xffa020, D_HORNS | D_WINGS | D_TEETH, 0, []int{AB_FIRE, AB_CHARGE, AB_METEOR, AB_RAIN, AB_SUMMON, AB_SLAM, U_STARFALL, U_ENRAGE, U_HOLE}, true},
	{"Zeitweber Chronos", "ULTIMATIV · Hüter der Stunden", A_CORE, 0xa0a0c0, 0xfff0c0, D_HALO | D_CROWN, 5, []int{AB_TELE, AB_FREEZE, AB_SPIRAL, AB_CLONES, AB_SHIELD, AB_CROSS, AB_PULL, U_TIME, U_MIRROR, U_STORM}, true},
	{"Der Namenlose", "ULTIMATIV · Das Ende aller Dinge", A_EYE, 0x0a0a0a, 0xffffff, D_TEETH | D_EYES | D_WINGS, 0, []int{AB_DARK, AB_LASER, AB_PULL, AB_CLONES, AB_HOMING, AB_CORRUPT, AB_CHARGE, U_HOLE, U_RESTORE, U_FLOOD}, true},
}

// boss pools split once at start
var normalBosses, ultBosses []int

func init() {
	for i, d := range bossDefs {
		if d.ult {
			ultBosses = append(ultBosses, i)
		} else {
			normalBosses = append(normalBosses, i)
		}
	}
}
