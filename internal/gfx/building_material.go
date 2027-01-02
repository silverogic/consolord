package gfx

import (
	"math"
)

// Material fills, architectural primitives and stamp compositing for the
// R0/R1 building pipeline. All functions paint through paintBuf so every
// pixel stays on the active PaintCtx palette ramps.

// stamp composites a committed detail stamp from the atlas. flipX mirrors it
// horizontally. Returns the placed width and height.
func (p *paintBuf) stamp(name string, x, y int, flipX bool) (int, int) {
	sp, ok := loadStampAtlas()[name]
	if !ok || sp == nil {
		return 0, 0
	}
	for sy := 0; sy < sp.h; sy++ {
		for sx := 0; sx < sp.w; sx++ {
			i := sy*sp.w + sx
			if !sp.ok[i] {
				continue
			}
			dx := sx
			if flipX {
				dx = sp.w - 1 - sx
			}
			p.set(x+dx, y+sy, sp.mat[i], int(sp.tone[i]))
		}
	}
	return sp.w, sp.h
}

// ---------------------------------------------------------------------------
// Wall materials
// ---------------------------------------------------------------------------

// fillWall dispatches to the material-specific facade fill.
func (p *paintBuf) fillWall(x0, y0, x1, y1 int, mat MatID, seed int) {
	if x1 <= x0 || y1 <= y0 {
		return
	}
	switch mat {
	case MatBrick:
		p.fillBrick(x0, y0, x1, y1, seed)
	case MatPlaster:
		p.fillPlaster(x0, y0, x1, y1, seed)
	default:
		p.fillAshlar(x0, y0, x1, y1, mat, seed, 8, 17, 2)
	}
}

// fillAshlar paints coursed stone blocks with mortar joints, per-block tone
// variety, chipped corners, lit top/left bevels, shadowed bottom/right edges
// and moss creeping up from the damp base. Course height defaults to the HD
// wall tile 8px grid so facades align with wall_door.go masonry.
func (p *paintBuf) fillAshlar(x0, y0, x1, y1 int, mat MatID, seed, courseH, blockW, baseTone int) {
	// Mortar bed.
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			t := 0
			if p.hashAt(x/2, y, seed+5)&7 == 0 {
				t = 1
			}
			p.set(x, y, mat, t)
		}
	}
	// Align courses to the absolute 8px grid (y % 8 == 0) so building
	// masonry matches the HD wall autotiler.
	startCourse := floorDiv(y0, courseH)
	endCourse := floorDiv(y1-1, courseH)
	for c := startCourse; c <= endCourse; c++ {
		by := c * courseH
		offset := 0
		if c&1 == 1 {
			offset = blockW / 2
		}
		// Variable block widths per course for a hand-laid look.
		bx := x0 - offset - (p.hashAt(c, 3, seed) % 5)
		for bx < x1 {
			bw := blockW - 3 + (p.hashAt(c, bx, seed+11) % 7)
			if bw < 10 {
				bw = 10
			}
			blkHash := p.hashAt(c, bx/3, seed+17)
			tone := baseTone
			switch blkHash % 6 {
			case 0, 1:
				tone = baseTone + 1
			case 2:
				tone = baseTone - 1
				if tone < 1 {
					tone = 1
				}
			case 3:
				tone = baseTone
			default:
				tone = baseTone + (blkHash >> 5 & 1)
			}
			tone = clampInt(tone, 1, 3)
			xa, xb := maxInt(x0, bx+1), minInt(x1, bx+bw)
			ya, yb := maxInt(y0, by+1), minInt(y1, by+courseH)
			if xa >= xb || ya >= yb {
				bx += bw
				continue
			}
			for y := ya; y < yb; y++ {
				for x := xa; x < xb; x++ {
					t := tone
					// Per-pixel subtle variation inside the block.
					if p.hashAt(x, y, seed+31)&31 == 0 {
						t++
					}
					// Top/left lit bevel, bottom/right shadow bevel.
					if y == ya || x == xa {
						t++
					}
					if y == yb-1 || x == xb-1 {
						t--
					}
					// Chipped / worn corners.
					if p.hashAt(bx+1, by+1, seed+41)&15 == 0 && ((x == xb-1 && y == ya) || (x == xa && y == yb-1)) {
						t = 0
					}
					// Moss / damp near the bottom of the wall and in joints.
					if y > y1-12 && p.hashAt(x/2, y/2, seed+57)%9 == 0 {
						p.set(x, y, MatMoss, 1+p.hashAt(x, y, seed+61)%2)
						continue
					}
					p.set(x, y, mat, clampInt(t, 0, 4))
				}
			}
			// Occasional chisel notch pixel on the block face.
			if blkHash&1 == 0 && xb-xa > 5 && yb-ya > 4 {
				nx := xa + 2 + blkHash>>4%(xb-xa-4)
				ny := ya + 1 + blkHash>>8%(yb-ya-2)
				p.set(nx, ny, mat, 1)
			}
			bx += bw
		}
	}
	// Horizontal mortar lines (1px dark) for crisp coursing.
	for c := startCourse; c <= endCourse; c++ {
		yy := c * courseH
		if yy < y0 || yy >= y1 {
			continue
		}
		for x := x0; x < x1; x++ {
			if p.hashAt(x/3, yy, seed+71)&3 == 0 {
				p.set(x, yy, mat, 1)
			} else {
				p.set(x, yy, mat, 0)
			}
		}
	}
}

// fillBrick paints Flemish/English bonded brick courses: 5px course pitch
// (4px brick + 1px mortar), staggered running bond, per-brick tone shifts,
// lit top edge, shadowed bed and occasional dark headers / soot.
func (p *paintBuf) fillBrick(x0, y0, x1, y1 int, seed int) {
	const courseH, brickW = 5, 11
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			p.set(x, y, MatBrick, 0)
		}
	}
	startCourse := floorDiv(y0, courseH)
	endCourse := floorDiv(y1-1, courseH)
	for c := startCourse; c <= endCourse; c++ {
		by := c * courseH
		offset := 0
		if c&1 == 1 {
			offset = brickW / 2
		}
		bx := x0 - offset - (p.hashAt(c, 7, seed) % 3)
		for bx < x1 {
			bw := brickW
			if p.hashAt(c, bx, seed+3)&7 == 0 {
				bw = brickW - 2
			}
			h := p.hashAt(c, bx, seed+13)
			tone := 2
			switch h % 7 {
			case 0:
				tone = 1 // dark over-fired header
			case 1, 2:
				tone = 3
			default:
				tone = 2 + ((h >> 4) & 1)
			}
			xa, xb := maxInt(x0, bx+1), minInt(x1, bx+bw)
			ya, yb := maxInt(y0, by+1), minInt(y1, by+courseH)
			for y := ya; y < yb; y++ {
				for x := xa; x < xb; x++ {
					t := tone
					if y == ya || x == xa {
						t++
					}
					if y == yb-1 || x == xb-1 {
						t--
					}
					if p.hashAt(x, y, seed+23)&63 == 0 {
						t--
					}
					if y > y1-10 && p.hashAt(x/2, y/2, seed+29)%11 == 0 {
						p.set(x, y, MatMoss, 1+p.hashAt(x, y, seed+31)%2)
						continue
					}
					p.set(x, y, MatBrick, clampInt(t, 0, 4))
				}
			}
			bx += bw
		}
	}
	// Horizontal mortar shadow line for every course.
	for c := startCourse; c <= endCourse; c++ {
		yy := c * courseH
		if yy < y0 || yy >= y1 {
			continue
		}
		for x := x0; x < x1; x++ {
			t := 0
			if p.hashAt(x/4, yy, seed+37)&5 == 0 {
				t = 1
			}
			p.set(x, yy, MatBrick, t)
		}
	}
}

// fillPlaster paints lime plaster with trowel mottling, hairline cracks,
// damp staining near the base and a few patches where the render has fallen
// away to reveal brick. Ready for half-timbering on top.
func (p *paintBuf) fillPlaster(x0, y0, x1, y1 int, seed int) {
	w, h := x1-x0, y1-y0
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			// Base tone with large soft trowel clouds (2-3px cells).
			cx, cy := (x-x0)/4, (y-y0)/4
			t := 3
			cloud := p.hashAt(cx, cy, seed+3) % 10
			b := Bayer4(x, y)
			if cloud < 2 && b < 10 {
				t = 2
			} else if cloud == 9 && b < 5 {
				t = 4
			}
			// Damp / rising stain near the base.
			rel := float64(y-y0) / float64(maxInt(1, h))
			if rel > 0.74 {
				amt := (rel - 0.74) / 0.26
				if float64(b) < amt*7 {
					t = 2
				}
				if float64(b) < amt*2.5 && p.hashAt(x/2, y/2, seed+5)&3 == 0 {
					t = 1
				}
			}
			p.set(x, y, MatPlaster, t)
		}
	}
	// Hairline cracks: 2-3 jagged vertical/diagonal fractures.
	nCracks := 2 + seed%2
	for i := 0; i < nCracks; i++ {
		cx := x0 + 8 + p.hashAt(i, 11, seed+7)%maxInt(1, w-16)
		cy := y0 + 4 + p.hashAt(i, 17, seed+13)%maxInt(1, h/2)
		length := 8 + p.hashAt(i, 23, seed+19)%maxInt(6, h/2)
		x, y := cx, cy
		dx := 0
		for j := 0; j < length; j++ {
			if x >= x0 && x < x1 && y >= y0 && y < y1 {
				p.set(x, y, MatPlaster, 1)
				if j%3 == 0 && x+1 < x1 {
					p.set(x+1, y, MatPlaster, 2)
				}
			}
			y++
			if p.hashAt(i, j, seed+29)&3 == 0 {
				dx = p.hashAt(i, j, seed+31)%3 - 1
			}
			if p.hashAt(i, j, seed+37)&7 == 0 {
				// branch
				bx, by := x+1, y
				for k := 0; k < 3; k++ {
					if bx >= x0 && bx < x1 && by >= y0 && by < y1 {
						p.set(bx, by, MatPlaster, 1)
					}
					bx++
					by += k & 1
				}
			}
			x += dx
			if x < x0 || x >= x1 {
				x = clampInt(x, x0, x1-1)
			}
		}
	}
	// A fallen-render patch exposing brick blocks.
	if w > 44 && h > 26 {
		px := x0 + 6 + p.hashAt(1, 31, seed+43)%maxInt(1, w/3)
		py := y1 - 10 - p.hashAt(2, 37, seed+47)%maxInt(1, h/3)
		pw, ph := 12, 8
		if px+pw < x1-2 && py > y0+2 {
			for yy := py; yy < py+ph; yy++ {
				for xx := px; xx < px+pw; xx++ {
					// ragged edge
					edge := (xx == px || xx == px+pw-1 || yy == py || yy == py+ph-1) && p.hashAt(xx, yy, seed+53)&1 == 0
					if edge {
						continue
					}
					row := (yy - py) / 4
					off := 0
					if row&1 == 1 {
						off = 3
					}
					joint := (yy-py)%4 == 0 || ((xx-px+off)%6 == 0)
					if joint {
						p.set(xx, yy, MatPlaster, 1)
					} else {
						t := 2 + p.hashAt(xx/5, row, seed+59)%2
						if (yy-py)%4 == 1 {
							t++
						}
						p.set(xx, yy, MatBrick, clampInt(t, 1, 4))
					}
				}
			}
			// Chipped plaster lip around the patch.
			p.hLine(px+1, px+pw-2, py-1, MatPlaster, 4)
		}
	}
}

// shadeWallPass applies the global top-left lighting gradient to a wall band.
func (p *paintBuf) shadeWallPass(x0, y0, x1, y1 int, horiz, vert float64) {
	p.applyShade(x0, y0, x1, y1, horiz, vert)
}

// ---------------------------------------------------------------------------
// Timber framing
// ---------------------------------------------------------------------------

// paintBeamH paints a chamfered oak beam with ink edges, lit top bevel,
// shadowed underside, wood grain dashes and pegs.
func (p *paintBuf) paintBeamH(x0, x1, y, h int) {
	if x1 <= x0 || h < 3 {
		return
	}
	p.fillRect(x0, y, x1-x0, h, MatOak, 2)
	for x := x0; x < x1; x++ {
		p.ink(x, y)
		p.ink(x, y+h-1)
		if h > 3 {
			p.set(x, y+1, MatOak, 3)
			p.set(x, y+h-2, MatOak, 1)
		}
		if p.hash(x, y)&15 == 0 {
			p.set(x, y+maxInt(1, h/2), MatOak, 1)
		} else if p.hash(x, y+3)&19 == 0 {
			p.set(x, y+maxInt(1, h/2), MatOak, 3)
		}
	}
	p.ink(x0, y+h/2)
	p.ink(x1-1, y+h/2)
	for x := x0 + 7; x < x1-4; x += 17 {
		py := y + maxInt(1, h/2)
		p.set(x, py, MatIron, 2)
		p.set(x+1, py, MatOak, 0)
	}
}

// paintBeamV paints a vertical chamfered oak post.
func (p *paintBuf) paintBeamV(x, y0, y1, w int) {
	if y1 <= y0 || w < 3 {
		return
	}
	p.fillRect(x, y0, w, y1-y0, MatOak, 2)
	for y := y0; y < y1; y++ {
		p.ink(x, y)
		p.ink(x+w-1, y)
		p.set(x+1, y, MatOak, 3)
		p.set(x+w-2, y, MatOak, 1)
		if p.hash(x, y)&15 == 0 {
			p.set(x+maxInt(1, w/2), y, MatOak, 1)
		} else if p.hash(x+5, y)&19 == 0 {
			p.set(x+maxInt(1, w/2), y, MatOak, 3)
		}
	}
	p.ink(x+w/2, y0)
	p.ink(x+w/2, y1-1)
	for y := y0 + 8; y < y1-4; y += 19 {
		px := x + maxInt(1, w/2)
		p.set(px, y, MatIron, 2)
		p.set(px, y+1, MatOak, 0)
	}
}

// fillBeamPoly fills an arbitrary beam/brace polygon with oak tones, a
// single-pixel ink outline and bevel shading from the top-left light.
func (p *paintBuf) fillBeamPoly(pts [][2]float64) {
	p.fillBevelPoly(pts, MatOak, 2)
}

// fillBevelPoly fills an arbitrary polygon with a material ramp, bevel
// shading from the top-left light and a 1px ink outline.
func (p *paintBuf) fillBevelPoly(pts [][2]float64, mat MatID, baseTone int) {
	// local mask over polygon bbox
	minX, minY := math.MaxFloat64, math.MaxFloat64
	maxX, maxY := -math.MaxFloat64, -math.MaxFloat64
	for _, pt := range pts {
		minX, minY = math.Min(minX, pt[0]), math.Min(minY, pt[1])
		maxX, maxY = math.Max(maxX, pt[0]), math.Max(maxY, pt[1])
	}
	x0, y0 := int(math.Floor(minX))-1, int(math.Floor(minY))-1
	x1, y1 := int(math.Ceil(maxX))+1, int(math.Ceil(maxY))+1
	mw, mh := x1-x0+1, y1-y0+1
	if mw <= 0 || mh <= 0 || mw > 600 || mh > 600 {
		return
	}
	mask := make([]bool, mw*mh)
	// rasterize even-odd scanlines
	for y := y0; y <= y1; y++ {
		sy := float64(y) + 0.5
		var xs []float64
		for i := 0; i < len(pts); i++ {
			a, b := pts[i], pts[(i+1)%len(pts)]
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
			xa := int(math.Floor(xs[i] + 0.5))
			xb := int(math.Floor(xs[i+1] - 0.5))
			for x := xa; x <= xb; x++ {
				if x >= x0 && x <= x1 && y >= y0 && y <= y1 {
					mask[(y-y0)*mw+(x-x0)] = true
				}
			}
		}
	}
	at := func(x, y int) bool {
		if x < x0 || x > x1 || y < y0 || y > y1 {
			return false
		}
		return mask[(y-y0)*mw+(x-x0)]
	}
	// Fill + bevel.
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			if !at(x, y) {
				continue
			}
			t := baseTone
			if !at(x, y-1) || !at(x-1, y) {
				t = baseTone + 1
			}
			if !at(x, y+1) || !at(x+1, y) {
				t = baseTone - 1
			}
			if p.hash(x, y)&23 == 0 {
				t--
			} else if p.hash(x+3, y+1)&29 == 0 {
				t++
			}
			p.set(x, y, mat, clampInt(t, 0, 4))
		}
	}
	// Ink outline just outside the polygon.
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			if at(x, y) {
				continue
			}
			if at(x-1, y) || at(x+1, y) || at(x, y-1) || at(x, y+1) {
				if p.in(x, y) && p.opaque(x, y) {
					p.ink(x, y)
				}
			}
		}
	}
}

// kneeBrace paints a diagonal timber brace between two points.
func (p *paintBuf) kneeBrace(x0, y0, x1, y1 int, thick float64) {
	dx, dy := float64(x1-x0), float64(y1-y0)
	l := math.Hypot(dx, dy)
	if l < 1 {
		return
	}
	nx, ny := -dy/l*thick/2, dx/l*thick/2
	pts := [][2]float64{
		{float64(x0) + nx, float64(y0) + ny},
		{float64(x1) + nx, float64(y1) + ny},
		{float64(x1) - nx, float64(y1) - ny},
		{float64(x0) - nx, float64(y0) - ny},
	}
	p.fillBeamPoly(pts)
}

// paintQuoins draws alternating dressed corner stones on both vertical edges
// of a wall band, lit top/left with ink outer edges.
func (p *paintBuf) paintQuoins(x, y, w, h int) {
	const bh = 8
	row := 0
	for yy := y; yy < y+h; yy += bh {
		row++
		qh := minInt(bh-1, y+h-yy)
		if qh <= 0 {
			continue
		}
		for side := 0; side < 2; side++ {
			qw := 8
			if row&1 == 0 {
				qw = 11
			}
			if side == 1 {
				qw = minInt(qw, 11)
			}
			qx := x
			if side == 1 {
				qx = x + w - qw
			}
			tone := 3
			if row&1 == 0 {
				tone = 2
			}
			for ty := 0; ty < qh; ty++ {
				for tx := 0; tx < qw; tx++ {
					t := tone
					if ty == 0 || (side == 0 && tx == 0) {
						t++
					}
					if ty == qh-1 {
						t--
					}
					if tx == qw-1 && side == 0 {
						t--
					}
					if side == 1 && tx == 0 {
						t--
					}
					p.set(qx+tx, yy+ty, MatStoneTrim, clampInt(t, 0, 4))
				}
				p.ink(qx+(qw-1)*side, yy+ty)
			}
			p.ink(qx, yy+qh-1)
			for tx := 0; tx < qw; tx++ {
				if (side == 0 && tx == qw-1) || (side == 1 && tx == 0) {
					p.ink(qx+tx, yy)
				}
			}
		}
	}
}

// ---------------------------------------------------------------------------
// Windows
// ---------------------------------------------------------------------------

// stampGlassRect maps window stamps to their glass pane rectangle (local px).
var stampGlassRect = map[string][4]int{
	"win_timber": {2, 2, 10, 12},
	"win_arched": {2, 3, 8, 11},
	"win_triple": {2, 2, 16, 12},
	"win_gothic": {3, 3, 6, 13},
	"win_lancet": {2, 3, 6, 16},
	"win_attic":  {2, 2, 4, 6},
	"win_round":  {2, 2, 6, 6},
}

// windowOpts configures a stamped window placement.
type windowOpts struct {
	Stamp    string
	Shutters bool
	Planter  bool
	Record   bool // record a night-light anchor
}

// placeWindow stamps a window centred at cx with its top at topY, adding
// shutters, flower box, surround AO and a night-light metadata anchor.
func (p *paintBuf) placeWindow(cx, topY int, o windowOpts) {
	stampName := o.Stamp
	if stampName == "" {
		stampName = "win_timber"
	}
	sw, sh := stampSizeByName(stampName)
	if sw == 0 {
		return
	}
	x := cx - sw/2
	// AO on the wall around the frame (left/right 1px, below sill 2px).
	for yy := topY; yy < topY+sh; yy++ {
		p.darken(x-1, yy, 1)
		p.darken(x+sw, yy, 1)
	}
	for yy := topY + sh; yy < topY+sh+2; yy++ {
		for xx := x - 2; xx < x+sw+2; xx++ {
			p.darkenDither(xx, yy, 0.85)
		}
	}
	// Top lintel shadow.
	for xx := x; xx < x+sw; xx++ {
		p.darken(xx, topY-1, 1)
	}
	if o.Shutters {
		sy := topY + maxInt(0, (sh-15)/2)
		p.stamp("shutter_l", x-6, sy, false)
		p.stamp("shutter_r", x+sw+1, sy, true)
	}
	p.stamp(stampName, x, topY, false)
	if o.Planter {
		p.stamp("win_box", x+1, topY+sh-1, false)
	}
	if o.Record {
		if gr, ok := stampGlassRect[stampName]; ok {
			// Record the screen-space centre of the glass pane.
			p.recordWindow(x+gr[0]+gr[2]/2, topY+gr[1]+gr[3]/2, gr[2], gr[3])
		} else {
			p.recordWindow(cx, topY+sh/2, sw-4, sh-4)
		}
	}
}

// placeLancet stamps a gothic lancet window (with stone surround AO).
func (p *paintBuf) placeLancet(cx, topY int, record bool) {
	sw, sh := stampSizeByName("win_lancet")
	if sw == 0 {
		return
	}
	x := cx - sw/2
	for yy := topY; yy < topY+sh; yy++ {
		p.darken(x-1, yy, 1)
		p.darken(x+sw, yy, 1)
	}
	for yy := topY + sh; yy < topY+sh+2; yy++ {
		for xx := x - 2; xx < x+sw+2; xx++ {
			p.darkenDither(xx, yy, 0.85)
		}
	}
	p.stamp("win_lancet", x, topY, false)
	if record {
		if gr, ok := stampGlassRect["win_lancet"]; ok {
			p.recordWindow(x+gr[0]+gr[2]/2, topY+gr[1]+gr[3]/2, gr[2], gr[3])
		}
	}
}

// placeRoseWindow paints a detailed circular rose window with stone ring,
// leaded stained glass, radial tracery, outer petals and brass hub.
func (p *paintBuf) placeRoseWindow(cx, cy, r int, record bool) {
	// Outer shadow ring + AO on the wall.
	for y := cy - r - 4; y <= cy+r+4; y++ {
		for x := cx - r - 4; x <= cx+r+4; x++ {
			dx, dy := float64(x-cx), float64(y-cy)
			d := math.Hypot(dx, dy)
			if d > float64(r)+1 && d <= float64(r)+4 {
				p.darkenDither(x, y, 0.9)
			}
		}
	}
	p.disc(cx, cy, r+2, MatInk, 0)
	p.disc(cx, cy, r+1, MatStoneTrim, 2)
	// Bevel the stone ring: lit top-left, shadowed bottom-right.
	for y := cy - r - 1; y <= cy+r+1; y++ {
		for x := cx - r - 1; x <= cx+r+1; x++ {
			dx, dy := x-cx, y-cy
			d2 := dx*dx + dy*dy
			if d2 <= (r+1)*(r+1) && d2 > r*r {
				ang := math.Atan2(float64(dy), float64(dx))
				t := 2
				if dx-dy < -r/2 {
					t = 3
				} else if dx-dy > r/2 {
					t = 1
				}
				// voussoir joints
				if int((ang+math.Pi)*8/math.Pi)%2 == 0 && ((dx*dx+dy*dy)%7 == 0) {
					t = 1
				}
				p.set(x, y, MatStoneTrim, t)
			}
		}
	}
	// Glass field.
	for y := cy - r; y <= cy+r; y++ {
		for x := cx - r; x <= cx+r; x++ {
			dx, dy := x-cx, y-cy
			if dx*dx+dy*dy > r*r {
				continue
			}
			ang := math.Atan2(float64(dy), float64(dx))
			seg := int((ang + math.Pi) / (math.Pi / 4))
			// alternating stained glass cells + radial highlight from top-left
			t := 1 + ((seg + x + y) & 1)
			if dx+dy < -r/2 {
				t++
			}
			p.set(x, y, MatGlass, clampInt(t, 0, 4))
		}
	}
	// Radial tracery spokes (8 spokes).
	for i := 0; i < 8; i++ {
		ang := float64(i) * math.Pi / 4
		for d := 1; d < r; d++ {
			x := cx + int(math.Round(math.Cos(ang)*float64(d)))
			y := cy + int(math.Round(math.Sin(ang)*float64(d)))
			p.set(x, y, MatStone, 2)
			if d < r/2 {
				sx := cx + int(math.Round(math.Cos(ang+0.09)*float64(d)))
				sy := cy + int(math.Round(math.Sin(ang+0.09)*float64(d)))
				p.set(sx, sy, MatStone, 1)
			}
		}
	}
	// Outer ring + inner ring tracery.
	for i := 0; i < 96; i++ {
		ang := float64(i) * 2 * math.Pi / 96
		xo := cx + int(math.Round(math.Cos(ang)*float64(r-2)))
		yo := cy + int(math.Round(math.Sin(ang)*float64(r-2)))
		p.set(xo, yo, MatStone, 2)
		xi := cx + int(math.Round(math.Cos(ang)*float64(r/2)))
		yi := cy + int(math.Round(math.Sin(ang)*float64(r/2)))
		p.set(xi, yi, MatStone, 2)
	}
	// Outer petal highlights.
	for i := 0; i < 8; i++ {
		ang := float64(i)*math.Pi/4 + math.Pi/8
		x := cx + int(math.Round(math.Cos(ang)*float64(r-4)))
		y := cy + int(math.Round(math.Sin(ang)*float64(r-4)))
		p.set(x, y, MatGlass, 4)
		p.set(x-1, y+1, MatGlass, 3)
	}
	// Brass hub.
	p.disc(cx, cy, 3, MatInk, 0)
	p.disc(cx, cy, 2, MatBrass, 3)
	p.set(cx-1, cy-1, MatBrass, 4)
	p.set(cx+1, cy+1, MatBrass, 1)
	if record {
		// Night glow pane sits inside the rose's inner tracery ring so the
		// stone rim and outer petals stay readable when lit.
		pane := r + 2
		if pane < 6 {
			pane = 6
		}
		p.recordWindow(cx, cy, pane, pane)
	}
}

// ---------------------------------------------------------------------------
// Doorway
// ---------------------------------------------------------------------------

type doorStyleKind int

const (
	doorStone doorStyleKind = iota
	doorTimber
	doorBrick
)

// paintDoorway paints an arched doorway opening + surround + steps and
// records the door anchor. The opening is sized for the 40x52 HD door FX:
// callers pass topY/botY/ow matching that overlay footprint.
func (p *paintBuf) paintDoorway(sp archSpec, kind doorStyleKind, steps int) {
	// Surround ring 5px thick.
	outer := sp.grown(5)
	inRing := func(x, y int) bool { return outer.inside(x, y) && !sp.inside(x, y) }
	for y := outer.topY; y <= outer.botY; y++ {
		for x := outer.cx - outer.ow; x <= outer.cx+outer.ow; x++ {
			if !inRing(x, y) {
				continue
			}
			switch kind {
			case doorTimber:
				// Heavy oak jambs, lit left, shaded right, peg details.
				t := 2
				if x < sp.cx-sp.ow || y < sp.topY+2 {
					t = 3
				}
				if x > sp.cx+sp.ow || y > sp.botY-2 {
					t = 1
				}
				if (x+y)%7 == 0 {
					t = 1
				}
				if p.hash(x, y)&31 == 0 {
					t = 4
				}
				p.set(x, y, MatOak, clampInt(t, 0, 4))
			case doorBrick:
				// Brick surround with stone keystone & imposts.
				t := 2
				if (y-outer.topY)%5 == 0 || (x-outer.cx+outer.ow+40)%10 == 0 {
					t = 0
				}
				if y < sp.topY && math.Abs(float64(x-sp.cx)) < 5 {
					p.set(x, y, MatStoneTrim, 3)
					continue
				}
				p.set(x, y, MatBrick, clampInt(t+p.hash(x, y)&1, 0, 4))
			default:
				// Dressed stone voussoirs, radiating blocks.
				t := 2
				if y < sp.topY {
					ang := math.Atan2(float64(sp.topY-y), float64(x-sp.cx))
					if int((ang+3.2)*3.4)%2 == 0 {
						t = 3
					} else {
						t = 2
					}
					if x < sp.cx {
						t++
					}
				} else if x < sp.cx {
					t = 3
				} else {
					t = 1
				}
				if p.hash(x, y)&23 == 0 {
					t--
				}
				p.set(x, y, MatStoneTrim, clampInt(t, 0, 4))
			}
		}
	}
	// Ink outlines on both outer and inner rims of the surround.
	for y := outer.topY - 1; y <= outer.botY+1; y++ {
		for x := outer.cx - outer.ow - 1; x <= outer.cx+outer.ow+1; x++ {
			if inRing(x, y) && (!inRing(x-1, y) || !inRing(x+1, y) || !inRing(x, y-1) || !inRing(x, y+1)) {
				if !sp.inside(x, y) {
					// outer rim only; inner rim is drawn below
					if !outer.inside(x, y) {
						p.ink(x, y)
					}
				}
			}
		}
	}
	// Inner rim ink + reveal bevel.
	for y := sp.topY; y <= sp.botY; y++ {
		for x := sp.cx - sp.ow; x <= sp.cx+sp.ow; x++ {
			if sp.inside(x, y) {
				continue
			}
			// immediately outside opening but inside surround
			if sp.inside(x-1, y) || sp.inside(x+1, y) || sp.inside(x, y-1) || sp.inside(x, y+1) {
				p.ink(x, y)
			}
		}
	}
	// Recessed dark interior with reveal lighting.
	for y := sp.topY; y <= sp.botY; y++ {
		for x := sp.cx - sp.ow; x <= sp.cx+sp.ow; x++ {
			if !sp.inside(x, y) {
				continue
			}
			t := 0
			if y > sp.botY-6 {
				t = 1
			}
			if y < sp.topY+4 {
				t = 1
			}
			// subtle inner jamb highlight on left edge
			if x <= sp.cx-sp.ow+1 && y > sp.topY+3 {
				p.set(x, y, MatOak, 1)
				continue
			}
			if x >= sp.cx+sp.ow-1 {
				p.set(x, y, MatOak, 0)
				continue
			}
			p.set(x, y, MatOak, t)
		}
	}
	// AO outside the surround on the wall (1-2px dither).
	for y := outer.topY - 2; y <= outer.botY+2; y++ {
		for x := outer.cx - outer.ow - 2; x <= outer.cx+outer.ow+2; x++ {
			if outer.inside(x, y) {
				continue
			}
			near := math.Abs(float64(x-sp.cx)) <= float64(outer.ow+1) && y >= outer.topY-1 && y <= outer.botY+1
			if near {
				p.darkenDither(x, y, 0.8)
			}
		}
	}
	// Stone doorstep / stoop with lit tread and shadowed riser.
	paintStoop := func(y0, w, h int, stepsCount int) {
		for s := 0; s < stepsCount; s++ {
			sw := w + s*8
			sx := sp.cx - sw/2
			sy := y0 + s*h
			// tread
			p.fillRect(sx, sy, sw, 2, MatStoneTrim, 3)
			for x := sx; x < sx+sw; x++ {
				p.ink(x, sy-1)
				if x == sx || x == sx+sw-1 {
					p.ink(x, sy)
					p.ink(x, sy+1)
				}
			}
			p.hLine(sx+1, sx+sw-2, sy, MatStoneTrim, 4)
			// riser
			p.fillRect(sx, sy+2, sw, h-2, MatStoneTrim, 1)
			p.hLine(sx+1, sx+sw-2, sy+2, MatStoneTrim, 2)
			p.ink(sx, sy+h-1)
			p.ink(sx+sw-1, sy+h-1)
			for x := sx + 1; x < sx+sw-1; x++ {
				if p.hashAt(x/4, s, 7)&3 == 0 {
					p.set(x, sy+3, MatStoneTrim, 2)
				}
			}
		}
	}
	if steps > 0 {
		paintStoop(sp.botY+1, sp.ow*2+10, 3, steps)
	}
	p.doorCX = sp.cx
	p.doorCY = (sp.topY + sp.botY) / 2
}

// ---------------------------------------------------------------------------
// Chimney
// ---------------------------------------------------------------------------

// paintChimneyStack draws a masonry chimney stack with stone cap, clay pots,
// soot weathering and records the smoke emitter at the first pot.
func (p *paintBuf) paintChimneyStack(x, yTop, yBot, w int, mat MatID, pots int, recordSmoke bool) {
	// Stack body.
	p.fillWall(x, yTop, x+w, yBot, mat, x*7+yTop)
	// Cylindrical shading: left lit, right shaded.
	for y := yTop; y < yBot; y++ {
		p.lighten(x, y, 1)
		p.darken(x+w-1, y, 2)
		p.darken(x+w-2, y, 1)
		// Soot streaks from the crown.
		if y < yTop+10 {
			for xx := x; xx < x+w; xx++ {
				if p.hashAt(xx, y, 19)%3 == 0 {
					p.darken(xx, y, 1)
				}
			}
		}
	}
	// Ink edges.
	for y := yTop; y < yBot; y++ {
		p.ink(x, y)
		p.ink(x+w-1, y)
	}
	// Stone cap slab, 2px overhang each side.
	capY := yTop - 4
	p.fillRect(x-2, capY, w+4, 4, MatStoneTrim, 2)
	p.hLine(x-2, x+w+1, capY, MatStoneTrim, 4)
	p.hLine(x-2, x+w+1, capY+1, MatStoneTrim, 3)
	p.hLine(x-2, x+w+1, capY+2, MatStoneTrim, 1)
	p.hLine(x-2, x+w+1, capY+3, MatInk, 0)
	p.vLine(x-2, capY, capY+3, MatInk, 0)
	p.vLine(x+w+1, capY, capY+3, MatInk, 0)
	for xx := x + 2; xx < x+w; xx += 5 {
		p.px(xx, capY+2, MatStoneTrim, 0)
	}
	// Clay chimney pots.
	if pots < 1 {
		pots = 1
	}
	if pots > 3 {
		pots = 3
	}
	potW := 4
	spacing := w / maxInt(1, pots)
	for i := 0; i < pots; i++ {
		px := x + (spacing*i) + (spacing-potW)/2
		ph := 7 + (i&1)*2
		py := capY - ph
		p.fillRect(px, py+1, potW, ph-1, MatClay, 2)
		p.vLine(px, py+1, py+ph-1, MatClay, 1)
		p.vLine(px+potW-1, py+1, py+ph-1, MatClay, 1)
		p.set(px+1, py+1, MatClay, 3)
		p.set(px+1, py+2, MatClay, 4)
		// rim + dark opening
		p.hLine(px-1, px+potW, py, MatClay, 3)
		p.hLine(px-1, px+potW, py+1, MatClay, 1)
		p.px(px, py, MatInk, 0)
		p.px(px+potW-1, py, MatInk, 0)
		p.px(px+1, py, MatClay, 0)
		p.px(px+2, py, MatClay, 0)
		if recordSmoke && i == 0 {
			p.recordSmoke(px+potW/2, py-2)
		}
	}
}

// ---------------------------------------------------------------------------
// Discrete pixel helpers
// ---------------------------------------------------------------------------

// px paints one pixel at (x,y) (package-level helper name clash guard).
func (p *paintBuf) px(x, y int, m MatID, tone int) {
	p.set(x, y, m, tone)
}

func floorDiv(a, b int) int {
	q := a / b
	if (a%b != 0) && ((a < 0) != (b < 0)) {
		q--
	}
	return q
}
