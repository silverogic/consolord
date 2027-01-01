package ui

import "image"

// DrawTavern renders a 2/3-scale 16-bit gable-roof medieval tavern (32x30 px) with arched
// shingles, upper timber wall, glowing night windows, scalloped awning, stone steps & chimney smoke.
func DrawTavern(fb *Framebuffer, anchorX, anchorY int, cityID string, isNight bool, animFrame int) {
	roof := CityRoofRamp(cityID)
	x0 := anchorX - 12
	y0 := anchorY - 21

	// Contact shadow
	fb.FillRect(x0+3, y0+29, 31, 3, ColShadow)
	fb.FillRect(x0+31, y0+12, 3, 17, ColShadow)

	// Chimney + animated smoke
	fb.FillRect(x0+24, y0-2, 4, 7, ColInk)
	fb.FillRect(x0+25, y0-1, 2, 5, ColStoneMid)
	sOff := animFrame % 2
	fb.SetPixel(x0+25+sOff, y0-4, ColSmoke)
	fb.SetPixel(x0+26+sOff, y0-5, ColSmoke)
	fb.SetPixel(x0+27-sOff, y0-7, ColSmoke)

	// Triangular gable roof (rows 0..13) with scalloped shingle rhythm
	for ry := 0; ry <= 13; ry++ {
		inset := max(0, (8-ry)/2)
		lx := x0 + inset
		rx := x0 + 31 - inset
		for rxPos := lx; rxPos <= rx; rxPos++ {
			if rxPos == lx || rxPos == rx || ry == 0 || ry == 13 {
				fb.SetPixel(rxPos, y0+ry, ColInk)
				continue
			}
			course := ry % 3
			shingle := (rxPos + (ry/3)*2) % 3
			c := roof.Mid
			if rxPos < x0+16 {
				if course == 1 && shingle == 1 {
					c = roof.Light
				} else if course == 0 || shingle == 0 {
					c = roof.Dark
				}
			} else if course == 0 || shingle == 0 {
				c = roof.Dark
			}
			fb.SetPixel(rxPos, y0+ry, c)
		}
	}
	fb.FillRect(x0+15, y0+1, 2, 12, ColWoodHi)

	// Upper floor (rows 14..20): crimson plaster + timber beams
	fb.FillRect(x0+1, y0+14, 30, 15, ColInk)
	fb.FillRect(x0+2, y0+14, 28, 7, ColCrimson)
	fb.FillRect(x0+2, y0+14, 28, 1, ColCrimsonDrk)
	fb.FillRect(x0+24, y0+14, 6, 7, ColCrimsonDrk)
	for _, bx := range []int{2, 10, 21, 29} {
		fb.FillRect(x0+bx, y0+14, 1, 7, ColWoodDark)
	}
	fb.FillRect(x0+2, y0+20, 28, 1, ColWoodHi)

	// Lower floor (rows 21..28): stone masonry
	fb.FillRect(x0+2, y0+21, 28, 7, ColStoneMid)
	fb.FillRect(x0+24, y0+21, 6, 7, ColStoneDark)

	// Arched windows (warmly lit at night)
	drawArchedWindow8(fb, x0+4, y0+15, isNight)
	drawArchedWindow8(fb, x0+14, y0+15, isNight)
	drawArchedWindow8(fb, x0+24, y0+15, isNight)
	drawArchedWindow8(fb, x0+4, y0+22, isNight)
	drawArchedWindow8(fb, x0+24, y0+22, isNight)
	if isNight {
		fb.AddLight(float64(x0+16), float64(y0+23), 32.0, 0.85)
	}

	// Scalloped striped awning
	for ax := 0; ax < 12; ax++ {
		c := ColCrimson
		if (ax/2)%2 == 1 {
			c = ColCream
		}
		h := 2
		if ax%2 == 1 {
			h = 3
		}
		fb.FillRect(x0+10+ax, y0+20, 1, h, c)
	}

	// Wooden front door + stone steps + golden ale sign
	fb.FillRect(x0+13, y0+23, 6, 6, ColInk)
	fb.FillRect(x0+14, y0+23, 4, 5, ColWoodMid)
	fb.SetPixel(x0+17, y0+25, ColGoldBright)
	fb.FillRect(x0+12, y0+28, 8, 2, ColStoneLight)
	fb.FillRect(x0+19, y0+23, 2, 2, ColGoldBright)
}

func drawArchedWindow8(fb *Framebuffer, x, y int, isNight bool) {
	fb.FillRect(x, y, 4, 4, ColInk)
	fb.FillRect(x+1, y, 2, 1, ColStoneLight)
	glass := ColWaterDark
	if isNight {
		glass = ColGoldBright
	}
	for dy := 1; dy <= 3; dy++ {
		for dx := 1; dx <= 2; dx++ {
			if isNight {
				fb.SetEmissivePixel(x+dx, y+dy, glass)
			} else {
				fb.SetPixel(x+dx, y+dy, glass)
			}
		}
	}
	fb.FillRect(x, y+4, 4, 1, ColWoodHi)
}

// DrawCottage renders 3 deterministic medieval house variants (24x22 px) based on tileHash
// so towns never feel copy-pasted while keeping a unified 16-bit palette and silhouette.
func DrawCottage(fb *Framebuffer, anchorX, anchorY, tx, ty int, cityID string, isNight bool) {
	variant := tileHash(tx, ty) % 3
	roof := CityRoofRamp(cityID)
	if variant == 1 {
		// Golden thatched roof rural cottage
		roof = RoofRamp{Dark: ColWoodDark, Mid: ColGoldDark, Light: ColGoldBright}
	}
	x0 := anchorX - 8
	y0 := anchorY - 14
	if variant == 2 {
		// Taller 2-story stone townhouse
		y0 = anchorY - 17
	}

	wallH := 11
	if variant == 2 {
		wallH = 14
	}
	fb.FillRect(x0+2, y0+10+wallH, 22, 2, ColShadow)
	fb.FillRect(x0+23, y0+9, 2, wallH+2, ColShadow)

	for ry := 0; ry <= 9; ry++ {
		inset := max(0, (5-ry)/2)
		if variant == 1 {
			inset = max(0, (7-ry)/2) // steeper thatch gable
		}
		lx := x0 + inset
		rx := x0 + 23 - inset
		for rxPos := lx; rxPos <= rx; rxPos++ {
			if rxPos == lx || rxPos == rx || ry == 0 || ry == 9 {
				fb.SetPixel(rxPos, y0+ry, ColInk)
				continue
			}
			c := roof.Mid
			if rxPos < x0+12 && (ry+rxPos)%3 == 0 {
				c = roof.Light
			} else if ry%3 == 0 || rxPos > x0+16 {
				c = roof.Dark
			}
			fb.SetPixel(rxPos, y0+ry, c)
		}
	}

	fb.FillRect(x0+1, y0+10, 22, wallH, ColInk)
	if variant == 2 {
		// Stone 2-story townhouse facade
		fb.FillRect(x0+2, y0+10, 20, wallH-1, ColStoneMid)
		fb.FillRect(x0+2, y0+10, 20, 2, ColStoneLight)
		fb.FillRect(x0+17, y0+10, 5, wallH-1, ColStoneDark)
		fb.FillRect(x0+2, y0+16, 20, 1, ColInk) // timber floor divider
		drawArchedWindow8(fb, x0+4, y0+11, isNight)
		drawArchedWindow8(fb, x0+16, y0+11, isNight)
		drawArchedWindow8(fb, x0+4, y0+18, isNight)
		drawArchedWindow8(fb, x0+16, y0+18, isNight)
	} else {
		fb.FillRect(x0+2, y0+10, 20, 6, ColPlaster)
		fb.FillRect(x0+2, y0+16, 20, 4, ColStoneMid)
		fb.FillRect(x0+17, y0+10, 5, 10, ColPlasterShd)
		if variant == 1 {
			// Half-timbered vertical & horizontal wood beams
			fb.FillRect(x0+8, y0+10, 1, 6, ColWoodDark)
			fb.FillRect(x0+15, y0+10, 1, 6, ColWoodDark)
			fb.FillRect(x0+2, y0+15, 20, 1, ColWoodDark)
		}
		drawArchedWindow8(fb, x0+3, y0+12, isNight)
		drawArchedWindow8(fb, x0+17, y0+12, isNight)
	}

	if isNight {
		fb.AddLight(float64(x0+12), float64(y0+16), 22.0, 0.72)
	}

	doorY := y0 + 10 + wallH - 6
	fb.FillRect(x0+10, doorY, 4, 6, ColInk)
	fb.FillRect(x0+11, doorY+1, 2, 4, ColWoodMid)
}

// DrawSmithy renders a medieval stone blacksmith forge with animated hearth glow, chimney smoke, and anvil.
func DrawSmithy(fb *Framebuffer, anchorX, anchorY int, isNight bool, animFrame int) {
	x0 := anchorX - 10
	y0 := anchorY - 16
	fb.FillRect(x0+2, y0+23, 26, 2, ColShadow)

	// Tall stone forge chimney on left with animated smoke
	fb.FillRect(x0+2, y0-4, 6, 12, ColInk)
	fb.FillRect(x0+3, y0-3, 4, 10, ColStoneMid)
	fb.FillRect(x0+3, y0-3, 2, 10, ColStoneLight)
	sy := y0 - 6 - (animFrame % 2)
	fb.SetPixel(x0+4, sy, ColSmoke)
	fb.SetPixel(x0+5, sy-1, ColSmoke)
	fb.SetPixel(x0+6, sy-2, ColStoneLight)

	// Sloped dark-slate workshop roof
	slate := CityRoofRamp("eisenberg")
	for ry := 0; ry <= 8; ry++ {
		lx := x0 + max(0, (4-ry)/2)
		rx := x0 + 27 - max(0, (4-ry)/2)
		for x := lx; x <= rx; x++ {
			if x == lx || x == rx || ry == 0 || ry == 8 {
				fb.SetPixel(x, y0+ry, ColInk)
			} else if ry%3 == 0 {
				fb.SetPixel(x, y0+ry, slate.Dark)
			} else if x < x0+14 {
				fb.SetPixel(x, y0+ry, slate.Light)
			} else {
				fb.SetPixel(x, y0+ry, slate.Mid)
			}
		}
	}

	// Stone forge walls
	fb.FillRect(x0+1, y0+9, 26, 14, ColInk)
	fb.FillRect(x0+2, y0+9, 24, 13, ColStoneMid)
	fb.FillRect(x0+21, y0+9, 5, 13, ColStoneDark)
	fb.FillRect(x0+2, y0+9, 24, 1, ColWoodDark)

	// Glowing open furnace arch on left
	fb.FillRect(x0+4, y0+14, 8, 8, ColInk)
	fb.FillRect(x0+5, y0+15, 6, 7, ColCrimson)
	if animFrame%2 == 0 {
		fb.SetEmissivePixel(x0+7, y0+17, ColGoldBright)
		fb.SetEmissivePixel(x0+8, y0+18, ColCream)
		fb.SetEmissivePixel(x0+6, y0+19, ColGoldBright)
	} else {
		fb.SetEmissivePixel(x0+8, y0+17, ColGoldBright)
		fb.SetEmissivePixel(x0+7, y0+18, ColCream)
		fb.SetEmissivePixel(x0+9, y0+19, ColGoldBright)
	}
	lightR := 26.0
	if isNight {
		lightR = 40.0
	}
	fb.AddLight(float64(x0+8), float64(y0+18), lightR, 1.0)

	// Iron anvil & wooden tool bench on right
	fb.FillRect(x0+15, y0+17, 6, 5, ColInk)
	fb.FillRect(x0+16, y0+18, 4, 3, ColWoodMid)
	fb.FillRect(x0+15, y0+15, 6, 2, slate.Light)
	fb.FillRect(x0+17, y0+17, 2, 2, slate.Dark)
	// Hung iron sword emblem above bench
	fb.FillRect(x0+17, y0+11, 2, 3, ColCream)
	fb.FillRect(x0+16, y0+12, 4, 1, ColGoldDark)
}

// DrawChapel renders a tall medieval stone chapel with pointed spire, cross finial, and stained glass.
func DrawChapel(fb *Framebuffer, anchorX, anchorY int, cityID string, isNight bool) {
	x0 := anchorX - 10
	y0 := anchorY - 22
	fb.FillRect(x0+2, y0+29, 26, 2, ColShadow)

	// Pointed stone bell spire + golden cross
	spire := CityRoofRamp("eisenberg")
	fb.FillRect(x0+13, y0-5, 2, 5, ColGoldBright)
	fb.FillRect(x0+11, y0-3, 6, 1, ColGoldBright)
	for ry := 0; ry <= 12; ry++ {
		half := 1 + ry/2
		lx := x0 + 14 - half
		rx := x0 + 14 + half
		for x := lx; x <= rx; x++ {
			if x == lx || x == rx || ry == 12 {
				fb.SetPixel(x, y0+ry, ColInk)
			} else if x < x0+14 {
				fb.SetPixel(x, y0+ry, spire.Light)
			} else {
				fb.SetPixel(x, y0+ry, spire.Mid)
			}
		}
	}

	// Main stone nave facade
	fb.FillRect(x0+2, y0+13, 24, 16, ColInk)
	fb.FillRect(x0+3, y0+14, 22, 14, ColStoneLight)
	fb.FillRect(x0+19, y0+14, 6, 14, ColStoneMid)
	// Decorative cornice trim
	fb.FillRect(x0+2, y0+14, 24, 1, ColPlaster)

	// Stained glass rose window
	fb.DrawEllipse(x0+14, y0+18, 3, 3, ColInk)
	if isNight {
		fb.SetEmissivePixel(x0+14, y0+18, ColGoldBright)
		fb.SetEmissivePixel(x0+13, y0+18, ColArcane)
		fb.SetEmissivePixel(x0+15, y0+18, ColArcane)
		fb.SetEmissivePixel(x0+14, y0+17, ColRose)
		fb.SetEmissivePixel(x0+14, y0+19, ColWaterLight)
		fb.AddLight(float64(x0+14), float64(y0+20), 34.0, 0.9)
	} else {
		fb.SetPixel(x0+14, y0+18, ColGoldDark)
		fb.SetPixel(x0+13, y0+18, ColArcane)
		fb.SetPixel(x0+15, y0+18, ColArcane)
		fb.SetPixel(x0+14, y0+17, ColCrimson)
		fb.SetPixel(x0+14, y0+19, ColWaterMid)
	}

	// Side lancet windows
	drawArchedWindow8(fb, x0+5, y0+20, isNight)
	drawArchedWindow8(fb, x0+20, y0+20, isNight)

	// Arched double oak portal
	fb.FillRect(x0+11, y0+22, 6, 7, ColInk)
	fb.FillRect(x0+12, y0+23, 4, 5, ColWoodMid)
	fb.FillRect(x0+14, y0+23, 1, 5, ColWoodDark)
}

// DrawDockWarehouse renders a coastal harbor warehouse with wooden crane arm and moored cargo skiff.
func DrawDockWarehouse(fb *Framebuffer, anchorX, anchorY int, animFrame int) {
	x0 := anchorX - 10
	y0 := anchorY - 14
	fb.FillRect(x0+1, y0+21, 26, 2, ColShadow)

	// Blue-slate coastal warehouse roof
	dockRoof := CityRoofRamp("bruges")
	for ry := 0; ry <= 7; ry++ {
		lx := x0 + max(0, (4-ry)/2)
		rx := x0 + 21 - max(0, (4-ry)/2)
		for x := lx; x <= rx; x++ {
			if x == lx || x == rx || ry == 0 || ry == 7 {
				fb.SetPixel(x, y0+ry, ColInk)
			} else if ry%2 == 0 {
				fb.SetPixel(x, y0+ry, dockRoof.Dark)
			} else if x < x0+11 {
				fb.SetPixel(x, y0+ry, dockRoof.Light)
			} else {
				fb.SetPixel(x, y0+ry, dockRoof.Mid)
			}
		}
	}

	// Timber plank warehouse body
	fb.FillRect(x0+1, y0+8, 20, 13, ColInk)
	fb.FillRect(x0+2, y0+8, 18, 12, ColWoodMid)
	fb.FillRect(x0+16, y0+8, 4, 12, ColWoodDark)
	for py := y0 + 10; py < y0+20; py += 2 {
		fb.FillRect(x0+2, py, 18, 1, ColWoodDark)
	}
	// Wide cargo bay double doors
	fb.FillRect(x0+6, y0+12, 9, 8, ColInk)
	fb.FillRect(x0+7, y0+13, 7, 7, ColWoodLight)
	fb.FillRect(x0+10, y0+13, 1, 7, ColInk)

	// Harbor cargo crane boom on right side with gently swaying crate
	fb.FillRect(x0+22, y0+4, 2, 17, ColWoodDark)
	fb.FillRect(x0+22, y0+4, 6, 2, ColWoodHi)
	bob := animFrame % 2
	fb.FillRect(x0+26, y0+6, 1, 5+bob, ColCream)
	fb.FillRect(x0+24, y0+11+bob, 5, 5, ColInk)
	fb.FillRect(x0+25, y0+12+bob, 3, 3, ColWoodHi)
}

// DrawWatchtower renders a tall crenellated medieval stone tower with animated city heraldic banner.
func DrawWatchtower(fb *Framebuffer, anchorX, anchorY int, cityID string, isNight bool, animFrame int) {
	x0 := anchorX - 6
	y0 := anchorY - 22
	fb.FillRect(x0+1, y0+29, 19, 2, ColShadow)

	// Tower stone shaft
	fb.FillRect(x0+2, y0+6, 16, 23, ColInk)
	fb.FillRect(x0+3, y0+7, 14, 21, ColStoneMid)
	fb.FillRect(x0+3, y0+7, 4, 21, ColStoneLight)
	fb.FillRect(x0+13, y0+7, 4, 21, ColStoneDark)

	// Battlement crenellations (top merlons)
	fb.FillRect(x0+1, y0+3, 18, 4, ColInk)
	fb.FillRect(x0+2, y0+4, 16, 2, ColStoneLight)
	for mx := x0 + 1; mx <= x0+16; mx += 5 {
		fb.FillRect(mx, y0+1, 3, 3, ColInk)
		fb.FillRect(mx+1, y0+2, 1, 2, ColStoneLight)
	}

	// Arrow-slit embrasures
	fb.FillRect(x0+9, y0+10, 2, 4, ColInk)
	fb.FillRect(x0+9, y0+17, 2, 4, ColInk)

	// Flapping heraldic pennant flag on top
	flagCol := CityRoofRamp(cityID).Light
	fb.FillRect(x0+9, y0-6, 1, 8, ColWoodHi)
	wave := animFrame % 2
	fb.FillRect(x0+10, y0-6, 5, 3, flagCol)
	fb.FillRect(x0+15, y0-6+wave, 3, 2, flagCol)

	// Torch sconce at base
	if isNight {
		fb.SetEmissivePixel(x0+5, y0+23, ColGoldBright)
		fb.SetEmissivePixel(x0+14, y0+23, ColGoldBright)
		fb.AddLight(float64(x0+10), float64(y0+23), 30.0, 0.9)
	} else {
		fb.SetPixel(x0+5, y0+23, ColGoldDark)
		fb.SetPixel(x0+14, y0+23, ColGoldDark)
	}
}

// DrawMarket renders a 2/3-scale scalloped striped market stall (24x20 px) with city-themed wares.
func DrawMarket(fb *Framebuffer, anchorX, anchorY int, cityID string) {
	roof := CityRoofRamp(cityID)
	x0 := anchorX - 8
	y0 := anchorY - 12

	fb.FillRect(x0+2, y0+19, 22, 2, ColShadow)

	for ry := 0; ry < 8; ry++ {
		for rx := 0; rx < 24; rx++ {
			if rx == 0 || rx == 23 || ry == 0 {
				fb.SetPixel(x0+rx, y0+ry, ColInk)
				continue
			}
			if ry == 7 && rx%3 == 0 {
				continue
			}
			if (rx/3)%2 == 0 {
				if ry < 3 {
					fb.SetPixel(x0+rx, y0+ry, roof.Light)
				} else {
					fb.SetPixel(x0+rx, y0+ry, roof.Mid)
				}
			} else {
				fb.SetPixel(x0+rx, y0+ry, ColCream)
			}
		}
	}

	fb.FillRect(x0+2, y0+8, 2, 11, ColWoodDark)
	fb.FillRect(x0+20, y0+8, 2, 11, ColWoodDark)
	fb.FillRect(x0+2, y0+13, 20, 6, ColInk)
	fb.FillRect(x0+3, y0+14, 18, 4, ColWoodMid)
	fb.FillRect(x0+3, y0+14, 18, 1, ColWoodHi)

	// City-specific displayed wares
	switch cityID {
	case "eisenberg":
		fb.FillRect(x0+5, y0+11, 3, 3, ColCaveLight)
		fb.FillRect(x0+10, y0+11, 4, 3, ColStoneLight)
		fb.FillRect(x0+16, y0+11, 3, 3, ColGoldBright)
	case "bruges":
		fb.FillRect(x0+5, y0+11, 3, 3, ColWaterLight)
		fb.FillRect(x0+10, y0+11, 4, 3, ColCream)
		fb.FillRect(x0+16, y0+11, 3, 3, ColRose)
	case "winchester":
		fb.FillRect(x0+5, y0+11, 3, 3, ColArcane)
		fb.FillRect(x0+10, y0+11, 4, 3, ColCrimson)
		fb.FillRect(x0+16, y0+11, 3, 3, ColGoldBright)
	default:
		fb.FillRect(x0+5, y0+11, 3, 3, ColCream)
		fb.FillRect(x0+10, y0+11, 4, 3, ColGrassSun)
		fb.FillRect(x0+16, y0+11, 3, 3, ColGoldBright)
	}
}

// DrawQuestBoard renders a 12x12 roofed medieval notice board.
func DrawQuestBoard(fb *Framebuffer, anchorX, anchorY int) {
	x0 := anchorX - 2
	y0 := anchorY - 5
	fb.DrawContactShadow(x0+6, y0+12, 5, 1)
	fb.FillRect(x0+2, y0+8, 2, 4, ColWoodDark)
	fb.FillRect(x0+8, y0+8, 2, 4, ColWoodDark)
	fb.FillRect(x0, y0, 12, 3, ColInk)
	fb.FillRect(x0+1, y0+1, 10, 1, ColWoodHi)
	fb.FillRect(x0+1, y0+3, 10, 6, ColInk)
	fb.FillRect(x0+2, y0+4, 8, 4, ColWoodMid)
	fb.FillRect(x0+3, y0+5, 2, 2, ColCream)
	fb.FillRect(x0+6, y0+5, 2, 2, ColGoldBright)
}

// DrawGate renders a 16x16 stone medieval gatehouse with night torches.
func DrawGate(fb *Framebuffer, anchorX, anchorY int, isNight bool) {
	x0 := anchorX - 4
	y0 := anchorY - 8
	fb.FillRect(x0+1, y0+15, 15, 2, ColShadow)

	fb.FillRect(x0, y0, 5, 15, ColInk)
	fb.FillRect(x0+1, y0+1, 3, 13, ColStoneMid)
	fb.FillRect(x0+1, y0+1, 3, 2, ColStoneLight)

	fb.FillRect(x0+11, y0, 5, 15, ColInk)
	fb.FillRect(x0+12, y0+1, 3, 13, ColStoneMid)
	fb.FillRect(x0+12, y0+1, 3, 2, ColStoneLight)

	fb.FillRect(x0+4, y0+3, 8, 4, ColInk)
	fb.FillRect(x0+5, y0+4, 6, 2, ColStoneLight)
	fb.FillRect(x0+5, y0+7, 6, 8, ColInk)
	fb.FillRect(x0+6, y0+8, 4, 7, ColWoodDark)

	if isNight {
		fb.SetEmissivePixel(x0+2, y0+9, ColGoldBright)
		fb.SetEmissivePixel(x0+13, y0+9, ColGoldBright)
		fb.AddLight(float64(x0+8), float64(y0+9), 28.0, 0.9)
	} else {
		fb.SetPixel(x0+2, y0+9, ColGoldDark)
		fb.SetPixel(x0+13, y0+9, ColGoldDark)
	}
}

// RenderTavernInteriorRGBA renders the 16-bit tavern interior onto an RGBA image (44x30 px).
func RenderTavernInteriorRGBA(animFrame int) *image.RGBA {
	fb := NewFramebuffer(44, 30)

	fb.FillRect(0, 0, 44, 30, ColInk)
	for y := 10; y < 29; y++ {
		for x := 1; x < 43; x++ {
			if ((x/4)+(y/4))%2 == 0 {
				fb.SetPixel(x, y, ColWoodLight)
			} else {
				fb.SetPixel(x, y, ColWoodMid)
			}
		}
	}

	fb.FillRect(1, 1, 42, 9, ColWoodMid)
	fb.FillRect(1, 1, 42, 2, ColWoodDark)
	fb.FillRect(1, 9, 42, 1, ColInk)

	// Stone Hearth with animated flame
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

	// Warm Window
	drawArchedWindow8(fb, 35, 3, true)

	// Patterned Rug
	fb.FillRect(12, 14, 20, 12, ColWaterDark)
	fb.FillRect(13, 15, 18, 10, ColWaterMid)
	fb.FillRect(14, 16, 16, 8, ColGoldBright)
	fb.FillRect(15, 17, 14, 6, ColWaterMid)

	// Round Oak Table & Chairs + Stew & Ale
	fb.DrawContactShadow(22, 21, 6, 4)
	fb.DrawEllipse(22, 19, 6, 4, ColInk)
	fb.DrawEllipse(22, 19, 5, 3, ColWoodHi)
	fb.FillRect(20, 18, 2, 2, ColCrimson)
	fb.FillRect(24, 18, 2, 2, ColGoldBright)
	fb.FillRect(13, 18, 3, 4, ColWoodDark)
	fb.FillRect(28, 18, 3, 4, ColWoodDark)

	DrawBarrel(fb, 2, 18)
	DrawFlowerBox(fb, 34, 19)

	return fb.Img
}
