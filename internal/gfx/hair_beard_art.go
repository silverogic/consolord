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

// hairShade returns the directional top-left lit tone for a hair cell.
func hairShade(ox, oy int) uint8 {
	u := float64(ox) / 12.5
	v := float64(oy+1) / 13.0
	lit := -0.60*u - 0.68*v
	switch {
	case lit > 0.42:
		return tHi
	case lit < -0.24:
		return tShadow
	default:
		return tMid
	}
}

// beardShade returns directional shading for facial hair (lit from upper-left).
func beardShade(ox, oy int) uint8 {
	u := float64(ox) / 9.5
	v := float64(oy-8) / 9.0
	lit := -0.52*u - 0.50*v
	switch {
	case lit > 0.30:
		return tHi
	case lit < -0.20:
		return tShadow
	default:
		return tMid
	}
}

// paintLock paints a tapered lock from a wide base (xb,yb) to a narrow tip (xt,yt).
// Across the lock width the lit/left side is highlighted and the right side shadowed.
func paintLock(a *logicalArt, xb, yb, xt, yt int, halfWTop float64, tipShadow bool) {
	steps := absInt(yt - yb)
	if steps == 0 {
		steps = 1
	}
	for i := 0; i <= steps; i++ {
		f := float64(i) / float64(steps)
		xc := float64(xb) + f*float64(xt-xb)
		yc := float64(yb) + f*float64(yt-yb)
		hw := halfWTop * (1.0 - 0.72*f)
		if hw < 0.25 {
			hw = 0.25
		}
		oy := int(math.Round(yc))
		for ox := int(math.Floor(xc - hw - 0.3)); ox <= int(math.Ceil(xc+hw+0.3)); ox++ {
			if float64(ox) < xc-hw-0.35 || float64(ox) > xc+hw+0.35 {
				continue
			}
			d := float64(ox) - xc
			tone := tMid
			switch {
			case tipShadow && f > 0.80:
				tone = tShadow
			case d < -0.3:
				tone = tHi
			case d > 0.35:
				tone = tShadow
			}
			a.put(ox, oy, tone)
		}
	}
}

// paintStrand paints a wavy vertical tapered strand. w0/w1 are half-widths at top/bottom.
func paintStrand(a *logicalArt, x0, y0, x1, y1 int, w0, w1, amp, freq, phase float64, tipShadow bool) {
	steps := absInt(y1 - y0)
	if steps == 0 {
		steps = 1
	}
	for i := 0; i <= steps; i++ {
		f := float64(i) / float64(steps)
		yc := float64(y0) + f*float64(y1-y0)
		xc := float64(x0) + f*float64(x1-x0) + math.Sin((yc-float64(y0))*freq+phase)*amp*(0.25+0.75*f)
		hw := w0 + (w1-w0)*f
		if hw < 0.35 {
			hw = 0.35
		}
		oy := int(math.Round(yc))
		for ox := int(math.Floor(xc - hw - 0.3)); ox <= int(math.Ceil(xc+hw+0.3)); ox++ {
			if float64(ox) < xc-hw-0.35 || float64(ox) > xc+hw+0.35 {
				continue
			}
			p := (float64(ox) - xc) / maxFloat(hw, 0.5)
			tone := tMid
			switch {
			case tipShadow && f > 0.88:
				tone = tShadow
			case p < -0.30:
				tone = tHi
			case p > 0.34:
				tone = tShadow
			}
			a.put(ox, oy, tone)
		}
	}
}

// paintWaveStreak overlays a 1-cell wavy tone line inside an existing filled mass.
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

// paintCurl paints a rounded curl puff with top-left highlight and bottom-right shadow.
func paintCurl(a *logicalArt, cx0, cy0 int, r float64) {
	ri := int(math.Ceil(r))
	r2 := r * r
	for dy := -ri; dy <= ri; dy++ {
		for dx := -ri; dx <= ri; dx++ {
			d2 := float64(dx*dx + dy*dy)
			if d2 > r2+0.3 {
				continue
			}
			lit := -float64(dx)*0.68 - float64(dy)*0.68
			tone := tMid
			switch {
			case lit > r*0.34:
				tone = tHi
			case lit < -r*0.30:
				tone = tShadow
			}
			if dx == 0 && dy == 0 && r >= 2.1 {
				tone = tShadow
			}
			if dx == -1 && dy <= 0 && r >= 2.1 && tone != tHi {
				tone = tHi
			}
			a.put(cx0+dx, cy0+dy, tone)
		}
	}
}

// ---------------------------------------------------------------------------
// Shared hair silhouettes
// ---------------------------------------------------------------------------

func frontCapHW(oy int) int {
	switch {
	case oy <= -14:
		return 3
	case oy == -13:
		return 5
	case oy == -12:
		return 8
	case oy == -11:
		return 10
	case oy == -10:
		return 11
	case oy == -9:
		return 12
	default:
		return 13
	}
}

func paintFrontCap(a *logicalArt, top int) {
	for oy := top; oy <= -4; oy++ {
		hw := frontCapHW(oy)
		for ox := -hw; ox <= hw; ox++ {
			a.put(ox, oy, hairShade(ox, oy))
		}
	}
}

func paintFrontSides(a *logicalArt, bottom int) {
	for oy := -4; oy <= bottom; oy++ {
		inner := 11
		outer := 13
		if oy >= bottom {
			inner = 12
		}
		if oy == bottom && bottom >= 5 {
			outer = 12
		}
		for _, s := range []int{-1, 1} {
			for ox := inner; ox <= outer; ox++ {
				a.put(s*ox, oy, hairShade(s*ox, oy))
			}
		}
	}
}

func backHW(oy, nape int) int {
	var hw int
	switch {
	case oy <= -13:
		hw = 5
	case oy == -12:
		hw = 8
	case oy == -11:
		hw = 10
	case oy == -10:
		hw = 11
	case oy == -9:
		hw = 12
	default:
		hw = 13
	}
	if oy == nape {
		hw -= 3
	} else if oy == nape-1 {
		hw -= 1
	}
	if hw < 2 {
		hw = 2
	}
	return hw
}

func paintBackBase(a *logicalArt, nape int) {
	for oy := -13; oy <= nape; oy++ {
		hw := backHW(oy, nape)
		for ox := -hw; ox <= hw; ox++ {
			a.put(ox, oy, hairShade(ox, oy))
		}
	}
}

func sideHairRight(oy int) int {
	switch {
	case oy <= -4:
		return 12
	case oy == -3:
		return 9
	case oy == -2:
		return 6
	case oy == -1:
		return 4
	case oy <= 4:
		return 1
	case oy == 5:
		return 0
	case oy == 6:
		return -1
	case oy == 7:
		return -2
	case oy == 8:
		return -3
	case oy == 9:
		return -4
	default:
		return -5
	}
}

func paintSideBase(a *logicalArt, nape int) {
	for oy := -13; oy <= nape; oy++ {
		right := sideHairRight(oy)
		for ox := -16; ox <= 12; ox++ {
			dx := float64(ox+1) / 13.2
			dy := float64(oy+1) / 13.6
			if dx*dx+dy*dy > 1.02 {
				continue
			}
			if ox > right {
				continue
			}
			a.put(ox, oy, hairShade(ox, oy))
		}
	}
	// Sideburn strip neatly in front of the ear
	for oy := 0; oy <= 4; oy++ {
		a.put(0, oy, hairShade(0, oy))
		a.put(1, oy, hairShade(1, oy))
	}
}

func paintLine(a *logicalArt, x0, y0, x1, y1 int, fn func(ox, oy int, f float64)) {
	steps := absInt(x1-x0) + absInt(y1-y0)
	if steps == 0 {
		fn(x0, y0, 0)
		return
	}
	for i := 0; i <= steps; i++ {
		f := float64(i) / float64(steps)
		ox := int(math.Round(float64(x0) + f*float64(x1-x0)))
		oy := int(math.Round(float64(y0) + f*float64(y1-y0)))
		fn(ox, oy, f)
	}
}

// ---------------------------------------------------------------------------
// Hair style builders
// ---------------------------------------------------------------------------

func buildHairShortSpiky(a *logicalArt, facing FacingDir) {
	switch facing {
	case DirUp:
		paintBackBase(a, 9)
		spikes := [][5]float64{
			{-9, -10, -12, -15, 1.8}, {-4, -11, -5, -16, 1.9},
			{1, -12, 2, -17, 2.0}, {6, -11, 8, -15, 1.8},
			{10, -9, 13, -13, 1.6},
		}
		for _, s := range spikes {
			paintLock(a, int(s[0]), int(s[1]), int(s[2]), int(s[3]), s[4], false)
		}
		// Chunky nape tufts
		for _, x := range []int{-7, -2, 3} {
			paintLock(a, x, 4, x-1, 11, 1.9, true)
		}
		// Swept flow ridge lines
		for _, x := range []int{-8, -3, 2, 7} {
			for oy := -8; oy <= 3; oy++ {
				xx := x + int(math.Round(math.Sin(float64(oy)*0.4)*0.6))
				if a.has(xx, oy) && a.tone(xx, oy) == tMid {
					a.put(xx, oy, tShadow)
				}
				if a.has(xx-1, oy) && a.tone(xx-1, oy) == tMid && xx-1 < 2 {
					a.put(xx-1, oy, tHi)
				}
			}
		}
	case DirRight, DirLeft:
		paintSideBase(a, 9)
		spikes := [][5]float64{
			{-10, -9, -13, -14, 1.7}, {-5, -11, -6, -16, 1.9},
			{0, -12, 1, -17, 2.0}, {5, -10, 8, -15, 1.8},
			{9, -8, 12, -12, 1.6},
		}
		for _, s := range spikes {
			paintLock(a, int(s[0]), int(s[1]), int(s[2]), int(s[3]), s[4], false)
		}
		// Front fringe tufts above the brow
		paintLock(a, 4, -5, 8, -1, 1.8, true)
		paintLock(a, 8, -5, 10, -1, 1.5, true)
		// Chunky nape tufts
		paintLock(a, -4, 5, -5, 10, 1.7, true)
		paintLock(a, 0, 5, 0, 10, 1.6, true)
		paintLock(a, -8, 4, -9, 9, 1.6, true)
		for _, x := range []int{-6, -1, 4} {
			for oy := -8; oy <= 1; oy++ {
				xx := x + int(math.Round(math.Sin(float64(oy)*0.4)*0.5))
				if a.has(xx, oy) && a.tone(xx, oy) == tMid {
					a.put(xx, oy, tShadow)
				}
			}
		}
	default:
		paintFrontCap(a, -13)
		paintFrontSides(a, 3)
		spikes := [][5]float64{
			{-9, -9, -12, -14, 1.8}, {-5, -11, -6, -16, 1.9},
			{0, -12, 2, -17, 2.0}, {5, -11, 8, -15, 1.8},
			{9, -9, 12, -13, 1.6},
		}
		for _, s := range spikes {
			paintLock(a, int(s[0]), int(s[1]), int(s[2]), int(s[3]), s[4], false)
		}
		fringe := [][5]float64{
			{-10, -4, -11, 0, 1.6}, {-7, -4, -6, -1, 1.8},
			{-3, -4, -1, -1, 1.9}, {1, -4, 4, -1, 1.9},
			{5, -4, 8, -1, 1.8}, {9, -4, 11, 0, 1.5},
		}
		for _, s := range fringe {
			paintLock(a, int(s[0]), int(s[1]), int(s[2]), int(s[3]), s[4], true)
		}
		// Continuous direction strand ridges across the crown
		for _, x := range []int{-8, -4, 0, 4, 8} {
			for oy := -11; oy <= -5; oy++ {
				f := float64(oy+11) / 6.0
				xx := int(math.Round(float64(x) * (0.86 + 0.14*f)))
				if a.has(xx, oy) && a.tone(xx, oy) == tMid {
					a.put(xx, oy, tShadow)
				}
				if a.has(xx-1, oy) && a.tone(xx-1, oy) == tMid && xx-1 < 2 {
					a.put(xx-1, oy, tHi)
				}
			}
		}
	}
}

func buildHairShort(a *logicalArt, facing FacingDir) {
	switch facing {
	case DirUp:
		paintBackBase(a, 8)
		for ox := -4; ox <= 4; ox++ {
			a.put(ox, -14, hairShade(ox, -14))
		}
		// Soft combed ridges
		for _, x := range []int{-9, -5, -1, 3, 7, 10} {
			for oy := -10; oy <= 6; oy++ {
				xx := x + int(math.Round(math.Sin(float64(oy)*0.30)*0.6))
				if !a.has(xx, oy) {
					continue
				}
				if a.tone(xx, oy) == tMid {
					a.put(xx, oy, tShadow)
				}
				if a.has(xx-1, oy) && a.tone(xx-1, oy) == tMid && x < 2 {
					a.put(xx-1, oy, tHi)
				}
			}
		}
	case DirRight, DirLeft:
		paintSideBase(a, 8)
		for ox := -5; ox <= 3; ox++ {
			a.put(ox, -14, hairShade(ox, -14))
		}
		// Neat swept fringe above brow
		paintLock(a, 2, -5, 6, -1, 1.8, true)
		paintLock(a, 6, -5, 9, -1, 1.6, true)
		// Combed arcs flowing forward
		arcs := [][4]int{
			{-10, -6, 2, -8}, {-11, -1, 3, -4}, {-9, 4, 2, 0},
		}
		for _, arc := range arcs {
			paintLine(a, arc[0], arc[1], arc[2], arc[3], func(ox, oy int, f float64) {
				if !a.has(ox, oy) {
					return
				}
				if a.tone(ox, oy) == tMid {
					a.put(ox, oy, tHi)
				}
				if a.has(ox, oy+1) && a.tone(ox, oy+1) == tMid {
					a.put(ox, oy+1, tShadow)
				}
			})
		}
	default:
		paintFrontCap(a, -13)
		paintFrontSides(a, 4)
		// Neat side part groove on viewer-left
		for i := 0; i <= 8; i++ {
			ox := -4 - i/4
			oy := -4 - i
			if a.has(ox, oy) {
				a.put(ox, oy, tInk)
			}
			if a.has(ox-1, oy) {
				a.put(ox-1, oy, tHi)
			}
			if a.has(ox+1, oy) {
				a.put(ox+1, oy, tShadow)
			}
		}
		// Swept fringe from the part
		locks := [][5]float64{
			{-3, -4, 1, -1, 1.9}, {0, -4, 4, -1, 1.9},
			{3, -4, 7, -1, 1.9}, {6, -4, 9, -1, 1.7},
			{9, -4, 11, -1, 1.5},
			{-6, -4, -8, -1, 1.8}, {-9, -4, -11, -1, 1.6},
		}
		for _, s := range locks {
			paintLock(a, int(s[0]), int(s[1]), int(s[2]), int(s[3]), s[4], true)
		}
		// Sweeping ridge highlight arcs across the crown
		arcs := [][4]int{
			{-2, -9, 5, -5}, {-1, -10, 6, -6}, {-3, -7, 3, -4},
		}
		for _, arc := range arcs {
			paintLine(a, arc[0], arc[1], arc[2], arc[3], func(ox, oy int, f float64) {
				if a.has(ox, oy) && a.tone(ox, oy) == tMid {
					a.put(ox, oy, tHi)
				}
				if a.has(ox, oy+1) && a.tone(ox, oy+1) == tMid {
					a.put(ox, oy+1, tShadow)
				}
			})
		}
	}
}

func buildHairLongWavy(a *logicalArt, facing FacingDir) {
	switch facing {
	case DirUp:
		paintBackBase(a, 12)
		// Solid wave mass over the shoulders
		for oy := 7; oy <= 21; oy++ {
			wave := int(math.Round(math.Sin(float64(oy)*0.38+0.4) * 0.9))
			hw := 13
			if oy >= 14 {
				hw = 12
			}
			if oy >= 19 {
				hw = 11
			}
			for ox := -hw; ox <= hw; ox++ {
				a.put(ox+wave, oy, hairShade(ox+wave, oy))
			}
		}
		// Scalloped wavy tips at staggered lengths
		paintStrand(a, -9, 13, -9, 24, 1.5, 0.45, 1.0, 0.38, 0.2, true)
		paintStrand(a, -4, 13, -4, 27, 1.7, 0.45, 1.1, 0.42, 1.4, true)
		paintStrand(a, 1, 13, 1, 26, 1.7, 0.45, 1.1, 0.40, 2.6, true)
		paintStrand(a, 6, 13, 6, 24, 1.5, 0.45, 1.0, 0.42, 3.8, true)
		paintStrand(a, 10, 13, 10, 22, 1.3, 0.4, 0.9, 0.4, 5.0, true)
		// Deep strand grooves
		paintWaveStreak(a, -2, 6, -2, 22, 1.0, 0.40, 1.9, tShadow)
		paintWaveStreak(a, 4, 6, 4, 21, 1.0, 0.40, 3.1, tShadow)
		paintWaveStreak(a, -7, 5, -7, 20, 0.9, 0.40, 0.8, tHi)
	case DirRight, DirLeft:
		paintSideBase(a, 10)
		// Solid back curtain
		for oy := 7; oy <= 21; oy++ {
			wave := int(math.Round(math.Sin(float64(oy)*0.38+0.5) * 0.9))
			left, right := -13, 0
			if oy >= 14 {
				left = -12
				right = -1
			}
			if oy >= 19 {
				left = -11
			}
			for ox := left; ox <= right; ox++ {
				a.put(ox+wave, oy, hairShade(ox+wave, oy))
			}
		}
		// Front fringe above brow
		paintLock(a, 2, -5, 7, -1, 1.8, true)
		paintLock(a, 7, -5, 10, -1, 1.5, true)
		// Trailing wavy locks with staggered tapered tips
		paintStrand(a, -3, 8, -3, 25, 1.6, 0.45, 0.9, 0.38, 0.4, true)
		paintStrand(a, -8, 8, -8, 26, 1.7, 0.45, 1.0, 0.42, 1.8, true)
		paintStrand(a, -12, 8, -12, 23, 1.4, 0.4, 0.9, 0.40, 3.0, true)
		// Soft lock in front of shoulder
		paintStrand(a, 0, 5, 0, 17, 1.0, 0.4, 0.6, 0.42, 0.9, true)
		paintWaveStreak(a, -6, 6, -6, 21, 0.9, 0.40, 1.3, tShadow)
	default:
		paintFrontCap(a, -13)
		paintFrontSides(a, 5)
		// Soft side-swept fringe
		locks := [][5]float64{
			{-9, -4, -10, -1, 1.6}, {-5, -4, -5, -1, 1.8},
			{-1, -4, 1, -1, 1.8}, {3, -4, 5, -1, 1.8},
			{7, -4, 9, -1, 1.6},
		}
		for _, s := range locks {
			paintLock(a, int(s[0]), int(s[1]), int(s[2]), int(s[3]), s[4], true)
		}
		// Long wavy curtains framing the shoulders
		for _, s := range []int{-1, 1} {
			phase := 0.3
			if s > 0 {
				phase = 0.9
			}
			for oy := 0; oy <= 24; oy++ {
				wave := int(math.Round(math.Sin(float64(oy)*0.36+phase) * 1.0))
				inner, outer := 10, 14
				switch {
				case oy >= 20:
					inner, outer = 11, 13
				case oy == 24:
					inner, outer = 11, 11
				case oy == 23:
					inner, outer = 11, 12
				}
				for ox := inner; ox <= outer; ox++ {
					x := s*ox + wave*s
					a.put(x, oy, hairShade(x, oy))
				}
			}
			paintStrand(a, s*11, 0, s*11, 23, 1.3, 0.6, 0.8, 0.36, phase, true)
			paintStrand(a, s*13, 0, s*12, 21, 1.0, 0.5, 0.7, 0.36, phase+1.8, true)
			paintWaveStreak(a, s*12, 3, s*12, 20, 0.6, 0.36, phase+0.7, tShadow)
		}
	}
}

func buildHairCurlyMessy(a *logicalArt, facing FacingDir) {
	switch facing {
	case DirUp:
		paintBackBase(a, 9)
		curls := [][3]float64{
			{-10, -11, 2.4}, {-5, -13, 2.6}, {0, -14, 2.6}, {5, -13, 2.6}, {10, -11, 2.4},
			{-12, -6, 2.3}, {-7, -7, 2.2}, {-2, -8, 2.3}, {3, -8, 2.3}, {8, -7, 2.2}, {12, -6, 2.3},
			{-13, -1, 2.2}, {-8, -2, 2.3}, {-3, -3, 2.2}, {2, -3, 2.2}, {7, -2, 2.3}, {12, -1, 2.2},
			{-12, 4, 2.2}, {-7, 3, 2.2}, {-2, 2, 2.2}, {3, 2, 2.2}, {8, 3, 2.2}, {12, 4, 2.2},
			{-8, 7, 2.2}, {-3, 7, 2.2}, {2, 7, 2.2}, {7, 7, 2.2},
		}
		for _, c := range curls {
			paintCurl(a, int(c[0]), int(c[1]), c[2])
		}
	case DirRight, DirLeft:
		paintSideBase(a, 9)
		curls := [][3]float64{
			{-10, -10, 2.4}, {-5, -13, 2.5}, {0, -13, 2.5}, {5, -12, 2.4}, {9, -9, 2.2},
			{-12, -5, 2.3}, {-7, -7, 2.2}, {-2, -7, 2.2}, {3, -7, 2.1}, {7, -6, 2.0},
			{-13, 0, 2.2}, {-8, -2, 2.2}, {-3, -2, 2.2}, {2, -3, 2.0},
			{-12, 5, 2.2}, {-7, 4, 2.2}, {-2, 3, 2.1},
			{-8, 8, 2.1}, {-3, 8, 2.1},
			{6, -5, 2.0}, {9, -5, 1.8},
		}
		for _, c := range curls {
			paintCurl(a, int(c[0]), int(c[1]), c[2])
		}
	default:
		paintFrontCap(a, -13)
		paintFrontSides(a, 4)
		curls := [][3]float64{
			{-9, -11, 2.4}, {-4, -13, 2.6}, {1, -14, 2.6}, {6, -12, 2.4}, {10, -10, 2.3},
			{-12, -6, 2.2}, {-7, -7, 2.2}, {-2, -8, 2.2}, {3, -8, 2.2}, {8, -7, 2.2}, {12, -5, 2.2},
			{-13, -1, 2.1}, {-8, -3, 2.1}, {-3, -4, 2.0}, {2, -4, 2.0}, {7, -3, 2.1}, {12, -1, 2.1},
			{-12, 3, 2.0}, {12, 3, 2.0},
			{-9, -2, 1.9}, {-5, -3, 2.0}, {0, -3, 2.0}, {5, -3, 2.0}, {9, -2, 1.9},
			{-13, 4, 1.9}, {13, 4, 1.9},
		}
		for _, c := range curls {
			paintCurl(a, int(c[0]), int(c[1]), c[2])
		}
	}
}

func buildHairSlickedBack(a *logicalArt, facing FacingDir) {
	switch facing {
	case DirUp:
		paintBackBase(a, 9)
		rides := []int{-10, -6, -2, 2, 6, 10}
		for _, x := range rides {
			for oy := -10; oy <= 8; oy++ {
				t := float64(oy+10) / 18.0
				xx := int(math.Round(float64(x) * (0.78 + 0.24*t)))
				if a.has(xx, oy) {
					a.put(xx, oy, tShadow)
				}
				if a.has(xx-1, oy) && a.tone(xx-1, oy) != tShadow && x <= 6 {
					a.put(xx-1, oy, tHi)
				}
			}
		}
		// Rounded crown sheen
		for _, p := range [][2]int{{-4, -11}, {-3, -12}, {-2, -11}, {-5, -10}} {
			if a.has(p[0], p[1]) {
				a.put(p[0], p[1], tHi)
			}
		}
	case DirRight, DirLeft:
		paintSideBase(a, 9)
		paths := [][][2]int{
			{{7, -6}, {5, -4}, {2, -1}, {-3, 2}, {-8, 4}},
			{{5, -9}, {2, -6}, {-1, -3}, {-6, 0}, {-10, 3}},
			{{1, -11}, {-2, -8}, {-5, -5}, {-9, -2}, {-11, 1}},
			{{8, -5}, {6, -3}, {3, 0}, {-1, 3}, {-6, 5}},
		}
		for _, path := range paths {
			for i := 0; i < len(path)-1; i++ {
				paintLine(a, path[i][0], path[i][1], path[i+1][0], path[i+1][1], func(ox, oy int, f float64) {
					if a.has(ox, oy) && a.tone(ox, oy) == tMid {
						a.put(ox, oy, tShadow)
					}
					if a.has(ox, oy-1) && a.tone(ox, oy-1) == tMid {
						a.put(ox, oy-1, tHi)
					}
				})
			}
		}
		// Forehead sheen
		for _, p := range [][2]int{{5, -7}, {6, -8}, {4, -8}, {2, -10}} {
			if a.has(p[0], p[1]) {
				a.put(p[0], p[1], tHi)
			}
		}
	default:
		paintFrontCap(a, -13)
		for _, row := range []struct {
			oy   int
			from int
		}{{-3, 7}, {-2, 9}, {-1, 10}} {
			for ox := row.from; ox <= 13; ox++ {
				for _, s := range []int{-1, 1} {
					a.put(s*ox, row.oy, hairShade(s*ox, row.oy))
				}
			}
		}
		for oy := 0; oy <= 3; oy++ {
			for _, s := range []int{-1, 1} {
				a.put(s*11, oy, hairShade(s*11, oy))
				a.put(s*12, oy, hairShade(s*12, oy))
			}
		}
		// Swept-back comb grooves converging over the crown
		ridges := []int{-9, -5, -1, 3, 7, 10}
		for _, x := range ridges {
			yBottom := -2
			if x >= 9 || x <= -9 {
				yBottom = -3
			}
			paintLine(a, x, yBottom, int(math.Round(float64(x)*0.62)), -12, func(ox, oy int, f float64) {
				if !a.has(ox, oy) {
					return
				}
				if a.tone(ox, oy) == tMid {
					a.put(ox, oy, tShadow)
				}
				if a.has(ox-1, oy) && a.tone(ox-1, oy) == tMid && x < 2 {
					a.put(ox-1, oy, tHi)
				}
			})
		}
		// Clean top-left sheen
		for _, p := range [][2]int{{-7, -9}, {-6, -10}, {-5, -9}, {-3, -11}, {-2, -10}, {-8, -8}} {
			if a.has(p[0], p[1]) {
				a.put(p[0], p[1], tHi)
			}
		}
	}
}

func buildHairParted(a *logicalArt, facing FacingDir) {
	switch facing {
	case DirUp:
		paintBackBase(a, 8)
		for ox := -4; ox <= 4; ox++ {
			a.put(ox, -14, hairShade(ox, -14))
		}
		for i := 0; i <= 7; i++ {
			ox := -4 + i/4
			oy := -11 + i
			if a.has(ox, oy) {
				a.put(ox, oy, tInk)
			}
			if a.has(ox-1, oy) {
				a.put(ox-1, oy, tHi)
			}
			if a.has(ox+1, oy) && a.tone(ox+1, oy) == tMid {
				a.put(ox+1, oy, tShadow)
			}
		}
		for _, x := range []int{-8, -1, 4, 9} {
			for oy := -9; oy <= 6; oy++ {
				xx := x + int(math.Round(math.Sin(float64(oy)*0.3)*0.5))
				if a.has(xx, oy) && a.tone(xx, oy) == tMid {
					a.put(xx, oy, tShadow)
				}
				if a.has(xx-1, oy) && a.tone(xx-1, oy) == tMid && x < 2 {
					a.put(xx-1, oy, tHi)
				}
			}
		}
	case DirRight, DirLeft:
		paintSideBase(a, 8)
		for ox := -5; ox <= 3; ox++ {
			a.put(ox, -14, hairShade(ox, -14))
		}
		paintLock(a, 2, -5, 6, -1, 1.8, true)
		paintLock(a, 6, -5, 9, -1, 1.5, true)
		for i := 0; i <= 4; i++ {
			ox := -4 + i
			oy := -10 + i
			if a.has(ox, oy) {
				a.put(ox, oy, tInk)
			}
		}
		arcs := [][4]int{{-9, -6, 2, -8}, {-10, -1, 3, -4}}
		for _, arc := range arcs {
			paintLine(a, arc[0], arc[1], arc[2], arc[3], func(ox, oy int, f float64) {
				if a.has(ox, oy) && a.tone(ox, oy) == tMid {
					a.put(ox, oy, tHi)
				}
				if a.has(ox, oy+1) && a.tone(ox, oy+1) == tMid {
					a.put(ox, oy+1, tShadow)
				}
			})
		}
	default:
		paintFrontCap(a, -13)
		paintFrontSides(a, 4)
		// Clear side part groove
		for i := 0; i <= 8; i++ {
			ox := -5 + i/5
			oy := -11 + i
			if a.has(ox, oy) {
				a.put(ox, oy, tInk)
			}
			if a.has(ox-1, oy) {
				a.put(ox-1, oy, tHi)
			}
			if a.has(ox+1, oy) && a.tone(ox+1, oy) == tMid {
				a.put(ox+1, oy, tShadow)
			}
		}
		locks := [][5]float64{
			{-3, -4, 2, -1, 2.0}, {0, -4, 5, -1, 2.0},
			{4, -4, 8, -1, 1.9}, {7, -4, 10, -1, 1.7},
			{9, -4, 11, -1, 1.5},
			{-6, -4, -8, -1, 1.8}, {-9, -4, -11, -1, 1.6},
		}
		for _, s := range locks {
			paintLock(a, int(s[0]), int(s[1]), int(s[2]), int(s[3]), s[4], true)
		}
		// Continuous swept sheen arcs on the large side
		arcs := [][4]int{
			{0, -9, 6, -5}, {2, -8, 7, -4}, {5, -6, 9, -3},
		}
		for _, arc := range arcs {
			paintLine(a, arc[0], arc[1], arc[2], arc[3], func(ox, oy int, f float64) {
				if a.has(ox, oy) && a.tone(ox, oy) == tMid {
					a.put(ox, oy, tHi)
				}
				if a.has(ox, oy+1) && a.tone(ox, oy+1) == tMid {
					a.put(ox, oy+1, tShadow)
				}
			})
		}
	}
}

func buildHairPonytail(a *logicalArt, facing FacingDir) {
	switch facing {
	case DirUp:
		paintBackBase(a, 7)
		// Sleek crown strands converging to the tie
		for _, x := range []int{-10, -6, -2, 2, 6, 10} {
			paintLine(a, x, -10, x/4, -3, func(ox, oy int, f float64) {
				if a.has(ox, oy) && a.tone(ox, oy) == tMid {
					a.put(ox, oy, tShadow)
				}
				if a.has(ox-1, oy) && a.tone(ox-1, oy) == tMid && x < 2 {
					a.put(ox-1, oy, tHi)
				}
			})
		}
		// Large wavy tail hanging down the back
		paintStrand(a, 0, -1, 0, 28, 3.0, 0.55, 1.1, 0.36, 0.2, true)
		paintWaveStreak(a, -1, 3, -1, 25, 1.0, 0.36, 0.8, tHi)
		paintWaveStreak(a, 2, 4, 2, 25, 1.0, 0.40, 2.1, tShadow)
		// Hair tie
		for ox := -3; ox <= 3; ox++ {
			a.put(ox, -3, tShadow)
			a.put(ox, -2, tHi)
		}
		a.put(-3, -2, tInk)
		a.put(3, -2, tInk)
		a.put(-3, -3, tInk)
		a.put(3, -3, tInk)
	case DirRight, DirLeft:
		paintSideBase(a, 9)
		for _, path := range [][][2]int{
			{{4, -8}, {0, -5}, {-4, -2}, {-9, 0}},
			{{0, -11}, {-4, -8}, {-7, -5}, {-10, -2}},
			{{6, -5}, {2, -2}, {-3, 1}, {-8, 2}},
		} {
			for i := 0; i < len(path)-1; i++ {
				paintLine(a, path[i][0], path[i][1], path[i+1][0], path[i+1][1], func(ox, oy int, f float64) {
					if a.has(ox, oy) && a.tone(ox, oy) == tMid {
						a.put(ox, oy, tShadow)
					}
					if a.has(ox, oy-1) && a.tone(ox, oy-1) == tMid {
						a.put(ox, oy-1, tHi)
					}
				})
			}
		}
		// Tie behind the head
		for ox := -12; ox <= -10; ox++ {
			for oy := -1; oy <= 1; oy++ {
				tone := tShadow
				if oy == 0 {
					tone = tHi
				}
				a.put(ox, oy, tone)
			}
		}
		a.put(-12, -1, tInk)
		a.put(-10, -1, tInk)
		a.put(-12, 1, tInk)
		a.put(-10, 1, tInk)
		// Thick wavy tail hanging behind the shoulder
		paintStrand(a, -11, 1, -11, 26, 2.7, 0.55, 1.0, 0.36, 0.6, true)
		paintWaveStreak(a, -12, 4, -12, 23, 0.9, 0.36, 1.0, tHi)
		paintWaveStreak(a, -9, 5, -9, 23, 0.9, 0.40, 2.3, tShadow)
		for ox := -12; ox <= -10; ox++ {
			a.put(ox, 0, tHi)
			a.put(ox, 1, tShadow)
		}
	default:
		paintFrontCap(a, -13)
		for _, row := range []struct {
			oy   int
			from int
		}{{-3, 5}, {-2, 8}, {-1, 10}} {
			for ox := row.from; ox <= 13; ox++ {
				for _, s := range []int{-1, 1} {
					a.put(s*ox, row.oy, hairShade(s*ox, row.oy))
				}
			}
		}
		for oy := 0; oy <= 3; oy++ {
			for _, s := range []int{-1, 1} {
				a.put(s*11, oy, hairShade(s*11, oy))
				a.put(s*12, oy, hairShade(s*12, oy))
			}
		}
		// Pulled-back comb lines converging to the crown
		for _, x := range []int{-10, -6, -2, 2, 6, 10} {
			paintLine(a, x, -2, x/4, -12, func(ox, oy int, f float64) {
				if !a.has(ox, oy) {
					return
				}
				if a.tone(ox, oy) == tMid {
					a.put(ox, oy, tShadow)
				}
				if a.has(ox-1, oy) && a.tone(ox-1, oy) == tMid && x < 2 {
					a.put(ox-1, oy, tHi)
				}
			})
		}
		// Tail peeking over the right shoulder
		paintStrand(a, 14, 1, 15, 26, 2.4, 0.5, 1.0, 0.36, 0.3, true)
		paintWaveStreak(a, 13, 4, 13, 23, 0.9, 0.36, 0.9, tHi)
		paintWaveStreak(a, 16, 5, 16, 22, 0.9, 0.40, 2.2, tShadow)
		// Tie at the shoulder
		for ox := 12; ox <= 16; ox++ {
			a.put(ox, 0, tShadow)
			a.put(ox, 1, tHi)
		}
		a.put(12, 0, tInk)
		a.put(16, 0, tInk)
		a.put(12, 1, tInk)
		a.put(16, 1, tInk)
	}
}

// ---------------------------------------------------------------------------
// Beard style builders
// ---------------------------------------------------------------------------

func paintCells(a *logicalArt, cells [][2]int, shade func(ox, oy int) uint8) {
	for _, c := range cells {
		a.put(c[0], c[1], shade(c[0], c[1]))
	}
}

func frontMustache(a *logicalArt) {
	// Shaped handlebar mustache above the mouth (never touching eyes)
	rows := [][2]int{
		{-5, 7}, {-4, 7}, {-3, 7}, {-2, 7}, {-1, 7}, {0, 7}, {1, 7}, {2, 7}, {3, 7}, {4, 7}, {5, 7},
		{-6, 8}, {-5, 8}, {-4, 8}, {-3, 8}, {3, 8}, {4, 8}, {5, 8}, {6, 8},
		{-6, 9}, {-5, 9}, {5, 9}, {6, 9},
	}
	for _, r := range rows {
		ox, oy := r[0], r[1]
		tone := beardShade(ox, oy)
		switch {
		case oy == 7 && ox <= 0:
			tone = tHi
		case oy == 8 && ox < 0:
			tone = tMid
		case oy == 8 && ox > 0:
			tone = tShadow
		case oy == 9:
			tone = tShadow
		}
		a.put(ox, oy, tone)
	}
}

func frontMustacheFull(a *logicalArt) {
	for ox := -5; ox <= 5; ox++ {
		tone := beardShade(ox, 7)
		if ox <= 1 {
			tone = tHi
		}
		a.put(ox, 7, tone)
	}
	for ox := -6; ox <= 6; ox++ {
		if absInt(ox) <= 2 {
			continue
		}
		tone := beardShade(ox, 8)
		if ox < 0 {
			tone = tMid
		}
		a.put(ox, 8, tone)
	}
}

func sideMustache(a *logicalArt) {
	for ox := 4; ox <= 8; ox++ {
		tone := beardShade(ox-5, 7)
		if ox <= 6 {
			tone = tHi
		} else {
			tone = tMid
		}
		a.put(ox, 7, tone)
	}
	for ox := 5; ox <= 9; ox++ {
		tone := beardShade(ox-5, 8)
		if ox <= 7 {
			tone = tMid
		} else {
			tone = tShadow
		}
		a.put(ox, 8, tone)
	}
}

func buildBeardMustache(a *logicalArt, side bool) {
	if side {
		sideMustache(a)
		return
	}
	frontMustache(a)
}

// addFrontJawChin paints the chunky jaw/chin mass. dense widens the cheeks.
func addFrontJawChin(a *logicalArt, dense bool, chinBottom int) {
	// Cheek/jaw edge columns
	cheekRows := [][3]int{}
	if dense {
		cheekRows = [][3]int{
			{-11, 9, 11}, {-11, 8, 11}, {-11, 8, 11},
		}
		for i, row := range cheekRows {
			oy := 4 + i
			for _, s := range []int{-1, 1} {
				for ox := row[1]; ox <= row[2]; ox++ {
					a.put(s*ox, oy, beardShade(s*ox, oy))
				}
			}
		}
		// Merge across upper lip/cheeks at row 7
		for ox := -10; ox <= 10; ox++ {
			a.put(ox, 7, beardShade(ox, 7))
		}
	} else {
		cheek := [][3]int{
			{-11, 10, 11},
			{-11, 9, 11},
			{-11, 8, 11},
			{-10, 7, 10},
		}
		for i, row := range cheek {
			oy := 4 + i
			for _, s := range []int{-1, 1} {
				for ox := row[1]; ox <= row[2]; ox++ {
					a.put(s*ox, oy, beardShade(s*ox, oy))
				}
			}
		}
	}
	// Mid jaw rows around the mouth (mouth stays open in the middle)
	for oy := 8; oy <= 9; oy++ {
		left, right := 3, 10
		if dense {
			right = 10
		} else {
			right = 9
		}
		for _, s := range []int{-1, 1} {
			for ox := left; ox <= right; ox++ {
				a.put(s*ox, oy, beardShade(s*ox, oy))
			}
		}
	}
	// Chin mass below the mouth
	for oy := 10; oy <= chinBottom; oy++ {
		f := float64(oy-10) / float64(max(1, chinBottom-10))
		hw := int(math.Round(float64(8) * (1.0 - 0.72*f)))
		if dense && oy == 10 {
			hw = 8
		}
		if hw < 1 {
			hw = 1
		}
		for ox := -hw; ox <= hw; ox++ {
			a.put(ox, oy, beardShade(ox, oy))
		}
	}
}

func sculptFrontBeard(a *logicalArt) {
	// Directional strand highlights (left/lit) and shadowed grooves (right)
	paintWaveStreak(a, -6, 10, -5, 13, 0.0, 0.0, 0, tHi)
	paintWaveStreak(a, -4, 8, -3, 13, 0.0, 0.0, 0, tHi)
	paintWaveStreak(a, -8, 5, -8, 8, 0.0, 0.0, 0, tHi)
	paintWaveStreak(a, 1, 10, 1, 13, 0.0, 0.0, 0, tShadow)
	paintWaveStreak(a, 4, 8, 3, 13, 0.0, 0.0, 0, tShadow)
	paintWaveStreak(a, 7, 6, 6, 9, 0.0, 0.0, 0, tShadow)
}

func buildBeardShort(a *logicalArt, side bool) {
	if side {
		sideMustache(a)
		// Sideburn/jaw thickness from ear to chin
		cells := [][2]int{}
		for oy := 4; oy <= 7; oy++ {
			w := 2
			if oy >= 6 {
				w = 3
			}
			for ox := 0; ox < w; ox++ {
				cells = append(cells, [2]int{ox, oy})
			}
		}
		for oy := 8; oy <= 9; oy++ {
			// lower jaw behind the mouth
			for ox := 0; ox <= 4; ox++ {
				cells = append(cells, [2]int{ox, oy})
			}
		}
		for ox := 0; ox <= 9; ox++ {
			cells = append(cells, [2]int{ox, 10})
		}
		for ox := 1; ox <= 8; ox++ {
			cells = append(cells, [2]int{ox, 11})
		}
		for ox := 2; ox <= 6; ox++ {
			cells = append(cells, [2]int{ox, 12})
		}
		for ox := 4; ox <= 6; ox++ {
			cells = append(cells, [2]int{ox, 13})
		}
		paintCells(a, cells, beardShade)
		return
	}
	frontMustache(a)
	addFrontJawChin(a, false, 14)
	sculptFrontBeard(a)
}

func buildBeardFull(a *logicalArt, side bool) {
	if side {
		sideMustache(a)
		cells := [][2]int{}
		for oy := 4; oy <= 6; oy++ {
			w := 3
			if oy >= 5 {
				w = 4
			}
			for ox := 0; ox < w; ox++ {
				cells = append(cells, [2]int{ox, oy})
			}
		}
		for oy := 7; oy <= 9; oy++ {
			for ox := 0; ox <= 4; ox++ {
				cells = append(cells, [2]int{ox, oy})
			}
		}
		for ox := 0; ox <= 9; ox++ {
			cells = append(cells, [2]int{ox, 10})
			cells = append(cells, [2]int{ox, 11})
		}
		for ox := 1; ox <= 8; ox++ {
			cells = append(cells, [2]int{ox, 12})
		}
		for ox := 2; ox <= 7; ox++ {
			cells = append(cells, [2]int{ox, 13})
		}
		for ox := 4; ox <= 6; ox++ {
			cells = append(cells, [2]int{ox, 14})
		}
		paintCells(a, cells, beardShade)
		return
	}
	frontMustacheFull(a)
	addFrontJawChin(a, true, 15)
	sculptFrontBeard(a)
}

// buildBeardFlowing builds long/white_beard: solid layered flowing mass, not thin ribbons.
func buildBeardFlowing(a *logicalArt, side bool, wizard bool) {
	if side {
		sideMustache(a)
		// Upper jaw like full beard
		cells := [][2]int{}
		for oy := 4; oy <= 6; oy++ {
			w := 3
			if oy >= 5 {
				w = 4
			}
			for ox := 0; ox < w; ox++ {
				cells = append(cells, [2]int{ox, oy})
			}
		}
		for oy := 7; oy <= 9; oy++ {
			for ox := 0; ox <= 4; ox++ {
				cells = append(cells, [2]int{ox, oy})
			}
		}
		for ox := 0; ox <= 9; ox++ {
			cells = append(cells, [2]int{ox, 10})
			cells = append(cells, [2]int{ox, 11})
		}
		for ox := 1; ox <= 8; ox++ {
			cells = append(cells, [2]int{ox, 12})
		}
		for ox := 2; ox <= 7; ox++ {
			cells = append(cells, [2]int{ox, 13})
		}
		paintCells(a, cells, beardShade)

		// Solid hanging mass flowing down the chest, offset forward from the jaw
		length := 22
		baseHW := 3.6
		if wizard {
			length = 29
			baseHW = 4.2
		}
		for oy := 12; oy <= length; oy++ {
			f := float64(oy-12) / float64(max(1, length-12))
			wave := int(math.Round(math.Sin(float64(oy)*0.42+0.4) * (0.6 + 0.8*f)))
			hw := baseHW * (1.0 - 0.78*f)
			if hw < 0.8 {
				hw = 0.8
			}
			cx0 := 5 + wave
			for ox := int(math.Round(float64(cx0) - hw)); ox <= int(math.Round(float64(cx0)+hw)); ox++ {
				a.put(ox, oy, beardShade(ox, oy))
			}
		}
		// Layered wavy strand highlights / grooves
		if wizard {
			paintStrand(a, 2, 11, 2, 25, 1.8, 0.4, 0.9, 0.42, 1.5, true)
			paintStrand(a, 7, 11, 7, 27, 1.6, 0.4, 0.8, 0.42, 2.9, true)
			paintWaveStreak(a, 5, 13, 5, 27, 0.9, 0.42, 0.7, tHi)
			paintWaveStreak(a, 3, 14, 3, 25, 0.8, 0.42, 2.2, tShadow)
		} else {
			paintStrand(a, 3, 11, 3, 20, 1.6, 0.4, 0.6, 0.42, 1.5, true)
			paintStrand(a, 7, 11, 7, 22, 1.4, 0.35, 0.6, 0.42, 2.9, true)
			paintWaveStreak(a, 5, 12, 5, 21, 0.7, 0.42, 0.7, tHi)
			paintWaveStreak(a, 4, 13, 4, 20, 0.6, 0.42, 2.2, tShadow)
		}
		return
	}

	frontMustacheFull(a)
	addFrontJawChin(a, true, 15)
	sculptFrontBeard(a)

	length := 22
	if wizard {
		length = 29
	}
	// Main flowing mass
	for oy := 12; oy <= length; oy++ {
		f := float64(oy-12) / float64(max(1, length-12))
		wave := int(math.Round(math.Sin(float64(oy)*0.42+0.2) * (0.5 + 1.0*f)))
		hw := 7.0
		if wizard {
			hw = 8.0
		}
		// keep it full for the upper third, then taper to a point
		hw = hw * (1.0 - 0.86*pow01(f))
		if hw < 1.0 {
			hw = 1.0
		}
		for ox := int(math.Round(float64(wave) - hw)); ox <= int(math.Round(float64(wave)+hw)); ox++ {
			a.put(ox, oy, beardShade(ox, oy))
		}
	}
	// Side layered locks (overlap the main mass for cohesive volume)
	if wizard {
		paintStrand(a, -5, 12, -4, 26, 2.4, 0.5, 1.0, 0.42, 1.2, true)
		paintStrand(a, 5, 12, 4, 25, 2.2, 0.45, 1.0, 0.42, 2.8, true)
		paintStrand(a, 0, 13, 1, 29, 2.6, 0.45, 1.1, 0.42, 0.2, true)
		paintWaveStreak(a, -2, 14, -2, 26, 0.9, 0.42, 1.7, tHi)
		paintWaveStreak(a, 2, 15, 2, 27, 0.9, 0.42, 3.0, tShadow)
		paintWaveStreak(a, -4, 13, -4, 24, 0.8, 0.42, 0.5, tHi)
	} else {
		// long: narrower, straighter, forked lower tip
		paintStrand(a, -3, 12, -3, 21, 1.9, 0.45, 0.7, 0.40, 1.2, true)
		paintStrand(a, 3, 12, 3, 21, 1.7, 0.4, 0.7, 0.40, 2.8, true)
		paintStrand(a, 0, 13, 0, 23, 2.1, 0.4, 0.8, 0.40, 0.2, true)
		paintWaveStreak(a, -2, 13, -2, 21, 0.6, 0.40, 1.7, tHi)
		paintWaveStreak(a, 2, 14, 2, 21, 0.6, 0.40, 3.0, tShadow)
		// carve a small fork notch at the bottom
		a.erase(-1, 21)
		a.erase(0, 22)
		a.erase(1, 21)
	}
}

func pow01(f float64) float64 {
	if f < 0 {
		return 0
	}
	if f > 1 {
		return 1
	}
	return f * f * (3 - 2*f)
}

func buildBeardSideburns(a *logicalArt, side bool) {
	if side {
		// Neat chunky sideburn strip in front of the ear
		rows := [][2]int{{0, 4}, {0, 4}, {0, 4}, {0, 4}, {0, 4}, {0, 4}, {0, 3}, {1, 3}, {1, 2}}
		for i, r := range rows {
			oy := 2 + i
			for ox := r[0]; ox < r[1]; ox++ {
				tone := tMid
				if oy <= 5 && ox == r[0] {
					tone = tHi
				}
				if ox == r[1]-1 {
					tone = tShadow
				}
				a.put(ox, oy, tone)
			}
		}
		return
	}
	for _, s := range []int{-1, 1} {
		// Chunky sideburn tapering along the cheek edge
		rows := [][3]int{
			{2, 11, 13}, {3, 10, 13}, {4, 9, 12}, {5, 9, 12},
			{6, 9, 12}, {7, 9, 11}, {8, 10, 11},
		}
		for _, row := range rows {
			oy, inner, outer := row[0], row[1], row[2]
			for ox := inner; ox <= outer; ox++ {
				tone := beardShade(s*ox, oy)
				if ox == inner && oy <= 5 {
					tone = tHi
				}
				if ox == outer {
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
			a.clip(func(ox, oy int) bool { return ox >= 2 && oy >= 1 })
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
		a.draw(out, cx, cy, ramp)
	}
}

// addHatFringe paints a clean fringe + temple hairline just below the hat brim (rows 0..1)
// so cap-wearing characters keep visible, styled hair without any pixels poking through the hat.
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
		// part groove continues down to the hairline
		a.put(-4, -1, tInk)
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
