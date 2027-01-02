package main

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strings"
)

var (
	colSheetBg     = color.NRGBA{0x14, 0x16, 0x1C, 0xFF}
	colHeaderBg    = color.NRGBA{0x1E, 0x22, 0x2D, 0xFF}
	colCellBgA     = color.NRGBA{0x22, 0x26, 0x31, 0xFF}
	colCellBgB     = color.NRGBA{0x2A, 0x2F, 0x3C, 0xFF}
	colGridBorder  = color.NRGBA{0x47, 0x52, 0x66, 0xFF}
	colAccentGold  = color.NRGBA{0xE8, 0xC1, 0x70, 0xFF}
	colTextLight   = color.NRGBA{0xEC, 0xF0, 0xF6, 0xFF}
	colTextMuted   = color.NRGBA{0x9E, 0xAA, 0xBE, 0xFF}
	colGuideFoot   = color.NRGBA{0x4D, 0xD0, 0xE1, 0xB0}
	colGuideCenter = color.NRGBA{0xE8, 0xC1, 0x70, 0x55}
	colBadgePass   = color.NRGBA{0x4C, 0xAF, 0x50, 0xFF}
	colBadgeWarn   = color.NRGBA{0xFF, 0xB3, 0x00, 0xFF}
	colBadgeFail   = color.NRGBA{0xE5, 0x39, 0x35, 0xFF}
)

// scaleNearest resizes src to (dstW, dstH) using strict Nearest-Neighbor sampling.
func scaleNearest(src *image.NRGBA, dstW, dstH int) *image.NRGBA {
	dst := image.NewNRGBA(image.Rect(0, 0, dstW, dstH))
	sb := src.Bounds()
	sw, sh := sb.Dx(), sb.Dy()
	if sw == 0 || sh == 0 || dstW <= 0 || dstH <= 0 {
		return dst
	}
	for y := 0; y < dstH; y++ {
		sy := sb.Min.Y + (y*sh)/dstH
		for x := 0; x < dstW; x++ {
			sx := sb.Min.X + (x*sw)/dstW
			dst.SetNRGBA(x, y, src.NRGBAAt(sx, sy))
		}
	}
	return dst
}

// renderedCombo holds a combination's rendered images across canonical and 5 viewport stages.
type renderedCombo struct {
	Case      PreviewCase
	Canonical *image.NRGBA
	Stages    []*image.NRGBA // matches InGameViewports order: 72px, 160px, 240px, 320px, 400px
	QA        ComboQAResult
}

// buildFiveStageComparisonSheet generates a side-by-side 72px / 160px / 240px / 320px / 400px comparison sheet
// with checkerboard frames, grid borders, foot-baseline guides, and pixel-crisp labels.
func buildFiveStageComparisonSheet(title string, items []renderedCombo, refFoot160 float64) *image.NRGBA {
	const (
		headerH   = 68
		colHdrH   = 34
		pad       = 16
		metaW     = 230
		rowPadY   = 18
		cellLabel = 18
	)

	colWidths := make([]int, len(InGameViewports))
	maxHeight := 0
	for i, vp := range InGameViewports {
		colWidths[i] = max(vp.Width+36, 128)
		maxHeight = max(maxHeight, vp.Height)
	}
	rowH := maxHeight + cellLabel + rowPadY*2

	totalW := pad*2 + metaW
	for _, cw := range colWidths {
		totalW += cw + pad
	}
	totalH := headerH + colHdrH + pad + len(items)*(rowH+pad)

	canvas := image.NewNRGBA(image.Rect(0, 0, totalW, totalH))
	fillRect(canvas, canvas.Bounds(), colSheetBg)

	// Header banner
	fillRect(canvas, image.Rect(0, 0, totalW, headerH), colHeaderBg)
	drawHLine(canvas, 0, totalW-1, headerH-1, colGridBorder)
	drawText(canvas, title, pad, 14, 2, colAccentGold)
	sub := fmt.Sprintf("NEAREST-NEIGHBOR 5-STAGE VIEWPORT PROOF  |  72PX / 160PX / 240PX / 320PX / 400PX  |  N=%d", len(items))
	drawText(canvas, sub, pad, 42, 1, colTextMuted)

	// Column headers
	colY := headerH
	fillRect(canvas, image.Rect(0, colY, totalW, colY+colHdrH), color.NRGBA{0x19, 0x1D, 0x26, 0xFF})
	drawHLine(canvas, 0, totalW-1, colY+colHdrH-1, colGridBorder)
	drawText(canvas, "COMBINATION / QA", pad+6, colY+12, 1, colTextLight)

	cx := pad + metaW + pad
	for i, vp := range InGameViewports {
		hdr := fmt.Sprintf("%s (%dX%d)", vp.Label, vp.Width, vp.Height)
		tw := measureTextWidth(hdr, 1)
		drawText(canvas, hdr, cx+(colWidths[i]-tw)/2, colY+12, 1, colAccentGold)
		drawVLine(canvas, cx-pad/2, colY, totalH-1, colGridBorder)
		cx += colWidths[i] + pad
	}

	// Rows
	ry := headerH + colHdrH + pad
	for _, item := range items {
		// Row container background
		fillRect(canvas, image.Rect(pad, ry, totalW-pad, ry+rowH), color.NRGBA{0x1A, 0x1E, 0x28, 0xFF})
		drawRectBorder(canvas, image.Rect(pad, ry, totalW-pad, ry+rowH), colGridBorder)

		// Left metadata panel
		mx := pad + 10
		my := ry + 14
		drawText(canvas, item.Case.ID, mx, my, 1, colTextLight)
		drawText(canvas, item.Case.Label, mx, my+16, 1, colTextMuted)
		drawText(canvas, fmt.Sprintf("BODY: %s", item.Case.Spec.BodyType), mx, my+38, 1, colTextMuted)
		drawText(canvas, fmt.Sprintf("DIR : %s", dirName(item.Case.Pose.Facing)), mx, my+52, 1, colTextMuted)
		drawText(canvas, fmt.Sprintf("POSE: %s", frameName(item.Case.Pose.Frame)), mx, my+66, 1, colTextMuted)
		if item.Case.Spec.Outfit != "" {
			drawText(canvas, fmt.Sprintf("OUTF: %s", item.Case.Spec.Outfit), mx, my+80, 1, colTextMuted)
		}
		if item.Case.Spec.Headgear != "" && item.Case.Spec.Headgear != "none" {
			drawText(canvas, fmt.Sprintf("HEAD: %s", item.Case.Spec.Headgear), mx, my+94, 2, colTextMuted)
		}

		// QA status badge
		badgeCol := colBadgePass
		switch item.QA.Status {
		case "warn":
			badgeCol = colBadgeWarn
		case "fail":
			badgeCol = colBadgeFail
		}
		badgeRect := image.Rect(mx, my+118, mx+96, my+136)
		fillRect(canvas, badgeRect, badgeCol)
		drawText(canvas, "QA: "+strings.ToUpper(item.QA.Status), mx+8, my+123, 1, color.NRGBA{0x10, 0x12, 0x16, 0xFF})

		// Canonical metrics summary
		drawText(canvas, fmt.Sprintf("BBOX 160: %dX%d", item.QA.Canonical.BBox.Width, item.QA.Canonical.BBox.Height), mx, my+152, 1, colTextMuted)
		drawText(canvas, fmt.Sprintf("FOOT 160: Y=%d (%+.1f)", item.QA.Canonical.FootY, item.QA.Canonical.FootDriftPx), mx, my+166, 1, colTextMuted)
		if len(item.QA.Stages) > 0 {
			drawText(canvas, fmt.Sprintf("FOOT  72: Y=%d (%+.1f)", item.QA.Stages[0].FootY, item.QA.Stages[0].FootDriftPx), mx, my+180, 1, colTextMuted)
		}
		drawText(canvas, fmt.Sprintf("MARG T%d B%d L%d R%d",
			item.QA.Canonical.Margins.Top, item.QA.Canonical.Margins.Bottom,
			item.QA.Canonical.Margins.Left, item.QA.Canonical.Margins.Right), mx, my+194, 2, colTextMuted)

		// 5 Viewport cells aligned on a shared bottom ground line
		groundY := ry + rowH - rowPadY - cellLabel
		cx = pad + metaW + pad
		for sIdx, vp := range InGameViewports {
			img := item.Stages[sIdx]
			cellX := cx + (colWidths[sIdx]-vp.Width)/2
			cellY := groundY - vp.Height

			// Checkerboard frame for transparent sprite inspection
			frameRect := image.Rect(cellX, cellY, cellX+vp.Width, cellY+vp.Height)
			drawCheckerboard(canvas, frameRect, 8, colCellBgA, colCellBgB)

			// Center vertical guide & reference foot baseline guide
			centerX := cellX + vp.Width/2
			drawVLine(canvas, centerX, cellY, cellY+vp.Height-1, colGuideCenter)
			refY := cellY + int(math.Round(refFoot160*float64(vp.Height-1)/159.0))
			if refY >= cellY && refY < cellY+vp.Height {
				drawHLine(canvas, cellX, cellX+vp.Width-1, refY, colGuideFoot)
			}

			// Blit sprite
			blitAlpha(canvas, img, cellX, cellY)
			drawRectBorder(canvas, frameRect, colGridBorder)

			// Footer label under each stage cell
			lbl := fmt.Sprintf("%dPX (%dX%d)", vp.Height, vp.Width, vp.Height)
			tw := measureTextWidth(lbl, 1)
			drawText(canvas, lbl, cx+(colWidths[sIdx]-tw)/2, groundY+6, 1, colTextMuted)

			cx += colWidths[sIdx] + pad
		}

		ry += rowH + pad
	}

	return canvas
}

// buildCompactGridSheet builds a labelled grid sheet at a chosen viewport stage (e.g. 240px or 72px)
// for 4-direction or body-type comparison.
func buildCompactGridSheet(title, subtitle string, cols int, stageIdx int, items []renderedCombo, refFoot160 float64) *image.NRGBA {
	if cols < 1 {
		cols = 4
	}
	vp := InGameViewports[stageIdx]
	const (
		headerH = 62
		pad     = 14
		labelH  = 34
	)
	cellW := max(vp.Width+28, 136)
	cellH := vp.Height + labelH + 16
	rows := (len(items) + cols - 1) / cols
	if rows < 1 {
		rows = 1
	}

	totalW := pad + cols*(cellW+pad)
	totalH := headerH + pad + rows*(cellH+pad)

	canvas := image.NewNRGBA(image.Rect(0, 0, totalW, totalH))
	fillRect(canvas, canvas.Bounds(), colSheetBg)
	fillRect(canvas, image.Rect(0, 0, totalW, headerH), colHeaderBg)
	drawHLine(canvas, 0, totalW-1, headerH-1, colGridBorder)
	drawText(canvas, title, pad, 12, 2, colAccentGold)
	drawText(canvas, subtitle, pad, 38, 1, colTextMuted)

	for idx, item := range items {
		r := idx / cols
		c := idx % cols
		x0 := pad + c*(cellW+pad)
		y0 := headerH + pad + r*(cellH+pad)

		cellRect := image.Rect(x0, y0, x0+cellW, y0+cellH)
		fillRect(canvas, cellRect, color.NRGBA{0x1A, 0x1E, 0x28, 0xFF})
		drawRectBorder(canvas, cellRect, colGridBorder)

		sx := x0 + (cellW-vp.Width)/2
		sy := y0 + 8
		frameRect := image.Rect(sx, sy, sx+vp.Width, sy+vp.Height)
		drawCheckerboard(canvas, frameRect, 8, colCellBgA, colCellBgB)

		refY := sy + int(math.Round(refFoot160*float64(vp.Height-1)/159.0))
		if refY >= sy && refY < sy+vp.Height {
			drawHLine(canvas, sx, sx+vp.Width-1, refY, colGuideFoot)
		}

		blitAlpha(canvas, item.Stages[stageIdx], sx, sy)
		drawRectBorder(canvas, frameRect, colGridBorder)

		lbl1 := item.Case.ID
		if len(lbl1) > 20 {
			lbl1 = lbl1[:20]
		}
		tw1 := measureTextWidth(lbl1, 1)
		drawText(canvas, lbl1, x0+(cellW-tw1)/2, sy+vp.Height+6, 1, colTextLight)

		lbl2 := fmt.Sprintf("%s / %s", dirName(item.Case.Pose.Facing), strings.ToUpper(item.QA.Status))
		tw2 := measureTextWidth(lbl2, 1)
		drawText(canvas, lbl2, x0+(cellW-tw2)/2, sy+vp.Height+18, 1, colTextMuted)
	}

	return canvas
}

func savePNG(path string, img image.Image) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

func fillRect(dst *image.NRGBA, r image.Rectangle, col color.NRGBA) {
	r = r.Intersect(dst.Bounds())
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			dst.SetNRGBA(x, y, col)
		}
	}
}

func drawCheckerboard(dst *image.NRGBA, r image.Rectangle, tile int, a, b color.NRGBA) {
	r = r.Intersect(dst.Bounds())
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			if (((x-r.Min.X)/tile)+((y-r.Min.Y)/tile))%2 == 0 {
				dst.SetNRGBA(x, y, a)
			} else {
				dst.SetNRGBA(x, y, b)
			}
		}
	}
}

func drawHLine(dst *image.NRGBA, x0, x1, y int, col color.NRGBA) {
	b := dst.Bounds()
	if y < b.Min.Y || y >= b.Max.Y {
		return
	}
	for x := max(x0, b.Min.X); x <= min(x1, b.Max.X-1); x++ {
		blendPixel(dst, x, y, col)
	}
}

func drawVLine(dst *image.NRGBA, x, y0, y1 int, col color.NRGBA) {
	b := dst.Bounds()
	if x < b.Min.X || x >= b.Max.X {
		return
	}
	for y := max(y0, b.Min.Y); y <= min(y1, b.Max.Y-1); y++ {
		blendPixel(dst, x, y, col)
	}
}

func drawRectBorder(dst *image.NRGBA, r image.Rectangle, col color.NRGBA) {
	if r.Empty() {
		return
	}
	drawHLine(dst, r.Min.X, r.Max.X-1, r.Min.Y, col)
	drawHLine(dst, r.Min.X, r.Max.X-1, r.Max.Y-1, col)
	drawVLine(dst, r.Min.X, r.Min.Y, r.Max.Y-1, col)
	drawVLine(dst, r.Max.X-1, r.Min.Y, r.Max.Y-1, col)
}

func blitAlpha(dst, src *image.NRGBA, dx, dy int) {
	sb := src.Bounds()
	db := dst.Bounds()
	for y := 0; y < sb.Dy(); y++ {
		ty := dy + y
		if ty < db.Min.Y || ty >= db.Max.Y {
			continue
		}
		for x := 0; x < sb.Dx(); x++ {
			tx := dx + x
			if tx < db.Min.X || tx >= db.Max.X {
				continue
			}
			c := src.NRGBAAt(sb.Min.X+x, sb.Min.Y+y)
			if c.A == 0 {
				continue
			}
			blendPixel(dst, tx, ty, c)
		}
	}
}

func blendPixel(dst *image.NRGBA, x, y int, src color.NRGBA) {
	if src.A == 255 {
		dst.SetNRGBA(x, y, src)
		return
	}
	if src.A == 0 {
		return
	}
	bg := dst.NRGBAAt(x, y)
	sa := uint32(src.A)
	inv := 255 - sa
	out := color.NRGBA{
		R: uint8((uint32(src.R)*sa + uint32(bg.R)*inv) / 255),
		G: uint8((uint32(src.G)*sa + uint32(bg.G)*inv) / 255),
		B: uint8((uint32(src.B)*sa + uint32(bg.B)*inv) / 255),
		A: 255,
	}
	dst.SetNRGBA(x, y, out)
}
