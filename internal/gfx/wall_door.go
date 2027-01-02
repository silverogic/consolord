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
	HDDoorH = 48

	// Padding added around building sprites when baking contour-hugging contact shadows.
	BuildingShadowPadX = 10
	BuildingShadowPadB = 14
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
// All orientations share a unified 8px course grid (y=0,8,16,24) so horizontal walls,
// vertical walls, corners, and T-junctions align seamlessly without course breaks.
func RenderHDWallRGBA(mask int, variant int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, HDTilePx, HDTilePx))
	hasN := mask&WallConnN != 0
	hasE := mask&WallConnE != 0
	hasS := mask&WallConnS != 0
	hasW := mask&WallConnW != 0

	// Start with warm mortar base
	fillRectRGBA(img, 0, 0, HDTilePx, HDTilePx, colWallMortar)

	isVerticalOnly := (hasN || hasS) && !hasE && !hasW
	isInteriorBlock := hasN && hasE && hasS && hasW

	// 1. Fill unified 4-course masonry body (rows 0..7, 8..15, 16..23, 24..31)
	// Every tile uses the exact same horizontal mortar rows (7, 15, 23, 31) so courses
	// lock cleanly across horizontal-to-corner-to-vertical seams.
	for course := 0; course < 4; course++ {
		cy := course * 8
		bh := 7
		deep := course == 3 && !hasS && !isVerticalOnly
		if isInteriorBlock {
			deep = false
		}

		// Course brick widths (staggered per course, aligned at tile borders x=0 and x=31)
		var splits []int
		if isVerticalOnly {
			// Vertical rampart: outer coping rails at x=1..5 and x=26..30, center masonry 6..25
			if course%2 == 0 {
				splits = []int{6, 16, 26}
			} else {
				splits = []int{6, 12, 20, 26}
			}
			for i := 0; i < len(splits)-1; i++ {
				bx := splits[i]
				bw := splits[i+1] - bx - 1
				drawStoneBlock(img, bx, cy, bw, bh, variant*101+course*17+i*7, course == 0 && !hasN, false)
			}
			// Left sunlit parapet coping rail (continuous vertical stone pillar edge)
			drawStoneBlock(img, 1, cy, 4, bh, variant*37+course*13, true, false)
			fillRectRGBA(img, 1, cy, 1, bh, colWallCap)
			// Right shaded parapet coping rail
			drawStoneBlock(img, 27, cy, 4, bh, variant*43+course*19, false, true)
			fillRectRGBA(img, 30, cy, 1, bh, colWallDeep)
		} else {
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

	// 2. Top parapet coping / battlement crown when exposed to the north (!hasN)
	if !hasN {
		// Continuous dressed stone coping cap across y=1..6
		fillRectRGBA(img, 0, 0, HDTilePx, 1, colWallInk)
		fillRectRGBA(img, 0, 7, HDTilePx, 1, colWallInk)
		fillRectRGBA(img, 0, 6, HDTilePx, 1, colWallShadow)

		// Merlon / capstone stone blocks along the crown
		caps := [][2]int{{0, 9}, {10, 21}, {22, 32}}
		for i, seg := range caps {
			x0, x1 := seg[0], seg[1]
			drawStoneBlock(img, x0, 1, x1-x0, 5, variant*53+i*17, true, false)
			fillRectRGBA(img, x0, 1, x1-x0, 1, colWallCap)
			// Subtle carved crenel notch line on middle of horizontal run
			if hasE && hasW && i == 1 {
				fillRectRGBA(img, x0+4, 1, 3, 2, colWallShadow)
				fillRectRGBA(img, x0+4, 1, 3, 1, colWallMortar)
			}
		}
		// Subtle drop-shadow under coping lip onto course 1
		fillRectRGBA(img, 0, 8, HDTilePx, 1, colWallShadow)
	}

	// 3. Exposed West edge (!hasW): continuous vertical coping rail + dressed corner quoins
	if !hasW {
		if !isVerticalOnly {
			for course := 0; course < 4; course++ {
				cy := course * 8
				if course == 0 && !hasN {
					// Top-Left corner quoin capstone: locks top coping into left coping rail
					drawStoneBlock(img, 1, 1, 6, 5, variant*71+1, true, false)
					fillRectRGBA(img, 1, 1, 6, 1, colWallCap)
					fillRectRGBA(img, 1, 1, 1, 5, colWallCap)
					continue
				}
				// Alternating quoin width (5px / 7px) locks horizontal courses cleanly into vertical corner
				qw := 5
				if course%2 == 1 {
					qw = 7
				}
				drawStoneBlock(img, 1, cy, qw, 7, variant*73+course*11, true, false)
				fillRectRGBA(img, 1, cy, 1, 7, colWallHi)
				setPx(img, 1+qw, cy+1, colWallMortar)
				setPx(img, 1+qw, cy+3, colWallMortar)
				setPx(img, 1+qw, cy+5, colWallMortar)
			}
		}
		fillRectRGBA(img, 0, 0, 1, HDTilePx, colWallInk)
	}

	// 4. Exposed East edge (!hasE): shaded vertical coping rail + dressed corner quoins
	if !hasE {
		if !isVerticalOnly {
			for course := 0; course < 4; course++ {
				cy := course * 8
				if course == 0 && !hasN {
					// Top-Right corner quoin capstone
					drawStoneBlock(img, HDTilePx-7, 1, 6, 5, variant*79+2, true, false)
					fillRectRGBA(img, HDTilePx-7, 1, 6, 1, colWallCap)
					fillRectRGBA(img, HDTilePx-2, 1, 1, 5, colWallShadow)
					continue
				}
				qw := 5
				if course%2 == 0 {
					qw = 7
				}
				drawStoneBlock(img, HDTilePx-1-qw, cy, qw, 7, variant*83+course*13, false, true)
				fillRectRGBA(img, HDTilePx-2, cy, 1, 7, colWallDeep)
				setPx(img, HDTilePx-2-qw, cy+1, colWallMortar)
				setPx(img, HDTilePx-2-qw, cy+3, colWallMortar)
				setPx(img, HDTilePx-2-qw, cy+5, colWallMortar)
			}
		}
		fillRectRGBA(img, HDTilePx-1, 0, 1, HDTilePx, colWallInk)
	}

	// 5. Exposed South base edge (!hasS): heavy plinth base & crisp bottom outline
	if !hasS {
		fillRectRGBA(img, 1, HDTilePx-2, HDTilePx-2, 1, colWallDeep)
		fillRectRGBA(img, 0, HDTilePx-1, HDTilePx, 1, colWallInk)
	}

	// 6. Subtle weathered moss tufts (deterministic per variant, never noisy)
	if variant%2 == 1 && !isInteriorBlock {
		mx := 8 + (variant*7)%14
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
// with dressed stone pillars, keystone voussoirs, dark recessed passage, and open
// iron-banded oak gate leaves folded cleanly against the inner jambs.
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

	// Deep arched passage interior shadow
	for y := 7; y < HDTilePx-2; y++ {
		for x := 7; x < HDTilePx-7; x++ {
			// Arch top curve
			dx := float64(x) - 15.5
			if y < 14 {
				dy := float64(14 - y)
				if dx*dx/(8.5*8.5)+dy*dy/(7.0*7.0) > 1.0 {
					continue
				}
			}
			// Darker deep inside the arch, lighter near bottom threshold
			alpha := uint8(195 - (y-7)*5)
			if y > 24 {
				alpha = 70
			}
			setPx(img, x, y, color.RGBA{0x16, 0x11, 0x0E, alpha})
		}
	}

	// Left & Right dressed stone archway pillars (matching 8px wall courses)
	for course := 0; course < 4; course++ {
		cy := course * 8
		drawStoneBlock(img, 1, cy, 5, 7, 200+course, true, false)
		drawStoneBlock(img, HDTilePx-6, cy, 5, 7, 220+course, false, true)
	}
	fillRectRGBA(img, 0, 0, 1, HDTilePx, colWallInk)
	fillRectRGBA(img, 6, 8, 1, HDTilePx-9, colWallInk)
	fillRectRGBA(img, HDTilePx-7, 8, 1, HDTilePx-9, colWallInk)
	fillRectRGBA(img, HDTilePx-1, 0, 1, HDTilePx, colWallInk)

	// Top stone coping & arched voussoir lintel
	fillRectRGBA(img, 0, 0, HDTilePx, 1, colWallInk)
	drawStoneBlock(img, 1, 1, 9, 6, 301, true, false)
	drawStoneBlock(img, 11, 1, 10, 6, 302, true, false)
	drawStoneBlock(img, 22, 1, 9, 6, 303, true, false)
	fillRectRGBA(img, 1, 1, HDTilePx-2, 1, colWallCap)
	fillRectRGBA(img, 1, 7, HDTilePx-2, 1, colWallInk)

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

	// Open oak gate leaves folded back against inner jambs (clearly readable open wood doors)
	for _, side := range []int{0, 1} {
		lx := 7
		if side == 1 {
			lx = HDTilePx - 11
		}
		fillRectRGBA(img, lx, 11, 4, 17, colOakMid)
		fillRectRGBA(img, lx+1, 11, 1, 17, colOakLight)
		fillRectRGBA(img, lx+3, 11, 1, 17, colOakDark)
		// Forged iron hinge straps on open leaves
		fillRectRGBA(img, lx, 14, 4, 2, colIronDark)
		setPx(img, lx+1, 14, colIronHi)
		fillRectRGBA(img, lx, 23, 4, 2, colIronDark)
		setPx(img, lx+1, 23, colIronHi)
		// Edge outline
		fillRectRGBA(img, lx, 11, 4, 1, colOakInk)
		fillRectRGBA(img, lx, 28, 4, 1, colOakInk)
	}

	// Golden heraldic keystone emblem at top center
	fillRectRGBA(img, 13, 2, 6, 4, colOakInk)
	fillRectRGBA(img, 14, 3, 4, 2, colGold)
	setPx(img, 15, 3, colCream)

	if !horizontal {
		// Subtle vertical-wall side coping hint
		fillRectRGBA(img, 1, 1, 1, HDTilePx-2, colWallCap)
	}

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

	// 3. Dark Arched Interior Passage + Subtle Warm Interior Light Spill when opening
	for y := inT; y <= inB; y++ {
		for x := inL; x <= inR; x++ {
			if !inOpening(x, y) {
				continue
			}
			// Deep dark interior void (darkest at top/corners, subtle warm floor glow near bottom when open)
			t := float64(y-inT) / float64(inB-inT)
			r, g, b := 0x16, 0x11, 0x0E
			if openProgress > 0.05 && t > 0.35 {
				// Soft warm light spill on lower interior floor, fading smoothly into the dark arch above
				glowStrength := openProgress * ((t - 0.35) / 0.65)
				// Center brighter than edges
				cx := float64(inL+inR) / 2.0
				edgeFade := 1.0 - math.Min(1.0, math.Abs(float64(x)-cx)/float64(inR-inL)*1.6)
				w := glowStrength * (0.28 + 0.36*edgeFade)
				r = int(float64(r)*(1-w) + float64(glowCol.R)*w)
				g = int(float64(g)*(1-w) + float64(glowCol.G)*w)
				b = int(float64(b)*(1-w) + float64(glowCol.B)*w)
			}
			setPx(img, x, y, color.RGBA{uint8(r), uint8(g), uint8(b), 0xFF})
		}
	}

	// 4. Perspective-Foreshortened Oak Door Leaf(s) with Planks, Forged Iron Hinges & 3D Edge Thickness
	drawLeaf := func(hingeLeft bool, leafSpan int, p float64) {
		// Smooth ease-out swing angle (0 deg closed -> ~74 deg wide open)
		eased := 1.0 - math.Pow(1.0-p, 2.2)
		angle := eased * (math.Pi * 0.41)
		cosA := math.Cos(angle)
		sinA := math.Sin(angle)

		visW := int(math.Round(float64(leafSpan) * cosA))
		if visW < 4 {
			visW = 4
		}
		edgeW := int(math.Round(3.0 * sinA)) // visible 3D thickness of the oak door edge as it swings!

		// Number of vertical oak planks on this leaf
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
			// Subtle 2.5D inward perspective foreshortening along swinging edge
			frac := float64(min(u, visW)) / float64(max(1, visW))
			perspShift := int(math.Round(sinA * frac * 3.5))
			yTop := inT + perspShift
			yBot := inB - int(math.Round(sinA*frac*2.0))

			// Normalized texture coordinate across the oak leaf [0..1]
			texU := float64(u) / float64(max(1, visW))
			plankPos := texU * float64(planks)
			plankIdx := int(plankPos)
			plankLocal := plankPos - float64(plankIdx)

			for y := yTop; y <= yBot; y++ {
				if !inOpening(sx, y) {
					continue
				}
				// Top & bottom door rim
				if y == yTop || y == yBot {
					setPx(img, sx, y, colOakInk)
					continue
				}

				if isEdge {
					// 3D solid oak door edge (lit by interior/exterior light so open door reads clearly)
					c := colOakHi
					if u == visW+edgeW-1 {
						c = colOakInk
					} else if u == visW {
						c = colOakLight
					}
					setPx(img, sx, y, c)
					continue
				}

				// Vertical oak plank shading + wood grain
				c := colOakMid
				if plankLocal < 0.14 && plankIdx > 0 {
					c = colOakDark // plank seam groove
				} else if plankLocal < 0.34 {
					c = colOakLight // lit bevel on left of plank
				} else if plankLocal > 0.84 {
					c = colOakShadow
				}
				// Slight darkening as the door swings inward into the shadowed passage
				if eased > 0.15 {
					shade := 1.0 - eased*0.26*frac
					c = color.RGBA{
						uint8(float64(c.R) * shade),
						uint8(float64(c.G) * shade),
						uint8(float64(c.B) * shade),
						0xFF,
					}
				}
				// Subtle woodgrain streaks
				if tileHash(plankIdx*17+int(texU*16), y)%11 == 0 {
					c = colOakShadow
				}

				// Top shadow cast by arch/lintel onto door
				if y < yTop+2 {
					c = colOakDark
				}

				// Forged Iron Strap Hinges (2 horizontal straps from hinge edge extending ~62% across leaf)
				hy1 := inT + 10 + perspShift/2
				hy2 := inB - 9 - perspShift/3
				onHingeY := (y >= hy1 && y <= hy1+2) || (y >= hy2 && y <= hy2+2)
				if onHingeY && texU <= 0.64 {
					if y == hy1 || y == hy2 {
						c = colIronHi
					} else if y == hy1+2 || y == hy2+2 {
						c = colIronDark
					} else {
						c = colIronMid
					}
					// Iron rivets along strap
					if (math.Abs(texU-0.16) < 0.06 || math.Abs(texU-0.46) < 0.06) && (y == hy1+1 || y == hy2+1) {
						c = colBrass
					}
				}

				// Forged Iron Ring Handle & Escutcheon Plate near swinging edge
				handleY := (inT+inB)/2 + 3
				if math.Abs(texU-0.78) < 0.12 && y >= handleY-3 && y <= handleY+3 {
					if y == handleY-3 || y == handleY+3 || math.Abs(texU-0.78) > 0.08 {
						c = colIronDark
					} else if y == handleY-1 || y == handleY {
						c = colIronHi
					} else {
						c = colIronMid
					}
				}

				setPx(img, sx, y, c)
			}
		}

		// Soft cast shadow from the open door leaf onto the threshold stone sill
		if eased > 0.12 {
			shLen := int(math.Round(float64(visW) * 0.75))
			for u := 0; u < shLen; u++ {
				sx := inL + u
				if !hingeLeft {
					sx = inR - u
				}
				setPx(img, sx, inB+1, color.RGBA{0x14, 0x0E, 0x0B, 0x90})
				setPx(img, sx, inB+2, color.RGBA{0x14, 0x0E, 0x0B, 0x55})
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

	// Only columns within the lower 28% of the sprite height count as ground-touching walls/foundations
	// (prevents hanging tavern signs or overhanging roof eaves from casting a floor line directly under them).
	groundCutoff := maxY - max(18, h*28/100)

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
		by := contour[x]
		if by < groundCutoff {
			continue
		}
		ox := x + BuildingShadowPadX

		// 1. Broad soft ground shadow (shifts slightly down-right matching top-left sunlight)
		for dy := -1; dy <= 8; dy++ {
			for dx := -3; dx <= 6; dx++ {
				// Elliptical falloff anchored right at the building's base contour
				nx := (float64(dx) - 1.5) / 5.5
				ny := (float64(dy) - 2.5) / 6.5
				d := math.Sqrt(nx*nx + ny*ny)
				if d >= 1.0 {
					continue
				}
				fall := (1.0 - d) * (1.0 - d)
				a := uint8(math.Round(fall * 96.0))
				plotMax(ox+dx, by+dy, a)
			}
		}

		// 2. Tight ambient-occlusion crease hugging the exact bottom foundation pixels
		for dy := 0; dy <= 3; dy++ {
			a := uint8(152 - dy*34)
			plotMax(ox, by+dy, a)
			plotMax(ox+1, by+dy, uint8(int(a)*85/100))
			plotMax(ox-1, by+dy, uint8(int(a)*75/100))
		}

		// 3. Crisp 1px grounded base contact line seating the stone/wood plinth into the earth
		plotMax(ox, by, 210)
		plotMax(ox, by+1, 185)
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

// WallDoorCache caches GPU ebiten.Image variants of HD autotiled walls, gates, and doors.
type WallDoorCache struct {
	walls  map[int]*ebiten.Image // key = (mask<<2) | variant
	gateH  *ebiten.Image
	gateV  *ebiten.Image
	doors  map[string][8]*ebiten.Image // style -> 8 animation frames (0..7)
}

var defaultWallDoorCache = &WallDoorCache{
	walls: make(map[int]*ebiten.Image),
	doors: make(map[string][8]*ebiten.Image),
}

func (c *WallDoorCache) wallTile(mask, variant int) *ebiten.Image {
	k := (mask << 2) | (variant & 3)
	if im := c.walls[k]; im != nil {
		return im
	}
	im := ebiten.NewImageFromImage(RenderHDWallRGBA(mask, variant&3))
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
	key := string(style)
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
