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

// DrawGrassTile renders an 8x8 grass tile with subtle top-left lit blades and variation.
func DrawGrassTile(fb *Framebuffer, px, py, tx, ty int) {
	fb.FillRect(px, py, TileSize, TileSize, ColGrassMid)
	h := tileHash(tx, ty)
	// Subtle grass texture flecks
	for i := 0; i < 4; i++ {
		ox := (h >> (i * 3)) & 7
		oy := (h >> (i*3 + 2)) & 7
		if i%2 == 0 {
			fb.SetPixel(px+ox, py+oy, ColGrassLight)
		} else {
			fb.SetPixel(px+ox, py+oy, ColGrassDark)
		}
	}
	// Occasional wildflower speck
	if h%13 == 0 {
		fb.SetPixel(px+3, py+4, ColCream)
		fb.SetPixel(px+4, py+4, ColGoldBright)
	}
}

// DrawRoadTile renders an 8x8 medieval cobble/dirt road with 4-way auto-tiling grass borders.
func DrawRoadTile(fb *Framebuffer, px, py, tx, ty int, tm *game.TileMap) {
	fb.FillRect(px, py, TileSize, TileSize, ColDirtMid)
	h := tileHash(tx, ty)
	// Cobblestone highlights (top-left lit) and shadows (bottom-right)
	for sy := 0; sy < TileSize; sy += 4 {
		offset := (sy / 4) * 2
		for sx := 0; sx < TileSize; sx += 4 {
			cx := (sx + offset) % TileSize
			fb.SetPixel(px+cx, py+sy, ColDirtLight)
			fb.SetPixel(px+(cx+1)%TileSize, py+sy, ColStoneLight)
			fb.SetPixel(px+(cx+2)%TileSize, py+sy+2, ColStoneDark)
		}
	}
	if h%3 == 0 {
		fb.SetPixel(px+(h%6)+1, py+((h/7)%6)+1, ColStoneMid)
	}

	// Auto-tile soft grass edges where adjacent tile is grass/tree
	if isGrassLike(tileAt(tm, tx, ty-1)) {
		for sx := 0; sx < TileSize; sx++ {
			if (sx+h)%3 != 0 {
				fb.SetPixel(px+sx, py, ColGrassDark)
			}
		}
	}
	if isGrassLike(tileAt(tm, tx, ty+1)) {
		for sx := 0; sx < TileSize; sx++ {
			if (sx+h)%3 != 0 {
				fb.SetPixel(px+sx, py+TileSize-1, ColGrassDeep)
			}
		}
	}
	if isGrassLike(tileAt(tm, tx-1, ty)) {
		for sy := 0; sy < TileSize; sy++ {
			if (sy+h)%3 != 0 {
				fb.SetPixel(px, py+sy, ColGrassDark)
			}
		}
	}
	if isGrassLike(tileAt(tm, tx+1, ty)) {
		for sy := 0; sy < TileSize; sy++ {
			if (sy+h)%3 != 0 {
				fb.SetPixel(px+TileSize-1, py+sy, ColGrassDeep)
			}
		}
	}
}

// DrawWaterTile renders an 8x8 animated water tile with shoreline auto-tiling.
func DrawWaterTile(fb *Framebuffer, px, py, tx, ty, animFrame int, tm *game.TileMap) {
	fb.FillRect(px, py, TileSize, TileSize, ColWaterMid)
	// Animated ripple bands
	shift := (animFrame + tx) % 4
	fb.SetPixel(px+shift, py+2, ColWaterLight)
	fb.SetPixel(px+(shift+1)%TileSize, py+2, ColWaterLight)
	fb.SetPixel(px+(shift+3)%TileSize, py+5, ColWaterLight)
	fb.SetPixel(px+(shift+4)%TileSize, py+5, ColWaterDark)
	fb.SetPixel(px+(shift+2)%TileSize, py+6, ColWaterDark)

	// Shoreline auto-tiling
	if tileAt(tm, tx, ty-1) != '~' {
		fb.FillRect(px, py, TileSize, 1, ColDirtLight)
		fb.FillRect(px, py+1, TileSize, 1, ColWaterDark)
	}
	if tileAt(tm, tx, ty+1) != '~' {
		fb.FillRect(px, py+TileSize-1, TileSize, 1, ColDirtMid)
	}
}

// DrawWallTile renders an 8x8 medieval stone rampart wall (top-left lit bricks).
func DrawWallTile(fb *Framebuffer, px, py, tx, ty int) {
	// Crenellation top + mortar face
	fb.FillRect(px, py, TileSize, TileSize, ColStoneDark)
	// Top highlight ledge
	fb.FillRect(px, py, TileSize, 2, ColStoneLight)
	fb.SetPixel(px+3, py, ColStoneMid)
	fb.SetPixel(px+7, py, ColStoneMid)
	// Brick rows
	fb.FillRect(px, py+2, 3, 2, ColStoneMid)
	fb.FillRect(px+4, py+2, 3, 2, ColStoneMid)
	fb.FillRect(px+1, py+5, 3, 2, ColStoneMid)
	fb.FillRect(px+5, py+5, 3, 2, ColStoneMid)
	// Bottom base shadow
	fb.FillRect(px, py+7, TileSize, 1, ColInk)
}

// DrawTree renders a 3/4 top-down medieval oak tree (12x14 px) anchored on tile (px, py).
func DrawTree(fb *Framebuffer, px, py int) {
	// Ground contact shadow
	fb.DrawContactShadow(px+4, py+6, 5, 2)
	// Trunk
	fb.FillRect(px+2, py+1, 4, 6, ColWoodDark)
	fb.FillRect(px+3, py+1, 2, 5, ColWoodMid)
	// Canopy (top-left lit, bottom-right shaded, warm ink outline)
	cx, cy := px+4, py-2
	for dy := -5; dy <= 4; dy++ {
		for dx := -5; dx <= 5; dx++ {
			d2 := dx*dx + dy*dy
			if d2 > 26 {
				continue
			}
			var c color.RGBA
			switch {
			case d2 >= 21:
				c = ColInk
			case dx+dy < -2:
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

// DrawForage renders a glowing wild herb / mineral cluster on an 8x8 tile.
func DrawForage(fb *Framebuffer, px, py int) {
	fb.DrawContactShadow(px+4, py+6, 3, 1)
	fb.FillRect(px+2, py+3, 4, 3, ColGrassDeep)
	fb.SetPixel(px+2, py+2, ColGrassLight)
	fb.SetPixel(px+5, py+2, ColGrassLight)
	fb.SetPixel(px+3, py+1, ColArcane)
	fb.SetPixel(px+4, py+2, ColGoldBright)
}

// DrawChest renders a gold-banded medieval treasure chest on an 8x8 tile.
func DrawChest(fb *Framebuffer, px, py int) {
	fb.DrawContactShadow(px+4, py+6, 4, 1)
	fb.FillRect(px+1, py+1, 6, 5, ColInk)
	fb.FillRect(px+2, py+2, 4, 3, ColWoodMid)
	fb.FillRect(px+2, py+2, 4, 1, ColWoodLight)
	// Gold bands & lock
	fb.FillRect(px+1, py+3, 6, 1, ColGoldDark)
	fb.SetPixel(px+3, py+3, ColGoldBright)
	fb.SetPixel(px+4, py+3, ColGoldBright)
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
