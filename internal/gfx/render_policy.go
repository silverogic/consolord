package gfx

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// newPixelDrawOptions returns DrawImageOptions with Nearest-Neighbor filtering
// enforced so pixel-art sprites, tiles, props, and icons remain crisp.
func newPixelDrawOptions() *ebiten.DrawImageOptions {
	return &ebiten.DrawImageOptions{
		Filter: ebiten.FilterNearest,
	}
}

// snapPixel rounds a screen-space coordinate to the nearest integer pixel
// to prevent sub-pixel shimmering and uneven nearest-neighbor texel widths.
func snapPixel(v float64) float64 {
	r := math.Round(v)
	if r == 0 {
		return 0
	}
	return r
}

// snapGeoMTranslation snaps the final translation components (tx, ty) of g to
// exact integer screen pixels while preserving scale, flip, and rotation.
func snapGeoMTranslation(g *ebiten.GeoM) {
	if g == nil {
		return
	}
	tx := g.Element(0, 2)
	ty := g.Element(1, 2)
	dx := snapPixel(tx) - tx
	dy := snapPixel(ty) - ty
	if dx != 0 || dy != 0 {
		g.Translate(dx, dy)
	}
}

// snapIntegerUpscale returns the largest integer scale >= 1 that fits within
// target/src when upscaling (target >= src). When downscaling (target < src),
// it returns an integer-pixel destination scale (round(target)/src).
func snapIntegerUpscale(target, src float64) float64 {
	return snapPixelScale(target, src, false)
}

// snapPixelScale chooses a clean scale for pixel-art sprites:
//   - Upscaling (target >= src): snaps to an integer >= 1 (1x, 2x, 3x, ...).
//     When allowHalf is true and target/src is in [1.5, 2.0), it allows 1.5
//     (exact 3:2 pixel ratio) so mid-size combat sprites preserve visual weight
//     without irregular ratios like 1.05 or 2.5.
//   - Downscaling (target < src): snaps destination size to an integer pixel
//     count (round(target)/src).
func snapPixelScale(target, src float64, allowHalf bool) float64 {
	if src <= 0 || target <= 0 {
		return 1.0
	}
	if target >= src {
		ratio := target / src
		n := math.Floor(ratio)
		if allowHalf && n == 1 && ratio >= 1.5 && ratio < 2.0 {
			return 1.5
		}
		if n < 1 {
			n = 1
		}
		return n
	}
	dst := math.Round(target)
	if dst < 1 {
		dst = 1
	}
	return dst / src
}

// fitPixelScale returns a uniform pixel-art scale to fit (srcW, srcH) inside
// (maxW, maxH), preferring integer upscaling when the box is >= source size.
func fitPixelScale(srcW, srcH, maxW, maxH float64) float64 {
	if srcW <= 0 || srcH <= 0 || maxW <= 0 || maxH <= 0 {
		return 1.0
	}
	s := math.Min(maxW/srcW, maxH/srcH)
	if s >= 1.0 {
		return math.Max(1.0, math.Floor(s))
	}
	// Quantize the limiting axis. Rounding the other axis can overflow a wide icon.
	if maxW/srcW <= maxH/srcH {
		return math.Floor(maxW) / srcW
	}
	return math.Floor(maxH) / srcH
}

// centeredPixelOptions preserves the source aspect ratio and snaps only the
// final origin, including when the destination has odd dimensions.
func centeredPixelOptions(sw, sh, x, y, w, h, scale float64) *ebiten.DrawImageOptions {
	op := newPixelDrawOptions()
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate(snapPixel(x+(w-sw*scale)/2), snapPixel(y+(h-sh*scale)/2))
	return op
}
