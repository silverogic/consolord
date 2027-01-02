package gfx

import (
	"image"
	"image/color"
	"math"
)

// paintBuf is the material-aware pixel buffer of the R0/R1 building pipeline.
// Every opaque pixel remembers its (material, ramp tone) so shading passes can
// darken/lighten along the palette ramp without inventing off-palette colours.
type paintBuf struct {
	w, h int
	ctx  *PaintCtx
	col  []color.RGBA
	mat  []MatID
	tone []uint8
	occ  []bool
	seed int

	// Meta recorders (pixel coordinates, converted to normalized values).
	wins   []WindowPoint
	smoke  []WindowPoint
	sign   *WindowPoint
	forge  *WindowPoint
	doorCX int
	doorCY int
}

func newPaintBuf(w, h int, ctx *PaintCtx) *paintBuf {
	n := w * h
	p := &paintBuf{
		w: w, h: h, ctx: ctx,
		col:  make([]color.RGBA, n),
		mat:  make([]MatID, n),
		tone: make([]uint8, n),
		occ:  make([]bool, n),
		seed: ctx.Seed,
	}
	return p
}

func (p *paintBuf) in(x, y int) bool { return x >= 0 && y >= 0 && x < p.w && y < p.h }

func (p *paintBuf) idx(x, y int) int { return y*p.w + x }

// set writes a palette-resolved pixel. Out-of-bounds writes are ignored.
func (p *paintBuf) set(x, y int, m MatID, tone int) {
	if !p.in(x, y) {
		return
	}
	if m == MatInk {
		tone = 0
	} else {
		tone = int(clampTone(tone))
	}
	i := p.idx(x, y)
	p.occ[i] = true
	p.mat[i] = m
	p.tone[i] = uint8(tone)
	p.col[i] = p.ctx.Col(m, tone)
}

// erase clears a pixel to transparent.
func (p *paintBuf) erase(x, y int) {
	if !p.in(x, y) {
		return
	}
	i := p.idx(x, y)
	p.occ[i] = false
	p.col[i] = color.RGBA{}
	p.mat[i] = 0
	p.tone[i] = 0
}

func (p *paintBuf) opaque(x, y int) bool {
	return p.in(x, y) && p.occ[p.idx(x, y)]
}

func (p *paintBuf) get(x, y int) (MatID, int, bool) {
	if !p.in(x, y) {
		return 0, 0, false
	}
	i := p.idx(x, y)
	if !p.occ[i] {
		return 0, 0, false
	}
	return p.mat[i], int(p.tone[i]), true
}

// darken steps an opaque pixel down the ramp by d tones.
func (p *paintBuf) darken(x, y, d int) {
	if !p.in(x, y) || d <= 0 {
		return
	}
	i := p.idx(x, y)
	if !p.occ[i] || p.mat[i] == MatInk {
		return
	}
	t := int(p.tone[i]) - d
	if t < 0 {
		t = 0
	}
	p.tone[i] = uint8(t)
	p.col[i] = p.ctx.Col(p.mat[i], t)
}

// lighten steps an opaque pixel up the ramp by d tones.
func (p *paintBuf) lighten(x, y, d int) {
	if !p.in(x, y) || d <= 0 {
		return
	}
	i := p.idx(x, y)
	if !p.occ[i] || p.mat[i] == MatInk {
		return
	}
	t := int(p.tone[i]) + d
	if t > 4 {
		t = 4
	}
	p.tone[i] = uint8(t)
	p.col[i] = p.ctx.Col(p.mat[i], t)
}

// tintTone forces an opaque pixel to an absolute tone on its own ramp.
func (p *paintBuf) setTone(x, y, t int) {
	if !p.in(x, y) {
		return
	}
	i := p.idx(x, y)
	if !p.occ[i] || p.mat[i] == MatInk {
		return
	}
	t = int(clampTone(t))
	p.tone[i] = uint8(t)
	p.col[i] = p.ctx.Col(p.mat[i], t)
}

// swapMat recolours an opaque pixel to another material at the same tone.
func (p *paintBuf) swapMat(x, y int, m MatID, tone int) {
	if !p.in(x, y) {
		return
	}
	i := p.idx(x, y)
	if !p.occ[i] {
		return
	}
	p.mat[i] = m
	p.tone[i] = clampTone(tone)
	p.col[i] = p.ctx.Col(m, tone)
}

// ink paints warm ink directly (ignores the tone ramp).
func (p *paintBuf) ink(x, y int) { p.set(x, y, MatInk, 0) }

func (p *paintBuf) fillRect(x, y, w, h int, m MatID, tone int) {
	for yy := y; yy < y+h; yy++ {
		for xx := x; xx < x+w; xx++ {
			p.set(xx, yy, m, tone)
		}
	}
}

func (p *paintBuf) rectInk(x, y, w, h int) {
	for xx := x; xx < x+w; xx++ {
		p.ink(xx, y)
		p.ink(xx, y+h-1)
	}
	for yy := y; yy < y+h; yy++ {
		p.ink(x, yy)
		p.ink(x+w-1, yy)
	}
}

func (p *paintBuf) eraseRect(x, y, w, h int) {
	for yy := y; yy < y+h; yy++ {
		for xx := x; xx < x+w; xx++ {
			p.erase(xx, yy)
		}
	}
}

func (p *paintBuf) hLine(x0, x1, y int, m MatID, tone int) {
	if x0 > x1 {
		x0, x1 = x1, x0
	}
	for x := x0; x <= x1; x++ {
		p.set(x, y, m, tone)
	}
}

func (p *paintBuf) vLine(x, y0, y1 int, m MatID, tone int) {
	if y0 > y1 {
		y0, y1 = y1, y0
	}
	for y := y0; y <= y1; y++ {
		p.set(x, y, m, tone)
	}
}

// line draws a 1px Bresenham line.
func (p *paintBuf) line(x0, y0, x1, y1 int, m MatID, tone int) {
	dx := absInt(x1 - x0)
	sx := -1
	if x0 < x1 {
		sx = 1
	}
	dy := -absInt(y1 - y0)
	sy := -1
	if y0 < y1 {
		sy = 1
	}
	err := dx + dy
	for {
		p.set(x0, y0, m, tone)
		if x0 == x1 && y0 == y1 {
			break
		}
		e2 := 2 * err
		if e2 >= dy {
			err += dy
			x0 += sx
		}
		if e2 <= dx {
			err += dx
			y0 += sy
		}
	}
}

// poly fills a simple polygon (even-odd) sampled at pixel centres.
func (p *paintBuf) poly(pts [][2]float64, m MatID, tone int) {
	if len(pts) < 3 {
		return
	}
	minY, maxY := math.MaxFloat64, -math.MaxFloat64
	for _, pt := range pts {
		minY = math.Min(minY, pt[1])
		maxY = math.Max(maxY, pt[1])
	}
	y0 := int(math.Floor(minY))
	y1 := int(math.Ceil(maxY))
	if y0 < 0 {
		y0 = 0
	}
	if y1 > p.h-1 {
		y1 = p.h - 1
	}
	for y := y0; y <= y1; y++ {
		sy := float64(y) + 0.5
		var xs []float64
		for i := 0; i < len(pts); i++ {
			a := pts[i]
			b := pts[(i+1)%len(pts)]
			if (a[1] <= sy && b[1] > sy) || (b[1] <= sy && a[1] > sy) {
				t := (sy - a[1]) / (b[1] - a[1])
				xs = append(xs, a[0]+t*(b[0]-a[0]))
			}
		}
		// insertion sort (few crossings)
		for i := 1; i < len(xs); i++ {
			for j := i; j > 0 && xs[j] < xs[j-1]; j-- {
				xs[j], xs[j-1] = xs[j-1], xs[j]
			}
		}
		for i := 0; i+1 < len(xs); i += 2 {
			x0 := int(math.Floor(xs[i] + 0.5))
			x1 := int(math.Floor(xs[i+1] - 0.5))
			if x1 < x0 {
				continue
			}
			for x := x0; x <= x1; x++ {
				p.set(x, y, m, tone)
			}
		}
	}
}

// shadePoly darkens/lightens an existing polygon region along each pixel ramp.
func (p *paintBuf) shadePoly(pts [][2]float64, delta int) {
	if delta == 0 {
		return
	}
	if delta < 0 {
		p.iteratePoly(pts, func(x, y int) { p.darken(x, y, -delta) })
	} else {
		p.iteratePoly(pts, func(x, y int) { p.lighten(x, y, delta) })
	}
}

func (p *paintBuf) iteratePoly(pts [][2]float64, fn func(x, y int)) {
	if len(pts) < 3 {
		return
	}
	minY, maxY := math.MaxFloat64, -math.MaxFloat64
	for _, pt := range pts {
		minY = math.Min(minY, pt[1])
		maxY = math.Max(maxY, pt[1])
	}
	y0 := maxInt(0, int(math.Floor(minY)))
	y1 := minInt(p.h-1, int(math.Ceil(maxY)))
	for y := y0; y <= y1; y++ {
		sy := float64(y) + 0.5
		var xs []float64
		for i := 0; i < len(pts); i++ {
			a := pts[i]
			b := pts[(i+1)%len(pts)]
			if (a[1] <= sy && b[1] > sy) || (b[1] <= sy && a[1] > sy) {
				t := (sy - a[1]) / (b[1] - a[1])
				xs = append(xs, a[0]+t*(b[0]-a[0]))
			}
		}
		for i := 1; i < len(xs); i++ {
			for j := i; j > 0 && xs[j] < xs[j-1]; j-- {
				xs[j], xs[j-1] = xs[j-1], xs[j]
			}
		}
		for i := 0; i+1 < len(xs); i += 2 {
			x0 := int(math.Floor(xs[i] + 0.5))
			x1 := int(math.Floor(xs[i+1] - 0.5))
			for x := x0; x <= x1; x++ {
				fn(x, y)
			}
		}
	}
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// disc fills a solid circle.
func (p *paintBuf) disc(cx, cy, r int, m MatID, tone int) {
	for y := cy - r; y <= cy+r; y++ {
		for x := cx - r; x <= cx+r; x++ {
			dx, dy := x-cx, y-cy
			if dx*dx+dy*dy <= r*r {
				p.set(x, y, m, tone)
			}
		}
	}
}

// ring paints an annulus of outer radius r and inner radius r-thickness.
func (p *paintBuf) ring(cx, cy, r, thick int, m MatID, tone int) {
	ri := r - thick
	for y := cy - r; y <= cy+r; y++ {
		for x := cx - r; x <= cx+r; x++ {
			dx, dy := x-cx, y-cy
			d2 := dx*dx + dy*dy
			if d2 <= r*r && d2 > ri*ri {
				p.set(x, y, m, tone)
			}
		}
	}
}

// ellipse fills an axis-aligned ellipse.
func (p *paintBuf) ellipse(cx, cy, rx, ry int, m MatID, tone int) {
	if rx <= 0 || ry <= 0 {
		return
	}
	for y := cy - ry; y <= cy+ry; y++ {
		for x := cx - rx; x <= cx+rx; x++ {
			dx := float64(x-cx) / float64(rx)
			dy := float64(y-cy) / float64(ry)
			if dx*dx+dy*dy <= 1.0 {
				p.set(x, y, m, tone)
			}
		}
	}
}

// pixel hash helpers (deterministic, position+seed based).
func hash32(x, y, seed uint32) uint32 {
	h := uint32(x)*374761393 + uint32(y)*668265263 + seed*1442695041
	h = (h ^ (h >> 13)) * 1274126177
	h ^= h >> 16
	return h
}

func (p *paintBuf) hash(x, y int) int {
	return int(hash32(uint32(x), uint32(y), uint32(p.seed+17)) % 1024)
}

func (p *paintBuf) hashAt(x, y, salt int) int {
	return int(hash32(uint32(x+salt*23), uint32(y+salt*41), uint32(p.seed+salt*7+3)) % 1024)
}

// darkenDither darkens a pixel by 1 when the ordered dither threshold is
// below strength (0..1). Used for AO falloff and soft shading bands.
func (p *paintBuf) darkenDither(x, y int, strength float64) {
	if strength <= 0 || float64(Bayer4(x, y))+0.5 >= strength*16 {
		return
	}
	p.darken(x, y, 1)
}

// applyShade shifts tone across a rectangle: a horizontal + vertical gradient
// (light from top-left) with ordered dithering between steps.
func (p *paintBuf) applyShade(x0, y0, x1, y1 int, horiz, vert float64) {
	w := maxInt(1, x1-x0)
	h := maxInt(1, y1-y0)
	for y := y0; y < y1; y++ {
		ty := float64(y-y0) / float64(h)
		for x := x0; x < x1; x++ {
			if !p.opaque(x, y) {
				continue
			}
			tx := float64(x-x0) / float64(w)
			// delta negative = darker; quantize with bayer
			delta := -(horiz*tx + vert*ty)
			if delta <= 0 {
				// lighten fraction (only if small)
				step := int(math.Floor(delta * -1))
				frac := (delta * -1) - float64(step)
				if step > 0 {
					p.lighten(x, y, step)
				}
				if frac > 0 && float64(Bayer4(x, y))+0.5 < frac*16 {
					p.lighten(x, y, 1)
				}
				continue
			}
			step := int(math.Floor(delta))
			frac := delta - float64(step)
			if step > 0 {
				p.darken(x, y, step)
			}
			if frac > 0 && float64(Bayer4(x, y))+0.5 < frac*16 {
				p.darken(x, y, 1)
			}
		}
	}
}

// aoBand darkens existing pixels directly below a horizontal overhang. It
// uses two hard rows plus a dithered falloff so the ambient occlusion band
// reads as a soft pixel-art shadow.
func (p *paintBuf) aoBand(x0, x1, yTop, height, solidRows int) {
	for x := x0; x <= x1; x++ {
		for d := 0; d < height; d++ {
			y := yTop + d
			if !p.opaque(x, y) {
				continue
			}
			if d < solidRows {
				p.darken(x, y, 2)
			} else if d < solidRows+2 {
				p.darken(x, y, 1)
			} else {
				rem := float64(height-d) / float64(maxInt(1, height-solidRows))
				p.darkenDither(x, y, rem*0.75)
			}
		}
	}
}

// castShadow darkens opaque pixels inside (and to the right/below of) a
// simple offset silhouette mask with a dithered soft edge.
func (p *paintBuf) castShadow(mask []bool, dx, dy, strength int) {
	if dx == 0 && dy == 0 {
		return
	}
	// copy snapshot so shadow does not feed back
	for y := 0; y < p.h; y++ {
		for x := 0; x < p.w; x++ {
			if !mask[y*p.w+x] {
				continue
			}
			tx, ty := x+dx, y+dy
			if !p.opaque(tx, ty) {
				continue
			}
			// dither far edge for soft falloff
			mo := (tx*7 + ty*13) % 5
			if dy > 3 && ty-y > dy-3 && mo == 0 {
				continue
			}
			p.darken(tx, ty, strength)
		}
	}
}

// copyMask snapshots the current opaque mask of a rectangle.
func (p *paintBuf) copyMask() []bool {
	m := make([]bool, len(p.occ))
	copy(m, p.occ)
	return m
}

// finish runs the P5 post passes: outline (warm ink 1px outside the current
// silhouette, preserving interior ink), rim light on top/left edges, and
// returns the final RGBA image with binary alpha.
func (p *paintBuf) finish() *image.RGBA {
	// 1. Snapshot silhouette, add 1px ink outline outside it.
	orig := make([]bool, len(p.occ))
	copy(orig, p.occ)
	for y := 0; y < p.h; y++ {
		for x := 0; x < p.w; x++ {
			if orig[y*p.w+x] {
				continue
			}
			if (p.in(x-1, y) && orig[y*p.w+x-1]) || (p.in(x+1, y) && orig[y*p.w+x+1]) ||
				(p.in(x, y-1) && orig[(y-1)*p.w+x]) || (p.in(x, y+1) && orig[(y+1)*p.w+x]) {
				p.ink(x, y)
			}
		}
	}
	// 2. Rim light: pixels on the top/left edge of the pre-outline silhouette
	// receive a 1-step ramp lift (warm rim), except pure ink line pixels.
	for y := 0; y < p.h; y++ {
		for x := 0; x < p.w; x++ {
			if !orig[y*p.w+x] {
				continue
			}
			upOpen := !p.in(x, y-1) || !orig[(y-1)*p.w+x]
			leftOpen := !p.in(x-1, y) || !orig[y*p.w+x-1]
			if !upOpen && !leftOpen {
				continue
			}
			i := y*p.w + x
			if p.mat[i] == MatInk {
				continue
			}
			p.lighten(x, y, 1)
		}
	}
	// 3. Emit the final image (binary alpha).
	img := image.NewRGBA(image.Rect(0, 0, p.w, p.h))
	for y := 0; y < p.h; y++ {
		for x := 0; x < p.w; x++ {
			i := y*p.w + x
			if !p.occ[i] {
				continue
			}
			c := p.col[i]
			c.A = 0xFF
			img.SetRGBA(x, y, c)
		}
	}
	return img
}

// recordWindow stores a window's glass centre and pane size for night lights.
func (p *paintBuf) recordWindow(cx, cy, paneW, paneH int) {
	p.wins = append(p.wins, WindowPoint{
		U: float64(cx) / float64(p.w), V: float64(cy) / float64(p.h),
		W: float64(paneW) / float64(p.w), H: float64(paneH) / float64(p.h),
	})
}

func (p *paintBuf) recordSmoke(x, y int) {
	p.smoke = append(p.smoke, WindowPoint{U: float64(x) / float64(p.w), V: float64(y) / float64(p.h)})
}

// buildMeta converts recorded anchors into a BuildingMeta for this sprite.
func (p *paintBuf) buildMeta(id, doorStyle string) BuildingMeta {
	m := BuildingMeta{
		ID:          id,
		DoorAnchorX: float64(p.doorCX) / float64(p.w),
		DoorAnchorY: float64(p.doorCY) / float64(p.h),
		DoorStyle:   DoorStyle(doorStyle),
		FootprintW:  5, FootprintD: 3,
		WindowPoints: append([]WindowPoint(nil), p.wins...),
		SmokePoints:  append([]WindowPoint(nil), p.smoke...),
	}
	if p.sign != nil {
		v := *p.sign
		m.SignGlow = &v
	}
	if p.forge != nil {
		v := *p.forge
		m.ForgeGlow = &v
	}
	return m
}
