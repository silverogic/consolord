package gfx

import "math"

// Shared primitives for the R2 ported buildings (smithy, market,
// dock_warehouse, watchtower). All drawing goes through paintBuf so every
// pixel stays on the active city palette ramps.

// paintForgeHearth paints an open glowing forge hearth (the furnace mouth)
// into the facade wall, separate from the smithy entrance doorway, and
// records the ForgeGlow anchor. The entrance itself stays a clearly readable
// dark doorway for the 40x52 HD door overlay. The standalone yard anvil is a
// map prop (anvil.png, marker 'a'), so no anvil is baked into the sprite.
func (p *paintBuf) paintForgeHearth(cx, botY, ow, h, seed int) {
	if ow < 8 {
		ow = 8
	}
	if h < 16 {
		h = 16
	}
	sp := archSpec{cx: cx, topY: botY - h, botY: botY, ow: ow, archH: maxInt(4, h/3)}
	// Stone hearth surround (dressed blocks + mantel shelf).
	outer := sp.grown(4)
	for y := outer.topY; y <= outer.botY; y++ {
		for x := outer.cx - outer.ow; x <= outer.cx+outer.ow; x++ {
			if !outer.inside(x, y) || sp.inside(x, y) {
				continue
			}
			t := 2
			if (y-outer.topY)%4 == 0 || (x-outer.cx+outer.ow)%7 == 0 {
				t = 1
			}
			if x < cx-ow {
				t++
			} else if x > cx+ow {
				t--
			}
			p.set(x, y, MatStone, clampInt(t+p.hashAt(x, y, seed+3)&1, 0, 4))
		}
	}
	// Mantel lintel above the arch.
	p.fillRect(cx-ow-5, sp.topY-5, 2*ow+11, 4, MatStoneTrim, 2)
	p.hLine(cx-ow-5, cx+ow+5, sp.topY-5, MatStoneTrim, 4)
	p.hLine(cx-ow-5, cx+ow+5, sp.topY-2, MatStoneTrim, 1)
	for x := cx - ow - 5; x <= cx+ow+5; x++ {
		p.ink(x, sp.topY-6)
	}
	p.ink(cx-ow-6, sp.topY-5)
	p.ink(cx+ow+6, sp.topY-5)
	p.ink(cx-ow-6, sp.topY-4)
	p.ink(cx+ow+6, sp.topY-4)
	// Dark firebox interior with a brick back wall.
	for y := sp.topY; y <= sp.botY; y++ {
		for x := cx - ow; x <= cx+ow; x++ {
			if !sp.inside(x, y) {
				continue
			}
			if y < sp.topY+sp.archH+6 {
				if (y-sp.topY)%5 == 0 {
					p.set(x, y, MatStone, 0)
				} else {
					p.set(x, y, MatBrick, 1+p.hashAt(x/3, y/2, seed+11)%2)
				}
			} else {
				t := 0
				if p.hashAt(x/2, y/3, 17)&3 == 0 {
					t = 1
				}
				p.set(x, y, MatIron, t)
			}
		}
	}
	// Iron fire basket / grate.
	grateY := botY - h/3
	for x := cx - ow + 2; x <= cx+ow-2; x++ {
		if p.opaque(x, grateY) {
			p.set(x, grateY, MatIron, 2)
			p.set(x, grateY+1, MatIron, 0)
		}
	}
	for x := cx - ow + 4; x <= cx+ow-4; x += 6 {
		for y := grateY; y <= botY-1; y++ {
			if p.opaque(x, y) {
				p.set(x, y, MatIron, 2)
			}
		}
	}
	// Ember bed with hot coals.
	emberTop := botY - h/2
	for y := emberTop; y <= botY-1; y++ {
		for x := cx - ow + 1; x <= cx+ow-1; x++ {
			if !sp.inside(x, y) {
				continue
			}
			rel := float64(y-emberTop) / float64(maxInt(1, botY-1-emberTop))
			hh := p.hashAt(x, y, 31)
			switch {
			case rel > 0.65 && hh%3 == 0:
				p.set(x, y, MatBrass, 4)
			case rel > 0.45 && hh%2 == 0:
				p.set(x, y, MatBrass, 3)
			case rel > 0.25 && hh%3 != 0:
				p.set(x, y, MatClay, 3)
			case hh%4 == 0:
				p.set(x, y, MatClay, 2)
			default:
				p.set(x, y, MatIron, 0)
			}
		}
	}
	// Flame tongues licking up from the coals.
	for i := 0; i < 4; i++ {
		fx := cx - ow + 3 + (i*(2*ow-6))/4
		fh := 4 + p.hashAt(i, 5, seed+23)%5
		for k := 0; k < fh; k++ {
			y := emberTop - k
			if sp.inside(fx, y) {
				t := 4
				if k > fh/2 {
					t = 3
				}
				p.set(fx, y, MatBrass, t)
				p.set(fx+1, y, MatClay, 2)
			}
		}
	}
	// Spark pixels rising.
	for i := 0; i < 4; i++ {
		sx := cx - ow + 3 + p.hashAt(i, 3, seed+41)%maxInt(1, 2*ow-6)
		sy := emberTop - 5 - p.hashAt(i, 7, seed+43)%(maxInt(2, h/2))
		if sp.inside(sx, sy) {
			p.set(sx, sy, MatBrass, 4)
		}
	}
	// Ink the hearth opening rim.
	for y := sp.topY - 1; y <= sp.botY+1; y++ {
		for x := cx - ow - 1; x <= cx+ow+1; x++ {
			if sp.inside(x, y) {
				continue
			}
			if sp.inside(x-1, y) || sp.inside(x+1, y) || sp.inside(x, y-1) || sp.inside(x, y+1) {
				p.ink(x, y)
			}
		}
	}
	// AO cast on the wall around and under the hearth.
	for y := sp.botY + 2; y <= sp.botY+5; y++ {
		for x := cx - ow - 4; x <= cx+ow+4; x++ {
			p.darkenDither(x, y, 0.8*(1-float64(y-sp.botY-2)/4))
		}
	}
	// Record the forge glow centered on the fire bed.
	p.forge = &WindowPoint{
		U: float64(cx) / float64(p.w),
		V: float64(emberTop+2) / float64(p.h),
		W: float64(minInt(28, 2*ow-2)) / float64(p.w),
		H: float64(maxInt(14, h/2)) / float64(p.h),
	}
}

// paintAwning paints a striped shop/market awning with a scalloped valance,
// optional timber support poles reaching down to poleBot, and cast AO on the
// facade below.
func (p *paintBuf) paintAwning(x0, x1, topY, bandH, poleBot int, matA, matB MatID, seed int) {
	if x1 <= x0 || bandH < 4 {
		return
	}
	// Support posts (behind canopy).
	if poleBot > topY+bandH {
		for _, px := range []int{x0 + 1, x1 - 3} {
			p.paintBeamV(px, topY+bandH-2, poleBot, 3)
		}
	}
	// Canopy stripes.
	for y := topY; y < topY+bandH; y++ {
		ry := y - topY
		t := 3
		switch {
		case ry == 0:
			t = 4
		case ry == 1:
			t = 3
		case ry == bandH-2:
			t = 2
		case ry == bandH-1:
			t = 1
		}
		for x := x0; x <= x1; x++ {
			m := matA
			if ((x-x0)/6)&1 == 1 {
				m = matB
			}
			tone := t
			switch (x - x0) % 6 {
			case 0:
				tone--
			case 2:
				tone++
			}
			if ry >= 2 && p.hashAt(x, y, seed+5)&23 == 0 {
				tone--
			}
			p.set(x, y, m, clampInt(tone, 0, 4))
		}
		p.ink(x0-1, y)
		p.ink(x1+1, y)
	}
	for x := x0 - 1; x <= x1+1; x++ {
		p.ink(x, topY-1)
	}
	// Scalloped valance hanging below the canopy.
	for x := x0; x <= x1; x++ {
		m := matA
		if ((x-x0)/6)&1 == 1 {
			m = matB
		}
		lx := (x - x0) % 6
		h := 2
		if lx >= 1 && lx <= 4 {
			h = 3
		}
		for d := 0; d < h; d++ {
			t := 2
			if d == h-1 {
				t = 1
			}
			p.set(x, topY+bandH+d, m, t)
		}
		if lx == 0 {
			p.ink(x, topY+bandH)
		}
		if lx == 5 {
			p.ink(x, topY+bandH)
		}
	}
	// AO cast on the wall below the awning.
	for x := x0 - 1; x <= x1+1; x++ {
		for d := 0; d < 6; d++ {
			p.darkenDither(x, topY+bandH+4+d, 0.85*(1-float64(d)/6))
		}
	}
}

// paintStallCounter paints a timber plank counter/table front for a market
// stall or dock loading bench.
func (p *paintBuf) paintStallCounter(x0, x1, topY, botY int, seed int) {
	if x1 <= x0 || botY <= topY {
		return
	}
	// Front panel planks.
	for y := topY; y <= botY; y++ {
		for x := x0; x <= x1; x++ {
			t := 2
			lx := (x - x0) % 10
			if lx == 0 {
				t = 0
			} else if lx == 1 {
				t = 3
			}
			if p.hashAt(x/2, y, seed+3)%11 == 0 {
				t--
			}
			p.set(x, y, MatOak, clampInt(t, 0, 4))
		}
		// Ink vertical plank seams.
		for x := x0; x <= x1; x += 10 {
			p.ink(x, y)
		}
	}
	// Counter top slab.
	p.fillRect(x0-2, topY-2, x1-x0+5, 3, MatOak, 3)
	p.hLine(x0-1, x1+1, topY-2, MatOak, 4)
	p.hLine(x0-1, x1+1, topY, MatOak, 1)
	for x := x0 - 2; x <= x1+2; x++ {
		p.ink(x, topY+1)
	}
	p.ink(x0-3, topY-2)
	p.ink(x1+3, topY-2)
	p.ink(x0-3, topY-1)
	p.ink(x1+3, topY-1)
	// Vertical legs/ink ends.
	p.vLine(x0-1, topY-1, botY, MatInk, 0)
	p.vLine(x1+1, topY-1, botY, MatInk, 0)
	for x := x0; x <= x1; x++ {
		p.ink(x, botY)
		p.darken(x, botY-1, 1)
	}
	// Foot rail and brackets.
	p.hLine(x0+1, x1-1, botY-6, MatOak, 1)
	for x := x0 + 4; x < x1-2; x += 14 {
		p.hLine(x, x+2, botY-6, MatOak, 3)
	}
}

// paintQuenchTrough paints a stone/iron smithy quench trough filled with
// water (no anvil).
func (p *paintBuf) paintQuenchTrough(x, baseY int) {
	const w, h = 30, 13
	y0 := baseY - h + 1
	p.fillRect(x, y0+3, w, h-3, MatStoneTrim, 2)
	// Stone block joints.
	for yy := y0 + 3; yy < y0+h; yy++ {
		if (yy-y0)%4 == 0 {
			for xx := x; xx < x+w; xx++ {
				p.set(xx, yy, MatStoneTrim, 1)
			}
		}
	}
	for xx := x; xx < x+w; xx++ {
		if p.hashAt(xx/5, 0, 9)&3 == 0 {
			p.set(xx, y0+4, MatStoneTrim, 3)
		}
	}
	// Rim.
	p.fillRect(x-1, y0, w+2, 4, MatStoneTrim, 3)
	p.hLine(x-1, x+w, y0, MatStoneTrim, 4)
	p.hLine(x-1, x+w, y0+3, MatStoneTrim, 1)
	// Water surface.
	p.fillRect(x+2, y0+1, w-4, 2, MatGlass, 1)
	for xx := x + 2; xx < x+w-2; xx++ {
		if p.hashAt(xx, 2, 13)&3 == 0 {
			p.set(xx, y0+1, MatGlass, 3)
		}
	}
	// Ink outline + shading.
	for xx := x - 1; xx <= x+w; xx++ {
		p.ink(xx, y0-1)
		p.ink(xx, y0+h)
	}
	p.vLine(x-2, y0+1, y0+h, MatInk, 0)
	p.vLine(x+w+1, y0+1, y0+h, MatInk, 0)
	for yy := y0 + 4; yy < y0+h; yy++ {
		p.set(x, yy, MatStoneTrim, 3)
		p.set(x+w-1, yy, MatStoneTrim, 1)
	}
	// Iron hoops.
	for _, hx := range []int{x + 5, x + w - 8} {
		p.vLine(hx, y0+4, y0+h-1, MatIron, 2)
		p.vLine(hx+1, y0+4, y0+h-1, MatIron, 1)
	}
}

// paintToolRack paints a wall-mounted smithy tool rail with a hammer, tongs
// and horseshoe (no anvil silhouette).
func (p *paintBuf) paintToolRack(x, y int) {
	const w = 24
	// Rail.
	p.paintBeamH(x, x+w, y, 3)
	// Hammer.
	for yy := y + 3; yy < y+13; yy++ {
		p.set(x+4, yy, MatOak, 2)
		p.set(x+5, yy, MatOak, 1)
	}
	p.fillRect(x+1, y+12, 8, 4, MatIron, 3)
	p.hLine(x+1, x+8, y+12, MatIron, 4)
	p.hLine(x+1, x+8, y+15, MatIron, 1)
	p.rectInk(x, y+11, 10, 6)
	// Tongs.
	for k := 0; k < 2; k++ {
		p.line(x+12+k, y+4, x+10+k*3, y+16, MatIron, 2)
	}
	p.set(x+12, y+3, MatIron, 3)
	p.set(x+13, y+3, MatIron, 2)
	// Horseshoe.
	for _, pt := range [][2]int{{19, 5}, {20, 6}, {21, 7}, {21, 8}, {21, 9}, {20, 10}, {19, 11}} {
		p.set(x+pt[0], y+pt[1], MatIron, 3)
		p.set(x+pt[0]-1, y+pt[1], MatIron, 2)
	}
	p.set(x+18, y+5, MatIron, 4)
	// AO under rail on wall.
	for yy := y + 17; yy < y+20; yy++ {
		for xx := x; xx < x+w; xx++ {
			p.darkenDither(xx, yy, 0.6)
		}
	}
}

// paintCupola paints a small roof ridge belfry/cupola with a pyramid cap and
// brass ball finial. It stays short so it fits the low market hall canvas.
func (p *paintBuf) paintCupola(cx, baseY, w, h int, material RoofMaterial, seed int) {
	if w < 10 {
		w = 10
	}
	x0, x1 := cx-w/2, cx+w/2
	// Timber belfry body.
	for y := baseY - h; y < baseY; y++ {
		for x := x0; x <= x1; x++ {
			t := 2
			if x == x0+1 || x == x1-1 {
				t = 3
			} else if x == x1-2 {
				t = 1
			}
			p.set(x, y, MatOak, t)
		}
		p.ink(x0-1, y)
		p.ink(x1+1, y)
	}
	// Arched louver openings.
	aw := maxInt(3, w/4)
	for _, ox := range []int{cx - w/4, cx + w/4} {
		for y := baseY - h + 2; y <= baseY-2; y++ {
			for x := ox - aw/2; x <= ox+aw/2; x++ {
				if y == baseY-h+2 && (x == ox-aw/2 || x == ox+aw/2) {
					continue
				}
				t := 0
				if (y-(baseY-h))%2 == 0 {
					t = 2
				}
				p.set(x, y, MatIron, t)
			}
		}
		p.ink(ox-aw/2-1, baseY-h+2)
		p.ink(ox+aw/2+1, baseY-h+2)
	}
	// Eave board.
	p.hLine(x0-2, x1+2, baseY, MatOak, 3)
	p.hLine(x0-2, x1+2, baseY+1, MatOak, 1)
	p.ink(x0-3, baseY)
	p.ink(x1+3, baseY)
	// Pyramid cap.
	roofH := maxInt(5, w/2)
	apexY := baseY - h - roofH
	rows := triangleRows(cx, w/2+2, apexY, baseY-h-1)
	base := func(x, y int) float64 {
		ty := float64(y-apexY) / float64(maxInt(1, roofH))
		tx := float64(x-(cx-w/2)) / float64(w+4)
		return 3.2 - 0.9*ty - 0.45*tx
	}
	p.roofRows(rows, material, seed+11, apexY, base)
	// Ink roof edges.
	for _, rs := range rows {
		p.ink(rs.l-1, rs.y)
		p.ink(rs.r+1, rs.y)
	}
	p.ink(cx, apexY-1)
	// Brass finial ball.
	p.disc(cx, apexY-3, 2, MatBrass, 3)
	p.set(cx-1, apexY-4, MatBrass, 4)
	p.ink(cx-2, apexY-3)
	p.ink(cx+2, apexY-3)
	p.ink(cx, apexY-6)
	// AO on roof below.
	for x := x0 - 3; x <= x1+3; x++ {
		for d := 1; d < 4; d++ {
			p.darkenDither(x, baseY+d, 0.7*(1-float64(d)/4))
		}
	}
}

// paintRoofLouver paints a low iron/stone roof vent (mining town and dock
// roof monitor detail) sitting on the roof plane.
func (p *paintBuf) paintRoofLouver(cx, baseY, w int, mat MatID, seed int) {
	if w < 8 {
		w = 8
	}
	x0 := cx - w/2
	h := 9
	// body
	p.fillRect(x0, baseY-h, w, h, mat, 2)
	for i := 0; i < 4; i++ {
		yy := baseY - h + 1 + i*2
		for x := x0 + 1; x < x0+w-1; x++ {
			p.set(x, yy, MatIron, 0)
		}
	}
	for y := baseY - h; y < baseY; y++ {
		p.set(x0, y, mat, 3)
		p.set(x0+w-1, y, mat, 1)
		p.ink(x0-1, y)
		p.ink(x0+w, y)
	}
	// Little pitched cap.
	p.fillRect(x0-2, baseY-h-3, w+4, 3, mat, 3)
	p.hLine(x0-2, x0+w+1, baseY-h-3, mat, 4)
	p.hLine(x0-2, x0+w+1, baseY-h-1, mat, 1)
	for x := x0 - 2; x <= x0 + w + 1; x++ {
		p.ink(x, baseY-h-4)
	}
	p.ink(x0-3, baseY-h-3)
	p.ink(x0+w+2, baseY-h-3)
	// Cast shadow on roof down-right + ink base.
	for d := 0; d < 4; d++ {
		for x := x0; x <= x0+w+2; x++ {
			p.darkenDither(x+d+2, baseY+d, 0.7*(1-float64(d)/4))
		}
	}
}

// paintCrane paints a dockside timber hoist crane with a braced mast, jib,
// iron pulley, rope and a hooked cargo crate. jibTipX is the outer end of
// the jib arm; the mast stands at mastX..mastX+5.
func (p *paintBuf) paintCrane(mastX, baseY, topY, jibTipX int, seed int) {
	mastW := 5
	// Stone base block.
	p.fillAshlar(mastX-5, baseY-12, mastX+mastW+5, baseY+1, MatStoneTrim, seed+3, 6, 12, 2)
	for x := mastX - 6; x <= mastX+mastW+5; x++ {
		p.ink(x, baseY-13)
		p.ink(x, baseY)
	}
	p.vLine(mastX-6, baseY-12, baseY, MatInk, 0)
	p.vLine(mastX+mastW+6, baseY-12, baseY, MatInk, 0)
	// Mast.
	p.paintBeamV(mastX, topY, baseY-11, mastW)
	// Cross braces on the mast.
	for y := topY + 20; y < baseY-26; y += 34 {
		p.kneeBrace(mastX+1, y+18, mastX+mastW-2, y, 2.5)
		p.kneeBrace(mastX+mastW-2, y+18, mastX+1, y, 2.5)
	}
	// Jib arm.
	armY := topY + 6
	ax0, ax1 := jibTipX, mastX+mastW
	if ax0 > ax1 {
		ax0, ax1 = ax1, ax0
	}
	p.paintBeamH(ax0, ax1+2, armY, 5)
	// Diagonal tension brace from mast to jib.
	p.kneeBrace(mastX+1, armY+26, jibTipX+6, armY+4, 3)
	// Pulley wheel at the jib tip.
	px := jibTipX + 2
	p.disc(px, armY+8, 4, MatIron, 2)
	p.disc(px, armY+8, 2, MatBrass, 3)
	p.ring(px, armY+8, 4, 1, MatIron, 1)
	p.ink(px-5, armY+8)
	p.ink(px+5, armY+8)
	p.ink(px, armY+3)
	p.ink(px, armY+13)
	p.vLine(px-1, armY+4, armY+12, MatIron, 0)
	// Rope down to hanging cargo.
	ropeBot := armY + 88
	for y := armY + 12; y < ropeBot; y++ {
		p.set(px, y, MatThatch, 2)
		if y&1 == 0 {
			p.set(px, y, MatThatch, 1)
		}
		p.ink(px-1, y)
	}
	// Hook and strapped crate hanging from the rope.
	cw, _ := stampSizeByName("crate")
	if cw == 0 {
		cw = 12
	}
	crateX := px - cw/2
	crateTop := ropeBot
	// Sling ropes around the crate.
	for dx := 2; dx < cw-1; dx += 3 {
		p.set(px, crateTop-2, MatThatch, 3)
	}
	p.placeProp("crate", crateX, crateTop+11, false)
	p.hLine(crateX-1, crateX+cw, crateTop-1, MatThatch, 3)
	p.ink(crateX-2, crateTop-1)
	p.ink(crateX+cw+1, crateTop-1)
	// Hook ring.
	p.ink(px-1, ropeBot-2)
	p.ink(px+1, ropeBot-2)
	p.set(px, ropeBot-1, MatIron, 2)
	// Cast shadow of mast/jib on the facade behind (dither down-right).
	for y := topY; y < baseY-12; y++ {
		for x := mastX + mastW; x < mastX+mastW+7; x++ {
			p.darkenDither(x, y, 0.55)
		}
	}
	for y := armY + 6; y < armY+12; y++ {
		for x := ax0 + 2; x < ax1; x++ {
			p.darkenDither(x+5, y, 0.45)
		}
	}
}

// paintFlagpole paints a tall pole with a waving pennant flag. topY is the
// tip of the pole; poleBot is where the pole meets the roof/parapet.
func (p *paintBuf) paintFlagpole(cx, topY, poleBot, flagW, flagH int, mat MatID, seed int) {
	// Pole (iron/wood).
	for y := topY; y <= poleBot; y++ {
		p.set(cx, y, MatIron, 2)
		p.set(cx+1, y, MatIron, 1)
		p.ink(cx-1, y)
	}
	// Brass ball tip.
	p.disc(cx, topY-2, 2, MatBrass, 3)
	p.set(cx-1, topY-3, MatBrass, 4)
	p.ink(cx-2, topY-2)
	p.ink(cx+2, topY-2)
	p.ink(cx, topY-5)
	// Waving flag streaming right from the pole.
	fy := topY + 3
	for x := 0; x < flagW; x++ {
		wave := int(math.Round(math.Sin(float64(x)*0.75+float64(seed%7)) * 1.4))
		colH := flagH
		if x > flagW*3/4 {
			// swallowtail notch at the fly end
			cut := (x - flagW*3/4)
			if cut*2 < flagH {
				colH = flagH - cut*2
			}
		}
		for y := 0; y < colH; y++ {
			t := 2
			switch {
			case y == 0:
				t = 4
			case y == colH-1:
				t = 1
			case (x/3+y/2)%2 == 0:
				t = 3
			}
			if x == 0 {
				t = 3
			}
			p.set(cx+2+x, fy+y+wave, mat, t)
		}
	}
	// Ink outline around the flag (top/bottom/end).
	for x := 0; x < flagW; x++ {
		wave := int(math.Round(math.Sin(float64(x)*0.75+float64(seed%7)) * 1.4))
		colH := flagH
		if x > flagW*3/4 {
			cut := (x - flagW*3/4)
			if cut*2 < flagH {
				colH = flagH - cut*2
			}
		}
		p.ink(cx+2+x, fy+wave-1)
		p.ink(cx+2+x, fy+wave+colH)
	}
	p.ink(cx+2, fy-1)
	p.ink(cx+2, fy+flagH)
}

// paintCrenellations paints battlement merlons along a wall top from x0..x1.
// baseY is the top row of the wall below; merlons rise h pixels above it.
func (p *paintBuf) paintCrenellations(x0, x1, baseY, h, merlonW, gapW int, mat MatID, seed int) {
	if merlonW < 4 {
		merlonW = 4
	}
	if gapW < 3 {
		gapW = 3
	}
	// Wall parapet band first.
	p.fillAshlar(x0, baseY-4, x1+1, baseY+1, mat, seed+3, 8, 13, 2)
	for x := x0; x <= x1; x++ {
		p.set(x, baseY-4, MatStoneTrim, 3)
		p.set(x, baseY-3, MatStoneTrim, 2)
		p.ink(x, baseY-5)
		p.darkenDither(x, baseY, 0.85)
	}
	p.ink(x0-1, baseY-4)
	p.ink(x1+1, baseY-4)
	// Merlons.
	for mx := x0 + 1; mx+merlonW <= x1; mx += merlonW + gapW {
		p.fillAshlar(mx, baseY-4-h, mx+merlonW, baseY-3, mat, seed+mx, 8, merlonW+3, 2)
		for x := mx; x < mx+merlonW; x++ {
			p.set(x, baseY-4-h, MatStoneTrim, 4)
			p.set(x, baseY-3-h, MatStoneTrim, 2)
			p.ink(x, baseY-5-h)
		}
		p.vLine(mx-1, baseY-4-h, baseY-4, MatInk, 0)
		p.vLine(mx+merlonW, baseY-4-h, baseY-4, MatInk, 0)
		p.ink(mx-1, baseY-5-h)
		p.ink(mx+merlonW, baseY-5-h)
		// lit left edge, shaded right edge
		for y := baseY - 4 - h; y < baseY-4; y++ {
			p.lighten(mx, y, 1)
			p.darken(mx+merlonW-1, y, 1)
		}
	}
}

// paintArrowSlit paints a narrow recessed arrow loop with a small cross slit
// and records it as a night-light anchor (tiny dark pane).
func (p *paintBuf) paintArrowSlit(cx, topY, h int, record bool) {
	// Stone surround.
	p.fillRect(cx-4, topY-2, 9, h+4, MatStoneTrim, 2)
	p.hLine(cx-4, cx+4, topY-2, MatStoneTrim, 4)
	p.hLine(cx-4, cx+4, topY+h+1, MatStoneTrim, 1)
	for y := topY - 2; y <= topY+h+1; y++ {
		p.set(cx-4, y, MatStoneTrim, 3)
		p.set(cx+4, y, MatStoneTrim, 1)
		p.ink(cx-5, y)
		p.ink(cx+5, y)
	}
	p.ink(cx-4, topY-3)
	p.ink(cx+4, topY-3)
	// Dark slit.
	for y := topY; y < topY+h; y++ {
		for x := cx - 1; x <= cx+1; x++ {
			p.set(x, y, MatIron, 0)
		}
	}
	// Cross slit arms.
	mid := topY + h/2
	for x := cx - 3; x <= cx+3; x++ {
		p.set(x, mid, MatIron, 0)
		p.ink(x, mid-1)
		p.ink(x, mid+1)
	}
	// Reveal highlight left edge and ink inner edges.
	for y := topY; y < topY+h; y++ {
		p.set(cx-2, y, MatStoneTrim, 1)
		p.ink(cx-3, y)
		p.ink(cx+2, y)
	}
	p.ink(cx, topY-1)
	p.ink(cx, topY+h)
	if record {
		p.recordWindow(cx, topY+h/2, 3, h-4)
	}
}

// paintTowerHoarding paints a jettied timber gallery around a watchtower top:
// plank wall, posts, railing balusters and underside corbel/AO.
func (p *paintBuf) paintTowerHoarding(x0, x1, topY, botY int, seed int) {
	// Plank infill.
	for y := topY; y <= botY; y++ {
		for x := x0; x <= x1; x++ {
			t := 2
			lx := ((x - x0) / 4) % 2
			if lx == 1 {
				t = 3
			}
			if (x-x0)%4 == 0 {
				t = 0
			}
			if p.hashAt(x/2, y, seed+7)&15 == 0 {
				t--
			}
			p.set(x, y, MatOak, clampInt(t, 0, 4))
		}
	}
	// Plank seams + horizontal rails.
	for x := x0; x <= x1; x += 4 {
		p.ink(x, topY)
		p.ink(x, botY)
	}
	p.paintBeamH(x0-2, x1+3, topY, 4)
	p.paintBeamH(x0-1, x1+2, botY-2, 3)
	// Corner + intermediate posts.
	for _, px := range []int{x0, (x0 + x1) / 2 - 1, x1 - 3} {
		p.paintBeamV(px, topY, botY+1, 4)
	}
	// Underside corbels / brackets.
	for x := x0 + 4; x < x1-4; x += 12 {
		p.kneeBrace(x, botY+7, x+6, botY+1, 3)
		p.set(x, botY+1, MatOak, 2)
		p.set(x+1, botY+1, MatOak, 1)
	}
	for x := x0; x <= x1; x++ {
		p.ink(x, botY+1)
		p.ink(x, botY+2)
	}
	// AO cast onto the shaft below the gallery.
	for x := x0 + 2; x <= x1-2; x++ {
		for d := 0; d < 7; d++ {
			p.darkenDither(x, botY+3+d, 0.85*(1-float64(d)/8))
		}
	}
	// Ink outer vertical edges.
	for y := topY; y <= botY; y++ {
		p.ink(x0-1, y)
		p.ink(x1+1, y)
	}
}

// paintFlag uses the cloth ramp for a tower banner/flag on a short pole.
func (p *paintBuf) paintTowerFlag(cx, topY, poleBot, w, h int, seed int) {
	p.paintFlagpole(cx, topY, poleBot, w, h, MatCloth, seed)
}
