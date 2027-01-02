package ui

import (
	"image/color"

	"github.com/silverogic/consolord/internal/game"
)

func tileHash(x, y int) int {
	h := x*374761393 + y*668265263
	h = (h ^ (h >> 13)) * 1274126177
	if h < 0 {
		h = -h
	}
	return h
}

// DrawGrassTile renders an organic 8x8 sunlit meadow tile with ferns, mushrooms, and flowers.
func DrawGrassTile(fb *Framebuffer, px, py, tx, ty int, isWilds bool) {
	fb.FillRect(px, py, TileSize, TileSize, ColGrassMid)
	h := tileHash(tx, ty)

	if (tx+ty)%3 == 0 {
		fb.DrawEllipse(px+3, py+3, 3, 2, ColGrassLight)
	} else if h%5 == 0 {
		fb.DrawEllipse(px+5, py+5, 2, 2, ColGrassDark)
	}

	// Curved grass tufts
	for i := 0; i < 3; i++ {
		ox := 1 + ((h >> (i * 3)) % 6)
		oy := 2 + ((h >> (i*3 + 2)) % 5)
		fb.SetPixel(px+ox, py+oy, ColGrassDark)
		fb.SetPixel(px+ox+1, py+oy-1, ColGrassSun)
	}

	if isWilds && h%11 == 0 {
		fb.SetPixel(px+4, py+4, ColGrassDeep)
		fb.SetPixel(px+3, py+3, ColGrassLight)
		fb.SetPixel(px+5, py+3, ColGrassLight)
	} else if isWilds && h%17 == 0 {
		fb.SetPixel(px+4, py+5, ColCream)
		fb.SetPixel(px+3, py+4, ColCrimson)
		fb.SetPixel(px+4, py+4, ColCrimson)
		fb.SetPixel(px+5, py+4, ColCrimson)
	} else if h%9 == 0 {
		fb.SetPixel(px+3, py+4, ColCream)
		fb.SetPixel(px+4, py+4, ColGoldBright)
	}
}

// DrawRoadTile renders an 8x8 rounded-scale cobblestone plaza tile with 16-way rounded grass auto-tiling.
func DrawRoadTile(fb *Framebuffer, px, py, tx, ty int, tm *game.TileMap) {
	fb.FillRect(px, py, TileSize, TileSize, ColCobbleDark)

	// 2 rows of arched cobblestone scales
	for row := 0; row < 2; row++ {
		sy := row * 4
		xOff := (row % 2) * 2
		for col := -1; col < 3; col++ {
			sx := col*4 + xOff
			for dy := 0; dy < 3; dy++ {
				for dx := 0; dx < 3; dx++ {
					if dy == 0 && (dx == 0 || dx == 2) {
						continue
					}
					lx, ly := sx+dx, sy+dy
					if lx < 0 || lx >= TileSize || ly < 0 || ly >= TileSize {
						continue
					}
					c := ColCobbleMid
					if dy == 0 {
						c = ColCobbleHi
					} else if dy == 1 && dx == 1 {
						c = ColCobbleLight
					}
					fb.SetPixel(px+lx, py+ly, c)
				}
			}
		}
	}

	// 16-way organic rounded grass overhang
	nGrass := isGrassLike(tileAt(tm, tx, ty-1))
	sGrass := isGrassLike(tileAt(tm, tx, ty+1))
	wGrass := isGrassLike(tileAt(tm, tx-1, ty))
	eGrass := isGrassLike(tileAt(tm, tx+1, ty))
	h := tileHash(tx, ty)

	if nGrass {
		for x := 0; x < TileSize; x++ {
			d := 1 + ((x + h) % 2)
			for y := 0; y < d; y++ {
				fb.SetPixel(px+x, py+y, ColGrassMid)
			}
			fb.SetPixel(px+x, py+d, ColGrassDark)
		}
	}
	if sGrass {
		for x := 0; x < TileSize; x++ {
			d := 1 + ((x + h + 1) % 2)
			for y := 0; y < d; y++ {
				fb.SetPixel(px+x, py+TileSize-1-y, ColGrassMid)
			}
			fb.SetPixel(px+x, py+TileSize-1-d, ColGrassDeep)
		}
	}
	if wGrass {
		for y := 0; y < TileSize; y++ {
			d := 1 + ((y + h) % 2)
			for x := 0; x < d; x++ {
				fb.SetPixel(px+x, py+y, ColGrassMid)
			}
			fb.SetPixel(px+d, py+y, ColGrassDark)
		}
	}
	if eGrass {
		for y := 0; y < TileSize; y++ {
			d := 1 + ((y + h + 1) % 2)
			for x := 0; x < d; x++ {
				fb.SetPixel(px+TileSize-1-x, py+y, ColGrassMid)
			}
			fb.SetPixel(px+TileSize-1-d, py+y, ColGrassDeep)
		}
	}

	if nGrass && wGrass {
		fb.DrawEllipse(px+1, py+1, 3, 3, ColGrassMid)
	}
	if nGrass && eGrass {
		fb.DrawEllipse(px+TileSize-2, py+1, 3, 3, ColGrassMid)
	}
	if sGrass && wGrass {
		fb.DrawEllipse(px+1, py+TileSize-2, 3, 3, ColGrassMid)
	}
	if sGrass && eGrass {
		fb.DrawEllipse(px+TileSize-2, py+TileSize-2, 3, 3, ColGrassMid)
	}
}

func isWaterLike(ch rune) bool {
	return ch == '~' || ch == '='
}

// DrawWaterTile renders an 8x8 animated caustic-wave water tile with organic curved shoreline corners
// so rivers, canals, and ponds never look like sharp 90-degree rectangular blocks.
func DrawWaterTile(fb *Framebuffer, px, py, tx, ty, animFrame int, tm *game.TileMap) {
	upW := isWaterLike(tileAt(tm, tx, ty-1))
	dnW := isWaterLike(tileAt(tm, tx, ty+1))
	ltW := isWaterLike(tileAt(tm, tx-1, ty))
	rtW := isWaterLike(tileAt(tm, tx+1, ty))

	// Base water fill
	fb.FillRect(px, py, TileSize, TileSize, ColWaterMid)
	shift := (animFrame + tx*2) % TileSize

	for row := 0; row < 2; row++ {
		wy := py + 3 + row*3
		wx := (shift + row*3) % TileSize
		fb.SetPixel(px+wx, wy, ColWaterFoam)
		fb.SetPixel(px+(wx+1)%TileSize, wy-1, ColWaterLight)
		fb.SetPixel(px+(wx+2)%TileSize, wy, ColWaterLight)
		fb.SetPixel(px+(wx+4)%TileSize, wy+1, ColWaterDark)
	}

	// 2.5D recessed shoreline embankments along exposed edges
	if !upW {
		fb.FillRect(px, py, TileSize, 1, ColDirtLight)
		fb.FillRect(px, py+1, TileSize, 1, ColDirtMid)
		fb.FillRect(px, py+2, TileSize, 1, ColWaterDark)
	}
	if !dnW {
		fb.FillRect(px, py+TileSize-1, TileSize, 1, ColDirtMid)
		fb.SetPixel(px+2, py+TileSize-2, ColWaterFoam)
		fb.SetPixel(px+5, py+TileSize-2, ColWaterLight)
	}
	if !ltW {
		fb.FillRect(px, py, 1, TileSize, ColDirtMid)
		fb.FillRect(px+1, py, 1, TileSize, ColWaterDark)
	}
	if !rtW {
		fb.FillRect(px+TileSize-1, py, 1, TileSize, ColDirtMid)
		fb.FillRect(px+TileSize-2, py, 1, TileSize, ColWaterDark)
	}

	// Organic curved outer corners (carve 3px rounded corner filled with surrounding ground)
	cornerCol := ColGrassMid
	if !isGrassLike(tileAt(tm, tx-1, ty)) && !isGrassLike(tileAt(tm, tx, ty-1)) &&
		!isGrassLike(tileAt(tm, tx+1, ty)) && !isGrassLike(tileAt(tm, tx, ty+1)) {
		cornerCol = ColCobbleMid
	}
	if !upW && !ltW {
		fb.FillRect(px, py, 3, 2, cornerCol)
		fb.SetPixel(px, py+2, cornerCol)
		fb.SetPixel(px+2, py+2, ColDirtMid)
		fb.SetPixel(px+3, py+1, ColDirtLight)
	}
	if !upW && !rtW {
		fb.FillRect(px+5, py, 3, 2, cornerCol)
		fb.SetPixel(px+7, py+2, cornerCol)
		fb.SetPixel(px+5, py+2, ColDirtMid)
		fb.SetPixel(px+4, py+1, ColDirtLight)
	}
	if !dnW && !ltW {
		fb.FillRect(px, py+6, 3, 2, cornerCol)
		fb.SetPixel(px, py+5, cornerCol)
		fb.SetPixel(px+2, py+5, ColDirtMid)
	}
	if !dnW && !rtW {
		fb.FillRect(px+5, py+6, 3, 2, cornerCol)
		fb.SetPixel(px+7, py+5, cornerCol)
		fb.SetPixel(px+5, py+5, ColDirtMid)
	}
}

// DrawCliffLedgeTile renders a 2.5D weathered stone/earth terrace ledge with overhanging turf & cast shadow.
func DrawCliffLedgeTile(fb *Framebuffer, px, py, tx, ty int, isWilds bool) {
	capCol := ColCobbleLight
	overCol := ColCobbleHi
	if isWilds {
		capCol = ColGrassLight
		overCol = ColGrassSun
	}
	fb.FillRect(px, py, TileSize, 2, capCol)
	fb.SetPixel(px+(tx*3)%7, py, overCol)
	fb.FillRect(px, py+2, TileSize, 5, ColStoneMid)
	fb.FillRect(px, py+2, TileSize, 1, ColStoneLight)
	// Staggered weathered ashlar strata & small grass root overhang
	jx := (tx*3 + 2) % 6
	fb.FillRect(px+jx, py+3, 1, 2, ColStoneDark)
	fb.FillRect(px+(jx+3)%7, py+5, 1, 2, ColStoneDark)
	fb.FillRect(px, py+5, TileSize, 1, ColStoneDark)
	if (tx+ty)%4 == 0 {
		fb.SetPixel(px+2, py+2, ColGrassDark)
		fb.SetPixel(px+5, py+6, ColGrassDeep)
	}
	fb.FillRect(px, py+7, TileSize, 1, ColInk)
	fb.FillRect(px, py+8, TileSize, 2, ColShadow)
}

// DrawStairsTile renders a walkable 2.5D stone staircase bridging raised terraces and lower plazas.
func DrawStairsTile(fb *Framebuffer, px, py int) {
	fb.FillRect(px, py, TileSize, TileSize, ColStoneDark)
	for s := 0; s < 4; s++ {
		sy := py + s*2
		fb.FillRect(px+1, sy, TileSize-2, 1, ColStoneLight)
		fb.FillRect(px+1, sy+1, TileSize-2, 1, ColStoneMid)
	}
	fb.FillRect(px, py, 1, TileSize, ColCobbleDark)
	fb.FillRect(px+TileSize-1, py, 1, TileSize, ColInk)
}

// DrawWheatTile renders a walkable medieval golden wheat field swaying gently in the breeze.
func DrawWheatTile(fb *Framebuffer, px, py, tx, ty, animFrame int) {
	fb.FillRect(px, py, TileSize, TileSize, ColDirtMid)
	sway := (animFrame + tx + ty) % 2
	for rx := 1; rx < TileSize; rx += 2 {
		for ry := 1; ry < TileSize; ry += 3 {
			fb.SetPixel(px+rx, py+ry+1, ColWoodDark)
			fb.SetPixel(px+rx, py+ry, ColGoldDark)
			fb.SetPixel(px+min(TileSize-1, rx+sway), py+ry-1, ColGoldBright)
		}
	}
}

// DrawBridgeTile renders a 2.5D 8x8 wooden plank bridge with side railings and water shadow.
func DrawBridgeTile(fb *Framebuffer, px, py int) {
	fb.FillRect(px, py, TileSize, TileSize, ColWoodDark)
	for y := 1; y < TileSize-1; y += 2 {
		fb.FillRect(px+1, py+y, TileSize-2, 1, ColWoodLight)
	}
	fb.FillRect(px, py, 1, TileSize, ColWoodHi)
	fb.FillRect(px+TileSize-1, py, 1, TileSize, ColWoodDark)
	// Subtle 2.5D underside shadow cast onto water
	fb.FillRect(px, py+TileSize, TileSize, 1, ColShadow)
}

// DrawWallTile renders a 4-way neighbor-aware 2.5D beveled medieval stone battlement wall
// or cavern rock face with crenellations, weathered moss, mortar joints, and cast south shadow.
func DrawWallTile(fb *Framebuffer, px, py, tx, ty int, isCave bool, tm *game.TileMap) {
	upW := tileAt(tm, tx, ty-1) == '#'
	dnW := tileAt(tm, tx, ty+1) == '#'
	ltW := tileAt(tm, tx-1, ty) == '#'
	rtW := tileAt(tm, tx+1, ty) == '#'
	h := tileHash(tx, ty)

	if isCave {
		fb.FillRect(px, py, TileSize, TileSize, ColCaveDark)
		if !upW {
			fb.FillRect(px, py, TileSize, 2, ColCaveLight)
		}
		fb.DrawEllipse(px+3, py+4, 3, 2, ColCaveMid)
		fb.DrawEllipse(px+6, py+5, 3, 2, ColCaveMid)
		if !dnW {
			fb.FillRect(px, py+7, TileSize, 1, ColInk)
			fb.FillRect(px, py+8, TileSize, 2, ColShadow)
		}
		return
	}

	if dnW {
		// Top parapet walkway stone (interior wall tile)
		fb.FillRect(px, py, TileSize, TileSize, ColStoneMid)
		fb.FillRect(px, py, TileSize, 1, ColStoneLight)
		fb.FillRect(px, py+4, TileSize, 1, ColStoneDark)
		fb.FillRect(px+(tx*3)%7, py, 1, 4, ColStoneDark)
		fb.FillRect(px+(tx*3+4)%7, py+4, 1, 4, ColStoneDark)
		if !ltW {
			fb.FillRect(px, py, 1, TileSize, ColInk)
		}
		if !rtW {
			fb.FillRect(px+TileSize-1, py, 1, TileSize, ColInk)
		}
		return
	}

	// Exposed 2.5D south-facing castle masonry wall with crenellated top coping
	fb.FillRect(px, py, TileSize, TileSize, ColStoneDark)
	// Crenellations / merlons along top edge
	fb.FillRect(px, py, 3, 2, ColStoneLight)
	fb.FillRect(px+5, py, 3, 2, ColStoneLight)
	fb.SetPixel(px+1, py, ColCobbleHi)
	fb.SetPixel(px+6, py, ColCobbleHi)
	// Vertical ashlar stone blocks
	fb.FillRect(px, py+2, TileSize, 5, ColStoneMid)
	fb.FillRect(px, py+2, TileSize, 1, ColStoneLight)
	fb.FillRect(px, py+5, TileSize, 1, ColStoneDark)
	fb.FillRect(px+3, py+2, 1, 3, ColStoneDark)
	fb.FillRect(px+6, py+5, 1, 2, ColStoneDark)
	// Corner stone buttress highlights
	if !ltW {
		fb.FillRect(px, py, 1, TileSize, ColInk)
		fb.FillRect(px+1, py+1, 1, TileSize-2, ColStoneLight)
	}
	if !rtW {
		fb.FillRect(px+TileSize-1, py, 1, TileSize, ColInk)
		fb.FillRect(px+TileSize-2, py+1, 1, TileSize-2, ColStoneDark)
	}
	// Organic moss & weathered banner accents
	if h%7 == 0 {
		fb.SetPixel(px+1, py+6, ColGrassDark)
		fb.SetPixel(px+2, py+6, ColGrassMid)
	}
	fb.FillRect(px, py+7, TileSize, 1, ColInk)
	fb.FillRect(px, py+8, TileSize, 2, ColShadow)

	if tx%6 == 2 && ty <= 3 {
		fb.FillRect(px+2, py+3, 4, 4, ColInk)
		fb.FillRect(px+3, py+3, 2, 3, ColCrimson)
		fb.SetPixel(px+3, py+4, ColGoldBright)
	} else if tx%6 == 4 && ty <= 3 {
		fb.FillRect(px+3, py+3, 2, 4, ColInk)
	}
}

// DrawTree renders a 2/3-scale 12x15 organic 3-cluster oak tree.
func DrawTree(fb *Framebuffer, px, py int) {
	fb.DrawContactShadow(px+4, py+7, 5, 2)
	fb.FillRect(px+3, py+1, 3, 6, ColWoodDark)
	fb.FillRect(px+4, py+1, 1, 5, ColWoodMid)

	drawLeafCluster(fb, px+1, py-1, 4, 3)
	drawLeafCluster(fb, px+7, py-1, 4, 3)
	drawLeafCluster(fb, px+4, py-4, 5, 4)
}

func drawLeafCluster(fb *Framebuffer, cx, cy, rx, ry int) {
	for dy := -ry; dy <= ry; dy++ {
		for dx := -rx; dx <= rx; dx++ {
			nx := float64(dx) / float64(rx)
			ny := float64(dy) / float64(ry)
			d := nx*nx + ny*ny
			if d > 1.0 {
				continue
			}
			var c color.RGBA
			switch {
			case d > 0.74:
				c = ColInk
			case dx+dy < -2:
				c = ColGrassSun
			case dx+dy < 0:
				c = ColGrassLight
			case dx+dy < 2:
				c = ColGrassMid
			default:
				c = ColGrassDeep
			}
			fb.SetPixel(cx+dx, cy+dy, c)
		}
	}
}

// DrawWell renders a 12x12 roofed village stone well.
func DrawWell(fb *Framebuffer, px, py int) {
	fb.DrawContactShadow(px+4, py+7, 5, 2)
	fb.DrawEllipse(px+4, py+5, 5, 3, ColInk)
	fb.DrawEllipse(px+4, py+5, 4, 2, ColStoneMid)
	fb.DrawEllipse(px+4, py+5, 3, 1, ColWaterDark)
	fb.SetPixel(px+3, py+5, ColWaterLight)
	fb.FillRect(px+1, py-1, 1, 6, ColWoodDark)
	fb.FillRect(px+7, py-1, 1, 6, ColWoodDark)
	for ry := 0; ry < 4; ry++ {
		lx := px - 1 + (3-ry)/2
		rx := px + 9 - (3-ry)/2
		for x := lx; x <= rx; x++ {
			if x == lx || x == rx || ry == 0 || ry == 3 {
				fb.SetPixel(x, py-5+ry, ColInk)
			} else if ry == 1 {
				fb.SetPixel(x, py-5+ry, ColWoodHi)
			} else {
				fb.SetPixel(x, py-5+ry, ColWoodMid)
			}
		}
	}
}

// DrawLampPost renders an 8x8 street lantern with night point light.
func DrawLampPost(fb *Framebuffer, px, py int, isNight bool) {
	fb.DrawContactShadow(px+4, py+7, 2, 1)
	fb.FillRect(px+3, py, 2, 7, ColInk)
	fb.FillRect(px+3, py+1, 1, 5, ColStoneMid)
	fb.FillRect(px+2, py-2, 4, 3, ColInk)
	if isNight {
		fb.SetEmissivePixel(px+3, py-1, ColGoldBright)
		fb.SetEmissivePixel(px+4, py-1, ColCream)
		fb.AddLight(float64(px+4), float64(py), 28.0, 0.92)
	} else {
		fb.SetPixel(px+3, py-1, ColWaterLight)
		fb.SetPixel(px+4, py-1, ColGoldDark)
	}
}

// DrawBarrel renders a rounded oak barrel prop.
func DrawBarrel(fb *Framebuffer, px, py int) {
	fb.DrawContactShadow(px+4, py+7, 3, 1)
	fb.DrawEllipse(px+4, py+4, 3, 3, ColInk)
	fb.DrawEllipse(px+4, py+4, 2, 2, ColWoodMid)
	fb.SetPixel(px+3, py+3, ColWoodLight)
	fb.FillRect(px+2, py+3, 5, 1, ColStoneDark)
	fb.FillRect(px+2, py+5, 5, 1, ColStoneDark)
}

// DrawBench renders a 2-tile-wide oak bench with a slatted backrest, iron
// armrests and a thick plank seat. It is the 16-bit fallback for bench.png and
// spans x..x+15 (two 8px tiles) with its ground contact on py+7.
func DrawBench(fb *Framebuffer, px, py int) {
	fb.DrawContactShadow(px+8, py+7, 7, 2)
	// Back posts (warm lit left edge, shaded right edge)
	fb.FillRect(px+1, py-3, 2, 7, ColInk)
	fb.FillRect(px+13, py-3, 2, 7, ColInk)
	fb.FillRect(px+1, py-3, 1, 6, ColWoodLight)
	fb.FillRect(px+14, py-3, 1, 6, ColWoodMid)
	// Top rail
	fb.FillRect(px+2, py-3, 12, 2, ColInk)
	fb.FillRect(px+2, py-3, 12, 1, ColWoodHi)
	fb.FillRect(px+3, py-2, 10, 1, ColWoodMid)
	// Vertical back slats over dark gaps
	fb.FillRect(px+3, py-1, 10, 3, ColInk)
	for i := 0; i < 5; i++ {
		sx := px + 3 + i*2
		fb.FillRect(sx, py-1, 1, 2, ColWoodLight)
		fb.FillRect(sx, py, 1, 1, ColWoodMid)
	}
	// Iron armrests
	fb.FillRect(px, py, 3, 2, ColInk)
	fb.FillRect(px, py, 2, 1, ColStoneMid)
	fb.FillRect(px+13, py, 3, 2, ColInk)
	fb.FillRect(px+14, py, 2, 1, ColStoneMid)
	// Thick seat plank
	fb.FillRect(px, py+2, 16, 3, ColInk)
	fb.FillRect(px+1, py+2, 14, 1, ColWoodHi)
	fb.FillRect(px+1, py+3, 14, 1, ColWoodMid)
	fb.FillRect(px+1, py+4, 14, 1, ColWoodDark)
	// Front legs
	fb.FillRect(px+2, py+5, 2, 2, ColInk)
	fb.FillRect(px+12, py+5, 2, 2, ColInk)
	fb.FillRect(px+2, py+5, 1, 2, ColWoodLight)
	fb.FillRect(px+12, py+5, 1, 2, ColWoodMid)
}

// DrawAnvil renders the 16-bit fallback for the smithy yard anvil: a squat
// dark-iron anvil on a heavy wooden stump, ground contact on py+7.
func DrawAnvil(fb *Framebuffer, px, py int) {
	fb.DrawContactShadow(px+4, py+7, 3, 1)
	// Wooden stump.
	fb.FillRect(px+1, py+4, 6, 3, ColInk)
	fb.FillRect(px+2, py+4, 4, 2, ColWoodMid)
	fb.FillRect(px+2, py+4, 1, 2, ColWoodHi)
	fb.FillRect(px+3, py+4, 3, 1, ColWoodLight)
	fb.FillRect(px+4, py+5, 2, 1, ColWoodDark)
	// Iron anvil: face, horn, waist and foot.
	fb.FillRect(px, py+1, 7, 1, ColInk)
	fb.FillRect(px+1, py+1, 5, 1, ColStoneLight)
	fb.FillRect(px, py+2, 8, 1, ColInk)
	fb.FillRect(px+1, py+2, 5, 1, ColStoneMid)
	fb.SetPixel(px+7, py+2, ColStoneMid) // horn tip
	fb.FillRect(px+1, py+3, 6, 1, ColInk)
	fb.FillRect(px+2, py+3, 4, 1, ColStoneDark)
	fb.FillRect(px+3, py+2, 1, 1, ColInk) // hardy hole
	fb.FillRect(px+1, py+4, 5, 1, ColInk)
	fb.FillRect(px+2, py+4, 3, 1, ColStoneMid)
}

// DrawFlowerBox renders a medieval wooden flower planter.
func DrawFlowerBox(fb *Framebuffer, px, py int) {
	fb.DrawContactShadow(px+4, py+7, 3, 1)
	fb.FillRect(px+1, py+4, 6, 3, ColInk)
	fb.FillRect(px+2, py+5, 4, 1, ColWoodMid)
	fb.DrawEllipse(px+4, py+3, 3, 1, ColGrassDark)
	fb.SetPixel(px+2, py+3, ColRose)
	fb.SetPixel(px+4, py+2, ColGoldBright)
	fb.SetPixel(px+6, py+3, ColRose)
}

// DrawForage renders a glowing wild herb / mineral cluster.
func DrawForage(fb *Framebuffer, px, py int) {
	fb.DrawContactShadow(px+4, py+7, 3, 1)
	fb.DrawEllipse(px+4, py+5, 3, 2, ColGrassDeep)
	fb.SetPixel(px+3, py+3, ColGrassSun)
	fb.SetPixel(px+5, py+3, ColArcane)
	fb.SetPixel(px+4, py+4, ColGoldBright)
}

// DrawChest renders a gold-banded medieval treasure chest.
func DrawChest(fb *Framebuffer, px, py int) {
	fb.DrawContactShadow(px+4, py+7, 3, 1)
	fb.FillRect(px+1, py+2, 6, 5, ColInk)
	fb.FillRect(px+2, py+3, 4, 3, ColWoodMid)
	fb.FillRect(px+2, py+3, 4, 1, ColWoodHi)
	fb.FillRect(px+1, py+4, 6, 1, ColGoldDark)
	fb.SetPixel(px+3, py+4, ColGoldBright)
	fb.SetPixel(px+4, py+4, ColGoldBright)
}

// DrawFountain renders a central stone plaza fountain with animated sparkling water jets.
func DrawFountain(fb *Framebuffer, px, py, animFrame int) {
	fb.DrawContactShadow(px+4, py+7, 7, 2)
	fb.DrawEllipse(px+4, py+5, 7, 4, ColInk)
	fb.DrawEllipse(px+4, py+5, 6, 3, ColStoneLight)
	fb.DrawEllipse(px+4, py+5, 4, 2, ColWaterMid)
	// Central stone pedestal
	fb.FillRect(px+3, py-2, 3, 7, ColInk)
	fb.FillRect(px+4, py-1, 1, 5, ColStoneLight)
	// Animated water spray
	if animFrame%2 == 0 {
		fb.SetPixel(px+4, py-3, ColCream)
		fb.SetPixel(px+2, py-1, ColWaterLight)
		fb.SetPixel(px+6, py-1, ColWaterLight)
		fb.SetPixel(px+2, py+4, ColCream)
	} else {
		fb.SetPixel(px+4, py-4, ColWaterLight)
		fb.SetPixel(px+3, py-2, ColCream)
		fb.SetPixel(px+5, py-2, ColCream)
		fb.SetPixel(px+6, py+5, ColCream)
	}
}

// DrawCart renders a 2-wheeled medieval wooden merchant cart loaded with regional cargo.
func DrawCart(fb *Framebuffer, px, py int, cityID string) {
	fb.DrawContactShadow(px+4, py+7, 6, 2)
	// Wooden cart bed
	fb.FillRect(px-2, py+1, 12, 5, ColInk)
	fb.FillRect(px-1, py+2, 10, 3, ColWoodMid)
	fb.FillRect(px-1, py+2, 10, 1, ColWoodHi)
	// Cargo pile inside cart
	cargoCol := ColGoldDark
	if cityID == "eisenberg" {
		cargoCol = ColStoneLight
	} else if cityID == "bruges" {
		cargoCol = ColWaterLight
	}
	fb.FillRect(px, py-1, 8, 3, ColInk)
	fb.FillRect(px+1, py, 6, 2, cargoCol)
	fb.SetPixel(px+2, py, ColCream)
	// Twin spoked wooden wheels
	fb.DrawEllipse(px+1, py+6, 2, 2, ColInk)
	fb.SetPixel(px+1, py+6, ColWoodHi)
	fb.DrawEllipse(px+7, py+6, 2, 2, ColInk)
	fb.SetPixel(px+7, py+6, ColWoodHi)
}

// DrawCrates renders a stacked pair of banded wooden cargo crates.
func DrawCrates(fb *Framebuffer, px, py int) {
	fb.DrawContactShadow(px+4, py+7, 4, 1)
	fb.FillRect(px, py+2, 5, 5, ColInk)
	fb.FillRect(px+1, py+3, 3, 3, ColWoodMid)
	fb.SetPixel(px+2, py+4, ColWoodDark)
	fb.FillRect(px+4, py+1, 5, 6, ColInk)
	fb.FillRect(px+5, py+2, 3, 4, ColWoodHi)
	fb.SetPixel(px+6, py+3, ColWoodDark)
}

// DrawHaystack renders a golden rural haystack with straw highlights.
func DrawHaystack(fb *Framebuffer, px, py int) {
	fb.DrawContactShadow(px+4, py+7, 4, 1)
	fb.DrawEllipse(px+4, py+5, 4, 3, ColInk)
	fb.DrawEllipse(px+4, py+5, 3, 2, ColGoldDark)
	fb.DrawEllipse(px+3, py+4, 2, 1, ColGoldBright)
	fb.SetPixel(px+5, py+3, ColCream)
}

// DrawBanner renders a city-colored heraldic flag fluttering in the wind.
func DrawBanner(fb *Framebuffer, px, py int, cityID string, animFrame int) {
	fb.DrawContactShadow(px+4, py+7, 2, 1)
	fb.FillRect(px+3, py-4, 2, 11, ColInk)
	fb.FillRect(px+3, py-3, 1, 9, ColWoodHi)
	ramp := CityRoofRamp(cityID)
	wave := animFrame % 2
	fb.FillRect(px+5, py-4, 5, 5, ColInk)
	fb.FillRect(px+5, py-3, 4, 3, ramp.Mid)
	fb.SetPixel(px+6, py-2, ColGoldBright)
	fb.FillRect(px+9, py-3+wave, 2, 2, ramp.Light)
}

// DrawFence renders an auto-connecting wooden medieval fence.
func DrawFence(fb *Framebuffer, px, py, tx, ty int, tm *game.TileMap) {
	fb.DrawContactShadow(px+4, py+7, 3, 1)
	// Center post
	fb.FillRect(px+3, py+1, 2, 6, ColInk)
	fb.FillRect(px+3, py+2, 1, 4, ColWoodHi)
	// Horizontal rails connecting left/right fences
	if tileAtRaw(tm, tx-1, ty) == 'I' {
		fb.FillRect(px, py+2, 3, 2, ColWoodMid)
		fb.FillRect(px, py+5, 3, 1, ColWoodDark)
	}
	if tileAtRaw(tm, tx+1, ty) == 'I' {
		fb.FillRect(px+5, py+2, 3, 2, ColWoodMid)
		fb.FillRect(px+5, py+5, 3, 1, ColWoodDark)
	}
	if tileAtRaw(tm, tx, ty-1) == 'I' || tileAtRaw(tm, tx, ty+1) == 'I' {
		fb.FillRect(px+3, py, 2, 8, ColWoodMid)
		fb.SetPixel(px+3, py+1, ColWoodHi)
	}
}

// DrawRock renders a mossy forest boulder or gleaming iron-ore vein in mountain caves.
func DrawRock(fb *Framebuffer, px, py int, isCave bool) {
	fb.DrawContactShadow(px+4, py+7, 4, 1)
	fb.DrawEllipse(px+4, py+5, 4, 3, ColInk)
	fb.DrawEllipse(px+4, py+5, 3, 2, ColStoneMid)
	fb.SetPixel(px+3, py+4, ColStoneLight)
	if isCave {
		// Gleaming iron/gold ore vein glints
		fb.SetPixel(px+5, py+4, ColWaterLight)
		fb.SetPixel(px+3, py+5, ColGoldBright)
	} else {
		// Forest moss cap
		fb.SetPixel(px+2, py+4, ColGrassMid)
		fb.SetPixel(px+4, py+3, ColGrassSun)
	}
}

// DrawStump renders a weathered forest tree stump with wood rings.
func DrawStump(fb *Framebuffer, px, py int) {
	fb.DrawContactShadow(px+4, py+7, 3, 1)
	fb.FillRect(px+1, py+3, 6, 4, ColInk)
	fb.FillRect(px+2, py+4, 4, 2, ColWoodDark)
	fb.FillRect(px+2, py+3, 4, 1, ColWoodHi)
	fb.SetPixel(px+3, py+3, ColCream)
	fb.SetPixel(px+1, py+6, ColGrassMid)
}

// DrawCampfire renders a stone-ringed wilds campfire with animated flame and warm light.
func DrawCampfire(fb *Framebuffer, px, py, animFrame int) {
	fb.DrawContactShadow(px+4, py+7, 4, 2)
	fb.DrawEllipse(px+4, py+6, 4, 2, ColStoneDark)
	fb.SetPixel(px+2, py+5, ColWoodDark)
	fb.SetPixel(px+6, py+5, ColWoodDark)
	if animFrame%2 == 0 {
		fb.FillRect(px+3, py+3, 3, 3, ColCrimson)
		fb.SetEmissivePixel(px+4, py+2, ColGoldBright)
		fb.SetEmissivePixel(px+4, py+4, ColCream)
	} else {
		fb.FillRect(px+3, py+2, 3, 4, ColCrimson)
		fb.SetEmissivePixel(px+3, py+2, ColGoldBright)
		fb.SetEmissivePixel(px+5, py+3, ColGoldBright)
		fb.SetEmissivePixel(px+4, py+4, ColCream)
	}
	fb.AddLight(float64(px+4), float64(py+4), 34.0, 1.0)
}

// DrawRuinPillar renders a cracked ancient stone ruin obelisk.
func DrawRuinPillar(fb *Framebuffer, px, py int) {
	fb.DrawContactShadow(px+4, py+7, 3, 1)
	fb.FillRect(px+2, py-2, 5, 9, ColInk)
	fb.FillRect(px+3, py-1, 3, 7, ColStoneMid)
	fb.FillRect(px+3, py-1, 1, 7, ColStoneLight)
	fb.SetPixel(px+4, py+1, ColInk) // weathered crack
	fb.SetPixel(px+5, py+2, ColGrassDark)
}

func tileAtRaw(tm *game.TileMap, x, y int) rune {
	if tm == nil || y < 0 || y >= tm.Height || x < 0 || x >= len(tm.Tiles[y]) {
		return '#'
	}
	return tm.Tiles[y][x]
}

func tileAt(tm *game.TileMap, x, y int) rune {
	if tm == nil || y < 0 || y >= tm.Height || x < 0 || x >= len(tm.Tiles[y]) {
		return '#'
	}
	if len(tm.BaseTiles) > y && len(tm.BaseTiles[y]) > x {
		return tm.BaseTiles[y][x]
	}
	return tm.Tiles[y][x]
}

func isGrassLike(ch rune) bool {
	return ch == ',' || ch == '^' || ch == 'r' || ch == 'u'
}
