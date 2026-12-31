package ui

// DrawTavern renders a 16-bit 3/4 top-down medieval inn/tavern (48x44 px) with a triangular
// gable roof, arched shingles, half-timbered upper floor, arched windows (warmly lit at night),
// scalloped striped awning, stone steps, hanging ale sign, and animated chimney smoke.
func DrawTavern(fb *Framebuffer, anchorX, anchorY int, cityID string, isNight bool, animFrame int) {
	roof := CityRoofRamp(cityID)
	x0 := anchorX - 18
	y0 := anchorY - 30

	// Ground contact shadow (bottom-right, matching top-left 45° light)
	fb.FillRect(x0+4, y0+42, 46, 4, ColShadow)
	fb.FillRect(x0+47, y0+18, 4, 24, ColShadow)

	// Stone Chimney + animated smoke puffs
	fb.FillRect(x0+36, y0-3, 6, 10, ColInk)
	fb.FillRect(x0+37, y0-2, 4, 8, ColStoneMid)
	fb.FillRect(x0+37, y0-2, 2, 8, ColStoneLight)
	sOff := animFrame % 2
	fb.DrawEllipse(x0+39+sOff, y0-6, 2, 1, ColSmoke)
	fb.DrawEllipse(x0+41-sOff, y0-9, 3, 2, ColSmoke)

	// Triangular Gable Roof (rows 0..19) with overlapping curved shingle courses
	for ry := 0; ry <= 19; ry++ {
		inset := max(0, (12-ry)/2)
		lx := x0 + inset
		rx := x0 + 47 - inset
		for rxPos := lx; rxPos <= rx; rxPos++ {
			if rxPos == lx || rxPos == rx || ry == 0 || ry == 19 {
				fb.SetPixel(rxPos, y0+ry, ColInk)
				continue
			}
			// Scalloped shingle tile rhythm (3x3 rounded courses)
			course := ry % 3
			shingle := (rxPos + (ry/3)*2) % 4
			c := roof.Mid
			if rxPos < x0+24 {
				if course == 1 && shingle == 1 {
					c = roof.Light
				} else if course == 0 || shingle == 0 {
					c = roof.Dark
				}
			} else {
				// Right slope slightly shaded
				if course == 0 || shingle == 0 {
					c = roof.Dark
				}
			}
			fb.SetPixel(rxPos, y0+ry, c)
		}
	}
	// Decorative wooden ridge & eave trim
	fb.FillRect(x0+23, y0+1, 2, 18, ColWoodHi)
	fb.FillRect(x0+1, y0+18, 46, 1, ColWoodDark)

	// Upper Floor (rows 20..30): warm crimson/plaster wall with timber framing
	fb.FillRect(x0+2, y0+20, 44, 22, ColInk)
	fb.FillRect(x0+3, y0+20, 42, 10, ColCrimson)
	fb.FillRect(x0+3, y0+20, 42, 2, ColCrimsonDrk) // deep eave shadow
	fb.FillRect(x0+36, y0+20, 9, 10, ColCrimsonDrk) // right shadow
	// Half-timber vertical beams & middle sill
	for _, bx := range []int{3, 14, 33, 44} {
		fb.FillRect(x0+bx, y0+20, 2, 10, ColWoodDark)
	}
	fb.FillRect(x0+3, y0+29, 42, 2, ColWoodMid)
	fb.FillRect(x0+3, y0+29, 42, 1, ColWoodHi)

	// Lower Floor (rows 31..41): warm stone masonry
	fb.FillRect(x0+3, y0+31, 42, 10, ColStoneMid)
	fb.FillRect(x0+3, y0+31, 42, 1, ColStoneDark)
	fb.FillRect(x0+36, y0+31, 9, 10, ColStoneDark)
	for sy := 34; sy < 41; sy += 3 {
		for sx := 4; sx < 44; sx += 5 {
			fb.SetPixel(x0+sx, y0+sy, ColStoneLight)
		}
	}

	// 3 Upper Arched Windows + 2 Lower Arched Windows (warm emissive glow at night)
	drawArchedWindow12(fb, x0+7, y0+22, isNight)
	drawArchedWindow12(fb, x0+21, y0+22, isNight)
	drawArchedWindow12(fb, x0+35, y0+22, isNight)
	drawArchedWindow12(fb, x0+7, y0+33, isNight)
	drawArchedWindow12(fb, x0+35, y0+33, isNight)

	if isNight {
		fb.AddLight(float64(x0+24), float64(y0+34), 46.0, 0.85)
	}

	// Scalloped Striped Awning over entrance
	for ax := 0; ax < 16; ax++ {
		c := ColCrimson
		if (ax/2)%2 == 1 {
			c = ColCream
		}
		h := 3
		if ax%2 == 1 {
			h = 4 // scalloped rounded bottom edge
		}
		fb.FillRect(x0+16+ax, y0+30, 1, h, c)
	}

	// Arched Wooden Front Door + Brass Handle + Stone Steps
	fb.FillRect(x0+19, y0+33, 10, 9, ColInk)
	fb.FillRect(x0+20, y0+34, 8, 7, ColWoodMid)
	fb.FillRect(x0+21, y0+34, 6, 1, ColWoodLight)
	fb.FillRect(x0+21, y0+35, 2, 5, ColWoodLight)
	fb.SetPixel(x0+26, y0+37, ColGoldBright)
	fb.FillRect(x0+18, y0+41, 12, 2, ColStoneLight)
	fb.FillRect(x0+17, y0+43, 14, 1, ColStoneMid)

	// Hanging golden ale mug sign
	fb.FillRect(x0+29, y0+34, 3, 3, ColGoldDark)
	fb.FillRect(x0+29, y0+34, 2, 2, ColGoldBright)
}

func drawArchedWindow12(fb *Framebuffer, x, y int, isNight bool) {
	// Rounded stone arch
	fb.FillRect(x+1, y, 4, 1, ColStoneLight)
	fb.FillRect(x, y+1, 6, 5, ColInk)
	glass := ColWaterDark
	if isNight {
		glass = ColGoldBright
	}
	for dy := 1; dy <= 4; dy++ {
		for dx := 1; dx <= 4; dx++ {
			if isNight {
				fb.SetEmissivePixel(x+dx, y+dy, glass)
			} else {
				fb.SetPixel(x+dx, y+dy, glass)
			}
		}
	}
	if !isNight {
		fb.SetPixel(x+1, y+1, ColWaterLight) // daylight glass reflection
	}
	// Timber cross muntin & sill
	fb.FillRect(x+2, y+1, 1, 4, ColWoodDark)
	fb.FillRect(x+1, y+3, 4, 1, ColWoodDark)
	fb.FillRect(x, y+6, 6, 1, ColWoodHi)
}

// DrawCottage renders a cozy 3/4 top-down medieval village house (34x32 px, H tile).
func DrawCottage(fb *Framebuffer, anchorX, anchorY int, cityID string, isNight bool) {
	roof := CityRoofRamp(cityID)
	x0 := anchorX - 11
	y0 := anchorY - 20

	fb.FillRect(x0+3, y0+31, 32, 3, ColShadow)
	fb.FillRect(x0+33, y0+14, 3, 18, ColShadow)

	// Pitched shingle roof
	for ry := 0; ry <= 14; ry++ {
		inset := max(0, (8-ry)/2)
		lx := x0 + inset
		rx := x0 + 33 - inset
		for rxPos := lx; rxPos <= rx; rxPos++ {
			if rxPos == lx || rxPos == rx || ry == 0 || ry == 14 {
				fb.SetPixel(rxPos, y0+ry, ColInk)
				continue
			}
			c := roof.Mid
			if rxPos < x0+17 && (ry+rxPos)%3 == 0 {
				c = roof.Light
			} else if ry%3 == 0 || rxPos > x0+23 {
				c = roof.Dark
			}
			fb.SetPixel(rxPos, y0+ry, c)
		}
	}

	// Plaster & stone walls
	fb.FillRect(x0+2, y0+15, 30, 16, ColInk)
	fb.FillRect(x0+3, y0+15, 28, 9, ColPlaster)
	fb.FillRect(x0+3, y0+15, 28, 2, ColPlasterShd)
	fb.FillRect(x0+3, y0+24, 28, 6, ColStoneMid)
	fb.FillRect(x0+25, y0+15, 6, 15, ColPlasterShd)

	// Windows & wooden door
	drawArchedWindow12(fb, x0+5, y0+18, isNight)
	drawArchedWindow12(fb, x0+23, y0+18, isNight)
	if isNight {
		fb.AddLight(float64(x0+17), float64(y0+24), 32.0, 0.72)
	}

	fb.FillRect(x0+14, y0+22, 6, 9, ColInk)
	fb.FillRect(x0+15, y0+23, 4, 7, ColWoodMid)
	fb.SetPixel(x0+18, y0+26, ColGoldBright)
}

// DrawMarket renders a 16-bit scalloped striped market stall (36x28 px) with jars & crates.
func DrawMarket(fb *Framebuffer, anchorX, anchorY int, cityID string) {
	roof := CityRoofRamp(cityID)
	x0 := anchorX - 12
	y0 := anchorY - 16

	fb.FillRect(x0+3, y0+27, 34, 3, ColShadow)

	// Striped scalloped awning roof
	for ry := 0; ry < 12; ry++ {
		for rx := 0; rx < 36; rx++ {
			if rx == 0 || rx == 35 || ry == 0 {
				fb.SetPixel(x0+rx, y0+ry, ColInk)
				continue
			}
			// Scalloped rounded bottom trim on row 11
			if ry == 11 && (rx%4 == 0) {
				continue
			}
			if ry == 10 || ry == 11 {
				if (rx/4)%2 == 0 {
					fb.SetPixel(x0+rx, y0+ry, roof.Dark)
				} else {
					fb.SetPixel(x0+rx, y0+ry, ColPlasterShd)
				}
				continue
			}
			if (rx/4)%2 == 0 {
				if ry < 4 {
					fb.SetPixel(x0+rx, y0+ry, roof.Light)
				} else {
					fb.SetPixel(x0+rx, y0+ry, roof.Mid)
				}
			} else {
				fb.SetPixel(x0+rx, y0+ry, ColCream)
			}
		}
	}

	// Support posts & wooden counter
	fb.FillRect(x0+2, y0+12, 3, 15, ColWoodDark)
	fb.FillRect(x0+31, y0+12, 3, 15, ColWoodDark)
	fb.FillRect(x0+2, y0+19, 32, 8, ColInk)
	fb.FillRect(x0+3, y0+20, 30, 6, ColWoodMid)
	fb.FillRect(x0+3, y0+20, 30, 2, ColWoodHi)

	// Detailed wares: potion bottles, grain sack, spice basket, gold scales
	fb.FillRect(x0+6, y0+15, 4, 5, ColCream)
	fb.SetPixel(x0+7, y0+16, ColCrimson)
	fb.FillRect(x0+12, y0+16, 5, 4, ColWoodLight)
	fb.FillRect(x0+19, y0+15, 5, 5, ColCrimson)
	fb.FillRect(x0+26, y0+16, 4, 4, ColGoldBright)
}

// DrawQuestBoard renders a roofed medieval notice board (18x18 px).
func DrawQuestBoard(fb *Framebuffer, anchorX, anchorY int) {
	x0 := anchorX - 3
	y0 := anchorY - 8
	fb.DrawContactShadow(x0+9, y0+17, 8, 2)
	fb.FillRect(x0+3, y0+12, 2, 5, ColWoodDark)
	fb.FillRect(x0+13, y0+12, 2, 5, ColWoodDark)
	fb.FillRect(x0, y0, 18, 4, ColInk)
	fb.FillRect(x0+1, y0+1, 16, 2, ColWoodHi)
	fb.FillRect(x0+1, y0+4, 16, 9, ColInk)
	fb.FillRect(x0+2, y0+5, 14, 7, ColWoodMid)
	// Pinned parchment flyers
	fb.FillRect(x0+3, y0+6, 3, 4, ColCream)
	fb.FillRect(x0+8, y0+6, 3, 3, ColGoldBright)
	fb.FillRect(x0+12, y0+7, 3, 4, ColCream)
}

// DrawGate renders a stone medieval gatehouse (24x24 px) with arched passage & glowing torches.
func DrawGate(fb *Framebuffer, anchorX, anchorY int, isNight bool) {
	x0 := anchorX - 6
	y0 := anchorY - 12
	fb.FillRect(x0+2, y0+23, 22, 3, ColShadow)

	// Left & right fortified stone towers
	fb.FillRect(x0, y0, 7, 23, ColInk)
	fb.FillRect(x0+1, y0+1, 5, 21, ColStoneMid)
	fb.FillRect(x0+1, y0+1, 5, 3, ColStoneLight)

	fb.FillRect(x0+17, y0, 7, 23, ColInk)
	fb.FillRect(x0+18, y0+1, 5, 21, ColStoneMid)
	fb.FillRect(x0+18, y0+1, 5, 3, ColStoneLight)

	// Archway lintel & dark passage
	fb.FillRect(x0+6, y0+4, 12, 6, ColInk)
	fb.FillRect(x0+7, y0+5, 10, 4, ColStoneLight)
	fb.FillRect(x0+7, y0+10, 10, 13, ColInk)
	fb.FillRect(x0+8, y0+11, 8, 12, ColWoodDark)

	// Wall torches
	if isNight {
		fb.SetEmissivePixel(x0+3, y0+13, ColGoldBright)
		fb.SetEmissivePixel(x0+4, y0+13, ColCream)
		fb.SetEmissivePixel(x0+20, y0+13, ColGoldBright)
		fb.SetEmissivePixel(x0+21, y0+13, ColCream)
		fb.AddLight(float64(x0+12), float64(y0+14), 40.0, 0.9)
	} else {
		fb.SetPixel(x0+3, y0+13, ColGoldDark)
		fb.SetPixel(x0+20, y0+13, ColGoldDark)
	}
}

// RenderTavernInterior renders a warm 16-bit pixel interior scene (44x30 px -> 44x15 terminal cells)
// inspired by the reference top-left medieval tavern kitchen/hall: checkered wood floor,
// patterned rug, round oak table, stone hearth with animated fire, shelves, and ale barrels.
func RenderTavernInterior(animFrame int) string {
	fb := NewFramebuffer(44, 30)

	// Outer timber room border
	fb.FillRect(0, 0, 44, 30, ColInk)
	// Warm checkered wooden floor
	for y := 10; y < 29; y++ {
		for x := 1; x < 43; x++ {
			if ((x/4)+(y/4))%2 == 0 {
				fb.SetPixel(x, y, ColWoodLight)
			} else {
				fb.SetPixel(x, y, ColWoodMid)
			}
		}
	}

	// Back plaster/wood wall (rows 1..9)
	fb.FillRect(1, 1, 42, 9, ColWoodMid)
	fb.FillRect(1, 1, 42, 2, ColWoodDark)
	fb.FillRect(1, 9, 42, 1, ColInk)

	// Stone Hearth / Fireplace on left wall (with animated flame)
	fb.FillRect(3, 2, 9, 8, ColInk)
	fb.FillRect(4, 3, 7, 6, ColStoneMid)
	fb.FillRect(4, 3, 7, 2, ColStoneLight)
	fb.FillRect(5, 6, 5, 3, ColInk)
	flameY := 7 - (animFrame % 2)
	fb.FillRect(6, flameY, 3, 2, ColCrimson)
	fb.SetPixel(7, flameY, ColGoldBright)

	// Hanging Kitchen Shelves & Plates
	fb.FillRect(14, 3, 16, 2, ColWoodDark)
	for sx := 15; sx < 29; sx += 3 {
		fb.FillRect(sx, 2, 2, 2, ColCream)
	}
	fb.FillRect(14, 7, 16, 3, ColWoodDark)
	fb.FillRect(15, 8, 14, 2, ColWoodHi)

	// Warm Window on right back wall
	drawArchedWindow12(fb, 34, 2, true)

	// Patterned Blue & Gold Tavern Rug (center floor)
	fb.FillRect(12, 14, 20, 12, ColWaterDark)
	fb.FillRect(13, 15, 18, 10, ColWaterMid)
	fb.FillRect(14, 16, 16, 8, ColGoldBright)
	fb.FillRect(15, 17, 14, 6, ColWaterMid)

	// Round Oak Table & Wooden Chairs + Steaming Stew & Ale Mug
	fb.DrawContactShadow(22, 21, 6, 4)
	fb.DrawEllipse(22, 19, 6, 4, ColInk)
	fb.DrawEllipse(22, 19, 5, 3, ColWoodHi)
	fb.FillRect(20, 18, 2, 2, ColCrimson)    // stew bowl
	fb.FillRect(24, 18, 2, 2, ColGoldBright) // honey ale mug
	// Left & Right chairs
	fb.FillRect(13, 18, 3, 4, ColWoodDark)
	fb.FillRect(28, 18, 3, 4, ColWoodDark)

	// Corner Ale Barrels & Potted Plant
	DrawBarrel(fb, 1, 16)
	DrawFlowerBox(fb, 32, 17)

	return RenderRGBA(fb.Img, nil, 0)
}
