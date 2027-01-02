package gfx

import (
	"math"
)

// Roof grammar (R0 types + R1 renderer) — see docs/HOUSE_QUALITY_PLAN.md §4.3.
//
// RoofShape covers GableFront (legacy compatible), GableSide, Hip, HalfHip,
// Mansard, CrossGable, Pyramid, Shed and SteppedGable. RoofMaterial covers
// ClayTile, Slate, WoodShingle, Thatch and CopperPatina. All roof detail is
// rendered from these specs through the material-aware paintBuf so city
// palettes recolour it and shading stays on-ramp.

type RoofShape int

const (
	RoofGableFront RoofShape = iota
	RoofGableSide
	RoofHip
	RoofHalfHip
	RoofMansard
	RoofCrossGable
	RoofPyramid
	RoofShed
	RoofSteppedGable
)

func (s RoofShape) String() string {
	switch s {
	case RoofGableFront:
		return "GableFront"
	case RoofGableSide:
		return "GableSide"
	case RoofHip:
		return "Hip"
	case RoofHalfHip:
		return "HalfHip"
	case RoofMansard:
		return "Mansard"
	case RoofCrossGable:
		return "CrossGable"
	case RoofPyramid:
		return "Pyramid"
	case RoofShed:
		return "Shed"
	case RoofSteppedGable:
		return "SteppedGable"
	}
	return "?"
}

type RoofMaterial int

const (
	RoofClay RoofMaterial = iota
	RoofSlate
	RoofThatch
	RoofShingle
	RoofCopper
)

func (m RoofMaterial) String() string {
	switch m {
	case RoofClay:
		return "ClayTile"
	case RoofSlate:
		return "Slate"
	case RoofThatch:
		return "Thatch"
	case RoofShingle:
		return "WoodShingle"
	case RoofCopper:
		return "CopperPatina"
	}
	return "?"
}

// Mat returns the palette material ramp for a roof material.
func (m RoofMaterial) Mat() MatID {
	switch m {
	case RoofSlate:
		return MatSlate
	case RoofThatch:
		return MatThatch
	case RoofShingle:
		return MatShingle
	case RoofCopper:
		return MatCopper
	default:
		return MatClay
	}
}

// RidgeDetail selects ridge ornaments.
type RidgeDetail int

const (
	RidgeNone RidgeDetail = iota
	RidgeCap
	RidgeFinial
	RidgeCross
	RidgeWeathervane
	RidgeCresting
)

// DormerKind selects a gabled or eyebrow dormer.
type DormerKind int

const (
	DormerGable DormerKind = iota
	DormerEyebrow
)

// DormerSpec describes a roof dormer anchored on the front slope.
// X is the centre column; Y is the base line where the dormer meets the roof.
type DormerSpec struct {
	X       int
	Y       int
	W       int
	WallH   int
	RoofH   int
	Kind    DormerKind
	WallMat MatID
	Window  windowOpts
	Barge   MatID
}

// ChimneySpec describes a chimney stack piercing the roof.
type ChimneySpec struct {
	X, TopY, BotY, W int
	Mat              MatID
	Pots             int
	Smoke            bool
}

// CrossGableSpec describes a projecting front gable on a CrossGable roof.
type CrossGableSpec struct {
	X0, X1             int
	ApexY              int // roof apex
	WallTopY           int // where the cross roof meets its gable wall
	BaseY              int // bottom of the projecting gable wall
	WallMat            MatID
	Window             windowOpts
	Barge              MatID
	Glow               *WindowPoint // optional sign glow anchor relative to window
}

// ShedSpec holds the sloped band geometry of a lean-to roof.
type ShedSpec struct {
	X0, X1   int
	HighY    int
	LowY     int
	HighLeft bool
	Band     int // visible roof thickness in px
}

// RoofSpec is the data-driven roof description consumed by paintRoof.
type RoofSpec struct {
	Shape     RoofShape
	Material  RoofMaterial
	X0, X1    int // eave extents (outer edge)
	EaveY     int // eave bottom row
	RidgeY    int // ridge / apex top row
	RidgeX0   int // explicit ridge extents (0 => per-shape default)
	RidgeX1   int
	Thickness int // fascia/gutter thickness (default 3)
	Ridge     RidgeDetail
	TrimMat   MatID // fascia/barge material (default MatOak)
	Dormers   []DormerSpec
	Chimneys  []ChimneySpec
	Cross     *CrossGableSpec
	Steps     int
	Parapet   MatID // stepped gable parapet material (default MatBrick)
	Shed      *ShedSpec
	Seed      int
}

// rowSpan is one horizontal scanline of a roof plane (inclusive bounds).
type rowSpan struct {
	y, l, r int
}

func triangleRows(cx, halfW, apexY, baseY int) []rowSpan {
	var rows []rowSpan
	h := baseY - apexY
	if h <= 0 || halfW <= 0 {
		return rows
	}
	for y := apexY; y <= baseY; y++ {
		t := float64(y-apexY) / float64(h)
		hw := int(math.Round(float64(halfW) * t))
		if hw < 0 {
			hw = 0
		}
		rows = append(rows, rowSpan{y: y, l: cx - hw, r: cx + hw})
	}
	return rows
}

func trapezoidRows(rx0, rx1, ex0, ex1, topY, botY int) []rowSpan {
	var rows []rowSpan
	h := botY - topY
	if h <= 0 {
		return rows
	}
	for y := topY; y <= botY; y++ {
		t := float64(y-topY) / float64(h)
		l := int(math.Round(float64(rx0) + float64(ex0-rx0)*t))
		r := int(math.Round(float64(rx1) + float64(ex1-rx1)*t))
		if r < l {
			r = l
		}
		rows = append(rows, rowSpan{y: y, l: l, r: r})
	}
	return rows
}

func rowsMask(rows []rowSpan, w, h int) []bool {
	m := make([]bool, w*h)
	for _, rs := range rows {
		if rs.y < 0 || rs.y >= h {
			continue
		}
		l, r := maxInt(0, rs.l), minInt(w-1, rs.r)
		for x := l; x <= r; x++ {
			m[rs.y*w+x] = true
		}
	}
	return m
}

// roofTexDelta returns the material texture tone offset for one roof pixel
// and whether moss/lichen should override the tile.
func roofTexDelta(style RoofMaterial, x, y, originY, seed int) (delta int, moss bool) {
	switch style {
	case RoofThatch:
		const bandH = 7
		band := floorDiv(y-originY, bandH)
		ly := (y - originY) - band*bandH
		h := hash32(uint32(x), uint32(y/2), uint32(seed+31))
		// Diagonal straw flow: strokes drift down-right.
		flow := (x*2 + y*3 + int(hash32(uint32(band), 9, uint32(seed+7))%5)) % 13
		switch {
		case flow == 0:
			delta++
		case flow == 1:
			delta++
		case flow == 6:
			delta--
		}
		if h%23 == 0 {
			delta++
		} else if h%29 == 0 {
			delta -= 2
		}
		if ly == bandH-1 {
			delta--
		}
		if ly == 0 && h&3 == 0 {
			delta++
		}
		if hash32(uint32(x/2), uint32(y/2), uint32(seed+43))%41 == 0 {
			moss = true
		}
		return delta, moss
	case RoofSlate:
		const rowH = 7
		ry := floorDiv(y-originY, rowH)
		ly := (y - originY) - ry*rowH
		const sw = 9
		xOff := (ry&1)*4 + int(hash32(uint32(ry), 3, uint32(seed+3))%3)
		cx := floorDiv(x-xOff, sw)
		lx := (x - xOff) - cx*sw
		th := hash32(uint32(cx), uint32(ry), uint32(seed+17))
		switch th % 6 {
		case 0:
			delta++
		case 1:
			delta--
		}
		if ly == 0 {
			delta++
		} else if ly >= rowH-2 {
			delta--
		}
		if lx == 0 {
			delta--
		}
		if th%29 == 0 && ly > 0 && ly < rowH-1 && lx > 0 {
			delta += 2 // lighter replacement slate
		}
		// vertical rain streak
		if hash32(uint32(x/2), 0, uint32(seed+53))%17 == 0 && ly > 1 {
			delta--
		}
		if ly >= rowH-2 && hash32(uint32(x/2), uint32(ry), uint32(seed+61))%13 == 0 {
			moss = true
		}
		return delta, moss
	case RoofShingle:
		const rowH = 7
		ry := floorDiv(y-originY, rowH)
		ly := (y - originY) - ry*rowH
		const sw = 7
		xOff := int(hash32(uint32(ry), 5, uint32(seed+3)) % 5)
		cx := floorDiv(x-xOff, sw)
		lx := (x - xOff) - cx*sw
		th := hash32(uint32(cx), uint32(ry), uint32(seed+11))
		switch th % 5 {
		case 0:
			delta++
		case 1:
			delta--
		case 2:
			delta--
		}
		if ly == 0 {
			delta++
		} else if ly >= rowH-2 {
			delta--
		}
		if lx == 0 || lx == 1 {
			delta--
		}
		// vertical grain inside shingle
		if ly > 0 && ly < rowH-2 && hash32(uint32(x), uint32(ry*3), uint32(seed+23))%7 == 0 {
			delta--
		}
		if ly >= rowH-2 && hash32(uint32(x/2), uint32(ry), uint32(seed+29))%11 == 0 {
			moss = true
		}
		return delta, moss
	case RoofCopper:
		seam := (x + 300) % 9
		if seam == 0 {
			delta--
		} else if seam == 1 {
			delta++
		}
		h := hash32(uint32(x/3), uint32(y/2), uint32(seed+7))
		if h%5 == 0 {
			delta++
		} else if h%7 == 0 {
			delta--
		}
		if (y-originY)%15 == 0 {
			delta--
		}
		return delta, false
	default: // ClayTile
		const rowH = 6
		ry := floorDiv(y-originY, rowH)
		ly := (y - originY) - ry*rowH
		const tileW = 8
		xOff := (ry&1)*4 + int(hash32(uint32(ry), 11, uint32(seed+5))%3) - 1
		cx := floorDiv(x-xOff, tileW)
		lx := (x - xOff) - cx*tileW
		th := hash32(uint32(cx), uint32(ry), uint32(seed+13))
		switch th % 7 {
		case 0:
			delta++
		case 1:
			delta--
		}
		if ly == 0 {
			delta++ // tile lip highlight
		} else if ly == rowH-1 {
			delta-- // lipped shadow
		}
		if lx == 1 {
			delta++ // barrel highlight
		} else if lx == 0 || lx == tileW-1 {
			delta--
		}
		broken := th%37 == 0
		if broken && ly > 0 && lx > 0 && lx < tileW-1 {
			return -4, false // missing tile hole (deep)
		}
		if ly >= rowH-2 && hash32(uint32(x/2), uint32(ry), uint32(seed+67))%15 == 0 {
			moss = true
		}
		return delta, false
	}
}

// roofRows paints a roof plane from row spans using the material texture and
// a geometric base tone function.
func (p *paintBuf) roofRows(rows []rowSpan, style RoofMaterial, seed int, originY int, baseFn func(x, y int) float64) {
	if len(rows) == 0 {
		return
	}
	mat := style.Mat()
	for _, rs := range rows {
		if rs.y < 0 || rs.y >= p.h {
			continue
		}
		l, r := maxInt(0, rs.l), minInt(p.w-1, rs.r)
		for x := l; x <= r; x++ {
			base := baseFn(x, rs.y)
			delta, moss := roofTexDelta(style, x, rs.y, originY, seed)
			if moss {
				p.set(x, rs.y, MatMoss, 1+((p.hash(x, rs.y)>>2)&1))
				continue
			}
			t := int(math.Round(base)) + delta
			if delta <= -4 {
				p.set(x, rs.y, mat, 0)
				continue
			}
			p.set(x, rs.y, mat, clampInt(t, 0, 4))
		}
	}
}

// slopeBase returns the default directional front-slope lighting function.
func slopeBase(topY, botY, leftX, rightX int, hipL, hipR int, hipExtra float64) func(x, y int) float64 {
	return func(x, y int) float64 {
		ty := float64(y-topY) / float64(maxInt(1, botY-topY))
		tx := float64(x-leftX) / float64(maxInt(1, rightX-leftX))
		base := 3.15 - 1.05*ty - 0.45*tx
		if hipL >= 0 && x < hipL {
			base -= hipExtra
		}
		if hipR >= 0 && x > hipR {
			base -= hipExtra * 1.7
		}
		return base
	}
}

// paintRoof renders a full roof described by r, including eave treatment,
// ridge cap/ornaments, dormers, chimneys and bargeboards.
func (p *paintBuf) paintRoof(r RoofSpec) {
	if r.X1 <= r.X0 || r.EaveY <= r.RidgeY {
		return
	}
	trim := r.TrimMat
	if trim == 0 {
		trim = MatOak
	}
	thick := r.Thickness
	if thick <= 0 {
		thick = 3
	}
	seed := r.Seed + int(r.Material)*131
	style := r.Material
	mat := style.Mat()
	cy, rx0, rx1 := r.RidgeY, r.RidgeX0, r.RidgeX1

	// Ensure ridge extents default sensibly.
	if rx0 == 0 && rx1 == 0 {
		switch r.Shape {
		case RoofGableSide, RoofCrossGable:
			inset := maxInt(8, (r.X1-r.X0)/14)
			rx0, rx1 = r.X0+inset, r.X1-inset
		case RoofHip, RoofHalfHip:
			inset := maxInt(22, (r.X1-r.X0)/4)
			rx0, rx1 = r.X0+inset, r.X1-inset
		case RoofMansard:
			inset := maxInt(12, (r.X1-r.X0)/10)
			rx0, rx1 = r.X0+inset, r.X1-inset
		default:
			rx0, rx1 = (r.X0+r.X1)/2, (r.X0+r.X1)/2
		}
	}
	if r.Shape == RoofPyramid || r.Shape == RoofGableFront {
		cxm := (r.X0 + r.X1) / 2
		rx0, rx1 = cxm, cxm
	}

	var rows []rowSpan
	var mask []bool
	switch r.Shape {
	case RoofGableFront:
		rows = triangleRows((r.X0+r.X1)/2, (r.X1-r.X0)/2, cy, r.EaveY)
	case RoofPyramid:
		rows = triangleRows((r.X0+r.X1)/2, (r.X1-r.X0)/2, cy, r.EaveY)
	case RoofShed:
		if r.Shed != nil {
			p.paintShedRoof(r.Shed, style, seed)
		}
		return
	case RoofSteppedGable:
		rows = triangleRows((r.X0+r.X1)/2, (r.X1-r.X0)/2, cy, r.EaveY)
	default:
		rows = trapezoidRows(rx0, rx1, r.X0, r.X1, cy, r.EaveY)
	}
	if len(rows) == 0 {
		return
	}
	mask = rowsMask(rows, p.w, p.h)

	// Plane fill.
	switch r.Shape {
	case RoofGableFront, RoofPyramid:
		base := slopeBase(cy, r.EaveY, r.X0, r.X1, -1, -1, 0)
		// Pyramid: hip sides darker on the right/left flanks.
		if r.Shape == RoofPyramid {
			cxm := (r.X0 + r.X1) / 2
			base = slopeBase(cy, r.EaveY, r.X0, r.X1, cxm, cxm, 0.55)
		}
		p.roofRows(rows, style, seed, cy, base)
	case RoofMansard:
		base := slopeBase(cy, r.EaveY, r.X0, r.X1, rx0, rx1, 0.25)
		p.roofRows(rows, style, seed, cy, base)
		// Upper deck band (shallow top) lighter with cornice seam.
		for y := cy; y <= cy+6 && y <= r.EaveY; y++ {
			for x := r.X0; x <= r.X1; x++ {
				if p.opaque(x, y) && p.mat[p.idx(x, y)] == mat {
					p.lighten(x, y, 1)
				}
			}
		}
		for x := r.X0; x <= r.X1; x++ {
			for y := cy + 7; y <= cy+8 && y <= r.EaveY; y++ {
				if p.opaque(x, y) {
					p.ink(x, y)
				}
			}
		}
	default:
		insetSide := rx0 - r.X0
		_ = insetSide
		base := slopeBase(cy, r.EaveY, r.X0, r.X1, rx0, rx1, 0.55)
		p.roofRows(rows, style, seed, cy, base)
	}

	// Global top-left warm highlight on the roof top row.
	for x := r.X0; x <= r.X1; x++ {
		if p.opaque(x, cy) && p.mat[p.idx(x, cy)] != MatInk && p.mat[p.idx(x, cy)] != MatMoss {
			p.lighten(x, cy, 1)
		}
	}

	// ---- Eave: AO on wall, fascia/gutter/rafter tails or thatch fringe ----
	eaveAO(p, r.X0+2, r.X1-2, r.EaveY, thick, style, mask)
	p.paintEaveDetail(r.X0, r.X1, r.EaveY, thick, style, trim, seed)

	// ---- Ridge ----
	switch r.Shape {
	case RoofGableFront:
		// apex bargeboards + ridge ornament
		p.paintBargePair((r.X0+r.X1)/2, cy, r.X0, r.EaveY, r.X1, r.EaveY, 3, trim)
		p.paintRidgeOrnament(r, (r.X0+r.X1)/2, cy, seed)
	case RoofPyramid:
		// hip ridges from apex to eave corners
		p.paintHipRidge((r.X0+r.X1)/2, cy, r.X0, r.EaveY, mat)
		p.paintHipRidge((r.X0+r.X1)/2, cy, r.X1, r.EaveY, mat)
		p.paintRidgeOrnament(r, (r.X0+r.X1)/2, cy, seed)
	case RoofHip, RoofHalfHip:
		p.paintRidgeCap(rx0, rx1, cy, style, seed)
		p.paintHipRidge(rx0, cy, r.X0, r.EaveY, mat)
		p.paintHipRidge(rx1, cy, r.X1, r.EaveY, mat)
		if r.Ridge == RidgeFinial || r.Ridge == RidgeWeathervane || r.Ridge == RidgeCross {
			p.paintRidgeOrnament(r, (rx0+rx1)/2, cy, seed)
		}
	case RoofMansard:
		p.paintRidgeCap(rx0, rx1, cy, style, seed)
		if r.Ridge == RidgeCresting || r.Ridge == RidgeNone {
			p.paintCresting(rx0, rx1, cy-3)
		} else {
			p.paintRidgeOrnament(r, (rx0+rx1)/2, cy, seed)
		}
	case RoofSteppedGable:
		p.paintSteppedGable(r, rows, mask, seed)
	case RoofCrossGable:
		p.paintRidgeCap(rx0, rx1, cy, style, seed)
		p.paintBargePair((r.X0+r.X1)/2, cy, r.X0, r.EaveY, r.X1, r.EaveY, 3, trim)
		if r.Ridge == RidgeFinial || r.Ridge == RidgeCross || r.Ridge == RidgeWeathervane {
			p.paintRidgeOrnament(r, (rx0+rx1)/2, cy, seed)
		}
		if r.Cross != nil {
			p.paintCrossGable(*r.Cross, style, seed)
		}
	default: // GableSide
		p.paintRidgeCap(rx0, rx1, cy, style, seed)
		p.paintBargePair((r.X0+r.X1)/2, cy, rx0, cy, rx1, cy, 0, trim)
		// sloped verge ends (short ends of the long roof): oak barge caps.
		p.paintVergeBoard(rx0, cy, r.X0, r.EaveY, 3, trim)
		p.paintVergeBoard(rx1, cy, r.X1, r.EaveY, 3, trim)
		if r.Ridge == RidgeFinial || r.Ridge == RidgeCross || r.Ridge == RidgeWeathervane {
			p.paintRidgeOrnament(r, (rx0+rx1)/2, cy, seed)
		}
	}

	// ---- Dormers ----
	for _, d := range r.Dormers {
		p.paintDormer(d, style, seed, mask)
	}
	// ---- Chimneys ----
	for _, c := range r.Chimneys {
		p.castShadow(mask, maxInt(8, c.W-2), maxInt(4, c.W/3), 1)
		p.paintChimneyStack(c.X, c.TopY, c.BotY, c.W, c.Mat, c.Pots, c.Smoke)
	}
}

// eaveAO applies ambient occlusion below the roof eave onto the wall and
// under the roof overhang.
func eaveAO(p *paintBuf, x0, x1, eaveY, thick int, style RoofMaterial, mask []bool) {
	startY := eaveY + thick + 1
	if style == RoofThatch {
		startY = eaveY + 4
	}
	p.aoBand(x0, x1, startY, 9, 2)
	// Also darken the top 2 rows of wall directly under the eave line.
	for x := x0; x <= x1; x++ {
		for d := 0; d < 2; d++ {
			y := eaveY + 1 + d
			if !mask[y*p.w+x] && p.opaque(x, y) {
				p.darken(x, y, 1)
			}
		}
	}
}

// paintEaveDetail draws the fascia board, gutter, rafter tails or the thick
// ragged thatch fringe along the eave.
func (p *paintBuf) paintEaveDetail(x0, x1, eaveY, thick int, style RoofMaterial, trim MatID, seed int) {
	if style == RoofThatch {
		// Ragged straw fringe hanging below the eave.
		for x := x0 - 1; x <= x1+1; x++ {
			h := hash32(uint32(x), 3, uint32(seed+7))
			length := 2 + int(h%4)
			if h%9 == 0 {
				length = 1
			}
			if h%17 == 0 {
				continue
			}
			y0 := eaveY + 1
			if x == x0-1 || x == x1+1 {
				y0 = eaveY + 2
				length = 2
			}
			for i := 0; i < length; i++ {
				t := 2
				if i == 0 {
					t = 3
				} else if i == length-1 {
					t = 1
				}
				// slight drift right
				px := x + i/3
				p.set(px, y0+i, MatThatch, clampInt(t+(int(h>>4)%2-1), 0, 4))
			}
		}
		// Binding shadow line along the eave underside.
		for x := x0; x <= x1; x++ {
			if p.opaque(x, eaveY) {
				p.darken(x, eaveY, 1)
			}
		}
		return
	}
	// Timber/stone fascia board.
	for k := 0; k < thick; k++ {
		y := eaveY + 1 + k
		for x := x0 - 1; x <= x1+1; x++ {
			t := 2
			switch {
			case k == 0:
				t = 3
			case k == thick-1:
				t = 1
			}
			if p.hashAt(x/3, k, seed+13)&9 == 0 {
				t = clampInt(t-1, 0, 4)
			}
			p.set(x, y, trim, t)
		}
		p.ink(x0-1, y)
		p.ink(x1+1, y)
	}
	// Gutter line (iron / copper) below fascia with highlight + brackets.
	gutterMat := MatIron
	if style == RoofCopper {
		gutterMat = MatCopper
	}
	gy := eaveY + 1 + thick
	for x := x0 - 1; x <= x1+1; x++ {
		p.set(x, gy, gutterMat, 2)
		if p.hashAt(x, 0, seed+17)&3 == 0 {
			p.set(x, gy, gutterMat, 3)
		}
	}
	for x := x0 + 3; x <= x1-2; x += 11 {
		p.set(x, gy, gutterMat, 1)
		p.set(x+1, gy, gutterMat, 0)
	}
	// Rafter tails / corbels under the fascia.
	step := 8
	if trim == MatStone || trim == MatStoneTrim {
		step = 11
	}
	for x := x0 + 4; x <= x1-5; x += step {
		if trim == MatStone || trim == MatStoneTrim {
			p.fillRect(x, gy+1, 3, 3, trim, 2)
			p.set(x, gy+1, trim, 3)
			p.set(x+2, gy+1, trim, 1)
			p.ink(x+3, gy+1)
			p.ink(x+3, gy+2)
			p.set(x, gy+3, MatInk, 0)
			continue
		}
		p.fillRect(x, gy+1, 4, 4, MatOak, 2)
		p.set(x, gy+1, MatOak, 3)
		p.set(x+1, gy+1, MatOak, 3)
		p.set(x+3, gy+1, MatOak, 1)
		p.set(x+3, gy+2, MatOak, 1)
		p.ink(x, gy+5)
		p.ink(x+1, gy+5)
		p.ink(x+2, gy+5)
		p.ink(x+3, gy+5)
		p.set(x, gy+2, MatOak, 2)
		p.set(x+10+0, gy+2, MatOak, 1)
	}
}

// paintRidgeCap renders the ridge tiles / lead strip / thatch roll.
func (p *paintBuf) paintRidgeCap(x0, x1, y int, style RoofMaterial, seed int) {
	if x1 < x0 {
		x0, x1 = x1, x0
	}
	mat := style.Mat()
	switch style {
	case RoofThatch:
		for x := x0 - 2; x <= x1+2; x++ {
			// rounded roll, 6px tall
			rows := []struct {
				dy int
				t  int
			}{{-3, 0}, {-2, 3}, {-1, 4}, {0, 3}, {1, 2}, {2, 1}, {3, 0}}
			for _, rr := range rows {
				t := rr.t
				if p.hashAt(x, rr.dy, seed+5)&7 == 0 {
					t = clampInt(t-1, 0, 4)
				}
				if rr.dy == -3 || rr.dy == 3 {
					p.ink(x, y+rr.dy)
				} else {
					p.set(x, y+rr.dy, MatThatch, t)
				}
			}
			// straw highlights
			if p.hashAt(x, 1, seed+9)&5 == 0 {
				p.set(x, y-1, MatThatch, 4)
			}
		}
		// Rope bindings every ~16px with knot pegs.
		for x := x0 + 6; x <= x1-4; x += 16 {
			for dy := -2; dy <= 2; dy++ {
				p.set(x, y+dy, MatOak, 2)
				p.set(x+1, y+dy, MatOak, 1)
			}
			p.set(x, y-2, MatOak, 3)
			p.set(x, y, MatBrass, 2)
			p.ink(x-1, y-2)
			p.ink(x+2, y-2)
			p.ink(x-1, y+2)
			p.ink(x+2, y+2)
		}
		return
	case RoofCopper, RoofSlate, RoofShingle:
		// Metal/lead ridge strip, 3px tall with seams.
		for x := x0 - 1; x <= x1+1; x++ {
			p.ink(x, y-2)
			p.set(x, y-1, mat, 4)
			p.set(x, y, mat, 3)
			p.set(x, y+1, mat, 1)
			p.ink(x, y+2)
		}
		for x := x0 + 3; x <= x1-2; x += 8 {
			p.set(x, y-1, mat, 2)
			p.set(x, y, mat, 2)
		}
		p.ink(x0-1, y-2)
		p.ink(x0-1, y-1)
		p.ink(x0-1, y)
		p.ink(x0-1, y+1)
		p.ink(x0-1, y+2)
		p.ink(x1+1, y-2)
		p.ink(x1+1, y-1)
		p.ink(x1+1, y)
		p.ink(x1+1, y+1)
		p.ink(x1+1, y+2)
		return
	default: // ClayTile barrel ridge tiles
		for x := x0 - 2; x <= x1+2; x++ {
			p.ink(x, y-3)
			p.set(x, y-2, mat, 4)
			p.set(x, y-1, mat, 3)
			p.set(x, y, mat, 2)
			p.set(x, y+1, mat, 1)
			p.ink(x, y+2)
		}
		// segment joints every 5px
		for x := x0; x <= x1; x += 5 {
			p.set(x, y-2, mat, 2)
			p.set(x, y-1, mat, 1)
			p.set(x, y, mat, 1)
			p.set(x+1, y-1, mat, 4)
		}
		p.ink(x0-2, y-3)
		p.ink(x1+2, y-3)
	}
}

// paintHipRidge draws a diagonal hip ridge seam in the roof material.
func (p *paintBuf) paintHipRidge(x0, y0, x1, y1 int, mat MatID) {
	dx, dy := float64(x1-x0), float64(y1-y0)
	l := math.Hypot(dx, dy)
	if l < 1 {
		return
	}
	nx, ny := -dy/l*1.4, dx/l*1.4
	pts := [][2]float64{
		{float64(x0) + nx, float64(y0) + ny},
		{float64(x1) + nx, float64(y1) + ny},
		{float64(x1) - nx, float64(y1) - ny},
		{float64(x0) - nx, float64(y0) - ny},
	}
	p.fillBevelPoly(pts, mat, 2)
}

// paintVergeBoard draws a barge/verge board along a sloped roof edge.
func (p *paintBuf) paintVergeBoard(ax, ay, bx, by, width int, mat MatID) {
	dx, dy := float64(bx-ax), float64(by-ay)
	l := math.Hypot(dx, dy)
	if l < 1 {
		return
	}
	// Choose outward normal (pointing up/left for left slope, up/right right).
	nx, ny := -dy/l, dx/l
	if ny > 0 {
		nx, ny = -nx, -ny
	}
	// push outward by 1px so the board sits on the roof edge
	ox, oy := nx, ny
	pts := [][2]float64{
		{float64(ax) + ox, float64(ay) + oy},
		{float64(bx) + ox, float64(by) + oy},
		{float64(bx) + ox + nx*float64(width), float64(by) + oy + ny*float64(width)},
		{float64(ax) + ox + nx*float64(width), float64(ay) + oy + ny*float64(width)},
	}
	p.fillBevelPoly(pts, mat, 2)
}

// paintBargePair draws matching bargeboards along both slopes of a gable
// from apex (cx,apexY) to the left/right eave corners. skip if apex==eave.
func (p *paintBuf) paintBargePair(cx, apexY, lx, ly, rx, ry, width int, mat MatID) {
	if width <= 0 || ly <= apexY {
		return
	}
	p.paintVergeBoard(cx, apexY, lx, ly, width, mat)
	p.paintVergeBoard(cx, apexY, rx, ry, width, mat)
	// Finial cap block on the apex.
	p.fillRect(cx-2, apexY-2, 5, 4, mat, 2)
	p.hLine(cx-2, cx+2, apexY-2, mat, 3)
	p.ink(cx-3, apexY-2)
	p.ink(cx+3, apexY-2)
	p.ink(cx-3, apexY+1)
	p.ink(cx+3, apexY+1)
}

// paintRidgeOrnament draws the roof ridge feature at (x,y).
func (p *paintBuf) paintRidgeOrnament(r RoofSpec, x, y, seed int) {
	switch r.Ridge {
	case RidgeFinial:
		p.paintFinial(x, y, 14, MatIron)
	case RidgeCross:
		p.paintCross(x, y-4)
	case RidgeWeathervane:
		p.paintWeathervane(x, y)
	case RidgeCresting:
		p.paintCresting(x-24, x+24, y-3)
	case RidgeCap, RidgeNone:
		// no extra ornament
	}
}

// paintFinial paints an iron finial spire with a brass ball.
func (p *paintBuf) paintFinial(x, y, h int, mat MatID) {
	// base collar
	p.fillRect(x-3, y-4, 7, 4, mat, 2)
	p.hLine(x-3, x+3, y-4, mat, 3)
	p.ink(x-4, y-4)
	p.ink(x+4, y-4)
	p.ink(x-3, y)
	p.ink(x+3, y)
	// pole
	for yy := y - h; yy < y-4; yy++ {
		p.set(x, yy, mat, 3)
		p.set(x+1, yy, mat, 1)
	}
	p.ink(x-1, y-h)
	p.ink(x+2, y-4)
	p.ink(x-1, y-h+1)
	// ball
	by := y - h - 3
	p.disc(x, by, 3, mat, 2)
	p.ink(x, by-4)
	p.ink(x-4, by)
	p.ink(x+4, by)
	p.ink(x-3, by-3)
	p.ink(x+3, by-3)
	p.ink(x-3, by+3)
	p.ink(x+3, by+3)
	p.ink(x, by+4)
	p.set(x-1, by-2, mat, 4)
	p.set(x, by-2, MatBrass, 4)
	p.set(x-2, by-1, MatBrass, 3)
	p.set(x+2, by+1, mat, 0)
	// tip
	p.set(x, by-5, mat, 3)
	p.ink(x, by-6)
}

// paintCross paints a brass gable cross.
func (p *paintBuf) paintCross(x, y int) {
	const h = 15
	p.fillRect(x-1, y-h, 3, h, MatBrass, 2)
	p.vLine(x-1, y-h, y-1, MatBrass, 3)
	p.vLine(x+1, y-h, y-1, MatBrass, 1)
	p.fillRect(x-5, y-h+4, 11, 3, MatBrass, 2)
	p.hLine(x-5, x+5, y-h+4, MatBrass, 3)
	p.hLine(x-5, x+5, y-h+6, MatBrass, 1)
	// ink outline
	p.ink(x, y-h-1)
	p.ink(x-2, y-h)
	p.ink(x+2, y-h)
	p.ink(x-6, y-h+4)
	p.ink(x+6, y-h+4)
	p.ink(x-6, y-h+6)
	p.ink(x+6, y-h+6)
	p.ink(x-2, y-h+7)
	p.ink(x+2, y-h+7)
	p.ink(x-2, y)
	p.ink(x+2, y)
	p.ink(x-1, y-h+3)
	p.ink(x+1, y-h+3)
	// highlight nub
	p.set(x, y-h+2, MatBrass, 4)
	p.set(x-4, y-h+4, MatBrass, 4)
}

// paintWeathervane paints an iron weathervane with a brass rooster head.
func (p *paintBuf) paintWeathervane(x, y int) {
	// pole
	for yy := y - 22; yy < y; yy++ {
		p.set(x, yy, MatIron, 2)
		p.set(x+1, yy, MatIron, 0)
	}
	p.ink(x-1, y-22)
	p.ink(x+2, y-22)
	// arrow bar at top
	for xx := x - 7; xx <= x+8; xx++ {
		p.set(xx, y-20, MatIron, 3)
		p.set(xx, y-19, MatIron, 1)
		p.ink(xx, y-21)
		p.ink(xx, y-18)
	}
	// arrow head right
	p.ink(x+9, y-20)
	p.ink(x+10, y-20)
	p.set(x+8, y-21, MatIron, 3)
	p.set(x+8, y-18, MatIron, 3)
	p.ink(x+9, y-21)
	p.ink(x+9, y-18)
	// tail left
	p.ink(x-8, y-20)
	p.ink(x-9, y-20)
	p.ink(x-9, y-21)
	p.ink(x-9, y-18)
	// rooster silhouette on top (brass)
	p.fillRect(x-2, y-25, 5, 3, MatBrass, 3)
	p.set(x-3, y-24, MatBrass, 2)
	p.set(x+3, y-26, MatBrass, 4)
	p.set(x+3, y-25, MatBrass, 3)
	p.set(x-3, y-27, MatBrass, 2)
	p.set(x-4, y-28, MatBrass, 3)
	p.set(x-2, y-28, MatBrass, 2)
	p.ink(x-5, y-29)
	p.ink(x-4, y-27)
	p.ink(x+4, y-26)
	p.ink(x+3, y-24)
	p.ink(x-3, y-25)
	p.ink(x+2, y-28)
	p.set(x, y-24, MatBrass, 4)
}

// paintCresting paints ornate iron ridge cresting spikes.
func (p *paintBuf) paintCresting(x0, x1, y int) {
	if x1 < x0 {
		return
	}
	// base rail
	for x := x0; x <= x1; x++ {
		p.set(x, y+2, MatIron, 1)
		p.set(x, y+3, MatIron, 0)
	}
	p.ink(x0-1, y+2)
	p.ink(x1+1, y+2)
	for x := x0 + 2; x <= x1-2; x += 4 {
		p.set(x, y+1, MatIron, 3)
		p.set(x, y, MatIron, 3)
		p.set(x, y-1, MatBrass, 3)
		p.set(x, y-2, MatBrass, 4)
		p.set(x+1, y, MatIron, 0)
		p.set(x+1, y+1, MatIron, 1)
		p.ink(x-1, y-1)
		p.ink(x+2, y-1)
		p.ink(x-1, y)
		p.ink(x+2, y)
		p.ink(x, y-3)
	}
}

// fillWallPoly paints a wall-material polygon (gable triangles, buttresses)
// with a material-appropriate texture.
func (p *paintBuf) fillWallPoly(pts [][2]float64, mat MatID, seed int) {
	p.iteratePoly(pts, func(x, y int) {
		switch mat {
		case MatBrick:
			cy := floorDiv(y, 5)
			ly := y - cy*5
			off := 0
			if cy&1 == 1 {
				off = 5
			}
			lx := (x + off + 110) % 11
			if ly == 0 || lx == 0 {
				p.set(x, y, MatBrick, 0)
				return
			}
			t := 2
			switch p.hashAt(x/11, cy, seed)%7 {
			case 0:
				t = 1
			case 1, 2:
				t = 3
			}
			if ly == 1 {
				t++
			}
			if ly == 4 {
				t--
			}
			p.set(x, y, MatBrick, clampInt(t, 0, 4))
		case MatPlaster:
			t := 3
			if p.hashAt(x/4, y/4, seed+3)%9 < 2 && Bayer4(x, y) < 9 {
				t = 2
			}
			p.set(x, y, MatPlaster, t)
		default:
			cy := floorDiv(y, 8)
			ly := y - cy*8
			off := 0
			if cy&1 == 1 {
				off = 8
			}
			lx := (x + off + 200) % 17
			if ly == 0 || lx == 0 || lx == 16 {
				p.set(x, y, MatStone, 0)
				return
			}
			t := 2
			switch p.hashAt(x/17, cy, seed)%5 {
			case 0:
				t = 3
			case 1:
				t = 1
			}
			if ly == 1 || lx == 1 {
				t++
			}
			if ly == 7 || lx == 15 {
				t--
			}
			p.set(x, y, MatStone, clampInt(t, 0, 4))
		}
	})
}

// paintShedRoof renders a lean-to / shed roof band (wing, porch, annex).
func (p *paintBuf) paintShedRoof(s *ShedSpec, style RoofMaterial, seed int) {
	if s == nil || s.X1 <= s.X0 {
		return
	}
	band := s.Band
	if band <= 0 {
		band = 9
	}
	mat := style.Mat()
	width := float64(s.X1 - s.X0)
	minY := minInt(s.HighY, s.LowY)
	maxY := maxInt(s.HighY, s.LowY)
	span := float64(maxInt(1, maxY-minY))
	for x := s.X0; x <= s.X1; x++ {
		t := float64(x-s.X0) / width
		var topY float64
		if s.HighLeft {
			topY = float64(s.HighY) + (float64(s.LowY)-float64(s.HighY))*t
		} else {
			topY = float64(s.LowY) + (float64(s.HighY)-float64(s.LowY))*t
		}
		ty := int(math.Round(topY))
		// column mood: light on top-left
		base := 3.0 - 0.55*float64(ty-minY)/span - 0.35*t
		if s.HighLeft {
			base = 3.0 - 0.55*float64(ty-minY)/span - 0.35*(1-t)
		}
		for dy := 0; dy < band; dy++ {
			y := ty + dy
			delta, moss := roofTexDelta(style, x, y, ty, seed)
			if moss {
				p.set(x, y, MatMoss, 2)
				continue
			}
			tone := int(math.Round(base-0.55*float64(dy)/float64(band))) + delta
			if dy == 0 {
				tone++
			}
			if dy == band-1 {
				tone--
			}
			p.set(x, y, mat, clampInt(tone, 0, 4))
		}
		if style == RoofThatch {
			// ragged lower edge strands
			h := hash32(uint32(x), 7, uint32(seed+3))
			l := 2 + int(h%3)
			for i := 0; i < l; i++ {
				p.set(x+(i/3), ty+band+i, MatThatch, clampInt(2-int(h%2), 0, 4))
			}
		} else {
			// eave shadow/fascia line 2px
			p.set(x, ty+band, MatOak, 2)
			p.set(x, ty+band+1, MatOak, 0)
			p.ink(x, ty+band+2)
		}
		// slope top edge highlight + ink
		p.lighten(x, ty, 1)
		p.ink(x, ty-1)
	}
	// end caps
	for x := s.X0; x <= s.X0; x++ {
		for y := 0; y < p.h; y++ {
			// ink left/right edge columns within vertical extent of band
		}
	}
	tL := s.HighY
	tR := s.LowY
	if !s.HighLeft {
		tL, tR = s.LowY, s.HighY
	}
	ymin := minInt(tL, tR) - 1
	ymax := maxInt(tL, tR) + band + 3
	p.vLine(s.X0-1, maxInt(0, ymin), minInt(p.h-1, ymax), MatInk, 0)
	p.vLine(s.X1+1, maxInt(0, ymin), minInt(p.h-1, ymax), MatInk, 0)
	// AO under the sloped eave on the wall below
	for x := s.X0; x <= s.X1; x++ {
		t := float64(x-s.X0) / width
		var topY float64
		if s.HighLeft {
			topY = float64(s.HighY) + (float64(s.LowY)-float64(s.HighY))*t
		} else {
			topY = float64(s.LowY) + (float64(s.HighY)-float64(s.LowY))*t
		}
		ty := int(math.Round(topY)) + band + 3
		for d := 0; d < 5; d++ {
			p.darkenDither(x, ty+d, 0.8*(1-float64(d)/5))
		}
	}
}

// paintDormer renders a gabled or eyebrow dormer with cast shadow on the
// roof mask, wall infill, window stamp and its own roof + bargeboard.
func (p *paintBuf) paintDormer(d DormerSpec, style RoofMaterial, seed int, roofMask []bool) {
	if d.W < 10 {
		d.W = 10
	}
	if d.WallH <= 0 {
		d.WallH = 13
	}
	if d.RoofH <= 0 {
		d.RoofH = 15
	}
	x0 := d.X - d.W/2
	x1 := x0 + d.W - 1
	y1 := d.Y
	y0 := y1 - d.WallH
	apex := y0 - d.RoofH
	wallMat := d.WallMat
	if wallMat == 0 {
		wallMat = MatPlaster
	}
	barge := d.Barge
	if barge == 0 {
		barge = MatOak
	}
	// Cast shadow onto the roof plane (down-right from top-left light).
	xoff, yoff := 5, 4
	for ty := apex; ty <= y1+3; ty++ {
		for tx := x0 - 2; tx <= x1+3; tx++ {
			sx, sy := tx-xoff, ty-yoff
			if sx < 0 || sy < 0 || sx >= p.w || sy >= p.h || !roofMask[sy*p.w+sx] {
				continue
			}
			p.darken(tx, ty, 1)
		}
	}
	if d.Kind == DormerEyebrow {
		// Curved eyebrow roof arch over a low window set in a small plaster
		// cheek wall. The arch has a lit crown, ink outline, dark lip and AO.
		cy := y0 + 2
		ex0, ex1 := x0-3, x1+3
		// wall cheeks
		top := cy + 3
		p.fillWall(x0, top, x1+1, y1+1, wallMat, seed+11)
		for yy := top; yy <= y1; yy++ {
			p.ink(x0-1, yy)
			p.ink(x1+1, yy)
		}
		for x := x0 - 1; x <= x1+1; x++ {
			p.ink(x, y1)
		}
		// arch roof
		for x := ex0; x <= ex1; x++ {
			dx := float64(x-d.X) / float64(d.W/2+3)
			arc := int(math.Round(math.Sqrt(math.Max(0, 1-dx*dx)) * float64(d.RoofH+4)))
			if arc < 2 {
				arc = 2
			}
			aTop := cy - arc
			for y := aTop; y <= cy+1; y++ {
				if y < 0 {
					continue
				}
				delta, _ := roofTexDelta(style, x, y, apex, seed+3)
				tone := 2
				switch {
				case y == aTop:
					tone = 3
				case y == aTop+1:
					tone = 3
				case y == cy:
					tone = 2
				case y >= cy+1:
					tone = 1
				}
				p.set(x, y, style.Mat(), clampInt(tone+delta, 0, 4))
			}
			p.ink(x, maxInt(0, aTop-1))
			p.ink(x, cy+2)
		}
		// shadow under the eyebrow lip on the cheek wall
		for x := x0; x <= x1; x++ {
			p.darken(x, cy+3, 2)
			p.darken(x, cy+4, 1)
		}
		// window
		winStamp := d.Window.Stamp
		if winStamp == "" {
			winStamp = "win_attic"
		}
		sw, sh := stampSizeByName(winStamp)
		if sw > 0 && sw <= d.W+2 {
			o := d.Window
			o.Record = true
			p.placeWindow(d.X, y1-sh+1, o)
		}
		return
	}
	// Gabled dormer: wall infill.
	p.fillWall(x0, y0, x1+1, y1+1, wallMat, seed+d.X*13)
	// Frame edges.
	for y := y0; y <= y1; y++ {
		p.ink(x0, y)
		p.ink(x1, y)
	}
	// subtle AO under the dormer miniature roof
	for x := x0; x <= x1; x++ {
		p.darken(x, y0, 1)
		p.darken(x, y0+1, 1)
	}
	// Window inside wall (centered).
	winStamp := d.Window.Stamp
	if winStamp == "" {
		winStamp = "win_attic"
	}
	sw, sh := stampSizeByName(winStamp)
	if sw > 0 && sw <= d.W+2 && sh <= d.WallH+2 {
		o := d.Window
		o.Record = true
		p.placeWindow(d.X, y1-sh+1, o)
	}
	// Mini roof triangle, wider than wall by 2px overhang.
	ex0, ex1 := x0-2, x1+2
	eaveY := y0 + 1
	rows := triangleRows(d.X, (ex1-ex0)/2, apex, eaveY)
	base := func(x, y int) float64 {
		ty := float64(y-apex) / float64(maxInt(1, eaveY-apex))
		tx := float64(x-ex0) / float64(maxInt(1, ex1-ex0))
		return 3.2 - 1.0*ty - 0.4*tx
	}
	p.roofRows(rows, style, seed+7, apex, base)
	// ridge pixel cap
	for x := d.X - 1; x <= d.X+1; x++ {
		p.set(x, apex, style.Mat(), 4)
		p.ink(x, apex-1)
	}
	// Bargeboards along the two slopes.
	p.paintVergeBoard(d.X, apex, ex0, eaveY, 2, barge)
	p.paintVergeBoard(d.X, apex, ex1, eaveY, 2, barge)
	// Eave lip shadow.
	for x := ex0; x <= ex1; x++ {
		p.set(x, eaveY+1, barge, 1)
	}
}

// paintCrossGable renders a projecting front gable (roof + gable wall +
// window + bargeboards) onto an existing main roof.
func (p *paintBuf) paintCrossGable(c CrossGableSpec, style RoofMaterial, seed int) {
	cx := (c.X0 + c.X1) / 2
	halfW := (c.X1 - c.X0) / 2
	if halfW < 8 {
		halfW = 8
	}
	if c.WallTopY <= c.ApexY {
		c.WallTopY = c.ApexY + 14
	}
	if c.BaseY <= c.WallTopY {
		c.BaseY = c.WallTopY + 14
	}
	if c.BaseY >= p.h-2 {
		c.BaseY = p.h - 3
	}
	wallMat := c.WallMat
	if wallMat == 0 {
		wallMat = MatPlaster
	}
	barge := c.Barge
	if barge == 0 {
		barge = MatOak
	}
	// Cast shadow of gable onto whatever is behind (main roof + wall).
	shadowMask := make([]bool, p.w*p.h)
	for y := c.ApexY; y <= c.BaseY; y++ {
		t := float64(y-c.ApexY) / float64(maxInt(1, c.BaseY-c.ApexY))
		hw := int(math.Round(float64(halfW+2) * math.Min(1, t*1.4)))
		for x := cx - hw; x <= cx+hw; x++ {
			if x >= 0 && x < p.w && y >= 0 {
				shadowMask[y*p.w+x] = true
			}
		}
	}
	p.castShadow(shadowMask, 7, 5, 1)

	// Gable wall: rectangle (X0+3..X1-3, WallTopY..BaseY) + triangle peak up
	// to just below the roof apex.
	iw := maxInt(3, halfW-4)
	wx0, wx1 := cx-iw, cx+iw
	p.fillWall(wx0, c.WallTopY, wx1+1, c.BaseY+1, wallMat, seed+cx)
	// gable triangle fill
	peakY := c.ApexY + 5
	tri := [][2]float64{
		{float64(wx0), float64(c.WallTopY)},
		{float64(cx), float64(peakY)},
		{float64(wx1 + 1), float64(c.WallTopY)},
	}
	p.fillWallPoly(tri, wallMat, seed+cx+11)
	// Ink edges of the gable wall.
	for y := c.WallTopY; y <= c.BaseY; y++ {
		p.ink(wx0-1, y)
		p.ink(wx1+1, y)
	}
	for x := wx0 - 1; x <= wx1+1; x++ {
		p.ink(x, c.BaseY)
	}
	// Timber frame on plaster cross gable for a tudor look.
	if wallMat == MatPlaster {
		// gable tie beam + king post + diagonal braces
		p.paintBeamH(wx0, wx1+1, c.WallTopY+1, 4)
		midY := (c.WallTopY + c.BaseY) / 2
		p.paintBeamV(cx-2, peakY+2, c.WallTopY+1, 4)
		p.kneeBrace(wx0+2, c.WallTopY+3, cx-2, peakY+5, 3)
		p.kneeBrace(wx1-2, c.WallTopY+3, cx+2, peakY+5, 3)
		for _, px := range []int{wx0, wx1 - 4} {
			p.paintBeamV(px, c.WallTopY+1, c.BaseY, 4)
		}
		if c.BaseY-midY > 12 {
			p.paintBeamH(wx0, wx1+1, midY, 3)
		}
	}
	// Window in the gable wall.
	wstamp := c.Window.Stamp
	if wstamp == "" {
		wstamp = "win_timber"
	}
	sw, sh := stampSizeByName(wstamp)
	if sw > 0 && sw <= 2*iw+4 {
		wy := c.WallTopY + 5
		if wy+sh > c.BaseY {
			wy = c.BaseY - sh
		}
		o := c.Window
		o.Record = true
		p.placeWindow(cx, maxInt(c.ApexY+3, wy), o)
	}
	// Cross-gable roof triangle.
	eaveY := c.WallTopY
	ex0, ex1 := c.X0-2, c.X1+2
	rows := triangleRows(cx, (ex1-ex0)/2, c.ApexY, eaveY)
	base := func(x, y int) float64 {
		ty := float64(y-c.ApexY) / float64(maxInt(1, eaveY-c.ApexY))
		tx := float64(x-ex0) / float64(maxInt(1, ex1-ex0))
		return 3.25 - 1.0*ty - 0.45*tx
	}
	p.roofRows(rows, style, seed+cx+3, c.ApexY, base)
	// ridge cap + highlight
	cxr := cx
	for x := cxr - 1; x <= cxr+1; x++ {
		p.set(x, c.ApexY, style.Mat(), 4)
		p.ink(x, c.ApexY-1)
	}
	// Eave board + shadow line across the gable base.
	for x := ex0; x <= ex1; x++ {
		p.set(x, eaveY+1, barge, 1)
		p.ink(x, eaveY+2)
	}
	// Bargeboards.
	p.paintVergeBoard(cx, c.ApexY, ex0, eaveY, 3, barge)
	p.paintVergeBoard(cx, c.ApexY, ex1, eaveY, 3, barge)
	p.fillRect(cx-2, c.ApexY-2, 5, 3, barge, 2)
	p.hLine(cx-2, cx+2, c.ApexY-2, barge, 3)
	p.ink(cx-3, c.ApexY-2)
	p.ink(cx+3, c.ApexY-2)
	p.ink(cx-3, c.ApexY)
	p.ink(cx+3, c.ApexY)
}

// paintSteppedGable overlays the Flemish crow-stepped parapet on a gable
// roof, with brick/stone steps, dressed caps and a finial.
func (p *paintBuf) paintSteppedGable(r RoofSpec, rows []rowSpan, mask []bool, seed int) {
	cx := (r.X0 + r.X1) / 2
	steps := r.Steps
	if steps <= 0 {
		steps = 6
	}
	parapet := r.Parapet
	if parapet == 0 {
		parapet = MatBrick
	}
	stepH := float64(r.EaveY-r.RidgeY) / float64(steps)
	stepW := float64(cx-r.X0-6) / float64(steps)
	if stepW < 5 {
		stepW = 5
	}
	thick := 8
	for side := 0; side < 2; side++ {
		for i := 0; i < steps; i++ {
			yBot := r.EaveY + 1 - int(math.Round(float64(i)*stepH))
			yTop := r.EaveY + 1 - int(math.Round(float64(i+1)*stepH))
			if i == steps-1 {
				yTop = r.RidgeY
			}
			var bx0, bx1 int
			outer := int(math.Round(float64(r.X0) + float64(i)*stepW))
			if side == 0 {
				bx0, bx1 = outer, outer+thick
			} else {
				outer = int(math.Round(float64(r.X1) - float64(i)*stepW))
				bx0, bx1 = outer-thick, outer
			}
			// Wall infill with texture.
			p.fillWall(bx0, yTop, bx1+1, yBot+1, parapet, seed+i*7+side*31)
			// Darken outer flank for cylindrical/perspective shading.
			for y := yTop; y < yBot; y++ {
				if side == 0 {
					p.lighten(bx0, y, 1)
					p.darken(bx1, y, 2)
					p.ink(bx1+1, y)
				} else {
					p.darken(bx0, y, 1)
					p.darken(bx1, y, 2)
					p.ink(bx0-1, y)
				}
			}
			// Ink bottom step shadow line and AO on roof inside.
			for x := bx0; x <= bx1; x++ {
				p.ink(x, yBot)
			}
			// Stone cap slab sitting on the step top.
			capX0, capX1 := bx0-1, bx1+1
			p.hLine(capX0, capX1, yTop-1, MatStoneTrim, 4)
			p.hLine(capX0, capX1, yTop, MatStoneTrim, 2)
			p.ink(capX0-1, yTop-1)
			p.ink(capX1+1, yTop-1)
			p.ink(capX0, yTop+1)
			p.ink(capX1, yTop+1)
			// AO inside the parapet on the tiled roof.
			if side == 0 {
				for d := 1; d <= 4; d++ {
					for y := yTop + 2; y < yBot; y++ {
						p.darkenDither(bx1+d, y, 0.7*(1-float64(d)/5))
					}
				}
			} else {
				for d := 1; d <= 4; d++ {
					for y := yTop + 2; y < yBot; y++ {
						p.darkenDither(bx0-d, y, 0.7*(1-float64(d)/5))
					}
				}
			}
		}
	}
	// Apex cap / finial covering the small gap between the top steps.
	p.fillRect(cx-4, r.RidgeY-3, 9, 5, MatStoneTrim, 2)
	p.hLine(cx-4, cx+4, r.RidgeY-3, MatStoneTrim, 4)
	p.ink(cx-5, r.RidgeY-3)
	p.ink(cx+5, r.RidgeY-3)
	p.ink(cx-4, r.RidgeY+2)
	p.ink(cx+4, r.RidgeY+2)
	for x := cx - 4; x <= cx + 4; x++ {
		p.ink(x, r.RidgeY+1)
	}
	// Finial ornament.
	p.paintRidgeOrnament(r, cx, r.RidgeY-3, seed)
}
