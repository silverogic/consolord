package gfx

import (
	"image"
	"image/color"
	"math"
)

// ---------------------------------------------------------------------------
// Logical 2x-grid pixel art canvas shared by hair and beard generators.
// Coordinates are logical cells relative to the head center (ox, oy) on the
// canonical 64x80 logical grid (128x160 px, 1 logical cell = 2x2 px).
//
// Reference cranium (balanced idle, logical cells relative to head center):
//   front: crown top oy=-12, widest ox=+-12 at oy -5..+1, ears +-13 at oy 4..7,
//          chin bottom oy=+12, eyes oy=+2..+6 at ox=+-4..+-6.
//   side : same oval, face opening on +X; profile eye at ox=+4..+6, oy=+2..+6;
//          profile mouth line at ox=+5..+6, oy=+9.
//   back : same oval, nape reaches oy=+9..+10.
// ---------------------------------------------------------------------------

const (
	tInk    uint8 = 0
	tShadow uint8 = 1
	tMid    uint8 = 2
	tHi     uint8 = 3
)

type logicalArt struct {
	cells map[[2]int]uint8
}

func newLogicalArt() *logicalArt {
	return &logicalArt{cells: make(map[[2]int]uint8, 512)}
}

func (a *logicalArt) put(ox, oy int, tone uint8) {
	if tone > 3 {
		tone = 3
	}
	a.cells[[2]int{ox, oy}] = tone
}

func (a *logicalArt) putIfEmpty(ox, oy int, tone uint8) {
	if _, ok := a.cells[[2]int{ox, oy}]; !ok {
		a.put(ox, oy, tone)
	}
}

func (a *logicalArt) erase(ox, oy int) {
	delete(a.cells, [2]int{ox, oy})
}

func (a *logicalArt) has(ox, oy int) bool {
	_, ok := a.cells[[2]int{ox, oy}]
	return ok
}

func (a *logicalArt) tone(ox, oy int) uint8 {
	return a.cells[[2]int{ox, oy}]
}

func (a *logicalArt) clip(remove func(ox, oy int) bool) {
	for k := range a.cells {
		if remove(k[0], k[1]) {
			delete(a.cells, k)
		}
	}
}

// draw plots fill tones and replaces the outer silhouette rim with ink.
func (a *logicalArt) draw(out *image.NRGBA, cx, cy int, ramp [4]color.NRGBA) {
	lw, lh := out.Rect.Dx()/2, out.Rect.Dy()/2
	for k, t := range a.cells {
		lx, ly := cx+k[0], cy+k[1]
		if lx < 0 || ly < 0 || lx >= lw || ly >= lh {
			continue
		}
		setLogical2(out, lx, ly, ramp[t])
	}
	outlineMaskLogical(out, ramp[0])
}

// drawFlat plots fill tones without overwriting silhouette edge cells with ink.
// Used for hat-clipped hair: the fringe is only 1-2 cells thick, so ink-edge
// outlining would turn the entire hairline into a dark band above the eyes.
func (a *logicalArt) drawFlat(out *image.NRGBA, cx, cy int, ramp [4]color.NRGBA) {
	lw, lh := out.Rect.Dx()/2, out.Rect.Dy()/2
	for k, t := range a.cells {
		lx, ly := cx+k[0], cy+k[1]
		if lx < 0 || ly < 0 || lx >= lw || ly >= lh {
			continue
		}
		setLogical2(out, lx, ly, ramp[t])
	}
}

// drawOuterOutline plots all fill tones and adds a 1-cell ink outline around the outside
// of the silhouette (instead of overwriting fill edge cells). This keeps thin features such
// as mustaches and sideburn strips fully coloured and shaded. Target cells matching block
// are never outlined, protecting the eyes/nose and mouth aperture.
func (a *logicalArt) drawOuterOutline(out *image.NRGBA, cx, cy int, ramp [4]color.NRGBA, block func(ox, oy int) bool) {
	lw, lh := out.Rect.Dx()/2, out.Rect.Dy()/2
	plot := func(ox, oy int, c color.NRGBA) {
		lx, ly := cx+ox, cy+oy
		if lx < 0 || ly < 0 || lx >= lw || ly >= lh {
			return
		}
		setLogical2(out, lx, ly, c)
	}
	for k, t := range a.cells {
		plot(k[0], k[1], ramp[t])
	}
	ink := make(map[[2]int]bool)
	for k := range a.cells {
		for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			n := [2]int{k[0] + d[0], k[1] + d[1]}
			if _, filled := a.cells[n]; filled {
				continue
			}
			if block != nil && block(n[0], n[1]) {
				continue
			}
			ink[n] = true
		}
	}
	for k := range ink {
		plot(k[0], k[1], ramp[0])
	}
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func maxFloat(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}

// ---------------------------------------------------------------------------
// Shading helpers
// ---------------------------------------------------------------------------

// hairShade returns the directional top-left lit tone for a hair cell.
func hairShade(ox, oy int) uint8 {
	u := (float64(ox) + 0.5) / 13.5
	v := (float64(oy) + 2.5) / 14.5
	lit := -0.52*u - 0.62*v
	switch {
	case lit > 0.26:
		return tHi
	case lit < -0.28:
		return tShadow
	default:
		return tMid
	}
}

// beardShade returns directional shading for facial hair (lit from upper-left).
func beardShade(ox, oy int) uint8 {
	u := (float64(ox) + 0.5) / 10.5
	v := (float64(oy) - 4.0) / 20.0
	lit := -0.46*u - 0.55*v
	switch {
	case lit > 0.24:
		return tHi
	case lit < -0.18:
		return tShadow
	default:
		return tMid
	}
}

// fillFull paints a full row across [-hw..hw] in front/back view.
func fillFull(a *logicalArt, oy, hw int) {
	for ox := -hw; ox <= hw; ox++ {
		a.put(ox, oy, hairShade(ox, oy))
	}
}

// fillSpan paints a row span [x0..x1] (inclusive).
func fillSpan(a *logicalArt, oy, x0, x1 int) {
	for ox := x0; ox <= x1; ox++ {
		a.put(ox, oy, hairShade(ox, oy))
	}
}

// fillSides paints symmetric side spans +-[lo..hi].
func fillSides(a *logicalArt, oy, lo, hi int) {
	for ox := lo; ox <= hi; ox++ {
		a.put(ox, oy, hairShade(ox, oy))
		a.put(-ox, oy, hairShade(-ox, oy))
	}
}

// addSpike paints a tapered triangular lock from a wide base (xb,yb) to a
// narrow tip (xt,yt), then applies a single clean lit/shadow split along it.
func addSpike(a *logicalArt, xb, yb, xt, yt int, hw float64) {
	steps := yb - yt
	if steps < 1 {
		steps = 1
	}
	for i := 0; i <= steps; i++ {
		f := float64(i) / float64(steps) // 0 = tip, 1 = base
		yc := float64(yt) + f*float64(yb-yt)
		xc := float64(xt) + f*float64(xb-xt)
		w := hw * (0.22 + 0.78*f)
		oy := int(math.Round(yc))
		for ox := int(math.Floor(xc - w)); ox <= int(math.Ceil(xc+w)); ox++ {
			if math.Abs(float64(ox)-xc) <= w+0.2 {
				a.put(ox, oy, hairShade(ox, oy))
			}
		}
	}
}

// addDownLock paints a hanging lock from a wide top (xc,yTop) tapering to a
// narrow tip at yTip.
func addDownLock(a *logicalArt, xc, yTop, yTip int, hwTop float64) {
	steps := yTip - yTop
	if steps < 1 {
		steps = 1
	}
	for i := 0; i <= steps; i++ {
		f := float64(i) / float64(steps)
		yc := float64(yTop) + f*float64(yTip-yTop)
		xci := float64(xc) + math.Sin(f*math.Pi*1.4+float64(xc)*0.5)*0.7
		w := hwTop * (1.0 - 0.72*f)
		oy := int(math.Round(yc))
		for ox := int(math.Floor(xci - w)); ox <= int(math.Ceil(xci+w)); ox++ {
			if math.Abs(float64(ox)-xci) <= w+0.25 {
				a.put(ox, oy, hairShade(ox, oy))
			}
		}
	}
}

// paintCurl paints a round curl lobe (silhouette only; shading is applied globally).
func paintCurl(a *logicalArt, cx0, cy0 int, r float64) {
	ri := int(math.Ceil(r))
	r2 := r * r
	for dy := -ri; dy <= ri; dy++ {
		for dx := -ri; dx <= ri; dx++ {
			if float64(dx*dx+dy*dy) > r2+0.3 {
				continue
			}
			ox, oy := cx0+dx, cy0+dy
			a.put(ox, oy, hairShade(ox, oy))
		}
	}
}

// curlAccent adds a coherent highlight arc (upper-left) and/or shadow crescent
// (lower-right) to a curl lobe without painting single-pixel speckle.
func curlAccent(a *logicalArt, cx0, cy0 int, doHi, doShadow bool) {
	if doHi {
		curveTone(a, tHi,
			[2]int{cx0 - 2, cy0},
			[2]int{cx0 - 2, cy0 - 1},
			[2]int{cx0 - 1, cy0 - 2},
		)
		if a.has(cx0-1, cy0-1) {
			a.put(cx0-1, cy0-1, tHi)
		}
	}
	if doShadow {
		curveTone(a, tShadow,
			[2]int{cx0 + 2, cy0},
			[2]int{cx0 + 2, cy0 + 1},
			[2]int{cx0 + 1, cy0 + 2},
		)
		if a.has(cx0+1, cy0+1) {
			a.put(cx0+1, cy0+1, tShadow)
		}
	}
}

// curveTone overwrites existing cells along a polyline with tone.
func curveTone(a *logicalArt, tone uint8, pts ...[2]int) {
	for i := 0; i+1 < len(pts); i++ {
		x0, y0 := pts[i][0], pts[i][1]
		x1, y1 := pts[i+1][0], pts[i+1][1]
		steps := absInt(x1-x0) + absInt(y1-y0)
		if steps == 0 {
			if a.has(x0, y0) {
				a.put(x0, y0, tone)
			}
			continue
		}
		for s := 0; s <= steps; s++ {
			f := float64(s) / float64(steps)
			ox := int(math.Round(float64(x0) + f*float64(x1-x0)))
			oy := int(math.Round(float64(y0) + f*float64(y1-y0)))
			if a.has(ox, oy) {
				a.put(ox, oy, tone)
			}
		}
	}
}

// bandTone is curveTone shifted by (dx,dy), used for chunky 2-cell highlight or
// shadow bands.
func bandTone(a *logicalArt, tone uint8, dx, dy int, pts ...[2]int) {
	shifted := make([][2]int, len(pts))
	for i, p := range pts {
		shifted[i] = [2]int{p[0] + dx, p[1] + dy}
	}
	curveTone(a, tone, shifted...)
}

// curveToneMid overwrites only mid-tone cells along a polyline with tone (used
// to carve grooves without destroying already-lit highlights).
func curveToneMid(a *logicalArt, tone uint8, pts ...[2]int) {
	for i := 0; i+1 < len(pts); i++ {
		x0, y0 := pts[i][0], pts[i][1]
		x1, y1 := pts[i+1][0], pts[i+1][1]
		steps := absInt(x1-x0) + absInt(y1-y0)
		if steps == 0 {
			if a.has(x0, y0) && a.tone(x0, y0) == tMid {
				a.put(x0, y0, tone)
			}
			continue
		}
		for s := 0; s <= steps; s++ {
			f := float64(s) / float64(steps)
			ox := int(math.Round(float64(x0) + f*float64(x1-x0)))
			oy := int(math.Round(float64(y0) + f*float64(y1-y0)))
			if a.has(ox, oy) && a.tone(ox, oy) == tMid {
				a.put(ox, oy, tone)
			}
		}
	}
}

// waveStreak overlays a 1-cell wavy tone line inside existing filled cells.
func paintWaveStreak(a *logicalArt, x0, y0, x1, y1 int, amp, freq, phase float64, tone uint8) {
	steps := absInt(y1 - y0)
	if steps == 0 {
		steps = 1
	}
	for i := 0; i <= steps; i++ {
		f := float64(i) / float64(steps)
		yc := float64(y0) + f*float64(y1-y0)
		xc := float64(x0) + f*float64(x1-x0) + math.Sin((yc-float64(y0))*freq+phase)*amp
		ox := int(math.Round(xc))
		oy := int(math.Round(yc))
		if a.has(ox, oy) {
			a.put(ox, oy, tone)
		}
	}
}

// ---------------------------------------------------------------------------
// Shared hair building blocks
// ---------------------------------------------------------------------------

// frontDome paints the shared skull-hugging crown rows. rows maps oy -> half width.
func paintRows(a *logicalArt, rows [][2]int) {
	for _, r := range rows {
		fillFull(a, r[0], r[1])
	}
}

// paintLRRows paints asymmetric rows given as {oy, left, right}.
func paintLRRows(a *logicalArt, rows [][3]int) {
	for _, r := range rows {
		fillSpan(a, r[0], r[1], r[2])
	}
}

// frontSideburns paints short temple/sideburn strips hugging the front head edge.
func frontSideburns(a *logicalArt, top, bottom int, inner, outer int) {
	for oy := top; oy <= bottom; oy++ {
		hi := outer
		if oy == bottom {
			hi = inner
		} else if oy == bottom-1 && outer-inner > 0 {
			hi = outer - 1
		}
		for _, s := range []int{-1, 1} {
			for ox := inner; ox <= hi; ox++ {
				a.put(s*ox, oy, hairShade(s*ox, oy))
			}
		}
	}
}

// ---------------------------------------------------------------------------
// Hair style builders
// ---------------------------------------------------------------------------

// buildHairShortSpiky: short, energetic upward spikes with choppy fringe and
// short nape tufts. Silhouette leans slightly upward/back for motion.
func buildHairShortSpiky(a *logicalArt, facing FacingDir) {
	switch facing {
	case DirUp:
		paintRows(a, [][2]int{
			{-13, 5}, {-12, 8}, {-11, 10}, {-10, 11}, {-9, 12},
			{-8, 12}, {-7, 12}, {-6, 12}, {-5, 12}, {-4, 12}, {-3, 12},
			{-2, 12}, {-1, 12}, {0, 12}, {1, 11}, {2, 11}, {3, 10},
			{4, 10}, {5, 9}, {6, 8}, {7, 7}, {8, 5},
		})
		spikes := [][5]float64{
			{-9, -9, -12, -13, 1.5}, {-5, -11, -7, -16, 1.7},
			{0, -12, 0, -17, 1.9}, {4, -11, 6, -16, 1.8},
			{8, -9, 11, -13, 1.5},
		}
		for _, s := range spikes {
			addSpike(a, int(s[0]), int(s[1]), int(s[2]), int(s[3]), s[4])
		}
		// Chunky nape tufts (attached to the tapered back mass)
		addDownLock(a, -5, 6, 11, 1.5)
		addDownLock(a, 0, 7, 11, 1.5)
		addDownLock(a, 5, 6, 10, 1.4)
		// Clean strand grooves on the back
		curveTone(a, tShadow, [2]int{-7, -10}, [2]int{-8, -4}, [2]int{-8, 3}, [2]int{-6, 7})
		curveTone(a, tShadow, [2]int{-1, -12}, [2]int{-1, -5}, [2]int{-1, 2}, [2]int{-1, 7})
		curveTone(a, tShadow, [2]int{5, -10}, [2]int{6, -4}, [2]int{5, 2}, [2]int{5, 6})
		// Crown sheen (upper-left)
		bandTone(a, tHi, 0, 1, [2]int{-8, -7}, [2]int{-6, -10}, [2]int{-3, -11}, [2]int{-1, -12})
		bandTone(a, tHi, 1, 0, [2]int{-8, -7}, [2]int{-6, -10}, [2]int{-3, -11})
		curveTone(a, tHi, [2]int{1, -13}, [2]int{2, -12})

	case DirRight, DirLeft:
		paintLRRows(a, [][3]int{
			{-13, -5, 2}, {-12, -8, 4}, {-11, -10, 6}, {-10, -11, 8},
			{-9, -12, 9}, {-8, -13, 9}, {-7, -13, 9}, {-6, -13, 8},
			{-5, -13, 7}, {-4, -13, 7}, {-3, -13, 8}, {-2, -12, 8},
			{-1, -12, 7}, {0, -12, 5}, {1, -11, 3}, {2, -11, 1},
			{3, -11, 1}, {4, -11, 1}, {5, -11, 0}, {6, -10, -1},
			{7, -10, -2}, {8, -9, -3}, {9, -8, -5},
		})
		spikes := [][5]float64{
			{-8, -9, -12, -13, 1.5}, {-4, -11, -7, -16, 1.7},
			{0, -12, -1, -16, 1.8}, {4, -11, 5, -15, 1.8},
			{7, -9, 10, -13, 1.5},
		}
		for _, s := range spikes {
			addSpike(a, int(s[0]), int(s[1]), int(s[2]), int(s[3]), s[4])
		}
		// Nape tufts at the back of the neck
		addDownLock(a, -8, 7, 11, 1.4)
		addDownLock(a, -4, 7, 10, 1.3)
		// Sideburn in front of ear
		for oy := 2; oy <= 4; oy++ {
			a.put(0, oy, hairShade(0, oy))
			a.put(1, oy, hairShade(1, oy))
		}
		// Fringe sweep: groove + highlight
		curveTone(a, tShadow, [2]int{5, -8}, [2]int{2, -5}, [2]int{-2, -2})
		curveTone(a, tShadow, [2]int{-1, -10}, [2]int{-4, -5}, [2]int{-4, 2}, [2]int{-3, 7})
		curveTone(a, tShadow, [2]int{-8, -9}, [2]int{-9, -3}, [2]int{-8, 4})
		bandTone(a, tHi, 0, 1, [2]int{5, -8}, [2]int{0, -10}, [2]int{-5, -11})
		bandTone(a, tHi, 1, 0, [2]int{3, -12}, [2]int{0, -11}, [2]int{-4, -10})
		curveTone(a, tHi, [2]int{4, -4}, [2]int{6, -5}, [2]int{7, -7})

	default: // DirDown
		paintRows(a, [][2]int{
			{-13, 5}, {-12, 8}, {-11, 10}, {-10, 11}, {-9, 12},
			{-8, 12}, {-7, 12}, {-6, 12}, {-5, 12}, {-4, 12},
			{-3, 12}, {-2, 12},
		})
		spikes := [][5]float64{
			{-9, -10, -11, -14, 1.5}, {-5, -11, -6, -16, 1.7},
			{0, -12, 0, -17, 1.9}, {4, -11, 5, -15, 1.8},
			{8, -9, 11, -13, 1.5},
		}
		for _, s := range spikes {
			addSpike(a, int(s[0]), int(s[1]), int(s[2]), int(s[3]), s[4])
		}
		// Choppy fringe locks under the cap
		fringe := [][4]int{
			{-10, -8, -1, -1}, {-6, -4, -1, 0}, {-1, 1, -1, 0},
			{4, 6, -1, 0}, {8, 10, -1, -1},
		}
		for _, l := range fringe {
			for ox := l[0]; ox <= l[1]; ox++ {
				for oy := l[2]; oy <= l[3]; oy++ {
					a.put(ox, oy, hairShade(ox, oy))
				}
			}
		}
		frontSideburns(a, -1, 4, 11, 12)
		// Crown ridgelines / grooves (clean continuous curves)
		curveTone(a, tShadow, [2]int{-8, -9}, [2]int{-9, -6}, [2]int{-8, -3})
		curveTone(a, tShadow, [2]int{-3, -11}, [2]int{-2, -7}, [2]int{-3, -3})
		curveTone(a, tShadow, [2]int{3, -11}, [2]int{4, -7}, [2]int{5, -3})
		curveTone(a, tShadow, [2]int{8, -9}, [2]int{9, -6}, [2]int{9, -3})
		// Shadow roll above the choppy fringe for depth
		curveTone(a, tShadow, [2]int{-10, -3}, [2]int{-4, -4}, [2]int{4, -4}, [2]int{10, -3})
		// Highlight ridges on the lit (left) side
		bandTone(a, tHi, 0, 1, [2]int{-7, -6}, [2]int{-5, -9}, [2]int{-3, -12})
		bandTone(a, tHi, 1, 0, [2]int{-9, -6}, [2]int{-7, -9}, [2]int{-4, -11})
		curveTone(a, tHi, [2]int{0, -14}, [2]int{0, -12})
	}
}

// buildHairShort: neat, rounded cropped cut with a soft side-swept fringe and
// subtle part. Distinct from the spiky cut by its smooth outline.
func buildHairShort(a *logicalArt, facing FacingDir) {
	switch facing {
	case DirUp:
		paintRows(a, [][2]int{
			{-13, 5}, {-12, 8}, {-11, 10}, {-10, 11}, {-9, 12},
			{-8, 12}, {-7, 12}, {-6, 12}, {-5, 12}, {-4, 12}, {-3, 12},
			{-2, 12}, {-1, 12}, {0, 12}, {1, 11}, {2, 11}, {3, 10},
			{4, 10}, {5, 9}, {6, 8}, {7, 6}, {8, 4}, {9, 2},
		})
		// Soft crown whorl + comb grooves
		curveTone(a, tShadow, [2]int{-6, -10}, [2]int{-6, -4}, [2]int{-7, 2}, [2]int{-5, 7})
		curveTone(a, tShadow, [2]int{0, -12}, [2]int{0, -5}, [2]int{0, 2}, [2]int{0, 8})
		curveTone(a, tShadow, [2]int{6, -10}, [2]int{6, -4}, [2]int{5, 2}, [2]int{4, 6})
		bandTone(a, tHi, 0, 1, [2]int{-8, -7}, [2]int{-6, -10}, [2]int{-3, -11}, [2]int{-1, -12})
		bandTone(a, tHi, 1, 0, [2]int{-8, -7}, [2]int{-6, -10}, [2]int{-3, -11})
		curveTone(a, tHi, [2]int{2, -12}, [2]int{3, -11})

	case DirRight, DirLeft:
		paintLRRows(a, [][3]int{
			{-13, -5, 2}, {-12, -8, 4}, {-11, -10, 6}, {-10, -11, 7},
			{-9, -12, 8}, {-8, -13, 8}, {-7, -13, 8}, {-6, -13, 7},
			{-5, -13, 6}, {-4, -13, 7}, {-3, -12, 6}, {-2, -12, 6},
			{-1, -12, 4}, {0, -11, 2}, {1, -11, 2}, {2, -10, 1},
			{3, -10, 1}, {4, -10, 1}, {5, -10, 0}, {6, -9, -1},
			{7, -9, -2}, {8, -8, -4}, {9, -6, -5},
		})
		// Combed arcs sweeping back from the fringe
		curveTone(a, tShadow, [2]int{6, -4}, [2]int{0, -7}, [2]int{-9, -6})
		curveTone(a, tShadow, [2]int{5, -1}, [2]int{-2, -4}, [2]int{-10, -2})
		bandTone(a, tHi, 0, -1, [2]int{6, -4}, [2]int{0, -7}, [2]int{-9, -6})
		bandTone(a, tHi, 1, 0, [2]int{3, -10}, [2]int{-1, -11}, [2]int{-4, -10})
		curveTone(a, tHi, [2]int{5, 0}, [2]int{2, -2}, [2]int{-2, -3})

	default: // DirDown
		paintRows(a, [][2]int{
			{-13, 5}, {-12, 8}, {-11, 10}, {-10, 11}, {-9, 12},
			{-8, 12}, {-7, 12}, {-6, 12}, {-5, 12}, {-4, 12},
			{-3, 12}, {-2, 10},
		})
		// Side-swept fringe to the right of the part
		fillSpan(a, -1, -9, -6)
		fillSpan(a, -1, -4, 10)
		fillSpan(a, 0, 0, 2)
		fillSpan(a, 0, 5, 7)
		fillSpan(a, 0, 9, 10)
		frontSideburns(a, -1, 4, 11, 12)
		// Part groove on viewer-left
		curveTone(a, tShadow, [2]int{-3, -11}, [2]int{-4, -7}, [2]int{-5, -2})
		curveTone(a, tHi, [2]int{-2, -10}, [2]int{-3, -6}, [2]int{-3, -2})
		// Sweeping fringe sheen arcs
		bandTone(a, tHi, 0, 1, [2]int{-2, -9}, [2]int{2, -7}, [2]int{7, -4})
		bandTone(a, tHi, 1, 0, [2]int{-1, -10}, [2]int{3, -8}, [2]int{8, -5})
		curveTone(a, tHi, [2]int{-1, -6}, [2]int{3, -4}, [2]int{8, -2})
		curveTone(a, tShadow, [2]int{0, -5}, [2]int{4, -3}, [2]int{9, -1})
		curveTone(a, tShadow, [2]int{-1, -7}, [2]int{4, -5}, [2]int{9, -3})
		curveTone(a, tShadow, [2]int{-8, -8}, [2]int{-9, -5}, [2]int{-9, -2})
		// Shadow roll above the hairline / sideburn
		curveTone(a, tShadow, [2]int{-9, -3}, [2]int{-5, -3}, [2]int{-2, -4})
	}
}

// buildHairLongWavy: shoulder-length flowing hair. Smooth center part with soft
// fringe, two long face-framing curtains and a full wavy back fall.
func buildHairLongWavy(a *logicalArt, facing FacingDir) {
	switch facing {
	case DirUp:
		paintRows(a, [][2]int{
			{-13, 5}, {-12, 8}, {-11, 10}, {-10, 11}, {-9, 12},
			{-8, 12}, {-7, 12}, {-6, 12}, {-5, 12}, {-4, 12}, {-3, 12},
			{-2, 12}, {-1, 12}, {0, 12}, {1, 12}, {2, 13}, {3, 13},
			{4, 13}, {5, 12}, {6, 13}, {7, 13}, {8, 13}, {9, 14},
			{10, 13}, {11, 13}, {12, 13}, {13, 14}, {14, 13}, {15, 13},
			{16, 13}, {17, 12}, {18, 12},
		})
		// Scalloped wavy ends (staggered lengths)
		locks := [][4]float64{
			{-10, 17, 21, 2.2}, {-5, 17, 23, 2.3}, {0, 17, 22, 2.4},
			{5, 17, 24, 2.3}, {10, 17, 21, 2.2},
		}
		for _, l := range locks {
			addDownLock(a, int(l[0]), int(l[1]), int(l[2]), l[3])
		}
		// Big wavy strand bands (chunky 2-cell waves)
		for _, off := range []int{0, 1} {
			paintWaveStreak(a, -8+off, -9, -9+off, 18, 1.0, 0.42, 0.4, tHi)
			paintWaveStreak(a, -5+off, -8, -5+off, 19, 1.0, 0.42, 2.2, tShadow)
			paintWaveStreak(a, 0+off, -11, 0+off, 19, 1.1, 0.40, 0.8, tHi)
			paintWaveStreak(a, 4+off, -8, 5+off, 20, 1.0, 0.42, 2.8, tShadow)
			paintWaveStreak(a, 8+off, -8, 8+off, 18, 0.9, 0.42, 1.6, tShadow)
		}
		// Deep groove between the back locks
		paintWaveStreak(a, 6, -6, 7, 19, 0.9, 0.42, 0.2, tShadow)
		// Crown sheen
		bandTone(a, tHi, 0, 1, [2]int{-7, -8}, [2]int{-5, -10}, [2]int{-2, -11})
		bandTone(a, tHi, 1, 0, [2]int{-8, -7}, [2]int{-6, -9}, [2]int{-3, -10})

	case DirRight, DirLeft:
		paintLRRows(a, [][3]int{
			{-13, -5, 2}, {-12, -8, 4}, {-11, -10, 6}, {-10, -11, 7},
			{-9, -12, 8}, {-8, -13, 8}, {-7, -13, 7}, {-6, -13, 7},
			{-5, -13, 6}, {-4, -13, 5}, {-3, -12, 6}, {-2, -12, 4},
			{-1, -12, 3}, {0, -12, 3}, {1, -11, 2}, {2, -11, 1},
			{3, -11, 1}, {4, -11, 1}, {5, -12, -1}, {6, -12, -1},
			{7, -12, -2}, {8, -14, -1}, {9, -13, -2}, {10, -13, -1},
			{11, -14, -2}, {12, -13, -2}, {13, -13, -1}, {14, -14, -2},
			{15, -13, -3}, {16, -13, -3}, {17, -12, -4}, {18, -12, -4},
		})
		// Scalloped back locks
		addDownLock(a, -10, 17, 22, 2.2)
		addDownLock(a, -6, 17, 23, 2.3)
		addDownLock(a, -2, 17, 20, 2.0)
		// Front shoulder lock (wavy, hugs the back of the jaw/shoulder)
		for oy := 5; oy <= 16; oy++ {
			wave := int(math.Round(math.Sin(float64(oy)*0.55) * 0.6))
			x0, x1 := 0+wave, 2+wave
			if oy >= 14 {
				x1 = 1 + wave
			}
			if oy == 16 {
				x0, x1 = 1+wave, 1+wave
			}
			for ox := x0; ox <= x1; ox++ {
				if ox >= 0 {
					a.put(ox, oy, hairShade(ox, oy))
				}
			}
		}
		// Wavy strands on the back fall (chunky highlight + groove bands)
		paintWaveStreak(a, -8, -7, -9, 17, 1.0, 0.42, 0.5, tHi)
		paintWaveStreak(a, -7, -7, -8, 17, 1.0, 0.42, 0.5, tHi)
		paintWaveStreak(a, -5, -6, -6, 18, 0.9, 0.42, 2.1, tShadow)
		paintWaveStreak(a, -4, -6, -5, 18, 0.9, 0.42, 2.1, tShadow)
		paintWaveStreak(a, -1, -8, -1, 17, 0.9, 0.42, 3.2, tShadow)
		paintWaveStreak(a, 1, 6, 1, 15, 0.6, 0.55, 0.9, tHi)
		paintWaveStreak(a, 2, 6, 2, 15, 0.6, 0.55, 0.9, tHi)
		// Fringe sheen
		bandTone(a, tHi, 0, 1, [2]int{4, -6}, [2]int{1, -9}, [2]int{-4, -10})
		curveTone(a, tShadow, [2]int{5, -5}, [2]int{2, -7}, [2]int{-2, -8})

	default: // DirDown
		paintRows(a, [][2]int{
			{-13, 5}, {-12, 8}, {-11, 10}, {-10, 11}, {-9, 12},
			{-8, 12}, {-7, 12}, {-6, 12}, {-5, 12}, {-4, 12},
			{-3, 12}, {-2, 12},
		})
		// Soft center-parted fringe
		fillSpan(a, -1, -9, -7)
		fillSpan(a, -1, -4, -1)
		fillSpan(a, -1, 3, 6)
		fillSpan(a, 0, -8, -7)
		fillSpan(a, 0, -2, 0)
		fillSpan(a, 0, 4, 5)
		frontSideburns(a, -1, 4, 11, 12)
		// Long face-framing curtains over the shoulders
		for _, s := range []int{-1, 1} {
			phase := 0.2
			if s > 0 {
				phase = 1.4
			}
			last := 20
			if s > 0 {
				last = 21
			}
			for oy := -2; oy <= last; oy++ {
				inner, outer := 9, 13
				if oy == -2 {
					inner, outer = 11, 13
				} else if oy == -1 {
					inner, outer = 10, 13
				} else if oy <= 7 {
					outer = 13 + int(math.Round(math.Sin(float64(oy)*0.62+phase)*0.8))
				} else if oy <= last-2 {
					wv := math.Sin(float64(oy)*0.55 + phase)
					outer = 13 + int(math.Round(wv*0.8))
					inner = 10 + int(math.Round(wv*0.5))
					if inner < 9 {
						inner = 9
					}
					if outer <= inner+1 {
						outer = inner + 2
					}
				} else {
					// Tapered wavy tip
					k := last - oy // 2,1,0
					inner = 11 + (2 - k)
					outer = 13 - (2 - k)
					if outer < inner {
						outer = inner
					}
				}
				for ox := inner; ox <= outer; ox++ {
					x := s * ox
					a.put(x, oy, hairShade(x, oy))
				}
			}
			// Coherent wave highlights / grooves down each curtain
			if s < 0 {
				paintWaveStreak(a, -11, 0, -11, 18, 0.8, 0.55, phase, tHi)
				paintWaveStreak(a, -10, 0, -10, 18, 0.8, 0.55, phase, tHi)
				paintWaveStreak(a, -12, 4, -12, 17, 0.7, 0.55, phase+1.6, tShadow)
				paintWaveStreak(a, -11, 4, -11, 17, 0.7, 0.55, phase+1.6, tShadow)
			} else {
				paintWaveStreak(a, 11, 0, 11, 18, 0.8, 0.55, phase, tHi)
				paintWaveStreak(a, 12, 4, 12, 17, 0.7, 0.55, phase+1.6, tShadow)
				paintWaveStreak(a, 11, 4, 11, 17, 0.7, 0.55, phase+1.6, tShadow)
			}
		}
		// Soft part groove and crown sheen
		curveTone(a, tShadow, [2]int{-1, -11}, [2]int{-1, -7}, [2]int{0, -3})
		bandTone(a, tHi, 0, 1, [2]int{-7, -8}, [2]int{-5, -10}, [2]int{-3, -11})
		bandTone(a, tHi, 1, 0, [2]int{3, -10}, [2]int{5, -9}, [2]int{7, -6})
	}
}

// buildHairCurlyMessy: voluminous rounded cloud of chunky curls with a wavy
// fringe and curly sideburns. Shading is coherent (no checkerboard speckle).
func buildHairCurlyMessy(a *logicalArt, facing FacingDir) {
	switch facing {
	case DirUp:
		paintRows(a, [][2]int{
			{-13, 5}, {-12, 8}, {-11, 10}, {-10, 11}, {-9, 11},
			{-8, 11}, {-7, 11}, {-6, 11}, {-5, 11}, {-4, 11}, {-3, 11},
			{-2, 11}, {-1, 11}, {0, 11}, {1, 11}, {2, 10}, {3, 10},
			{4, 9}, {5, 9}, {6, 8}, {7, 7}, {8, 5},
		})
		curls := [][3]float64{
			{-9, -10, 2.6}, {-4, -12, 2.8}, {1, -13, 2.8}, {6, -12, 2.7}, {10, -10, 2.5},
			{-13, -5, 2.5}, {13, -5, 2.5}, {-14, 0, 2.3}, {14, 0, 2.3},
			{-14, 4, 2.3}, {14, 4, 2.3},
			{-10, 7, 2.2}, {-6, 9, 2.3}, {-1, 10, 2.4}, {4, 10, 2.3}, {9, 8, 2.2},
		}
		for _, c := range curls {
			paintCurl(a, int(c[0]), int(c[1]), c[2])
		}
		curlAccent(a, -9, -10, true, false)
		curlAccent(a, -4, -12, true, false)
		curlAccent(a, 1, -13, true, false)
		curlAccent(a, 6, -12, false, true)
		curlAccent(a, 10, -10, false, true)
		curlAccent(a, -13, -5, true, false)
		curlAccent(a, 13, -5, false, true)
		curlAccent(a, -14, 0, false, true)
		curlAccent(a, 14, 0, false, true)
		curlAccent(a, -14, 4, false, true)
		curlAccent(a, -10, 7, true, false)
		curlAccent(a, -6, 9, false, true)
		curlAccent(a, -1, 10, false, true)
		curlAccent(a, 4, 10, false, true)
		curlAccent(a, 9, 8, false, true)
		// Inner swirl grooves tying the curl cloud together
		curveTone(a, tShadow, [2]int{-7, -4}, [2]int{-6, -2}, [2]int{-8, 1})
		curveTone(a, tShadow, [2]int{1, -6}, [2]int{2, -3}, [2]int{0, 0})
		curveTone(a, tShadow, [2]int{8, -3}, [2]int{8, 0}, [2]int{6, 2})
		curveTone(a, tHi, [2]int{-8, -7}, [2]int{-6, -9}, [2]int{-4, -10})
		curveTone(a, tHi, [2]int{-1, -11}, [2]int{1, -11})

	case DirRight, DirLeft:
		paintLRRows(a, [][3]int{
			{-13, -5, 2}, {-12, -8, 4}, {-11, -10, 6}, {-10, -11, 7},
			{-9, -12, 8}, {-8, -13, 8}, {-7, -13, 7}, {-6, -13, 7},
			{-5, -13, 6}, {-4, -13, 5}, {-3, -12, 4}, {-2, -12, 4},
			{-1, -12, 3}, {0, -11, 2}, {1, -11, 1}, {2, -11, 1},
			{3, -11, 1}, {4, -11, 1}, {5, -11, 0}, {6, -10, -1},
			{7, -10, -2}, {8, -9, -3}, {9, -8, -5},
		})
		curls := [][3]float64{
			{-9, -10, 2.6}, {-5, -12, 2.7}, {0, -13, 2.7}, {4, -11, 2.5},
			{-13, -6, 2.5}, {-14, -1, 2.4}, {-14, 4, 2.3},
			{-11, 8, 2.2}, {-7, 9, 2.2}, {-3, 8, 2.1},
			{6, -2, 1.9}, {9, -2, 1.7}, {3, -1, 1.7},
			{1, 3, 1.8},
		}
		for _, c := range curls {
			paintCurl(a, int(c[0]), int(c[1]), c[2])
		}
		curlAccent(a, -9, -10, true, false)
		curlAccent(a, -5, -12, true, false)
		curlAccent(a, 0, -13, true, false)
		curlAccent(a, 4, -11, false, true)
		curlAccent(a, -13, -6, true, false)
		curlAccent(a, -14, -1, false, true)
		curlAccent(a, -14, 4, false, true)
		curlAccent(a, -11, 8, false, true)
		curlAccent(a, -7, 9, false, true)
		curlAccent(a, 6, -2, true, false)
		curlAccent(a, 9, -2, false, true)
		// Inner curl swirl grooves
		curveTone(a, tShadow, [2]int{-8, -5}, [2]int{-7, -2}, [2]int{-9, 1})
		curveTone(a, tShadow, [2]int{-2, -6}, [2]int{-1, -3}, [2]int{-3, 0})
		curveTone(a, tShadow, [2]int{-11, -2}, [2]int{-10, 1}, [2]int{-11, 3})
		curveTone(a, tShadow, [2]int{3, -5}, [2]int{4, -2}, [2]int{2, -1})
		curveTone(a, tHi, [2]int{-8, -8}, [2]int{-6, -10}, [2]int{-4, -11})
		curveTone(a, tHi, [2]int{1, -12}, [2]int{2, -11})
		curveTone(a, tHi, [2]int{4, -4}, [2]int{6, -3})

	default: // DirDown
		paintRows(a, [][2]int{
			{-13, 5}, {-12, 8}, {-11, 10}, {-10, 11}, {-9, 11},
			{-8, 11}, {-7, 11}, {-6, 11}, {-5, 11}, {-4, 11}, {-3, 11},
			{-2, 11},
		})
		// Side backing between the lobes
		for oy := -1; oy <= 2; oy++ {
			fillSides(a, oy, 10, 12)
		}
		curls := [][3]float64{
			{-9, -10, 2.6}, {-4, -12, 2.8}, {1, -13, 2.8}, {6, -12, 2.7}, {10, -10, 2.5},
			{-13, -5, 2.5}, {13, -5, 2.5}, {-14, 0, 2.3}, {14, 0, 2.3},
			{-12, 3, 2.0}, {12, 3, 2.0},
			{-8, -1, 1.9}, {-3, -1, 2.0}, {2, -1, 2.0}, {7, -1, 2.0},
			{-11, 5, 1.7}, {11, 5, 1.7},
		}
		for _, c := range curls {
			paintCurl(a, int(c[0]), int(c[1]), c[2])
		}
		curlAccent(a, -9, -10, true, false)
		curlAccent(a, -4, -12, true, false)
		curlAccent(a, 1, -13, true, false)
		curlAccent(a, 6, -12, false, true)
		curlAccent(a, 10, -10, false, true)
		curlAccent(a, -13, -5, true, false)
		curlAccent(a, 13, -5, false, true)
		curlAccent(a, -14, 0, false, true)
		curlAccent(a, 14, 0, false, true)
		curlAccent(a, -8, -1, true, false)
		curlAccent(a, -3, -1, false, true)
		curlAccent(a, 2, -1, false, true)
		curlAccent(a, 7, -1, false, true)
		curlAccent(a, -11, 5, false, true)
		curlAccent(a, 11, 5, false, true)
		// Inner swirl grooves
		curveTone(a, tShadow, [2]int{-7, -5}, [2]int{-6, -2}, [2]int{-7, 1})
		curveTone(a, tShadow, [2]int{1, -6}, [2]int{2, -3}, [2]int{1, 0})
		curveTone(a, tShadow, [2]int{8, -4}, [2]int{8, -1}, [2]int{7, 1})
		curveTone(a, tShadow, [2]int{-11, -3}, [2]int{-10, 0}, [2]int{-8, 1})
		curveTone(a, tShadow, [2]int{-4, 2}, [2]int{-3, 4}, [2]int{-5, 6})
		curveTone(a, tShadow, [2]int{4, 2}, [2]int{6, 3}, [2]int{5, 5})
		curveTone(a, tHi, [2]int{-8, -7}, [2]int{-6, -9}, [2]int{-4, -10})
		curveTone(a, tHi, [2]int{-1, -11}, [2]int{1, -11})
		curveTone(a, tHi, [2]int{3, -10}, [2]int{5, -9})
		curveTone(a, tHi, [2]int{-11, 2}, [2]int{-10, 3})
	}
}

func buildHairSlickedBack(a *logicalArt, facing FacingDir) {
	switch facing {
	case DirUp:
		paintRows(a, [][2]int{
			{-13, 4}, {-12, 7}, {-11, 9}, {-10, 10}, {-9, 11},
			{-8, 12}, {-7, 12}, {-6, 12}, {-5, 12}, {-4, 12}, {-3, 12},
			{-2, 12}, {-1, 12}, {0, 12}, {1, 11}, {2, 11}, {3, 10},
			{4, 10}, {5, 9}, {6, 8}, {7, 6}, {8, 4}, {9, 2},
		})
		// Comb lines fanning from the crown down to the nape
		for _, pair := range [][4]int{
			{-8, -8, -8, 6}, {-4, -11, -4, 7}, {0, -12, 0, 8},
			{4, -11, 4, 7}, {8, -8, 7, 5},
		} {
			curveTone(a, tShadow, [2]int{pair[0], pair[1]}, [2]int{pair[2], pair[3]})
			bandTone(a, tHi, -1, 0, [2]int{pair[0], pair[1] + 1}, [2]int{pair[2], pair[3] - 2})
		}
		bandTone(a, tHi, 0, 1, [2]int{-7, -7}, [2]int{-6, -10}, [2]int{-3, -11})
		bandTone(a, tHi, 1, 0, [2]int{-7, -7}, [2]int{-6, -10}, [2]int{-3, -11})
		curveTone(a, tHi, [2]int{2, -10}, [2]int{3, -11})

	case DirRight, DirLeft:
		paintLRRows(a, [][3]int{
			{-13, -5, 2}, {-12, -8, 4}, {-11, -10, 5}, {-10, -11, 6},
			{-9, -12, 7}, {-8, -12, 7}, {-7, -13, 7}, {-6, -13, 6},
			{-5, -13, 5}, {-4, -13, 4}, {-3, -12, 3}, {-2, -12, 2},
			{-1, -12, 2}, {0, -12, 2}, {1, -11, 2}, {2, -11, 1},
			{3, -11, 1}, {4, -11, 0}, {5, -11, -1}, {6, -11, -1},
			{7, -11, -1}, {8, -10, -2}, {9, -8, -5},
		})
		// Sweeping comb-back curves (front -> back)
		for _, p := range [][][2]int{
			{{6, -5}, {0, -8}, {-8, -7}, {-11, -5}},
			{{5, -2}, {-2, -5}, {-9, -3}, {-11, 0}},
			{{2, 1}, {-4, -1}, {-9, 1}, {-10, 3}},
			{{0, 3}, {-6, 2}, {-9, 4}},
		} {
			curveTone(a, tShadow, p...)
			shifted := make([][2]int, len(p))
			for i, pt := range p {
				shifted[i] = [2]int{pt[0], pt[1] - 1}
			}
			bandTone(a, tHi, 0, 0, shifted...)
		}
		bandTone(a, tHi, 0, 1, [2]int{6, -6}, [2]int{0, -9}, [2]int{-7, -8})
		curveTone(a, tHi, [2]int{4, -4}, [2]int{-1, -6}, [2]int{-8, -4})
		curveTone(a, tHi, [2]int{0, -11}, [2]int{-3, -10})

	default: // DirDown
		paintRows(a, [][2]int{
			{-13, 4}, {-12, 7}, {-11, 9}, {-10, 10}, {-9, 11},
			{-8, 11}, {-7, 12}, {-6, 12}, {-5, 12},
		})
		// Receded hairline with a soft center point
		fillSpan(a, -4, -10, 10)
		fillSpan(a, -3, -8, 8)
		fillSpan(a, -2, -4, 4)
		frontSideburns(a, -3, 3, 11, 12)
		// Comb-back grooves converging up toward the crown
		for _, p := range [][][2]int{
			{{-8, -4}, {-7, -7}, {-5, -10}},
			{{-3, -3}, {-2, -7}, {-1, -11}},
			{{2, -3}, {1, -7}, {1, -11}},
			{{6, -4}, {4, -7}, {3, -10}},
			{{9, -5}, {6, -8}, {4, -9}},
		} {
			curveTone(a, tShadow, p...)
		}
		// Glossy sheen band across the upper-left crown
		bandTone(a, tHi, 0, 1, [2]int{-8, -7}, [2]int{-6, -9}, [2]int{-3, -10}, [2]int{0, -11})
		bandTone(a, tHi, 1, 0, [2]int{-8, -7}, [2]int{-6, -9}, [2]int{-3, -10})
		curveTone(a, tHi, [2]int{-6, -5}, [2]int{-6, -4})
		curveTone(a, tHi, [2]int{2, -11}, [2]int{3, -10})
	}
}

// buildHairParted: classic side-parted cut. A clear groove on viewer-left
// sends a longer swept fringe to the right; distinct triangular silhouette.
func buildHairParted(a *logicalArt, facing FacingDir) {
	switch facing {
	case DirUp:
		paintLRRows(a, [][3]int{
			{-13, -5, 5}, {-12, -8, 8}, {-11, -10, 10}, {-10, -11, 12},
			{-9, -12, 13}, {-8, -12, 13}, {-7, -12, 13}, {-6, -12, 13},
			{-5, -12, 13}, {-4, -12, 13}, {-3, -12, 13}, {-2, -12, 13},
			{-1, -12, 13}, {0, -12, 13}, {1, -11, 12}, {2, -11, 12},
			{3, -10, 11}, {4, -10, 11}, {5, -9, 10}, {6, -8, 9},
			{7, -6, 7}, {8, -4, 4}, {9, -2, 2},
		})
		// Part groove running down the back-left of the head
		curveTone(a, tShadow, [2]int{-3, -12}, [2]int{-4, -7}, [2]int{-5, -2}, [2]int{-4, 5})
		curveTone(a, tHi, [2]int{-2, -11}, [2]int{-3, -6}, [2]int{-4, -1})
		// Sweeping strands from the part to the right
		curveTone(a, tShadow, [2]int{-1, -8}, [2]int{5, -6}, [2]int{10, -2})
		curveTone(a, tShadow, [2]int{-1, -4}, [2]int{4, -2}, [2]int{8, 2})
		bandTone(a, tHi, 0, -1, [2]int{-1, -8}, [2]int{5, -6}, [2]int{10, -2})
		bandTone(a, tHi, 0, 1, [2]int{0, -10}, [2]int{7, -8}, [2]int{11, -5})
		curveTone(a, tHi, [2]int{1, -5}, [2]int{6, -3})
		curveTone(a, tShadow, [2]int{-9, -9}, [2]int{-9, -3}, [2]int{-8, 3})

	case DirRight, DirLeft:
		paintLRRows(a, [][3]int{
			{-13, -5, 2}, {-12, -8, 4}, {-11, -10, 6}, {-10, -11, 7},
			{-9, -12, 8}, {-8, -13, 8}, {-7, -13, 8}, {-6, -13, 7},
			{-5, -13, 6}, {-4, -13, 6}, {-3, -13, 7}, {-2, -12, 8},
			{-1, -12, 5}, {0, -11, 3}, {1, -11, 2}, {2, -11, 1},
			{3, -11, 1}, {4, -11, 1}, {5, -10, 0}, {6, -10, -1},
			{7, -9, -2}, {8, -8, -4}, {9, -6, -5},
		})
		// Part groove behind the crown (upper-left)
		curveTone(a, tShadow, [2]int{-5, -10}, [2]int{-6, -6}, [2]int{-6, -3})
		// Strands sweeping forward from the part over the top
		curveTone(a, tShadow, [2]int{-8, -6}, [2]int{-2, -8}, [2]int{4, -7})
		curveTone(a, tShadow, [2]int{-7, -2}, [2]int{-1, -4}, [2]int{5, -3})
		bandTone(a, tHi, 0, -1, [2]int{-8, -6}, [2]int{-2, -8}, [2]int{4, -7})
		bandTone(a, tHi, 0, -1, [2]int{-7, -2}, [2]int{-1, -4}, [2]int{5, -3})
		curveTone(a, tHi, [2]int{-1, -10}, [2]int{2, -11})

	default: // DirDown
		paintLRRows(a, [][3]int{
			{-13, -5, 5}, {-12, -8, 8}, {-11, -10, 10}, {-10, -11, 12},
			{-9, -12, 13}, {-8, -12, 13}, {-7, -12, 13}, {-6, -12, 13},
			{-5, -12, 13}, {-4, -12, 13}, {-3, -12, 13}, {-2, -12, 13},
		})
		// Short side of the part
		fillSpan(a, -1, -10, -6)
		// Longer swept fringe on the right
		fillSpan(a, -1, -4, 12)
		fillSpan(a, 0, 1, 3)
		fillSpan(a, 0, 6, 8)
		fillSpan(a, 0, 11, 12)
		frontSideburns(a, -1, 4, 11, 12)
		// Clear part groove + highlight
		curveTone(a, tShadow, [2]int{-3, -12}, [2]int{-4, -7}, [2]int{-5, -2})
		curveTone(a, tHi, [2]int{-2, -11}, [2]int{-3, -6}, [2]int{-3, -2})
		// Sweeping sheen arcs on the large side
		bandTone(a, tHi, 0, 1, [2]int{-1, -10}, [2]int{4, -8}, [2]int{10, -5})
		bandTone(a, tHi, 0, 1, [2]int{0, -6}, [2]int{5, -4}, [2]int{10, -2})
		curveTone(a, tShadow, [2]int{0, -8}, [2]int{5, -6}, [2]int{11, -3})
		curveTone(a, tShadow, [2]int{1, -4}, [2]int{6, -2}, [2]int{9, 0})
		curveTone(a, tShadow, [2]int{-8, -9}, [2]int{-9, -5}, [2]int{-9, -2})
		// Shadow roll above the left hairline
		curveTone(a, tShadow, [2]int{-9, -3}, [2]int{-6, -3})
	}
}

// buildHairPonytail: sleek pulled-back crown gathered into a visible wavy
// ponytail: over the right shoulder in front, hanging down the back center in
// rear view, and trailing behind the head in side view.
func buildHairPonytail(a *logicalArt, facing FacingDir) {
	switch facing {
	case DirUp:
		// Back view: sleek crown + centered tail with tie
		paintRows(a, [][2]int{
			{-13, 4}, {-12, 7}, {-11, 9}, {-10, 10}, {-9, 11},
			{-8, 12}, {-7, 12}, {-6, 12}, {-5, 12}, {-4, 12}, {-3, 12},
			{-2, 12}, {-1, 12}, {0, 12}, {1, 11}, {2, 11}, {3, 10},
			{4, 9}, {5, 8}, {6, 6}, {7, 4},
		})
		// Crown strands converging on the tie
		for _, p := range [][][2]int{
			{{-9, -9}, {-5, -6}, {-3, -3}},
			{{-5, -11}, {-2, -7}, {-1, -3}},
			{{0, -12}, {0, -8}, {0, -3}},
			{{5, -11}, {2, -7}, {1, -3}},
			{{9, -9}, {5, -6}, {3, -3}},
		} {
			curveTone(a, tShadow, p...)
		}
		bandTone(a, tHi, 0, 1, [2]int{-8, -8}, [2]int{-6, -10}, [2]int{-3, -11})
		bandTone(a, tHi, 1, 0, [2]int{-8, -8}, [2]int{-6, -10}, [2]int{-3, -11})
		curveTone(a, tHi, [2]int{-6, -5}, [2]int{-4, -7})
		// Ponytail: cinched at tie, fuller mid, wavy taper
		tail := [][2]int{
			{-1, 4}, {0, 5}, {1, 6}, {2, 7}, {3, 7}, {4, 7}, {5, 6},
			{6, 6}, {7, 7}, {8, 6}, {9, 6}, {10, 5}, {11, 5}, {12, 4},
			{13, 4}, {14, 3}, {15, 3}, {16, 3}, {17, 2}, {18, 1},
		}
		for _, tr := range tail {
			oy, hw := tr[0], tr[1]
			wave := int(math.Round(math.Sin(float64(oy)*0.5+0.4) * 1.1))
			if oy <= 2 {
				wave = 0
			}
			for ox := -hw + wave; ox <= hw+wave; ox++ {
				a.put(ox, oy, hairShade(ox, oy))
			}
		}
		// Hair tie band
		for ox := -3; ox <= 3; ox++ {
			a.put(ox, -3, tShadow)
			a.put(ox, -2, tHi)
		}
		a.put(-3, -3, tInk)
		a.put(3, -3, tInk)
		a.put(-3, -2, tInk)
		a.put(3, -2, tInk)
		// Tail wave shading (chunky highlight + groove bands)
		paintWaveStreak(a, -2, 0, -2, 17, 1.0, 0.5, 0.4, tHi)
		paintWaveStreak(a, -1, 0, -1, 17, 1.0, 0.5, 0.4, tHi)
		paintWaveStreak(a, 2, 1, 2, 18, 1.0, 0.5, 2.0, tShadow)
		paintWaveStreak(a, 3, 1, 3, 17, 1.0, 0.5, 2.0, tShadow)
		paintWaveStreak(a, 0, 4, 1, 16, 0.9, 0.5, 3.3, tShadow)

	case DirRight, DirLeft:
		// Side view: sleek crown, tie behind the head, tail down the back
		paintLRRows(a, [][3]int{
			{-13, -5, 2}, {-12, -8, 4}, {-11, -10, 5}, {-10, -11, 6},
			{-9, -12, 7}, {-8, -12, 7}, {-7, -13, 7}, {-6, -13, 6},
			{-5, -13, 5}, {-4, -13, 4}, {-3, -12, 3}, {-2, -12, 2},
			{-1, -12, 2}, {0, -12, 2}, {1, -11, 2}, {2, -11, 1},
			{3, -11, 1}, {4, -11, 1}, {5, -11, -1}, {6, -11, -2},
			{7, -10, -3}, {8, -9, -5},
		})
		// Strands swept back into the tie
		for _, p := range [][][2]int{
			{{5, -6}, {0, -8}, {-7, -7}, {-11, -4}},
			{{5, -3}, {-2, -5}, {-8, -3}, {-11, -1}},
			{{2, 0}, {-4, -1}, {-9, 0}},
		} {
			curveTone(a, tShadow, p...)
		}
		bandTone(a, tHi, 0, 1, [2]int{5, -7}, [2]int{0, -9}, [2]int{-6, -8})
		bandTone(a, tHi, 0, 1, [2]int{4, -4}, [2]int{-1, -6}, [2]int{-7, -5})
		// Tie band at the back of the head
		for ox := -14; ox <= -11; ox++ {
			a.put(ox, -1, tShadow)
			a.put(ox, 0, tHi)
		}
		a.put(-14, -1, tInk)
		a.put(-11, -1, tInk)
		a.put(-14, 0, tInk)
		a.put(-11, 0, tInk)
		// Hanging tail down the back (solid, wavy, tapered)
		tail := [][3]int{
			{1, -15, -11}, {2, -15, -11}, {3, -15, -11},
			{4, -14, -10}, {5, -13, -9}, {6, -13, -9},
			{7, -14, -9}, {8, -14, -9}, {9, -13, -9},
			{10, -13, -8}, {11, -12, -8}, {12, -12, -8},
			{13, -12, -8}, {14, -11, -8}, {15, -11, -8},
			{16, -11, -9}, {17, -10, -9}, {18, -10, -9},
		}
		for _, tr := range tail {
			fillSpan(a, tr[0], tr[1], tr[2])
		}
		paintWaveStreak(a, -13, 2, -11, 16, 0.9, 0.42, 0.7, tHi)
		paintWaveStreak(a, -11, 3, -9, 16, 0.9, 0.42, 2.2, tShadow)

	default: // DirDown
		// Front view: sleek pulled-back crown + tail over right shoulder
		paintRows(a, [][2]int{
			{-13, 4}, {-12, 7}, {-11, 9}, {-10, 10}, {-9, 11},
			{-8, 11}, {-7, 12}, {-6, 12}, {-5, 12},
		})
		fillSpan(a, -4, -10, 10)
		fillSpan(a, -3, -8, 8)
		fillSpan(a, -2, -4, 4)
		frontSideburns(a, -3, 3, 11, 12)
		// Pulled-back comb lines converging toward the crown
		for _, p := range [][][2]int{
			{{-9, -5}, {-7, -8}, {-4, -11}},
			{{-5, -4}, {-3, -8}, {-2, -11}},
			{{0, -3}, {0, -8}, {0, -12}},
			{{5, -4}, {3, -8}, {2, -11}},
			{{9, -5}, {6, -8}, {4, -11}},
		} {
			curveTone(a, tShadow, p...)
		}
		bandTone(a, tHi, 0, 1, [2]int{-8, -6}, [2]int{-6, -9}, [2]int{-3, -10})
		bandTone(a, tHi, 1, 0, [2]int{-8, -6}, [2]int{-6, -9}, [2]int{-3, -10})
		curveTone(a, tHi, [2]int{-2, -9}, [2]int{-1, -10})
		// Hair tie + tail over the right shoulder (viewer-right)
		tail := [][3]int{
			{2, 12, 14}, {3, 12, 15}, {4, 13, 16}, {5, 13, 16},
			{6, 12, 15}, {7, 12, 15}, {8, 13, 16}, {9, 13, 16},
			{10, 14, 16}, {11, 13, 16}, {12, 13, 15}, {13, 13, 15},
			{14, 14, 15}, {15, 13, 15}, {16, 13, 14}, {17, 13, 14},
			{18, 13, 13},
		}
		for _, tr := range tail {
			fillSpan(a, tr[0], tr[1], tr[2])
		}
		// Tie band
		for ox := 12; ox <= 15; ox++ {
			a.put(ox, 2, tShadow)
			a.put(ox, 3, tHi)
		}
		a.put(12, 2, tInk)
		a.put(15, 2, tInk)
		a.put(12, 3, tInk)
		a.put(15, 3, tInk)
		// Tail wave streaks
		paintWaveStreak(a, 13, 4, 13, 16, 0.8, 0.5, 0.4, tHi)
		paintWaveStreak(a, 15, 4, 15, 17, 0.8, 0.5, 2.0, tShadow)
	}
}

// ---------------------------------------------------------------------------
// Beard style builders
// ---------------------------------------------------------------------------

func putBeard(a *logicalArt, ox, oy int) {
	a.put(ox, oy, beardShade(ox, oy))
}

func fillBeardSpan(a *logicalArt, oy, x0, x1 int) {
	for ox := x0; ox <= x1; ox++ {
		putBeard(a, ox, oy)
	}
}

func fillBeardSides(a *logicalArt, oy, lo, hi int) {
	fillBeardSpan(a, oy, lo, hi)
	fillBeardSpan(a, oy, -hi, -lo)
}

func beardCurve(a *logicalArt, tone uint8, pts ...[2]int) {
	curveTone(a, tone, pts...)
}

func beardCurveMid(a *logicalArt, tone uint8, pts ...[2]int) {
	curveToneMid(a, tone, pts...)
}

func frontMustache(a *logicalArt) {
	// Handlebar mustache: full upper lip row, wings wrapping the mouth corners,
	// curled tips below. Never touches the mouth aperture (|ox| <= 2, oy 8..9).
	fillBeardSpan(a, 7, -5, 5)
	fillBeardSides(a, 8, 3, 7)
	fillBeardSides(a, 9, 6, 7)
	// Crisp lit ridge on the left, mid center, shadow under the right wing
	a.put(-5, 7, tMid)
	for ox := -4; ox <= -1; ox++ {
		a.put(ox, 7, tHi)
	}
	a.put(0, 7, tMid)
	for ox := 1; ox <= 3; ox++ {
		a.put(ox, 7, tMid)
	}
	for ox := 4; ox <= 5; ox++ {
		a.put(ox, 7, tShadow)
	}
	// Left wing catches the light; right wing falls into shadow
	for ox := -7; ox <= -3; ox++ {
		a.put(ox, 8, tMid)
	}
	for ox := 3; ox <= 5; ox++ {
		a.put(ox, 8, tMid)
	}
	a.put(6, 8, tShadow)
	a.put(7, 8, tShadow)
	for _, ox := range []int{-7, -6} {
		a.put(ox, 9, tShadow)
	}
	for _, ox := range []int{6, 7} {
		a.put(ox, 9, tShadow)
	}
}

func frontMustacheFull(a *logicalArt) {
	// Fuller mustache band that merges into the cheek beard at row 7.
	fillBeardSpan(a, 7, -6, 6)
	fillBeardSpan(a, 8, -5, -3)
	fillBeardSpan(a, 8, 3, 5)
	for ox := -6; ox <= -1; ox++ {
		a.put(ox, 7, tHi)
	}
	for ox := 0; ox <= 2; ox++ {
		a.put(ox, 7, tMid)
	}
	for ox := 3; ox <= 6; ox++ {
		a.put(ox, 7, tShadow)
	}
	for _, s := range []int{-1, 1} {
		for ox := 3; ox <= 5; ox++ {
			tone := tMid
			if s*ox > 0 {
				tone = tShadow
			}
			a.put(s*ox, 8, tone)
		}
	}
}

func sideMustache(a *logicalArt) {
	// Profile mustache: upper lip under the nose, wing sweeping toward the front.
	fillBeardSpan(a, 7, 4, 8)
	fillBeardSpan(a, 8, 4, 9)
	fillBeardSpan(a, 9, 8, 10)
	for ox := 4; ox <= 5; ox++ {
		a.put(ox, 7, tHi)
	}
	for ox := 6; ox <= 8; ox++ {
		a.put(ox, 7, tMid)
	}
	for ox := 4; ox <= 6; ox++ {
		a.put(ox, 8, tMid)
	}
	for ox := 7; ox <= 9; ox++ {
		a.put(ox, 8, tShadow)
	}
	a.put(8, 9, tMid)
	a.put(9, 9, tShadow)
	a.put(10, 9, tShadow)
}

func buildBeardMustache(a *logicalArt, side bool) {
	if side {
		sideMustache(a)
		return
	}
	frontMustache(a)
}

// frontJawShort paints a neat short boxed beard hugging the jaw and chin,
// with a small bare cheek notch between the mustache and sideburn.
func frontJawShort(a *logicalArt) {
	fillBeardSides(a, 5, 10, 10)
	fillBeardSides(a, 6, 9, 10)
	fillBeardSpan(a, 7, -5, 5)
	fillBeardSides(a, 7, 9, 10)
	fillBeardSides(a, 8, 3, 10)
	fillBeardSides(a, 9, 3, 10)
	fillBeardSpan(a, 10, -9, 9)
	fillBeardSpan(a, 11, -8, 8)
	fillBeardSpan(a, 12, -6, 6)
	fillBeardSpan(a, 13, -4, 4)
	// Mustache ridge & shading
	frontBeardAccents(a, 13, false)
}

// frontJawFull paints the dense full beard mass.
func frontJawFull(a *logicalArt) {
	fillBeardSides(a, 4, 9, 10)
	fillBeardSides(a, 5, 8, 11)
	fillBeardSides(a, 6, 8, 11)
	fillBeardSpan(a, 7, -11, 11)
	fillBeardSides(a, 8, 3, 11)
	fillBeardSides(a, 9, 3, 11)
	fillBeardSpan(a, 10, -10, 10)
	fillBeardSpan(a, 11, -9, 9)
	fillBeardSpan(a, 12, -9, 9)
	fillBeardSpan(a, 13, -8, 8)
	fillBeardSpan(a, 14, -7, 7)
	fillBeardSpan(a, 15, -6, 6)
	fillBeardSpan(a, 16, -4, 4)
	frontBeardAccents(a, 16, true)
}

// frontBeardAccents applies coherent highlights/grooves and mustache ridge.
func frontBeardAccents(a *logicalArt, bottom int, dense bool) {
	// Mustache top ridge catching the light on the left (soft break at center)
	if a.has(-5, 7) {
		a.put(-5, 7, tMid)
	}
	for ox := -4; ox <= -1; ox++ {
		if a.has(ox, 7) {
			a.put(ox, 7, tHi)
		}
	}
	if a.has(0, 7) {
		a.put(0, 7, tMid)
	}
	if a.has(1, 7) {
		a.put(1, 7, tMid)
	}
	for ox := 2; ox <= 5; ox++ {
		if a.has(ox, 7) {
			a.put(ox, 7, tShadow)
		}
	}
	// Vertical lock highlights on the lit side (parallel to the hair flow)
	beardCurve(a, tMid, [2]int{-6, 9}, [2]int{-5, 12}, [2]int{-4, bottom - 1})
	if dense {
		beardCurve(a, tHi, [2]int{-8, 4}, [2]int{-8, 7})
		beardCurve(a, tMid, [2]int{-1, 11}, [2]int{-1, bottom - 1})
	} else {
		beardCurve(a, tMid, [2]int{-1, 11}, [2]int{-1, 13})
	}
	// Shadow grooves separating the chin locks
	beardCurve(a, tShadow, [2]int{1, 10}, [2]int{1, bottom - 1})
	beardCurve(a, tShadow, [2]int{4, 9}, [2]int{3, bottom - 2})
	beardCurve(a, tShadow, [2]int{7, 8}, [2]int{6, 11})
	if dense {
		beardCurve(a, tShadow, [2]int{-3, 9}, [2]int{-4, 12})
	}
	// Right cheek/jaw rim falls into shadow; chin underside heavy
	for ox := 6; ox <= 10; ox++ {
		for oy := 8; oy <= minInt(bottom-3, 12); oy++ {
			if a.has(ox, oy) && a.tone(ox, oy) != tHi {
				a.put(ox, oy, tShadow)
			}
		}
	}
	if a.has(0, bottom-1) {
		a.put(0, bottom-1, tShadow)
	}
	if a.has(1, bottom-1) {
		a.put(1, bottom-1, tShadow)
	}
	// Left cheek/lower jaw catches a touch of mid tone
	beardCurve(a, tMid, [2]int{-8, 5}, [2]int{-8, 8})
}

// frontJawLong paints the long flowing beard (white=false) or wizard beard
// (white=true): solid layered mass with wavy edges and staggered length.
func frontJawLong(a *logicalArt, wizard bool) {
	if wizard {
		fillBeardSides(a, 4, 9, 11)
		fillBeardSides(a, 5, 8, 11)
		fillBeardSides(a, 6, 8, 11)
		fillBeardSpan(a, 7, -11, 11)
		fillBeardSides(a, 8, 3, 11)
		fillBeardSides(a, 9, 3, 11)
		fillBeardSpan(a, 10, -10, 10)
		fillBeardSpan(a, 11, -10, 10)
		// Wavy long mass to oy 27
		hw := []int{9, 9, 8, 8, 8, 7, 7, 7, 6, 6, 6, 5, 5, 4, 3, 2}
		off := []int{0, 1, 1, 0, -1, -1, 0, 0, 1, 1, 0, -1, -1, 0, 1, 0}
		for i := range hw {
			oy := 12 + i
			fillBeardSpan(a, oy, off[i]-hw[i], off[i]+hw[i])
		}
		// Mustache ridge
		a.put(-5, 7, tMid)
		for ox := -4; ox <= -1; ox++ {
			a.put(ox, 7, tHi)
		}
		a.put(0, 7, tMid)
		a.put(1, 7, tMid)
		for ox := 2; ox <= 5; ox++ {
			a.put(ox, 7, tShadow)
		}
		// Flowing strand highlights and grooves
		beardCurve(a, tHi, [2]int{-7, 8}, [2]int{-7, 14}, [2]int{-5, 21}, [2]int{-3, 25})
		beardCurve(a, tMid, [2]int{-3, 11}, [2]int{-3, 18}, [2]int{-2, 24})
		beardCurve(a, tMid, [2]int{-8, 5}, [2]int{-8, 7})
		beardCurve(a, tShadow, [2]int{0, 10}, [2]int{1, 15}, [2]int{-1, 20}, [2]int{0, 25})
		beardCurve(a, tShadow, [2]int{4, 9}, [2]int{5, 14}, [2]int{3, 19}, [2]int{3, 23})
		beardCurve(a, tShadow, [2]int{7, 7}, [2]int{7, 12}, [2]int{6, 16})
		beardCurve(a, tShadow, [2]int{-4, 8}, [2]int{-4, 12}, [2]int{-3, 17}, [2]int{-4, 21})
		// Rounded underside shadow at the tips
		for ox := -4; ox <= 4; ox++ {
			for oy := 25; oy <= 27; oy++ {
				if a.has(ox, oy) && a.tone(ox, oy) != tHi {
					a.put(ox, oy, tShadow)
				}
			}
		}
		return
	}
	// long (non-wizard)
	fillBeardSides(a, 4, 9, 10)
	fillBeardSides(a, 5, 8, 11)
	fillBeardSides(a, 6, 8, 11)
	fillBeardSpan(a, 7, -11, 11)
	fillBeardSides(a, 8, 3, 10)
	fillBeardSides(a, 9, 3, 10)
	fillBeardSpan(a, 10, -9, 9)
	fillBeardSpan(a, 11, -9, 9)
	// Gently waving lower mass (solid, tapering to a point)
	hw := []int{8, 8, 7, 7, 6, 5, 4, 3, 2, 1}
	off := []int{0, 0, 1, 1, 1, 0, -1, -1, 0, 0}
	for i := range hw {
		oy := 12 + i
		fillBeardSpan(a, oy, off[i]-hw[i], off[i]+hw[i])
	}
	a.put(-5, 7, tMid)
	for ox := -4; ox <= -1; ox++ {
		a.put(ox, 7, tHi)
	}
	a.put(0, 7, tMid)
	a.put(1, 7, tMid)
	for ox := 2; ox <= 5; ox++ {
		a.put(ox, 7, tShadow)
	}
	beardCurve(a, tHi, [2]int{-7, 8}, [2]int{-6, 12}, [2]int{-5, 18}, [2]int{-3, 20})
	beardCurve(a, tMid, [2]int{-3, 10}, [2]int{-2, 15}, [2]int{-1, 19})
	beardCurve(a, tShadow, [2]int{0, 10}, [2]int{0, 15}, [2]int{0, 20})
	beardCurve(a, tShadow, [2]int{4, 9}, [2]int{3, 14}, [2]int{2, 19})
	beardCurve(a, tShadow, [2]int{7, 7}, [2]int{6, 11})
	// Under-tip shadow
	for ox := -2; ox <= 2; ox++ {
		for oy := 19; oy <= 21; oy++ {
			if a.has(ox, oy) && a.tone(ox, oy) != tHi {
				a.put(ox, oy, tShadow)
			}
		}
	}
}

func buildBeardShort(a *logicalArt, side bool) {
	if side {
		sideMustache(a)
		// Sideburn/jaw thickness from ear to chin, mouth slot left clear
		for oy := 4; oy <= 6; oy++ {
			fillBeardSpan(a, oy, 0, oy-3) // 4:0..1, 5:0..2, 6:0..3
		}
		fillBeardSpan(a, 7, 0, 8)
		fillBeardSpan(a, 8, 0, 8)
		fillBeardSpan(a, 9, 0, 4) // mouth line stays open at ox 5..6
		fillBeardSpan(a, 9, 7, 9)
		fillBeardSpan(a, 10, 0, 9)
		fillBeardSpan(a, 11, 0, 9)
		fillBeardSpan(a, 12, 1, 8)
		fillBeardSpan(a, 13, 2, 6)
		sideBeardAccents(a, 12, 13, false)
		return
	}
	frontMustache(a)
	frontJawShort(a)
}

func buildBeardFull(a *logicalArt, side bool) {
	if side {
		sideMustache(a)
		for oy := 3; oy <= 6; oy++ {
			maxR := oy - 2
			if maxR > 3 {
				maxR = 3 // keep eye/cheek window clear (ox 4..10, oy <= 6)
			}
			fillBeardSpan(a, oy, 0, maxR)
		}
		fillBeardSpan(a, 7, 0, 9)
		fillBeardSpan(a, 8, 0, 9)
		fillBeardSpan(a, 9, 0, 4)
		fillBeardSpan(a, 9, 7, 10)
		fillBeardSpan(a, 10, 0, 10)
		fillBeardSpan(a, 11, 0, 10)
		fillBeardSpan(a, 12, 0, 9)
		fillBeardSpan(a, 13, 1, 8)
		fillBeardSpan(a, 14, 2, 7)
		fillBeardSpan(a, 15, 3, 6)
		fillBeardSpan(a, 16, 4, 5)
		sideBeardAccents(a, 14, 16, true)
		return
	}
	frontMustacheFull(a)
	frontJawFull(a)
}

// buildBeardFlowing builds long/white_beard: solid layered flowing mass.
func buildBeardFlowing(a *logicalArt, side bool, wizard bool) {
	if side {
		sideMustache(a)
		for oy := 3; oy <= 6; oy++ {
			maxR := oy - 2
			if maxR > 3 {
				maxR = 3
			}
			fillBeardSpan(a, oy, 0, maxR)
		}
		fillBeardSpan(a, 7, 0, 9)
		fillBeardSpan(a, 8, 0, 9)
		fillBeardSpan(a, 9, 0, 4)
		fillBeardSpan(a, 9, 7, 10)
		fillBeardSpan(a, 10, 0, 10)
		fillBeardSpan(a, 11, 0, 10)
		fillBeardSpan(a, 12, 0, 9)
		if wizard {
			// Longer, wider wizard beard to oy 27
			rows := [][3]int{
				{13, 1, 8}, {14, 2, 9}, {15, 2, 9}, {16, 2, 9}, {17, 3, 9},
				{18, 3, 8}, {19, 3, 9}, {20, 4, 8}, {21, 4, 8}, {22, 4, 8},
				{23, 4, 7}, {24, 5, 7}, {25, 5, 7}, {26, 5, 6}, {27, 5, 6},
			}
			for _, r := range rows {
				fillBeardSpan(a, r[0], r[1], r[2])
			}
			sideFlowingAccents(a, 27, true)
			return
		}
		rows := [][3]int{
			{13, 1, 8}, {14, 2, 8}, {15, 2, 8}, {16, 2, 7}, {17, 3, 7},
			{18, 3, 6}, {19, 3, 6}, {20, 4, 5},
		}
		for _, r := range rows {
			fillBeardSpan(a, r[0], r[1], r[2])
		}
		sideFlowingAccents(a, 20, false)
		return
	}
	frontMustacheFull(a)
	frontJawLong(a, wizard)
}

func sideBeardAccents(a *logicalArt, hiBottom, bottom int, dense bool) {
	// Jaw/chin highlights on the lit upper-left edge
	beardCurve(a, tHi, [2]int{1, 8}, [2]int{1, 10})
	beardCurve(a, tMid, [2]int{2, 11}, [2]int{2, bottom - 2})
	beardCurve(a, tMid, [2]int{4, 10}, [2]int{4, bottom - 1})
	if dense {
		beardCurve(a, tHi, [2]int{7, 7}, [2]int{8, 7})
		beardCurve(a, tHi, [2]int{2, 7}, [2]int{3, 7})
	}
	// Shadow grooves separating the locks, and darker chin underside
	beardCurve(a, tShadow, [2]int{3, 11}, [2]int{3, bottom - 1})
	beardCurve(a, tShadow, [2]int{6, 10}, [2]int{5, bottom})
	if dense {
		beardCurve(a, tShadow, [2]int{0, 10}, [2]int{1, 12})
	}
	for ox := 6; ox <= 10; ox++ {
		for oy := 11; oy <= minInt(bottom, 13); oy++ {
			if a.has(ox, oy) && a.tone(ox, oy) != tHi && ox >= 7 {
				a.put(ox, oy, tShadow)
			}
		}
	}
	if a.has(0, bottom) {
		a.put(0, bottom, tShadow)
	}
	if a.has(1, bottom) {
		a.put(1, bottom, tShadow)
	}
	_ = hiBottom
}

func sideFlowingAccents(a *logicalArt, bottom int, wizard bool) {
	// Coherent wave highlight down the lit edge of the hanging mass
	if wizard {
		paintWaveStreak(a, 2, 12, 3, bottom-3, 0.6, 0.42, 0.4, tHi)
	} else {
		beardCurve(a, tHi, [2]int{2, 11}, [2]int{2, 15}, [2]int{3, bottom - 1})
	}
	if wizard {
		beardCurve(a, tMid, [2]int{7, 7}, [2]int{8, 7})
	}
	beardCurve(a, tShadow, [2]int{4, 12}, [2]int{4, 18}, [2]int{6, bottom - 4})
	beardCurve(a, tShadow, [2]int{7, 10}, [2]int{7, 15})
	for ox := 5; ox <= 10; ox++ {
		for oy := bottom - 2; oy <= bottom; oy++ {
			if a.has(ox, oy) && a.tone(ox, oy) != tHi {
				a.put(ox, oy, tShadow)
			}
		}
	}
}

func buildBeardSideburns(a *logicalArt, side bool) {
	if side {
		// Sideburn strip in front of the ear, tapered at the bottom
		rows := [][2]int{
			{1, 1}, {1, 1}, {0, 1}, {0, 1}, {0, 1}, {1, 1},
		}
		for i, r := range rows {
			oy := 1 + i
			for ox := r[0]; ox <= r[1]; ox++ {
				tone := tMid
				if oy <= 3 && ox == r[0] {
					tone = tHi
				}
				if ox == r[1] {
					tone = tShadow
				}
				a.put(ox, oy, tone)
			}
		}
		return
	}
	// Front: neat tapered sideburn strip along the temple/cheek edge
	for _, s := range []int{-1, 1} {
		rows := [][3]int{
			{-2, 11, 12}, {-1, 11, 12}, {0, 10, 11}, {1, 10, 11},
			{2, 10, 11}, {3, 10, 11}, {4, 10, 10}, {5, 10, 10}, {6, 10, 10},
		}
		for _, row := range rows {
			oy, inner, outer := row[0], row[1], row[2]
			for ox := inner; ox <= outer; ox++ {
				tone := beardShade(s*ox, oy)
				if s < 0 && ox == inner && oy <= 2 {
					tone = tHi
				}
				if s > 0 && ox == outer {
					tone = tShadow
				}
				a.put(s*ox, oy, tone)
			}
		}
	}
}

// ---------------------------------------------------------------------------
// Entry points called by RenderHairLayerCPU / RenderBeardLayerCPU
// ---------------------------------------------------------------------------

func renderHairArt(styleID string, out *image.NRGBA, ramp [4]color.NRGBA, cx, cy int, facing FacingDir, clipForHat bool) {
	a := newLogicalArt()
	switch styleID {
	case "short_spiky":
		buildHairShortSpiky(a, facing)
	case "short":
		buildHairShort(a, facing)
	case "long_wavy":
		buildHairLongWavy(a, facing)
	case "curly_messy":
		buildHairCurlyMessy(a, facing)
	case "slicked_back":
		buildHairSlickedBack(a, facing)
	case "parted":
		buildHairParted(a, facing)
	case "ponytail":
		buildHairPonytail(a, facing)
	default:
		buildHairShort(a, facing)
	}
	// Hard safety: never cover the eyes/brows/face
	side := facing == DirRight || facing == DirLeft
	rear := facing == DirUp
	if !rear {
		if side {
			// Keep profile eye (ox 4..10, oy 2..6) and mouth clear; allow the
			// sideburn / front lock at ox <= 2 below the eye line.
			a.clip(func(ox, oy int) bool { return ox >= 3 && oy >= 1 })
		} else {
			a.clip(func(ox, oy int) bool { return absInt(ox) <= 9 && oy >= 1 })
		}
	}
	if clipForHat {
		// Hats/caps occlude everything above the brim line; keep a clean hairline/fringe below it.
		a.clip(func(ox, oy int) bool { return oy < -1 })
		addHatFringe(a, styleID, facing)
	}
	if clipForHat && !rear {
		// Keep fringe/temple cells in hair colors instead of ink-outlining the thin band.
		a.drawFlat(out, cx, cy, ramp)
	} else {
		// Outer ink rim: keeps thin spikes/fringe locks fully coloured while still
		// giving the silhouette a crisp pixel-art contour. Never outline into the
		// eye/mouth/upper-face window.
		var block func(ox, oy int) bool
		if clipForHat {
			// Clipped rear hair must not gain an outline cell above the brim line.
			block = func(ox, oy int) bool { return oy < -1 }
		} else if side {
			block = func(ox, oy int) bool { return ox >= 3 && oy >= 1 }
		} else if !rear {
			block = func(ox, oy int) bool { return absInt(ox) <= 9 && oy >= 1 }
		}
		a.drawOuterOutline(out, cx, cy, ramp, block)
	}
}

// addHatFringe paints a clean fringe + temple hairline just below the hat brim
// (rows -1..1) so cap-wearing characters keep visible, styled hair without any
// pixels poking through the hat.
func addHatFringe(a *logicalArt, styleID string, facing FacingDir) {
	if facing == DirUp {
		return
	}
	side := facing == DirRight || facing == DirLeft
	if side {
		for ox := 1; ox <= 10; ox++ {
			a.put(ox, -1, hairShade(ox, -1))
			a.put(ox, 0, hairShade(ox, 0))
		}
		tips := []int{}
		switch styleID {
		case "short_spiky":
			tips = []int{5, 8}
		case "short":
			tips = []int{4, 7}
		case "long_wavy":
			tips = []int{3, 7, 9}
		case "curly_messy":
			tips = []int{4, 6, 9}
		case "parted":
			tips = []int{5, 8}
		case "ponytail":
			tips = []int{8}
		case "slicked_back":
			tips = []int{4}
		}
		for _, ox := range tips {
			a.put(ox, 1, hairShade(ox, 1))
		}
		// Sideburn strip stays visible under the cap
		for oy := -1; oy <= 4; oy++ {
			a.put(0, oy, hairShade(0, oy))
			a.put(1, oy, hairShade(1, oy))
		}
		return
	}
	// Front hairline band across the forehead: fill the row directly under the brim
	// too, so no bare forehead strip shows between the hat edge and the fringe.
	for ox := -10; ox <= 10; ox++ {
		if styleID == "parted" && ox == -4 {
			continue
		}
		a.put(ox, -1, hairShade(ox, -1))
		a.put(ox, 0, hairShade(ox, 0))
	}
	if styleID == "parted" {
		// part groove continues down to the hairline (shadow tone, never ink)
		a.put(-4, -1, tShadow)
		a.put(-3, 0, tHi)
	}
	tips := []int{}
	switch styleID {
	case "short_spiky":
		tips = []int{-9, -6, -2, 2, 6, 9}
	case "short":
		tips = []int{-9, -5, 0, 4, 8}
	case "long_wavy":
		tips = []int{-10, -6, -1, 4, 9}
	case "curly_messy":
		tips = []int{-9, -5, -1, 3, 7, 10}
	case "parted":
		tips = []int{1, 4, 7, 10, -7, -10}
	case "ponytail":
		tips = []int{-10, 10}
	case "slicked_back":
		tips = []int{-7, -4}
	}
	for _, ox := range tips {
		tone := hairShade(ox, 1)
		if styleID == "curly_messy" {
			if ox%2 == 0 {
				tone = tHi
			} else {
				tone = tShadow
			}
		}
		a.put(ox, 1, tone)
	}
	// Ensure sideburns connect under the cap
	for _, s := range []int{-1, 1} {
		for oy := -1; oy <= 2; oy++ {
			a.put(s*11, oy, hairShade(s*11, oy))
			a.put(s*12, oy, hairShade(s*12, oy))
		}
	}
}

func renderBeardArt(beardID string, out *image.NRGBA, ramp [4]color.NRGBA, cx, cy int, facing FacingDir) {
	a := newLogicalArt()
	side := facing == DirRight || facing == DirLeft
	switch beardID {
	case "mustache":
		buildBeardMustache(a, side)
	case "sideburns":
		buildBeardSideburns(a, side)
	case "white_beard":
		buildBeardFlowing(a, side, true)
	case "long":
		buildBeardFlowing(a, side, false)
	case "full":
		buildBeardFull(a, side)
	case "short", "brown_beard", "short_beard":
		buildBeardShort(a, side)
	default:
		buildBeardShort(a, side)
	}
	// Hard safety: keep upper face (eyes, nose, cheeks above jaw) uncovered
	if side {
		a.clip(func(ox, oy int) bool { return oy <= 3 && ox >= 3 })
	} else {
		a.clip(func(ox, oy int) bool { return oy <= 3 && absInt(ox) <= 9 })
	}
	var block func(ox, oy int) bool
	if side {
		block = func(ox, oy int) bool {
			if ox >= 4 && oy <= 6 {
				return true // upper side face (eye/nose)
			}
			if ox >= sideEyeCenter/2-1 && ox <= sideEyeCenter/2+1 && oy >= 8 && oy <= 9 {
				return true // side-profile mouth
			}
			return false
		}
	} else {
		block = func(ox, oy int) bool {
			if absInt(ox) <= 7 && oy <= 6 {
				return true // upper face (eyes/nose)
			}
			if absInt(ox) <= 2 && oy >= 8 && oy <= 9 {
				return true // front mouth
			}
			return false
		}
	}
	a.drawOuterOutline(out, cx, cy, ramp, block)
}
