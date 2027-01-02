package ui

// DrawDiagonalWallTile draws a legacy 8x8 fallback diagonal wall overlay
// (D1 non-HD path) onto the already-drawn ground tile. Corners stay ground-
// colored; only the 45-degree stone band is painted.
func DrawDiagonalWallTile(fb *Framebuffer, px, py int, slash bool) {
	for y := 0; y < TileSize; y++ {
		for x := 0; x < TileSize; x++ {
			var s int
			if slash {
				d := x + y - (TileSize - 1)
				if d < -2 || d > 2 {
					continue
				}
				s = d + 2 // 0 = upper/NW edge, 4 = lower/SE edge
			} else {
				d := x - y
				if d < -2 || d > 2 {
					continue
				}
				s = 2 - d // 0 = upper/NE edge, 4 = lower/SW edge
			}
			var c = ColStoneMid
			switch s {
			case 0:
				c = ColCobbleHi
			case 1:
				c = ColStoneLight
			case 2:
				c = ColStoneMid
			case 3:
				c = ColStoneDark
			default:
				c = ColInk
			}
			fb.SetPixel(px+x, py+y, c)
		}
	}
}
