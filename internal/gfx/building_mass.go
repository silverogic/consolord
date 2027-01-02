package gfx

import "math"

// Mass grammar types (R0) and shared architectural helpers (R1) used by the
// curated cottage/tavern/chapel prototype designs.

// Wing side constants.
const (
	WingLeft  = -1
	WingRight = 1
)

// WingSpec describes a side annex attached to a main facade.
type WingSpec struct {
	Side     int
	X0, X1   int // canvas extents of the wing facade
	TopY     int
	GroundY  int
	WallMat  MatID
	Roof     RoofSpec
	Door     bool
	Windows  []winSlot
	PlinthH  int
	QuoinsAI bool
}

// PorchKind selects a porch silhouette.
type PorchKind int

const (
	PorchNone PorchKind = iota
	PorchGable
	PorchShed
)

// PorchSpec describes an entry porch over the main doorway.
type PorchSpec struct {
	Kind      PorchKind
	X0, X1    int // post outer extents
	PostTopY  int
	WallAttY  int // shed roof wall attachment height
	ApexY     int // gable roof apex
	Window    windowOpts
	RecordWin bool
}

// TimberStyle selects a half-timber panel pattern.
type TimberStyle int

const (
	TimberNone TimberStyle = iota
	TimberGrid
	TimberKnee
	TimberCross
	TimberChevron
	TimberClose
)

// WindowLayout captures the facade window grid grammar.
type WindowLayout struct {
	Cols, Rows int
	Stamp      string
	Shutters   bool
	Planters   bool
}

// MaterialZone describes the wall material split by storey.
type MaterialZone struct {
	Ground MatID
	Upper  MatID
	Base   MatID
}

// MassSpec is the high-level mass grammar for a house/building variant
// (docs/HOUSE_QUALITY_PLAN.md §4.4). Prototype designs expand it into concrete
// pixel geometry; R2/R3 will use it for the remaining building types.
type MassSpec struct {
	Storeys    int
	Bays       int
	Wing       WingSpec
	HasWing    bool
	Porch      PorchSpec
	Jetty      bool
	JettyPx    int
	Dormers    []DormerSpec
	Chimneys   []ChimneySpec
	WindowGrid WindowLayout
	Materials  MaterialZone
	PlinthH    int
	Roof       RoofSpec
	Seed       int
}

// ---------------------------------------------------------------------------
// Shared helpers
// ---------------------------------------------------------------------------

// winSlot is a concrete window placement.
type winSlot struct {
	X, Y int
	Opts windowOpts
}

// paintPlinth renders the stone base course: coursed ashlar with a lit cap
// row, darker contact rows and optional corner quoins.
func (p *paintBuf) paintPlinth(x0, x1, topY, botY int, mat MatID, seed int, quoins bool) {
	if mat == 0 {
		mat = MatStone
	}
	if botY < topY {
		return
	}
	p.fillAshlar(x0, topY, x1+1, botY+1, mat, seed, 8, 15, 1)
	// Dressed cap course.
	p.hLine(x0, x1, topY, MatStoneTrim, 3)
	p.hLine(x0, x1, topY+1, MatStoneTrim, 2)
	for x := x0; x <= x1; x++ {
		if p.hashAt(x/4, 0, seed+3)&3 == 0 {
			p.px(x, topY, MatStoneTrim, 4)
		}
		p.ink(x, topY-1)
	}
	p.ink(x0-1, topY)
	p.ink(x1+1, topY)
	// Contact shadow rows at the bottom.
	for x := x0; x <= x1; x++ {
		p.darken(x, botY, 2)
		p.darken(x, botY-1, 1)
	}
	if quoins {
		p.paintQuoins(x0, topY+2, x1-x0+1, botY-topY-1)
	}
}

// paintTimberFrame draws half-timber framing inside the wall rectangle.
// postsX lists post left edges; railsY lists extra horizontal rail top rows.
// The top/bottom plates are always drawn at y0 and y1-3.
func (p *paintBuf) paintTimberFrame(x0, x1, y0, y1 int, postsX, railsY []int, brace int, seed int) {
	if x1-x0 < 12 || y1-y0 < 12 {
		return
	}
	// Build sorted rail list: top plate, extra rails, bottom plate.
	type rail struct{ y, h int }
	rails := []rail{{y0, 4}}
	for _, ry := range railsY {
		if ry > y0+5 && ry < y1-6 {
			rails = append(rails, rail{ry, 4})
		}
	}
	rails = append(rails, rail{y1 - 3, 4})
	// Panel boundaries: posts list sorted.
	posts := append([]int(nil), postsX...)
	for i := 1; i < len(posts); i++ {
		for j := i; j > 0 && posts[j] < posts[j-1]; j-- {
			posts[j], posts[j-1] = posts[j-1], posts[j]
		}
	}
	if len(posts) == 0 {
		posts = []int{x0 + 1, x1 - 4}
	}
	// Braces (drawn first, then posts/rails over the joints).
	if brace != 0 {
		for ri := 0; ri+1 < len(rails); ri++ {
			topY := rails[ri].y + rails[ri].h
			botY := rails[ri+1].y
			bayH := botY - topY
			if bayH < 10 {
				continue
			}
			for pi := 0; pi+1 < len(posts); pi++ {
				pl := posts[pi] + 4
				pr := posts[pi+1]
				bayW := pr - pl
				if bayW < 12 {
					continue
				}
				switch brace {
				case 1: // knee braces
					bl := minInt(11, minInt(bayW/3, bayH-6))
					if bl < 4 {
						continue
					}
					p.kneeBrace(pl, topY+bl+1, pl+bl, topY+1, 3)
					p.kneeBrace(pr-1, topY+bl+1, pr-1-bl, topY+1, 3)
					p.kneeBrace(pl, botY-bl-1, pl+bl, botY-1, 3)
					p.kneeBrace(pr-1, botY-bl-1, pr-1-bl, botY-1, 3)
				case 2: // full X + side diagonals
					if bayW >= 16 && bayH >= 14 {
						p.kneeBrace(pl+1, topY+1, pr-1, botY-1, 3)
						p.kneeBrace(pr-1, topY+1, pl+1, botY-1, 3)
					}
				case 3: // chevron / V braces
					midX := (pl + pr) / 2
					midY := topY + bayH/2
					p.kneeBrace(pl+1, botY-2, midX, midY, 3)
					p.kneeBrace(pr-1, botY-2, midX, midY, 3)
					if bayH > 24 {
						p.kneeBrace(pl+1, topY+1, midX, midY, 3)
						p.kneeBrace(pr-1, topY+1, midX, midY, 3)
					}
				case 4: // alternating diagonal slashes
					if (pi+ri)&1 == 0 {
						p.kneeBrace(pl+1, topY+1, pr-1, botY-1, 3)
					} else {
						p.kneeBrace(pr-1, topY+1, pl+1, botY-1, 3)
					}
				}
			}
		}
	}
	// Vertical posts.
	for _, px := range posts {
		p.paintBeamV(px, y0, y1, 4)
	}
	// Horizontal rails.
	for _, r := range rails {
		p.paintBeamH(x0, x1+1, r.y, r.h)
	}
}

// autoPosts generates evenly spaced post positions between x0+1 and x1-4.
func autoPosts(x0, x1, spacing int) []int {
	if spacing < 12 {
		spacing = 12
	}
	out := []int{x0 + 1, x1 - 4}
	inner := x1 - 4 - (x0 + 1)
	n := inner / spacing
	if n < 0 {
		n = 0
	}
	for i := 1; i <= n; i++ {
		px := x0 + 1 + inner*i/(n+1) - 2
		if px > x0+4 && px < x1-8 {
			out = append(out, px)
		}
	}
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && out[j] < out[j-1]; j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	return out
}

// paintWindows paints a list of window slots.
func (p *paintBuf) paintWindows(slots []winSlot) {
	for _, w := range slots {
		p.placeWindow(w.X, w.Y, w.Opts)
	}
}

// placeProp stamps a foreground prop with its bottom resting on baseY and a
// dithered cast shadow to the right on any opaque surface behind it.
func (p *paintBuf) placeProp(name string, x, baseY int, flip bool) (int, int) {
	w, h := stampSizeByName(name)
	if w == 0 {
		return 0, 0
	}
	y := baseY - h + 1
	// Cast shadow onto wall/plinth behind the prop (down-right).
	for yy := y; yy <= y+h; yy++ {
		for xx := x; xx < x+w; xx++ {
			if p.opaque(xx+3, yy+1) && !p.opaque(xx, yy) {
				p.darkenDither(xx+3, yy+1, 0.75)
			}
		}
	}
	p.stamp(name, x, y, flip)
	return w, h
}

// paintHangingSign draws an oak bracket arm with a brace, chains and the
// painted sign-board stamp; records the sign glow anchor.
func (p *paintBuf) paintHangingSign(x, y, wallX int, record bool) {
	// board is 14x11 at (x+1, y+4)
	const boardW, boardH = 14, 11
	armY := y + 2
	// arm from wall to just past the board
	ax0, ax1 := wallX, x+boardW+2
	if ax0 > ax1 {
		ax0, ax1 = ax1, ax0
	}
	p.paintBeamH(ax0, ax1+1, armY, 3)
	// diagonal brace from wall lower up to arm
	if wallX < x {
		p.kneeBrace(wallX+2, armY+14, x+7, armY+2, 3)
	} else {
		p.kneeBrace(wallX-2, armY+14, x+boardW-7, armY+2, 3)
	}
	// iron chains
	for _, cx := range []int{x + 3, x + boardW - 4} {
		for yy := armY + 3; yy < y+4; yy++ {
			p.set(cx, yy, MatIron, 2)
			if yy&1 == 0 {
				p.set(cx, yy, MatIron, 1)
			}
		}
		p.ink(cx-1, armY+3)
	}
	// board
	p.placeProp("sign_board", x+1, y+4+boardH-1, false)
	// little hanging hook finial
	p.set(x+2, armY-1, MatBrass, 2)
	p.set(x+boardW-3, armY-1, MatBrass, 2)
	if record {
		p.sign = &WindowPoint{
			U: float64(x+1+boardW/2) / float64(p.w),
			V: float64(y + 4 + boardH/2) / float64(p.h),
			W: float64(boardW) / float64(p.w),
			H: float64(boardH) / float64(p.h),
		}
	}
	// AO under the sign on the wall.
	for yy := y + 4 + boardH; yy < y+4+boardH+3; yy++ {
		for xx := x; xx < x+boardW+2; xx++ {
			p.darkenDither(xx, yy, 0.7)
		}
	}
}

// paintWallLantern hangs a small iron/brass lantern from a wall bracket.
func (p *paintBuf) paintWallLantern(x, y int) {
	// bracket arm
	p.hLine(x, x+5, y, MatIron, 1)
	p.set(x, y, MatIron, 3)
	p.set(x+1, y, MatIron, 2)
	// lantern body below the arm
	p.stamp("lantern", x+1, y+1, false)
	// glow halo on wall behind
	for dy := 2; dy < 8; dy++ {
		for dx := -2; dx < 4; dx++ {
			p.darkenDither(x+1+dx-2, y+dy, 0.0) // keep deterministic no-op
		}
	}
}

// paintIvy places ivy stamps climbing a wall corner.
func (p *paintBuf) paintIvy(x, y int, flip bool) {
	p.stamp("ivy", x, y, flip)
}

// paintStoneBand paints a dressed string course (2px) with a shadow line.
func (p *paintBuf) paintStoneBand(x0, x1, y int) {
	for x := x0; x <= x1; x++ {
		p.set(x, y, MatStoneTrim, 3)
		p.set(x, y+1, MatStoneTrim, 2)
		p.set(x, y+2, MatStoneTrim, 1)
		if p.hashAt(x/5, 0, 9)&5 == 0 {
			p.set(x, y, MatStoneTrim, 4)
		}
	}
	p.hLine(x0, x1, y-1, MatInk, 0)
	for x := x0; x <= x1; x++ {
		p.darkenDither(x, y+3, 0.85)
		p.darkenDither(x, y+4, 0.5)
	}
	// ink end caps
	p.ink(x0-1, y)
	p.ink(x0-1, y+1)
	p.ink(x0-1, y+2)
	p.ink(x1+1, y)
	p.ink(x1+1, y+1)
	p.ink(x1+1, y+2)
}

// paintButtress draws a stepped stone buttress with a sloped weather cap.
func (p *paintBuf) paintButtress(x, topY, botY, w int, seed int) {
	p.fillAshlar(x, topY+4, x+w, botY+1, MatStone, seed, 8, w+4, 2)
	// sloped cap
	p.poly([][2]float64{
		{float64(x - 1), float64(topY + 4)},
		{float64(x + 2), float64(topY)},
		{float64(x + w - 2), float64(topY)},
		{float64(x + w + 1), float64(topY + 4)},
	}, MatStoneTrim, 3)
	p.hLine(x+2, x+w-2, topY, MatStoneTrim, 4)
	p.hLine(x-1, x+w, topY+4, MatStoneTrim, 1)
	// edge ink + shading
	for y := topY; y <= botY; y++ {
		p.ink(x-1, y)
		p.ink(x+w, y)
	}
	p.ink(x+1, topY-1)
	p.ink(x+w-2, topY-1)
	p.ink(x-2, topY+4)
	p.ink(x+w+1, topY+4)
	for y := topY + 5; y <= botY; y++ {
		p.lighten(x, y, 1)
		p.darken(x+w-1, y, 1)
	}
	for x2 := x; x2 < x+w; x2++ {
		p.darken(x2, botY, 2)
	}
}

// paintBellcote draws a small stone bell-cote turret with a hanging bell
// and its own little gable roof, used on chapels.
func (p *paintBuf) paintBellcote(cx, baseY, w, h int, bellStamp bool, seed int) {
	x0 := cx - w/2
	// stone turret body with arched opening
	p.fillAshlar(x0, baseY-h, x0+w, baseY+1, MatStone, seed, 8, 12, 2)
	// arch opening
	ow := maxInt(5, w-10)
	sp := archSpec{cx: cx, topY: baseY - h + 5, botY: baseY - 3, ow: ow / 2, archH: 6, pointed: true}
	for y := sp.topY; y <= sp.botY; y++ {
		for x := cx - sp.ow; x <= cx+sp.ow; x++ {
			if sp.inside(x, y) {
				p.set(x, y, MatOak, 0)
			}
		}
	}
	// ink arch outline
	for y := sp.topY - 1; y <= sp.botY+1; y++ {
		for x := cx - sp.ow - 1; x <= cx+sp.ow+1; x++ {
			if sp.inside(x, y) {
				continue
			}
			if sp.inside(x-1, y) || sp.inside(x+1, y) || sp.inside(x, y-1) || sp.inside(x, y+1) {
				p.ink(x, y)
			}
		}
	}
	if bellStamp {
		bw, bh := stampSizeByName("bell")
		p.stamp("bell", cx-bw/2, baseY-h+8, false)
		_ = bh
	}
	// turret ink corners and cap
	for y := baseY - h; y <= baseY; y++ {
		p.ink(x0-1, y)
		p.ink(x0+w, y)
	}
	// gable cap
	apexY := baseY - h - 10
	rows := triangleRows(cx, w/2+3, apexY, baseY-h)
	base := func(x, y int) float64 {
		return 3.1 - 0.8*float64(y-apexY)/10 - 0.3*float64(x-(cx-w/2))/(float64(w)+2)
	}
	p.roofRows(rows, RoofSlate, seed, apexY, base)
	p.paintVergeBoard(cx, apexY, x0-3, baseY-h, 2, MatOak)
	p.paintVergeBoard(cx, apexY, x0+w+2, baseY-h, 2, MatOak)
	p.paintRidgeCap(cx-1, cx+1, apexY, RoofSlate, seed)
	// little cross on the tip
	p.paintCross(cx, apexY-1)
	// AO onto roof below
	for x := x0 - 2; x < x0+w+3; x++ {
		for d := 1; d < 5; d++ {
			p.darkenDither(x, baseY+d, 0.7*(1-float64(d)/5))
		}
	}
}

// paintSpire draws a narrow stone/bell tower spire with copper patina roof,
// lancet openings and cross finial.
func (p *paintBuf) paintSpire(cx, baseY, w, bodyH, spireH int, seed int) {
	x0 := cx - w/2
	// tower body stone
	p.fillAshlar(x0, baseY-bodyH, x0+w, baseY+1, MatStone, seed, 8, 14, 2)
	for y := baseY - bodyH; y <= baseY; y++ {
		p.ink(x0-1, y)
		p.ink(x0+w, y)
		p.lighten(x0, y, 1)
		p.darken(x0+w-1, y, 2)
		p.darken(x0+w-2, y, 1)
	}
	// belfry lancet openings
	sp := archSpec{cx: cx, topY: baseY - bodyH + 8, botY: baseY - bodyH + 26, ow: w/4, archH: 7, pointed: true}
	for y := sp.topY; y <= sp.botY; y++ {
		for x := cx - sp.ow; x <= cx+sp.ow; x++ {
			if sp.inside(x, y) {
				p.set(x, y, MatOak, 0)
				if x == cx {
					p.set(x, y, MatOak, 1)
				}
			}
		}
	}
	// stone coping ring at tower top
	p.hLine(x0-2, x0+w+1, baseY-bodyH, MatStoneTrim, 4)
	p.hLine(x0-2, x0+w+1, baseY-bodyH+1, MatStoneTrim, 2)
	p.ink(x0-3, baseY-bodyH)
	p.ink(x0+w+2, baseY-bodyH)
	p.ink(x0-3, baseY-bodyH+1)
	p.ink(x0+w+2, baseY-bodyH+1)
	// pyramid copper spire
	apexY := baseY - bodyH - 1 - spireH
	rows := triangleRows(cx, w/2+3, apexY, baseY-bodyH-1)
	base := func(x, y int) float64 {
		ty := float64(y-apexY) / float64(maxInt(1, baseY-bodyH-1-apexY))
		tx := float64(x-(cx-w/2-3)) / float64(w+6)
		return 3.2 - 0.9*ty - 0.5*tx
	}
	p.roofRows(rows, RoofCopper, seed+5, apexY, base)
	// hip seams
	p.paintHipRidge(cx, apexY, x0-3, baseY-bodyH-1, MatCopper)
	p.paintHipRidge(cx, apexY, x0+w+2, baseY-bodyH-1, MatCopper)
	// finial cross
	p.paintCross(cx, apexY)
}

// paintPinnacle draws a gothic stone corner pinnacle with a lit bevel and a
// brass-tipped spirelet.
func (p *paintBuf) paintPinnacle(cx, baseY, w, h int) {
	if w < 4 {
		w = 4
	}
	x0 := cx - w/2
	x1 := x0 + w - 1
	// shaft
	for y := baseY - h/2; y <= baseY; y++ {
		for x := x0; x <= x1; x++ {
			t := 2
			if x == x0 || x == x0+1 {
				t = 3
			} else if x == x1 || x == x1-1 {
				t = 1
			}
			if y%4 == 0 && (x == x0+1 || x == x0+2) {
				t = 2
			}
			p.set(x, y, MatStoneTrim, t)
		}
		p.ink(x0-1, y)
		p.ink(x1+1, y)
	}
	// shaft cap lip
	p.hLine(x0-1, x1+1, baseY-h/2-1, MatStoneTrim, 4)
	p.hLine(x0-1, x1+1, baseY-h/2, MatStoneTrim, 1)
	p.ink(x0-2, baseY-h/2-1)
	p.ink(x1+2, baseY-h/2-1)
	// pointed spirelet
	topY := baseY - h
	rows := triangleRows(cx, w/2+1, topY, baseY-h/2-2)
	for _, rs := range rows {
		for x := rs.l; x <= rs.r; x++ {
			tt := 3
			if x >= cx {
				tt = 2
			}
			if x == rs.l || x == rs.r {
				tt = 1
			}
			p.set(x, rs.y, MatStoneTrim, tt)
		}
	}
	// ink outline of spirelet
	for y := topY - 1; y <= baseY-h/2-2; y++ {
		if y < 0 {
			continue
		}
		// outline slanted sides
		t := float64(y-topY) / float64(maxInt(1, (baseY-h/2-2)-topY))
		hw := int(math.Round(float64(w/2+1) * t))
		p.ink(cx-hw-1, y)
		p.ink(cx+hw+1, y)
		if hw == 0 {
			p.ink(cx, y-1)
		}
	}
	// brass tip
	p.set(cx, topY-2, MatBrass, 3)
	p.set(cx, topY-1, MatBrass, 2)
	p.ink(cx-1, topY-2)
	p.ink(cx+1, topY-2)
	p.ink(cx, topY-3)
}

// paintClothBanner hangs a banner strip on a wall (colours via MatCloth).
func (p *paintBuf) paintBanner(x, y, w, h int) {
	p.fillRect(x, y, w, h, MatCloth, 2)
	for yy := y; yy < y+h; yy++ {
		for xx := x; xx < x+w; xx++ {
			t := 2
			if xx == x || yy == y {
				t = 3
			} else if xx == x+w-1 {
				t = 1
			}
			if (xx-x)%3 == 0 && (yy-y)%4 == 1 && xx > x {
				t = 1
			}
			if (yy-y) == h/2 {
				t = 4 // emblem band
			}
			p.set(xx, yy, MatCloth, t)
		}
	}
	// swallowtail bottom
	for xx := x; xx < x+w; xx++ {
		if (xx-x)%4 < 2 {
			p.set(xx, y+h, MatCloth, 1)
		}
	}
	p.rectInk(x, y, w, h)
	// hanging rod
	p.hLine(x-2, x+w+1, y-1, MatIron, 2)
	p.hLine(x-2, x+w+1, y-2, MatIron, 3)
	p.ink(x-3, y-2)
	p.ink(x+w+2, y-2)
}
