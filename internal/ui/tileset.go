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

// DrawGrassTile renders an organic 12x12 sunlit meadow tile with clustered grass blades,
// ferns, wildflowers, and red-capped mushrooms (matching reference top-right forest).
func DrawGrassTile(fb *Framebuffer, px, py, tx, ty int, isWilds bool) {
	fb.FillRect(px, py, TileSize, TileSize, ColGrassMid)
	h := tileHash(tx, ty)

	// Organic dappled sunlight / shade patches
	if (tx+ty)%3 == 0 {
		fb.DrawEllipse(px+4, py+5, 4, 3, ColGrassLight)
	} else if h%5 == 0 {
		fb.DrawEllipse(px+7, py+7, 3, 2, ColGrassDark)
	}

	// Curved grass tufts
	for i := 0; i < 4; i++ {
		ox := 1 + ((h >> (i * 3)) % 9)
		oy := 2 + ((h >> (i*3 + 2)) % 8)
		fb.SetPixel(px+ox, py+oy, ColGrassDark)
		fb.SetPixel(px+ox+1, py+oy-1, ColGrassSun)
	}

	// Occasional wildflowers or forest ferns/mushrooms
	if isWilds && h%11 == 0 {
		// Small woodland fern
		fb.SetPixel(px+5, py+6, ColGrassDeep)
		fb.SetPixel(px+4, py+5, ColGrassLight)
		fb.SetPixel(px+6, py+5, ColGrassLight)
		fb.SetPixel(px+3, py+7, ColGrassDark)
		fb.SetPixel(px+7, py+7, ColGrassDark)
	} else if isWilds && h%17 == 0 {
		// Red-capped forest mushroom
		fb.SetPixel(px+5, py+8, ColCream)
		fb.SetPixel(px+4, py+7, ColCrimson)
		fb.SetPixel(px+5, py+7, ColCrimson)
		fb.SetPixel(px+6, py+7, ColCrimson)
		fb.SetPixel(px+5, py+6, ColCream)
	} else if h%9 == 0 {
		// Tiny meadow flower
		fb.SetPixel(px+4, py+6, ColGrassDark)
		fb.SetPixel(px+4, py+5, ColCream)
		fb.SetPixel(px+5, py+5, ColGoldBright)
	}
}

// DrawRoadTile renders an organic 12x12 rounded-scale cobblestone plaza tile with
// 16-way rounded corner grass auto-tiling (eliminating rigid square edges).
func DrawRoadTile(fb *Framebuffer, px, py, tx, ty int, tm *game.TileMap) {
	fb.FillRect(px, py, TileSize, TileSize, ColCobbleDark)

	// Rounded overlapping cobblestone scales (3 rows of arched stones)
	for row := 0; row < 3; row++ {
		sy := row * 4
		xOff := (row % 2) * 3
		for col := -1; col < 3; col++ {
			sx := col*6 + xOff
			// Draw a 5x3 rounded stone arch
			for dy := 0; dy < 3; dy++ {
				for dx := 0; dx < 5; dx++ {
					// Round off top corners of each cobblestone
					if dy == 0 && (dx == 0 || dx == 4) {
						continue
					}
					lx, ly := sx+dx, sy+dy
					if lx < 0 || lx >= TileSize || ly < 0 || ly >= TileSize {
						continue
					}
					c := ColCobbleMid
					if dy == 0 {
						c = ColCobbleLight
					} else if dy == 1 && dx == 1 {
						c = ColCobbleHi
					}
					fb.SetPixel(px+lx, py+ly, c)
				}
			}
		}
	}

	// 16-way organic rounded grass overhang where road borders grass/forest
	nGrass := isGrassLike(tileAt(tm, tx, ty-1))
	sGrass := isGrassLike(tileAt(tm, tx, ty+1))
	wGrass := isGrassLike(tileAt(tm, tx-1, ty))
	eGrass := isGrassLike(tileAt(tm, tx+1, ty))
	h := tileHash(tx, ty)

	if nGrass {
		for x := 0; x < TileSize; x++ {
			depth := 2 + ((x + h) % 2)
			for y := 0; y < depth; y++ {
				c := ColGrassMid
				if y == depth-1 {
					c = ColGrassDark
				}
				fb.SetPixel(px+x, py+y, c)
			}
		}
	}
	if sGrass {
		for x := 0; x < TileSize; x++ {
			depth := 2 + ((x + h + 1) % 2)
			for y := 0; y < depth; y++ {
				c := ColGrassMid
				if y == depth-1 {
					c = ColGrassDeep
				}
				fb.SetPixel(px+x, py+TileSize-1-y, c)
			}
		}
	}
	if wGrass {
		for y := 0; y < TileSize; y++ {
			depth := 2 + ((y + h) % 2)
			for x := 0; x < depth; x++ {
				c := ColGrassMid
				if x == depth-1 {
					c = ColGrassDark
				}
				fb.SetPixel(px+x, py+y, c)
			}
		}
	}
	if eGrass {
		for y := 0; y < TileSize; y++ {
			depth := 2 + ((y + h + 1) % 2)
			for x := 0; x < depth; x++ {
				c := ColGrassMid
				if x == depth-1 {
					c = ColGrassDeep
				}
				fb.SetPixel(px+TileSize-1-x, py+y, c)
			}
		}
	}

	// Extra rounded inner curves when two adjacent sides are grass (eliminates 90° corners)
	if nGrass && wGrass {
		fb.DrawEllipse(px+1, py+1, 4, 4, ColGrassMid)
		fb.SetPixel(px+3, py+3, ColGrassDark)
	}
	if nGrass && eGrass {
		fb.DrawEllipse(px+TileSize-2, py+1, 4, 4, ColGrassMid)
		fb.SetPixel(px+TileSize-4, py+3, ColGrassDark)
	}
	if sGrass && wGrass {
		fb.DrawEllipse(px+1, py+TileSize-2, 4, 4, ColGrassMid)
		fb.SetPixel(px+3, py+TileSize-4, ColGrassDeep)
	}
	if sGrass && eGrass {
		fb.DrawEllipse(px+TileSize-2, py+TileSize-2, 4, 4, ColGrassMid)
		fb.SetPixel(px+TileSize-4, py+TileSize-4, ColGrassDeep)
	}
}

// DrawWaterTile renders a 12x12 organic caustic-ripple water tile with soft shorelines.
func DrawWaterTile(fb *Framebuffer, px, py, tx, ty, animFrame int, tm *game.TileMap) {
	fb.FillRect(px, py, TileSize, TileSize, ColWaterMid)
	shift := (animFrame*2 + tx*3) % TileSize

	// Interlocking caustic wave arcs (reference bottom-right river)
	for row := 0; row < 3; row++ {
		wy := py + 2 + row*4
		wx := (shift + row*4) % TileSize
		fb.SetPixel(px+wx, wy, ColWaterFoam)
		fb.SetPixel(px+(wx+1)%TileSize, wy-1, ColWaterLight)
		fb.SetPixel(px+(wx+2)%TileSize, wy-1, ColWaterLight)
		fb.SetPixel(px+(wx+3)%TileSize, wy, ColWaterLight)
		fb.SetPixel(px+(wx+5)%TileSize, wy+1, ColWaterDark)
		fb.SetPixel(px+(wx+6)%TileSize, wy+1, ColWaterDark)
	}

	// Organic earthen shoreline
	if tileAt(tm, tx, ty-1) != '~' {
		fb.FillRect(px, py, TileSize, 2, ColDirtLight)
		fb.FillRect(px, py+2, TileSize, 1, ColWaterDark)
	}
	if tileAt(tm, tx, ty+1) != '~' {
		fb.FillRect(px, py+TileSize-2, TileSize, 2, ColDirtMid)
	}
}

// DrawBridgeTile renders a 12x12 wooden plank bridge over water.
func DrawBridgeTile(fb *Framebuffer, px, py int) {
	fb.FillRect(px, py, TileSize, TileSize, ColWoodDark)
	for y := 1; y < TileSize-1; y += 3 {
		fb.FillRect(px+1, py+y, TileSize-2, 2, ColWoodMid)
		fb.FillRect(px+1, py+y, TileSize-2, 1, ColWoodLight)
	}
	// Side wooden rails
	fb.FillRect(px, py, 2, TileSize, ColWoodHi)
	fb.FillRect(px+TileSize-2, py, 2, TileSize, ColWoodDark)
}

// DrawWallTile renders either an ornate gothic medieval castle wall (with arched windows & red banners)
// or an organic 45°-chamfered cavern cliff wall in mine/crypt wilds.
func DrawWallTile(fb *Framebuffer, px, py, tx, ty int, isCave bool) {
	if isCave {
		drawCaveRockWall(fb, px, py, tx, ty)
		return
	}
	// Gothic castle battlement wall (reference central wall behind market)
	fb.FillRect(px, py, TileSize, TileSize, ColStoneDark)
	// Crenellation top teeth
	fb.FillRect(px, py, 5, 3, ColStoneLight)
	fb.FillRect(px+7, py, 5, 3, ColStoneLight)
	fb.FillRect(px+5, py+1, 2, 2, ColStoneMid)
	// Stone masonry courses
	fb.FillRect(px, py+3, TileSize, 8, ColStoneMid)
	for sy := 4; sy < 11; sy += 3 {
		fb.FillRect(px, py+sy, TileSize, 1, ColStoneDark)
	}
	fb.FillRect(px, py+11, TileSize, 1, ColInk)

	// Periodic gothic arched window & medieval crimson heraldic banner
	if tx%6 == 2 && ty <= 3 {
		fb.FillRect(px+3, py+4, 6, 7, ColInk)
		fb.FillRect(px+4, py+5, 4, 5, ColCrimson)
		fb.SetPixel(px+5, py+6, ColGoldBright)
		fb.SetPixel(px+6, py+7, ColGoldBright)
		fb.SetPixel(px+4, py+10, ColStoneMid) // swallowtail cut
	} else if tx%6 == 4 && ty <= 3 {
		fb.FillRect(px+4, py+4, 4, 6, ColInk)
		fb.SetPixel(px+5, py+5, ColStoneDark)
		fb.SetPixel(px+6, py+5, ColStoneDark)
	}
}

func drawCaveRockWall(fb *Framebuffer, px, py, tx, ty int) {
	fb.FillRect(px, py, TileSize, TileSize, ColCaveDark)
	h := tileHash(tx, ty)
	// Organic layered boulder clusters (no flat rectangle look)
	fb.DrawEllipse(px+4, py+4, 5, 4, ColCaveMid)
	fb.DrawEllipse(px+3, py+3, 3, 2, ColCaveLight)
	fb.DrawEllipse(px+8, py+7, 4, 4, ColCaveMid)
	fb.DrawEllipse(px+8, py+6, 2, 2, ColCaveLight)
	if h%4 == 0 {
		fb.SetPixel(px+5, py+8, ColInk)
		fb.SetPixel(px+6, py+8, ColInk)
	}
	fb.FillRect(px, py+11, TileSize, 1, ColInk)
}

// DrawTree renders a lush 18x22 organic 3-cluster medieval oak tree (reference top-right forest).
func DrawTree(fb *Framebuffer, px, py int) {
	// Ground shadow
	fb.DrawContactShadow(px+6, py+10, 8, 3)
	// Sturdy trunk with exposed roots
	fb.FillRect(px+4, py+2, 4, 8, ColWoodDark)
	fb.FillRect(px+5, py+2, 2, 7, ColWoodMid)
	fb.SetPixel(px+3, py+9, ColWoodDark)
	fb.SetPixel(px+8, py+9, ColWoodDark)

	// 3 overlapping organic foliage clusters (back/dark -> mid -> top-left sunlit)
	drawLeafCluster(fb, px+2, py-1, 6, 5)
	drawLeafCluster(fb, px+10, py-1, 6, 5)
	drawLeafCluster(fb, px+6, py-5, 7, 6)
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
			case d > 0.78:
				c = ColInk
			case dx+dy < -3:
				c = ColGrassSun
			case dx+dy < 0:
				c = ColGrassLight
			case dx+dy < 3:
				c = ColGrassMid
			default:
				c = ColGrassDeep
			}
			fb.SetPixel(cx+dx, cy+dy, c)
		}
	}
}

// DrawWell renders the central village roofed stone well (18x18 px, reference bottom-center plaza).
func DrawWell(fb *Framebuffer, px, py int) {
	fb.DrawContactShadow(px+6, py+11, 8, 3)
	// Circular stone rim
	fb.DrawEllipse(px+6, py+8, 7, 4, ColInk)
	fb.DrawEllipse(px+6, py+8, 6, 3, ColStoneMid)
	fb.DrawEllipse(px+6, py+7, 5, 2, ColStoneLight)
	fb.DrawEllipse(px+6, py+8, 4, 2, ColWaterDark)
	fb.SetPixel(px+5, py+8, ColWaterLight)
	// Wooden roof supports
	fb.FillRect(px+1, py-2, 2, 10, ColWoodDark)
	fb.FillRect(px+9, py-2, 2, 10, ColWoodDark)
	// Small pitched wooden shingle cap
	for ry := 0; ry < 6; ry++ {
		lx := px - 1 + (5-ry)/2
		rx := px + 13 - (5-ry)/2
		for x := lx; x <= rx; x++ {
			if x == lx || x == rx || ry == 0 || ry == 5 {
				fb.SetPixel(x, py-7+ry, ColInk)
			} else if ry < 3 {
				fb.SetPixel(x, py-7+ry, ColWoodHi)
			} else {
				fb.SetPixel(x, py-7+ry, ColWoodMid)
			}
		}
	}
}

// DrawLampPost renders a medieval iron/wood street lantern (point light source at night).
func DrawLampPost(fb *Framebuffer, px, py int, isNight bool) {
	fb.DrawContactShadow(px+6, py+10, 3, 1)
	fb.FillRect(px+5, py-1, 2, 11, ColInk)
	fb.FillRect(px+5, py, 1, 9, ColStoneMid)
	fb.FillRect(px+4, py-3, 4, 3, ColInk)
	if isNight {
		fb.SetEmissivePixel(px+5, py-2, ColGoldBright)
		fb.SetEmissivePixel(px+6, py-2, ColCream)
		fb.AddLight(float64(px+6), float64(py-1), 42.0, 0.92)
	} else {
		fb.SetPixel(px+5, py-2, ColWaterLight)
		fb.SetPixel(px+6, py-2, ColGoldDark)
	}
}

// DrawBarrel renders a rounded wooden oak barrel prop (reference beside market & inn).
func DrawBarrel(fb *Framebuffer, px, py int) {
	fb.DrawContactShadow(px+6, py+10, 4, 2)
	fb.DrawEllipse(px+6, py+6, 4, 5, ColInk)
	fb.DrawEllipse(px+6, py+6, 3, 4, ColWoodMid)
	fb.FillRect(px+4, py+3, 2, 6, ColWoodLight)
	// Iron hoops
	fb.FillRect(px+3, py+4, 6, 1, ColStoneDark)
	fb.FillRect(px+3, py+8, 6, 1, ColStoneDark)
	fb.DrawEllipse(px+6, py+2, 3, 1, ColWoodHi)
}

// DrawFlowerBox renders a medieval wooden flower planter with pink/gold blossoms (reference inn front).
func DrawFlowerBox(fb *Framebuffer, px, py int) {
	fb.DrawContactShadow(px+6, py+10, 5, 1)
	fb.FillRect(px+2, py+6, 8, 4, ColInk)
	fb.FillRect(px+3, py+7, 6, 2, ColWoodMid)
	fb.DrawEllipse(px+6, py+5, 4, 2, ColGrassDark)
	fb.SetPixel(px+4, py+4, ColRose)
	fb.SetPixel(px+6, py+3, ColGoldBright)
	fb.SetPixel(px+8, py+4, ColRose)
	fb.SetPixel(px+5, py+5, ColGrassLight)
}

// DrawForage renders a glowing wild herb / mineral cluster on a 12x12 tile.
func DrawForage(fb *Framebuffer, px, py int) {
	fb.DrawContactShadow(px+6, py+10, 4, 2)
	fb.DrawEllipse(px+6, py+7, 4, 3, ColGrassDeep)
	fb.SetPixel(px+4, py+5, ColGrassSun)
	fb.SetPixel(px+7, py+5, ColGrassLight)
	fb.SetPixel(px+5, py+4, ColArcane)
	fb.SetPixel(px+6, py+5, ColGoldBright)
}

// DrawChest renders a rounded-lid gold-banded medieval treasure chest.
func DrawChest(fb *Framebuffer, px, py int) {
	fb.DrawContactShadow(px+6, py+10, 5, 2)
	fb.FillRect(px+2, py+3, 8, 7, ColInk)
	fb.FillRect(px+3, py+4, 6, 5, ColWoodMid)
	fb.FillRect(px+3, py+4, 6, 2, ColWoodHi)
	fb.FillRect(px+2, py+6, 8, 1, ColGoldDark)
	fb.FillRect(px+5, py+5, 2, 2, ColGoldBright)
}

func tileAt(tm *game.TileMap, x, y int) rune {
	if tm == nil || y < 0 || y >= tm.Height || x < 0 || x >= len(tm.Tiles[y]) {
		return '#'
	}
	return tm.Tiles[y][x]
}

func isGrassLike(ch rune) bool {
	return ch == ',' || ch == '^'
}
