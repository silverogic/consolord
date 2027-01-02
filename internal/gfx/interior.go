package gfx

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"math"
	"sort"

	"github.com/silverogic/consolord/internal/game"
)

// HD interior palette — extends the wall/door limestone + oak ramps
// (colWall*/colOak*) with plaster, crimson runner, stained-glass hues and
// candle/fire light so tavern and chapel interiors share the exterior HD art
// direction (limestone, oak, iron, brass, warm ink #231B17).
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

	// Warm fire/candle and cold stone ambience additions.
	colIntFire     = color.RGBA{0xF2, 0x8E, 0x36, 0xFF}
	colIntFireHot  = color.RGBA{0xFF, 0xE2, 0x92, 0xFF}
	colIntCandle   = color.RGBA{0xFF, 0xE9, 0xA8, 0xFF}
	colIntPewter   = color.RGBA{0x8A, 0x8E, 0x90, 0xFF}
	colIntBottleGr = color.RGBA{0x5E, 0x86, 0x5A, 0xFF}
	colIntCoolDark = color.RGBA{0x10, 0x14, 0x22, 0xFF}
	colIntWarmDark = color.RGBA{0x14, 0x0E, 0x0A, 0xFF}
)

// interiorGlow is a baked radial light inside an interior scene. minY keeps a
// floor light pool from washing the window glass / wall above it.
type interiorGlow struct {
	x, y   int
	col    color.RGBA
	radius int
	str    float64
	minY   int
}

// interiorBeam is a soft coloured light shaft projected from a stained-glass
// lancet onto the chapel floor.
type interiorBeam struct {
	x0, y0, y1 int
	halfW      float64
	slant      float64
	col        color.RGBA
	str        float64
}

// InteriorProp is one HD furniture sprite layered above the baked interior
// floor/wall image. FootX/FootY are HD world pixels (32 px per tile) and
// FootY doubles as the Y-sort baseline shared with the player.
type InteriorProp struct {
	ID      string // asset key in Assets.Props (e.g. tavern_bar)
	TileX   int
	TileY   int
	FootX   float64
	FootY   float64
	TargetH float64
	AnchorX float64
	Flip    bool
}

type tileSpan struct {
	x0, x1, y0, y1 int // inclusive tile coordinates
}

func horizontalRuns(tm *game.TileMap, ch rune) []tileSpan {
	if tm == nil {
		return nil
	}
	var out []tileSpan
	for y := 0; y < tm.Height; y++ {
		if y >= len(tm.Tiles) {
			break
		}
		row := tm.Tiles[y]
		for x := 0; x < len(row); x++ {
			if row[x] != ch {
				continue
			}
			x1 := x
			for x1+1 < len(row) && row[x1+1] == ch {
				x1++
			}
			out = append(out, tileSpan{x0: x, x1: x1, y0: y, y1: y})
			x = x1
		}
	}
	return out
}

func verticalRuns(tm *game.TileMap, ch rune) []tileSpan {
	if tm == nil {
		return nil
	}
	var out []tileSpan
	for x := 0; x < tm.Width; x++ {
		for y := 0; y < tm.Height; y++ {
			if y >= len(tm.Tiles) || x >= len(tm.Tiles[y]) || tm.Tiles[y][x] != ch {
				continue
			}
			y1 := y
			for y1+1 < tm.Height && y1+1 < len(tm.Tiles) && x < len(tm.Tiles[y1+1]) && tm.Tiles[y1+1][x] == ch {
				y1++
			}
			out = append(out, tileSpan{x0: x, x1: x, y0: y, y1: y1})
			y = y1
		}
	}
	return out
}

// InteriorProps returns the deterministic furniture layout for an enterable
// interior. The baked background only carries non-occluding floor/wall art and
// contact shadows; these sprites are drawn through the explore Y-sorted draw
// list so the player can pass in front of or behind tables, pews, the bar, the
// altar and beds.
func InteriorProps(tm *game.TileMap, zone game.ZoneType) []InteriorProp {
	if tm == nil {
		return nil
	}
	var props []InteriorProp
	switch zone {
	case game.ZoneTavern:
		for _, run := range horizontalRuns(tm, 'K') {
			cx := float64((run.x0+run.x1+1)*HDTilePx) / 2
			props = append(props, InteriorProp{
				ID: "tavern_bar", TileX: run.x0 + (run.x1-run.x0)/2, TileY: run.y0,
				FootX: cx, FootY: float64(run.y0*HDTilePx + 30), TargetH: 92, AnchorX: 0.5,
			})
		}
		for _, run := range verticalRuns(tm, 'R') {
			props = append(props, InteriorProp{
				ID: "tavern_bed", TileX: run.x0, TileY: run.y1,
				FootX: float64(run.x0*HDTilePx + HDTilePx/2), FootY: float64(run.y1*HDTilePx + 30), TargetH: 76, AnchorX: 0.5,
			})
		}
		for y := 0; y < tm.Height; y++ {
			if y >= len(tm.Tiles) {
				break
			}
			for x := 0; x < len(tm.Tiles[y]); x++ {
				cx := float64(x*HDTilePx + HDTilePx/2)
				baseY := float64(y*HDTilePx + 30)
				switch tm.Tiles[y][x] {
				case 'F':
					props = append(props, InteriorProp{ID: "tavern_hearth", TileX: x, TileY: y, FootX: cx, FootY: baseY, TargetH: 84, AnchorX: 0.5})
				case 't':
					props = append(props, InteriorProp{ID: "tavern_table", TileX: x, TileY: y, FootX: cx, FootY: baseY, TargetH: 64, AnchorX: 0.5})
				case 'O':
					props = append(props, InteriorProp{ID: "barrel", TileX: x, TileY: y, FootX: cx, FootY: baseY, TargetH: 30, AnchorX: 0.5})
				case 'f':
					// Walkable planter: sit slightly north of the player's foot line
					// so a player standing on the tile renders in front of it.
					props = append(props, InteriorProp{ID: "planter", TileX: x, TileY: y, FootX: cx, FootY: float64(y*HDTilePx + 24), TargetH: 40, AnchorX: 0.5})
				}
			}
		}
	case game.ZoneChapel:
		for _, run := range horizontalRuns(tm, 'K') {
			cx := float64((run.x0+run.x1+1)*HDTilePx) / 2
			props = append(props, InteriorProp{
				ID: "chapel_altar", TileX: run.x0 + (run.x1-run.x0)/2, TileY: run.y0,
				FootX: cx, FootY: float64(run.y0*HDTilePx + 30), TargetH: 98, AnchorX: 0.5,
			})
		}
		for y := 0; y < tm.Height; y++ {
			if y >= len(tm.Tiles) {
				break
			}
			for x := 0; x < len(tm.Tiles[y]); x++ {
				cx := float64(x*HDTilePx + HDTilePx/2)
				baseY := float64(y*HDTilePx + 30)
				switch tm.Tiles[y][x] {
				case 'p':
					props = append(props, InteriorProp{ID: "chapel_pew", TileX: x, TileY: y, FootX: cx, FootY: baseY, TargetH: 56, AnchorX: 0.5})
				case 'L':
					props = append(props, InteriorProp{ID: "chapel_candelabra", TileX: x, TileY: y, FootX: cx, FootY: baseY, TargetH: 72, AnchorX: 0.5})
				case 'f':
					// Walkable font: slight forward foot offset so the player stands in front.
					props = append(props, InteriorProp{ID: "chapel_font", TileX: x, TileY: y, FootX: cx, FootY: float64(y*HDTilePx + 24), TargetH: 60, AnchorX: 0.5})
				}
			}
		}
	}
	sort.SliceStable(props, func(i, j int) bool {
		if props[i].FootY != props[j].FootY {
			return props[i].FootY < props[j].FootY
		}
		if props[i].FootX != props[j].FootX {
			return props[i].FootX < props[j].FootX
		}
		return props[i].ID < props[j].ID
	})
	return props
}

// RenderHDInteriorRGBA renders the baked interior shell (floor, walls, rugs,
// wall details, contact shadows, baked lighting and vignette) at HDTilePx per
// tile. Furniture is emitted separately through InteriorProps so it can be
// Y-sorted with characters. The result is deterministic per map and cached by
// the caller.
func RenderHDInteriorRGBA(tm *game.TileMap, zone game.ZoneType) *image.RGBA {
	if tm == nil || tm.Width <= 0 || tm.Height <= 0 {
		return image.NewRGBA(image.Rect(0, 0, HDTilePx, HDTilePx))
	}
	w, h := tm.Width*HDTilePx, tm.Height*HDTilePx
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	fillRectRGBA(img, 0, 0, w, h, colIntWoodDark)
	if zone != game.ZoneTavern && zone != game.ZoneChapel {
		return img
	}

	rugX0, rugY0, rugX1, rugY1, hasRug := interiorCarpetBounds(tm)

	for ty := 0; ty < tm.Height; ty++ {
		for tx := 0; tx < len(tm.Tiles[ty]); tx++ {
			ch := tm.Tiles[ty][tx]
			ox, oy := tx*HDTilePx, ty*HDTilePx
			switch zone {
			case game.ZoneTavern:
				drawTavernTile(img, tm, tx, ty, ch, ox, oy)
			case game.ZoneChapel:
				drawChapelTile(img, tm, tx, ty, ch, ox, oy)
			}
		}
	}
	if hasRug {
		switch zone {
		case game.ZoneTavern:
			drawTavernRugArea(img, rugX0*HDTilePx, rugY0*HDTilePx, (rugX1+1)*HDTilePx, (rugY1+1)*HDTilePx)
		case game.ZoneChapel:
			drawChapelRunnerArea(img, tm, rugX0*HDTilePx, rugY0*HDTilePx, (rugX1+1)*HDTilePx, (rugY1+1)*HDTilePx)
		}
	}

	props := InteriorProps(tm, zone)
	applyInteriorAmbient(img, zone)
	glows, beams := interiorSceneLighting(tm, zone, props)
	applyInteriorBeams(img, beams)
	if zone == game.ZoneChapel {
		applyChapelFloorPools(img, tm)
	}
	applyInteriorGlows(img, glows)
	applyInteriorPropShadows(img, props)
	applyInteriorVignette(img, zone)
	return img
}

// RenderHDInteriorFurnishedRGBA renders the baked interior with its furniture
// sprites composited at HD pixels. It is used by offline proof/tests; the live
// client draws the same InteriorProps through its Y-sorted draw list so the
// player can overlap furniture correctly.
func RenderHDInteriorFurnishedRGBA(tm *game.TileMap, zone game.ZoneType) *image.RGBA {
	img := RenderHDInteriorRGBA(tm, zone)
	if tm == nil {
		return img
	}
	for _, p := range InteriorProps(tm, zone) {
		raw, err := assetsFS.ReadFile("assets/sprites/props/" + p.ID + ".png")
		if err != nil {
			continue
		}
		decoded, _, err := image.Decode(bytes.NewReader(raw))
		if err != nil {
			continue
		}
		src := image.NewRGBA(decoded.Bounds())
		draw.Draw(src, src.Bounds(), decoded, decoded.Bounds().Min, draw.Src)
		scaled := scaleRGBA_NN(src, p.TargetH)
		ax := p.AnchorX
		if ax <= 0 {
			ax = 0.5
		}
		x0 := int(math.Round(p.FootX - float64(scaled.Bounds().Dx())*ax))
		y0 := int(math.Round(p.FootY - float64(scaled.Bounds().Dy())))
		draw.Draw(img, image.Rect(x0, y0, x0+scaled.Bounds().Dx(), y0+scaled.Bounds().Dy()), scaled, image.Point{}, draw.Over)
	}
	return img
}

func scaleRGBA_NN(src *image.RGBA, targetH float64) *image.RGBA {
	sb := src.Bounds()
	sw, sh := sb.Dx(), sb.Dy()
	if sw <= 0 || sh <= 0 || targetH <= 0 {
		return image.NewRGBA(image.Rect(0, 0, 1, 1))
	}
	dw := int(math.Round(float64(sw) * targetH / float64(sh)))
	dh := int(math.Round(targetH))
	if dw < 1 {
		dw = 1
	}
	if dh < 1 {
		dh = 1
	}
	out := image.NewRGBA(image.Rect(0, 0, dw, dh))
	for y := 0; y < dh; y++ {
		sy := sb.Min.Y + y*sh/dh
		for x := 0; x < dw; x++ {
			sx := sb.Min.X + x*sw/dw
			out.SetRGBA(x, y, src.RGBAAt(sx, sy))
		}
	}
	return out
}

// interiorCarpetBounds returns the tile bounding box of the 'C' rug markers.
// Tavern and chapel rugs are treated as one continuous area including any
// interior hole (e.g. a table placed on the tavern rug) instead of a ring of
// individually bordered tiles.
func interiorCarpetBounds(tm *game.TileMap) (x0, y0, x1, y1 int, ok bool) {
	if tm == nil {
		return 0, 0, 0, 0, false
	}
	x0, y0 = math.MaxInt, math.MaxInt
	x1, y1 = -1, -1
	for y := 0; y < tm.Height && y < len(tm.Tiles); y++ {
		for x, ch := range tm.Tiles[y] {
			if ch != 'C' {
				continue
			}
			if x < x0 {
				x0 = x
			}
			if x > x1 {
				x1 = x
			}
			if y < y0 {
				y0 = y
			}
			if y > y1 {
				y1 = y
			}
		}
	}
	if x1 < 0 || y1 < 0 {
		return 0, 0, 0, 0, false
	}
	return x0, y0, x1, y1, true
}

// ---------------------------------------------------------------------------
// Tavern interior
// ---------------------------------------------------------------------------

func drawTavernTile(img *image.RGBA, tm *game.TileMap, tx, ty int, ch rune, ox, oy int) {
	switch ch {
	case '#':
		if ty == 0 {
			drawTavernNorthWall(img, tm, tx, ty, ox, oy)
		} else {
			drawTavernSideWall(img, tx, ty, ox, oy)
		}
	case '|', '-':
		drawTavernInteriorWall(img, tm, tx, ty, ch, ox, oy)
	case ' ':
		drawTavernVoid(img, ox, oy)
	case '<':
		drawTavernExit(img, tm, tx, ty, ox, oy)
	case 'C':
		drawTavernFloor(img, tm, tx, ty, ox, oy)
	default:
		drawTavernFloor(img, tm, tx, ty, ox, oy)
	}
}

// drawTavernInteriorWall renders the internal walls that separate the side
// bedroom from the main hall: '|' is a vertical half-timbered partition with
// plaster above an oak wainscot, while '-' is a horizontal wall whose finish
// follows its orientation (north-style plaster wall on the room's top edge,
// dark wainscot on the bottom edge) without exterior windows or back-bar.
func drawTavernInteriorWall(img *image.RGBA, tm *game.TileMap, tx, ty int, ch rune, ox, oy int) {
	if ch == '-' {
		below := ty+1 < tm.Height && tx < len(tm.Tiles[ty+1]) && tm.Tiles[ty+1][tx] == ' '
		if below {
			drawTavernSideWall(img, tx, ty, ox, oy)
		} else {
			drawTavernNorthWall(img, tm, tx, ty, ox, oy)
		}
		return
	}
	// Vertical partition wall: oak frame + plaster field + wainscot.
	fillRectRGBA(img, ox, oy, HDTilePx, HDTilePx, colIntInk)
	fillRectRGBA(img, ox+2, oy, HDTilePx-4, HDTilePx, colIntPlaster)
	plasterShade := blendToward(colIntPlaster, colIntPlasterSh, 0.4)
	for i := 0; i < 3; i++ {
		mx := ox + 5 + tileHash(tx*7+i, 17+i*5)%20
		my := oy + 6 + tileHash(tx*3+i*11, 9+i)%11
		mw := 2 + tileHash(tx+i*5, i*3+1)%3
		fillRectRGBA(img, mx, my, mw, 1, plasterShade)
	}
	// Shadow under the top beam and above the rail.
	fillRectRGBA(img, ox+2, oy+4, HDTilePx-4, 1, blendToward(colIntPlaster, colIntPlasterSh, 0.55))
	fillRectRGBA(img, ox+2, oy+17, HDTilePx-4, 1, blendToward(colIntPlaster, colIntPlasterSh, 0.5))
	// Timber top plate.
	fillRectRGBA(img, ox, oy, HDTilePx, 4, colOakDark)
	fillRectRGBA(img, ox, oy, HDTilePx, 1, colIntInk)
	fillRectRGBA(img, ox, oy+1, HDTilePx, 1, colOakLight)
	fillRectRGBA(img, ox, oy+3, HDTilePx, 1, colIntInk)
	// Mid rail separating plaster from the lower wainscot.
	fillRectRGBA(img, ox, oy+18, HDTilePx, 2, colOakDark)
	fillRectRGBA(img, ox, oy+18, HDTilePx, 1, colIntInk)
	fillRectRGBA(img, ox, oy+19, HDTilePx, 1, colOakShadow)
	// Lower oak wainscot planks with bevels and grain.
	for p := 0; p < 4; p++ {
		px := ox + 2 + p*7
		if px+6 > ox+HDTilePx-2 {
			break
		}
		base := colIntWoodMid
		switch tileHash(tx*7+p, ty*11+5) % 4 {
		case 0:
			base = blendToward(colIntWoodMid, colIntWoodLight, 0.26)
		case 1:
			base = blendToward(colIntWoodMid, colIntWoodDark, 0.24)
		}
		fillRectRGBA(img, px, oy+20, 5, 9, base)
		fillRectRGBA(img, px, oy+20, 5, 1, blendToward(base, colIntWoodHi, 0.4))
		fillRectRGBA(img, px, oy+20, 1, 9, blendToward(base, colIntWoodHi, 0.25))
		fillRectRGBA(img, px+4, oy+20, 1, 9, colIntWoodDark)
	}
	// Oak baseboard.
	fillRectRGBA(img, ox, oy+29, HDTilePx, 3, colOakDark)
	fillRectRGBA(img, ox, oy+29, HDTilePx, 1, colIntInk)
	fillRectRGBA(img, ox, oy+30, HDTilePx, 1, colOakMid)
	fillRectRGBA(img, ox, oy+31, HDTilePx, 1, colIntInk)
	// Vertical edge posts framing the partition tile.
	fillRectRGBA(img, ox, oy+4, 2, HDTilePx-4, colOakDark)
	fillRectRGBA(img, ox+HDTilePx-2, oy+4, 2, HDTilePx-4, colOakDark)
	setPx(img, ox+1, oy+5, colOakLight)
	setPx(img, ox+HDTilePx-2, oy+5, colOakShadow)
	if ty == 3 || ty == 7 {
		drawWallSconce(img, ox+16, oy+14)
	}
}

// drawTavernVoid paints the dark exterior space outside the attached side
// room so the interior image reads as a larger hall with a smaller wing.
func drawTavernVoid(img *image.RGBA, ox, oy int) {
	fillRectRGBA(img, ox, oy, HDTilePx, HDTilePx, colIntWarmDark)
}

// drawTavernNorthWall paints the half-timbered north wall: warm plaster field,
// exposed oak top plate / posts, stone wainscot, oak baseboard, warm leaded
// tavern windows and a back-bar shelf cabinet behind the K counter run.
func drawTavernNorthWall(img *image.RGBA, tm *game.TileMap, tx, ty, ox, oy int) {
	fillRectRGBA(img, ox, oy, HDTilePx, HDTilePx, colIntPlaster)
	// Aged plaster patches (sparse, low-contrast).
	plasterShade := blendToward(colIntPlaster, colIntPlasterSh, 0.4)
	for i := 0; i < 4; i++ {
		mx := ox + 4 + tileHash(tx*7+i, 13+i*5)%24
		my := oy + 5 + tileHash(tx*3+i*11, 7+i)%13
		mw := 2 + tileHash(tx+i*5, i*3+1)%4
		fillRectRGBA(img, mx, my, mw, 1, plasterShade)
	}
	// Shadow under the top plate and above the rail.
	fillRectRGBA(img, ox, oy+4, HDTilePx, 1, blendToward(colIntPlaster, colIntPlasterSh, 0.55))
	fillRectRGBA(img, ox, oy+19, HDTilePx, 1, blendToward(colIntPlaster, colIntPlasterSh, 0.5))

	// Heavy oak top plate.
	fillRectRGBA(img, ox, oy, HDTilePx, 4, colOakDark)
	fillRectRGBA(img, ox, oy, HDTilePx, 1, colIntInk)
	fillRectRGBA(img, ox, oy+1, HDTilePx, 1, colOakLight)
	fillRectRGBA(img, ox, oy+3, HDTilePx, 1, colIntInk)
	for i := 0; i < 5; i++ {
		setPx(img, ox+tileHash(tx*5+i, 29)%HDTilePx, oy+2, colOakShadow)
	}

	// Mid rail.
	fillRectRGBA(img, ox, oy+20, HDTilePx, 2, colOakDark)
	fillRectRGBA(img, ox, oy+20, HDTilePx, 1, colIntInk)
	fillRectRGBA(img, ox, oy+21, HDTilePx, 1, colOakShadow)

	// Stone wainscot band 22..28 (four 7px blocks + 1px mortar joints).
	fillRectRGBA(img, ox, oy+22, HDTilePx, 7, colWallMortar)
	for b := 0; b < 4; b++ {
		bx := ox + b*8
		base := colWallMid
		switch tileHash(tx*7+b, 41) % 4 {
		case 0:
			base = colWallLight
		case 1:
			base = colWallMidWarm
		case 2:
			base = colWallShadow
		}
		fillRectRGBA(img, bx, oy+22, 7, 6, base)
		fillRectRGBA(img, bx, oy+22, 7, 1, blendToward(base, colWallHi, 0.55))
		fillRectRGBA(img, bx, oy+28, 7, 1, colWallDeep)
	}
	fillRectRGBA(img, ox, oy+29, HDTilePx, 3, colOakDark)
	fillRectRGBA(img, ox, oy+29, HDTilePx, 1, colIntInk)
	fillRectRGBA(img, ox, oy+30, HDTilePx, 1, colOakMid)
	fillRectRGBA(img, ox, oy+31, HDTilePx, 1, colIntInk)

	// Vertical oak timber posts every third tile (windows replace a post bay).
	if tx%3 == 0 && !isTavernWindow(tx) && !isTavernBackBarColumn(tm, ty, tx) {
		fillRectRGBA(img, ox, oy+4, 7, HDTilePx-4, colOakDark)
		fillRectRGBA(img, ox+1, oy+4, 2, HDTilePx-4, colOakLight)
		fillRectRGBA(img, ox+5, oy+4, 2, HDTilePx-4, colIntInk)
		fillRectRGBA(img, ox, oy+4, 1, HDTilePx-4, colIntInk)
		for yy := oy + 7; yy < oy+HDTilePx; yy += 8 {
			fillRectRGBA(img, ox+1, yy, 4, 1, colOakShadow)
		}
	}

	// Back-bar shelves / bottles / tankards on the wall behind the K run
	// (plus one flanking wall tile on each side so the cabinet reads broadly).
	if isTavernBackBarColumn(tm, ty, tx) {
		drawTavernBackBar(img, ox, oy, tx)
	}

	if isTavernWindow(tx) {
		drawTavernWindow(img, ox, oy, tx)
	}
}

func isTavernBackBarColumn(tm *game.TileMap, ty, tx int) bool {
	if tm == nil || ty+1 >= tm.Height || ty+1 >= len(tm.Tiles) || tx < 0 || tx >= len(tm.Tiles[ty+1]) {
		return false
	}
	row := tm.Tiles[ty+1]
	if row[tx] == 'K' {
		return true
	}
	if row[tx] != '.' {
		return false
	}
	if tx > 0 && row[tx-1] == 'K' {
		return true
	}
	if tx+1 < len(row) && row[tx+1] == 'K' {
		return true
	}
	return false
}

func drawTavernWindow(img *image.RGBA, ox, oy, tx int) {
	fillRectRGBA(img, ox+6, oy+4, 20, 15, colIntInk)
	fillRectRGBA(img, ox+7, oy+5, 18, 13, colOakDark)
	fillRectRGBA(img, ox+7, oy+5, 18, 1, colOakLight)
	fillRectRGBA(img, ox+7, oy+5, 1, 13, colOakLight)
	glassX, glassY := ox+8, oy+6
	// Leaded amber panes: 4x3 grid of 3x3 glass cells with 1px ink lead cames.
	for py := 0; py < 3; py++ {
		for px := 0; px < 4; px++ {
			gx := glassX + px*4
			gy := glassY + py*4
			col := colIntGold
			switch tileHash(tx*11+px*3, py*5+tx) % 5 {
			case 0:
				col = colIntGoldDark
			case 1:
				col = blendToward(colIntGold, colIntCandle, 0.55)
			case 2:
				col = blendToward(colIntGold, colIntGoldDark, 0.35)
			case 3:
				col = blendToward(colIntGold, colIntCandle, 0.75)
			}
			fillRectRGBA(img, gx, gy, 3, 3, col)
			setPx(img, gx, gy, colIntCandle)
			fillRectRGBA(img, gx+3, gy, 1, 4, colIntInk)
			fillRectRGBA(img, gx, gy+3, 4, 1, colIntInk)
		}
	}
	// Thicker central mullion + transom for a solid timber window silhouette.
	fillRectRGBA(img, glassX+7, glassY, 2, 12, colOakDark)
	fillRectRGBA(img, glassX, glassY+4, 16, 1, colOakDark)
	// Wooden sill.
	fillRectRGBA(img, ox+5, oy+19, 22, 3, colOakDark)
	fillRectRGBA(img, ox+5, oy+19, 22, 1, colOakLight)
	fillRectRGBA(img, ox+5, oy+21, 22, 1, colIntInk)
}

func drawTavernBackBar(img *image.RGBA, ox, oy, tx int) {
	top := oy + 4
	bottom := oy + 20
	cab := blendToward(colIntWoodDark, colIntInk, 0.45)
	fillRectRGBA(img, ox, top, HDTilePx, bottom-top, cab)
	// Vertical cabinet frame seam at tile edge.
	fillRectRGBA(img, ox, top, 1, bottom-top, colIntInk)
	fillRectRGBA(img, ox+1, top, 1, bottom-top, colOakShadow)
	// Two shelf boards.
	for _, sy := range []int{oy + 10, oy + 17} {
		fillRectRGBA(img, ox, sy, HDTilePx, 2, colOakDark)
		fillRectRGBA(img, ox, sy, HDTilePx, 1, colOakLight)
		fillRectRGBA(img, ox, sy+1, HDTilePx, 1, colIntInk)
	}
	bottles := []color.RGBA{colIntBottleGr, colIntGoldDark, colIntCrimson, colIntBlue, colIntPewter}
	for row, shelfY := range []int{oy + 10, oy + 17} {
		baseY := shelfY - 1
		x := ox + 2
		i := 0
		for x < ox+29 {
			kind := tileHash(tx*19+i*7+row*31, 53+row*11) % 4
			col := bottles[tileHash(tx*5+i, row*13+7)%len(bottles)]
			if kind == 0 || kind == 1 {
				// Bottle: 3px body, 1px neck, bright left highlight.
				h := 4 + tileHash(tx+i, row+3)%2
				fillRectRGBA(img, x+1, baseY-h, 1, 2, colIntInk)
				fillRectRGBA(img, x, baseY-h+2, 3, h-2, colIntInk)
				fillRectRGBA(img, x, baseY-h+3, 3, h-4, col)
				setPx(img, x, baseY-h+3, blendToward(col, colIntCandle, 0.45))
				x += 5
			} else if kind == 2 {
				// Pewter tankard with handle and foam head.
				fillRectRGBA(img, x, baseY-4, 4, 5, colIntInk)
				fillRectRGBA(img, x, baseY-4, 3, 4, colIntPewter)
				fillRectRGBA(img, x, baseY-4, 3, 1, colIntCandle)
				setPx(img, x, baseY-3, colIntWoodHi)
				fillRectRGBA(img, x+3, baseY-3, 1, 2, colIntPewter)
				x += 6
			} else {
				// Small coloured jar / stacked cups.
				fillRectRGBA(img, x, baseY-3, 3, 4, colIntInk)
				fillRectRGBA(img, x, baseY-3, 2, 3, col)
				setPx(img, x, baseY-3, blendToward(col, colIntCandle, 0.5))
				x += 5
			}
			i++
		}
	}
	// Hanging iron rail with two hooks under the upper beam.
	fillRectRGBA(img, ox, oy+5, HDTilePx, 1, colIronDark)
	for _, hx := range []int{ox + 6, ox + 22} {
		fillRectRGBA(img, hx, oy+5, 1, 3, colIronMid)
		setPx(img, hx, oy+8, colIronHi)
	}
}

func drawTavernSideWall(img *image.RGBA, tx, ty, ox, oy int) {
	fillRectRGBA(img, ox, oy, HDTilePx, HDTilePx, colIntWoodDark)
	fillRectRGBA(img, ox+1, oy+2, HDTilePx-2, HDTilePx-4, colIntWoodMid)
	// Three vertical wainscot planks with bevels and subtle grain.
	for p := 0; p < 4; p++ {
		px := ox + 2 + p*7
		if px+6 >= ox+HDTilePx {
			break
		}
		base := colIntWoodMid
		switch tileHash(tx*7+p, ty*11+3) % 4 {
		case 0:
			base = blendToward(colIntWoodMid, colIntWoodLight, 0.28)
		case 1:
			base = blendToward(colIntWoodMid, colIntWoodDark, 0.25)
		case 2:
			base = blendToward(colIntWoodMid, colIntWoodLight, 0.12)
		}
		fillRectRGBA(img, px, oy+4, 5, HDTilePx-9, base)
		fillRectRGBA(img, px, oy+4, 5, 1, blendToward(base, colIntWoodHi, 0.4))
		fillRectRGBA(img, px, oy+4, 1, HDTilePx-9, blendToward(base, colIntWoodHi, 0.25))
		fillRectRGBA(img, px+5, oy+4, 1, HDTilePx-9, colIntWoodDark)
		for g := 0; g < 2; g++ {
			gy := oy + 7 + tileHash(px+g*3, ty*5+g)%17
			fillRectRGBA(img, px+1, gy, 3, 1, blendToward(base, colIntWoodDark, 0.35))
		}
	}
	fillRectRGBA(img, ox, oy+1, HDTilePx, 2, colIntInk)
	fillRectRGBA(img, ox, oy+3, HDTilePx, 1, colOakShadow)
	fillRectRGBA(img, ox, oy+HDTilePx-5, HDTilePx, 5, colOakDark)
	fillRectRGBA(img, ox, oy+HDTilePx-5, HDTilePx, 1, colIntInk)
	fillRectRGBA(img, ox, oy+HDTilePx-4, HDTilePx, 1, colOakMid)
	fillRectRGBA(img, ox, oy+HDTilePx-1, HDTilePx, 1, colIntInk)

	if ty == 3 || ty == 7 {
		drawWallSconce(img, ox+16, oy+14)
	}
}

func drawWallSconce(img *image.RGBA, cx, cy int) {
	// Iron wall plate + arm, wax candle and flame.
	fillRectRGBA(img, cx-2, cy, 5, 5, colIntInk)
	fillRectRGBA(img, cx-1, cy+1, 3, 3, colIronMid)
	setPx(img, cx-1, cy+1, colIronHi)
	fillRectRGBA(img, cx-1, cy-4, 3, 4, colIntInk)
	fillRectRGBA(img, cx, cy-4, 1, 4, colIntCandle)
	fillRectRGBA(img, cx-1, cy-7, 3, 3, colIntInk)
	fillRectRGBA(img, cx, cy-7, 1, 2, colIntFireHot)
	setPx(img, cx, cy-8, colIntGold)
}

// drawTavernFloor paints staggered 8px oak floorboards with coherent grain,
// knots, butt joints, wall-base ambient occlusion and a calm overall value so
// the room reads as a finished wood floor instead of pixel noise.
func drawTavernFloor(img *image.RGBA, tm *game.TileMap, tx, ty, ox, oy int) {
	wallAbove := ty > 0 && ty-1 < len(tm.Tiles) && tx < len(tm.Tiles[ty-1]) && isTavernWallTile(tm.Tiles[ty-1][tx])
	wallLeft := tx > 0 && ty < len(tm.Tiles) && tx-1 < len(tm.Tiles[ty]) && isTavernWallTile(tm.Tiles[ty][tx-1])
	wallRight := ty < len(tm.Tiles) && tx+1 < len(tm.Tiles[ty]) && isTavernWallTile(tm.Tiles[ty][tx+1])
	wallBelow := ty+1 < tm.Height && ty+1 < len(tm.Tiles) && tx < len(tm.Tiles[ty+1]) && isTavernWallTile(tm.Tiles[ty+1][tx])
	for py := 0; py < HDTilePx; py++ {
		for px := 0; px < HDTilePx; px++ {
			wx := ox + px
			wy := oy + py
			by := (wy + 3) % 8
			boardRow := (wy + 3) / 8
			jointStep := 96
			off := (boardRow * 29) % jointStep
			seg := (wx + off) / jointStep
			inSeg := (wx + off) % jointStep

			tone := tileHash(seg+boardRow*13, boardRow*7+5) % 7
			c := colOakMid
			switch tone {
			case 0:
				c = blendToward(colOakMid, colOakLight, 0.30)
			case 1:
				c = blendToward(colOakMid, colOakShadow, 0.18)
			case 2:
				c = blendToward(colOakMid, color.RGBA{0x88, 0x5A, 0x36, 0xFF}, 0.32)
			case 3:
				c = colOakMid
			case 4:
				c = blendToward(colOakMid, colOakLight, 0.14)
			case 5:
				c = blendToward(colOakMid, colOakShadow, 0.08)
			default:
				c = blendToward(colOakMid, colOakDark, 0.10)
			}

			// Board edges: subtle groove + lit upper lip + shaded lower lip.
			switch by {
			case 0:
				c = colOakDark
			case 1:
				c = blendToward(c, colOakHi, 0.22)
			case 6:
				c = blendToward(c, colOakDark, 0.28)
			case 7:
				c = blendToward(c, colOakDark, 0.42)
			}

			// Coherent horizontal grain streaks.
			if by == 3 || by == 4 {
				if tileHash((wx+boardRow*5)/5, boardRow*7+by)%11 == 0 {
					c = blendToward(c, colOakShadow, 0.32)
				}
			}
			if by == 2 || by == 5 {
				if tileHash((wx+boardRow*3)/7, boardRow*11+by)%17 == 0 {
					c = blendToward(c, colOakLight, 0.22)
				}
			}
			// Occasional knot per plank segment.
			if tileHash(seg*3+boardRow, boardRow*5+11)%5 == 0 && by >= 2 && by <= 5 {
				kx := 10 + tileHash(seg+boardRow*17, boardRow)%76
				d := inSeg - kx
				if d == 0 {
					c = colOakDark
				} else if d == -1 || d == 1 {
					c = blendToward(c, colOakShadow, 0.55)
				}
			}

			// Staggered butt joint (1px dark seam, 1px lit edge after it).
			if inSeg == 0 {
				c = colOakInk
			} else if inSeg == 1 {
				c = blendToward(c, colOakHi, 0.22)
			}

			// Wall-base ambient occlusion.
			if wallAbove && py < 10 {
				f := float64(10-py) / 10.0 * 0.55
				c = blendToward(c, colIntWarmDark, f)
			}
			if wallLeft && px < 7 {
				f := float64(7-px) / 7.0 * 0.45
				c = blendToward(c, colIntWarmDark, f)
			}
			if wallRight && HDTilePx-1-px < 7 {
				f := float64(7-(HDTilePx-1-px)) / 7.0 * 0.45
				c = blendToward(c, colIntWarmDark, f)
			}
			if wallBelow && py >= HDTilePx-4 {
				f := float64(py-(HDTilePx-5)) / 4.0 * 0.30
				c = blendToward(c, colIntWarmDark, f)
			}
			setPx(img, ox+px, oy+py, c)
		}
	}
}

// drawTavernRugArea paints the central tavern rug as one continuous area with
// a braided gold border, woven field, corner ornaments and a central medallion
// instead of a ring of separately bordered carpet tiles.
func drawTavernRugArea(img *image.RGBA, rx0, ry0, rx1, ry1 int) {
	// Soft drop shadow on the surrounding floorboards.
	for d := 1; d <= 4; d++ {
		a := float64(5-d) / 4.0 * 0.34
		for x := rx0 - d; x < rx1+d; x++ {
			darkenPixel(img, x, ry0-d, a)
			darkenPixel(img, x, ry1+d-1, a)
		}
		for y := ry0 - d; y < ry1+d; y++ {
			darkenPixel(img, rx0-d, y, a)
			darkenPixel(img, rx1+d-1, y, a)
		}
	}
	w, h := rx1-rx0, ry1-ry0
	// Outer band + inner crimson field.
	fillRectRGBA(img, rx0, ry0, w, h, colIntCrimsonDk)
	// Gold braid border.
	gold := colIntGold
	goldDk := colIntGoldDark
	fillRectRGBA(img, rx0+3, ry0+3, w-6, 2, goldDk)
	fillRectRGBA(img, rx0+3, ry1-5, w-6, 2, goldDk)
	fillRectRGBA(img, rx0+3, ry0+3, 2, h-6, goldDk)
	fillRectRGBA(img, rx1-5, ry0+3, 2, h-6, goldDk)
	fillRectRGBA(img, rx0+4, ry0+4, w-8, 1, gold)
	fillRectRGBA(img, rx0+4, ry1-5, w-8, 1, gold)
	fillRectRGBA(img, rx0+4, ry0+4, 1, h-8, gold)
	fillRectRGBA(img, rx1-5, ry0+4, 1, h-8, gold)
	// Inner dark band and field.
	fillRectRGBA(img, rx0+6, ry0+6, w-12, h-12, colIntCrimsonDk)
	fieldX0, fieldY0 := rx0+9, ry0+9
	fieldW, fieldH := w-18, h-18
	fillRectRGBA(img, fieldX0, fieldY0, fieldW, fieldH, colIntCrimson)
	// Low-contrast diagonal weave.
	for y := fieldY0; y < fieldY0+fieldH; y++ {
		for x := fieldX0; x < fieldX0+fieldW; x++ {
			d := (x + y) % 16
			if d == 0 {
				c := img.RGBAAt(x, y)
				img.SetRGBA(x, y, blendToward(c, colIntCrimsonDk, 0.20))
			} else if d == 8 {
				c := img.RGBAAt(x, y)
				img.SetRGBA(x, y, blendToward(c, colIntRose, 0.10))
			}
		}
	}
	// Gold corner squares on the outer band.
	for _, cx := range []int{rx0 + 4, rx1 - 6} {
		for _, cy := range []int{ry0 + 4, ry1 - 6} {
			fillRectRGBA(img, cx, cy, 2, 2, colIntGold)
		}
	}
	// Central medallion sits in the lower half of the rug so the dining table
	// placed on the upper-centre rug tiles does not hide it.
	cx, motiveY := (rx0+rx1)/2, ry1-39
	drawRugDiamond(img, cx, motiveY, 30, 20, colIntCrimsonDk, colIntGold, colIntGoldDark)
	drawRugDiamond(img, cx, motiveY, 16, 10, colIntCrimson, colIntGoldDark, colIntCrimsonDk)
	fillRectRGBA(img, cx-2, motiveY-2, 5, 5, colIntGold)
	fillRectRGBA(img, cx-1, motiveY-1, 3, 3, colIntCrimsonDk)
	setPx(img, cx, motiveY, colIntGold)
	// Flanking lozenges aligned with the medallion.
	for _, dx := range []int{-64, 64} {
		drawRugDiamond(img, cx+dx, motiveY, 11, 8, colIntCrimsonDk, colIntGoldDark, colIntCrimsonDk)
		fillRectRGBA(img, cx+dx-1, motiveY-1, 3, 3, colIntGold)
	}
	// Corner sprigs.
	for _, sx := range []int{-1, 1} {
		for _, sy := range []int{-1, 1} {
			x := cx + sx*(fieldW/2-22)
			y := ry0 + fieldH/2 + sy*(fieldH/2-18)
			fillRectRGBA(img, x-3, y, 7, 1, colIntGoldDark)
			fillRectRGBA(img, x, y-3, 1, 7, colIntGoldDark)
			setPx(img, x, y, colIntGold)
		}
	}
}

func drawRugDiamond(img *image.RGBA, cx, cy, rx, ry int, fill, edge, inner color.RGBA) {
	for y := -ry; y <= ry; y++ {
		for x := -rx; x <= rx; x++ {
			d := math.Abs(float64(x))/float64(rx) + math.Abs(float64(y))/float64(ry)
			if d > 1.0 {
				continue
			}
			c := fill
			if d > 0.82 {
				c = edge
			} else if rx > 12 && d > 0.72 {
				c = inner
			}
			setPx(img, cx+x, cy+y, c)
		}
	}
}

func darkenPixel(img *image.RGBA, x, y int, amount float64) {
	if amount <= 0 || !image.Pt(x, y).In(img.Bounds()) {
		return
	}
	c := img.RGBAAt(x, y)
	img.SetRGBA(x, y, blendToward(c, colIntWarmDark, amount))
}

// drawTavernExit renders the '<' run as one wide doorway: threshold tiles on
// the sides and an arched oak door with iron fittings on the centre tile.
func drawTavernExit(img *image.RGBA, tm *game.TileMap, tx, ty, ox, oy int) {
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
		drawTavernSideWall(img, tx, ty, ox, oy)
		fillRectRGBA(img, ox, oy+HDTilePx-8, HDTilePx, 8, colIntWoodDark)
		fillRectRGBA(img, ox+2, oy+HDTilePx-8, HDTilePx-4, 2, colIntWoodLight)
		fillRectRGBA(img, ox+2, oy+HDTilePx-8, HDTilePx-4, 1, colOakInk)
		return
	}

	fillRectRGBA(img, ox, oy, HDTilePx, HDTilePx, colIntWoodDark)
	// Dark doorway recess behind the leaf.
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
	// Timber door frame.
	fillRectRGBA(img, ox+3, oy+2, 3, HDTilePx-2, colIntWoodDark)
	fillRectRGBA(img, ox+HDTilePx-6, oy+2, 3, HDTilePx-2, colIntWoodDark)
	fillRectRGBA(img, ox+3, oy+1, HDTilePx-6, 3, colIntWoodDark)
	fillRectRGBA(img, ox+4, oy+3, 1, HDTilePx-5, colIntWoodLight)
	fillRectRGBA(img, ox+HDTilePx-5, oy+3, 1, HDTilePx-5, colIntWoodDark)
	fillRectRGBA(img, ox+3, oy+1, HDTilePx-6, 1, colIntInk)
	// Oak door leaf: vertical planks + iron straps + ring handle.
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
	fillRectRGBA(img, ox+6, oy+22, 20, 1, colIronMid)
	setPx(img, ox+22, oy+17, colBrass)
	setPx(img, ox+23, oy+17, colBrass)
	setPx(img, ox+22, oy+18, colIronDark)
	setPx(img, ox+23, oy+18, colIronDark)
	// Stone threshold strip.
	fillRectRGBA(img, ox, oy+HDTilePx-3, HDTilePx, 3, colWallDeep)
	fillRectRGBA(img, ox, oy+HDTilePx-3, HDTilePx, 1, colWallLight)
}

// ---------------------------------------------------------------------------
// Chapel interior
// ---------------------------------------------------------------------------

func drawChapelTile(img *image.RGBA, tm *game.TileMap, tx, ty int, ch rune, ox, oy int) {
	switch ch {
	case '#':
		if ty == 0 {
			drawChapelNorthWall(img, tm, tx, ty, ox, oy)
		} else {
			drawChapelSideWall(img, tx, ty, ox, oy)
		}
	case '<':
		drawChapelExit(img, tm, tx, ty, ox, oy)
	case 'C':
		drawChapelFloor(img, tm, tx, ty, ox, oy)
	default:
		drawChapelFloor(img, tm, tx, ty, ox, oy)
	}
}

func isTavernWallTile(ch rune) bool { return ch == '#' || ch == '|' || ch == '-' }

func isTavernWindow(tx int) bool { return tx == 6 || tx == 18 || tx == 24 }
func isChapelWindow(tx int) bool { return tx == 4 || tx == 11 || tx == 18 }

// drawChapelNorthWall paints coursed ashlar (same limestone ramp as the HD
// exterior walls) with buttresses, pointed stained-glass lancets, banners and
// stone saint niches.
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
	// Fluted buttress every third tile (skipped where a stained-glass lancet sits).
	if tx%3 == 0 && !isChapelWindow(tx) {
		// Shadow cast to the right of the pier.
		for y := oy + 2; y < oy+HDTilePx; y++ {
			setPx(img, ox+23, y, blendToward(img.RGBAAt(ox+23, y), colWallDeep, 0.45))
		}
		// Capital + shaft + base.
		fillRectRGBA(img, ox+8, oy, 15, 5, colWallLight)
		fillRectRGBA(img, ox+8, oy, 15, 1, colWallCap)
		fillRectRGBA(img, ox+8, oy+4, 15, 1, colWallShadow)
		fillRectRGBA(img, ox+9, oy+5, 12, 23, colWallLight)
		fillRectRGBA(img, ox+9, oy+5, 1, 23, colWallHi)
		fillRectRGBA(img, ox+20, oy+5, 1, 23, colWallShadow)
		for _, fx := range []int{12, 16} {
			fillRectRGBA(img, ox+fx, oy+7, 1, 19, colWallShadow)
		}
		for y := oy + 8; y < oy+26; y += 8 {
			fillRectRGBA(img, ox+9, y, 12, 1, colWallMortar)
		}
		fillRectRGBA(img, ox+7, oy+27, 17, 5, colWallMid)
		fillRectRGBA(img, ox+7, oy+27, 17, 1, colWallCap)
		fillRectRGBA(img, ox+7, oy+31, 17, 1, colWallDeep)
	}
	// Stained-glass lancet windows.
	if isChapelWindow(tx) {
		drawChapelLancet(img, ox, oy)
	}
	// Hanging banners and saint niches on free wall bays.
	switch tx {
	case 7, 14:
		drawChapelBanner(img, ox, oy)
	case 1, 20:
		drawChapelNicheStatue(img, ox, oy)
	}
	// Wall-base shadow onto floor.
	for i := 0; i < HDTilePx; i++ {
		setPx(img, ox+i, oy+HDTilePx-1, color.RGBA{0x14, 0x0E, 0x0A, 140})
		setPx(img, ox+i, oy+HDTilePx-2, color.RGBA{0x14, 0x0E, 0x0A, 70})
	}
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

func drawChapelSideWall(img *image.RGBA, tx, ty, ox, oy int) {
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
	if ty == 3 || ty == 7 {
		drawWallSconce(img, ox+16, oy+14)
	}
}

// drawChapelFloor paints checkered pale-marble flagstones with soft bevels,
// coherent veining, scuffs and wall-base AO.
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

// drawChapelRunnerArea paints the crimson nave carpet as one continuous
// runner with gold braid borders and a chain of lozenge medallions.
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
	// Repeating gold-bordered lozenges down the centre.
	cx := (rx0 + rx1) / 2
	for i, cy := range []int{ry0 + 34, ry0 + 86, (ry0 + ry1) / 2, ry1 - 86, ry1 - 34} {
		rx, ry := 14, 18
		if i == 2 {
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
		drawChapelSideWall(img, tx, ty, ox, oy)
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

// ---------------------------------------------------------------------------
// Lighting, shadows and shared helpers
// ---------------------------------------------------------------------------

func interiorSceneLighting(tm *game.TileMap, zone game.ZoneType, props []InteriorProp) ([]interiorGlow, []interiorBeam) {
	var glows []interiorGlow
	var beams []interiorBeam
	warm := color.RGBA{0xF5, 0xC8, 0x5A, 0xFF}
	if tm == nil {
		return glows, beams
	}
	switch zone {
	case game.ZoneTavern:
		// Warm floor pools under the mullioned windows.
		for tx := 0; tx < tm.Width; tx++ {
			if !isTavernWindow(tx) {
				continue
			}
			x := tx*HDTilePx + HDTilePx/2
			glows = append(glows, interiorGlow{x: x, y: 40, col: warm, radius: 125, str: 0.42, minY: 32})
			glows = append(glows, interiorGlow{x: x, y: 12, col: color.RGBA{0xFF, 0xE0, 0x9C, 0xFF}, radius: 46, str: 0.24})
		}
		// Marker-derived lighting: fireplace, bar lantern, dining candles, sconces.
		for _, p := range props {
			switch p.ID {
			case "tavern_hearth":
				glows = append(glows,
					interiorGlow{x: int(p.FootX), y: int(p.FootY - p.TargetH*0.42), col: colIntFire, radius: 155, str: 0.52, minY: 12},
					interiorGlow{x: int(p.FootX), y: int(p.FootY - p.TargetH*0.30), col: colIntFireHot, radius: 78, str: 0.30, minY: 20},
				)
			case "tavern_bar":
				glows = append(glows, interiorGlow{x: int(p.FootX), y: int(p.FootY - p.TargetH*0.56), col: warm, radius: 128, str: 0.34, minY: 8})
			case "tavern_table":
				glows = append(glows, interiorGlow{x: int(p.FootX), y: int(p.FootY - p.TargetH*0.70), col: warm, radius: 62, str: 0.26, minY: 32})
			}
		}
		for _, ty := range []int{3, 7} {
			if ty <= 0 || ty >= tm.Height || ty >= len(tm.Tiles) {
				continue
			}
			for tx := 0; tx < len(tm.Tiles[ty]); tx++ {
				ch := tm.Tiles[ty][tx]
				if ch == '#' || ch == '|' {
					glows = append(glows, interiorGlow{
						x: tx*HDTilePx + 16, y: ty*HDTilePx + 8,
						col: colIntCandle, radius: 84, str: 0.30,
					})
				}
			}
		}
	case game.ZoneChapel:
		// Coloured floor pools + light shafts from the three stained-glass lancets.
		for tx := 0; tx < tm.Width; tx++ {
			if !isChapelWindow(tx) {
				continue
			}
			x := tx*HDTilePx + HDTilePx/2
			reach := 130
			if tx == 11 {
				reach = 168
			}
			beams = append(beams,
				interiorBeam{x0: x - 9, y0: 34, y1: reach, halfW: 7.0, slant: 0.14, col: color.RGBA{0x6E, 0x90, 0xE8, 0xFF}, str: 0.34},
				interiorBeam{x0: x, y0: 34, y1: reach, halfW: 7.5, slant: 0.14, col: color.RGBA{0xFF, 0xCE, 0x66, 0xFF}, str: 0.31},
				interiorBeam{x0: x + 9, y0: 34, y1: reach, halfW: 7.0, slant: 0.14, col: color.RGBA{0xE8, 0x6A, 0x78, 0xFF}, str: 0.28},
			)
			glows = append(glows, interiorGlow{x: x, y: 90, col: color.RGBA{0xA8, 0xC0, 0xF2, 0xFF}, radius: 100, str: 0.20, minY: 32})
		}
		for _, p := range props {
			switch p.ID {
			case "chapel_candelabra":
				glows = append(glows, interiorGlow{
					x: int(p.FootX), y: int(p.FootY - p.TargetH*0.78),
					col: color.RGBA{0xFF, 0xD0, 0x7A, 0xFF}, radius: 92, str: 0.36,
				})
			case "chapel_altar":
				glows = append(glows, interiorGlow{
					x: int(p.FootX), y: int(p.FootY - p.TargetH*0.52),
					col: color.RGBA{0xFF, 0xDD, 0x96, 0xFF}, radius: 132, str: 0.36, minY: 6,
				})
			}
		}
		for _, ty := range []int{3, 7} {
			for _, tx := range []int{0, tm.Width - 1} {
				if ty > 0 && ty < tm.Height && tx >= 0 && tx < len(tm.Tiles[ty]) && tm.Tiles[ty][tx] == '#' {
					glows = append(glows, interiorGlow{
						x: tx*HDTilePx + 16, y: ty*HDTilePx + 8,
						col: color.RGBA{0xFF, 0xD8, 0x94, 0xFF}, radius: 82, str: 0.30,
					})
				}
			}
		}
	}
	return glows, beams
}

func applyInteriorAmbient(img *image.RGBA, zone game.ZoneType) {
	b := img.Bounds()
	var tint color.RGBA
	var amt float64
	switch zone {
	case game.ZoneTavern:
		tint = color.RGBA{0xFF, 0xDC, 0xB4, 0xFF}
		amt = 0.055
	case game.ZoneChapel:
		tint = color.RGBA{0xB8, 0xC8, 0xE2, 0xFF}
		amt = 0.075
	default:
		return
	}
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := img.RGBAAt(x, y)
			img.SetRGBA(x, y, blendToward(c, tint, amt))
		}
	}
}

func applyInteriorGlows(img *image.RGBA, glows []interiorGlow) {
	b := img.Bounds()
	for _, g := range glows {
		for dy := -g.radius; dy <= g.radius; dy++ {
			y := g.y + dy
			if y < b.Min.Y || y >= b.Max.Y || y < g.minY {
				continue
			}
			for dx := -g.radius; dx <= g.radius; dx++ {
				x := g.x + dx
				if x < b.Min.X || x >= b.Max.X {
					continue
				}
				d := math.Sqrt(float64(dx*dx+dy*dy)) / float64(g.radius)
				if d >= 1.0 {
					continue
				}
				fall := (1.0 - d) * (1.0 - d)
				a := fall * g.str
				if a <= 0.004 {
					continue
				}
				c := img.RGBAAt(x, y)
				img.SetRGBA(x, y, blendToward(c, g.col, a))
			}
		}
	}
}

func applyInteriorBeams(img *image.RGBA, beams []interiorBeam) {
	b := img.Bounds()
	for _, bm := range beams {
		length := float64(bm.y1 - bm.y0)
		if length <= 0 {
			continue
		}
		for y := bm.y0; y <= bm.y1; y++ {
			if y < b.Min.Y || y >= b.Max.Y {
				continue
			}
			t := float64(y-bm.y0) / length
			half := bm.halfW * (0.55 + 0.75*t)
			fade := math.Pow(1.0-t, 1.25)
			cx := float64(bm.x0) + bm.slant*float64(y-bm.y0)
			x0 := int(math.Floor(cx - half))
			x1 := int(math.Ceil(cx + half))
			if x0 < b.Min.X {
				x0 = b.Min.X
			}
			if x1 >= b.Max.X {
				x1 = b.Max.X - 1
			}
			for x := x0; x <= x1; x++ {
				dist := math.Abs(float64(x) - cx)
				if dist >= half {
					continue
				}
				side := 1.0 - dist/half
				a := side * side * bm.str * fade
				if a <= 0.004 {
					continue
				}
				c := img.RGBAAt(x, y)
				img.SetRGBA(x, y, blendToward(c, bm.col, a))
			}
		}
	}
}

// applyChapelFloorPools projects soft coloured stained-glass pools onto the
// floor beneath each lancet (blue / amber / crimson overlapping panes).
func applyChapelFloorPools(img *image.RGBA, tm *game.TileMap) {
	if tm == nil {
		return
	}
	for tx := 0; tx < tm.Width; tx++ {
		if !isChapelWindow(tx) {
			continue
		}
		x := tx*HDTilePx + HDTilePx/2
		softEllipseLight(img, float64(x-13), 82, 18, 25, color.RGBA{0x6E, 0x90, 0xE8, 0xFF}, 0.20)
		softEllipseLight(img, float64(x), 84, 20, 28, color.RGBA{0xFF, 0xCE, 0x66, 0xFF}, 0.18)
		softEllipseLight(img, float64(x+13), 82, 18, 25, color.RGBA{0xE8, 0x6A, 0x78, 0xFF}, 0.18)
	}
}

func softEllipseLight(img *image.RGBA, cx, cy float64, rx, ry float64, col color.RGBA, str float64) {
	b := img.Bounds()
	x0 := int(math.Floor(cx - rx))
	x1 := int(math.Ceil(cx + rx))
	y0 := int(math.Floor(cy - ry))
	y1 := int(math.Ceil(cy + ry))
	for y := y0; y <= y1; y++ {
		if y < b.Min.Y || y >= b.Max.Y || y < HDTilePx+2 { // floor only, below the north wall
			continue
		}
		for x := x0; x <= x1; x++ {
			if x < b.Min.X || x >= b.Max.X {
				continue
			}
			dx := (float64(x) - cx) / rx
			dy := (float64(y) - cy) / ry
			d := dx*dx + dy*dy
			if d >= 1.0 {
				continue
			}
			a := (1.0 - d) * (1.0 - d) * str
			if a <= 0.004 {
				continue
			}
			c := img.RGBAAt(x, y)
			img.SetRGBA(x, y, blendToward(c, col, a))
		}
	}
}

func interiorPropShadowFootprint(id string) (rx, ry, cyOff, strength float64) {
	switch id {
	case "tavern_hearth":
		return 34, 9, -2, 0.42
	case "tavern_bar":
		return 56, 10, -3, 0.44
	case "tavern_table":
		return 44, 10, -2, 0.42
	case "tavern_bed":
		return 24, 18, -12, 0.40
	case "barrel":
		return 15, 6, -1, 0.42
	case "planter":
		return 20, 6, -1, 0.34
	case "chapel_altar":
		return 44, 10, -2, 0.42
	case "chapel_pew":
		return 42, 8, -2, 0.40
	case "chapel_candelabra":
		return 12, 4, -1, 0.34
	case "chapel_font":
		return 16, 5, -1, 0.34
	default:
		return 16, 6, -1, 0.36
	}
}

func applyInteriorPropShadows(img *image.RGBA, props []InteriorProp) {
	for _, p := range props {
		rx, ry, cyOff, strength := interiorPropShadowFootprint(p.ID)
		drawSoftEllipseShadow(img, p.FootX, p.FootY+cyOff, rx, ry, strength)
	}
}

func drawSoftEllipseShadow(img *image.RGBA, cx, cy, rx, ry, strength float64) {
	b := img.Bounds()
	x0 := int(math.Floor(cx - rx))
	x1 := int(math.Ceil(cx + rx))
	y0 := int(math.Floor(cy - ry))
	y1 := int(math.Ceil(cy + ry))
	for y := y0; y <= y1; y++ {
		if y < b.Min.Y || y >= b.Max.Y {
			continue
		}
		for x := x0; x <= x1; x++ {
			if x < b.Min.X || x >= b.Max.X {
				continue
			}
			dx := (float64(x) - cx) / rx
			dy := (float64(y) - cy) / ry
			d := dx*dx + dy*dy
			if d >= 1.0 {
				continue
			}
			a := (1.0 - d) * (1.0 - d) * strength
			if a <= 0.004 {
				continue
			}
			c := img.RGBAAt(x, y)
			img.SetRGBA(x, y, blendToward(c, color.RGBA{0x14, 0x10, 0x0E, 0xFF}, a))
		}
	}
}

func applyInteriorVignette(img *image.RGBA, zone game.ZoneType) {
	b := img.Bounds()
	var vigCol color.RGBA
	switch zone {
	case game.ZoneTavern:
		vigCol = color.RGBA{0x12, 0x0F, 0x1A, 0xFF}
	case game.ZoneChapel:
		vigCol = color.RGBA{0x0C, 0x11, 0x1E, 0xFF}
	default:
		vigCol = colIntWarmDark
	}
	const edgeRange = 38.0
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			edge := math.Min(float64(x-b.Min.X), math.Min(float64(b.Max.X-1-x), math.Min(float64(y-b.Min.Y), float64(b.Max.Y-1-y))))
			if edge >= edgeRange {
				continue
			}
			t := 1.0 - edge/edgeRange
			a := math.Pow(t, 1.7) * 0.44
			c := img.RGBAAt(x, y)
			img.SetRGBA(x, y, blendToward(c, vigCol, a))
		}
	}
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
	if t < 0 {
		t = 0
	}
	if t > 1 {
		t = 1
	}
	mix := func(a, b uint8) uint8 {
		return uint8(float64(a)*(1-t) + float64(b)*t)
	}
	return color.RGBA{mix(c.R, target.R), mix(c.G, target.G), mix(c.B, target.B), 255}
}
