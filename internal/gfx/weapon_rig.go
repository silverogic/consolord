package gfx

import (
	"image"
	"image/color"
	"math"
)

// blitWeaponLayer composites a full-canvas weapon/grip PNG onto dst with the
// source grip pivot mapped to gripDst and rotated by rot radians around the
// grip. Rotation is nearest-neighbor (crisp pixel-art arcs); alpha blending
// and optional skin tinting mirror the regular CPU layer blitter.
//
// The weapon PNGs are authored on the same 128x160 canvas as the body with
// the handle pivot at LegacyWearableSockets.HandX/HandY, so gripSrc and
// gripDst are both expressed in canvas pixels. rot > 0 rotates clockwise in
// screen coordinates (y axis points down).
func blitWeaponLayer(dst *image.NRGBA, src *image.NRGBA, gripSrc, gripDst image.Point, rot, scale float64, tint color.RGBA, hasTint bool) {
	if dst == nil || src == nil {
		return
	}
	if scale <= 0 {
		scale = 1
	}
	sb := src.Bounds()
	db := dst.Bounds()

	// Iterate the destination rectangle covering the rotated/scaled bounds.
	cos, sin := math.Cos(rot), math.Sin(rot)
	corners := [4]image.Point{
		{X: sb.Min.X, Y: sb.Min.Y},
		{X: sb.Max.X, Y: sb.Min.Y},
		{X: sb.Max.X, Y: sb.Max.Y},
		{X: sb.Min.X, Y: sb.Max.Y},
	}
	minX, minY := math.MaxInt, math.MaxInt
	maxX, maxY := math.MinInt, math.MinInt
	for _, c := range corners {
		ux := float64(c.X-gripSrc.X) * scale
		uy := float64(c.Y-gripSrc.Y) * scale
		dx := gripDst.X + int(math.Round(cos*ux-sin*uy))
		dy := gripDst.Y + int(math.Round(sin*ux+cos*uy))
		if dx < minX {
			minX = dx
		}
		if dx > maxX {
			maxX = dx
		}
		if dy < minY {
			minY = dy
		}
		if dy > maxY {
			maxY = dy
		}
	}
	x0 := max(db.Min.X, minX)
	x1 := min(db.Max.X, maxX+1)
	y0 := max(db.Min.Y, minY)
	y1 := min(db.Max.Y, maxY+1)

	for dy := y0; dy < y1; dy++ {
		for dx := x0; dx < x1; dx++ {
			rx := float64(dx-gripDst.X) / scale
			ry := float64(dy-gripDst.Y) / scale
			// Inverse rotation to source space.
			sx := gripSrc.X + int(math.Round(cos*rx+sin*ry))
			sy := gripSrc.Y + int(math.Round(-sin*rx+cos*ry))
			if sx < sb.Min.X || sx >= sb.Max.X || sy < sb.Min.Y || sy >= sb.Max.Y {
				continue
			}
			c := src.NRGBAAt(sx, sy)
			if c.A == 0 {
				continue
			}
			if hasTint {
				c.R = uint8(int(c.R) * int(tint.R) / 255)
				c.G = uint8(int(c.G) * int(tint.G) / 255)
				c.B = uint8(int(c.B) * int(tint.B) / 255)
			}
			if c.A == 255 {
				dst.SetNRGBA(dx, dy, c)
				continue
			}
			d := dst.NRGBAAt(dx, dy)
			a := int(c.A)
			inv := 255 - a
			dst.SetNRGBA(dx, dy, color.NRGBA{
				R: uint8((int(c.R)*a + int(d.R)*inv) / 255),
				G: uint8((int(c.G)*a + int(d.G)*inv) / 255),
				B: uint8((int(c.B)*a + int(d.B)*inv) / 255),
				A: uint8(min(255, a+int(d.A)*inv/255)),
			})
		}
	}
}
