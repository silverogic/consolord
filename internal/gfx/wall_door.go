package gfx

import (
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/silverogic/consolord/internal/game"
)

// Cardinal wall-connection bitmask flags for seamless 32x32 HD stone wall autotiling.
const (
	WallConnN = 1 << 0
	WallConnE = 1 << 1
	WallConnS = 1 << 2
	WallConnW = 1 << 3
)

// Diagonal wall-connection bitmask flags for smooth concave inner-corner miters.
const (
	WallDiagNE = 1 << 0
	WallDiagSE = 1 << 1
	WallDiagSW = 1 << 2
	WallDiagNW = 1 << 3
)

// DoorStyle selects the architectural style of a high-resolution building or wall doorway.
type DoorStyle string

const (
	DoorStyleTavern DoorStyle = "tavern"
	DoorStyleChapel DoorStyle = "chapel"
	DoorStyleArch   DoorStyle = "arch"
)

const (
	// Native pixel dimensions for high-res doorway overlays (matched to HD wall & building pixel density).
	HDDoorW = 40
	HDDoorH = 52

	// Padding added around building sprites when baking contour-hugging contact shadows.
	BuildingShadowPadX = 12
	BuildingShadowPadB = 16
)

// Warm medieval limestone palette matched to wall.png, chapel.png, and watchtower.png
// (uses warm dark brown #231B17 ink, never harsh pure black).
var (
	colWallInk      = color.RGBA{0x23, 0x1B, 0x17, 0xFF}
	colWallMortar   = color.RGBA{0x3E, 0x36, 0x2D, 0xFF}
	colWallDeep     = color.RGBA{0x4E, 0x46, 0x3B, 0xFF}
	colWallShadow   = color.RGBA{0x61, 0x58, 0x4B, 0xFF}
	colWallMid      = color.RGBA{0x7A, 0x70, 0x60, 0xFF}
	colWallMidWarm  = color.RGBA{0x83, 0x78, 0x66, 0xFF}
	colWallLight    = color.RGBA{0x99, 0x8E, 0x7A, 0xFF}
	colWallHi       = color.RGBA{0xB4, 0xA8, 0x90, 0xFF}
	colWallCap      = color.RGBA{0xC4, 0xB8, 0x9F, 0xFF}
	colWallMossDark = color.RGBA{0x45, 0x57, 0x2C, 0xFF}
	colWallMossMid  = color.RGBA{0x62, 0x76, 0x3B, 0xFF}

	// Oak timber & forged iron palette matched to tavern.png and chapel.png doors.
	colOakInk    = color.RGBA{0x23, 0x1B, 0x17, 0xFF}
	colOakDark   = color.RGBA{0x43, 0x29, 0x18, 0xFF}
	colOakShadow = color.RGBA{0x5A, 0x38, 0x21, 0xFF}
	colOakMid    = color.RGBA{0x75, 0x4B, 0x2C, 0xFF}
	colOakLight  = color.RGBA{0x8F, 0x61, 0x3B, 0xFF}
	colOakHi     = color.RGBA{0xAA, 0x7A, 0x4E, 0xFF}
	colIronDark  = color.RGBA{0x2C, 0x29, 0x28, 0xFF}
	colIronMid   = color.RGBA{0x4B, 0x48, 0x47, 0xFF}
	colIronHi    = color.RGBA{0x74, 0x71, 0x6F, 0xFF}
	colBrass     = color.RGBA{0xD6, 0xA6, 0x4E, 0xFF}
)

func isWallOrGateTile(tm *game.TileMap, tx, ty int) bool {
	if tm == nil || ty < 0 || ty >= tm.Height || tx < 0 || tx >= len(tm.Tiles[ty]) {
		return false
	}
	base := tm.BaseAt(tx, ty)
	if base == '#' {
		return true
	}
	ch := tm.Tiles[ty][tx]
	return ch == '>' || ch == '<' || ch == '1' || ch == '2'
}

// WallConnMask returns the 4-way cardinal wall connection bitmask for (tx, ty).
func WallConnMask(tm *game.TileMap, tx, ty int) int {
	mask := 0
	if isWallOrGateTile(tm, tx, ty-1) {
		mask |= WallConnN
	}
	if isWallOrGateTile(tm, tx+1, ty) {
		mask |= WallConnE
	}
	if isWallOrGateTile(tm, tx, ty+1) {
		mask |= WallConnS
	}
	if isWallOrGateTile(tm, tx-1, ty) {
		mask |= WallConnW
	}
	return mask
}

// WallDiagMask returns the 4-way diagonal wall connection bitmask for (tx, ty)
// so concave inner corners miter seamlessly on 1-tile ramparts while staying
// flush inside solid multi-tile wall masses.
func WallDiagMask(tm *game.TileMap, tx, ty int) int {
	diag := 0
	if isWallOrGateTile(tm, tx+1, ty-1) {
		diag |= WallDiagNE
	}
	if isWallOrGateTile(tm, tx+1, ty+1) {
		diag |= WallDiagSE
	}
	if isWallOrGateTile(tm, tx-1, ty+1) {
		diag |= WallDiagSW
	}
	if isWallOrGateTile(tm, tx-1, ty-1) {
		diag |= WallDiagNW
	}
	return diag
}

// wallPix helpers for crisp RGBA drawing.
func setPx(img *image.RGBA, x, y int, c color.RGBA) {
	if c.A == 0 || !image.Pt(x, y).In(img.Bounds()) {
		return
	}
	if c.A == 255 {
		img.SetRGBA(x, y, c)
		return
	}
	dst := img.RGBAAt(x, y)
	a := uint32(c.A)
	inv := 255 - a
	outA := a + (uint32(dst.A)*inv)/255
	if outA == 0 {
		return
	}
	r := (uint32(c.R)*a + uint32(dst.R)*uint32(dst.A)*inv/255) / outA
	g := (uint32(c.G)*a + uint32(dst.G)*uint32(dst.A)*inv/255) / outA
	b := (uint32(c.B)*a + uint32(dst.B)*uint32(dst.A)*inv/255) / outA
	img.SetRGBA(x, y, color.RGBA{uint8(min(255, int(r))), uint8(min(255, int(g))), uint8(min(255, int(b))), uint8(min(255, int(outA)))})
}

func fillRectRGBA(img *image.RGBA, x, y, w, h int, c color.RGBA) {
	for yy := y; yy < y+h; yy++ {
		for xx := x; xx < x+w; xx++ {
			setPx(img, xx, yy, c)
		}
	}
}

// drawStoneBlock draws a single beveled medieval ashlar stone block with subtle pixel texture.
func drawStoneBlock(img *image.RGBA, x, y, w, h int, seed int, topLit, deep bool) {
	if w <= 0 || h <= 0 {
		return
	}
	base := colWallMid
	switch tileHash(seed, x*7+y*13) % 5 {
	case 0:
		base = colWallMidWarm
	case 1:
		base = colWallLight
	case 2:
		base = colWallShadow
	}
	if deep {
		base = colWallShadow
		if tileHash(seed+3, x*5+y*11)%3 == 0 {
			base = colWallDeep
		}
	}
	fillRectRGBA(img, x, y, w, h, base)

	// Top highlight bevel + left subtle bevel
	hi := colWallLight
	if topLit {
		hi = colWallHi
	}
	if deep {
		hi = colWallMid
	}
	fillRectRGBA(img, x, y, w, 1, hi)
	if w >= 4 {
		fillRectRGBA(img, x, y+1, 1, max(1, h-2), hi)
	}
	// Bottom & right recessed bevel
	sh := colWallShadow
	if deep {
		sh = colWallDeep
	}
	if h >= 3 {
		fillRectRGBA(img, x, y+h-1, w, 1, sh)
	}
	if w >= 4 {
		fillRectRGBA(img, x+w-1, y+1, 1, max(1, h-1), sh)
	}

	// Subtle limestone grain speckle inside block
	for dy := 1; dy < h-1; dy++ {
		for dx := 1; dx < w-1; dx++ {
			v := tileHash(seed+dx*19, y*23+dy*31) % 17
			if v == 0 {
				setPx(img, x+dx, y+dy, hi)
			} else if v == 1 {
				setPx(img, x+dx, y+dy, sh)
			}
		}
	}
}

// RenderHDWallRGBA generates a crisp 32x32 medieval stone wall tile for the given
// 4-way neighbor connection mask and deterministic variant (0..3).
// Defaults to exposed inner corners (1-tile-thick rampart style).
func RenderHDWallRGBA(mask int, variant int) *image.RGBA {
	return RenderHDWallWithCornersRGBA(mask, 0, variant)
}

// RenderHDWallWithCornersRGBA generates a crisp 32x32 medieval stone wall tile
// with unified 8px ashlar courses (y=0,8,16,24), continuous 4px vertical coping
// rails along all exposed vertical edges, dressed outer corner capstones, and
// 90-degree mitered inner-corner junctions wherever adjacent cardinal walls meet
// around an open diagonal.
func RenderHDWallWithCornersRGBA(mask int, diagMask int, variant int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, HDTilePx, HDTilePx))
	hasN := mask&WallConnN != 0
	hasE := mask&WallConnE != 0
	hasS := mask&WallConnS != 0
	hasW := mask&WallConnW != 0

	diagNE := diagMask&WallDiagNE != 0
	diagSE := diagMask&WallDiagSE != 0
	diagSW := diagMask&WallDiagSW != 0
	diagNW := diagMask&WallDiagNW != 0

	// Start with warm mortar base (preserves unified horizontal mortar rows y=7,15,23,31)
	fillRectRGBA(img, 0, 0, HDTilePx, HDTilePx, colWallMortar)

	isVerticalOnly := (hasN || hasS) && !hasE && !hasW
	isPillar := mask == 0
	isInteriorBlock := hasN && hasE && hasS && hasW && diagNE && diagSE && diagSW && diagNW

	// 1. Fill unified 4-course ashlar masonry body (rows 0..7, 8..15, 16..23, 24..31).
	// Every tile uses the exact same horizontal mortar rows (7, 15, 23, 31) so brick
	// courses lock cleanly across horizontal-to-corner-to-vertical seams.
	for course := 0; course < 4; course++ {
		cy := course * 8
		bh := 7
		deep := course == 3 && !hasS && !isVerticalOnly
		if isInteriorBlock {
			deep = false
		}

		if isVerticalOnly || isPillar {
			// Vertical stacked rampart/pillar: center ashlar column x=6..25 flanked by 4px coping rails
			var splits []int
			if course%2 == 0 {
				splits = []int{6, 16, 26}
			} else {
				splits = []int{6, 12, 20, 26}
			}
			for i := 0; i < len(splits)-1; i++ {
				bx := splits[i]
				bw := splits[i+1] - bx - 1
				drawStoneBlock(img, bx, cy, bw, bh, variant*101+course*17+i*7, course == 0 && !hasN, deep)
			}
		} else {
			var splits []int
			if course%2 == 0 {
				splits = []int{0, 11, 22, 32}
			} else {
				splits = []int{0, 6, 17, 27, 32}
			}
			for i := 0; i < len(splits)-1; i++ {
				bx := splits[i]
				bw := splits[i+1] - bx
				if i < len(splits)-2 {
					bw-- // 1px vertical mortar joint
				}
				drawStoneBlock(img, bx, cy, bw, bh, variant*97+course*29+i*11, course == 1 && !hasN, deep)
			}
		}
	}

	// 2. Exposed West edge (!hasW): continuous 4px sunlit vertical coping rail (x=1..4)
	// Unified across vertical walls, corners, and pillars so vertical runs stack seamlessly.
	if !hasW {
		for course := 0; course < 4; course++ {
			cy := course * 8
			drawStoneBlock(img, 1, cy, 4, 7, variant*37+course*13, true, false)
			fillRectRGBA(img, 1, cy, 1, 7, colWallCap)
			fillRectRGBA(img, 4, cy, 1, 7, colWallShadow)
			// Vertical mortar channel separating coping rail from wall masonry
			fillRectRGBA(img, 5, cy, 1, 7, colWallMortar)
			// Subtle quoin tie-in notch on horizontal-connecting corners so courses bond naturally
			if hasE && course%2 == 1 {
				setPx(img, 6, cy+1, colWallHi)
				setPx(img, 6, cy+2, colWallLight)
				setPx(img, 6, cy+5, colWallShadow)
			}
		}
		fillRectRGBA(img, 0, 0, 1, HDTilePx, colWallInk)
	}

	// 3. Exposed East edge (!hasE): continuous 4px shaded vertical coping rail (x=27..30)
	if !hasE {
		for course := 0; course < 4; course++ {
			cy := course * 8
			drawStoneBlock(img, 27, cy, 4, 7, variant*43+course*19, false, true)
			fillRectRGBA(img, 27, cy, 1, 7, colWallMid)
			fillRectRGBA(img, 30, cy, 1, 7, colWallDeep)
			// Vertical mortar channel separating coping rail from wall masonry
			fillRectRGBA(img, 26, cy, 1, 7, colWallMortar)
			if hasW && course%2 == 0 {
				setPx(img, 25, cy+1, colWallShadow)
				setPx(img, 25, cy+5, colWallDeep)
			}
		}
		fillRectRGBA(img, HDTilePx-1, 0, 1, HDTilePx, colWallInk)
	}

	// 4. Top parapet coping / battlement crown when exposed to the north (!hasN)
	if !hasN {
		xMin := 0
		xMax := HDTilePx
		if !hasW {
			xMin = 6
		}
		if !hasE {
			xMax = 26
		}
		fillRectRGBA(img, 0, 0, HDTilePx, 1, colWallInk)
		fillRectRGBA(img, xMin, 7, xMax-xMin, 1, colWallInk)
		fillRectRGBA(img, xMin, 6, xMax-xMin, 1, colWallShadow)

		// Merlon / capstone stone blocks along the crown
		var caps [][2]int
		if hasW && hasE {
			caps = [][2]int{{0, 10}, {11, 21}, {22, 32}}
		} else {
			mid := (xMin + xMax) / 2
			caps = [][2]int{{xMin, mid}, {mid + 1, xMax}}
		}
		for i, seg := range caps {
			x0, x1 := seg[0], seg[1]
			if x1 <= x0 {
				continue
			}
			drawStoneBlock(img, x0, 1, x1-x0, 5, variant*53+i*17, true, false)
			fillRectRGBA(img, x0, 1, x1-x0, 1, colWallCap)
			// Subtle carved crenel notch on straight horizontal wall runs
			if hasE && hasW && i == 1 && x1-x0 >= 8 {
				fillRectRGBA(img, x0+3, 1, 4, 2, colWallShadow)
				fillRectRGBA(img, x0+3, 1, 4, 1, colWallMortar)
			}
		}
		// Subtle drop-shadow cast by parapet coping lip onto course 1
		fillRectRGBA(img, xMin, 8, xMax-xMin, 1, colWallShadow)

		// Dressed NW outer corner capstone: smoothly miters top parapet into left vertical coping rail
		if !hasW {
			drawStoneBlock(img, 1, 1, 4, 6, variant*71+1, true, false)
			fillRectRGBA(img, 1, 1, 4, 1, colWallCap)
			fillRectRGBA(img, 1, 1, 1, 6, colWallCap)
			fillRectRGBA(img, 4, 2, 1, 5, colWallShadow)
			setPx(img, 5, 1, colWallLight)
			setPx(img, 5, 6, colWallShadow)
			setPx(img, 5, 7, colWallInk)
			fillRectRGBA(img, 1, 7, 4, 1, colWallMortar)
		}
		// Dressed NE outer corner capstone: smoothly miters top parapet into right vertical coping rail
		if !hasE {
			drawStoneBlock(img, 27, 1, 4, 6, variant*79+2, true, false)
			fillRectRGBA(img, 27, 1, 4, 1, colWallCap)
			fillRectRGBA(img, 30, 1, 1, 6, colWallDeep)
			setPx(img, 26, 1, colWallLight)
			setPx(img, 26, 6, colWallShadow)
			setPx(img, 26, 7, colWallInk)
			fillRectRGBA(img, 27, 7, 4, 1, colWallMortar)
		}
	}

	// 5. Concave Inner-Corner Miters: seamlessly turn vertical coping rails and horizontal
	// parapet/plinth lines around 90-degree L-corners, outer wall turns, and T-junctions.

	// Inner NE (e.g. SW corner / inner L-corner): connects North tile's right coping rail
	// (x=27..30, ink x=31) cleanly into East tile's top parapet coping (y=1..5, ink y=0 & y=7).
	if hasN && hasE && !diagNE {
		drawStoneBlock(img, 27, 1, 5, 5, variant*89+3, true, false)
		fillRectRGBA(img, 27, 1, 5, 1, colWallCap)
		fillRectRGBA(img, 27, 6, 5, 1, colWallShadow)
		fillRectRGBA(img, 26, 0, 1, 7, colWallMortar)
		fillRectRGBA(img, 26, 7, 6, 1, colWallInk)
		fillRectRGBA(img, 27, 8, 5, 1, colWallShadow)
		// Top row y=0: connect vertical right edge ink at (31,0) into East tile's y=0 ink,
		// while x=27..30 stays rail continuation from North tile.
		fillRectRGBA(img, 27, 0, 4, 1, colWallMid)
		setPx(img, 30, 0, colWallDeep)
		setPx(img, 31, 0, colWallInk)
	}

	// Inner NW (e.g. SE corner / right L-corner): connects North tile's left coping rail
	// (x=1..4, ink x=0) cleanly into West tile's top parapet coping (y=1..5, ink y=0 & y=7).
	if hasN && hasW && !diagNW {
		drawStoneBlock(img, 0, 1, 5, 5, variant*91+4, true, false)
		fillRectRGBA(img, 0, 1, 5, 1, colWallCap)
		fillRectRGBA(img, 0, 6, 5, 1, colWallShadow)
		fillRectRGBA(img, 5, 0, 1, 7, colWallMortar)
		fillRectRGBA(img, 0, 7, 6, 1, colWallInk)
		fillRectRGBA(img, 0, 8, 5, 1, colWallShadow)
		fillRectRGBA(img, 1, 0, 4, 1, colWallLight)
		setPx(img, 1, 0, colWallCap)
		setPx(img, 0, 0, colWallInk)
	}

	// Inner SE (e.g. NW corner / North T-junction): connects South tile's right coping rail
	// (x=27..30, ink x=31) cleanly into East tile's exposed south plinth (y=30..31).
	if hasS && hasE && !diagSE {
		drawStoneBlock(img, 27, 24, 5, 6, variant*93+5, false, true)
		fillRectRGBA(img, 27, 24, 1, 6, colWallMid)
		fillRectRGBA(img, 30, 24, 1, 7, colWallDeep)
		fillRectRGBA(img, 26, 24, 1, 8, colWallMortar)
		fillRectRGBA(img, 27, 30, 5, 1, colWallDeep)
		fillRectRGBA(img, 27, 31, 4, 1, colWallMortar)
		setPx(img, 31, 31, colWallInk)
	}

	// Inner SW (e.g. NE corner / North T-junction): connects South tile's left coping rail
	// (x=1..4, ink x=0) cleanly into West tile's exposed south plinth (y=30..31).
	if hasS && hasW && !diagSW {
		drawStoneBlock(img, 0, 24, 5, 6, variant*95+6, true, false)
		fillRectRGBA(img, 1, 24, 1, 7, colWallHi)
		fillRectRGBA(img, 5, 24, 1, 8, colWallMortar)
		fillRectRGBA(img, 0, 30, 5, 1, colWallDeep)
		fillRectRGBA(img, 1, 31, 4, 1, colWallMortar)
		setPx(img, 0, 31, colWallInk)
	}

	// 6. Exposed South base edge (!hasS): heavy plinth base & crisp bottom outline
	if !hasS {
		fillRectRGBA(img, 1, HDTilePx-2, HDTilePx-2, 1, colWallDeep)
		fillRectRGBA(img, 0, HDTilePx-1, HDTilePx, 1, colWallInk)
	}

	// 7. Subtle weathered moss tufts (deterministic per variant, never noisy)
	if variant%2 == 1 && !isInteriorBlock {
		mx := 9 + (variant*7)%12
		my := 23
		if !hasS {
			my = 28
		}
		setPx(img, mx, my, colWallMossDark)
		setPx(img, mx+1, my, colWallMossMid)
		setPx(img, mx+2, my+1, colWallMossDark)
		setPx(img, mx+1, my-1, colWallMossMid)
	}

	return img
}

// RenderHDGateTileRGBA generates a crisp 32x32 HD medieval stone gatehouse archway
// matched to either a horizontal wall (north-south passage) or a vertical wall
// (east-west passage), with aligned coping rails, dark recessed archway shadow,
// and iron-banded open oak gate leaves folded cleanly against the inner jambs.
func RenderHDGateTileRGBA(horizontal bool) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, HDTilePx, HDTilePx))

	// Stone threshold cobblestone floor inside passage
	fillRectRGBA(img, 0, 0, HDTilePx, HDTilePx, color.RGBA{0x6E, 0x65, 0x57, 0xFF})
	for y := 0; y < HDTilePx; y += 6 {
		for x := 0; x < HDTilePx; x += 8 {
			ox := (y / 6 % 2) * 4
			drawStoneBlock(img, (x+ox)%HDTilePx, y, 7, 5, x*3+y*5, false, false)
		}
	}

	if !horizontal {
		// --- Vertical-wall city gate (player walks East <-> West through y=8..23) ---
		// Recessed archway shadow across the cobbled east-west passage
		for y := 8; y < 24; y++ {
			for x := 0; x < HDTilePx; x++ {
				var alpha uint8
				if x >= 5 && x <= 26 {
					if y < 12 {
						alpha = uint8(165 - (y-8)*22)
					} else if y > 20 {
						alpha = uint8(50 + (y-20)*18)
					} else {
						alpha = 52
					}
				} else {
					if y < 10 {
						alpha = 72
					} else {
						alpha = 20
					}
				}
				setPx(img, x, y, color.RGBA{0x16, 0x11, 0x0E, alpha})
			}
		}

		// Subtle iron portcullis channel groove in the center cobbles
		fillRectRGBA(img, 15, 9, 2, 14, color.RGBA{0x23, 0x1B, 0x17, 0x70})

		// North gatehouse pier (y=0..7) & South gatehouse pier (y=24..31),
		// aligned pixel-for-pixel with vertical wall coping rails (x=1..4 & x=27..30).
		for _, py := range []int{0, 24} {
			fillRectRGBA(img, 0, py, HDTilePx, 8, colWallMortar)
			drawStoneBlock(img, 6, py, 9, 7, 400+py, py == 0, py != 0)
			drawStoneBlock(img, 16, py, 9, 7, 410+py, py == 0, py != 0)
			// Sunlit left vertical coping rail
			drawStoneBlock(img, 1, py, 4, 7, 420+py, true, false)
			fillRectRGBA(img, 1, py, 1, 7, colWallCap)
			fillRectRGBA(img, 4, py, 1, 7, colWallShadow)
			// Shaded right vertical coping rail
			drawStoneBlock(img, 27, py, 4, 7, 430+py, false, true)
			fillRectRGBA(img, 27, py, 1, 7, colWallMid)
			fillRectRGBA(img, 30, py, 1, 7, colWallDeep)
			// Outer vertical inks matching adjoining vertical walls
			fillRectRGBA(img, 0, py, 1, 8, colWallInk)
			fillRectRGBA(img, HDTilePx-1, py, 1, 8, colWallInk)
		}
		// Crisp inner pier outlines framing the open east-west passage
		fillRectRGBA(img, 0, 7, HDTilePx, 1, colWallInk)
		fillRectRGBA(img, 0, 24, HDTilePx, 1, colWallInk)

		// Golden heraldic gatehouse keystone crest on north pier
		fillRectRGBA(img, 13, 2, 6, 4, colOakInk)
		fillRectRGBA(img, 14, 3, 4, 2, colGold)
		setPx(img, 15, 3, colCream)

		// Open oak gate leaves folded cleanly against the North (y=8..10) & South (y=21..23) jambs
		for _, gy := range []int{8, 21} {
			fillRectRGBA(img, 6, gy, 20, 3, colOakMid)
			fillRectRGBA(img, 6, gy, 20, 1, colOakLight)
			fillRectRGBA(img, 6, gy+2, 20, 1, colOakDark)
			// Forged iron hinge straps
			fillRectRGBA(img, 9, gy, 2, 3, colIronDark)
			setPx(img, 9, gy+1, colIronHi)
			fillRectRGBA(img, 21, gy, 2, 3, colIronDark)
			setPx(img, 21, gy+1, colIronHi)
			// End caps
			fillRectRGBA(img, 5, gy, 1, 3, colOakInk)
			fillRectRGBA(img, 26, gy, 1, 3, colOakInk)
		}
		return img
	}

	// --- Horizontal-wall city gate (player walks North <-> South through x=7..24) ---
	// Deep arched passage interior shadow
	for y := 7; y < HDTilePx-1; y++ {
		for x := 7; x < HDTilePx-7; x++ {
			dx := float64(x) - 15.5
			if y < 14 {
				dy := float64(14 - y)
				if dx*dx/(8.5*8.5)+dy*dy/(7.0*7.0) > 1.0 {
					continue
				}
			}
			alpha := uint8(195 - (y-7)*5)
			if y > 24 {
				alpha = 65
			}
			setPx(img, x, y, color.RGBA{0x16, 0x11, 0x0E, alpha})
		}
	}

	// Left & Right dressed stone archway pillars (matching 8px wall courses; open on outer
	// x=0 and x=31 seams so horizontal walls connect seamlessly without a vertical ink cut)
	for course := 1; course < 4; course++ {
		cy := course * 8
		drawStoneBlock(img, 0, cy, 6, 7, 200+course, true, course == 3)
		drawStoneBlock(img, HDTilePx-6, cy, 6, 7, 220+course, false, course == 3)
	}
	fillRectRGBA(img, 0, HDTilePx-2, 6, 1, colWallDeep)
	fillRectRGBA(img, HDTilePx-6, HDTilePx-2, 6, 1, colWallDeep)
	fillRectRGBA(img, 0, HDTilePx-1, 7, 1, colWallInk)
	fillRectRGBA(img, HDTilePx-7, HDTilePx-1, 7, 1, colWallInk)
	fillRectRGBA(img, 6, 8, 1, HDTilePx-8, colWallInk)
	fillRectRGBA(img, HDTilePx-7, 8, 1, HDTilePx-8, colWallInk)

	// Top stone parapet coping & voussoir lintel flowing seamlessly into adjacent horizontal walls
	fillRectRGBA(img, 0, 0, HDTilePx, 1, colWallInk)
	drawStoneBlock(img, 0, 1, 10, 5, 301, true, false)
	drawStoneBlock(img, 11, 1, 10, 5, 302, true, false)
	drawStoneBlock(img, 22, 1, 10, 5, 303, true, false)
	fillRectRGBA(img, 0, 1, HDTilePx, 1, colWallCap)
	fillRectRGBA(img, 0, 6, HDTilePx, 1, colWallShadow)
	fillRectRGBA(img, 0, 7, HDTilePx, 1, colWallInk)

	// Arch spandrel corner stones rounding the arch opening
	for _, pt := range [][2]int{{7, 8}, {8, 8}, {7, 9}, {23, 8}, {24, 8}, {24, 9}} {
		setPx(img, pt[0], pt[1], colWallMid)
	}
	setPx(img, 9, 8, colWallInk)
	setPx(img, 8, 9, colWallInk)
	setPx(img, 7, 10, colWallInk)
	setPx(img, 22, 8, colWallInk)
	setPx(img, 23, 9, colWallInk)
	setPx(img, 24, 10, colWallInk)

	// Open oak gate leaves folded back against inner jambs
	for _, side := range []int{0, 1} {
		lx := 7
		if side == 1 {
			lx = HDTilePx - 11
		}
		fillRectRGBA(img, lx, 11, 4, 18, colOakMid)
		fillRectRGBA(img, lx+1, 11, 1, 18, colOakLight)
		fillRectRGBA(img, lx+3, 11, 1, 18, colOakDark)
		fillRectRGBA(img, lx, 14, 4, 2, colIronDark)
		setPx(img, lx+1, 14, colIronHi)
		fillRectRGBA(img, lx, 23, 4, 2, colIronDark)
		setPx(img, lx+1, 23, colIronHi)
		fillRectRGBA(img, lx, 11, 4, 1, colOakInk)
		fillRectRGBA(img, lx, 29, 4, 1, colOakInk)
	}

	// Golden heraldic keystone emblem at top center
	fillRectRGBA(img, 13, 2, 6, 4, colOakInk)
	fillRectRGBA(img, 14, 3, 4, 2, colGold)
	setPx(img, 15, 3, colCream)

	return img
}

// RenderHDDoorRGBA renders a high-resolution (40x48px) medieval doorway sprite at
// the specified opening progress (0.0 = fully closed, 1.0 = wide open).
// Includes stone/timber arch frame, deep dark interior passage, perspective-foreshortened
// wooden plank door leaf(s), forged iron strap hinges, rivets, ring handle, and interior light spill.
func RenderHDDoorRGBA(style DoorStyle, openProgress float64, glowCol color.RGBA) *image.RGBA {
	if openProgress < 0 {
		openProgress = 0
	}
	if openProgress > 1 {
		openProgress = 1
	}
	if glowCol.A == 0 {
		glowCol = color.RGBA{0xF5, 0xB8, 0x52, 0xFF}
	}

	img := image.NewRGBA(image.Rect(0, 0, HDDoorW, HDDoorH))

	// Opening bounds inside the frame
	inL, inR := 7, HDDoorW-8 // x = 7..32 (26px wide opening)
	inT, inB := 8, HDDoorH-5 // y = 8..43 (36px tall opening)
	isArched := style == DoorStyleChapel || style == DoorStyleArch
	isDouble := style == DoorStyleChapel

	inOpening := func(x, y int) bool {
		if x < inL || x > inR || y < inT || y > inB {
			return false
		}
		if !isArched {
			return true
		}
		// Rounded/pointed Gothic arch top (y = inT .. inT+11)
		archH := 11.0
		if float64(y) >= float64(inT)+archH {
			return true
		}
		cx := float64(inL+inR) / 2.0
		rx := float64(inR-inL)/2.0 + 0.5
		nx := (float64(x) - cx) / rx
		ny := (float64(inT) + archH - float64(y)) / archH
		if style == DoorStyleChapel {
			// Slightly pointed Gothic arch
			return math.Abs(nx)*0.85+ny*ny*0.72 <= 1.0 && nx*nx+ny*ny <= 1.12
		}
		return nx*nx+ny*ny <= 1.02
	}

	inFrame := func(x, y int) bool {
		if x < 2 || x > HDDoorW-3 || y < 2 || y > HDDoorH-4 {
			return false
		}
		if !isArched {
			return true
		}
		archH := 15.0
		if float64(y) >= 2.0+archH {
			return true
		}
		cx := float64(HDDoorW-1) / 2.0
		rx := float64(HDDoorW-5) / 2.0
		nx := (float64(x) - cx) / rx
		ny := (2.0 + archH - float64(y)) / archH
		if style == DoorStyleChapel {
			return math.Abs(nx)*0.86+ny*ny*0.70 <= 1.05 && nx*nx+ny*ny <= 1.15
		}
		return nx*nx+ny*ny <= 1.04
	}

	// 1. Draw Architectural Frame (Stone Voussoir Arch or Heavy Timber Jambs)
	for y := 1; y < HDDoorH-3; y++ {
		for x := 1; x < HDDoorW-1; x++ {
			if !inFrame(x, y) {
				continue
			}
			// Outer 1px warm ink outline
			if !inFrame(x-1, y) || !inFrame(x+1, y) || !inFrame(x, y-1) || !inFrame(x, y+1) {
				setPx(img, x, y, colOakInk)
				continue
			}
			if inOpening(x, y) {
				continue
			}
			// Inner 1px opening outline
			if inOpening(x-1, y) || inOpening(x+1, y) || inOpening(x, y-1) || inOpening(x, y+1) {
				setPx(img, x, y, colOakInk)
				continue
			}

			if style == DoorStyleTavern {
				// Heavy chamfered oak doorframe jambs & lintel
				c := colOakMid
				if y < inT {
					// Horizontal timber lintel
					if y == 3 || y == 4 {
						c = colOakHi
					} else if y == inT-2 {
						c = colOakDark
					} else if (x+y)%5 == 0 {
						c = colOakLight
					}
				} else {
					// Vertical timber posts
					if x == 3 || x == HDDoorW-7 {
						c = colOakLight
					} else if x == 6 || x == HDDoorW-4 {
						c = colOakDark
					}
					if y%7 == 0 && (x == 4 || x == HDDoorW-5) {
						c = colOakShadow
					}
				}
				setPx(img, x, y, c)
			} else {
				// Dressed stone voussoir arch & jamb blocks
				var c color.RGBA
				if y < inT+11 {
					// Radial voussoir stone segments around the arch
					cx := float64(HDDoorW-1) / 2.0
					cy := float64(inT + 11)
					ang := math.Atan2(cy-float64(y), float64(x)-cx)
					seg := int(math.Floor(ang / (math.Pi / 7.0)))
					if math.Abs(ang-float64(seg)*(math.Pi/7.0)) < 0.06 {
						c = colWallMortar
					} else if seg == 3 {
						// Central keystone highlight
						c = colWallCap
					} else if seg%2 == 0 {
						c = colWallLight
					} else {
						c = colWallMid
					}
					if y <= 4 {
						c = colWallHi
					}
				} else {
					// Alternating dressed stone jamb blocks
					if (y-inT)%7 == 0 {
						c = colWallMortar
					} else if ((y-inT)/7)%2 == 0 {
						c = colWallLight
					} else {
						c = colWallMid
					}
					if x == 3 || x == HDDoorW-7 {
						c = colWallHi
					} else if x == 6 || x == HDDoorW-4 {
						c = colWallShadow
					}
				}
				setPx(img, x, y, c)
			}
		}
	}

	// 2. Dressed Stone Threshold Sill at bottom (y = inB+1 .. HDDoorH-1)
	fillRectRGBA(img, 1, inB+1, HDDoorW-2, 4, colOakInk)
	fillRectRGBA(img, 2, inB+1, HDDoorW-4, 1, colWallCap)
	fillRectRGBA(img, 2, inB+2, HDDoorW-4, 2, colWallLight)
	fillRectRGBA(img, 2, inB+3, HDDoorW-4, 1, colWallShadow)
	setPx(img, 13, inB+2, colWallMortar)
	setPx(img, 27, inB+2, colWallMortar)

	// 3. Dark Arched Interior Passage + Recessed Stone/Timber Soffit Depth + Interior Light Spill
	for y := inT; y <= inB; y++ {
		for x := inL; x <= inR; x++ {
			if !inOpening(x, y) {
				continue
			}
			// Recessed 2px inner jamb / arch soffit thickness visible inside the doorway when open
			isInnerSoffit := !inOpening(x, y-1) || !inOpening(x, y-2) ||
				(!isDouble && !inOpening(x+1, y)) ||
				(x == inL || x == inR)
			if isInnerSoffit && openProgress > 0.06 {
				c := colWallDeep
				if style == DoorStyleTavern {
					c = colOakDark
				}
				if !inOpening(x, y-1) {
					c = colOakInk
				}
				setPx(img, x, y, c)
				continue
			}

			// Deep dark interior void (darkest at top/corners, warm floor glow near bottom when open)
			t := float64(y-inT) / float64(inB-inT)
			r, g, b := 0x13, 0x0E, 0x0B
			if openProgress > 0.05 && t > 0.30 {
				glowStrength := openProgress * ((t - 0.30) / 0.70)
				cx := float64(inL+inR) / 2.0
				edgeFade := 1.0 - math.Min(1.0, math.Abs(float64(x)-cx)/float64(inR-inL)*1.55)
				w := glowStrength * (0.24 + 0.42*edgeFade)
				r = int(float64(r)*(1-w) + float64(glowCol.R)*w)
				g = int(float64(g)*(1-w) + float64(glowCol.G)*w)
				b = int(float64(b)*(1-w) + float64(glowCol.B)*w)
			}
			setPx(img, x, y, color.RGBA{uint8(r), uint8(g), uint8(b), 0xFF})
		}
	}

	// Warm light spill cast onto the stone threshold sill when the door swings open
	if openProgress > 0.12 {
		cx := float64(inL+inR) / 2.0
		halfW := float64(inR-inL) / 2.0
		for x := inL + 1; x <= inR-1; x++ {
			fade := 1.0 - math.Min(1.0, math.Abs(float64(x)-cx)/halfW)
			a := uint8(math.Round(openProgress * fade * 92.0))
			setPx(img, x, inB+1, color.RGBA{glowCol.R, glowCol.G, glowCol.B, a})
			setPx(img, x, inB+2, color.RGBA{glowCol.R, glowCol.G, glowCol.B, a * 2 / 3})
		}
	}

	// 4. Perspective-Foreshortened Oak Door Leaf(s) with Planks, Forged Spear-Tip Hinges & 3D Edge Thickness
	drawLeaf := func(hingeLeft bool, leafSpan int, p float64) {
		// Smooth ease-out swing angle (0 deg closed -> ~72 deg wide open so open leaf remains clearly readable)
		eased := 1.0 - math.Pow(1.0-p, 2.1)
		angle := eased * (math.Pi * 0.39)
		cosA := math.Cos(angle)
		sinA := math.Sin(angle)

		visW := int(math.Round(float64(leafSpan) * cosA))
		if visW < 5 {
			visW = 5
		}
		edgeW := int(math.Round(3.0 * sinA)) // visible 3D thickness of solid oak door edge

		planks := 4
		if isDouble {
			planks = 2
		}

		for u := 0; u < visW+edgeW; u++ {
			var sx int
			if hingeLeft {
				sx = inL + u
			} else {
				sx = inR - u
			}
			if sx < inL || sx > inR {
				continue
			}

			isEdge := u >= visW
			frac := float64(min(u, visW)) / float64(max(1, visW))
			perspShift := int(math.Round(sinA * frac * 3.0))
			yTop := inT + perspShift
			yBot := inB - int(math.Round(sinA*frac*1.8))

			texU := float64(u) / float64(max(1, visW))
			plankPos := texU * float64(planks)
			plankIdx := int(plankPos)
			plankLocal := plankPos - float64(plankIdx)

			for y := yTop; y <= yBot; y++ {
				if !inOpening(sx, y) {
					continue
				}
				if y == yTop || y == yBot {
					setPx(img, sx, y, colOakInk)
					continue
				}

				if isEdge {
					// 3D solid oak door edge catches warm light so the open leaf reads crisply
					c := colOakHi
					if u == visW+edgeW-1 {
						c = colOakInk
					} else if u == visW {
						c = colOakLight
					}
					setPx(img, sx, y, c)
					continue
				}

				// Vertical oak plank shading + wood grain matched to tavern.png / chapel.png
				c := colOakMid
				if plankLocal < 0.14 && plankIdx > 0 {
					c = colOakDark
				} else if plankLocal < 0.34 {
					c = colOakLight
				} else if plankLocal > 0.84 {
					c = colOakShadow
				}
				if eased > 0.15 {
					shade := 1.0 - eased*0.22*frac
					c = color.RGBA{
						uint8(float64(c.R) * shade),
						uint8(float64(c.G) * shade),
						uint8(float64(c.B) * shade),
						0xFF,
					}
				}
				if tileHash(plankIdx*17+int(texU*16), y)%11 == 0 {
					c = colOakShadow
				}
				if y < yTop+2 {
					c = colOakDark
				}

				// Forged Iron Strap Hinges with medieval spear-point tips & burnished steel rivets
				hy1 := inT + 10 + perspShift/2
				hy2 := inB - 9 - perspShift/3
				for _, hy := range []int{hy1, hy2} {
					dy := y - hy
					// Main horizontal bar (texU <= 0.56), tapered spear tip (0.56..0.68)
					if texU <= 0.56 && dy >= 0 && dy <= 2 {
						if dy == 0 {
							c = colIronHi
						} else if dy == 2 {
							c = colIronDark
						} else {
							c = colIronMid
						}
						if (math.Abs(texU-0.15) < 0.05 || math.Abs(texU-0.42) < 0.05) && dy == 1 {
							c = colIronHi
						}
					} else if texU > 0.56 && texU <= 0.68 && dy == 1 {
						c = colIronDark
						if texU < 0.62 {
							c = colIronMid
						}
					}
				}

				// Forged Wrought-Iron Ring Handle & Teardrop Escutcheon Plate
				handleY := (inT+inB)/2 + 3
				du := math.Abs(texU - 0.78)
				dyH := y - handleY
				if du < 0.13 && dyH >= -3 && dyH <= 3 {
					// Ring pull hollow center at dyH == 1, du < 0.04
					if dyH == 1 && du < 0.04 {
						c = colOakDark
					} else if dyH == -3 || dyH == 3 || du > 0.09 {
						c = colIronDark
					} else if dyH == -2 || dyH == -1 {
						c = colIronHi
					} else {
						c = colIronMid
					}
				}

				setPx(img, sx, y, c)
			}
		}

		// Soft cast shadow from the swinging door leaf onto the stone threshold sill
		if eased > 0.12 {
			shLen := int(math.Round(float64(visW) * 0.85))
			for u := 0; u < shLen; u++ {
				sx := inL + u
				if !hingeLeft {
					sx = inR - u
				}
				setPx(img, sx, inB+1, color.RGBA{0x14, 0x0E, 0x0B, 0xA8})
				setPx(img, sx, inB+2, color.RGBA{0x14, 0x0E, 0x0B, 0x64})
			}
		}
	}

	if isDouble {
		halfSpan := (inR - inL + 1) / 2
		drawLeaf(true, halfSpan, openProgress)
		drawLeaf(false, (inR-inL+1)-halfSpan, openProgress)
		if openProgress < 0.04 {
			// Crisp center seam between closed double doors
			midX := (inL + inR) / 2
			for y := inT + 1; y < inB; y++ {
				if inOpening(midX, y) {
					setPx(img, midX, y, colOakInk)
				}
			}
		}
	} else {
		drawLeaf(true, inR-inL+1, openProgress)
	}

	return img
}

// ComputeBuildingBottomContour inspects a building sprite's alpha channel and returns
// the lowest opaque Y coordinate for each X column (-1 if column has no opaque pixels).
func ComputeBuildingBottomContour(src image.Image) []int {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	contour := make([]int, w)
	for x := 0; x < w; x++ {
		contour[x] = -1
		for y := h - 1; y >= 0; y-- {
			if _, _, _, a := src.At(b.Min.X+x, b.Min.Y+y).RGBA(); a > 32768 {
				contour[x] = y
				break
			}
		}
	}
	return contour
}

// BakeBuildingShadowRGBA generates a contour-hugging ground-contact shadow and base
// contact line directly from the building sprite's bottom silhouette.
// This eliminates the floating gap under stepped foundations, side wings, doorsteps,
// and octagonal bases.
// The returned image has size (w + 2*BuildingShadowPadX) x (h + BuildingShadowPadB)
// and should be drawn immediately before the building sprite at (-BuildingShadowPadX, 0).
func BakeBuildingShadowRGBA(src image.Image) *image.RGBA {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	outW := w + BuildingShadowPadX*2
	outH := h + BuildingShadowPadB
	out := image.NewRGBA(image.Rect(0, 0, outW, outH))

	contour := ComputeBuildingBottomContour(src)
	// Find global lowest ground contact Y (e.g., front doorstep) so we ignore floating upper eaves/signs
	maxY := -1
	for _, cy := range contour {
		if cy > maxY {
			maxY = cy
		}
	}
	if maxY < 0 {
		return out
	}

	// Only columns within the lower 14% of the sprite height count as ground-touching
	// walls/foundations (seats stone plinths, doorsteps, barrels, and anvil stumps while
	// excluding hanging tavern signs, overhanging eaves, and crane hooks).
	groundCutoff := maxY - max(12, h*14/100)

	// Bridge tiny <=3px horizontal gaps between ground-touching columns (e.g., narrow gaps
	// under market stall legs or stone steps) so the base contact line stays continuous.
	grounded := make([]int, w)
	for x := 0; x < w; x++ {
		if contour[x] >= groundCutoff {
			grounded[x] = contour[x]
		} else {
			grounded[x] = -1
		}
	}
	for x := 1; x < w-1; x++ {
		if grounded[x] >= 0 {
			continue
		}
		lx, rx := -1, -1
		for d := 1; d <= 3; d++ {
			if lx < 0 && x-d >= 0 && grounded[x-d] >= 0 {
				lx = x - d
			}
			if rx < 0 && x+d < w && grounded[x+d] >= 0 {
				rx = x + d
			}
		}
		if lx >= 0 && rx >= 0 && rx-lx <= 4 {
			grounded[x] = (grounded[lx] + grounded[rx]) / 2
		}
	}

	// Accumulate max shadow alpha per output pixel so overlapping columns blend smoothly without banding.
	alphaMap := make([]uint8, outW*outH)
	plotMax := func(x, y int, a uint8) {
		if x < 0 || x >= outW || y < 0 || y >= outH || a == 0 {
			return
		}
		idx := y*outW + x
		if a > alphaMap[idx] {
			alphaMap[idx] = a
		}
	}

	for x := 0; x < w; x++ {
		by := grounded[x]
		if by < 0 {
			continue
		}
		ox := x + BuildingShadowPadX

		// 1. Broad soft ground shadow (shifts slightly down-right matching top-left medieval light)
		for dy := -2; dy <= 11; dy++ {
			for dx := -5; dx <= 8; dx++ {
				nx := (float64(dx) - 1.5) / 7.0
				ny := (float64(dy) - 3.0) / 8.5
				d := math.Sqrt(nx*nx + ny*ny)
				if d >= 1.0 {
					continue
				}
				fall := (1.0 - d) * (1.0 - d)
				a := uint8(math.Round(fall * 116.0))
				plotMax(ox+dx, by+dy, a)
			}
		}

		// 2. Tight ambient-occlusion skirt hugging the bottom foundation silhouette
		for dy := 0; dy <= 5; dy++ {
			a := uint8(168 - dy*26)
			plotMax(ox, by+dy, a)
			plotMax(ox+1, by+dy, uint8(int(a)*88/100))
			plotMax(ox-1, by+dy, uint8(int(a)*82/100))
			if dy >= 1 {
				plotMax(ox+2, by+dy, uint8(int(a)*68/100))
				plotMax(ox-2, by+dy, uint8(int(a)*62/100))
			}
		}

		// 3. Crisp 2px grounded base contact line planting the stone/timber plinth firmly into earth
		plotMax(ox, by, 228)
		plotMax(ox, by+1, 198)
		plotMax(ox-1, by+1, 165)
		plotMax(ox+1, by+1, 175)
	}

	// Render warm dark-earth shadow pixels (never cold pure black)
	for y := 0; y < outH; y++ {
		for x := 0; x < outW; x++ {
			a := alphaMap[y*outW+x]
			if a == 0 {
				continue
			}
			out.SetRGBA(x, y, color.RGBA{0x14, 0x0E, 0x0A, a})
		}
	}
	return out
}

type doorCacheKey struct {
	style DoorStyle
	glow  color.RGBA
}

// WallDoorCache caches GPU ebiten.Image variants of HD autotiled walls, gates, and doors.
type WallDoorCache struct {
	walls     map[int]*ebiten.Image // key = (diagMask<<6) | (mask<<2) | variant
	diagWalls map[int]*ebiten.Image // D1 diagonal walls: (dir<<10) | (endMask<<2) | variant
	gateH     *ebiten.Image
	gateV     *ebiten.Image
	doors     map[doorCacheKey][12]*ebiten.Image // (style, glow) -> 12 smooth animation frames
}

var defaultWallDoorCache = &WallDoorCache{
	walls:     make(map[int]*ebiten.Image),
	diagWalls: make(map[int]*ebiten.Image),
	doors:     make(map[doorCacheKey][12]*ebiten.Image),
}

func (c *WallDoorCache) wallTile(mask, diagMask, variant int) *ebiten.Image {
	k := ((diagMask & 0xF) << 6) | ((mask & 0xF) << 2) | (variant & 3)
	if im := c.walls[k]; im != nil {
		return im
	}
	im := ebiten.NewImageFromImage(RenderHDWallWithCornersRGBA(mask, diagMask, variant&3))
	c.walls[k] = im
	return im
}

func (c *WallDoorCache) gateTile(horizontal bool) *ebiten.Image {
	if horizontal {
		if c.gateH == nil {
			c.gateH = ebiten.NewImageFromImage(RenderHDGateTileRGBA(true))
		}
		return c.gateH
	}
	if c.gateV == nil {
		c.gateV = ebiten.NewImageFromImage(RenderHDGateTileRGBA(false))
	}
	return c.gateV
}

func (c *WallDoorCache) doorFrame(style DoorStyle, openProgress float64, glowCol color.RGBA) *ebiten.Image {
	key := doorCacheKey{style: style, glow: glowCol}
	frames, ok := c.doors[key]
	if !ok {
		for i := 0; i < len(frames); i++ {
			p := float64(i) / float64(len(frames)-1)
			frames[i] = ebiten.NewImageFromImage(RenderHDDoorRGBA(style, p, glowCol))
		}
		c.doors[key] = frames
	}
	idx := int(math.Round(openProgress * float64(len(frames)-1)))
	if idx < 0 {
		idx = 0
	}
	if idx >= len(frames) {
		idx = len(frames) - 1
	}
	return frames[idx]
}
