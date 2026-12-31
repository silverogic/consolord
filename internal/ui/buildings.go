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

// DrawCottage renders a 2/3-scale medieval village house (24x22 px).
func DrawCottage(fb *Framebuffer, anchorX, anchorY int, cityID string, isNight bool) {
	roof := CityRoofRamp(cityID)
	x0 := anchorX - 8
	y0 := anchorY - 14

	fb.FillRect(x0+2, y0+21, 22, 2, ColShadow)
	fb.FillRect(x0+23, y0+9, 2, 13, ColShadow)

	for ry := 0; ry <= 9; ry++ {
		inset := max(0, (5-ry)/2)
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

	fb.FillRect(x0+1, y0+10, 22, 11, ColInk)
	fb.FillRect(x0+2, y0+10, 20, 6, ColPlaster)
	fb.FillRect(x0+2, y0+16, 20, 4, ColStoneMid)
	fb.FillRect(x0+17, y0+10, 5, 10, ColPlasterShd)

	drawArchedWindow8(fb, x0+3, y0+12, isNight)
	drawArchedWindow8(fb, x0+17, y0+12, isNight)
	if isNight {
		fb.AddLight(float64(x0+12), float64(y0+16), 22.0, 0.72)
	}

	fb.FillRect(x0+10, y0+15, 4, 6, ColInk)
	fb.FillRect(x0+11, y0+16, 2, 4, ColWoodMid)
}

// DrawMarket renders a 2/3-scale scalloped striped market stall (24x20 px).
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

	fb.FillRect(x0+5, y0+11, 3, 3, ColCream)
	fb.FillRect(x0+10, y0+11, 4, 3, ColCrimson)
	fb.FillRect(x0+16, y0+11, 3, 3, ColGoldBright)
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

// RenderTavernInterior renders the warm 16-bit tavern interior as Half-Block ANSI for TUI mode.
func RenderTavernInterior(animFrame int) string {
	return RenderRGBA(RenderTavernInteriorRGBA(animFrame), nil, 0)
}
