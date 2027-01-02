// Package chairgen is a deterministic, standard-library-only pixel-art
// generator for the P0 tavern chair asset set and the stools-removed standalone
// table prototype.
//
// Contract (docs/SIT_CHAIR_MOTION_PLAN.md §2.1):
//   - 3 directions (down/up/side) x 2 layers (back/front) = 6 PNGs
//   - all share one 56x56 transparent canvas so back/front layers register
//     pixel-for-pixel when drawn with the same FootX/FootY/TargetH/AnchorX
//   - TargetH 32 HD px on screen, seat surface 10-11 HD px above the baseline
//   - palette mirrors internal/gfx/interior.go colIntWood* / colIntCrimson* /
//     colIntGold* / colIntInk (kept in sync by a unit test in internal/gfx)
package chairgen

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
)

// Palette — duplicated from internal/gfx/interior.go HD interior palette
// (kept in sync by TestChairPaletteMatchesInteriorPalette).
var (
	ColInk         = color.RGBA{0x23, 0x1B, 0x17, 0xFF}
	ColWoodDark    = color.RGBA{0x3A, 0x24, 0x18, 0xFF}
	ColWoodMid     = color.RGBA{0x6E, 0x45, 0x2A, 0xFF}
	ColWoodLight   = color.RGBA{0xA8, 0x74, 0x46, 0xFF}
	ColWoodHi      = color.RGBA{0xD4, 0xA5, 0x6A, 0xFF}
	ColCrimson     = color.RGBA{0xB6, 0x3E, 0x42, 0xFF}
	ColCrimsonDark = color.RGBA{0x74, 0x22, 0x2A, 0xFF}
	ColGold        = color.RGBA{0xF5, 0xC8, 0x5A, 0xFF}
	ColGoldDark    = color.RGBA{0xC2, 0x8A, 0x28, 0xFF}
)

const (
	// ChairCanvas is the shared source canvas edge for every chair layer.
	ChairCanvas = 56
	// ChairTargetH is the recommended in-game TargetH (HD px). The 56px canvas
	// scales to 32x32 HD px, so content filling the full canvas height stands
	// 32 HD px above its FootY baseline.
	ChairTargetH = 32

	// TableCanvasW, TableCanvasH keep the existing tavern_table.png canvas.
	TableCanvasW = 112
	TableCanvasH = 67
	// TablePlainTargetH is the suggested TargetH (was 64).
	TablePlainTargetH = 56
)

// SeatSurfacePxForCanvas returns the HD-pixel height of a source row above the
// sprite baseline once the 56x56 canvas is drawn at ChairTargetH.
func SeatSurfacePxForCanvas(seatTopRow int) float64 {
	return float64(ChairCanvas-seatTopRow) * float64(ChairTargetH) / float64(ChairCanvas)
}

// The cushion top plane spans rows 35..41 (front edge) in the 56x56 canvas.
// Its visual centre row 38 maps to ~10.3 HD px above the baseline, inside the
// 10-11 HD px budget required by the chibi leg height.
const (
	SeatTopRearRow  = 35
	SeatTopFrontRow = 41
	SeatCenterPx    = 10.3
)

// Asset is one generated PNG keyed by its file base name (without .png).
type Asset struct {
	Name string
	Img  *image.NRGBA
}

// ChairAssetNames returns the six committed chair asset names in stable order.
func ChairAssetNames() []string {
	return []string{
		"tavern_chair_down_back",
		"tavern_chair_down_front",
		"tavern_chair_up_back",
		"tavern_chair_up_front",
		"tavern_chair_side_back",
		"tavern_chair_side_front",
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
	c.img.SetNRGBA(x, y, color.NRGBA{R: col.R, G: col.G, B: col.B, A: col.A})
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

// roundedRect fills an inclusive rounded rectangle with 1px corner cut.
func (c *canvas) roundedRect(x0, y0, x1, y1 int, col color.RGBA) {
	c.rect(x0+1, y0, x1-1, y1, col)
	c.rect(x0, y0+1, x1, y1-1, col)
}

// ellipse fills a solid ellipse centred on (cx, cy) with inclusive radii.
func (c *canvas) ellipse(cx, cy, rx, ry int, col color.RGBA) {
	for y := -ry; y <= ry; y++ {
		for x := -rx; x <= rx; x++ {
			// Compare in quarter-pixel units to keep the raster symmetric.
			dx, dy := 2*x, 2*y
			if dx*dx*ry*ry+dy*dy*rx*rx <= 4*rx*rx*ry*ry {
				c.px(cx+x, cy+y, col)
			}
		}
	}
}

// post draws a dark outlined wooden post with a left highlight and right shade.
func (c *canvas) post(x0, y0, x1, y1 int, dark bool) {
	fill, hi, shade := ColWoodMid, ColWoodLight, ColWoodDark
	if dark {
		fill, hi, shade = ColWoodDark, ColWoodMid, ColInk
	}
	c.rect(x0, y0, x1, y1, ColInk)
	if x1-x0 >= 2 {
		c.rect(x0+1, y0+1, x1-1, y1-1, fill)
		c.vline(x0+1, y0+1, y1-1, hi)
		c.vline(x1-1, y0+1, y1-1, shade)
		if x1-x0 >= 4 {
			c.vline(x0+2, y0+2, y1-2, hi)
		}
	}
}

// leg draws a chunky wooden chair leg with ink outline, highlight and foot cap.
func (c *canvas) leg(x0, y0, x1, y1 int, dark bool) {
	fill, hi := ColWoodMid, ColWoodLight
	if dark {
		fill, hi = ColWoodDark, ColWoodMid
	}
	c.rect(x0, y0, x1, y1, ColInk)
	if x1-x0 >= 2 {
		c.rect(x0+1, y0, x1-1, y1-1, fill)
		c.vline(x0+1, y0, y1-1, hi)
		if x1-x0 >= 4 {
			c.vline(x0+2, y0, y1-2, hi)
		}
		c.hline(x0+1, x1-1, y1-1, ColWoodDark)
	}
	// gold-trimmed collar right under the seat rail
	if y0 > 0 {
		c.hline(x0, x1, y0, ColGoldDark)
		if x1-x0 >= 4 {
			c.px(x0+2, y0, ColGold)
		}
	}
}

// rivet draws a tiny gold tack (highlight + dark edge).
func (c *canvas) rivet(x, y int) {
	c.px(x, y, ColGold)
	c.px(x+1, y, ColGoldDark)
	c.px(x, y+1, ColGoldDark)
}

// seatCushionTop paints the cushion top plane visible from the front / side.
func (c *canvas) seatCushionTop(x0, x1 int, back bool) {
	// wooden seat rim under the cushion
	c.roundedRect(x0-2, SeatTopRearRow+2, x1+2, SeatTopFrontRow+3, ColWoodMid)
	c.hline(x0-1, x1+1, SeatTopRearRow+2, ColWoodLight)
	c.hline(x0-1, x1+1, SeatTopFrontRow+3, ColWoodDark)
	// crimson cushion pad, 1px dark outline / shadow on rear + right edges
	c.roundedRect(x0, SeatTopRearRow, x1, SeatTopFrontRow+1, ColCrimsonDark)
	c.roundedRect(x0, SeatTopRearRow+1, x1-1, SeatTopFrontRow, ColCrimson)
	if back {
		// rear highlight band to keep the top plane readable from above
		c.hline(x0+2, x1-3, SeatTopRearRow+1, ColCrimson)
		c.hline(x0+3, x1-4, SeatTopRearRow+2, ColCrimsonDark)
	}
	// gold tufting buttons
	for _, bx := range []int{x0 + 6, (x0 + x1) / 2, x1 - 6} {
		c.px(bx, SeatTopRearRow+3, ColGold)
		c.px(bx+1, SeatTopRearRow+3, ColGoldDark)
		c.px(bx, SeatTopRearRow+4, ColGoldDark)
	}
}

// backrest paints the shared oak backrest (stiles + top rail + slats + gold caps).
// Content spans x 4..51 (48 source px -> ~27 HD px at TargetH 32), filling the
// height budget so the backrest reads behind/around the wide chibi head.
func (c *canvas) backrest(rearFace bool) {
	// left / right stiles
	c.post(4, 4, 10, 41, false)
	c.post(45, 4, 51, 41, false)
	// finial caps
	for _, fx := range []int{7, 48} {
		c.rect(fx-4, 1, fx+3, 4, ColInk)
		c.rect(fx-3, 2, fx+2, 3, ColWoodHi)
		c.px(fx-2, 2, ColGold)
		c.px(fx+1, 3, ColWoodLight)
	}
	// top rail
	c.rect(8, 8, 47, 14, ColInk)
	if rearFace {
		c.rect(9, 9, 46, 13, ColWoodMid)
		c.hline(9, 46, 9, ColWoodLight)
		c.hline(9, 46, 13, ColWoodDark)
	} else {
		c.rect(9, 9, 46, 13, ColWoodMid)
		c.hline(9, 46, 9, ColWoodLight)
		c.hline(9, 46, 10, ColWoodHi)
		c.hline(9, 46, 13, ColWoodDark)
		c.px(12, 11, ColGold)
		c.px(12, 12, ColGoldDark)
		c.px(43, 11, ColGold)
		c.px(43, 12, ColGoldDark)
	}
	// three vertical slats with transparent gaps between them
	for _, sx := range []int{15, 25, 35} {
		c.rect(sx, 15, sx+5, 38, ColInk)
		c.rect(sx+1, 16, sx+4, 37, ColWoodMid)
		c.vline(sx+1, 16, 37, ColWoodLight)
		if !rearFace {
			c.vline(sx+2, 16, 37, ColWoodLight)
		}
		c.vline(sx+4, 16, 37, ColWoodDark)
	}
	// lower cross rail tucked behind the slats
	c.rect(9, 25, 46, 28, ColInk)
	c.rect(10, 26, 45, 27, ColWoodMid)
	c.hline(10, 45, 26, ColWoodLight)
	// re-stamp slat interiors over the rail so slats read in front
	for _, sx := range []int{15, 25, 35} {
		c.rect(sx+1, 15, sx+4, 38, ColWoodMid)
		c.vline(sx+1, 15, 38, ColWoodLight)
		c.vline(sx+4, 15, 38, ColWoodDark)
	}
}

func chairDownBack() *canvas {
	c := newCanvas(ChairCanvas, ChairCanvas)
	// rear legs (inset, darker)
	c.leg(11, 41, 17, 53, true)
	c.leg(38, 41, 44, 53, true)
	c.backrest(false)
	// seat top / cushion sits in front of the backrest base
	c.seatCushionTop(7, 48, true)
	return c
}

func chairDownFront() *canvas {
	c := newCanvas(ChairCanvas, ChairCanvas)
	// front stretcher (behind legs)
	c.rect(6, 49, 49, 52, ColInk)
	c.rect(7, 50, 48, 51, ColWoodMid)
	c.hline(7, 48, 50, ColWoodLight)
	// front legs
	c.leg(4, 43, 11, 55, false)
	c.leg(43, 43, 50, 55, false)
	// cushion front lip (rounded)
	c.roundedRect(7, 38, 48, 42, ColCrimsonDark)
	c.roundedRect(8, 38, 47, 41, ColCrimson)
	c.hline(10, 45, 39, ColCrimson)
	c.hline(9, 46, 42, ColCrimsonDark)
	// wooden seat apron
	c.roundedRect(5, 41, 50, 45, ColInk)
	c.roundedRect(6, 41, 49, 44, ColWoodMid)
	c.hline(7, 48, 41, ColWoodLight)
	c.hline(7, 48, 42, ColWoodHi)
	c.hline(7, 48, 44, ColWoodDark)
	// gold tacks along the apron
	for _, rx := range []int{10, 19, 28, 37, 45} {
		c.rivet(rx, 42)
	}
	return c
}

func chairUpBack() *canvas {
	c := newCanvas(ChairCanvas, ChairCanvas)
	// far-side front legs + seat front rail (on the far side of the sitter)
	c.leg(9, 43, 16, 53, true)
	c.leg(39, 43, 46, 53, true)
	c.rect(8, 42, 47, 45, ColWoodDark)
	c.hline(9, 46, 42, ColWoodMid)
	return c
}

func chairUpFront() *canvas {
	c := newCanvas(ChairCanvas, ChairCanvas)
	// near-side legs (south side, closest to camera)
	c.leg(4, 43, 11, 55, false)
	c.leg(43, 43, 50, 55, false)
	// rear apron / cushion rear face
	c.roundedRect(6, 37, 49, 42, ColCrimsonDark)
	c.roundedRect(7, 37, 48, 41, ColCrimson)
	c.hline(8, 47, 37, ColCrimsonDark)
	c.roundedRect(5, 41, 50, 45, ColInk)
	c.roundedRect(6, 41, 49, 44, ColWoodMid)
	c.hline(7, 48, 41, ColWoodLight)
	c.hline(7, 48, 44, ColWoodDark)
	for _, rx := range []int{10, 19, 28, 37, 45} {
		c.rivet(rx, 42)
	}
	// backrest faces the camera (rear face of the chair)
	c.backrest(true)
	return c
}

func chairSideBack() *canvas {
	c := newCanvas(ChairCanvas, ChairCanvas)
	// far-side rear stile/leg (behind the near stile)
	c.post(14, 5, 19, 53, true)
	// far-side front leg
	c.leg(42, 44, 48, 53, true)
	// side stretcher low behind the sitter's boots
	c.rect(10, 51, 44, 54, ColInk)
	c.rect(11, 52, 43, 53, ColWoodDark)
	c.hline(11, 43, 52, ColWoodMid)
	// near rear stile + leg
	c.post(6, 3, 12, 42, false)
	c.leg(6, 42, 12, 55, false)
	// finial cap
	c.rect(6, 0, 12, 4, ColInk)
	c.rect(7, 1, 11, 3, ColWoodHi)
	c.px(8, 1, ColGold)
	c.px(11, 3, ColWoodLight)
	// top rail seen from the side (short slab connecting near/far stiles)
	c.rect(11, 7, 19, 12, ColInk)
	c.rect(12, 8, 18, 11, ColWoodMid)
	c.hline(12, 18, 8, ColWoodLight)
	c.hline(12, 18, 11, ColWoodDark)
	// seat frame + cushion top plane
	c.roundRectSeatSide()
	return c
}

func (c *canvas) roundRectSeatSide() {
	// seat frame slab
	c.roundedRect(9, 38, 47, 45, ColInk)
	c.roundedRect(10, 38, 46, 44, ColWoodMid)
	c.hline(11, 45, 38, ColWoodLight)
	c.hline(11, 45, 39, ColWoodHi)
	c.hline(11, 45, 44, ColWoodDark)
	// cushion pad on top
	c.roundedRect(12, 34, 44, 40, ColCrimsonDark)
	c.roundedRect(12, 35, 43, 39, ColCrimson)
	c.hline(14, 41, 35, ColCrimson)
	// tufting buttons
	for _, bx := range []int{20, 31, 40} {
		c.px(bx, 37, ColGold)
		c.px(bx+1, 37, ColGoldDark)
		c.px(bx, 38, ColGoldDark)
	}
}

func chairSideFront() *canvas {
	c := newCanvas(ChairCanvas, ChairCanvas)
	// front far leg peeking behind the near leg
	c.leg(43, 43, 48, 53, true)
	// cushion front face (rounded nose of the pad)
	c.roundedRect(43, 35, 48, 41, ColCrimsonDark)
	c.roundedRect(43, 36, 47, 40, ColCrimson)
	c.hline(44, 46, 36, ColCrimson)
	// wooden front lip of the seat
	c.roundedRect(42, 40, 49, 45, ColInk)
	c.roundedRect(43, 41, 48, 44, ColWoodMid)
	c.hline(44, 47, 41, ColWoodLight)
	c.hline(44, 47, 44, ColWoodDark)
	// near front leg
	c.leg(39, 43, 46, 55, false)
	c.rivet(44, 42)
	return c
}

// DrawChair renders one chair layer. dir is "down" | "up" | "side"; layer is
// "back" | "front".
func DrawChair(dir, layer string) (*image.NRGBA, error) {
	var c *canvas
	switch dir + ":" + layer {
	case "down:back":
		c = chairDownBack()
	case "down:front":
		c = chairDownFront()
	case "up:back":
		c = chairUpBack()
	case "up:front":
		c = chairUpFront()
	case "side:back":
		c = chairSideBack()
	case "side:front":
		c = chairSideFront()
	default:
		return nil, fmt.Errorf("chairgen: unknown chair layer %q/%q", dir, layer)
	}
	return c.img, nil
}

// DrawTablePlain builds the stools-removed standalone table prototype from the
// untouched committed tavern_table.png source pixels: the table body is cropped
// (title-safe x 20..91, y 0..54, dropping the two front stools that begin at
// y>=45), then nearest-neighbour resampled 9/8x (72x55 -> 81x62) and centred on
// the original 112x67 transparent canvas. Drawn at TargetH 56 the result shows
// ~68x52 HD px.
func DrawTablePlain(src *image.RGBA) *image.NRGBA {
	out := newCanvas(TableCanvasW, TableCanvasH)
	if src == nil {
		return out.img
	}
	const (
		srcX0, srcY0 = 20, 0
		srcW, srcH   = 72, 55
		dstW, dstH   = 81, 62
		dstX0, dstY0 = (TableCanvasW - dstW) / 2, TableCanvasH - dstH - 1 // (15, 4)
	)
	sb := src.Bounds()
	at := func(x, y int) color.NRGBA {
		x += sb.Min.X
		y += sb.Min.Y
		if x < sb.Min.X || y < sb.Min.Y || x >= sb.Max.X || y >= sb.Max.Y {
			return color.NRGBA{}
		}
		c := src.RGBAAt(x, y)
		if c.A == 0 {
			return color.NRGBA{}
		}
		return color.NRGBA{R: c.R, G: c.G, B: c.B, A: 255}
	}
	for y := 0; y < dstH; y++ {
		sy := srcY0 + y*srcH/dstH
		for x := 0; x < dstW; x++ {
			sx := srcX0 + x*srcW/dstW
			// Drop the two front stools painted over the lower table legs.
			if sy >= 42 && sx >= 29 && sx <= 82 {
				continue
			}
			col := at(sx, sy)
			if col.A == 0 {
				continue
			}
			out.img.SetNRGBA(dstX0+x, dstY0+y, col)
		}
	}
	return out.img
}

// EncodePNG encodes an image deterministically (standard library png encoder).
func EncodePNG(img image.Image) ([]byte, error) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// ChairAssets returns the six chair assets with their canonical names.
func ChairAssets() ([]Asset, error) {
	names := ChairAssetNames()
	out := make([]Asset, 0, len(names))
	for _, name := range names {
		dir, layer := splitChairName(name)
		img, err := DrawChair(dir, layer)
		if err != nil {
			return nil, err
		}
		out = append(out, Asset{Name: name, Img: img})
	}
	return out, nil
}

func splitChairName(name string) (dir, layer string) {
	for _, d := range []string{"down", "up", "side"} {
		for _, l := range []string{"back", "front"} {
			if name == "tavern_chair_"+d+"_"+l {
				return d, l
			}
		}
	}
	return "", ""
}
