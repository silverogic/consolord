package ui

// DrawTavern renders a 3/4 top-down medieval tavern (32x26 px) inspired by the uploaded
// timber-and-stone bakery reference: pitched shingle roof, half-timber walls, arched windows
// that glow warmly at night, striped awning, wooden door, ale sign, and chimney smoke.
func DrawTavern(fb *Framebuffer, anchorX, anchorY int, cityID string, isNight bool, animFrame int) {
	roof := CityRoofRamp(cityID)
	// Anchor is the entrance tile (T); center the 32x26 building above it
	x0 := anchorX - 12
	y0 := anchorY - 18

	// Contact shadow (bottom-right, matching top-left 45° light)
	fb.FillRect(x0+2, y0+25, 32, 3, ColShadow)
	fb.FillRect(x0+32, y0+12, 3, 14, ColShadow)

	// Chimney + animated smoke on right roof
	fb.FillRect(x0+24, y0-2, 4, 6, ColInk)
	fb.FillRect(x0+25, y0-1, 2, 4, ColStoneMid)
	smokeOff := animFrame % 2
	fb.SetPixel(x0+25+smokeOff, y0-4, ColSmoke)
	fb.SetPixel(x0+26+smokeOff, y0-5, ColSmoke)
	fb.SetPixel(x0+27-smokeOff, y0-7, ColSmoke)

	// Pitched Shingle Roof (rows 0..12)
	for ry := 0; ry <= 12; ry++ {
		inset := max(0, (6-ry)/2)
		lx := x0 + inset
		rx := x0 + 31 - inset
		for rxPos := lx; rxPos <= rx; rxPos++ {
			if rxPos == lx || rxPos == rx || ry == 0 || ry == 12 {
				fb.SetPixel(rxPos, y0+ry, ColInk)
				continue
			}
			// Top-left lit shingles, right side shaded, horizontal tile courses
			c := roof.Mid
			if rxPos < x0+15 && (ry+rxPos)%3 == 0 {
				c = roof.Light
			} else if rxPos > x0+20 || ry%3 == 0 {
				c = roof.Dark
			}
			fb.SetPixel(rxPos, y0+ry, c)
		}
	}
	// Roof ridge beam
	fb.FillRect(x0+15, y0+1, 2, 11, roof.Light)

	// Main Wall (rows 13..24): upper plaster/timber + lower stone foundation
	fb.FillRect(x0+1, y0+13, 30, 12, ColInk)
	fb.FillRect(x0+2, y0+13, 28, 7, ColPlaster)
	fb.FillRect(x0+2, y0+20, 28, 4, ColStoneMid)
	// Eave shadow under roof + right-side building shadow
	fb.FillRect(x0+2, y0+13, 28, 1, ColPlasterShd)
	fb.FillRect(x0+24, y0+13, 6, 7, ColPlasterShd)
	fb.FillRect(x0+24, y0+20, 6, 4, ColStoneDark)

	// Timber beams
	fb.FillRect(x0+2, y0+13, 1, 11, ColWoodDark)
	fb.FillRect(x0+29, y0+13, 1, 11, ColWoodDark)
	fb.FillRect(x0+2, y0+19, 28, 1, ColWoodMid)

	// Two arched windows (warm glowing light at night)
	drawArchedWindow(fb, x0+5, y0+14, isNight)
	drawArchedWindow(fb, x0+22, y0+14, isNight)

	// Striped Awning over entrance
	for ax := 0; ax < 10; ax++ {
		c := ColCrimson
		if (ax/2)%2 == 1 {
			c = ColCream
		}
		fb.SetPixel(x0+11+ax, y0+18, c)
		fb.SetPixel(x0+11+ax, y0+19, c)
	}

	// Wooden Front Door (8x6 px) + Stone step
	fb.FillRect(x0+13, y0+20, 6, 5, ColInk)
	fb.FillRect(x0+14, y0+20, 4, 4, ColWoodMid)
	fb.SetPixel(x0+14, y0+21, ColWoodLight)
	fb.SetPixel(x0+17, y0+22, ColGoldBright) // brass handle
	fb.FillRect(x0+13, y0+25, 6, 1, ColStoneLight)

	// Hanging golden ale mug sign
	fb.SetPixel(x0+15, y0+15, ColGoldBright)
	fb.SetPixel(x0+16, y0+15, ColGoldBright)
	fb.SetPixel(x0+15, y0+16, ColGoldDark)
	fb.SetPixel(x0+16, y0+16, ColGoldDark)
}

func drawArchedWindow(fb *Framebuffer, x, y int, isNight bool) {
	// Stone arch frame
	fb.FillRect(x, y, 5, 4, ColStoneDark)
	fb.SetPixel(x+1, y, ColStoneLight)
	fb.SetPixel(x+2, y, ColStoneLight)
	fb.SetPixel(x+3, y, ColStoneLight)
	glass := ColWaterDark
	if isNight {
		glass = ColGoldBright
	}
	for dy := 1; dy <= 3; dy++ {
		for dx := 1; dx <= 3; dx++ {
			if isNight {
				fb.SetEmissivePixel(x+dx, y+dy, glass)
			} else {
				fb.SetPixel(x+dx, y+dy, glass)
			}
		}
	}
	// Window muntin cross
	fb.SetPixel(x+2, y+2, ColWoodDark)
	fb.FillRect(x, y+4, 5, 1, ColWoodMid)
}

// DrawMarket renders a 3/4 top-down striped market stall (24x20 px) with crates of goods.
func DrawMarket(fb *Framebuffer, anchorX, anchorY int, cityID string) {
	roof := CityRoofRamp(cityID)
	x0 := anchorX - 8
	y0 := anchorY - 12

	// Contact shadow
	fb.FillRect(x0+2, y0+19, 24, 2, ColShadow)

	// Striped canopy roof
	for ry := 0; ry < 8; ry++ {
		for rx := 0; rx < 24; rx++ {
			if rx == 0 || rx == 23 || ry == 0 || ry == 7 {
				fb.SetPixel(x0+rx, y0+ry, ColInk)
				continue
			}
			if (rx/3)%2 == 0 {
				if ry < 3 {
					fb.SetPixel(x0+rx, y0+ry, roof.Light)
				} else {
					fb.SetPixel(x0+rx, y0+ry, roof.Mid)
				}
			} else {
				if ry < 5 {
					fb.SetPixel(x0+rx, y0+ry, ColCream)
				} else {
					fb.SetPixel(x0+rx, y0+ry, ColPlasterShd)
				}
			}
		}
	}

	// Wooden support posts & counter
	fb.FillRect(x0+2, y0+8, 2, 11, ColWoodDark)
	fb.FillRect(x0+20, y0+8, 2, 11, ColWoodDark)
	fb.FillRect(x0+2, y0+14, 20, 5, ColInk)
	fb.FillRect(x0+3, y0+15, 18, 3, ColWoodMid)
	fb.FillRect(x0+3, y0+14, 18, 1, ColWoodLight)

	// Goods on counter (grain sack, spice jar, gold coins)
	fb.FillRect(x0+5, y0+11, 4, 3, ColCream)
	fb.FillRect(x0+10, y0+11, 4, 3, ColCrimson)
	fb.FillRect(x0+15, y0+12, 3, 2, ColGoldBright)
}

// DrawQuestBoard renders a roofed medieval wooden bounty board (12x14 px).
func DrawQuestBoard(fb *Framebuffer, anchorX, anchorY int) {
	x0 := anchorX - 2
	y0 := anchorY - 6
	fb.DrawContactShadow(x0+6, y0+13, 5, 1)
	// Posts
	fb.FillRect(x0+2, y0+9, 2, 4, ColWoodDark)
	fb.FillRect(x0+8, y0+9, 2, 4, ColWoodDark)
	// Little shingle cap
	fb.FillRect(x0, y0, 12, 3, ColInk)
	fb.FillRect(x0+1, y0+1, 10, 1, ColWoodLight)
	// Board & pinned parchment notices
	fb.FillRect(x0+1, y0+3, 10, 7, ColInk)
	fb.FillRect(x0+2, y0+4, 8, 5, ColWoodMid)
	fb.FillRect(x0+3, y0+5, 2, 3, ColCream)
	fb.FillRect(x0+6, y0+5, 2, 2, ColGoldBright)
}

// DrawGate renders a stone medieval town gatehouse (16x18 px) with night torches.
func DrawGate(fb *Framebuffer, anchorX, anchorY int, isNight bool) {
	x0 := anchorX - 4
	y0 := anchorY - 9
	fb.FillRect(x0+1, y0+17, 16, 2, ColShadow)

	// Left & right stone towers
	fb.FillRect(x0, y0, 5, 17, ColInk)
	fb.FillRect(x0+1, y0+1, 3, 15, ColStoneMid)
	fb.FillRect(x0+1, y0+1, 3, 2, ColStoneLight)

	fb.FillRect(x0+11, y0, 5, 17, ColInk)
	fb.FillRect(x0+12, y0+1, 3, 15, ColStoneMid)
	fb.FillRect(x0+12, y0+1, 3, 2, ColStoneLight)

	// Archway bridge
	fb.FillRect(x0+4, y0+3, 8, 5, ColInk)
	fb.FillRect(x0+5, y0+4, 6, 3, ColStoneLight)
	// Dark passage
	fb.FillRect(x0+5, y0+8, 6, 9, ColInk)
	fb.FillRect(x0+6, y0+9, 4, 8, ColWoodDark)

	// Gate torches (glow at night)
	if isNight {
		fb.SetEmissivePixel(x0+2, y0+10, ColGoldBright)
		fb.SetEmissivePixel(x0+13, y0+10, ColGoldBright)
	} else {
		fb.SetPixel(x0+2, y0+10, ColGoldDark)
		fb.SetPixel(x0+13, y0+10, ColGoldDark)
	}
}
