package gfx

import (
	"image"
	"image/color"
	"math"

	"github.com/silverogic/consolord/internal/game"
)

// ---------------------------------------------------------------------------
// Chapel interior (29x19 apse + dais + steps + nave)
// ---------------------------------------------------------------------------

// chapelTileAt returns the tile rune at (x,y), or 0 outside the map.
func chapelTileAt(tm *game.TileMap, x, y int) rune {
	if tm == nil || y < 0 || y >= tm.Height || y >= len(tm.Tiles) || x < 0 || x >= len(tm.Tiles[y]) {
		return 0
	}
	return tm.Tiles[y][x]
}

func isChapelWallAt(tm *game.TileMap, x, y int) bool {
	return chapelTileAt(tm, x, y) == '#'
}

// chapelCenterTile returns the centre column (x=14 for the 29-wide map).
func chapelCenterTile(tm *game.TileMap) int {
	if tm == nil || tm.Width <= 0 {
		return 0
	}
	return tm.Width / 2
}

// chapelMarkerRow finds the first (top) or last (bottom) row containing ch.
func chapelMarkerRow(tm *game.TileMap, ch rune, first bool) (int, bool) {
	if tm == nil {
		return 0, false
	}
	found := -1
	for y := 0; y < tm.Height && y < len(tm.Tiles); y++ {
		for _, c := range tm.Tiles[y] {
			if c == ch {
				found = y
				break
			}
		}
		if found >= 0 && first {
			return found, true
		}
	}
	if found >= 0 {
		return found, true
	}
	return 0, false
}

func chapelMarkerRowRange(tm *game.TileMap, ch rune) (int, int, bool) {
	if tm == nil {
		return 0, 0, false
	}
	minY, maxY := -1, -1
	for y := 0; y < tm.Height && y < len(tm.Tiles); y++ {
		for _, c := range tm.Tiles[y] {
			if c == ch {
				if minY < 0 {
					minY = y
				}
				maxY = y
				break
			}
		}
	}
	if minY < 0 {
		return 0, 0, false
	}
	return minY, maxY, true
}

// chapelSconceRows derives the side-wall candle rows from the map: steps row,
// middle pew row, and the row just below the entrance fonts.
func chapelSconceRows(tm *game.TileMap) map[int]bool {
	rows := map[int]bool{}
	if r, ok := chapelMarkerRow(tm, 'S', true); ok {
		rows[r] = true
	}
	if lo, hi, ok := chapelMarkerRowRange(tm, 'p'); ok {
		rows[(lo+hi)/2] = true
	}
	if r, ok := chapelMarkerRow(tm, 'f', true); ok {
		rows[r+1] = true
	}
	return rows
}

type chapelWallKind int

const (
	chapelWallMass chapelWallKind = iota
	chapelWallNorth
	chapelWallSide
	chapelWallSouth
)

// chapelWallKindAt classifies a wall tile by its open neighbours so the apse
// silhouette is derived from the map instead of hardcoded rows.
func chapelWallKindAt(tm *game.TileMap, tx, ty int) chapelWallKind {
	if ty+1 < tm.Height && !isChapelWallAt(tm, tx, ty+1) {
		return chapelWallNorth
	}
	if ty > 0 && !isChapelWallAt(tm, tx, ty-1) {
		return chapelWallSouth
	}
	if tx > 0 && !isChapelWallAt(tm, tx-1, ty) {
		return chapelWallSide
	}
	if tx+1 < tm.Width && !isChapelWallAt(tm, tx+1, ty) {
		return chapelWallSide
	}
	return chapelWallMass
}

func isChapelDaisTile(tm *game.TileMap, x, y int) bool {
	ch := chapelTileAt(tm, x, y)
	return ch == 'D' || ch == 'B' || ch == 'T'
}

func drawChapelTile(img *image.RGBA, tm *game.TileMap, tx, ty int, ch rune, ox, oy int) {
	switch ch {
	case '#':
		switch chapelWallKindAt(tm, tx, ty) {
		case chapelWallNorth:
			drawChapelNorthWall(img, tm, tx, ty, ox, oy)
		case chapelWallMass:
			drawChapelWallMass(img, tx, ty, ox, oy)
		default:
			drawChapelSideWall(img, tm, tx, ty, ox, oy)
		}
	case '<':
		drawChapelExit(img, tm, tx, ty, ox, oy)
	case 'D', 'B', 'T':
		drawChapelDaisTile(img, tm, tx, ty, ox, oy)
	case 'S':
		drawChapelStepsTile(img, tm, tx, ty, ox, oy)
	default:
		drawChapelFloor(img, tm, tx, ty, ox, oy)
	}
}

// drawChapelWallMass paints the thick interior masonry of the apse shoulders
// (wall tiles without an open face neighbour).
func drawChapelWallMass(img *image.RGBA, tx, ty, ox, oy int) {
	base := blendToward(colWallShadow, colIntCoolDark, 0.42)
	fillRectRGBA(img, ox, oy, HDTilePx, HDTilePx, base)
	for course := 0; course < 4; course++ {
		cy := oy + course*8
		var splits []int
		if course%2 == 0 {
			splits = []int{0, 11, 22, 32}
		} else {
			splits = []int{0, 6, 17, 27, 32}
		}
		for i := 0; i < len(splits)-1; i++ {
			bx := ox + splits[i]
			bw := splits[i+1] - splits[i]
			if i < len(splits)-2 {
				bw--
			}
			drawStoneBlock(img, bx, cy, bw, 7, tx*31+course*7+i, false, true)
		}
	}
	// Shade the mass a step darker than the dressed wall faces.
	for py := 0; py < HDTilePx; py++ {
		for px := 0; px < HDTilePx; px++ {
			c := img.RGBAAt(ox+px, oy+py)
			img.SetRGBA(ox+px, oy+py, blendToward(c, colIntCoolDark, 0.30))
		}
	}
	fillRectRGBA(img, ox, oy, HDTilePx, 1, blendToward(base, colWallDeep, 0.55))
	fillRectRGBA(img, ox, oy+HDTilePx-1, HDTilePx, 1, blendToward(base, colWallDeep, 0.62))
	fillRectRGBA(img, ox, oy, 1, HDTilePx, blendToward(base, colWallDeep, 0.42))
	fillRectRGBA(img, ox+HDTilePx-1, oy, 1, HDTilePx, blendToward(base, colWallDeep, 0.58))
}

// drawChapelNorthWall paints coursed ashlar wall faces that open toward the
// south (apse crown, splayed apse sides, nave north wall) with map-derived
// rose window, lancets, pilasters, banners and saint niches.
func drawChapelNorthWall(img *image.RGBA, tm *game.TileMap, tx, ty, ox, oy int) {
	fillRectRGBA(img, ox, oy, HDTilePx, HDTilePx, colWallMortar)
	// Four 8px ashlar courses, staggered like the exterior wall.
	for course := 0; course < 4; course++ {
		cy := oy + course*8
		var splits []int
		if course%2 == 0 {
			splits = []int{0, 11, 22, 32}
		} else {
			splits = []int{0, 6, 17, 27, 32}
		}
		for i := 0; i < len(splits)-1; i++ {
			bx := ox + splits[i]
			bw := splits[i+1] - splits[i]
			if i < len(splits)-2 {
				bw--
			}
			drawStoneBlock(img, bx, cy, bw, 7, tx*31+course*7+i, course == 0, false)
		}
	}
	cx := chapelCenterTile(tm)
	if ty == 0 {
		switch {
		case tx >= cx-1 && tx <= cx+1:
			drawChapelRoseSegment(img, ox, oy, tx-cx)
		case tx == cx-3 || tx == cx+3:
			drawChapelLancet(img, ox, oy)
		case tx == cx-2 || tx == cx+2:
			drawChapelPilaster(img, ox, oy)
		}
	} else {
		switch {
		case ty == 3 && (tx == cx-9 || tx == cx+9):
			drawChapelBanner(img, ox, oy)
		case ty == 3 && (tx == cx-12 || tx == cx+12):
			drawChapelNicheStatue(img, ox, oy)
		case (ty == 3 && (tx == cx-13 || tx == cx+13)) ||
			(ty == 2 && (tx == cx-6 || tx == cx+6)):
			drawChapelPilaster(img, ox, oy)
		}
	}
	// Wall-base shadow onto floor.
	for i := 0; i < HDTilePx; i++ {
		setPx(img, ox+i, oy+HDTilePx-1, color.RGBA{0x14, 0x0E, 0x0A, 140})
		setPx(img, ox+i, oy+HDTilePx-2, color.RGBA{0x14, 0x0E, 0x0A, 70})
	}
}

func drawChapelPilaster(img *image.RGBA, ox, oy int) {
	// Shadow cast to the right of the pier.
	for y := oy + 4; y < oy+HDTilePx; y++ {
		setPx(img, ox+23, y, blendToward(img.RGBAAt(ox+23, y), colWallDeep, 0.45))
	}
	// Capital + fluted shaft + base.
	fillRectRGBA(img, ox+10, oy+2, 12, 4, colWallLight)
	fillRectRGBA(img, ox+10, oy+2, 12, 1, colWallCap)
	fillRectRGBA(img, ox+10, oy+5, 12, 1, colWallShadow)
	fillRectRGBA(img, ox+11, oy+6, 10, 20, colWallLight)
	fillRectRGBA(img, ox+11, oy+6, 1, 20, colWallHi)
	fillRectRGBA(img, ox+20, oy+6, 1, 20, colWallShadow)
	fillRectRGBA(img, ox+14, oy+7, 1, 18, colWallShadow)
	fillRectRGBA(img, ox+17, oy+7, 1, 18, colWallShadow)
	for y := oy + 9; y < oy+24; y += 5 {
		fillRectRGBA(img, ox+12, y, 8, 1, colWallMortar)
	}
	fillRectRGBA(img, ox+9, oy+26, 14, 5, colWallMid)
	fillRectRGBA(img, ox+9, oy+26, 14, 1, colWallCap)
	fillRectRGBA(img, ox+9, oy+30, 14, 1, colWallDeep)
}

// drawChapelRoseSegment draws the 3-tile stained-glass composition on the
// apse crown wall: a central rose oculus flanked by two vertical glass panels.
// dx is the tile offset from the centre column (-1, 0, +1).
func drawChapelRoseSegment(img *image.RGBA, ox, oy, dx int) {
	if dx == 0 {
		for py := 0; py < HDTilePx; py++ {
			for px := 0; px < HDTilePx; px++ {
				gx := float64(px - 16)
				gy := float64(py - 16)
				r := math.Hypot(gx, gy)
				if r > 15.5 {
					continue
				}
				var c color.RGBA
				switch {
				case r > 12.4:
					c = colWallMid
					if gy < -4 {
						c = colWallLight
					}
					if gy > 8 {
						c = colWallShadow
					}
					if r > 14.4 {
						c = colWallCap
					}
				case r > 11.3:
					c = colIntInk
				default:
					ang := math.Atan2(gy, gx) + math.Pi
					sector := int(ang/(2*math.Pi)*8) % 8
					petals := []color.RGBA{
						colIntBlue, colIntGold, colIntCrimson, colIntRose,
						colIntBlue, colIntCandle, colIntCrimson, colIntGold,
					}
					c = petals[sector]
					fr := ang / (2 * math.Pi) * 8
					frac := fr - math.Floor(fr)
					if frac < 0.08 || frac > 0.92 {
						c = colIntInk
					}
					if r > 9.4 && r < 10.6 {
						c = colIntInk
					}
					if r < 3.4 {
						c = colIntGold
						if r < 1.5 {
							c = colIntCandle
						}
					}
					if (math.Abs(gx) < 0.7 || math.Abs(gy) < 0.7) && r > 3.6 && r < 10.2 {
						c = colIntInk
					}
					if r > 4.2 && r < 8.8 && (sector == 1 || sector == 3) && int(r)%2 == 0 {
						c = blendToward(c, colIntCandle, 0.30)
					}
				}
				setPx(img, ox+px, oy+py, c)
			}
		}
		// Stone sill beneath the oculus.
		fillRectRGBA(img, ox+2, oy+29, 28, 2, colWallShadow)
		fillRectRGBA(img, ox+4, oy+29, 24, 1, colWallCap)
		return
	}
	// Flanking narrow pointed glass panels.
	left := dx < 0
	// Stone surround with pointed arch top.
	for y := 0; y < 26; y++ {
		w := 16
		if y < 5 {
			w = 16 - (5-y)*2
		}
		x0 := 16 - w/2
		fillRectRGBA(img, ox+x0, oy+3+y, w, 1, colWallLight)
		if y < 5 {
			fillRectRGBA(img, ox+x0, oy+3+y, 1, 1, colWallCap)
		}
	}
	fillRectRGBA(img, ox+2, oy+28, 28, 2, colWallShadow)
	fillRectRGBA(img, ox+5, oy+28, 22, 1, colWallCap)
	// Recessed glass.
	for y := 6; y < 27; y++ {
		w := 12
		if y < 10 {
			w = 12 - (10-y)*2
		}
		x0 := 16 - w/2
		fillRectRGBA(img, ox+x0, oy+y, w, 1, colIntInk)
		if w >= 4 {
			fillRectRGBA(img, ox+x0+1, oy+y, w-2, 1, colIntGoldDark)
		}
	}
	// Coloured panes: cobalt on the outer edge, gold centre, crimson inner.
	outer, inner := colIntBlue, colIntCrimson
	if !left {
		outer, inner = inner, outer
	}
	fillRectRGBA(img, ox+11, oy+12, 3, 14, outer)
	fillRectRGBA(img, ox+14, oy+9, 4, 17, colIntGold)
	fillRectRGBA(img, ox+18, oy+12, 3, 14, inner)
	fillRectRGBA(img, ox+11, oy+9, 3, 3, blendToward(outer, colIntCandle, 0.25))
	fillRectRGBA(img, ox+18, oy+9, 3, 3, blendToward(inner, colIntRose, 0.25))
	// Lead lines and bright cores.
	fillRectRGBA(img, ox+14, oy+10, 1, 16, colIntInk)
	fillRectRGBA(img, ox+17, oy+10, 1, 16, colIntInk)
	for _, ly := range []int{15, 20, 24} {
		fillRectRGBA(img, ox+11, oy+ly, 10, 1, colIntInk)
	}
	setPx(img, ox+15, oy+13, colIntCandle)
	setPx(img, ox+12, oy+18, colIntRose)
	setPx(img, ox+19, oy+21, colIntGold)
}

func drawChapelLancet(img *image.RGBA, ox, oy int) {
	wx, wy := ox+9, oy+3
	// Stone jambs + projecting sill.
	fillRectRGBA(img, ox+5, oy+7, 2, 18, colWallLight)
	fillRectRGBA(img, ox+5, oy+7, 1, 18, colWallCap)
	fillRectRGBA(img, ox+25, oy+7, 2, 18, colWallShadow)
	fillRectRGBA(img, ox+25, oy+7, 1, 18, colWallDeep)
	fillRectRGBA(img, ox+4, oy+25, 24, 3, colWallMid)
	fillRectRGBA(img, ox+4, oy+25, 24, 1, colWallCap)
	fillRectRGBA(img, ox+4, oy+27, 24, 1, colWallDeep)

	// Pointed arch frame.
	fillRectRGBA(img, wx-2, wy, 18, 22, colIntInk)
	fillRectRGBA(img, wx-1, wy+4, 16, 18, colIntGoldDark)
	// Lancet panes: cobalt left, gold centre, crimson right.
	fillRectRGBA(img, wx+1, wy+6, 4, 14, colIntBlue)
	fillRectRGBA(img, wx+5, wy+4, 4, 16, colIntGold)
	fillRectRGBA(img, wx+9, wy+6, 4, 14, colIntCrimson)
	// Arch head.
	for y := 0; y < 5; y++ {
		for x := 0; x < 14; x++ {
			d := float64(x-6)*float64(x-6)/36.0 + float64(5-y)*float64(5-y)/9.0
			if d <= 1.0 {
				c := colIntBlue
				if x >= 8 {
					c = colIntCrimson
				} else if x >= 4 && x < 8 {
					c = colIntGold
				}
				if y == 0 && d > 0.8 {
					c = colIntInk
				}
				setPx(img, wx+x, wy+y, c)
			}
		}
	}
	// Lead lines, coloured mosaic panes and bright cores.
	fillRectRGBA(img, wx+6, wy+2, 2, 20, colIntInk)
	fillRectRGBA(img, wx+1, wy+13, 4, 1, colIntBlueDeep)
	fillRectRGBA(img, wx+5, wy+12, 4, 1, colIntInk)
	fillRectRGBA(img, wx+9, wy+9, 4, 1, colIntCrimsonDk)
	fillRectRGBA(img, wx+9, wy+16, 2, 2, colIntRose)
	setPx(img, wx+3, wy+8, colIntBlueDeep)
	setPx(img, wx+8, wy+6, colIntCandle)
	setPx(img, wx+11, wy+12, colIntRose)
	setPx(img, wx+2, wy+17, colIntGold)
	setPx(img, wx+7, wy+20, colIntGoldDark)
}

func drawChapelBanner(img *image.RGBA, ox, oy int) {
	// Iron rod with brass finials.
	fillRectRGBA(img, ox+6, oy+4, 20, 2, colIronDark)
	fillRectRGBA(img, ox+6, oy+4, 20, 1, colIronHi)
	setPx(img, ox+5, oy+4, colBrass)
	setPx(img, ox+26, oy+4, colBrass)
	setPx(img, ox+5, oy+5, colBrass)
	setPx(img, ox+26, oy+5, colBrass)
	// Crimson cloth with darker folds and gold border.
	fillRectRGBA(img, ox+9, oy+6, 14, 19, colIntCrimsonDk)
	fillRectRGBA(img, ox+10, oy+6, 12, 17, colIntCrimson)
	for i, fx := range []int{13, 17, 20} {
		fillRectRGBA(img, ox+fx, oy+7, 1, 15, blendToward(colIntCrimson, colIntCrimsonDk, 0.45))
		if i == 1 {
			fillRectRGBA(img, ox+fx, oy+7, 1, 15, blendToward(colIntCrimson, colIntGoldDark, 0.20))
		}
	}
	fillRectRGBA(img, ox+10, oy+6, 12, 1, colIntGold)
	fillRectRGBA(img, ox+10, oy+6, 1, 17, colIntGoldDark)
	fillRectRGBA(img, ox+21, oy+6, 1, 17, colIntGoldDark)
	// Gold cross emblem.
	fillRectRGBA(img, ox+15, oy+10, 2, 10, colIntGold)
	fillRectRGBA(img, ox+12, oy+13, 8, 2, colIntGold)
	setPx(img, ox+15, oy+10, colIntCandle)
	// Swallowtail bottom.
	for i := 0; i < 3; i++ {
		fillRectRGBA(img, ox+10, oy+23+i, 5-i, 1, colIntCrimson)
		fillRectRGBA(img, ox+17+i, oy+23+i, 5-i, 1, colIntCrimson)
	}
	// Soft shadow below rod.
	fillRectRGBA(img, ox+9, oy+6, 14, 1, colIntInk)
	fillRectRGBA(img, ox+9, oy+25, 14, 1, colIntCrimsonDk)
}

func drawChapelNicheStatue(img *image.RGBA, ox, oy int) {
	// Pointed stone niche.
	for y := 0; y < 20; y++ {
		half := 7
		if y < 5 {
			half = 3 + y
		}
		setPx(img, ox+16-half, oy+5+y, colWallDeep)
		setPx(img, ox+16+half, oy+5+y, colWallDeep)
		for x := 16 - half + 1; x < 16+half; x++ {
			setPx(img, ox+x, oy+5+y, blendToward(colWallShadow, colIntCoolDark, 0.35))
		}
	}
	// Saint figure: head/halo, robe, folded hands.
	fillRectRGBA(img, ox+14, oy+9, 5, 5, colWallLight)
	fillRectRGBA(img, ox+15, oy+10, 3, 3, colWallCap)
	setPx(img, ox+16, oy+10, colWallHi)
	fillRectRGBA(img, ox+13, oy+7, 7, 1, colIntGoldDark)
	setPx(img, ox+16, oy+6, colIntGold)
	fillRectRGBA(img, ox+13, oy+14, 7, 9, colWallLight)
	fillRectRGBA(img, ox+13, oy+14, 1, 9, colWallHi)
	fillRectRGBA(img, ox+19, oy+14, 1, 9, colWallShadow)
	fillRectRGBA(img, ox+15, oy+17, 3, 3, colWallMid)
	// Pedestal.
	fillRectRGBA(img, ox+11, oy+23, 11, 3, colWallMid)
	fillRectRGBA(img, ox+11, oy+23, 11, 1, colWallCap)
	fillRectRGBA(img, ox+12, oy+26, 9, 3, colWallShadow)
	fillRectRGBA(img, ox+12, oy+28, 9, 1, colWallDeep)
}

func drawChapelSideWall(img *image.RGBA, tm *game.TileMap, tx, ty, ox, oy int) {
	fillRectRGBA(img, ox, oy, HDTilePx, HDTilePx, colWallShadow)
	fillRectRGBA(img, ox, oy, HDTilePx, 3, colIntInk)
	// Dressed stone blocks with mortar joints.
	for course := 0; course < 4; course++ {
		cy := oy + 3 + course*7
		if cy+7 > oy+HDTilePx {
			break
		}
		drawStoneBlock(img, ox+1, cy, HDTilePx-2, 6, tx*17+course*5+ty*3, course == 0, course == 3)
	}
	fillRectRGBA(img, ox, oy+HDTilePx-4, HDTilePx, 4, colWallDeep)
	fillRectRGBA(img, ox, oy+HDTilePx-4, HDTilePx, 1, colIntInk)
	fillRectRGBA(img, ox, oy+HDTilePx-3, HDTilePx, 1, colWallMid)
	// Wall sconces only on the long side walls, on rows derived from the map.
	if tm != nil && (tx == 0 || tx == tm.Width-1) && chapelSconceRows(tm)[ty] {
		drawWallSconce(img, ox+16, oy+14)
	}
}

// drawChapelFloor paints checkered pale-marble flagstones with soft bevels,
// coherent veining, scuffs and wall-base AO. The apse sanctuary floor is a
// half-step brighter than the nave.
func drawChapelFloor(img *image.RGBA, tm *game.TileMap, tx, ty, ox, oy int) {
	wallAbove := ty > 0 && ty-1 < len(tm.Tiles) && tx < len(tm.Tiles[ty-1]) && tm.Tiles[ty-1][tx] == '#'
	wallLeft := tx > 0 && ty < len(tm.Tiles) && tx-1 < len(tm.Tiles[ty]) && tm.Tiles[ty][tx-1] == '#'
	wallRight := ty < len(tm.Tiles) && tx+1 < len(tm.Tiles[ty]) && tm.Tiles[ty][tx+1] == '#'
	wallBelow := ty+1 < tm.Height && ty+1 < len(tm.Tiles) && tx < len(tm.Tiles[ty+1]) && tm.Tiles[ty+1][tx] == '#'
	check := (tx+ty)%2 == 0
	base := colWallMid
	if check {
		base = colWallLight
	}
	if tileHash(tx*13+1, ty*17+3)%5 == 0 {
		base = blendToward(base, colWallMidWarm, 0.25)
	}
	if daisRow, ok := chapelMarkerRow(tm, 'D', true); ok && ty < daisRow {
		base = blendToward(base, color.RGBA{0xEA, 0xE2, 0xD2, 0xFF}, 0.12)
	}
	seed := tileHash(tx*7+3, ty*11+5)
	for py := 0; py < HDTilePx; py++ {
		for px := 0; px < HDTilePx; px++ {
			c := base
			// Subtle slab bevel.
			if check {
				if py == 1 || px == 1 {
					c = blendToward(c, colWallCap, 0.45)
				}
			} else {
				if py == 1 || px == 1 {
					c = blendToward(c, colWallLight, 0.35)
				}
			}
			if px == HDTilePx-1 || py == HDTilePx-1 {
				c = blendToward(c, colWallShadow, 0.55)
			}
			// Coherent diagonal marble veins instead of noisy speckle.
			if (px*3+py*2+seed%23)%37 == 0 {
				c = blendToward(c, colWallShadow, 0.40)
			} else if (px*2+py*3+seed%19)%41 == 0 {
				if check {
					c = blendToward(c, colWallCap, 0.35)
				} else {
					c = blendToward(c, colWallLight, 0.30)
				}
			}
			// Occasional darker mineral cloud in the slab corner.
			cloud := tileHash(tx*31+px/2, ty*29+py/2) % 73
			if cloud == 0 {
				c = blendToward(c, colWallShadow, 0.25)
			}
			if px == 0 || py == 0 {
				c = colWallShadow
			}
			if px == 1 && py == 0 || py == 1 && px == 0 {
				c = colWallDeep
			}
			// Wall-base ambient occlusion.
			if wallAbove && py < 8 {
				f := float64(8-py) / 8.0 * 0.42
				c = blendToward(c, colIntCoolDark, f)
			}
			if wallLeft && px < 6 {
				f := float64(6-px) / 6.0 * 0.36
				c = blendToward(c, colIntCoolDark, f)
			}
			if wallRight && HDTilePx-1-px < 6 {
				f := float64(6-(HDTilePx-1-px)) / 6.0 * 0.36
				c = blendToward(c, colIntCoolDark, f)
			}
			if wallBelow && py >= HDTilePx-4 {
				f := float64(py-(HDTilePx-5)) / 4.0 * 0.25
				c = blendToward(c, colIntCoolDark, f)
			}
			setPx(img, ox+px, oy+py, c)
		}
	}
	// A few low-contrast worn scuff patches.
	if tileHash(tx*5+2, ty*7+9)%4 == 0 {
		sx := ox + 6 + tileHash(tx, ty+31)%18
		sy := oy + 8 + tileHash(tx+19, ty)%16
		for i := 0; i < 3; i++ {
			c := img.RGBAAt(sx+i, sy)
			img.SetRGBA(sx+i, sy, blendToward(c, colWallShadow, 0.22))
		}
	}
}

// drawChapelDaisTile paints the raised marble dais (D/B/T tiles) with a gold
// trim around its open edges and a 12px stone riser on the south edge.
func drawChapelDaisTile(img *image.RGBA, tm *game.TileMap, tx, ty, ox, oy int) {
	light := color.RGBA{0xEA, 0xE1, 0xCD, 0xFF}
	dark := color.RGBA{0xCF, 0xC3, 0xAA, 0xFF}
	base := light
	if (tx+ty)%2 == 1 {
		base = dark
	}
	seed := tileHash(tx*13+5, ty*17+7)
	for py := 0; py < HDTilePx; py++ {
		for px := 0; px < HDTilePx; px++ {
			c := base
			if (px*3+py*2+seed%19)%43 == 0 {
				c = blendToward(c, colWallShadow, 0.30)
			} else if (px*2+py*3+seed%23)%47 == 0 {
				c = blendToward(c, colWallCap, 0.40)
			}
			if px == 0 || py == 0 {
				c = blendToward(c, colWallShadow, 0.58)
			}
			setPx(img, ox+px, oy+py, c)
		}
	}

	gold, goldDk := colIntGold, colIntGoldDark
	// North edge trim.
	if !isChapelDaisTile(tm, tx, ty-1) {
		fillRectRGBA(img, ox, oy, HDTilePx, 2, goldDk)
		fillRectRGBA(img, ox, oy, HDTilePx, 1, gold)
	}
	// West / east edge trim and side shading.
	if !isChapelDaisTile(tm, tx-1, ty) {
		fillRectRGBA(img, ox, oy, 2, 20, goldDk)
		fillRectRGBA(img, ox, oy, 1, 20, gold)
		fillRectRGBA(img, ox+2, oy, 2, 20, blendToward(base, colWallShadow, 0.45))
	}
	if !isChapelDaisTile(tm, tx+1, ty) {
		fillRectRGBA(img, ox+HDTilePx-2, oy, 2, 20, goldDk)
		fillRectRGBA(img, ox+HDTilePx-1, oy, 1, 20, gold)
		fillRectRGBA(img, ox+HDTilePx-4, oy, 2, 20, blendToward(base, colWallShadow, 0.45))
	}

	// South edge: raised front riser (12px) with a lit lip, gold band,
	// dressed stone courses and a grounding shadow at the base.
	if !isChapelDaisTile(tm, tx, ty+1) {
		ry := oy + HDTilePx - 12
		fillRectRGBA(img, ox, ry, HDTilePx, 12, colWallMid)
		fillRectRGBA(img, ox, ry, HDTilePx, 1, colWallCap)
		fillRectRGBA(img, ox, ry+1, HDTilePx, 2, goldDk)
		fillRectRGBA(img, ox, ry+1, HDTilePx, 1, gold)
		// Stone blocks on the riser face.
		for b := 0; b < 2; b++ {
			bx := ox + 2 + b*15
			drawStoneBlock(img, bx, ry+4, 13, 5, tx*7+b*13+ty, true, false)
		}
		fillRectRGBA(img, ox+15, ry+4, 1, 5, colWallDeep)
		// Contact shadow at the base.
		for px := 0; px < HDTilePx; px++ {
			c := img.RGBAAt(ox+px, ry+9)
			img.SetRGBA(ox+px, ry+9, blendToward(c, colIntCoolDark, 0.35))
			c = img.RGBAAt(ox+px, ry+10)
			img.SetRGBA(ox+px, ry+10, blendToward(c, colIntCoolDark, 0.55))
			c = img.RGBAAt(ox+px, ry+11)
			img.SetRGBA(ox+px, ry+11, blendToward(c, colIntCoolDark, 0.72))
		}
		if !isChapelDaisTile(tm, tx-1, ty) {
			fillRectRGBA(img, ox, ry, 2, 12, blendToward(colWallDeep, colIntCoolDark, 0.35))
		}
		if !isChapelDaisTile(tm, tx+1, ty) {
			fillRectRGBA(img, ox+HDTilePx-2, ry, 2, 12, blendToward(colWallDeep, colIntCoolDark, 0.45))
		}
	}
}

// drawChapelStepsTile paints the three-tread marble stair run below the dais.
func drawChapelStepsTile(img *image.RGBA, tm *game.TileMap, tx, ty, ox, oy int) {
	treads := []color.RGBA{
		{0xE0, 0xD7, 0xC3, 0xFF},
		{0xCD, 0xC2, 0xAB, 0xFF},
		{0xBA, 0xAE, 0x95, 0xFF},
	}
	seed := tileHash(tx*11+3, ty*13+7)
	for py := 0; py < HDTilePx; py++ {
		band := 0
		switch {
		case py >= 22:
			band = 2
		case py >= 11:
			band = 1
		}
		base := treads[band]
		for px := 0; px < HDTilePx; px++ {
			c := base
			if (px*2+py*3+seed%17)%41 == 0 {
				c = blendToward(c, colWallShadow, 0.25)
			}
			// Tread edge shadow + lit lip.
			switch py {
			case 1:
				c = blendToward(c, colIntCoolDark, 0.30)
			case 11:
				c = blendToward(c, colIntCoolDark, 0.48)
			case 12:
				c = blendToward(c, colWallCap, 0.42)
			case 22:
				c = blendToward(c, colIntCoolDark, 0.50)
			case 23:
				c = blendToward(c, colWallCap, 0.32)
			}
			if px == 0 || py == 0 {
				c = colWallShadow
			}
			if py == HDTilePx-1 {
				c = blendToward(c, colIntCoolDark, 0.45)
			}
			setPx(img, ox+px, oy+py, c)
		}
	}
	// Side cheek shading only on the ends of the stair run.
	if chapelTileAt(tm, tx-1, ty) != 'S' {
		fillRectRGBA(img, ox, oy, 2, HDTilePx, blendToward(colWallShadow, colIntCoolDark, 0.30))
		fillRectRGBA(img, ox, oy, 1, HDTilePx, colIntInk)
	}
	if chapelTileAt(tm, tx+1, ty) != 'S' {
		fillRectRGBA(img, ox+HDTilePx-2, oy, 2, HDTilePx, blendToward(colWallShadow, colIntCoolDark, 0.38))
		fillRectRGBA(img, ox+HDTilePx-1, oy, 1, HDTilePx, colIntInk)
	}
}

// drawChapelRunnerArea paints the crimson nave carpet as one continuous
// runner from the entrance to the steps with gold braid borders and a chain
// of gold-bordered lozenges scaled to the runner length.
func drawChapelRunnerArea(img *image.RGBA, tm *game.TileMap, rx0, ry0, rx1, ry1 int) {
	for d := 1; d <= 4; d++ {
		a := float64(5-d) / 4.0 * 0.32
		for x := rx0 - d; x < rx1+d; x++ {
			darkenPixelCool(img, x, ry0-d, a)
			darkenPixelCool(img, x, ry1+d-1, a)
		}
		for y := ry0 - d; y < ry1+d; y++ {
			darkenPixelCool(img, rx0-d, y, a)
			darkenPixelCool(img, rx1+d-1, y, a)
		}
	}
	w, h := rx1-rx0, ry1-ry0
	fillRectRGBA(img, rx0, ry0, w, h, colIntCrimsonDk)
	fillRectRGBA(img, rx0+3, ry0+3, w-6, 2, colIntGoldDark)
	fillRectRGBA(img, rx0+3, ry1-5, w-6, 2, colIntGoldDark)
	fillRectRGBA(img, rx0+3, ry0+3, 2, h-6, colIntGoldDark)
	fillRectRGBA(img, rx1-5, ry0+3, 2, h-6, colIntGoldDark)
	fillRectRGBA(img, rx0+4, ry0+4, w-8, 1, colIntGold)
	fillRectRGBA(img, rx0+4, ry1-5, w-8, 1, colIntGold)
	fillRectRGBA(img, rx0+4, ry0+4, 1, h-8, colIntGold)
	fillRectRGBA(img, rx1-5, ry0+4, 1, h-8, colIntGold)
	fillRectRGBA(img, rx0+7, ry0+7, w-14, h-14, colIntCrimsonDk)
	fx0, fy0 := rx0+11, ry0+11
	fw, fh := w-22, h-22
	fillRectRGBA(img, fx0, fy0, fw, fh, colIntCrimson)
	for y := fy0; y < fy0+fh; y++ {
		for x := fx0; x < fx0+fw; x++ {
			d := (x*2 + y) % 24
			if d == 0 {
				c := img.RGBAAt(x, y)
				img.SetRGBA(x, y, blendToward(c, colIntCrimsonDk, 0.18))
			}
		}
	}
	// Side accent lines inside the field.
	xL, xR := fx0+8, fx0+fw-10
	fillRectRGBA(img, xL, fy0+4, 2, fh-8, colIntGoldDark)
	fillRectRGBA(img, xR, fy0+4, 2, fh-8, colIntGoldDark)
	// Repeating gold-bordered lozenges down the centre, proportional to length.
	cx := (rx0 + rx1) / 2
	n := h / 68
	if n < 3 {
		n = 3
	}
	if n%2 == 0 {
		n++
	}
	margin := 38
	span := float64(h - margin*2)
	centers := make([]int, 0, n)
	for i := 0; i < n; i++ {
		var cy int
		if n == 1 {
			cy = (ry0 + ry1) / 2
		} else {
			cy = ry0 + margin + int(math.Round(span*float64(i)/float64(n-1)))
		}
		centers = append(centers, cy)
	}
	mid := n / 2
	for i, cy := range centers {
		rx, ry := 14, 18
		if i == mid {
			rx, ry = 18, 22
		}
		drawRugDiamond(img, cx, cy, rx, ry, colIntCrimsonDk, colIntGold, colIntCrimson)
		drawRugDiamond(img, cx, cy, rx/2, ry/2, colIntCrimson, colIntGoldDark, colIntCrimsonDk)
		fillRectRGBA(img, cx-1, cy-1, 3, 3, colIntGold)
		// Little gold side dots.
		for _, sx := range []int{xL - 6, xR + 8} {
			fillRectRGBA(img, sx, cy-1, 2, 2, colIntGoldDark)
		}
	}
	// Gold corner crosses.
	for _, cx0 := range []int{fx0 + 3, fx0 + fw - 8} {
		for _, cy0 := range []int{fy0 + 3, fy0 + fh - 8} {
			fillRectRGBA(img, cx0+2, cy0, 1, 5, colIntGold)
			fillRectRGBA(img, cx0, cy0+2, 5, 1, colIntGold)
		}
	}
}

func darkenPixelCool(img *image.RGBA, x, y int, amount float64) {
	if amount <= 0 || !image.Pt(x, y).In(img.Bounds()) {
		return
	}
	c := img.RGBAAt(x, y)
	img.SetRGBA(x, y, blendToward(c, colIntCoolDark, amount))
}

// drawChapelExit mirrors drawTavernExit with a stone surround and voussoirs.
func drawChapelExit(img *image.RGBA, tm *game.TileMap, tx, ty, ox, oy int) {
	x0, x1 := tx, tx
	for x0 > 0 && tm.Tiles[ty][x0-1] == '<' {
		x0--
	}
	for x1+1 < len(tm.Tiles[ty]) && tm.Tiles[ty][x1+1] == '<' {
		x1++
	}
	width := x1 - x0 + 1
	role := tx - x0

	if role != width/2 {
		drawChapelSideWall(img, tm, tx, ty, ox, oy)
		fillRectRGBA(img, ox, oy+HDTilePx-8, HDTilePx, 8, colWallDeep)
		fillRectRGBA(img, ox+2, oy+HDTilePx-8, HDTilePx-4, 2, colWallShadow)
		return
	}

	fillRectRGBA(img, ox, oy, HDTilePx, HDTilePx, colWallDeep)
	// Stone arched doorway recess.
	for y := 0; y < HDTilePx; y++ {
		for x := 0; x < HDTilePx; x++ {
			inOpen := false
			if y >= 6 {
				inOpen = x >= 6 && x <= 25
			} else {
				dx := float64(x) - 15.5
				dy := float64(6 - y)
				inOpen = dx*dx/90+dy*dy/12 <= 1.0 && x >= 6 && x <= 25
			}
			if inOpen {
				setPx(img, ox+x, oy+y, color.RGBA{0x10, 0x0C, 0x0A, uint8(30 + y)})
			}
		}
	}
	// Stone arch surround with alternating voussoir blocks.
	fillRectRGBA(img, ox+4, oy+2, 4, HDTilePx-2, colWallMid)
	fillRectRGBA(img, ox+HDTilePx-8, oy+2, 4, HDTilePx-2, colWallMid)
	fillRectRGBA(img, ox+4, oy, HDTilePx-8, 4, colWallMid)
	for y := 2; y < HDTilePx; y += 6 {
		fillRectRGBA(img, ox+4, oy+y, 4, 1, colWallShadow)
		fillRectRGBA(img, ox+HDTilePx-8, oy+y, 4, 1, colWallShadow)
	}
	fillRectRGBA(img, ox+5, oy+2, 1, HDTilePx-4, colWallHi)
	fillRectRGBA(img, ox+HDTilePx-6, oy+2, 1, HDTilePx-4, colWallShadow)
	// Arch curve accent + keystone.
	for y := 0; y < 6; y++ {
		for x := 0; x < HDTilePx; x++ {
			dx := (float64(x) - 15.5) / 10.0
			dy := float64(6-y) / 6.0
			if math.Abs(dx*dx+dy*dy-1.0) < 0.12 {
				setPx(img, ox+x, oy+y, colWallInk)
			}
		}
	}
	fillRectRGBA(img, ox+14, oy, 4, 3, colWallLight)
	setPx(img, ox+15, oy+1, colWallHi)
	// Oak door leaf: vertical planks, iron straps, ring handle.
	for x := 7; x <= 24; x++ {
		c := colOakMid
		if x%6 == 0 {
			c = colOakDark
		} else if x%6 == 3 {
			c = colOakLight
		}
		for y := 7; y <= HDTilePx-4; y++ {
			pc := c
			if y == 7 || y == HDTilePx-4 {
				pc = colOakInk
			}
			setPx(img, ox+x, oy+y, pc)
		}
	}
	fillRectRGBA(img, ox+7, oy+12, 18, 2, colIronDark)
	fillRectRGBA(img, ox+7, oy+12, 18, 1, colIronHi)
	fillRectRGBA(img, ox+7, oy+22, 18, 2, colIronDark)
	fillRectRGBA(img, ox+7, oy+22, 18, 1, colIronMid)
	setPx(img, ox+21, oy+16, colBrass)
	setPx(img, ox+21, oy+17, colIronDark)
	// Stone step at threshold.
	fillRectRGBA(img, ox, oy+HDTilePx-3, HDTilePx, 3, colWallMid)
	fillRectRGBA(img, ox, oy+HDTilePx-3, HDTilePx, 1, colWallCap)
}
