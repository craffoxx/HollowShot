package main

import (
	"fmt"
	"math"
	"math/rand"
)

// The merchant: a market stall in the cave. Balls rest on a wooden ball
// holder on the counter, artifacts sit on the shelf behind the merchant,
// potions and crystals (only sometimes in stock) stand on the counter.

type Offer struct {
	ball  *BallVar
	art   *Artifact
	heal  bool
	price int
	sold  bool
}

var merchantHello = []string{
	"Willkommen, Gräber! Schau dich um.",
	"Frische Ware aus der Tiefe!",
	"Splitter? Dann reden wir Geschäfte.",
	"Nur das Beste für dich, Freund.",
	"Was darf es heute sein?",
}

func (g *Game) shopPrice(base int) int {
	f := 1 - 0.03*float64(g.ups["shop"])
	if g.rel(R_HAENDLERBRIEF) {
		f *= 0.75
	}
	if g.dm(DM_GOLD) {
		f *= 0.7
	}
	if g.cu(3) {
		f *= 1.25
	}
	return maxi(1, int(math.Round(float64(base)*f)))
}

func (g *Game) openShop(after func()) {
	g.dailySeed(4)
	g.boughtHeal, g.boughtCrystal = false, false
	g.rs.freeRoll = g.rel(R_FEILSCHER)
	g.rollOffers()
	g.shopSay(merchantHello[rand.Intn(len(merchantHello))], cWhite)
	g.shopAfter = after
	g.st = ST_MERCHANT
	g.lockInput()
	playSound(sndUnlock)
}

// rollOffers fills the stall (also used by the reroll button)
func (g *Game) rollOffers() {
	g.offers = nil
	used := map[int]bool{}
	for _, sl := range g.loadout {
		if sl.lvl >= 5 {
			used[sl.v.id] = true // a maxed ball would be bought for nothing
		}
	}
	for k, tries := 0, 0; k < 3 && tries < 20; tries++ {
		v := randomBallOf(rollRarity(g.luck()))
		if used[v.id] {
			continue
		}
		k++
		used[v.id] = true
		g.offers = append(g.offers, Offer{ball: v, price: g.shopPrice(ballPrice[v.rarity])})
	}
	owned := map[int]bool{}
	for _, st := range g.arts {
		owned[st.a.id] = true
	}
	owned[quiverArt.id] = true
	for k := 0; k < 4; k++ {
		a := randomArtOf(rollRarity(g.luck()), owned)
		if a == nil {
			continue
		}
		owned[a.id] = true
		g.offers = append(g.offers, Offer{art: a, price: g.shopPrice(artPrice[a.rarity])})
	}
	// potion and multiplier crystal: only sometimes, and once per visit
	if !g.boughtCrystal && rand.Float64() < 0.35 {
		g.offers = append(g.offers, Offer{art: quiverArt, price: g.shopPrice(28)})
	}
	// the fixed merchant before a boss always has a potion, otherwise only sometimes
	if !g.boughtHeal && ((g.floor+1)%5 == 0 || rand.Float64() < 0.45) {
		g.offers = append(g.offers, Offer{heal: true, price: g.shopPrice(18)})
	}
}

// rerollCost grows with every reroll in the run
func (g *Game) rerollCost() int {
	if g.rs.freeRoll {
		return 0
	}
	return maxi(0, 5+5*g.rerolls-g.ups["reroll"])
}

func (g *Game) reroll() {
	c := g.rerollCost()
	if g.splitters < c {
		g.shopSay("Neue Ware kostet "+fmt.Sprint(c)+" Splitter!", cRedL)
		playSound(sndHurt)
		return
	}
	g.splitters -= c
	if g.rs.freeRoll {
		g.rs.freeRoll = false
	} else {
		g.rerolls++
	}
	g.rollOffers()
	g.shopSay("Mal sehen, was ich noch im Rucksack habe...", cWhite)
	playSound(sndUnlock)
}

func (g *Game) shopSay(msg string, c uint32) {
	g.shopMsg, g.shopMsgCol, g.shopMsgUntil = msg, c, g.ttime+3.5
}

func (g *Game) buy(k int) {
	o := &g.offers[k]
	if o.sold {
		return
	}
	if g.splitters < o.price {
		g.shopSay("Dafür reichen deine Splitter nicht!", cRedL)
		playSound(sndHurt)
		return
	}
	switch {
	case o.heal:
		if g.hearts >= g.maxHearts {
			g.shopSay("Du bist doch kerngesund!", cGrey3)
			return
		}
		g.hearts++
		g.boughtHeal = true
	case o.ball != nil:
		if len(g.loadout) >= maxSlots && !g.ownsBall(o.ball) {
			g.shopSay("Dein Kugel-Inventar ist voll! Verkaufe erst eine.", cRedL)
			playSound(sndHurt)
			return
		}
		g.addBall(o.ball, true)
	case o.art != nil:
		i := g.hasArt(o.art)
		if i < 0 && len(g.arts) >= maxArts {
			g.shopSay("Dein Artefakt-Inventar ist voll! Verkaufe erst eins.", cRedL)
			playSound(sndHurt)
			return
		}
		if i >= 0 && g.arts[i].n >= stackMax {
			g.shopSay("Mehr davon kannst du nicht tragen (max. 5).", cRedL)
			playSound(sndHurt)
			return
		}
		g.gainArtifact(o.art)
		if o.art.stack {
			g.boughtCrystal = true
		}
	}
	g.splitters -= o.price
	if g.rel(R_DIEBESHAND) && rand.Float64() < 0.15 {
		g.splitters += o.price
		g.shopSay("He! ... Ach, schon gut. Geht aufs Haus.", cYellow)
	}
	o.sold = true // every offer - stackables included - can be bought once per visit
	g.shopSay([]string{"Gute Wahl!", "Möge sie dir Glück bringen.", "Ein feines Stück!", "Beehre mich bald wieder."}[rand.Intn(4)], cGreen)
	playSound(sndCoin)
}

func (g *Game) renderMerchant() {
	if g.w != nil {
		g.renderPlay()
		blendRect(0, 0, fbW, fbH, cBlack, 0.9)
	} else {
		g.crtBackdrop()
		blendRect(0, 0, fbW, fbH, cBlack, 0.5)
	}
	invW := 232
	sx0 := 10
	sw := fbW - invW - 30
	cx := sx0 + sw/2
	tt, td, tc := "", "", uint32(0)
	tick := g.ttime

	// lantern glow behind the stall
	for r := 90; r > 0; r -= 6 {
		blendRect(cx-r*2, 120-r, r*4, r*2, cOrange, 0.012)
	}
	drawText(sx0+4, 8, "HÄNDLER", cPink, 2)
	g.splitterLabel(sx0+sw-60, 12)

	// ---- back wall shelf with artifacts ----
	shelfY := 92
	var arts, balls []int
	potion, crystal := -1, -1
	for k, o := range g.offers {
		switch {
		case o.heal:
			potion = k
		case o.art != nil && o.art.stack:
			crystal = k
		case o.art != nil:
			arts = append(arts, k)
		case o.ball != nil:
			balls = append(balls, k)
		}
	}
	fillRect(sx0+16, shelfY, sw-32, 6, 0x5a3a1e)
	fillRect(sx0+16, shelfY, sw-32, 2, 0x8a5a2e)
	rectLine(sx0+15, shelfY-1, sw-30, 8, cBlack)
	for _, bx := range []int{sx0 + 30, sx0 + sw - 34} {
		fillRect(bx, shelfY+7, 4, 10, 0x4a2a14)
		rectLine(bx-1, shelfY+6, 6, 12, cBlack)
	}
	slotW := (sw - 60) / maxi(4, len(arts))
	for i, k := range arts {
		o := &g.offers[k]
		ix := sx0 + 30 + slotW/2 + i*slotW
		iy := shelfY - 14
		hov := !o.sold && inRect(in.mx, in.my, ix-16, iy-14, 32, 40)
		if !o.sold {
			lift := 0
			if hov {
				lift = 3
				g.ringLine(float64(ix), float64(iy-lift), 13, o.art.col, 1)
			}
			drawRelicArt(ix, iy-lift, o.art, tick)
			if hov {
				tt, td, tc = o.art.name, "Artefakt · "+rarInfo[o.art.rarity].name+"\n"+o.art.desc(), rarInfo[o.art.rarity].col
				if in.lPress {
					g.buy(k)
				}
			}
		}
		priceTag(ix, shelfY+10, o.price, o.sold, g.splitters >= o.price, hov)
	}

	// ---- awning ----
	aw := sw - 8
	ax := sx0 + 4
	for x := 0; x < aw; x++ {
		c := uint32(0xd04a7a)
		if (x/14)%2 == 1 {
			c = 0xf0e0d0
		}
		fillRect(ax+x, 30, 1, 22, c)
		sc := 22 + int(4*math.Sin(float64(x%14)/14*math.Pi))
		fillRect(ax+x, 30+22, 1, sc-22, c)
		fillRect(ax+x, 30+sc, 1, 1, cBlack)
	}
	rectLine(ax-1, 29, aw+2, 1, cBlack)
	fillRect(ax, 28, aw, 3, 0x6a3a1a)
	for _, px := range []int{ax + 2, ax + aw - 6} {
		fillRect(px, 30, 4, 170, 0x6a3a1a)
		rectLine(px-1, 30, 6, 170, cBlack)
	}
	// hanging lantern
	lx := ax + aw - 24
	line(lx, 56, lx, 64, cGrey2)
	fl := 0.7 + 0.3*math.Sin(tick*9)
	fillRect(lx-4, 64, 9, 11, cBlack)
	fillRect(lx-3, 65, 7, 9, mix(cOrange, cYellow, fl))
	fillRect(lx-1, 67, 3, 4, cWhite)

	// ---- the merchant ----
	mx, my := sx0+sw-62, 150
	g.drawMerchant(mx, my, tick)
	// speech bubble
	msg := g.shopMsg
	if msg != "" && g.ttime < g.shopMsgUntil {
		bw := textW(msg, 1) + 14
		bx := mx - 22 - bw
		if bx < sx0+8 {
			bx = sx0 + 8
		}
		by := my - 30
		box(bx, by, bw, 17, 0)
		fillRect(bx+bw-1, by+7, 4, 4, cBlack)
		fillRect(bx+bw+3, by+8, 3, 2, cBlack)
		drawText(bx+7, by+5, msg, g.shopMsgCol, 1)
	}

	// ---- counter with the ball holder ----
	ctY := 196
	fillRect(sx0+8, ctY, sw-16, 8, 0x8a5a2e)
	fillRect(sx0+8, ctY, sw-16, 2, 0xb07a40)
	fillRect(sx0+12, ctY+8, sw-24, 74, 0x5a3a1e)
	for y := ctY + 16; y < ctY+82; y += 12 {
		fillRect(sx0+12, y, sw-24, 1, 0x3a2410)
	}
	for x := sx0 + 40; x < sx0+sw-30; x += 60 {
		fillRect(x, ctY+8, 1, 74, 0x3a2410)
	}
	rectLine(sx0+7, ctY-1, sw-14, 10, cBlack)
	rectLine(sx0+11, ctY+8, sw-22, 75, cBlack)
	// ball holder: a carved rack with three cups
	rw := minI(sw-170, 60*maxi(3, len(balls)))
	rx := sx0 + 92
	fillRect(rx, ctY-8, rw, 8, 0x6a4424)
	fillRect(rx, ctY-8, rw, 2, 0x9a6a3a)
	rectLine(rx-1, ctY-9, rw+2, 10, cBlack)
	cupW := rw / maxi(3, len(balls))
	for i, k := range balls {
		o := &g.offers[k]
		bx := rx + cupW/2 + i*cupW
		// cup
		fillRect(bx-9, ctY-14, 18, 6, 0x4a2a14)
		fillRect(bx-7, ctY-14, 14, 2, 0x2a1408)
		rectLine(bx-10, ctY-15, 20, 8, cBlack)
		fillRect(bx-9, ctY-9, 18, 1, rarInfo[o.ball.rarity].col)
		hov := !o.sold && inRect(in.mx, in.my, bx-16, ctY-48, 32, 44)
		if !o.sold {
			bob := math.Sin(tick*2.5+float64(i)) * 1.5
			by := float64(ctY-24) + bob
			if hov {
				by -= 6
				g.ringLine(float64(bx), by, 13+math.Sin(tick*8), rarInfo[o.ball.rarity].col, 1)
			}
			c := o.ball.look.c1
			// glow under the ball
			blendCircle(float64(bx), by, 11, c, 0.1)
			drawBallTex(float64(bx), by, 8, o.ball, tick)
			if hov {
				tt, td, tc = o.ball.name, "Kugel · "+rarInfo[o.ball.rarity].name+"\n"+o.ball.desc(), rarInfo[o.ball.rarity].col
				if in.lPress {
					g.buy(k)
				}
			}
		}
		priceTag(bx, ctY+14, o.price, o.sold, g.splitters >= o.price, hov)
	}
	// potion on the left end of the counter
	if potion >= 0 {
		o := &g.offers[potion]
		px := sx0 + 34
		hov := !o.sold && inRect(in.mx, in.my, px-12, ctY-36, 24, 40)
		if !o.sold {
			lift := 0
			if hov {
				lift = 3
			}
			drawPotion(px, ctY-2-lift, tick)
			if hov {
				tt, td, tc = "Heiltrank", "Stellt ein Kernherz wieder her.\nNicht immer vorrätig.", cRedL
				if in.lPress {
					g.buy(potion)
				}
			}
		}
		priceTag(px, ctY+14, o.price, o.sold, g.splitters >= o.price, hov)
	}
	// multiplier crystal on the right end
	if crystal >= 0 {
		o := &g.offers[crystal]
		px := sx0 + 68
		hov := !o.sold && inRect(in.mx, in.my, px-12, ctY-36, 24, 40)
		if !o.sold {
			lift := 0
			if hov {
				lift = 3
			}
			drawCrystal(px, ctY-2-lift, tick)
			if hov {
				n := 0
				if i := g.hasArt(quiverArt); i >= 0 {
					n = g.arts[i].n
				}
				tt, td, tc = quiverArt.name, fmt.Sprintf("+0,5 maximaler Multiplikator.\nStapelbar bis 5 (du hast %d).\nNur einer pro Besuch.", n), rarInfo[quiverArt.rarity].col
				if in.lPress {
					g.buy(crystal)
				}
			}
		}
		priceTag(px, ctY+14, o.price, o.sold, g.splitters >= o.price, hov)
	}
	drawTextC(cx, ctY+56, "Linksklick auf eine Ware = kaufen", cGrey2, 1)

	// ---- inventory panel ----
	ix := fbW - invW - 10
	boxT(ix, 30, invW, fbH-30-34, "DEIN INVENTAR", cGrey3)
	drawText(ix+8, 40, "Klick auf +N = verkaufen", cGrey2, 1)
	_, t2, d2, c2 := g.drawInventory(ix+8, 52, invW-16, true)
	if t2 != "" {
		tt, td, tc = t2, d2, c2
	}
	rc := g.rerollCost()
	if btn(button{sx0 + 10, fbH - 26, 150, 16, fmt.Sprintf("NEU WÜRFELN (%d)", rc)}, false) {
		g.reroll()
		return
	}
	if btn(button{fbW/2 - 66, fbH - 26, 132, 16, "WEITER"}, true) || in.press[0x1B] {
		g.st = ST_DOORS
		g.saveRun()
		if after := g.shopAfter; after != nil {
			g.shopAfter = nil
			after()
		}
		return
	}
	if tt != "" {
		g.tooltip(in.mx+10, in.my+10, tt, td, tc)
	}
}

// priceTag: small paper tag with the price in splitters
func priceTag(cx, y, price int, sold, afford, hov bool) {
	t := fmt.Sprintf("%d", price)
	c := uint32(cPink)
	if !afford {
		c = cRedL
	}
	if sold {
		t, c = "VERKAUFT", cGrey2
	}
	w := textW(t, 1) + 16
	if sold {
		w -= 10
	}
	bg := uint32(0xe8dcc0)
	if hov {
		bg = cWhite
	}
	fillRect(cx-w/2-1, y-1, w+2, 13, cBlack)
	fillRect(cx-w/2, y, w, 11, bg)
	if sold {
		drawTextC(cx, y+2, t, 0x6a6a6a, 1)
		return
	}
	drawSprite(cx-w/2+2, y+2, sprGem, 1, 0)
	if c == cPink {
		c = 0x9a2a6a
	}
	drawText(cx-w/2+12, y+2, t, c, 1)
}

func (g *Game) drawMerchant(mx, my int, t float64) {
	sway := int(math.Round(math.Sin(t*1.5) * 1))
	cloak, dark := uint32(0x5a2a7a), uint32(0x3a1a4a)
	// body / cloak
	for y := 0; y < 46; y++ {
		hw := 12 + y/3
		fillRect(mx-hw-1+sway, my+y-1, hw*2+2, 1, cBlack)
	}
	for y := 0; y < 45; y++ {
		hw := 11 + y/3
		c := cloak
		if y%7 == 0 {
			c = dark
		}
		fillRect(mx-hw+sway, my+y, hw*2, 1, c)
	}
	// hood
	fillCircle(float64(mx+sway), float64(my-4), 14, cBlack)
	fillCircle(float64(mx+sway), float64(my-4), 13, cloak)
	fillCircle(float64(mx+sway), float64(my-1), 9, 0x120818)
	// glowing eyes (blink every few seconds)
	if math.Mod(t, 4) > 0.15 {
		ec := mix(cYellow, cOrange, 0.5+0.5*math.Sin(t*3))
		fillRect(mx-5+sway, my-3, 3, 2, ec)
		fillRect(mx+3+sway, my-3, 3, 2, ec)
	}
	// golden trim and a pendant
	fillRect(mx-12+sway, my+10, 24, 2, cMustard)
	fillRect(mx-2+sway, my+12, 4, 5, cYellow)
	fillRect(mx-1+sway, my+13, 2, 2, cRedL)
	// big backpack peeking out
	fillRect(mx+16+sway, my+4, 10, 22, cBlack)
	fillRect(mx+17+sway, my+5, 8, 20, 0x7a5a2a)
	fillRect(mx+17+sway, my+12, 8, 2, 0x4a3a1a)
	// hands resting on the counter
	for _, hx := range []int{mx - 22, mx + 16} {
		fillRect(hx, my+40, 7, 6, cBlack)
		fillRect(hx+1, my+41, 5, 4, 0xc8a080)
	}
}

func drawRelic(cx, cy int, c uint32, t float64) {
	// little cushion
	fillRect(cx-10, cy+9, 20, 5, cBlack)
	fillRect(cx-9, cy+10, 18, 3, 0x8a2a4a)
	// gem amulet
	bob := int(math.Round(math.Sin(t*2+float64(cx)) * 1))
	for dy := -8; dy <= 8; dy++ {
		hw := 8 - abs(dy)
		fillRect(cx-hw-1, cy+dy+bob, hw*2+3, 1, cBlack)
	}
	for dy := -7; dy <= 7; dy++ {
		hw := 7 - abs(dy)
		fillRect(cx-hw, cy+dy+bob, hw*2+1, 1, c)
	}
	for dy := -7; dy <= 0; dy++ {
		hw := (7 - abs(dy)) / 2
		fillRect(cx-hw-2, cy+dy+bob, hw+1, 1, mix(c, cWhite, 0.45))
	}
	if int(t*3+float64(cx))%5 == 0 {
		fillRect(cx-4, cy-4+bob, 2, 2, cWhite)
	}
}

func drawPotion(cx, by int, t float64) {
	// bottle standing on y=by
	fillRect(cx-8, by-16, 17, 17, cBlack)
	fillCircle(float64(cx), float64(by-8), 8, cBlack)
	fillCircle(float64(cx), float64(by-8), 7, 0xa0c0d0)
	lvl := 0.5 + 0.1*math.Sin(t*3)
	for y := -7; y <= 7; y++ {
		if float64(y) > -7+14*(1-lvl)-5 {
			hw := math.Sqrt(math.Max(0, 49-float64(y*y)))
			fillRect(cx-int(hw), by-8+y, int(hw)*2+1, 1, cRedL)
		}
	}
	fillRect(cx-3, by-21, 7, 6, cBlack)
	fillRect(cx-2, by-20, 5, 5, 0xa0c0d0)
	fillRect(cx-3, by-24, 7, 4, 0x8a5a2e)
	fillRect(cx-4, by-11, 2, 2, cWhite)
}

func drawCrystal(cx, by int, t float64) {
	glow := 0.6 + 0.4*math.Sin(t*4)
	c := mix(0x5ac8ff, cWhite, 0.3*glow)
	for dy := 0; dy < 22; dy++ {
		hw := 7 - abs(dy-11)*7/11
		fillRect(cx-hw-1, by-22+dy, hw*2+3, 1, cBlack)
	}
	for dy := 1; dy < 21; dy++ {
		hw := 6 - abs(dy-11)*6/11
		fillRect(cx-hw, by-22+dy, hw*2+1, 1, c)
		fillRect(cx-hw, by-22+dy, maxi(1, hw/2), 1, mix(c, cWhite, 0.5))
	}
	if glow > 0.9 {
		fillRect(cx+3, by-18, 2, 2, cWhite)
	}
}

// drawRelicArt: artifact icon on a little cushion (shelf display)
func drawRelicArt(cx, cy int, a *Artifact, t float64) {
	fillRect(cx-11, cy+10, 22, 5, cBlack)
	fillRect(cx-10, cy+11, 20, 3, 0x8a2a4a)
	bob := int(math.Round(math.Sin(t*2+float64(cx)) * 1))
	drawArtIcon(cx, cy+bob, 2, a)
}
