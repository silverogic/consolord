package gfx

import (
	"image"
	"image/color"
	"math"

	"github.com/silverogic/consolord/internal/game"
)

// HD interior palette — extends the wall/door limestone + oak ramps
// (colWall*/colOak*) with plaster, crimson runner, and stained-glass hues so
// tavern and chapel interiors share the exterior HD art direction.
var (
	colIntInk       = color.RGBA{0x23, 0x1B, 0x17, 0xFF}
	colIntPlaster   = color.RGBA{0xD6, 0xC8, 0xB0, 0xFF}
	colIntPlasterSh = color.RGBA{0xAC, 0x9C, 0x84, 0xFF}
	colIntWoodDark  = color.RGBA{0x3A, 0x24, 0x18, 0xFF}
	colIntWoodMid   = color.RGBA{0x6E, 0x45, 0x2A, 0xFF}
	colIntWoodLight = color.RGBA{0xA8, 0x74, 0x46, 0xFF}
	colIntWoodHi    = color.RGBA{0xD4, 0xA5, 0x6A, 0xFF}
	colIntCrimson   = color.RGBA{0xB6, 0x3E, 0x42, 0xFF}
	colIntCrimsonDk = color.RGBA{0x74, 0x22, 0x2A, 0xFF}
	colIntGold      = color.RGBA{0xF5, 0xC8, 0x5A, 0xFF}
	colIntGoldDark  = color.RGBA{0xC2, 0x8A, 0x28, 0xFF}
	colIntBlue      = color.RGBA{0x4A, 0x6E, 0xC8, 0xFF}
	colIntBlueDeep  = color.RGBA{0x2E, 0x46, 0x8E, 0xFF}
	colIntRose      = color.RGBA{0xDF, 0x78, 0x88, 0xFF}
)

// interiorGlow is a baked point light inside an interior scene.
type interiorGlow struct {
	x, y   int
	col    color.RGBA
	radius int
	str    float64
}

// RenderHDInteriorRGBA renders a complete enterable-building interior
// (tavern or chapel) at HDTilePx per tile: themed floors, walls with baked
// window glows, runner rugs, doorway tiles, wall-base AO, and a warm vignette.
// The result is deterministic per map and cached by the caller.
func RenderHDInteriorRGBA(tm *game.TileMap, zone game.ZoneType) *image.RGBA {
	if tm == nil || tm.Width <= 0 || tm.Height <= 0 {
		return image.NewRGBA(image.Rect(0, 0, HDTilePx, HDTilePx))
	}
	w, h := tm.Width*HDTilePx, tm.Height*HDTilePx
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	fillRectRGBA(img, 0, 0, w, h, colIntWoodDark)

	var glows []interiorGlow
	for ty := 0; ty < tm.Height; ty++ {
		for tx := 0; tx < len(tm.Tiles[ty]); tx++ {
			ch := tm.Tiles[ty][tx]
			ox, oy := tx*HDTilePx, ty*HDTilePx
			switch zone {
			case game.ZoneTavern:
				glows = append(glows, drawTavernTile(img, tm, tx, ty, ch, ox, oy)...)
			case game.ZoneChapel:
				glows = append(glows, drawChapelTile(img, tm, tx, ty, ch, ox, oy)...)
			}
		}
	}
	bakeInteriorLighting(img, glows)
	return img
}

// ---------------------------------------------------------------------------
// Tavern interior
// ---------------------------------------------------------------------------

func drawTavernTile(img *image.RGBA, tm *game.TileMap, tx, ty int, ch rune, ox, oy int) []interiorGlow {
	switch ch {
	case '#':
		if ty == 0 {
			return drawTavernNorthWall(img, tx, ox, oy)
		}
		return drawTavernSideWall(img, tx, oy)
	case '<':
		return drawTavernExit(img, tm, tx, ty, ox, oy)
	case 'C':
		drawTavernRug(img, tm, tx, ty, ox, oy)
		return nil
	default:
		drawTavernFloor(img, tm, tx, ty, ox, oy)
		return nil
	}
}

// drawTavernNorthWall paints the half-timbered north wall: warm plaster field,
// stone wainscot, oak posts, and two glowing mullioned windows.
func drawTavernNorthWall(img *image.RGBA, tx, ox, oy int) []interiorGlow {
	// Plaster field with subtle age stains
	fillRectRGBA(img, ox, oy, HDTilePx, HDTilePx, colIntPlaster)
	for i := 0; i < 6; i++ {
		sx := ox + tileHash(tx*7+i, oy+i*13)%HDTilePx
		sy := oy + 2 + tileHash(tx+i*3, i*17+tx)%20
		setPx(img, sx, sy, colIntPlasterSh)
	}
	// Stone wainscot band + ink rail + floor shadow lip
	fillRectRGBA(img, ox, oy+22, HDTilePx, 6, colWallMid)
	for x := ox; x < ox+HDTilePx; x += 8 {
		fillRectRGBA(img, x, oy+22, 1, 6, colWallMortar)
	}
	fillRectRGBA(img, ox, oy+21, HDTilePx, 1, colIntInk)
	for i := 0; i < HDTilePx; i++ {
		setPx(img, ox+i, oy+28, color.RGBA{0x1B, 0x16, 0x24, uint8(120 - i%3*20)})
		if i%2 == 0 {
			setPx(img, ox+i, oy+29, color.RGBA{0x1B, 0x16, 0x24, 90})
		}
	}
	// Oak half-timber posts every third tile
	if tx%3 == 0 {
		fillRectRGBA(img, ox, oy, 8, HDTilePx, colIntWoodDark)
		fillRectRGBA(img, ox+1, oy, 2, HDTilePx, colIntWoodLight)
		fillRectRGBA(img, ox+6, oy, 2, HDTilePx, colIntWoodDark)
	}
	// Warm mullioned windows
	if tx == 6 || tx == 15 {
		wx, wy := ox+8, oy+4
		fillRectRGBA(img, wx-2, wy-2, 20, 18, colIntInk)
		fillRectRGBA(img, wx-1, wy-1, 18, 16, colIntGoldDark)
		for px := 0; px < 4; px++ {
			for py := 0; py < 3; py++ {
				c := colIntGold
				if (px+py)%2 == 0 {
					c = colIntGoldDark
				}
				fillRectRGBA(img, wx+px*4, wy+py*5, 4, 5, c)
			}
		}
		// Mullion cross
		fillRectRGBA(img, wx+7, wy, 2, 16, colIntInk)
		fillRectRGBA(img, wx, wy+7, 16, 2, colIntInk)
		// Bright warm pane cores
		setPx(img, wx+3, wy+3, colIntGold)
		setPx(img, wx+12, wy+11, colIntGold)
		return []interiorGlow{{x: ox + 16, y: oy + 10, col: color.RGBA{0xF5, 0xC8, 0x5A, 0xFF}, radius: 140, str: 0.5}}
	}
	return nil
}

// drawTavernSideWall paints oak timber wainscot side walls.
func drawTavernSideWall(img *image.RGBA, tx, oy int) []interiorGlow {
	fillRectTavernWall(img, tx, oy)
	return nil
}

func fillRectTavernWall(img *image.RGBA, tx, oy int) {
	ox := tx * HDTilePx
	fillRectRGBA(img, ox, oy, HDTilePx, HDTilePx, colIntWoodDark)
	fillRectRGBA(img, ox, oy, HDTilePx, 3, colIntInk)
	fillRectRGBA(img, ox+2, oy+3, HDTilePx-4, HDTilePx-6, colIntWoodMid)
	// Vertical plank seams
	for x := ox + 6; x < ox+HDTilePx; x += 8 {
		fillRectRGBA(img, x, oy+3, 1, HDTilePx-6, colIntWoodDark)
	}
	// Horizontal rail + baseboard
	fillRectRGBA(img, ox, oy+14, HDTilePx, 2, colIntWoodLight)
	fillRectRGBA(img, ox, oy+16, HDTilePx, 1, colIntInk)
	fillRectRGBA(img, ox, oy+HDTilePx-4, HDTilePx, 4, colIntWoodDark)
	fillRectRGBA(img, ox, oy+HDTilePx-5, HDTilePx, 1, colIntInk)
}

// drawTavernFloor paints staggered oak floorboards with wall-base AO.
func drawTavernFloor(img *image.RGBA, tm *game.TileMap, tx, ty, ox, oy int) {
	// Wall shadow cast onto the floor by any wall tile directly above
	wallAbove := ty > 0 && tm.Tiles[ty-1][tx] == '#'
	for py := 0; py < HDTilePx; py++ {
		for px := 0; px < HDTilePx; px++ {
			// Four 8px floorboards per tile, continuous across tiles
			board := py / 8
			by := py % 8
			c := colOakMid
			switch {
			case by == 0 || by == 7:
				c = colOakShadow // board gap
			case by == 1:
				c = colOakLight // lit top edge
			case by == 6:
				c = colOakDark
			}
			// Staggered butt joints inside each board
			joints := [4]int{4 + (tileHash(tx, board)%3)*8, 12 + (tileHash(tx+board, ty)%2)*8, 6 + (tileHash(tx, ty+board)%3)*7, 10 + (tileHash(tx+2, ty+board)%2)*9}
			for _, jx := range joints {
				if px == jx%HDTilePx && by <= 1 {
					c = colOakInk
				}
			}
			// Occasional grain streak / wear highlight
			if tileHash(tx*31+px, ty*17+py)%29 == 0 {
				c = colOakShadow
			} else if tileHash(tx*13+px, ty*7+py)%37 == 0 {
				c = colOakLight
			}
			if wallAbove && py < 8 {
				// AO gradient under the wall
				a := uint8(110 - py*11)
				if a > 0 {
					c = blendToward(c, color.RGBA{0x14, 0x0E, 0x0A, a}, float64(a)/255.0*0.85)
				}
			}
			setPx(img, ox+px, oy+py, c)
		}
	}
}

// drawTavernRug paints the crimson-and-gold runner with gold trim on open edges.
func drawTavernRug(img *image.RGBA, tm *game.TileMap, tx, ty, ox, oy int) {
	fillRectRGBA(img, ox, oy, HDTilePx, HDTilePx, colIntCrimsonDk)
	fillRectRGBA(img, ox+2, oy+2, HDTilePx-4, HDTilePx-4, colIntCrimson)
	// Gold trim along edges that border non-rug tiles
	if !isChar(tm, tx, ty-1, 'C') {
		fillRectRGBA(img, ox+2, oy+1, HDTilePx-4, 2, colIntGold)
	}
	if !isChar(tm, tx, ty+1, 'C') {
		fillRectRGBA(img, ox+2, oy+HDTilePx-3, HDTilePx-4, 2, colIntGold)
	}
	if !isChar(tm, tx-1, ty, 'C') {
		fillRectRGBA(img, ox+1, oy+2, 2, HDTilePx-4, colIntGold)
	}
	if !isChar(tm, tx+1, ty, 'C') {
		fillRectRGBA(img, ox+HDTilePx-3, oy+2, 2, HDTilePx-4, colIntGold)
	}
	// Diamond motif
	cx, cy := ox+16, oy+16
	for d := 0; d <= 6; d++ {
		w := 7 - d
		if d == 0 {
			setPx(img, cx, cy, colIntGold)
			continue
		}
		setPx(img, cx-w, cy-d+3, colIntGoldDark)
		setPx(img, cx+w, cy-d+3, colIntGoldDark)
		setPx(img, cx-d+3, cy-w, colIntGoldDark)
		setPx(img, cx+d-3, cy-w, colIntGoldDark)
	}
}

// drawTavernExit renders the '<' run as one wide doorway: threshold on the side
// tiles, a half-timbered door leaf on the centre tile.
func drawTavernExit(img *image.RGBA, tm *game.TileMap, tx, ty, ox, oy int) []interiorGlow {
	// Find the run of '<' tiles on this row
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
		// Side tile: wall continues + wooden threshold strip
		fillRectTavernWall(img, tx, oy)
		fillRectRGBA(img, ox, oy+HDTilePx-8, HDTilePx, 8, colIntWoodDark)
		fillRectRGBA(img, ox+2, oy+HDTilePx-8, HDTilePx-4, 2, colIntWoodLight)
		return nil
	}

	// Centre tile: arched oak door with iron fittings (matches HD door palette)
	// Dark doorway recess behind the leaf
	for y := 0; y < HDTilePx; y++ {
		for x := 0; x < HDTilePx; x++ {
			inOpen := x >= 5 && x <= 26 && y >= 6
			if y < 6 {
				dx := float64(x) - 15.5
				dy := float64(6 - y)
				inOpen = dx*dx/121+dy*dy/16 <= 1.0 && x >= 5 && x <= 26
			}
			if inOpen {
				shade := uint8(28 + y)
				setPx(img, ox+x, oy+y, color.RGBA{0x16, 0x11, 0x0E, shade})
			}
		}
	}
	// Timber door frame
	fillRectRGBA(img, ox+3, oy+2, 3, HDTilePx-2, colIntWoodDark)
	fillRectRGBA(img, ox+HDTilePx-6, oy+2, 3, HDTilePx-2, colIntWoodDark)
	fillRectRGBA(img, ox+3, oy+1, HDTilePx-6, 3, colIntWoodDark)
	fillRectRGBA(img, ox+4, oy+3, 1, HDTilePx-5, colIntWoodLight)
	fillRectRGBA(img, ox+HDTilePx-5, oy+3, 1, HDTilePx-5, colIntWoodDark)
	// Oak door leaf: vertical planks + iron straps + ring handle
	for x := 6; x <= 25; x++ {
		c := colOakMid
		if x%5 == 0 {
			c = colOakDark
		} else if x%5 == 2 {
			c = colOakLight
		}
		for y := 6; y <= HDTilePx-3; y++ {
			pc := c
			if y == 6 || y == HDTilePx-3 {
				pc = colOakInk
			}
			setPx(img, ox+x, oy+y, pc)
		}
	}
	fillRectRGBA(img, ox+6, oy+12, 20, 2, colIronDark)
	fillRectRGBA(img, ox+6, oy+12, 20, 1, colIronHi)
	fillRectRGBA(img, ox+6, oy+22, 20, 2, colIronDark)
	setPx(img, ox+22, oy+17, colBrass)
	setPx(img, ox+23, oy+17, colBrass)
	setPx(img, ox+22, oy+18, colIronDark)
	setPx(img, ox+23, oy+18, colIronDark)
	return nil
}

// ---------------------------------------------------------------------------
// Chapel interior
// ---------------------------------------------------------------------------

func drawChapelTile(img *image.RGBA, tm *game.TileMap, tx, ty int, ch rune, ox, oy int) []interiorGlow {
	switch ch {
	case '#':
		if ty == 0 {
			return drawChapelNorthWall(img, tx, ox, oy)
		}
		return drawChapelSideWall(img, tx, oy)
	case '<':
		return drawChapelExit(img, tm, tx, ty, ox, oy)
	case 'C':
		drawChapelRunner(img, tm, tx, ty, ox, oy)
		return nil
	default:
		drawChapelFloor(img, tm, tx, ty, ox, oy)
		return nil
	}
}

// drawChapelNorthWall paints coursed ashlar (same limestone ramp as the HD
// exterior walls) with buttresses and three stained-glass lancets.
func drawChapelNorthWall(img *image.RGBA, tx, ox, oy int) []interiorGlow {
	fillRectRGBA(img, ox, oy, HDTilePx, HDTilePx, colWallMortar)
	// Four 8px ashlar courses, staggered like the exterior wall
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
	// Fluted buttress every third tile (skipped where a stained-glass lancet sits)
	if tx%3 == 0 && tx != 18 {
		fillRectRGBA(img, ox+10, oy, 10, HDTilePx, colWallLight)
		fillRectRGBA(img, ox+10, oy, 1, HDTilePx, colWallHi)
		fillRectRGBA(img, ox+19, oy, 1, HDTilePx, colWallShadow)
		for y := oy + 4; y < oy+HDTilePx; y += 8 {
			fillRectRGBA(img, ox+10, y, 10, 1, colWallMortar)
		}
	}
	// Stained-glass lancet windows
	if tx == 4 || tx == 11 || tx == 18 {
		wx, wy := ox+9, oy+3
		// Pointed arch frame
		fillRectRGBA(img, wx-2, wy, 18, 22, colIntInk)
		fillRectRGBA(img, wx-1, wy+4, 16, 18, colIntGoldDark)
		// Lancet panes: cobalt left, gold centre, crimson right
		fillRectRGBA(img, wx+1, wy+6, 4, 14, colIntBlue)
		fillRectRGBA(img, wx+5, wy+4, 4, 16, colIntGold)
		fillRectRGBA(img, wx+9, wy+6, 4, 14, colIntCrimson)
		// Arch head
		for y := 0; y < 5; y++ {
			for x := 0; x < 14; x++ {
				d := float64(x-6) * float64(x-6) / 36.0 + float64(5-y)*float64(5-y)/9.0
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
		// Lead lines + bright cores
		fillRectRGBA(img, wx+6, wy+2, 2, 20, colIntInk)
		setPx(img, wx+3, wy+8, colIntBlueDeep)
		setPx(img, wx+8, wy+6, colIntGold)
		setPx(img, wx+11, wy+12, colIntRose)
		return []interiorGlow{{x: ox + 16, y: oy + 12, col: color.RGBA{0xF5, 0xC8, 0x5A, 0xFF}, radius: 140, str: 0.4},
			{x: ox + 16, y: oy + 12, col: color.RGBA{0x7A, 0x9E, 0xE8, 0xFF}, radius: 90, str: 0.2}}
	}
	// Wall-base shadow onto floor
	for i := 0; i < HDTilePx; i++ {
		setPx(img, ox+i, oy+HDTilePx-1, color.RGBA{0x14, 0x0E, 0x0A, 110})
		setPx(img, ox+i, oy+HDTilePx-2, color.RGBA{0x14, 0x0E, 0x0A, 60})
	}
	return nil
}

func drawChapelSideWall(img *image.RGBA, tx, oy int) []interiorGlow {
	ox := tx * HDTilePx
	fillRectRGBA(img, ox, oy, HDTilePx, HDTilePx, colWallShadow)
	fillRectRGBA(img, ox, oy, HDTilePx, 3, colIntInk)
	// Dressed stone blocks
	for course := 0; course < 4; course++ {
		cy := oy + 3 + course*7
		if cy+7 > oy+HDTilePx {
			break
		}
		drawStoneBlock(img, ox+1, cy, HDTilePx-2, 6, tx*17+course*5, course == 0, course == 3)
	}
	// Baseboard shadow
	fillRectRGBA(img, ox, oy+HDTilePx-3, HDTilePx, 3, colWallDeep)
	return nil
}

// drawChapelFloor paints checkered pale-marble flagstones with veining.
func drawChapelFloor(img *image.RGBA, tm *game.TileMap, tx, ty, ox, oy int) {
	wallAbove := ty > 0 && tm.Tiles[ty-1][tx] == '#'
	check := (tx+ty)%2 == 0
	base := colWallMid
	if check {
		base = colWallLight
	}
	for py := 0; py < HDTilePx; py++ {
		for px := 0; px < HDTilePx; px++ {
			c := base
			// Grid seams on tile borders
			if px == 0 || py == 0 {
				c = colWallShadow
			}
			// Veining
			v := tileHash(tx*29+px, ty*11+py) % 23
			if v == 0 {
				c = colWallShadow
			} else if v == 1 && check {
				c = colWallHi
			}
			if wallAbove && py < 7 {
				a := uint8(100 - py*12)
				c = blendToward(c, color.RGBA{0x14, 0x0E, 0x0A, a}, float64(a)/255.0*0.7)
			}
			setPx(img, ox+px, oy+py, c)
		}
	}
}

// drawChapelRunner paints the crimson nave carpet with gold border trim.
func drawChapelRunner(img *image.RGBA, tm *game.TileMap, tx, ty, ox, oy int) {
	fillRectRGBA(img, ox, oy, HDTilePx, HDTilePx, colIntCrimsonDk)
	fillRectRGBA(img, ox+1, oy+1, HDTilePx-2, HDTilePx-2, colIntCrimson)
	if !isChar(tm, tx, ty-1, 'C') {
		fillRectRGBA(img, ox+1, oy+1, HDTilePx-2, 2, colIntGold)
	}
	if !isChar(tm, tx, ty+1, 'C') {
		fillRectRGBA(img, ox+1, oy+HDTilePx-3, HDTilePx-2, 2, colIntGold)
	}
	if !isChar(tm, tx-1, ty, 'C') {
		fillRectRGBA(img, ox+1, oy+1, 2, HDTilePx-2, colIntGold)
	}
	if !isChar(tm, tx+1, ty, 'C') {
		fillRectRGBA(img, ox+HDTilePx-3, oy+1, 2, HDTilePx-2, colIntGold)
	}
	// Border motif dots
	for i := 4; i < HDTilePx; i += 8 {
		setPx(img, ox+i, oy+5, colIntGoldDark)
		setPx(img, ox+i, oy+HDTilePx-6, colIntGoldDark)
	}
}

// drawChapelExit mirrors drawTavernExit with a stone surround.
func drawChapelExit(img *image.RGBA, tm *game.TileMap, tx, ty, ox, oy int) []interiorGlow {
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
		drawChapelSideWall(img, tx, oy)
		fillRectRGBA(img, ox, oy+HDTilePx-8, HDTilePx, 8, colWallDeep)
		fillRectRGBA(img, ox+2, oy+HDTilePx-8, HDTilePx-4, 2, colWallShadow)
		return nil
	}

	// Stone arched doorway with dark recess and simple oak door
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
	// Stone arch surround
	fillRectRGBA(img, ox+4, oy+2, 4, HDTilePx-2, colWallMid)
	fillRectRGBA(img, ox+HDTilePx-8, oy+2, 4, HDTilePx-2, colWallMid)
	fillRectRGBA(img, ox+4, oy, HDTilePx-8, 4, colWallMid)
	fillRectRGBA(img, ox+5, oy+2, 1, HDTilePx-4, colWallHi)
	fillRectRGBA(img, ox+HDTilePx-6, oy+2, 1, HDTilePx-4, colWallShadow)
	// Arch curve accent
	for y := 0; y < 6; y++ {
		for x := 0; x < HDTilePx; x++ {
			dx := (float64(x) - 15.5) / 10.0
			dy := float64(6-y) / 6.0
			if math.Abs(dx*dx+dy*dy-1.0) < 0.12 {
				setPx(img, ox+x, oy+y, colWallInk)
			}
		}
	}
	// Door leaf (simpler: vertical planks + cross brace)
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
	fillRectRGBA(img, ox+7, oy+22, 18, 2, colIronDark)
	setPx(img, ox+21, oy+16, colBrass)
	return nil
}

// ---------------------------------------------------------------------------
// Shared helpers
// ---------------------------------------------------------------------------

func isChar(tm *game.TileMap, x, y int, want rune) bool {
	if tm == nil || y < 0 || y >= tm.Height || x < 0 || x >= len(tm.Tiles[y]) {
		return false
	}
	return tm.Tiles[y][x] == want
}

// blendToward mixes c toward target by t (0..1).
func blendToward(c color.RGBA, target color.RGBA, t float64) color.RGBA {
	mix := func(a, b uint8) uint8 {
		return uint8(float64(a)*(1-t) + float64(b)*t)
	}
	return color.RGBA{mix(c.R, target.R), mix(c.G, target.G), mix(c.B, target.B), 255}
}

// bakeInteriorLighting composites baked radial glows and a warm vignette.
func bakeInteriorLighting(img *image.RGBA, glows []interiorGlow) {
	b := img.Bounds()
	// Warm ambient wash so interiors never read as flat unlit daylight
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := img.RGBAAt(x, y)
			img.SetRGBA(x, y, blendToward(c, color.RGBA{0xFF, 0xDC, 0xB0, 0xFF}, 0.07))
		}
	}
	for _, g := range glows {
		for dy := -g.radius; dy <= g.radius; dy++ {
			// Light pools on the floor below the window, never on the glass/wall
			if g.y+dy < g.y+18 {
				continue
			}
			for dx := -g.radius; dx <= g.radius; dx++ {
				d := math.Sqrt(float64(dx*dx + dy*dy)) / float64(g.radius)
				if d >= 1.0 {
					continue
				}
				fall := (1.0 - d) * (1.0 - d)
				a := uint8(math.Round(fall * g.str * 255))
				if a == 0 {
					continue
				}
				setPx(img, g.x+dx, g.y+dy, color.RGBA{g.col.R, g.col.G, g.col.B, a})
			}
		}
	}
	// Vignette: darken the outer ~28px so the room feels enclosed
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			edge := math.Min(float64(x-b.Min.X), math.Min(float64(b.Max.X-1-x), math.Min(float64(y-b.Min.Y), float64(b.Max.Y-1-y))))
			if edge >= 28 {
				continue
				}
			a := uint8((28 - edge) * 2.2)
			if a > 70 {
				a = 70
			}
			c := img.RGBAAt(x, y)
			img.SetRGBA(x, y, blendToward(c, color.RGBA{0x14, 0x0E, 0x0A, 0xFF}, float64(a)/255.0*0.8))
		}
	}
}
