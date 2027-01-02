package gfx

import (
	"image"
	"image/color"
	"math"

	"github.com/silverogic/consolord/internal/data"
	"github.com/silverogic/consolord/internal/ui"
)

// Logical canvas size (128x160 at scale=2 -> 64x80 logical cells, matching portrait.SetNRGBA).
const (
	gearLogicalW = 64
	gearLogicalH = 80
)

// gearRegion tags each mask cell so shading, AO, trims and patterns can be placed
// by normalized (u,t) coordinates instead of hardcoded pixel positions.
type gearRegion uint8

const (
	regNone gearRegion = iota
	regTorso
	regCollar
	regSleeve
	regCuff
	regShoulder
	regGlove
	regLeg
	regBoot
	regSole
	regCape
	regPack
	regBib
	regStrap
	regBelt
	regHem
	regStole
)

type gearCell struct {
	present bool
	ramp    uint8 // 0 primary, 1 trim, 2 accent
	region  gearRegion
	u       float32 // normalized cross coordinate (-1..1)
	t       float32 // normalized along/vertical coordinate (0..1)
	lit     float32 // base directional lighting
	seam    bool
}

type gearCanvas struct {
	w, h   int
	scale  int
	recipe data.GearRecipe
	dir    FacingDir
	side   bool
	cells  []gearCell
}

func newGearCanvas(scale int, r data.GearRecipe, dir FacingDir) *gearCanvas {
	if scale <= 0 {
		scale = 2
	}
	return &gearCanvas{
		w:      gearLogicalW,
		h:      gearLogicalH,
		scale:  scale,
		recipe: r,
		dir:    dir,
		side:   dir == DirRight || dir == DirLeft,
		cells:  make([]gearCell, gearLogicalW*gearLogicalH),
	}
}

func (g *gearCanvas) put(x, y int, c gearCell) {
	if x < 0 || y < 0 || x >= g.w || y >= g.h {
		return
	}
	c.present = true
	g.cells[y*g.w+x] = c
}

func recipeHasBib(r data.GearRecipe) bool {
	return r.Bib || r.Trims.Bib || r.Pattern.Kind == "bib"
}

func recipeHasStraps(r data.GearRecipe) bool {
	return r.Straps || r.Trims.Straps || r.Pattern.Kind == "straps"
}

func recipeHasStole(r data.GearRecipe) bool {
	return r.Stole || r.Trims.Stole || r.Pattern.Kind == "stole"
}

func recipeHasLacing(r data.GearRecipe) bool {
	return r.Trims.Lacing || r.Pattern.Kind == "lacing" || r.BackDetail == "lacing"
}

func recipeHasAccent(r data.GearRecipe) bool {
	return r.AccentToken != "" || r.AccentRamp[0] != 0 || r.AccentRamp[1] != 0 || r.AccentRamp[2] != 0
}

func (g *gearCanvas) fillBox(x0, y0, w, h int, ramp uint8, region gearRegion) {
	if w <= 0 || h <= 0 {
		return
	}
	for j := 0; j < h; j++ {
		t := 0.5
		if h > 1 {
			t = float64(j) / float64(h-1)
		}
		for i := 0; i < w; i++ {
			u := 0.0
			if w > 1 {
				u = (float64(i)/float64(w-1))*2.0 - 1.0
			}
			lit := -u*0.45 + (0.20 - t*0.30)
			g.put(x0+i, y0+j, gearCell{
				ramp: ramp, region: region, u: float32(u), t: float32(t), lit: float32(lit),
			})
		}
	}
}

// fillDisc paints a rounded logical disc (material/trim pass supplies final color).
func (g *gearCanvas) fillDisc(cx, cy int, r float64, ramp uint8, region gearRegion) {
	ri := int(math.Ceil(r))
	r2 := (r + 0.25) * (r + 0.25)
	rr := max(0.8, r)
	for dy := -ri; dy <= ri; dy++ {
		for dx := -ri; dx <= ri; dx++ {
			if float64(dx*dx+dy*dy) > r2 {
				continue
			}
			u := float64(dx) / rr
			v := float64(dy) / rr
			lit := -u*0.58 - v*0.45 + 0.20
			g.put(cx+dx, cy+dy, gearCell{
				ramp: ramp, region: region, u: float32(u), t: 0.08, lit: float32(lit),
			})
		}
	}
}

// fillLimb paints a rounded tapered limb from a to b into the mask with
// per-cell normalized cross coordinate u and along coordinate t.
func (g *gearCanvas) fillLimb(a, b image.Point, r0, r1 float64, ramp uint8, region gearRegion) {
	dx, dy := float64(b.X-a.X), float64(b.Y-a.Y)
	steps := max(1, int(math.Ceil(math.Hypot(dx, dy)*2)))
	length := max(1.0, math.Hypot(dx, dy))
	nx, ny := -dy/length, dx/length
	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)
		cx := int(math.Round(float64(a.X) + dx*t))
		cy := int(math.Round(float64(a.Y) + dy*t))
		r := r0 + (r1-r0)*t
		if r < 0.6 {
			r = 0.6
		}
		ri := int(math.Ceil(r))
		r2 := (r + 0.25) * (r + 0.25)
		for oy := -ri; oy <= ri; oy++ {
			for ox := -ri; ox <= ri; ox++ {
				if float64(ox*ox+oy*oy) > r2 {
					continue
				}
				// Cross-limb coordinate from path perpendicular, radial for shading.
				uCross := (float64(ox)*nx + float64(oy)*ny) / max(1.0, r)
				ux, uy := float64(ox)/max(1.0, r), float64(oy)/max(1.0, r)
				lit := -ux*0.50 - uy*0.40 + (0.18 - t*0.16)
				g.put(cx+ox, cy+oy, gearCell{
					ramp: ramp, region: region, u: float32(uCross), t: float32(t), lit: float32(lit),
				})
			}
		}
	}
}

func (g *gearCanvas) buildTorso(neck, hip image.Point, widthScale float64) {
	r := g.recipe
	dir := g.dir
	side := g.side
	if widthScale <= 0 {
		widthScale = 1.0
	}
	thick := max(0.6, r.Thickness)
	hasAccent := recipeHasAccent(r)
	bib := recipeHasBib(r)
	straps := recipeHasStraps(r)
	hasBibLayout := bib || straps
	hasStole := recipeHasStole(r)

	garmentRamp := uint8(0)
	if hasBibLayout && hasAccent {
		garmentRamp = 2
	}

	extraDrop := 3.0
	switch r.Hem {
	case "tunic":
		extraDrop = 6.5
	case "coat":
		extraDrop = 9.0
	case "robe":
		extraDrop = 13.5
	}
	if r.Slot == string(SlotFullBody) && extraDrop < 11.0 {
		extraDrop = 13.5
	}

	endPt := image.Pt(hip.X, hip.Y+int(math.Round(extraDrop)))
	dx := float64(endPt.X - neck.X)
	dy := float64(endPt.Y - neck.Y)
	length := max(1.0, math.Hypot(dx, dy))
	px, py := dy/length, -dx/length
	steps := int(math.Ceil(length * 2.5))
	hipFrac := float64(max(1, hip.Y-neck.Y)) / max(1.0, float64(endPt.Y-neck.Y))

	frontKnots := [][2]float64{
		{0.00, 3.8 + thick*0.5},
		{0.12, 7.2 + thick*0.6},
		{0.25, 8.6 + thick*0.6},
		{0.48, 7.9 + thick*0.4},
		{hipFrac * 0.78, 7.1 + thick*0.3},
		{hipFrac, 8.2 + thick*0.5},
		{1.00, 8.8 + thick*0.6},
	}
	if r.Hem == "robe" || r.Slot == string(SlotFullBody) {
		frontKnots[len(frontKnots)-1][1] = 9.6 + thick*0.6
	}
	sideFrontKnots := [][2]float64{
		{0.00, 3.2 + thick*0.4},
		{0.25, 6.2 + thick*0.5},
		{hipFrac * 0.78, 4.9 + thick*0.3},
		{hipFrac, 5.4 + thick*0.4},
		{1.00, 6.0 + thick*0.5},
	}
	sideBackKnots := [][2]float64{
		{0.00, 3.2 + thick*0.4},
		{0.28, 5.8 + thick*0.5},
		{hipFrac * 0.78, 4.6 + thick*0.3},
		{hipFrac, 5.8 + thick*0.4},
		{1.00, 6.2 + thick*0.5},
	}

	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)
		cx := float64(neck.X) + dx*t
		cy := float64(neck.Y) + dy*t

		var leftW, rightW float64
		if side {
			leftW = sampleProfile(t, sideBackKnots) * (0.5 + 0.5*widthScale)
			rightW = sampleProfile(t, sideFrontKnots) * (0.5 + 0.5*widthScale)
		} else {
			hw := sampleProfile(t, frontKnots) * widthScale
			leftW, rightW = hw, hw
		}
		span := max(1.0, leftW+rightW)
		start := -int(math.Ceil(leftW))
		end := int(math.Ceil(rightW))
		isWaistBelt := r.Belt && math.Abs(t-hipFrac*0.84) < 0.045
		isCollar := t < 0.09
		isHem := t > 0.93

		for s := start; s <= end; s++ {
			sf := float64(s)
			if sf < -leftW || sf > rightW {
				continue
			}
			if !side && dir == DirDown && r.Collar == "vneck" && t < 0.22 && absPixel(s) <= int(math.Round((0.22-t)*14)) {
				continue
			}
			if !side && r.Slot != string(SlotFullBody) && r.Hem == "coat" && t > hipFrac+0.12 && absPixel(s) == 0 {
				continue
			}
			x := int(math.Round(cx + px*sf))
			y := int(math.Round(cy + py*sf))
			u := (sf+leftW)/span*2.0 - 1.0
			lit := -u*0.65 + (0.28 - t*0.35)
			if side {
				lit = -u*0.52 + (0.22 - t*0.30)
			}
			cell := gearCell{ramp: garmentRamp, region: regTorso, u: float32(u), t: float32(t), lit: float32(lit)}

			// Center tabard / robe front accent panel.
			if !side && dir == DirDown && hasAccent && !hasBibLayout && !hasStole && t > 0.14 && absPixel(s) <= 2 {
				cell.ramp = 2
				cell.region = regTorso
			}

			// Overalls silhouette: beige chest bib, shoulder straps and lower body panel.
			strapPixel := false
			if hasBibLayout {
				au := math.Abs(u)
				inOveralls := false
				waistT := hipFrac * 0.84
				if side {
					switch {
					case t >= waistT:
						inOveralls = true
					case bib && t >= 0.22 && u >= 0.10:
						inOveralls = true
					case straps && t < 0.22 && u >= 0.10 && u <= 0.56:
						inOveralls = true
						strapPixel = true
					}
				} else {
					switch {
					case t >= waistT:
						inOveralls = true
					case bib && t >= 0.22 && au <= 0.52:
						inOveralls = true
					}
					if straps && t < 0.22 && au >= 0.34 && au <= 0.52 {
						inOveralls = true
						strapPixel = true
					}
				}
				if inOveralls {
					cell.ramp = 0
					if t < waistT && t >= 0.22 && strapPixel {
						cell.region = regStrap
					} else if t < 0.22 && strapPixel {
						cell.region = regStrap
					} else if t < waistT {
						cell.region = regBib
					} else {
						cell.region = regTorso
					}
					if !side && t >= 0.22 && t < waistT && math.Abs(au-0.52) < 0.07 {
						cell.seam = true
					}
					if !side && strapPixel && (math.Abs(au-0.34) < 0.05 || math.Abs(au-0.52) < 0.05) {
						cell.seam = true
					}
					if side && bib && t >= 0.22 && t < waistT && math.Abs(u-0.10) < 0.07 {
						cell.seam = true
					}
					if !side && math.Abs(t-0.22) < 0.025 && au < 0.34 {
						cell.lit -= 0.16 // bib top edge shadow
					}
				}
			}

			// Clerical stole: two vertical bands down front/back (one on side profile).
			if hasStole && t > 0.07 && t < 0.93 {
				if side {
					if u >= 0.28 && u <= 0.62 {
						cell.ramp = 1
						cell.region = regStole
						if math.Abs(u-0.28) < 0.05 || math.Abs(u-0.62) < 0.05 {
							cell.seam = true
						}
					}
				} else if dir == DirDown || dir == DirUp {
					for _, c := range []float64{-0.34, 0.34} {
						if math.Abs(u-c) <= 0.12 {
							cell.ramp = 1
							cell.region = regStole
							if math.Abs(math.Abs(u-c)-0.12) < 0.045 {
								cell.seam = true
							}
						}
					}
				}
			}

			if isCollar {
				if hasBibLayout && strapPixel {
					// straps pass over the collar/shoulder line
				} else if hasBibLayout && garmentRamp == 2 {
					cell.ramp = garmentRamp
					cell.region = regCollar
					cell.lit += 0.30
				} else {
					cell.ramp = 1
					cell.region = regCollar
					if r.Collar == "high" && t < 0.04 {
						cell.lit += 0.20
					}
				}
			} else if isWaistBelt {
				cell.ramp = 1
				cell.region = regBelt
				cell.seam = false
				if r.Trims.Buckle || r.Belt {
					if !side && dir == DirDown && absPixel(s) <= 1 {
						cell.lit += 0.50 // belt buckle
					}
				}
			} else if isHem {
				if hasBibLayout {
					cell.ramp = 0
					cell.region = regHem
					cell.lit -= 0.12
				} else {
					cell.ramp = 1
					cell.region = regHem
				}
			} else if (cell.region == regTorso || cell.region == regBib) && (sf < -leftW+1.0 || sf > rightW-1.0) {
				// garment edge contour handled by outline pass; keep seam here for interior sides
				_ = x
			}
			g.put(x, y, cell)
		}
	}
}

func (g *gearCanvas) buildSleeve(a, e, h image.Point, run bool, rDelta float64) {
	r := g.recipe
	if r.Sleeve == "none" {
		return
	}
	ramp := uint8(0)
	if (recipeHasBib(r) || recipeHasStraps(r)) && recipeHasAccent(r) {
		ramp = 2
	}
	thick := max(0.6, r.Thickness)
	r0 := max(2.4, 3.1+rDelta+thick*0.42)
	r1 := max(2.2, 2.8+rDelta+thick*0.32)
	frac := 0.84
	switch r.Sleeve {
	case "three_quarter":
		frac = 0.68
	case "short":
		frac = 0.44
	}
	cuff := image.Pt(
		a.X+int(math.Round(float64(h.X-a.X)*frac)),
		a.Y+int(math.Round(float64(h.Y-a.Y)*frac)),
	)
	if run && frac > 0.55 {
		g.fillLimb(a, e, r0, (r0+r1)/2, ramp, regSleeve)
		g.fillLimb(e, cuff, (r0+r1)/2, r1, ramp, regSleeve)
	} else {
		g.fillLimb(a, cuff, r0, r1, ramp, regSleeve)
	}
	if r.Pauldrons {
		pr := r0 + 0.9
		g.fillDisc(a.X, a.Y, pr, 0, regShoulder)
		// Recessed inner plate highlight/trim ring via trim pass.
	}
}

func (g *gearCanvas) buildGloves(a, h image.Point, rDelta float64) {
	r := g.recipe
	thick := max(0.5, r.Thickness)
	wrist := image.Pt(
		a.X+int(math.Round(float64(h.X-a.X)*0.78)),
		a.Y+int(math.Round(float64(h.Y-a.Y)*0.78)),
	)
	rg := max(2.1, 2.7+rDelta+thick*0.35)
	g.fillLimb(wrist, h, rg, rg, 0, regGlove)
}

func (g *gearCanvas) buildBottom(a, k, f image.Point, rDelta float64) {
	r := g.recipe
	thick := max(0.6, r.Thickness)
	rTop := max(2.4, 3.3+rDelta+thick*0.45)
	rMid := max(2.3, 3.1+rDelta+thick*0.35)
	midShin := image.Pt((k.X+f.X)/2, (k.Y+f.Y)/2)
	g.fillLimb(a, k, rTop, rMid, 0, regLeg)
	g.fillLimb(k, midShin, rMid, rMid-0.1, 0, regLeg)
}

func (g *gearCanvas) buildShoes(k, f image.Point, rDelta float64) {
	r := g.recipe
	thick := max(0.6, r.Thickness)
	cuff := image.Pt((k.X+f.X*2)/3, (k.Y+f.Y*2)/3)
	rBoot := max(2.3, 3.1+rDelta+thick*0.40)
	toe := image.Pt(0, 1)
	if g.side {
		toe = image.Pt(2, 0)
	}
	g.fillLimb(cuff, f, rBoot, rBoot, 0, regBoot)
	g.fillLimb(f, f.Add(toe), rBoot, rBoot-0.1, 0, regBoot)
	// Ground every body type on the canonical sole row (Sockets.FootY=155 -> logical row 77)
	// so wider boots do not drift below the foot socket.
	const soleRow = 77
	ySole := f.Y + int(rBoot) - 1
	if ySole > soleRow {
		ySole = soleRow
	}
	g.clipMaxY(soleRow)
	for x := f.X - int(rBoot) + 1; x <= f.X+int(rBoot)-1; x++ {
		g.put(x, ySole, gearCell{ramp: 0, region: regSole, u: 0, t: 1, lit: -0.5})
	}
}

func (g *gearCanvas) clipMaxY(maxY int) {
	for y := maxY + 1; y < g.h; y++ {
		for x := 0; x < g.w; x++ {
			g.cells[y*g.w+x] = gearCell{}
		}
	}
}

func (g *gearCanvas) buildCape(neck, hip image.Point, widthScale float64) {
	r := g.recipe
	dir := g.dir
	side := g.side
	if widthScale <= 0 {
		widthScale = 1.0
	}
	if r.ID == "pack" {
		if dir == DirDown {
			topY := neck.Y + 2
			botY := hip.Y - 2
			hw := int(math.Round(9.5 * widthScale))
			g.fillBox(neck.X-hw, topY, 3, botY-topY, 0, regPack)
			g.fillBox(neck.X+hw-2, topY, 3, botY-topY, 0, regPack)
			return
		}
		packTop := neck.Y + 2
		packBot := hip.Y + 1
		if side {
			pw := int(math.Round(6.0 * (0.5 + 0.5*widthScale)))
			g.fillBox(neck.X-pw-4, packTop, pw+3, packBot-packTop, 0, regPack)
			g.fillBox(neck.X-pw-3, packTop+1, pw+1, packBot-packTop-2, 0, regPack)
			return
		}
		hw := int(math.Round(7.5 * widthScale))
		g.fillBox(neck.X-hw, packTop, hw*2+1, packBot-packTop, 0, regPack)
		return
	}
	topY := neck.Y + 1
	drop := 12
	switch r.Hem {
	case "robe":
		drop = 17
	case "coat":
		drop = 15
	case "tunic":
		drop = 11
	}
	botY := hip.Y + drop
	rows := max(1, botY-topY)
	for y := topY; y <= botY; y++ {
		t := float64(y-topY) / float64(rows)
		if side {
			backOff := int(math.Round(5.5 + 4.0*t))
			frontOff := int(math.Round(-1.0 + 1.5*t))
			if dir == DirUp {
				backOff = int(math.Round(8.5 * widthScale))
			}
			span := max(1, backOff-frontOff)
			for x := neck.X - backOff; x <= neck.X-frontOff; x++ {
				u := float64(x-(neck.X-backOff))/float64(span)*2.0 - 1.0
				lit := -u*0.45 + (0.20 - t*0.30)
				g.put(x, y, gearCell{ramp: 0, region: regCape, u: float32(u), t: float32(t), lit: float32(lit)})
			}
			continue
		}
		hw := (7.5 + 3.0*t) * widthScale
		if dir == DirDown {
			hw = (8.8 + 2.6*t) * widthScale
		}
		start := -int(math.Ceil(hw))
		end := int(math.Ceil(hw))
		for s := start; s <= end; s++ {
			sf := float64(s)
			if sf < -hw || sf > hw {
				continue
			}
			u := sf / max(1.0, hw)
			lit := -u*0.45 + (0.20 - t*0.30)
			g.put(neck.X+s, y, gearCell{ramp: 0, region: regCape, u: float32(u), t: float32(t), lit: float32(lit)})
		}
	}
}

// render executes the P1 layered passes:
// mask -> trims(mask) -> shading/folds/AO/material/wear -> detail trims/patterns -> outline -> export.
func (g *gearCanvas) render() *image.NRGBA {
	style := newGearStyle(g.recipe, g.dir, g.side)
	g.applyMaskTrims(style)

	colors := make([]color.NRGBA, g.w*g.h)
	has := make([]bool, g.w*g.h)
	for y := 0; y < g.h; y++ {
		for x := 0; x < g.w; x++ {
			idx := y*g.w + x
			cell := g.cells[idx]
			if !cell.present {
				continue
			}
			has[idx] = true
			if cell.seam {
				ramp := style.rampForRole(cell.ramp)
				colors[idx] = ramp.deep
				continue
			}
			colors[idx] = style.shadeCell(x, y, cell)
		}
	}

	g.applyDetailTrims(style, colors, has)
	g.applyEdgeHighlights(style, colors, has, g.cells)
	g.applyOutline(colors, has)

	out := image.NewNRGBA(image.Rect(0, 0, g.w*g.scale, g.h*g.scale))
	for y := 0; y < g.h; y++ {
		for x := 0; x < g.w; x++ {
			idx := y*g.w + x
			if !has[idx] {
				continue
			}
			c := colors[idx]
			if c.A == 0 {
				c.A = 255
			}
			for sy := 0; sy < g.scale; sy++ {
				for sx := 0; sx < g.scale; sx++ {
					out.SetNRGBA(x*g.scale+sx, y*g.scale+sy, c)
				}
			}
		}
	}
	return out
}

func (g *gearCanvas) applyOutline(colors []color.NRGBA, has []bool) {
	ink := ui.OutlineNRGBA(ui.OutlineCharacter)
	for y := 0; y < g.h; y++ {
		for x := 0; x < g.w; x++ {
			idx := y*g.w + x
			if !has[idx] {
				continue
			}
			boundary := false
			for _, d := range [4][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
				nx, ny := x+d[0], y+d[1]
				if nx < 0 || ny < 0 || nx >= g.w || ny >= g.h || !has[ny*g.w+nx] {
					boundary = true
					break
				}
			}
			if boundary {
				colors[idx] = ink
			}
		}
	}
}

func (g *gearCanvas) applyEdgeHighlights(style *gearStyle, colors []color.NRGBA, has []bool, cells []gearCell) {
	// Subtle rim highlight on top/left interior cells adjacent to the outline.
	for y := 1; y < g.h; y++ {
		for x := 1; x < g.w; x++ {
			idx := y*g.w + x
			if !has[idx] {
				continue
			}
			cell := cells[idx]
			if cell.seam || cell.region == regSole {
				continue
			}
			// Skip cells that will become boundary outline.
			if !has[(y-1)*g.w+x] || !has[y*g.w+x-1] {
				continue
			}
			topEdge := !has[(y-2)*g.w+x] || !has[(y-1)*g.w+x-1]
			leftEdge := !has[y*g.w+x-2] || !has[(y-1)*g.w+x-1]
			if !topEdge && !leftEdge {
				continue
			}
			ramp := style.rampForRole(cell.ramp)
			c := colors[idx]
			colors[idx] = nextTone(ramp, c, ramp.isMetal())
		}
	}
}
