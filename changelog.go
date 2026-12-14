package main

import "strings"

// changelog: newest version first. Shown once as a popup on the title
// screen after the game was updated.
var changelog = []struct {
	ver   string
	lines []string
}{
	{"1.27.1-beta", []string{
		"Tages-/Wochen-Run löscht deinen normalen Spielstand nicht mehr",
		"  und zählt nicht mehr als normaler Sieg.",
		"Salve und Mehrfachschuss halten sich an das Kugel-Limit.",
		"Kein Treffer mehr, nachdem ein Level schon geschafft ist.",
		"Zeitlupe nach dem Boss-Tod hängt nicht mehr im nächsten Level.",
		"Golem-Stampfer zerstören keine Nester, Schalter oder Ziele mehr.",
		"Speichern noch sicherer; eine beschädigte Speicherdatei wird",
		"  beiseitegelegt statt überschrieben, fehlerhafte Werte bereinigt.",
		"Kein Absturz mehr in den Büchern bei sehr kleinem Fenster.",
		"Update: klappt das Ersetzen nicht, startet die alte Version.",
		"Controller abziehen lässt keine Tasten mehr hängen.",
		"Alt+Enter löst nicht mehr zusätzlich Enter aus.",
		"Einstellungen/Bücher im Run behalten die Level-Musik;",
		"  M wirkt nicht mehr beim Namen-Tippen.",
		"Fluch 2 bringt Höhlenbewohner jetzt wirklich ab Stufe 1.",
	}},
	{"1.27.0-beta", []string{
		"Fehler behoben:",
		"  Seelenschmiede \"Kugelvorrat\" wirkt jetzt wirklich (+1 Kugel).",
		"  Tages- und Wochen-Runs enden nach Stufe 20 als Sieg.",
		"  \"Spielstand löschen\" löscht auch den laufenden Run.",
		"  Speichern ist absturzsicher (kein Fortschrittsverlust mehr).",
		"  Senkblei-Bohrer fällt wirklich nach unten.",
		"  Bohrmaschine bleibt nicht mehr an Sprungpilzen hängen.",
		"  Lava und Fluchzellen überdecken keine Fäulnisnester mehr.",
		"  Tutorial: übernimmt keine Tages-Regeln mehr, Tod führt",
		"  ins Menü, der Übungsboss zählt nicht fürs Bestiarium.",
		"  Blitze, Strahlen und Splitter treffen auch Höhlenbewohner.",
		"  Weiterspielen behält dieselben Türen und die Phönixfeder.",
		"  Kugel-Synergien wirken sofort nach Kauf oder Tausch.",
		"  Schleuder klemmt nicht mehr, wenn man außerhalb loslässt.",
		"Updates werden per Prüfsumme geprüft, die alte Version bleibt",
		"  als Hollowshot_backup.exe erhalten.",
		"M schaltet Sounds und Musik zusammen stumm und merkt es sich.",
		"Aufgeben fragt einmal nach.",
		"Mehr als 8 Herzen: Anzeige als Zahl.",
		"Händler bietet keine Kugeln an, die bei dir schon Stufe 5 sind.",
		"Schmiedehammer und Ruhmesbanner überschreiten Stufe 5 nicht mehr.",
		"Finsternis: Gegner-Augen, Steinschlag, Fallen und Geschosse",
		"  bleiben sichtbar.",
		"Größere Höhlen haben mehr Bewohner.",
		"Schnellerer Start: der Song wird erst geladen, wenn er läuft.",
	}},
	{"1.26.1-beta", []string{
		"Mehr Details an der Figur: Augen mit Weiß und Pupille,",
		"  Augenbrauen, Lächeln, Nase, Ohr, glänzende Haarsträhnen,",
		"  Kragen, Knöpfe, Gürtel mit Schnalle, Falten und Stiefelsohlen.",
		"Skins detailreicher: Frostkönig mit Kristallfacetten, Pelz,",
		"  Schneeflocken-Wappen; Glutschmied mit Nieten, glühenden",
		"  Rissen und Ofengitter.",
	}},
	{"1.26.0-beta", []string{
		"NEU: Skin-Automat im Hauptmenü (unter deinem Charakter)!",
		"  Jeden Monat ein neues Skin-Set, nur im Automaten erhältlich.",
		"  Dezember: Frostkönig - Eiskrone, Königsmantel, Frosthose,",
		"  Pelzstiefel, Eisschleuder und Kristallflügel.",
		"Token: nach jedem 5. Level mit 50% Chance. Jeder Dreh gewinnt",
		"  ein Teil des Sets oder 100 Seelen.",
		"Gewonnene Teile ziehst du im Charakter-Editor an.",
		"Level-Start: kompakteres, besser lesbares Info-Fenster oben,",
		"  das die Figur nicht mehr verdeckt.",
	}},
	{"1.25.0-beta", []string{
		"Neues Charakter-Design: größerer Kopf mit zwei gut sichtbaren",
		"  Augen, Mund und Wange - das Gesicht ist endlich erkennbar.",
		"Die Figur blinzelt, hat Lichtpunkte in den Augen, weichere",
		"  Konturen und einen Schatten am Boden.",
		"Ruhigere Farben für Haare, Kleidung und Hüte (weniger grell).",
		"Alle Frisuren, Bärte, Hüte, Augen und Völker neu angepasst.",
	}},
	{"1.24.3-beta", []string{
		"Artefakte ohne runde Fassung: Die Symbole selbst sind neu",
		"  gezeichnet - glatte Kanten statt Klötzchen, Licht von oben",
		"  links, weicher Schatten. Phönixfeder und Horn neu entworfen.",
	}},
	{"1.24.2-beta", []string{
		"Türkarten besser lesbar: hellere Schrift, Abzeichen mit dunklem",
		"  Hintergrund statt dunkler Schrift auf Farbe.",
		"Lebendige Höhlen werden auf der Karte jetzt auch erklärt.",
		"Eine Tür hat nur noch entweder eine Ebenen-Regel oder eine",
		"  lebendige Höhle, nicht beides.",
		"Bildschirmwackeln deutlich reduziert (abschaltbar bleibt es",
		"  weiterhin in den Einstellungen).",
	}},
	{"1.24.0-beta", []string{
		"Die Höhle ist neu gezeichnet: Jedes Material hat eine eigene",
		"  feine Struktur (Gestein, Erde, Erz, Kristall, Holz, Flüssiges).",
		"Höhlenwände bekommen Licht von oben, Schatten unten und",
		"  abgerundete Ecken. Luft direkt am Fels ist etwas dunkler.",
		"Angeschlagene Pixel zeigen Risse.",
	}},
	{"1.23.2-beta", []string{
		"Kein Ruckeln mehr bei vielen Explosionen: Der kurze Trefferstopp",
		"  greift höchstens alle 0,5 s statt bei jeder Explosion.",
		"Viele Explosionen im selben Moment erzeugen weniger Partikel.",
	}},
	{"1.23.1-beta", []string{
		"Leerenkugeln (Schwarzes Loch, alle Varianten) deutlich schwächer:",
		"  kleinerer Sog, weniger Schaden an Pixeln und Bossen,",
		"  kürzere Lebensdauer. Gilt auch für die Löcher der Schwarzen Perle.",
	}},
	{"1.23.0-beta", []string{
		"Mehr Abwechslung in den Höhlen - ab Stufe 4 gibt es 4 neue Ziele:",
		"  Abstieg (harte Schichten bis ganz nach unten), Verteidigung",
		"  (beschütze den Kristall), Präzision (abgezählte Kugeln) und",
		"  Kammern (jeder Schalter öffnet nur das nächste Tor).",
		"Lebendige Höhlen ab Stufe 3: Wandernde Wände, Strömung,",
		"  Schwerkraft-Wechsel, Einsturzgefahr und steigendes Wasser.",
		"  Die Türkarte zeigt dir vorher, was dich erwartet.",
		"Neue Ebenen-Regeln: Sparflamme, Zerbrechlich, Nachwachsen, Turbo.",
		"Geisterkugeln (alle Varianten) schwächer: weniger Schaden,",
		"  kürzere Lebensdauer, Gestein zehrt stärker an ihnen.",
		"Händler: kein Kasten mehr hinter den Kugeln.",
		"Artefakte im neuen Look: Schattierung, Glanz, seltene leuchten,",
		"  legendäre funkeln.",
	}},
	{"1.22.0-beta", []string{
		"Alle 300 Kugeln neu ausgewürfelt: die neuen Eigenschaften",
		"  (Lanzenstoß, Mond, Feuerspur ...) gibt es jetzt überall.",
		"  Deine Kugel-Sammlung beginnt dadurch neu.",
		"Neues Aussehen für alle Kugeln: Der Kugeltyp gibt das Motiv,",
		"  die Haupteigenschaft eine eigene Verzierung - alles animiert.",
		"  Seltene Kugeln leuchten, legendäre funkeln.",
		"Leerenkugeln (Schwarzes Loch) und alle Explosionen schwächer:",
		"  Bombe, Mine, Feuerwerk, Fernzünder, Explosiv und Instabil.",
		"Späte Bosse halten mehr aus und greifen öfter an.",
	}},
	{"1.21.2-beta", []string{
		"Artefakte für entfernte Kugelarten wirken jetzt auf deren",
		"  Nachfolger (z. B. Lanzenkugel -> Laserkugel).",
		"Wasser ist kräftiger blau und hat Wellen.",
	}},
	{"1.21.1-beta", []string{
		"Charakter-Editor: \"Zufällig\" lässt dein Land unverändert.",
	}},
	{"1.21.0-beta", []string{
		"Kugel-Umbau: 9 neue Kugeln - Fernzünder (2. Klick zündet),",
		"  Phönix, Gewitter, Lawine, Tesla, Gletscher, Reiniger, Lava",
		"  und Wasser (fließt, gefriert bei Frost, leitet Blitz).",
		"Element-Tags und Resonanz: 2 oder 3 Kugeln eines Elements geben",
		"  Boni (Chips über der Leiste). Die Würfelkugel zählt als Joker.",
		"Entwicklungen: Bohr-, Gift-, Sporen- und Ankerkugel können sich",
		"  auf Stufe 5 weiterentwickeln.",
		"11 Kugelarten sind jetzt Eigenschaften (Lanzenstoß, Kreuzschlag,",
		"  Hammerschlag, Wucht, Querschläger, Mond, Feuerspur).",
		"Spiegel- und Zeitkugel sind jetzt das Relikt \"Zeitspiegel\".",
		"Abgeschwächt: Paria, Leere, Geist, Mampf, Plasma, Bombe, Mine,",
		"  Feuerwerk. Deine Sammlung bleibt erhalten.",
	}},
	{"1.20.5-beta", []string{
		"Tages- und Wochen-Run ohne Glück: jeder Zufallswurf im Level",
		"  (Krits, Truhen, Drops, Ereignisse, Boss-Muster) ist für alle",
		"  gleich. Chancen wirken weiter, nur gleichmäßig verteilt.",
	}},
	{"1.20.4-beta", []string{
		"Tages- und Wochen-Run: alle starten mit gleichen Bedingungen.",
		"  Seelenschmiede, Kugel-Meisterschaft und eigene Fluch-Stufe",
		"  zählen dort nicht.",
	}},
	{"1.20.3-beta", []string{
		"Kleine Verbesserungen und Feinschliff.",
	}},
	{"1.20.2-beta", []string{
		"Kleine Verbesserungen und Feinschliff.",
	}},
	{"1.20.1-beta", []string{
		"Endbildschirm zeigt deinen Platz in der Online-Bestenliste",
		"  (und deinen Bestwert-Platz, falls der höher liegt).",
	}},
	{"1.20.0-beta", []string{
		"Boss-Treffer kosten wieder nur 1 Herz.",
		"Neue Todesnachrichten: genaue Ursache plus Wortspiel, z. B.",
		"  \"Da ist dir wohl die Decke auf den Kopf gefallen.\"",
		"Wochen-Herausforderung: 2 Regeln + Fluch 3, eigene Liste \"WOCHE\".",
		"Tages-Run: Geist deiner Bestleistung läuft mit, Belohnungen und",
		"  Händler sind jetzt für alle gleich.",
		"Boss-Varianten ab Stufe 11 mit einer zusätzlichen Fähigkeit.",
		"Lava-Warnung: Hitzeschimmer am Rand und Zischen in der Nähe.",
		"Gespeicherte Runs behalten Weg und Schaden pro Kugel.",
		"Controller: Hinweise zeigen A/B/X/Y, X überspringt, Y = nochmal.",
		"Lange Namen zeigen beim Drüberfahren den vollen Text.",
		"Viele nachträgliche Erfolge erscheinen als ein Sammel-Popup.",
		"Demo-Modus startet tiefer, mit starker Ausrüstung.",
	}},
	{"1.19.0-beta", []string{
		"Deutlich härter: Bosse zäher (in späten Stufen viel mehr), greifen",
		"  öfter an, ab Stufe 11 kosten Boss-Treffer 2 Herzen. Mehr Gegner,",
		"  Fallen und Elite-Gegner schon ab Stufe 4, Fäulnis früher und",
		"  schneller, weniger Zeit, kürzere Unverwundbarkeit nach Treffern.",
		"Seelenschmiede: Wucht +3,5% statt 5%, Bossjäger +3% statt 5%,",
		"  Zähigkeit max. 2 Herzen, Zweite Chance mit 1 Herz.",
		"Schneller: Licht-Berechnung mehr als doppelt so schnell, weniger",
		"  Speicherlast, gleichmäßigere 60 FPS. Exe 30% kleiner.",
	}},
	{"1.18.1-beta", []string{
		"Updater: zeigt über den Patchnotes an, ob gesucht wird, alles",
		"  aktuell ist oder die Prüfung fehlschlug. Sucht im Titel alle",
		"  5 Minuten erneut. Fix: eine alte GitHub-Release konnte die",
		"  Suche blockieren.",
	}},
	{"1.18.0-beta", []string{
		"Neue Gegner: Höhlenspinnen (ab Stufe 5) spucken bremsende Netze,",
		"  Felsgolems (ab Stufe 7) stampfen den Boden unter dir weg.",
		"Champions ab Stufe 8: benannte Minibosse mit goldenem Schein,",
		"  besiegt hinterlassen sie ein seltenes Artefakt.",
		"Neue Ereignisse: Stromausfall (Dunkelheit) und Fledermausschwarm.",
		"Neuer Erfolg: Championjäger.",
	}},
	{"1.17.0-beta", []string{
		"Kugel-Meisterschaft: Schaden mit einer Kugelart gibt Sterne,",
		"  jeder Stern dauerhaft +4% Schaden für diese Art.",
		"Neuer Sammlungs-Tab \"Statistik\" mit allen Lebenszeit-Werten.",
		"Nach dem Run: \"NOCHMAL [R]\" startet sofort neu.",
		"Härter: Pfeilfallen im Fels ab Stufe 6, Elite-Gegner (rot,",
		"  schneller, zäher, mehr Beute), Tiefenfluch alle 10 Endlos-Stufen.",
		"Demo-Modus: 30 s ohne Eingabe im Titel und ein Bot spielt vor.",
		"Feinschliff: Erfolgs-Popup verdeckt nichts mehr, kürzere Tabs.",
	}},
	{"1.16.0-beta", []string{
		"Tages-Run: gleiche Welt und Regel für alle, eigene Liste \"HEUTE\".",
		"45 Erfolge mit Titeln und Rahmenfarben (Sammlung > Erfolge).",
		"Fluch-Stufen 1-10 nach dem ersten Sieg: mehr Nachteile, mehr Seelen.",
		"Boss-Vorstellung beim Erscheinen, Bestzeiten im Bestiarium.",
		"Controller-Unterstützung (Xbox/XInput).",
		"Eigene Musik für jedes Biom und den Endboss.",
		"15 Synergien zwischen Kugeln und Artefakten (Sammlung > Synergien).",
		"Neue Run-Zusammenfassung: Schaden pro Kugel, Todesursache, Weg.",
		"Härter: Bosse zäher, Fledermäuse schneller, weniger Zeit,",
		"  Fäulnis früher, mehr Level-Modifikatoren.",
	}},
	{"1.15.1-beta", []string{
		"Fix: Endlos-Runs alter Spielversionen tauchen nicht mehr in der",
		"  Liste \"Bis Stufe 20\" auf.",
		"Updates kommen jetzt aus dem umbenannten Repo HollowShot.",
	}},
	{"1.15.0-beta", []string{
		"Härter: Bosse bewegen sich und greifen deutlich schneller an,",
		"  Nahkampf-Bosse (Bestie, Wurm, Schleim, Koloss, Auge) am meisten.",
		"Mehr Zufallsereignisse ab Stufe 2, oft mehrere pro Level.",
		"Lava steigt doppelt so schnell, Flucht und Herz sind strenger,",
		"  mehr Gegner in Höhle und Arena.",
		"Spielgefühl: Treffer-Stopp, Zeitlupe beim Bosstod, fliegende",
		"  Zahlen, Kombo-Ansagen, Material-Sounds, Kamera schaut voraus.",
		"Artefakt-Auswahl kann übersprungen werden (Knopf oder X).",
		"Neuer Updater: Frage beim Start, Ladebalken, kein Hängen mehr.",
		"  Patchnotes stehen jetzt dauerhaft unten rechts.",
	}},
	{"1.14.0-beta", []string{
		"Bestenliste getrennt: \"Bis Stufe 20\" und \"Endlos\" (je Top 25).",
		"  Wer bei Stufe 20 weiterspielt, steht mit diesem Stand auch in",
		"  der Liste bis Stufe 20. Bot-Einträge wurden entfernt.",
		"Fix: Texte auf den Türkarten überlappen nicht mehr.",
	}},
	{"1.13.0-beta", []string{
		"Höhlenbewohner ab Stufe 3: Fledermäuse stürzen sich auf dich,",
		"  Steinwürmer fressen sich durch den Fels, Schleime hüpfen und",
		"  teilen sich bei Treffern. Besiegte Gegner geben Punkte und Splitter.",
		"Neue Sonder-Tür: Arena - besiege 3 Wellen, Belohnung ist ein Artefakt.",
		"Die neuen Ziele erscheinen erst ab Stufe 4.",
	}},
	{"1.12.0-beta", []string{
		"Neue Ziele: Flucht (die Höhle stürzt ein, grab dich nach oben),",
		"  Lavaflut (Lava steigt von unten), Bohrmaschine (räum ihr den Weg",
		"  frei) und Herz der Höhle (heilt sich, wenn du es in Ruhe lässt).",
		"Herabstürzende Brocken bröckeln jetzt kurz, bevor sie fallen.",
		"Portale haben ein neues Aussehen: Steinring mit Wirbel.",
	}},
	{"1.11.0-beta", []string{
		"Tür-Modifikatoren: Finsternis, Instabil, Goldrausch oder Hast -",
		"  härter, dafür gibt es eine zweite Belohnung.",
		"Sonder-Türen: Schatzkammer (40 s plündern) und Versteckter Händler.",
		"Ereignisse mitten in der Ebene: Erdbeben, Kristallregen,",
		"  Goldrausch (doppelte Punkte) und Fäulnisflut.",
		"Fix: Die Dunkelheit-Fähigkeit der Bosse wird jetzt richtig angezeigt.",
	}},
	{"1.10.0-beta", []string{
		"Neue Ebenen-Formen: Tiefer Schacht, Säulenhalle, Labyrinth,",
		"  Schwebende Inseln und Klüfte (steht im Banner beim Levelstart).",
		"Sonderräume in der Höhle: Kristalldom, Ruine mit Fallen-Altar,",
		"  verlassenes Bergwerk mit Erzloren und ein Fossil -",
		"  lege es komplett frei, ohne es zu treffen: +30 Splitter.",
	}},
	{"1.9.0-beta", []string{
		"Neue Höhlen-Objekte in allen Biomen:",
		"  Sprengfässer: gewaltige Explosion - nicht danebenstehen!",
		"  Portale: Kugeln und du selbst reisen zum Partner-Portal.",
		"  Schatzkammern hinter Steintüren - finde den Schalter in der Nähe.",
		"  Gasblasen: Giftgas, und bei Feuer eine Explosion.",
		"  Geröll: stürzt herunter, wenn du es untergräbst.",
	}},
	{"1.8.0-beta", []string{
		"Lebendige Biome - jedes spielt sich jetzt anders:",
		"  Moosgruft: Moos wächst in deine Gänge nach und bildet Blüten.",
		"  Kristallminen: Kristalle lenken Kugeln ab und beschleunigen sie.",
		"  Pilzdickicht: Sprungpilze schleudern Kugeln, Pilzfleisch platzt.",
		"  Frosttiefe: Kugeln rutschen über Eis, Eiszapfen fallen herunter.",
		"  Magmakern: Lava fließt in Gänge - Kugeln lassen sie erstarren.",
		"  Die Leere: Die Schwerkraft kippt alle paar Sekunden.",
	}},
	{"1.7.0-beta", []string{
		"Pixelgruft heißt jetzt HOLLOWSHOT!",
		"Neues Programm-Icon: eine Höhle mit abprallender Kugel.",
		"Dein Spielstand wurde automatisch übernommen.",
		"Tipp: Du kannst die Datei Pixelgruft.exe in Hollowshot.exe umbenennen.",
	}},
	{"1.6.0-beta", []string{
		"Seelenschmiede überarbeitet: 5 Kategorien als Reiter, 36 Verbesserungen.",
		"  Neu: Schleuderkunst, Brutpflege, Kopfgeld, Zweite Chance, Sprinter,",
		"  Leichtfuß und Würfelglück. Upgrades kosten deutlich mehr Seelen -",
		"  alles zu maximieren dauert jetzt mehrere hundert Runs.",
		"Weiter herauszoomen möglich (Mausrad und Einstellungen).",
		"Der Levelstart zeigt jetzt die Anzahl der Pixel im Feld an.",
	}},
	{"1.5.0-beta", []string{
		"60 handgemachte Artefakte mit eigener Spezialfähigkeit (gelb),",
		"  z. B. Phönixfeder, Echostein, Totenglocke, Kristallherz, Sturmglas,",
		"  Bienenkönigin, Ruhmesbanner, Würfelbecher und Schicksalsmaske.",
		"300 Artefakte: jedes gibt es pur und in 4 Varianten mit Extra-Bonus.",
		"Weiterspielen: dein Run wird zwischen den Ebenen gespeichert.",
		"Sammlung zurückgesetzt, da alle Kugeln und Artefakte neu sind.",
	}},
	{"1.4.0-beta", []string{
		"60 komplett verschiedene Kugel-Typen: 47 neue mit eigener Mechanik,",
		"  z. B. Bumerang, Teleport, Trabant, Laser, Sägeblatt, Anker, Geschütz,",
		"  Minen, Planet, Plasma, Zwilling, Schrot, Schwarm, Würfel und Zeit.",
		"300 Kugeln: jeder Typ kommt mit 4-5 Varianten mit Bonuseffekten.",
		"Keine doppelten Effekte mehr: Varianten eines Typs unterscheiden sich",
		"  immer in mindestens zwei Effekten, keine steckt in einer anderen.",
		"Artefakte: keine Teilmengen oder Kopien mehr (2-3 Effekte je Artefakt).",
		"Neues Update-Fenster mit allen Änderungen (dieses hier).",
	}},
	{"1.3.0-beta", []string{
		"Charakter-Profil: Name, Herkunft, 12 Völker, viele Anpassungen.",
		"Deine Figur erscheint im Spiel und in der Online-Bestenliste.",
		"Automatische Updates über GitHub.",
	}},
}

// changelogLines: all changes newer than the version the player last saw
func changelogLines(seen string) []string {
	var out []string
	for _, c := range changelog {
		if seen != "" && !versionNewer(c.ver, seen) {
			break
		}
		out = append(out, "@"+versionLabel(c.ver))
		out = append(out, c.lines...)
	}
	return out
}

func (g *Game) changelogPending() bool {
	if g.meta.SeenVer == gameVersion {
		return false
	}
	if g.meta.Runs == 0 && !g.meta.TutDone {
		// brand-new player: nothing to compare with
		g.meta.SeenVer = gameVersion
		g.saveMeta()
		return false
	}
	return true
}

// renderChangelog draws the popup over the title screen
func (g *Game) renderChangelog(mx, my int, click, enter bool) {
	lines := changelogLines(g.meta.SeenVer)
	title := "UPDATE INSTALLIERT"
	if g.notesOpen {
		lines, title = changelogLines(changelog[minI(2, len(changelog)-1)].ver), "PATCHNOTES"
	}
	if len(lines) > 22 {
		lines = append(lines[:21], "...")
	}
	blendRect(0, 0, fbW, fbH, cBlack, 0.6)
	w := 470
	h := 50 + len(lines)*11
	x, y := (fbW-w)/2, (fbH-h)/2
	boxT(x, y, w, h, title, cYellow)
	yy := y + 14
	for _, l := range lines {
		if strings.HasPrefix(l, "@") {
			drawText(x+12, yy, "Neu in "+l[1:], cYellow, 1)
		} else {
			drawText(x+12, yy, clip(l, w-24), cWhite, 1)
		}
		yy += 11
	}
	bx, by := x+w/2-50, y+h-24
	hov := inRect(mx, my, bx, by, 100, 16)
	c := uint32(cGrey2)
	if hov {
		c = cYellow
	}
	box(bx, by, 100, 16, c)
	drawTextC(bx+50, by+4, "OK", c, 1)
	if (hov && click) || enter || (g.notesOpen && in.press[0x1B]) {
		g.notesOpen = false
		g.meta.SeenVer = gameVersion
		g.saveMeta()
		g.lockInput()
	}
}
