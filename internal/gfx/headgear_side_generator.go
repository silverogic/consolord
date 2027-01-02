package gfx

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
)

// sideHeadgearIDs lists the six headgear items that ship dedicated right-facing
// profile art (<id>_side.png). DirLeft reuses this art via the mirror path.
var sideHeadgearIDs = []string{
	"iron_helm",
	"ranger_hood",
	"wizard_hat",
	"straw_hat",
	"tricorn_hat",
	"scholar_cap",
}

// SideHeadgearIDs returns the canonical list of headgear IDs with profile assets.
func SideHeadgearIDs() []string {
	out := make([]string, len(sideHeadgearIDs))
	copy(out, sideHeadgearIDs)
	return out
}

// sideHeadgearMode classifies the side asset by its WearableDef mode so the
// generator can invert the exact runtime fitting transform for that layer.
func sideHeadgearMode(id string) string {
	switch id {
	case "iron_helm":
		return "helm"
	case "ranger_hood":
		return "hood"
	default:
		return "cap"
	}
}

// WriteHeadgearSideAssets renders the six <id>_side.png profile sprites into
// outDir (typically assets/sprites/paperdoll/head). The art is authored on the
// final 128x160 character canvas in right-facing profile and then inverse-mapped
// through the same fitting transform the renderer applies, so it seats on the
// 2.7-head base body exactly like the existing front/back sprites.
func WriteHeadgearSideAssets(outDir string) (int, error) {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return 0, err
	}
	count := 0
	for _, id := range sideHeadgearIDs {
		img := renderHeadgearSide(id)
		f, err := os.Create(filepath.Join(outDir, id+"_side.png"))
		if err != nil {
			return count, err
		}
		if err := png.Encode(f, img); err != nil {
			f.Close()
			return count, err
		}
		if err := f.Close(); err != nil {
			return count, err
		}
		count++
	}
	return count, nil
}

func renderHeadgearSide(id string) *image.NRGBA {
	spec := BaseCharacterSpec()
	fit := FittingOffsetsFor(spec, DirRight)
	c := &sideCanvas{img: image.NewNRGBA(image.Rect(0, 0, spec.CanvasWidth, spec.CanvasHeight))}
	c.sx, c.pivotX = 1, float64(spec.CanvasWidth)/2
	switch sideHeadgearMode(id) {
	case "helm":
		c.sy = fit.HelmScaleY
		c.pivotY = float64(LegacyWearableSockets.NeckY / 2)
		c.dy = float64(fit.HelmY)
	case "hood":
		c.sy = fit.HoodScaleY
		c.pivotY = float64(LegacyWearableSockets.TopY)
		c.dy = float64(fit.HoodY)
	default:
		c.sy = fit.CapScaleY
		c.pivotY = float64(LegacyWearableSockets.BrowLineY)
		c.dy = float64(fit.CapY)
	}
	switch id {
	case "iron_helm":
		drawIronHelmSide(c)
	case "ranger_hood":
		drawRangerHoodSide(c)
	case "wizard_hat":
		drawWizardHatSide(c)
	case "straw_hat":
		drawStrawHatSide(c)
	case "tricorn_hat":
		drawTricornHatSide(c)
	case "scholar_cap":
		drawScholarCapSide(c)
	default:
		panic(fmt.Sprintf("no side generator for %s", id))
	}
	return c.img
}

// --- tiny 2D shape toolkit operating in final-canvas design coordinates ---

type sPoint struct{ x, y float64 }

type sPred func(x, y float64) bool

func (p sPred) or(q sPred) sPred  { return func(x, y float64) bool { return p(x, y) || q(x, y) } }
func (p sPred) and(q sPred) sPred { return func(x, y float64) bool { return p(x, y) && q(x, y) } }
func (p sPred) not() sPred        { return func(x, y float64) bool { return !p(x, y) } }

func sEllipse(cx, cy, rx, ry, rotDeg float64) sPred {
	rad := rotDeg * math.Pi / 180
	cs, sn := math.Cos(rad), math.Sin(rad)
	return func(x, y float64) bool {
		dx, dy := x-cx, y-cy
		u := dx*cs + dy*sn
		v := -dx*sn + dy*cs
		return (u*u)/(rx*rx)+(v*v)/(ry*ry) <= 1
	}
}

func sCapsule(ax, ay, bx, by, r float64) sPred {
	dx, dy := bx-ax, by-ay
	l2 := dx*dx + dy*dy
	return func(x, y float64) bool {
		t := 0.0
		if l2 > 0 {
			t = ((x-ax)*dx + (y-ay)*dy) / l2
			t = math.Max(0, math.Min(1, t))
		}
		px, py := ax+t*dx, ay+t*dy
		ddx, ddy := x-px, y-py
		return ddx*ddx+ddy*ddy <= r*r
	}
}

func sPoly(pts ...sPoint) sPred {
	return func(x, y float64) bool {
		inside := false
		n := len(pts)
		for i, j := 0, n-1; i < n; j, i = i, i+1 {
			xi, yi := pts[i].x, pts[i].y
			xj, yj := pts[j].x, pts[j].y
			if (yi > y) != (yj > y) && x < (xj-xi)*(y-yi)/(yj-yi)+xi {
				inside = !inside
			}
		}
		return inside
	}
}

func sBand(a, b, c, d sPoint, r float64) sPred {
	return sCapsule(a.x, a.y, b.x, b.y, r).or(sCapsule(b.x, b.y, c.x, c.y, r)).or(sCapsule(c.x, c.y, d.x, d.y, r))
}

type sideCanvas struct {
	img                *image.NRGBA
	sx, sy             float64
	pivotX, pivotY, dy float64
}

// designAt maps a source PNG pixel center forward through the runtime fitting
// transform into the final 128x160 character-canvas design space.
func (c *sideCanvas) designAt(x, y int) (float64, float64) {
	fx := (float64(x)+0.5-c.pivotX)*c.sx + c.pivotX
	fy := (float64(y)+0.5-c.pivotY)*c.sy + c.pivotY + c.dy
	return fx, fy
}

func (c *sideCanvas) set(x, y int, col color.NRGBA) {
	if x < 0 || y < 0 || x >= c.img.Rect.Dx() || y >= c.img.Rect.Dy() {
		return
	}
	c.img.SetNRGBA(x, y, col)
}

// stamp rasterizes pred with a crisp (outlineWidth) warm-brown ink border.
func (c *sideCanvas) stamp(pred sPred, fill color.NRGBA, outlineWidth int) {
	w, h := c.img.Rect.Dx(), c.img.Rect.Dy()
	mask := make([]bool, w*h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			dx, dy := c.designAt(x, y)
			if pred(dx, dy) {
				mask[y*w+x] = true
			}
		}
	}
	if outlineWidth > 0 {
		ink := rgb(0x3c2a22)
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				if mask[y*w+x] {
					continue
				}
				hit := false
			scan:
				for oy := -outlineWidth; oy <= outlineWidth; oy++ {
					ny := y + oy
					if ny < 0 || ny >= h {
						continue
					}
					for ox := -outlineWidth; ox <= outlineWidth; ox++ {
						nx := x + ox
						if nx < 0 || nx >= w {
							continue
						}
						if mask[ny*w+nx] {
							hit = true
							break scan
						}
					}
				}
				if hit {
					c.set(x, y, ink)
				}
			}
		}
	}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if mask[y*w+x] {
				c.set(x, y, fill)
			}
		}
	}
}

// paint recolors existing opaque pixels whose design-space point matches pred.
func (c *sideCanvas) paint(pred sPred, col color.NRGBA) {
	w, h := c.img.Rect.Dx(), c.img.Rect.Dy()
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if c.img.Pix[y*c.img.Stride+x*4+3] == 0 {
				continue
			}
			dx, dy := c.designAt(x, y)
			if pred(dx, dy) {
				c.set(x, y, col)
			}
		}
	}
}

// paintShape paints pred clipped to shape (and never onto transparent pixels).
func (c *sideCanvas) paintShape(shape, pred sPred, col color.NRGBA) {
	c.paint(shape.and(pred), col)
}

func (c *sideCanvas) paintStroke(shape sPred, ax, ay, bx, by, r float64, col color.NRGBA) {
	c.paint(shape.and(sCapsule(ax, ay, bx, by, r)), col)
}

// --- individual headgear profile designs (right-facing, final 128x160 coords) ---

func drawWizardHatSide(c *sideCanvas) {
	deep := rgb(0x24325c)
	mid := rgb(0x376ea6)
	light := rgb(0x6fa8d8)
	hi := rgb(0xa8d8f4)
	accent := rgb(0x5a66b8)
	goldDark := rgb(0x8a5c1c)
	gold := rgb(0xd6a23c)
	goldHi := rgb(0xffe08a)

	// Wide brim, slightly tilted so the front tip dips.
	brim := sEllipse(64, 44.0, 42, 5.8, 3)
	c.stamp(brim, mid, 2)
	// Lit top fabric surface.
	c.paint(brim.and(sEllipse(60, 41.2, 36, 3.4, 3)), light)
	c.paint(brim.and(sEllipse(52, 39.8, 20, 2.2, 3)), hi)
	// Underside rim shading.
	c.paint(brim.and(sEllipse(66, 47.4, 37, 2.2, 3)), deep)
	c.paint(brim.and(sCapsule(28, 46.5, 40, 47.5, 1.2)), deep)
	c.paint(brim.and(sCapsule(86, 47.8, 101, 46.8, 1.4)), deep)
	// Subtle accent trim.
	c.paint(brim.and(sCapsule(88, 44.5, 100, 45.2, 1.0)), accent)
	c.paint(brim.and(sCapsule(30, 41.2, 44, 40.4, 0.8)), accent)

	// Tall pointed cone with a bent/curved tip sweeping forward.
	cone := sPoly(
		sPoint{44, 42}, sPoint{46, 34}, sPoint{50, 26}, sPoint{56, 18},
		sPoint{64, 11}, sPoint{73, 7}, sPoint{83, 7}, sPoint{91, 10},
		sPoint{97, 15}, sPoint{93, 16}, sPoint{87, 14}, sPoint{81, 14},
		sPoint{76, 18}, sPoint{73, 24}, sPoint{71, 31}, sPoint{70, 36},
		sPoint{70, 42},
	)
	c.stamp(cone, mid, 2)
	// Deep fold shadow on the lower/front cone and inner bend.
	c.paintShape(cone, sCapsule(68, 39, 72, 27, 3.4), deep)
	c.paintShape(cone, sCapsule(73, 22, 79, 16, 2.6), deep)
	c.paintShape(cone, sCapsule(84, 15, 92, 15, 1.8), accent)
	// Lit back/left slope and bent tip highlight.
	c.paintShape(cone, sCapsule(52, 30, 63, 13, 3.6), light)
	c.paintShape(cone, sCapsule(58, 17, 70, 10, 2.2), hi)
	c.paintShape(cone, sCapsule(78, 8, 90, 10, 1.4), light)
	c.paintShape(cone, sCapsule(88, 11, 95, 14, 0.9), hi)
	// Soft fabric creases.
	c.paintShape(cone, sCapsule(61, 25, 57, 34, 0.8), deep)
	c.paintShape(cone, sCapsule(68, 20, 66, 31, 0.8), deep)

	// Gold band wrapped around the cone base (clipped to cone).
	band := sCapsule(44, 38.5, 70, 37.5, 3.1)
	c.paintShape(cone, band, goldDark)
	c.paintShape(cone, sCapsule(45, 37.2, 67, 36.2, 1.4), gold)
	c.paintShape(cone, sCapsule(47, 36.0, 65, 35.2, 0.8), goldHi)
	c.paintShape(cone, sCapsule(44, 41.0, 70, 40.0, 0.9), goldDark)
	// Buckle on the front/side of the band.
	buckle := sEllipse(66.5, 37.6, 4.3, 3.7, 0)
	c.stamp(cone.and(buckle), gold, 1)
	c.paintShape(cone, buckle.and(sEllipse(66.5, 37.6, 2.0, 1.6, 0)), goldDark)
	c.paintShape(cone, sCapsule(64.2, 35.8, 68.8, 35.4, 0.7), goldHi)
}

func drawStrawHatSide(c *sideCanvas) {
	midStraw := rgb(0xd4a870)
	darkStraw := rgb(0xa67440)
	deepStraw := rgb(0x80542a)
	lightStraw := rgb(0xf8d8a2)
	pale := rgb(0xfff0c8)
	olive := rgb(0xa8a864)
	brightOlive := rgb(0xd8d680)
	bandBrown := rgb(0x7a4c30)
	bandDark := rgb(0x502c1c)
	bandLight := rgb(0xb87848)
	accent := rgb(0xf8cc6c)

	// Wide drooping brim sweeping down at both the back and front tips.
	brim := sPoly(
		sPoint{18, 50}, sPoint{20, 46}, sPoint{26, 40}, sPoint{35, 36},
		sPoint{47, 33.5}, sPoint{63, 33}, sPoint{79, 33.5}, sPoint{92, 36},
		sPoint{102, 41}, sPoint{108, 47}, sPoint{110, 51},
		sPoint{108, 53.5}, sPoint{104, 53.5}, sPoint{96, 48.5}, sPoint{84, 45},
		sPoint{70, 43.5}, sPoint{54, 43.5}, sPoint{40, 45}, sPoint{30, 48.5},
		sPoint{22, 53.5}, sPoint{18, 53},
	)
	c.stamp(brim, midStraw, 2)
	// Lit top surface, pale ridge, olive mid band and dark underside rim.
	c.paint(brim.and(sPoly(
		sPoint{22, 45}, sPoint{30, 39.5}, sPoint{42, 35.8}, sPoint{56, 34.2},
		sPoint{72, 34.2}, sPoint{87, 36.4}, sPoint{98, 41}, sPoint{105, 46.5},
		sPoint{97, 44.5}, sPoint{85, 41.4}, sPoint{68, 40.2}, sPoint{52, 40.4},
		sPoint{38, 42.8}, sPoint{27, 47.5},
	)), lightStraw)
	c.paint(brim.and(sCapsule(34, 37.6, 60, 35.3, 1.7)), pale)
	c.paint(brim.and(sCapsule(23, 49.6, 38, 42.6, 1.3)), accent)
	c.paint(brim.and(sCapsule(74, 36.2, 92, 39.6, 1.1)), pale)
	c.paint(brim.and(sPoly(
		sPoint{20, 53.4}, sPoint{35, 46.6}, sPoint{52, 44.8}, sPoint{70, 44.4},
		sPoint{88, 45.4}, sPoint{104, 50.0}, sPoint{109, 53.2}, sPoint{103, 53.8},
		sPoint{93, 48.8}, sPoint{78, 46.2}, sPoint{62, 45.6}, sPoint{46, 46.6},
		sPoint{32, 50.2}, sPoint{22, 54.0},
	)), darkStraw)
	c.paint(brim.and(sCapsule(46, 41.9, 86, 41.6, 0.8)), olive)
	c.paint(brim.and(sCapsule(28, 48.0, 38, 43.6, 0.8)), darkStraw)
	// Woven straw radial hatch marks on the brim top.
	for _, seg := range [][4]float64{
		{24, 47, 29, 42.6}, {33, 42, 39, 38.4}, {44, 38.4, 50, 35.4}, {57, 35.4, 62, 34.4},
		{70, 35.4, 74, 34.6}, {82, 36.8, 86, 35.8}, {93, 40.2, 97, 39}, {101, 45.6, 105, 44},
		{41, 43.4, 46, 45.4}, {60, 41.2, 66, 43.6}, {78, 41.4, 84, 44.2}, {94, 44.2, 100, 47.4},
	} {
		c.paintShape(brim, sCapsule(seg[0], seg[1], seg[2], seg[3], 0.65), darkStraw)
	}
	c.paintShape(brim, sCapsule(49, 36.4, 67, 35.3, 0.65), brightOlive)
	c.paintShape(brim, sCapsule(75, 36.4, 88, 38.2, 0.65), olive)

	// Rounded straw crown rising from the brim centre.
	crown := sPoly(
		sPoint{44, 42}, sPoint{45, 34}, sPoint{47, 27}, sPoint{51, 22},
		sPoint{57, 18.5}, sPoint{65, 17.2}, sPoint{73, 18.5}, sPoint{79, 22},
		sPoint{83, 28}, sPoint{85, 34}, sPoint{86, 42},
	)
	c.stamp(crown, midStraw, 2)
	// Crown shading: back/top lit, front/lower shaded.
	c.paintShape(crown, sEllipse(56, 24, 13, 8, -8), lightStraw)
	c.paintShape(crown, sEllipse(53, 20.5, 7, 3.4, -8), pale)
	c.paintShape(crown, sEllipse(76, 33, 9, 10, 4), darkStraw)
	c.paintShape(crown, sCapsule(78, 25, 82, 40, 1.8), deepStraw)
	c.paintShape(crown, sCapsule(47, 30, 48.5, 40, 1.5), olive)
	// Crown weave rows.
	for _, seg := range [][5]float64{
		{52, 21, 66, 19, 0.6}, {57, 18, 70, 18.6, 0.55},
		{48, 27, 82, 25.6, 0.65}, {47, 31, 84, 30.6, 0.65},
		{45.5, 35, 84.5, 35, 0.65}, {48, 39, 74, 39.5, 0.55},
	} {
		c.paintShape(crown, sCapsule(seg[0], seg[1], seg[2], seg[3], seg[4]), darkStraw)
	}
	c.paintShape(crown, sCapsule(52, 24.4, 74, 23.2, 0.5), olive)
	c.paintShape(crown, sCapsule(57, 20.6, 69, 19.2, 0.5), brightOlive)

	// Brown ribbon band around the crown base, with back knot and trailing tails.
	tail1 := sPoly(sPoint{46, 37.5}, sPoint{37, 43}, sPoint{32, 49.5}, sPoint{36, 50.5}, sPoint{42, 45}, sPoint{49, 41})
	tail2 := sPoly(sPoint{45, 39.5}, sPoint{41, 46}, sPoint{38, 52.5}, sPoint{42, 52.5}, sPoint{47, 44.5}, sPoint{50, 40.5})
	c.stamp(tail1, bandBrown, 1)
	c.stamp(tail2, bandDark, 1)
	c.paintShape(tail1, sCapsule(44, 39.5, 37, 48.5, 0.6), bandLight)
	c.paintShape(tail2, sCapsule(45.5, 41, 41, 50.5, 0.6), bandBrown)
	band := sCapsule(45, 38.8, 65, 38.0, 3.0).or(sCapsule(65, 38.0, 85, 38.6, 3.0))
	c.paintShape(crown, band, bandBrown)
	c.paintShape(crown, sCapsule(46, 36.8, 64, 36.0, 1.2), bandLight)
	c.paintShape(crown, sCapsule(66, 36.2, 84, 36.8, 1.2), accent)
	c.paintShape(crown, sCapsule(45, 41.0, 85, 41.4, 0.9), bandDark)
	knot := sEllipse(47, 38.4, 3.3, 3.0, 0)
	c.stamp(crown.and(knot), bandBrown, 1)
	c.paintShape(crown, sEllipse(46.5, 37.6, 1.4, 1.0, 0), bandLight)
	c.paintShape(crown, sEllipse(47.3, 39.2, 1.1, 0.8, 0), bandDark)
}

func drawTricornHatSide(c *sideCanvas) {
	maroonDeep := rgb(0x2c0c18)
	maroonDark := rgb(0x52182a)
	maroon := rgb(0x82293c)
	maroonMid := rgb(0x9a3444)
	maroonLight := rgb(0xb84a4c)
	maroonHi := rgb(0xdc705c)
	goldDark := rgb(0x8a6018)
	gold := rgb(0xd0a030)
	goldHi := rgb(0xffe090)
	cream := rgb(0xf7f0c8)
	creamShade := rgb(0xd4b078)
	creamDeep := rgb(0xa87a48)
	olive := rgb(0x8a8a50)

	// Low rounded crown peeking between the two upturned brim corners.
	crown := sPoly(
		sPoint{47, 43}, sPoint{49, 34}, sPoint{53, 26}, sPoint{58, 21},
		sPoint{64, 19}, sPoint{70, 20}, sPoint{75, 24}, sPoint{79, 31},
		sPoint{81, 43},
	)
	c.stamp(crown, maroonDark, 2)
	c.paintShape(crown, sCapsule(56, 27, 64, 21, 4.2), maroon)
	c.paintShape(crown, sCapsule(58, 23, 66, 20.5, 2.0), maroonLight)
	c.paintShape(crown, sCapsule(70, 24, 76, 37, 3.4), maroonDeep)
	c.paintShape(crown, sCapsule(52, 34, 54, 42, 1.6), maroonDark)

	// Wide triangular upturned brim crescent wrapping the crown base.
	brim := sPoly(
		sPoint{16, 23}, sPoint{23, 20.5}, sPoint{32, 23}, sPoint{40, 28.5},
		sPoint{47, 33}, sPoint{56, 35.5}, sPoint{65, 36.5}, sPoint{74, 35.5},
		sPoint{82, 32}, sPoint{88, 28}, sPoint{93, 23.5}, sPoint{100, 20.8},
		sPoint{109, 23}, sPoint{105, 29}, sPoint{99, 35}, sPoint{91, 41},
		sPoint{83, 46}, sPoint{70, 49}, sPoint{56, 49}, sPoint{43, 46},
		sPoint{32, 41}, sPoint{23, 34}, sPoint{17, 28},
	)
	c.stamp(brim, maroon, 2)
	// Lit upper surfaces of the upturned front and back corners.
	c.paintShape(brim, sCapsule(24, 24, 42, 31, 3.6), maroonLight)
	c.paintShape(brim, sCapsule(87, 29, 102, 23.4, 3.4), maroonLight)
	c.paintShape(brim, sCapsule(20, 23.5, 30, 23.5, 1.1), maroonHi)
	c.paintShape(brim, sCapsule(95, 24.5, 104, 23.8, 1.1), maroonHi)
	c.paintShape(brim, sCapsule(50, 36, 78, 36, 2.4), maroonMid)
	// Deep underside/shadow along the lower crescent.
	c.paintShape(brim, sPoly(sPoint{36, 39}, sPoint{52, 39}, sPoint{68, 42}, sPoint{84, 39},
		sPoint{100, 31}, sPoint{108, 29}, sPoint{96, 40}, sPoint{78, 47},
		sPoint{64, 49}, sPoint{48, 46}, sPoint{38, 42}), maroonDeep)
	// Crisp crease lines from the crown base out to each upturned corner.
	c.paintShape(brim, sCapsule(20, 24.5, 48, 33.5, 0.8), maroonDeep)
	c.paintShape(brim, sCapsule(82, 32, 105, 24.5, 0.8), maroonDeep)
	c.paintShape(brim, sCapsule(32, 33, 48, 40, 0.8), maroonDeep)
	c.paintShape(brim, sCapsule(82, 36, 100, 29, 0.8), maroonDeep)

	// Gold trim along the lower brim edge and the upturned top edges.
	lowerBraid := sBand(sPoint{20, 26.5}, sPoint{38, 40.5}, sPoint{64, 46.5}, sPoint{88, 39.5}, 2.3)
	c.paintShape(brim, lowerBraid, goldDark)
	c.paintShape(brim, sBand(sPoint{21, 25.6}, sPoint{38, 38.6}, sPoint{64, 44.5}, sPoint{87, 38}, 0.95), gold)
	c.paintShape(brim, sBand(sPoint{46, 44.2}, sPoint{64, 44.8}, sPoint{80, 41.5}, sPoint{86, 37.2}, 0.6), goldHi)
	c.paintShape(brim, sCapsule(18, 23, 38, 29, 1.4), goldDark)
	c.paintShape(brim, sCapsule(19, 23.2, 37, 28.4, 0.6), goldHi)
	c.paintShape(brim, sCapsule(86, 30, 107, 23.8, 1.4), goldDark)
	c.paintShape(brim, sCapsule(87, 29.2, 106, 23.8, 0.6), gold)

	// Cream plume pinned at the front band, sweeping up and back over the crown.
	feather := sCapsule(80, 29, 76, 21, 2.8).
		or(sCapsule(76, 21, 70, 13, 3.1)).
		or(sCapsule(70, 13, 62, 7, 3.4)).
		or(sCapsule(62, 7, 52, 4, 3.4)).
		or(sCapsule(52, 4, 42, 4.5, 3.0)).
		or(sCapsule(42, 4.5, 34, 8, 2.1))
	c.stamp(feather, cream, 2)
	c.paint(feather.and(sCapsule(74, 15, 58, 4, 1.2)), goldHi)
	c.paint(feather.and(sCapsule(56, 5.5, 40, 7, 1.2)), creamShade)
	c.paint(feather.and(sCapsule(40, 6, 34, 9, 0.8)), olive)
	for _, n := range [][2]float64{{70, 12}, {63, 7.5}, {55, 4.8}, {47, 5.0}, {40, 7.0}} {
		c.paint(feather.and(sCapsule(n[0], n[1], n[0]-2.5, n[1]-1.8, 0.7)), creamShade)
	}
	for _, n := range [][2]float64{{67, 11.5}, {59, 7.2}, {50, 4.8}, {42, 6.0}} {
		c.paint(feather.and(sCapsule(n[0], n[1], n[0]-2.0, n[1]-1.4, 0.55)), maroonDark)
	}
	c.paint(feather.and(sCapsule(40, 8.5, 35, 11, 0.7)), creamDeep)

	// Front cockade with a dark centre and bright rim.
	cockade := sEllipse(88, 31.5, 4.2, 3.7, -20)
	c.stamp(brim.and(cockade), gold, 1)
	c.paintShape(brim, cockade.and(sEllipse(88, 31.5, 1.7, 1.4, -20)), maroonDeep)
	c.paintShape(brim, sCapsule(85.5, 29.4, 89.5, 29.0, 0.65), goldHi)
}

func drawScholarCapSide(c *sideCanvas) {
	deep := rgb(0x35162e)
	dark := rgb(0x52223f)
	base := rgb(0x6d2d55)
	mid := rgb(0x8e3a66)
	light := rgb(0xb8527c)
	hi := rgb(0xd87a9c)
	trimDark := rgb(0x3d1428)
	trimMid := rgb(0x7a3058)
	trimLight := rgb(0xa85078)
	visor := rgb(0x4a1c38)
	visorHi := rgb(0x8a4068)

	// Puffy academic tam/beret leaning slightly back.
	crown := sEllipse(57, 25, 30, 15.5, -9).or(sEllipse(64, 32, 23, 10.5, -4))
	crown = crown.and(func(x, y float64) bool { return y <= 43.5 })
	c.stamp(crown, base, 2)
	c.paintShape(crown, sEllipse(52, 22, 19, 9, -11), mid)
	c.paintShape(crown, sEllipse(43, 17, 11, 5, -10), light)
	c.paintShape(crown, sEllipse(39, 15, 5, 2.5, -10), hi)
	c.paintShape(crown, sEllipse(72, 33, 17, 8, -3), dark)
	c.paintShape(crown, sCapsule(33, 30, 37, 39, 3.2), deep)
	c.paintShape(crown, sCapsule(80, 25, 86, 34, 2.6), deep)
	// Puffed panel seams.
	for _, seg := range [][5]float64{
		{55, 12, 47, 25, 0.85}, {52, 14, 34, 31, 0.85}, {58, 13, 65, 31, 0.85},
		{57, 14, 76, 27, 0.85}, {48, 30, 74, 35, 0.8},
	} {
		c.paintShape(crown, sCapsule(seg[0], seg[1], seg[2], seg[3], seg[4]), deep)
	}
	c.paintShape(crown, sCapsule(42, 24, 54, 16, 0.7), hi)
	c.paintShape(crown, sCapsule(60, 28, 68, 36, 0.7), base)
	// Top button.
	btn := sEllipse(56, 10.8, 3.4, 2.4, -6)
	c.stamp(btn, light, 1)
	c.paint(btn.and(sEllipse(56, 10.8, 1.5, 0.9, -6)), dark)

	// Forehead band hugging the head.
	band := sCapsule(42, 41.2, 63, 41.8, 4.0).or(sCapsule(63, 41.8, 82, 41.2, 4.0))
	c.stamp(band, trimDark, 2)
	c.paintShape(band, sCapsule(43, 39.4, 64, 39.8, 1.7), trimMid)
	c.paintShape(band, sCapsule(65, 39.8, 81, 39.3, 1.7), trimLight)
	c.paintShape(band, sCapsule(42, 44.0, 82, 44.0, 1.0), deep)
	for _, sx := range []float64{49, 60, 71} {
		c.paintShape(band, sEllipse(sx, 41.4, 1.0, 1.0, 0), light)
	}
	// Small front-side stud on the band.
	stud := sEllipse(76, 41.4, 2.6, 2.2, 0)
	c.stamp(band.and(stud), light, 1)
	c.paintShape(band, sEllipse(76, 41.4, 1.0, 0.8, 0), deep)

	// Short neat curved academic visor/bill.
	bill := sPoly(
		sPoint{75, 39.0}, sPoint{86, 39.2}, sPoint{96, 41.2}, sPoint{104, 43.8},
		sPoint{105, 46.2}, sPoint{100, 48.0}, sPoint{90, 47.8}, sPoint{81, 46.4},
		sPoint{74, 44.2},
	)
	c.stamp(bill, visor, 2)
	c.paintShape(bill, sCapsule(81, 41.2, 100, 43.2, 1.8), trimMid)
	c.paintShape(bill, sCapsule(88, 40.8, 101, 42.8, 0.8), visorHi)
	c.paintShape(bill, sCapsule(79, 46.2, 101, 46.8, 1.2), deep)
}

func drawRangerHoodSide(c *sideCanvas) {
	base := rgb(0x679468)
	dark := rgb(0x39643c)
	olive := rgb(0x6a7042)
	light := rgb(0x94b284)
	hi := rgb(0xc8d6a4)
	deep := rgb(0x2e4036)
	brown := rgb(0x6e4a32)
	leather := rgb(0x9a6a3c)
	leatherHi := rgb(0xd0a068)
	tan := rgb(0xdcc49a)
	tanHi := rgb(0xf2e2ba)

	// Flared shoulder drape / cowl resting on the shoulders.
	drape := sPoly(
		sPoint{18, 86}, sPoint{21, 78}, sPoint{31, 72}, sPoint{48, 73},
		sPoint{66, 75}, sPoint{79, 79}, sPoint{86, 85}, sPoint{82, 90},
		sPoint{64, 91}, sPoint{42, 90}, sPoint{26, 89},
	)
	c.stamp(drape, dark, 2)
	c.paintShape(drape, sEllipse(51, 82, 27, 5.4, 1), base)
	c.paintShape(drape, sCapsule(26, 85, 42, 88, 2.3), olive)
	c.paintShape(drape, sCapsule(56, 81, 78, 86, 1.9), olive)
	c.paintShape(drape, sCapsule(60, 87, 78, 88, 1.2), deep)
	c.paintShape(drape, sCapsule(26, 80, 38, 77, 1.0), light)
	c.paintShape(drape, sCapsule(44, 88.5, 66, 89.5, 0.8), olive)
	c.paintShape(drape, sCapsule(80, 83, 84, 86, 1.0), light)

	// Hood shell with a C-shaped profile face opening on the right and a long
	// pointed peak flopped back over the crown.
	hood := sPoly(
		sPoint{27, 87}, sPoint{24, 76}, sPoint{24, 64}, sPoint{28, 52},
		sPoint{34, 40}, sPoint{42, 30}, sPoint{46, 21}, sPoint{44, 14},
		sPoint{37, 10}, sPoint{24, 9}, sPoint{30, 13}, sPoint{40, 16},
		sPoint{50, 17}, sPoint{60, 19}, sPoint{70, 23}, sPoint{79, 29},
		sPoint{89, 37}, sPoint{84, 40}, sPoint{77, 41.5},
		sPoint{73, 46}, sPoint{70, 53}, sPoint{69.5, 61}, sPoint{71, 67},
		sPoint{74, 72}, sPoint{79, 76}, sPoint{81, 79},
		sPoint{78, 86}, sPoint{70, 89}, sPoint{54, 89}, sPoint{38, 88},
	)
	c.stamp(hood, base, 2)
	// Broad shading on the back/underside with curved fabric folds.
	c.paintShape(hood, sCapsule(29, 54, 33, 68, 5.0), dark)
	c.paintShape(hood, sCapsule(33, 68, 32, 82, 4.4), dark)
	c.paintShape(hood, sCapsule(36, 82, 66, 86, 3.4), olive)
	c.paintShape(hood, sCapsule(44, 33, 53, 22, 3.4), light)
	c.paintShape(hood, sCapsule(56, 21, 72, 27, 2.6), olive)
	c.paintShape(hood, sCapsule(74, 28, 84, 34, 1.8), olive)
	c.paintShape(hood, sCapsule(42, 44, 40, 60, 2.0), olive)
	c.paintShape(hood, sCapsule(40, 60, 46, 79, 1.8), deep)
	c.paintShape(hood, sCapsule(54, 41, 57, 62, 1.8), dark)
	c.paintShape(hood, sCapsule(57, 62, 60, 80, 1.6), dark)
	c.paintShape(hood, sCapsule(64, 47, 66, 78, 1.4), dark)
	c.paintShape(hood, sCapsule(34, 76, 46, 80, 1.3), olive)
	c.paintShape(hood, sCapsule(50, 76, 62, 82, 1.2), olive)
	// Rim highlight tracing the face opening (brow lip down to chin).
	rimPts := []sPoint{{87, 38}, {78, 40.5}, {73.5, 46}, {70.5, 53}, {70, 61}, {71.5, 67}, {74.5, 72}, {79.5, 76.5}, {81, 79}}
	for i := 0; i+1 < len(rimPts); i++ {
		a, b := rimPts[i], rimPts[i+1]
		c.paintShape(hood, sCapsule(a.x, a.y, b.x, b.y, 2.2), light)
	}
	for i := 0; i+1 < len(rimPts); i++ {
		a, b := rimPts[i], rimPts[i+1]
		c.paintShape(hood, sCapsule(a.x, a.y, b.x, b.y, 0.85), hi)
	}
	// Inner shadow just inside the rim opening.
	inner := []sPoint{{82, 40.5}, {75, 43}, {70.5, 49}, {67.5, 56}, {67.2, 63}, {69, 69}, {73, 75}}
	for i := 0; i+1 < len(inner); i++ {
		a, b := inner[i], inner[i+1]
		c.paintShape(hood, sCapsule(a.x, a.y, b.x, b.y, 1.1), dark)
	}
	// Folded peak tip in pale cloth with a bright top edge.
	c.paintShape(hood, sCapsule(29, 11, 44, 14.5, 1.8), tan)
	c.paintShape(hood, sCapsule(31, 10.2, 43, 13.2, 0.75), tanHi)
	c.paintShape(hood, sCapsule(46, 17, 54, 19, 0.9), hi)
	c.paintShape(hood, sCapsule(60, 20, 72, 26, 0.8), light)
	// Leather clasp/toggle at the collar edge.
	clasp := sEllipse(73, 83, 3.4, 2.8, 0)
	c.stamp(hood.and(sEllipse(73, 83, 5.0, 4.2, 0)), leather, 1)
	c.paintShape(hood, clasp, leather)
	c.paintShape(hood, sEllipse(72, 82, 1.4, 1.0, 0), leatherHi)
	c.paintShape(hood, sCapsule(68, 79, 61, 76, 0.8), brown)
}

func drawIronHelmSide(c *sideCanvas) {
	mid := rgb(0x8e969e)
	dark := rgb(0x626a72)
	deep := rgb(0x3a4048)
	steelHi := rgb(0xc8c8c0)
	cool := rgb(0x9ec8cc)
	glint := rgb(0xd8f4f4)
	redDark := rgb(0x6a2430)
	red := rgb(0xa03038)
	redHi := rgb(0xd04848)
	redGlow := rgb(0xf07068)
	slit := rgb(0x201a18)

	// Flowing red crest plume behind the helm dome.
	plume := sCapsule(68, 18, 56, 11, 5.0).
		or(sCapsule(56, 11, 42, 9, 4.6)).
		or(sCapsule(42, 9, 30, 12, 4.0)).
		or(sCapsule(30, 12, 21, 19, 3.4)).
		or(sCapsule(21, 19, 16, 29, 2.8)).
		or(sCapsule(16, 29, 18, 38, 2.0))
	c.stamp(plume, red, 2)
	c.paint(plume.and(sCapsule(62, 9, 38, 6.5, 1.8)), redHi)
	c.paint(plume.and(sCapsule(38, 10, 22, 18, 1.4)), redHi)
	c.paint(plume.and(sCapsule(20, 22, 15, 33, 1.1)), redGlow)
	c.paint(plume.and(sCapsule(62, 15, 40, 13.5, 1.8)), redDark)
	c.paint(plume.and(sCapsule(36, 16, 21, 26, 1.4)), redDark)
	c.paint(plume.and(sCapsule(48, 13, 60, 14, 1.0)), redDark)
	c.paint(plume.and(sCapsule(54, 10.5, 44, 9.6, 0.7)), redGlow)

	// Full profile helm shell covering the whole head down to the neck guard.
	shell := sPoly(
		sPoint{34, 74}, sPoint{33, 64}, sPoint{35, 52}, sPoint{39, 40},
		sPoint{47, 28}, sPoint{56, 21}, sPoint{67, 17}, sPoint{78, 17},
		sPoint{88, 22}, sPoint{93, 30}, sPoint{96, 37}, sPoint{100, 44},
		sPoint{99, 50}, sPoint{96, 56}, sPoint{95, 63}, sPoint{91, 71},
		sPoint{85, 77}, sPoint{74, 81}, sPoint{60, 82}, sPoint{46, 81},
		sPoint{37, 78},
	)
	c.stamp(shell, mid, 2)
	// Broad shading: back/underside darker, top/front lit.
	c.paintShape(shell, sPoly(sPoint{33, 52}, sPoint{52, 44}, sPoint{62, 68}, sPoint{68, 83}, sPoint{34, 83}), dark)
	c.paintShape(shell, sPoly(sPoint{34, 72}, sPoint{58, 74}, sPoint{66, 82}, sPoint{36, 83}), deep)
	c.paintShape(shell, sCapsule(54, 28, 72, 20, 4.4), steelHi)
	c.paintShape(shell, sCapsule(74, 21, 86, 27, 2.4), cool)
	c.paintShape(shell, sCapsule(66, 23, 78, 21, 1.3), glint)
	c.paintShape(shell, sCapsule(88, 31, 93, 44, 2.2), cool)
	c.paintShape(shell, sCapsule(89, 58, 84, 72, 3.0), steelHi)
	c.paintShape(shell, sCapsule(78, 75, 68, 80, 2.2), steelHi)
	c.paintShape(shell, sCapsule(58, 62, 61, 80, 2.4), dark)
	c.paintShape(shell, sCapsule(46, 50, 48, 76, 2.8), dark)

	// Raised brow plate above the visor slit.
	c.paintShape(shell, sCapsule(76, 47.5, 94, 45.5, 1.8), steelHi)
	c.paintShape(shell, sCapsule(78, 49.5, 95, 47.8, 0.8), dark)
	// Profile T-visor eye slit plus the vertical nasal opening near the front edge.
	visor := sPoly(sPoint{74, 52}, sPoint{97, 50}, sPoint{98, 55.5}, sPoint{77, 59.5})
	c.paintShape(shell, visor, slit)
	nasal := sPoly(sPoint{90, 58}, sPoint{94.5, 57}, sPoint{92, 69}, sPoint{87.5, 69.5})
	c.paintShape(shell, nasal, slit)
	c.paintShape(shell, sCapsule(79, 60.4, 97, 56.4, 1.1), deep)
	c.paintShape(shell, sCapsule(93, 55, 96, 57, 0.8), dark)

	// Faceplate seam line, hinge rivet and cheek plate rivets.
	c.paintShape(shell, sCapsule(88, 26, 86, 43, 0.9), deep)
	c.paintShape(shell, sCapsule(86, 43, 84, 59, 0.9), deep)
	c.paintShape(shell, sCapsule(84, 59, 79, 76, 0.9), deep)
	c.paintShape(shell, sCapsule(89, 27, 87, 42, 0.5), steelHi)
	c.paintShape(shell, sEllipse(86.5, 38, 2.2, 2.2, 0), steelHi)
	c.paintShape(shell, sEllipse(86.5, 38, 0.9, 0.9, 0), deep)
	for _, rv := range [][2]float64{{83.5, 49}, {81.5, 63}, {77, 73}} {
		c.paintShape(shell, sEllipse(rv[0], rv[1], 1.2, 1.2, 0), steelHi)
		c.paintShape(shell, sEllipse(rv[0], rv[1], 0.5, 0.5, 0), deep)
	}

	// Heavy brow ridge / nasal keel on the front edge.
	c.paintShape(shell, sCapsule(92, 32, 99, 46, 1.8), steelHi)
	c.paintShape(shell, sCapsule(99, 49, 96, 61, 1.7), deep)
	c.paintShape(shell, sCapsule(97, 44, 98.5, 52, 0.8), glint)

	// Cheek breathing holes.
	for _, hole := range [][2]float64{{85, 64}, {88, 63}, {86, 70}, {83, 72}} {
		c.paintShape(shell, sEllipse(hole[0], hole[1], 1.1, 1.1, 0), deep)
	}
	// Neck guard plates and rim highlights.
	c.paintShape(shell, sCapsule(35, 76, 64, 80, 1.2), deep)
	c.paintShape(shell, sCapsule(37, 73, 60, 77, 1.0), steelHi)
	c.paintShape(shell, sCapsule(42, 80, 68, 81, 0.9), deep)
	for _, rv := range [][2]float64{{41, 77}, {52, 79}, {62, 79.5}} {
		c.paintShape(shell, sEllipse(rv[0], rv[1], 1.0, 1.0, 0), steelHi)
	}
	// Top comb ridge holding the crest.
	c.paintShape(shell, sCapsule(54, 18.5, 72, 16.5, 1.8), steelHi)
	c.paintShape(shell, sCapsule(56, 21.5, 72, 19.5, 1.0), deep)
}

// ensure color import stays used even if palette helpers change.
var _ = color.NRGBA{}
