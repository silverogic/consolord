// Package tavernbargen is a deterministic, standard-library-only pixel-art
// generator for the tavern-bar rework prop set:
//
//   - tavern_bar.png (legacy single bar prop, redrawn clean: wood counter only,
//     no baked bartender and no baked beer mugs/keg)
//   - tavern_counter_h.png (horizontal front counter segment)
//   - tavern_counter_corner_left.png / tavern_counter_corner_right.png
//   - tavern_counter_arm_left.png / tavern_counter_arm_right.png
//   - beer_keg.png (oak keg with iron hoops, brass tap and foam drip)
//   - beer_mug.png (single amber mug with foam head)
//   - beer_mugs.png (grouped pair of mugs)
//
// The counter pieces are authored at 1 px = 1 HD pixel (32 px per tile) so
// they tile seamlessly at HDTilePx. The beer overlays use tall canvases with
// transparent bottom padding so their FootY can share the front counter
// tile's baseline while the visible art sits on the countertop surface.
package tavernbargen

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
)

// Palette mirrors the HD interior palette used by internal/gfx/interior.go.
var (
	ColInk       = color.RGBA{0x23, 0x1B, 0x17, 0xFF}
	ColInkDeep   = color.RGBA{0x2A, 0x19, 0x15, 0xFF}
	ColWoodDeep  = color.RGBA{0x2C, 0x1B, 0x12, 0xFF}
	ColWoodDark  = color.RGBA{0x3A, 0x24, 0x18, 0xFF}
	ColWoodShade = color.RGBA{0x4A, 0x2D, 0x1C, 0xFF}
	ColWoodMid   = color.RGBA{0x6E, 0x45, 0x2A, 0xFF}
	ColWoodMidHi = color.RGBA{0x80, 0x51, 0x2F, 0xFF}
	ColWoodLight = color.RGBA{0xA8, 0x74, 0x46, 0xFF}
	ColWoodLt2   = color.RGBA{0xBC, 0x83, 0x50, 0xFF}
	ColWoodHi    = color.RGBA{0xD4, 0xA5, 0x6A, 0xFF}
	ColWoodGlow  = color.RGBA{0xE8, 0xC0, 0x88, 0xFF}
	ColBrassDark = color.RGBA{0x8A, 0x5E, 0x18, 0xFF}
	ColBrass     = color.RGBA{0xC2, 0x8A, 0x28, 0xFF}
	ColGold      = color.RGBA{0xF5, 0xC8, 0x5A, 0xFF}
	ColGoldHi    = color.RGBA{0xFF, 0xE6, 0x94, 0xFF}
	ColIronDark  = color.RGBA{0x2F, 0x2C, 0x2A, 0xFF}
	ColIron      = color.RGBA{0x5C, 0x56, 0x50, 0xFF}
	ColIronHi    = color.RGBA{0x9A, 0x92, 0x88, 0xFF}
	ColBeerDark  = color.RGBA{0xA6, 0x5A, 0x16, 0xFF}
	ColBeer      = color.RGBA{0xD9, 0x8A, 0x22, 0xFF}
	ColBeerHi    = color.RGBA{0xF2, 0xB5, 0x44, 0xFF}
	ColFoam      = color.RGBA{0xFF, 0xF3, 0xD0, 0xFF}
	ColFoamShade = color.RGBA{0xE8, 0xD2, 0xA4, 0xFF}
	ColGlass     = color.RGBA{0xAF, 0xC9, 0xD0, 0xFF}
	ColGlassShd  = color.RGBA{0x6F, 0x8F, 0x98, 0xFF}
)

// Canvas sizes shared with tests/proofs.
const (
	CounterW = 32
	CounterH = 44
	// CounterTargetH is 1:1 with the source canvas so each piece is one HD
	// tile wide (32 px) and 44 px tall.
	CounterTargetH  = 44
	KegW            = 32
	KegH            = 64
	KegTargetH      = 64
	MugW            = 18
	MugH            = 48
	MugTargetH      = 48
	MugPairW        = 32
	MugPairH        = 48
	MugPairTargetH  = 48
	LegacyBarW      = 144
	LegacyBarH      = 80
	OverlayBaseline = 126 // front counter tile FootY = 3*32+30
	OverlaySurfaceY = 96  // world y where the countertop front surface ends
	OverlayPadBelow = OverlayBaseline - OverlaySurfaceY
)

// Asset is one generated PNG keyed by its file base name (without .png).
type Asset struct {
	Name string
	Img  *image.NRGBA
}

// AssetNames returns the committed tavern-bar asset names in stable order.
func AssetNames() []string {
	return []string{
		"tavern_bar",
		"tavern_counter_h",
		"tavern_counter_corner_left",
		"tavern_counter_corner_right",
		"tavern_counter_arm_left",
		"tavern_counter_arm_right",
		"beer_keg",
		"beer_mug",
		"beer_mugs",
	}
}

type canvas struct {
	img *image.NRGBA
	w   int
	h   int
}

func newCanvas(w, h int) *canvas {
	return &canvas{img: image.NewNRGBA(image.Rect(0, 0, w, h)), w: w, h: h}
}

func (c *canvas) px(x, y int, col color.RGBA) {
	if x < 0 || y < 0 || x >= c.w || y >= c.h {
		return
	}
	if col.A == 0 {
		c.img.SetNRGBA(x, y, color.NRGBA{})
		return
	}
	c.img.SetNRGBA(x, y, color.NRGBA{R: col.R, G: col.G, B: col.B, A: 0xFF})
}

func (c *canvas) clearPx(x, y int) {
	if x < 0 || y < 0 || x >= c.w || y >= c.h {
		return
	}
	c.img.SetNRGBA(x, y, color.NRGBA{})
}

// rect fills an inclusive rectangle.
func (c *canvas) rect(x0, y0, x1, y1 int, col color.RGBA) {
	if x0 > x1 {
		x0, x1 = x1, x0
	}
	if y0 > y1 {
		y0, y1 = y1, y0
	}
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			c.px(x, y, col)
		}
	}
}

func (c *canvas) hline(x0, x1, y int, col color.RGBA) { c.rect(x0, y, x1, y, col) }
func (c *canvas) vline(x, y0, y1 int, col color.RGBA) { c.rect(x, y0, x, y1, col) }

// ellipse fills an inclusive pixel ellipse.
func (c *canvas) ellipse(cx, cy, rx, ry int, col color.RGBA) {
	for y := cy - ry; y <= cy+ry; y++ {
		for x := cx - rx; x <= cx+rx; x++ {
			dx := float64(x-cx) / float64(rx)
			dy := float64(y-cy) / float64(ry)
			if dx*dx+dy*dy <= 1.0 {
				c.px(x, y, col)
			}
		}
	}
}

func (c *canvas) mirrorX() *canvas {
	out := newCanvas(c.w, c.h)
	for y := 0; y < c.h; y++ {
		for x := 0; x < c.w; x++ {
			out.img.SetNRGBA(c.w-1-x, y, c.img.NRGBAAt(x, y))
		}
	}
	return out
}

// ---------------------------------------------------------------------------
// Counter pieces (32x44, 1:1 HD pixels)
// ---------------------------------------------------------------------------

// drawCounterBase paints the shared horizontal front-counter face into a
// 32x44 canvas: oak top surface, nosing, beveled front cabinet panel.
func drawCounterBase(c *canvas) {
	w := c.w
	// Top surface rows 1..11. Row 0 stays transparent (top-left corner rule);
	// rows 1..11 span the full width so repeated tiles join seamlessly.
	c.hline(0, w-1, 1, ColInk)
	c.hline(1, w-2, 2, ColWoodGlow)
	c.rect(0, 3, w-1, 9, ColWoodLt2)
	c.hline(0, w-1, 3, ColWoodHi)
	c.hline(0, w-1, 4, ColWoodHi)
	c.hline(0, w-1, 5, ColWoodLt2)
	// Subtle horizontal grain on the countertop.
	c.hline(2, 9, 6, ColWoodLight)
	c.hline(14, 27, 6, ColWoodLight)
	c.hline(5, 18, 7, ColWoodLight)
	c.hline(22, 29, 7, ColWoodLight)
	c.hline(1, 12, 8, ColWoodMidHi)
	c.hline(19, 30, 8, ColWoodMidHi)
	c.hline(8, 15, 9, ColWoodHi)
	c.hline(0, w-1, 10, ColWoodHi)
	c.hline(1, w-2, 11, ColWoodGlow)
	c.hline(0, w-1, 12, ColWoodDark)
	c.hline(1, w-2, 13, ColInk)

	// Front cabinet body rows 14..42.
	c.rect(0, 14, w-1, 42, ColWoodDark)
	// Top rail.
	c.rect(0, 14, w-1, 16, ColWoodMid)
	c.hline(0, w-1, 14, ColWoodLight)
	c.hline(1, w-2, 15, ColWoodMidHi)
	c.hline(0, w-1, 16, ColWoodDark)
	// Plinth / bottom rail.
	c.rect(0, 38, w-1, 41, ColWoodMid)
	c.hline(0, w-1, 38, ColWoodLight)
	c.hline(0, w-1, 39, ColWoodMidHi)
	c.hline(0, w-1, 40, ColWoodDark)
	c.hline(0, w-1, 41, ColInk)
	c.hline(1, w-2, 42, ColInkDeep)
	// Stiles: lit left post, shaded right post, dark seams.
	c.vline(0, 14, 42, ColWoodDark)
	c.vline(1, 17, 38, ColWoodLight)
	c.vline(2, 17, 38, ColWoodMidHi)
	c.vline(3, 16, 39, ColInk)
	c.vline(28, 16, 39, ColInk)
	c.vline(29, 17, 38, ColWoodMid)
	c.vline(30, 17, 38, ColWoodMidHi)
	c.vline(31, 14, 42, ColWoodDark)
	// Recessed cabinet panel x4..27, y17..37.
	c.rect(4, 17, 27, 37, ColInkDeep)
	c.rect(5, 18, 26, 36, ColWoodShade)
	c.hline(5, 26, 18, ColWoodDark)
	c.vline(5, 18, 36, ColWoodDark)
	c.rect(6, 19, 25, 35, ColWoodShade)
	// Vertical board seams inside the panel.
	c.vline(12, 19, 35, ColWoodDark)
	c.vline(19, 19, 35, ColWoodDark)
	c.vline(13, 21, 33, ColWoodMid)
	c.vline(20, 21, 33, ColWoodMid)
	// Grain glints.
	c.hline(7, 11, 22, ColWoodDark)
	c.hline(14, 18, 29, ColWoodDark)
	c.hline(21, 24, 24, ColWoodDark)
	c.hline(8, 12, 31, ColWoodMidHi)
	c.hline(15, 23, 32, ColWoodMidHi)
	// Panel bevel highlight along inner bottom/right edge.
	c.hline(6, 25, 36, ColWoodMid)
	c.vline(26, 19, 36, ColWoodMid)
	// Carved diamond ornament in the centre of the panel.
	c.px(16, 25, ColWoodLight)
	c.hline(15, 17, 26, ColWoodLight)
	c.hline(14, 18, 27, ColWoodMid)
	c.hline(15, 17, 28, ColWoodMidHi)
	c.px(16, 29, ColWoodMid)
	c.px(16, 27, ColGold)
	// Brass rivets on the top rail.
	for _, rx := range []int{6, 16, 25} {
		c.px(rx, 15, ColBrassDark)
		c.px(rx, 14, ColGold)
	}
	// Bottom contact line.
	c.hline(0, w-1, 42, ColInk)
}

func counterH() *canvas {
	c := newCanvas(CounterW, CounterH)
	drawCounterBase(c)
	// Top surface outer ink edges (leave (0,0) transparent).
	c.vline(0, 1, 12, ColInk)
	c.vline(CounterW-1, 1, 12, ColInk)
	return c
}

// counterCorner draws a horizontal front segment with a rounded newel post on
// the outer side (left for left=true, mirrored for right).
func counterCorner(left bool) *canvas {
	c := newCanvas(CounterW, CounterH)
	drawCounterBase(c)
	c.vline(0, 1, 12, ColInk)
	c.vline(CounterW-1, 1, 12, ColInk)
	// Erase the outer stile area and replace it with a rounded corner post.
	if left {
		c.rect(0, 1, 5, 42, color.RGBA{}) // clear; re-painted below
		c.rect(0, 4, 1, 42, ColInk)
		c.rect(1, 19, 2, 38, ColWoodDark)
		c.rect(2, 19, 3, 38, ColWoodMid)
		c.rect(4, 5, 5, 41, ColWoodDark)
		// Rounded top post cap rows 2..15.
		c.hline(2, 5, 2, ColInk)
		c.hline(1, 5, 3, ColInk)
		c.hline(2, 4, 4, ColWoodHi)
		c.hline(1, 5, 5, ColWoodGlow)
		c.rect(1, 6, 5, 10, ColWoodHi)
		c.hline(1, 5, 6, ColWoodGlow)
		c.hline(2, 4, 10, ColWoodLt2)
		c.hline(1, 5, 11, ColWoodLight)
		c.hline(0, 5, 12, ColWoodDark)
		c.rect(1, 13, 4, 15, ColWoodMid)
		c.hline(1, 4, 13, ColWoodLt2)
		c.hline(1, 4, 15, ColInk)
		c.vline(2, 16, 19, ColWoodLight)
		c.vline(2, 20, 38, ColWoodLight)
		c.vline(3, 20, 38, ColWoodMidHi)
		c.vline(1, 19, 38, ColWoodMid)
		c.vline(4, 16, 19, ColWoodDark)
		c.vline(4, 20, 38, ColWoodDark)
		c.vline(5, 16, 41, ColInk)
		// Rounded base.
		c.hline(0, 6, 39, ColWoodDark)
		c.hline(1, 5, 40, ColWoodMid)
		c.hline(1, 5, 41, ColInk)
		c.px(2, 8, ColBrass)
		c.px(2, 7, ColGoldHi)
		// Front panel now starts at x6; slightly deepen the left seam.
		c.vline(6, 17, 37, ColInk)
	} else {
		c.rect(26, 1, 31, 42, color.RGBA{})
		c.rect(30, 4, 31, 42, ColInk)
		c.rect(29, 19, 30, 38, ColWoodDark)
		c.rect(28, 19, 29, 38, ColWoodMid)
		c.rect(26, 5, 27, 41, ColWoodDark)
		c.hline(26, 29, 2, ColInk)
		c.hline(26, 30, 3, ColInk)
		c.hline(27, 29, 4, ColWoodHi)
		c.hline(26, 30, 5, ColWoodGlow)
		c.rect(26, 6, 30, 10, ColWoodHi)
		c.hline(26, 30, 6, ColWoodGlow)
		c.hline(27, 29, 10, ColWoodLt2)
		c.hline(26, 30, 11, ColWoodLight)
		c.hline(26, 31, 12, ColWoodDark)
		c.rect(27, 13, 30, 15, ColWoodMid)
		c.hline(27, 30, 13, ColWoodLt2)
		c.hline(27, 30, 15, ColInk)
		c.vline(29, 16, 38, ColWoodLight)
		c.vline(28, 20, 38, ColWoodMidHi)
		c.vline(30, 19, 38, ColWoodMid)
		c.vline(27, 16, 41, ColInk)
		c.vline(26, 16, 41, ColInk)
		c.hline(25, 31, 39, ColWoodDark)
		c.hline(26, 30, 40, ColWoodMid)
		c.hline(26, 30, 41, ColInk)
		c.px(29, 8, ColBrass)
		c.px(29, 7, ColGoldHi)
		c.vline(25, 17, 37, ColInk)
	}
	return c
}

// counterArm paints the north-south side arm slab (vertical countertop) into
// a 32x44 canvas. The lower 12 px tuck behind the corner piece drawn at the
// front row below, so the visible arm stands one tile tall above the corner.
func counterArm(left bool) *canvas {
	c := newCanvas(CounterW, CounterH)
	// Rounded north cap.
	c.hline(8, 23, 1, ColInk)
	c.hline(5, 26, 2, ColInk)
	c.rect(4, 3, 27, 42, ColWoodLt2)
	c.hline(4, 27, 3, ColWoodHi)
	// Outer dark side face (left edge) and inner rim.
	c.vline(1, 4, 42, ColInk)
	c.vline(2, 4, 42, ColWoodDark)
	c.vline(3, 3, 42, ColWoodMid)
	c.vline(4, 2, 42, ColWoodLight)
	c.vline(27, 2, 42, ColWoodDark)
	c.vline(28, 3, 42, ColInk)
	c.vline(29, 4, 42, ColInk)
	// Rounded cap shading.
	c.hline(5, 26, 2, ColInk)
	c.hline(6, 25, 3, ColWoodGlow)
	c.hline(5, 26, 4, ColWoodGlow)
	c.hline(4, 27, 5, ColWoodHi)
	c.hline(5, 26, 1, ColInk)
	// Long vertical wood-grain planks running north-south.
	c.vline(9, 6, 42, ColWoodLight)
	c.vline(10, 6, 42, ColWoodMid)
	c.vline(15, 4, 42, ColWoodHi)
	c.vline(16, 6, 42, ColWoodMidHi)
	c.vline(21, 6, 42, ColWoodLight)
	c.vline(22, 6, 42, ColWoodMid)
	c.vline(25, 7, 42, ColWoodMidHi)
	// Grain ticks and subtle cross braces.
	for _, gy := range []int{9, 14, 19, 24, 29} {
		c.hline(6, 8, gy, ColWoodLight)
		c.hline(12, 14, gy+2, ColWoodMidHi)
		c.hline(18, 20, gy, ColWoodLight)
		c.hline(23, 25, gy+2, ColWoodMidHi)
	}
	// Warm highlight strip along the inner (keeper-side) lip.
	c.vline(26, 5, 30, ColWoodGlow)
	c.vline(25, 20, 32, ColWoodHi)
	// Brass rail studs along the outer edge.
	for _, sy := range []int{11, 20, 29} {
		c.px(3, sy, ColBrass)
		c.px(2, sy, ColBrassDark)
	}
	// Shadowed underside towards the corner join.
	c.hline(4, 27, 41, ColWoodDark)
	c.hline(4, 27, 42, ColInk)
	if !left {
		c = c.mirrorX()
	}
	return c
}

// ---------------------------------------------------------------------------
// Beer keg and mugs (overlay canvases with transparent bottom padding)
// ---------------------------------------------------------------------------

// drawKeg paints an upright oak draft keg with iron hoops, brass tap/spigot
// and a small foam drip. Art occupies local y2..34 (bottom padding below).
func drawKeg() *canvas {
	c := newCanvas(KegW, KegH)
	// Base / feet shadow.
	c.hline(6, 25, 33, ColInk)
	c.hline(7, 24, 32, ColWoodDark)
	// Barrel body bulb (rows 6..31).
	for y := 6; y <= 31; y++ {
		t := float64(y-18) / 12.0
		bulge := 1 - t*t*0.35
		half := int(11.0*bulge + 0.5)
		x0, x1 := 16-half, 15+half
		c.hline(x0, x1, y, ColWoodMid)
		c.hline(x0, x0+2, y, ColWoodDark)
		c.hline(x1-1, x1, y, ColWoodDark)
	}
	// Stave highlights and seams.
	for y := 7; y <= 30; y++ {
		c.px(9, y, ColWoodLight)
		c.px(13, y, ColWoodLt2)
		c.px(16, y, ColWoodLight)
		c.px(20, y, ColWoodLt2)
		c.px(23, y, ColWoodLight)
	}
	c.vline(11, 7, 30, ColWoodShade)
	c.vline(18, 7, 30, ColWoodShade)
	c.vline(22, 8, 30, ColWoodShade)
	// Lid / top surface.
	c.ellipse(16, 6, 10, 3, ColInk)
	c.ellipse(16, 5, 9, 2, ColWoodLight)
	c.hline(9, 22, 4, ColWoodHi)
	c.hline(11, 20, 3, ColWoodGlow)
	c.ellipse(16, 5, 5, 1, ColWoodLt2)
	c.px(16, 5, ColWoodDark)
	// Iron hoops (three bands).
	for _, band := range []struct {
		y0, y1 int
	}{{9, 10}, {16, 17}, {26, 27}} {
		for y := band.y0; y <= band.y1; y++ {
			t := float64(y-18) / 12.0
			bulge := 1 - t*t*0.35
			half := int(11.0*bulge + 0.5)
			x0, x1 := 16-half, 15+half
			c.hline(x0, x1, y, ColIronDark)
			c.hline(x0+1, x1-1, y, ColIron)
			if y == band.y0 {
				c.hline(x0+2, x0+7, y, ColIronHi)
			}
		}
		// Rivet glints.
		c.px(11, band.y0, ColIronHi)
		c.px(21, band.y0, ColIronHi)
	}
	// Outer ink silhouette.
	for y := 6; y <= 31; y++ {
		t := float64(y-18) / 12.0
		bulge := 1 - t*t*0.35
		half := int(11.0*bulge + 0.5)
		c.px(16-half-1, y, ColInk)
		c.px(15+half+1, y, ColInk)
	}
	c.hline(7, 24, 31, ColInk)
	// Brass tap tower on the front, slightly right of centre.
	c.rect(17, 18, 20, 26, ColInk)
	c.rect(18, 19, 19, 25, ColBrass)
	c.vline(18, 19, 25, ColGold)
	c.vline(19, 20, 25, ColBrassDark)
	// Tap handle (crossbar).
	c.hline(15, 22, 17, ColInk)
	c.hline(16, 21, 16, ColBrass)
	c.hline(17, 20, 15, ColGold)
	c.px(16, 15, ColGoldHi)
	// Spout projecting right with dark mouth.
	c.hline(20, 26, 23, ColInk)
	c.hline(20, 25, 24, ColBrass)
	c.hline(20, 24, 25, ColBrassDark)
	c.px(23, 22, ColGold)
	c.px(26, 24, ColInkDeep)
	c.px(26, 25, ColInkDeep)
	// Foam drip under the spout.
	c.px(24, 26, ColFoam)
	c.px(25, 26, ColFoamShade)
	c.hline(23, 25, 27, ColFoam)
	c.hline(23, 24, 28, ColFoamShade)
	c.px(23, 29, ColFoam)
	c.px(22, 30, ColFoamShade)
	// Small foam puddle/ring on the counter under the tap.
	c.hline(21, 26, 31, ColFoam)
	c.hline(22, 25, 32, ColFoamShade)
	// Make sure transparent padding below stays empty.
	for y := 35; y < KegH; y++ {
		for x := 0; x < KegW; x++ {
			c.clearPx(x, y)
		}
	}
	return c
}

// drawMugAt paints one amber beer mug at (x,y) top-left in a 14x14 footprint.
func drawMugAt(c *canvas, x, y int) {
	// Handle (right side).
	c.vline(x+11, y+4, y+9, ColInk)
	c.vline(x+12, y+5, y+8, ColGlassShd)
	c.hline(x+11, x+12, y+3, ColInk)
	c.hline(x+11, x+12, y+10, ColInk)
	// Glass body outline.
	c.rect(x+1, y+2, x+10, y+13, ColInk)
	c.rect(x+2, y+3, x+9, y+12, ColBeerDark)
	c.rect(x+3, y+4, x+8, y+11, ColBeer)
	c.vline(x+3, y+5, y+11, ColBeerHi)
	c.hline(x+4, x+7, y+4, ColBeerHi)
	c.vline(x+8, y+5, y+11, ColBeerDark)
	// Glass base rim.
	c.hline(x+2, x+9, y+12, ColGlassShd)
	c.hline(x+3, x+8, y+13, ColInk)
	// Foam head with a little overhang.
	c.hline(x+1, x+10, y+2, ColFoam)
	c.hline(x+0, x+11, y+1, ColFoam)
	c.hline(x+2, x+9, y+0, ColFoam)
	c.px(x+1, y+2, ColFoamShade)
	c.px(x+10, y+2, ColFoamShade)
	c.px(x+2, y+1, ColFoamShade)
	c.px(x+7, y+2, ColFoamShade)
	c.hline(x+1, x+10, y+3, ColFoamShade)
	c.px(x+4, y+1, ColFoam)
	c.px(x+8, y+1, ColFoam)
	// Foam drip down the glass.
	c.px(x+5, y+4, ColFoam)
	c.px(x+5, y+5, ColFoamShade)
}

func beerMug() *canvas {
	c := newCanvas(MugW, MugH)
	// Art bottom local y=18 (world 96); 30 px transparent padding below.
	drawMugAt(c, 2, 5)
	return c
}

func beerMugs() *canvas {
	c := newCanvas(MugPairW, MugPairH)
	drawMugAt(c, 2, 5)
	drawMugAt(c, 16, 4)
	return c
}

// ---------------------------------------------------------------------------
// Legacy standalone tavern_bar.png (clean counter only, no person or beer)
// ---------------------------------------------------------------------------

func legacyTavernBar() *canvas {
	c := newCanvas(LegacyBarW, LegacyBarH)
	// Countertop slab rows 1..22.
	c.hline(1, LegacyBarW-2, 1, ColInk)
	c.hline(2, LegacyBarW-3, 2, ColWoodGlow)
	c.rect(1, 3, LegacyBarW-2, 19, ColWoodLt2)
	c.hline(1, LegacyBarW-2, 3, ColWoodHi)
	c.hline(2, LegacyBarW-3, 4, ColWoodHi)
	// Horizontal grain.
	for i, gy := range []int{7, 11, 15} {
		c.hline(8+i*6, 42+i*22, gy, ColWoodLight)
		c.hline(68-i*9, 128-i*14, gy+2, ColWoodMidHi)
	}
	c.hline(1, LegacyBarW-2, 20, ColWoodHi)
	c.hline(2, LegacyBarW-3, 21, ColWoodGlow)
	c.hline(1, LegacyBarW-2, 22, ColWoodDark)
	c.hline(2, LegacyBarW-3, 23, ColInk)
	// Front body rows 24..77.
	c.rect(1, 24, LegacyBarW-2, 77, ColWoodDark)
	c.rect(1, 24, LegacyBarW-2, 28, ColWoodMid)
	c.hline(2, LegacyBarW-3, 24, ColWoodLight)
	c.hline(2, LegacyBarW-3, 28, ColWoodDark)
	// Four cabinet panels.
	for p := 0; p < 4; p++ {
		x0 := 4 + p*35
		x1 := x0 + 28
		c.rect(x0, 31, x1, 71, ColInkDeep)
		c.rect(x0+2, 33, x1-2, 69, ColWoodShade)
		c.hline(x0+2, x1-2, 33, ColWoodDark)
		c.vline(x0+2, 33, 69, ColWoodDark)
		c.vline(x0+14, 34, 68, ColWoodDark)
		c.vline(x0+15, 34, 68, ColWoodMid)
		c.hline(x0+3, x1-3, 69, ColWoodMid)
		c.vline(x1-2, 34, 69, ColWoodMid)
		// Carved diamond.
		cx := (x0 + x1) / 2
		c.px(cx, 47, ColWoodLight)
		c.hline(cx-2, cx+2, 49, ColWoodLight)
		c.hline(cx-1, cx+1, 50, ColWoodMidHi)
		c.px(cx, 51, ColWoodMid)
		c.px(cx, 49, ColGold)
		// Panel stiles.
		c.vline(x0-2, 31, 71, ColWoodLight)
		c.vline(x0-1, 31, 71, ColWoodMidHi)
		c.vline(x1+2, 31, 71, ColWoodMidHi)
		c.vline(x1+3, 31, 71, ColWoodDark)
	}
	// Plinth.
	c.rect(1, 72, LegacyBarW-2, 75, ColWoodMid)
	c.hline(2, LegacyBarW-3, 72, ColWoodLight)
	c.hline(1, LegacyBarW-2, 76, ColInk)
	c.hline(2, LegacyBarW-3, 77, ColInkDeep)
	// Brass foot rail studs.
	for _, fx := range []int{18, 53, 88, 123} {
		c.px(fx, 74, ColBrass)
		c.px(fx, 73, ColGold)
	}
	// Side edges.
	c.vline(1, 1, 77, ColInk)
	c.vline(LegacyBarW-2, 1, 77, ColInk)
	return c
}

// Assets returns the generated tavern-bar asset set in stable order.
func Assets() ([]Asset, error) {
	cornerL := counterCorner(true)
	cornerR := counterCorner(false)
	armL := counterArm(true)
	armR := counterArm(false)
	return []Asset{
		{Name: "tavern_bar", Img: legacyTavernBar().img},
		{Name: "tavern_counter_h", Img: counterH().img},
		{Name: "tavern_counter_corner_left", Img: cornerL.img},
		{Name: "tavern_counter_corner_right", Img: cornerR.img},
		{Name: "tavern_counter_arm_left", Img: armL.img},
		{Name: "tavern_counter_arm_right", Img: armR.img},
		{Name: "beer_keg", Img: drawKeg().img},
		{Name: "beer_mug", Img: beerMug().img},
		{Name: "beer_mugs", Img: beerMugs().img},
	}, nil
}

// EncodePNG encodes an image deterministically with the standard encoder.
func EncodePNG(img image.Image) ([]byte, error) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
