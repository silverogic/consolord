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

// DrawWaterTile renders an 8x8 animated caustic-wave water tile with soft shoreline.
func DrawWaterTile(fb *Framebuffer, px, py, tx, ty, animFrame int, tm *game.TileMap) {
	fb.FillRect(px, py, TileSize, TileSize, ColWaterMid)
	shift := (animFrame + tx*2) % TileSize

	for row := 0; row < 2; row++ {
		wy := py + 2 + row*4
		wx := (shift + row*3) % TileSize
		fb.SetPixel(px+wx, wy, ColWaterFoam)
		fb.SetPixel(px+(wx+1)%TileSize, wy-1, ColWaterLight)
		fb.SetPixel(px+(wx+2)%TileSize, wy, ColWaterLight)
		fb.SetPixel(px+(wx+4)%TileSize, wy+1, ColWaterDark)
	}

	if tileAt(tm, tx, ty-1) != '~' {
		fb.FillRect(px, py, TileSize, 1, ColDirtLight)
		fb.FillRect(px, py+1, TileSize, 1, ColWaterDark)
	}
	if tileAt(tm, tx, ty+1) != '~' {
		fb.FillRect(px, py+TileSize-1, TileSize, 1, ColDirtMid)
	}
}

// DrawBridgeTile renders an 8x8 wooden plank bridge.
func DrawBridgeTile(fb *Framebuffer, px, py int) {
	fb.FillRect(px, py, TileSize, TileSize, ColWoodDark)
	for y := 1; y < TileSize-1; y += 2 {
		fb.FillRect(px+1, py+y, TileSize-2, 1, ColWoodLight)
	}
	fb.FillRect(px, py, 1, TileSize, ColWoodHi)
	fb.FillRect(px+TileSize-1, py, 1, TileSize, ColWoodDark)
}

// DrawWallTile renders a gothic battlement wall (with crimson banners) or organic cavern rock wall.
func DrawWallTile(fb *Framebuffer, px, py, tx, ty int, isCave bool) {
	if isCave {
		fb.FillRect(px, py, TileSize, TileSize, ColCaveDark)
		fb.DrawEllipse(px+3, py+3, 3, 3, ColCaveMid)
		fb.DrawEllipse(px+2, py+2, 2, 1, ColCaveLight)
		fb.DrawEllipse(px+6, py+5, 3, 2, ColCaveMid)
		fb.FillRect(px, py+7, TileSize, 1, ColInk)
		return
	}
	fb.FillRect(px, py, TileSize, TileSize, ColStoneDark)
	fb.FillRect(px, py, 3, 2, ColStoneLight)
	fb.FillRect(px+5, py, 3, 2, ColStoneLight)
	fb.FillRect(px, py+2, TileSize, 5, ColStoneMid)
	fb.FillRect(px, py+4, TileSize, 1, ColStoneDark)
	fb.FillRect(px, py+7, TileSize, 1, ColInk)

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

func tileAt(tm *game.TileMap, x, y int) rune {
	if tm == nil || y < 0 || y >= tm.Height || x < 0 || x >= len(tm.Tiles[y]) {
		return '#'
	}
	return tm.Tiles[y][x]
}

func isGrassLike(ch rune) bool {
	return ch == ',' || ch == '^'
}
