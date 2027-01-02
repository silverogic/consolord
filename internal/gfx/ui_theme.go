package gfx

import (
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

var (
	colFrameOuter = color.RGBA{0x3E, 0x32, 0x26, 0xFF}
	colFrameInner = color.RGBA{0x7A, 0x64, 0x46, 0xFF}
	colFrameHi    = color.RGBA{0xC8, 0xA4, 0x64, 0xFF}
	colRivet      = color.RGBA{0xEB, 0xBE, 0x5E, 0xFF}
	colPanelDeep  = color.RGBA{0x1A, 0x16, 0x13, 0xFF}
	colHeaderBand = color.RGBA{0x28, 0x21, 0x1B, 0xFF}
)

// drawMedievalPanel renders a classic 16-bit medieval RPG double-beveled panel with
// subtle top highlight, inner recessed border, and 4 gold corner rivets.
func drawMedievalPanel(screen *ebiten.Image, x, y, w, h int, fill color.RGBA, goldAccent bool) {
	if w <= 8 || h <= 8 {
		return
	}
	fx, fy, fw, fh := float32(x), float32(y), float32(w), float32(h)
	// Outer dark outline
	vector.DrawFilledRect(screen, fx, fy, fw, fh, fill, false)
	borderCol := colFrameInner
	if goldAccent {
		borderCol = colGold
	}
	vector.StrokeRect(screen, fx, fy, fw, fh, 2, colFrameOuter, false)
	vector.StrokeRect(screen, fx+2, fy+2, fw-4, fh-4, 1, borderCol, false)
	// Subtle warm top highlight strip inside bezel
	vector.DrawFilledRect(screen, fx+4, fy+3, fw-8, 1, color.RGBA{0xFF, 0xE6, 0xB8, 0x2A}, false)
	// 4 medieval corner rivets
	const r float32 = 3
	riv := colFrameHi
	if goldAccent {
		riv = colRivet
	}
	vector.DrawFilledRect(screen, fx+3, fy+3, r, r, riv, false)
	vector.DrawFilledRect(screen, fx+fw-3-r, fy+3, r, r, riv, false)
	vector.DrawFilledRect(screen, fx+3, fy+fh-3-r, r, r, riv, false)
	vector.DrawFilledRect(screen, fx+fw-3-r, fy+fh-3-r, r, r, riv, false)
}

// medallionCropRect computes the square head-and-shoulders portrait crop for a Paper-Doll sprite.
// Tuned for 2.7-head 128x160 proportions across all 4 builds (balanced, compact, broad, tall)
// so neither tall headgear nor chin/shoulders are clipped, and scales proportionally for any sprite size.
func medallionCropRect(bounds image.Rectangle) image.Rectangle {
	w, h := bounds.Dx(), bounds.Dy()
	if w <= 0 || h <= 0 {
		return image.Rectangle{}
	}
	// Canonical 128x160 portrait square: x=[12..116], y=[6..110] (104x104, centered at x=64).
	x0 := bounds.Min.X + (w*12)/PaperDollW
	x1 := bounds.Min.X + (w*116)/PaperDollW
	y0 := bounds.Min.Y + (h*6)/PaperDollH
	y1 := bounds.Min.Y + (h*110)/PaperDollH
	if x0 < bounds.Min.X {
		x0 = bounds.Min.X
	}
	if y0 < bounds.Min.Y {
		y0 = bounds.Min.Y
	}
	if x1 > bounds.Max.X {
		x1 = bounds.Max.X
	}
	if y1 > bounds.Max.Y {
		y1 = bounds.Max.Y
	}
	return image.Rect(x0, y0, x1, y1)
}

// medallionInnerRect returns the drawable interior strictly inside drawMedievalPanel's bevels.
func medallionInnerRect(x, y, size int) image.Rectangle {
	if size <= 8 {
		return image.Rectangle{}
	}
	return image.Rect(x+4, y+4, x+size-4, y+size-4)
}

// drawHeroMedallion draws a live Paper-Doll portrait crop inside a beveled medieval medallion frame.
func drawHeroMedallion(screen *ebiten.Image, sp *ebiten.Image, x, y, size int) {
	drawMedievalPanel(screen, x, y, size, size, color.RGBA{0x24, 0x2C, 0x24, 0xFF}, true)
	if sp == nil {
		return
	}
	crop := medallionCropRect(sp.Bounds())
	inner := medallionInnerRect(x, y, size)
	if crop.Empty() || inner.Empty() {
		return
	}
	sub := sp.SubImage(crop).(*ebiten.Image)
	cw, ch := float64(crop.Dx()), float64(crop.Dy())
	sc := min(float64(inner.Dx())/cw, float64(inner.Dy())/ch)
	dw, dh := cw*sc, ch*sc
	dx := float64(inner.Min.X) + (float64(inner.Dx())-dw)/2
	dy := float64(inner.Min.Y) + (float64(inner.Dy())-dh)/2
	op := &ebiten.DrawImageOptions{}
	op.Filter = ebiten.FilterNearest
	op.GeoM.Scale(sc, sc)
	op.GeoM.Translate(dx, dy)
	screen.DrawImage(sub, op)
}

// drawRegionBanner draws an atmospheric fading medieval banner across the top of the map viewport
// whenever the player walks across an interconnected city/wilds border.
func (a *App) drawRegionBanner(screen *ebiten.Image, text string, alpha uint8, x, y, w int) {
	if text == "" || alpha < 10 {
		return
	}
	bw := min(w-80, 560)
	bx := x + (w-bw)/2
	by := y + 18
	bh := 44
	bg := color.RGBA{0x18, 0x14, 0x11, uint8(float64(alpha) * 0.88)}
	bd := color.RGBA{0xEB, 0xBE, 0x5E, alpha}
	vector.DrawFilledRect(screen, float32(bx), float32(by), float32(bw), float32(bh), bg, false)
	vector.StrokeRect(screen, float32(bx), float32(by), float32(bw), float32(bh), 1.5, bd, false)
	vector.DrawFilledRect(screen, float32(bx+8), float32(by+4), float32(bw-16), 1, color.RGBA{0xEB, 0xBE, 0x5E, alpha / 2}, false)
	vector.DrawFilledRect(screen, float32(bx+8), float32(by+bh-5), float32(bw-16), 1, color.RGBA{0xEB, 0xBE, 0x5E, alpha / 2}, false)

	label := "══  " + text + "  ══"
	tw := a.measureWidth(label, 17)
	tx := bx + max(12, (bw-int(tw))/2)
	a.drawText(screen, label, tx, by+12, 17, color.RGBA{0xF5, 0xE2, 0xAE, alpha})
}
