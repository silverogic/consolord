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
	deep := rgb(0x303060)
	mid := rgb(0x306090)
	light := rgb(0x6090c0)
	accent := rgb(0x6060c0)
	darker := rgb(0x303030)
	goldDark := rgb(0x906030)
	gold := rgb(0xc09030)
	goldHi := rgb(0xf0c060)

	brim := sEllipse(66, 43, 41, 6.5, 4)
	cone := sPoly(
		sPoint{40, 41}, sPoint{43, 32}, sPoint{50, 24}, sPoint{60, 17},
		sPoint{72, 13}, sPoint{84, 12}, sPoint{95, 15}, sPoint{104, 20},
		sPoint{110, 27}, sPoint{103, 26}, sPoint{95, 21}, sPoint{87, 20},
		sPoint{81, 23}, sPoint{77, 29}, sPoint{80, 34}, sPoint{86, 39}, sPoint{87, 42},
	)

	// Brim (stamped first, cone overlaps its base).
	c.stamp(brim, mid, 2)
	c.paint(brim.and(sEllipse(60, 39, 34, 4.5, 4)), light)
	c.paint(brim.and(sEllipse(70, 47, 34, 4.5, 4)), deep)
	c.paint(brim.and(sCapsule(34, 39, 48, 37, 1.1)), accent)

	// Cone.
	c.stamp(cone, mid, 2)
	// Deep shadow along the lower/right bend and underside.
	c.paint(cone.and(sCapsule(84, 22, 78, 38, 4.5)), deep)
	c.paint(cone.and(sCapsule(80, 20, 100, 22, 2.5)), darker)
	// Lit upper-left slope and bent tip highlight.
	c.paint(cone.and(sCapsule(50, 27, 68, 16, 3.8)), light)
	c.paint(cone.and(sCapsule(76, 14, 94, 16, 2.4)), light)
	// Cool lit edge on the bent tip.
	c.paint(cone.and(sCapsule(88, 13, 100, 17, 1.1)), accent)
	// Subtle wrinkle folds.
	c.paint(cone.and(sCapsule(57, 26, 64, 35, 0.9)), deep)
	c.paint(cone.and(sCapsule(70, 21, 73, 32, 0.9)), deep)

	// Gold hat band wrapping the cone base.
	band := sCapsule(41, 37, 58, 35, 3.2).or(sCapsule(58, 35, 78, 34, 3.2)).or(sCapsule(78, 34, 87, 34, 3.2))
	c.paint(cone.and(band), goldDark)
	c.paint(cone.and(sCapsule(43, 35, 60, 33, 1.1)), gold)
	c.paint(cone.and(sCapsule(62, 33, 78, 32, 1.1)), goldHi)
	c.paint(cone.and(sCapsule(43, 39, 84, 37, 0.8)), goldDark)
	// Buckle at the front of the band.
	buckle := sEllipse(74, 33.5, 4.2, 3.6, 0)
	c.stamp(cone.and(buckle), gold, 1)
	c.paint(cone.and(buckle.and(sEllipse(74, 33.5, 1.6, 1.4, 0))), goldDark)
	c.paint(cone.and(sCapsule(71, 31, 76, 30.5, 0.7)), goldHi)
}

func drawStrawHatSide(c *sideCanvas) {
	midStraw := rgb(0xc09060)
	darkStraw := rgb(0x906030)
	lightStraw := rgb(0xf0c090)
	olive := rgb(0x909060)
	brightOlive := rgb(0xc0c060)
	bandBrown := rgb(0x906060)
	bandDark := rgb(0x603030)
	accent := rgb(0xf0c060)

	brim := sEllipse(66, 42, 43, 6.5, 8)
	crownRaw := sEllipse(62, 29, 20, 15.5, 6)
	crown := crownRaw.and(func(x, y float64) bool { return y <= 40.5 })

	// Wide drooping brim, dipping at the forward edge.
	c.stamp(brim, midStraw, 2)
	c.paint(brim.and(sEllipse(61, 37, 38, 4.8, 8)), lightStraw)
	c.paint(brim.and(sEllipse(69, 47.5, 39, 4.6, 8)), darkStraw)
	c.paint(brim.and(sEllipse(66, 46, 36, 1.6, 8)), olive)
	// Woven straw hatch marks along the brim.
	for _, seg := range [][4]float64{
		{30, 37, 36, 41}, {40, 35, 46, 40}, {51, 35, 56, 39}, {62, 35, 66, 39},
		{73, 36, 77, 40}, {84, 38, 88, 42}, {95, 40, 98, 44},
	} {
		c.paint(brim.and(sCapsule(seg[0], seg[1], seg[2], seg[3], 0.8)), darkStraw)
	}

	// Rounded straw crown rising from the brim.
	c.stamp(crown, midStraw, 2)
	c.paint(crown.and(sEllipse(55, 23, 14, 10, 10)), lightStraw)
	c.paint(crown.and(sEllipse(71, 33, 11, 12, 6)), darkStraw)
	c.paint(crown.and(sEllipse(51, 20, 7, 4, 10)), brightOlive)
	// Crown weave rows.
	c.paint(crown.and(sCapsule(44, 27, 77, 24, 0.8)), olive)
	c.paint(crown.and(sCapsule(44, 31, 79, 29, 0.8)), darkStraw)
	c.paint(crown.and(sCapsule(45, 22, 73, 19, 0.8)), olive)
	c.paint(crown.and(sCapsule(48, 35, 79, 34, 0.8)), darkStraw)

	// Brown ribbon band around the crown base.
	band := sCapsule(43, 36, 60, 35.5, 3).or(sCapsule(60, 35.5, 80, 36, 3))
	c.paint(crown.and(band), bandBrown)
	c.paint(crown.and(sCapsule(46, 34.5, 62, 34, 1)), accent)
	c.paint(crown.and(sCapsule(44, 38.5, 80, 39, 0.8)), bandDark)
	// Ribbon tails trailing off the back-left.
	tail := sPoly(sPoint{43, 37}, sPoint{35, 44}, sPoint{37, 46.5}, sPoint{46, 40})
	c.stamp(tail, bandBrown, 2)
	c.paint(tail.and(sCapsule(42, 38.5, 37, 44, 0.8)), bandDark)
	// Ribbon knot on the crown.
	c.stamp(crown.and(sEllipse(45, 36, 3.4, 3.2, 0)), bandBrown, 1)
	c.paint(crown.and(sEllipse(44.5, 35, 1.3, 1, 0)), accent)
}

func drawTricornHatSide(c *sideCanvas) {
	maroonDeep := rgb(0x300000)
	maroonDark := rgb(0x600030)
	maroon := rgb(0x903030)
	maroonLight := rgb(0xc06030)
	goldDark := rgb(0x906000)
	gold := rgb(0xc09030)
	goldHi := rgb(0xf0c090)
	cream := rgb(0xf0f0c0)
	creamShade := rgb(0xc09060)
	olive := rgb(0x909060)

	body := sPoly(
		sPoint{112, 27}, sPoint{104, 22}, sPoint{94, 17}, sPoint{82, 13},
		sPoint{68, 12}, sPoint{54, 14}, sPoint{42, 19}, sPoint{32, 25}, sPoint{22, 30},
		sPoint{30, 35}, sPoint{42, 39}, sPoint{54, 43}, sPoint{66, 45},
		sPoint{78, 43}, sPoint{90, 38}, sPoint{101, 32}, sPoint{110, 28},
	)

	// Upturned tricorn brim + crown silhouette.
	c.stamp(body, maroonDark, 2)
	// Rich maroon top-lit folds and deep shadow under the brim.
	c.paint(body.and(sCapsule(64, 16, 102, 25, 7)), maroon)
	c.paint(body.and(sCapsule(58, 15, 34, 27, 6)), maroon)
	c.paint(body.and(sCapsule(66, 42, 104, 31, 3.5)), maroonDeep)
	c.paint(body.and(sCapsule(28, 30, 52, 41, 3)), maroonDeep)
	// Fold creases radiating from the crown to the front and back peaks.
	c.paint(body.and(sCapsule(62, 14, 106, 24, 0.9)), maroonDeep)
	c.paint(body.and(sCapsule(60, 16, 27, 29, 0.9)), maroonDeep)
	c.paint(body.and(sCapsule(66, 19, 98, 28, 0.8)), maroonLight)
	// Crown sheen.
	c.paint(body.and(sEllipse(68, 19, 11, 4, 8)), maroonLight)
	c.paint(body.and(sEllipse(65, 17, 6, 1.8, 6)), goldHi)

	// Cream plume sweeping up and back from the hatband (visible above the crown).
	feather := sCapsule(58, 22, 49, 18, 3.4).
		or(sCapsule(49, 18, 40, 16, 3.6)).
		or(sCapsule(40, 16, 31, 17, 3.2)).
		or(sCapsule(31, 17, 24, 22, 2.4)).
		or(sCapsule(24, 22, 19, 28, 1.7))
	c.stamp(feather, cream, 2)
	c.paint(feather.and(sCapsule(53, 17.5, 38, 14, 1.1)), goldHi)
	c.paint(feather.and(sCapsule(37, 17.5, 22, 24, 1.1)), creamShade)
	c.paint(feather.and(sCapsule(27, 22, 20, 28, 0.9)), olive)
	// Feather barb notches.
	for _, n := range [][2]float64{{47, 15.5}, {40, 13.8}, {33, 15.2}} {
		c.paint(feather.and(sCapsule(n[0], n[1], n[0]-2.5, n[1]-2.2, 0.8)), maroonDark)
	}

	// Gold braid along the lower brim edge.
	braid := sBand(
		sPoint{28, 32}, sPoint{46, 40}, sPoint{68, 42}, sPoint{98, 31}, 2.2,
	)
	c.paint(body.and(braid), goldDark)
	c.paint(body.and(sBand(sPoint{29, 31}, sPoint{46, 38.5}, sPoint{68, 40.5}, sPoint{97, 29.5}, 0.9)), gold)
	c.paint(body.and(sBand(sPoint{52, 39}, sPoint{72, 39.5}, sPoint{88, 35}, sPoint{94, 32}, 0.6)), goldHi)

	// Front cockade / clasp.
	cockade := sEllipse(91, 30.5, 4, 3.4, -20)
	c.stamp(body.and(cockade), gold, 1)
	c.paint(body.and(cockade.and(sEllipse(91, 30.5, 1.5, 1.2, -20))), maroonDeep)
	c.paint(body.and(sCapsule(89, 28.5, 93, 28, 0.6)), goldHi)
}

func drawScholarCapSide(c *sideCanvas) {
	deep := rgb(0x300030)
	dark := rgb(0x603060)
	base := rgb(0x603030)
	mid := rgb(0x903060)
	light := rgb(0x906060)

	// Soft puffy academic tam leaning slightly back.
	crown := sEllipse(55, 28, 27, 15.5, -8).or(sEllipse(48, 34, 19, 11, -6))
	// Keep the crown above the brow band line.
	crown = crown.and(func(x, y float64) bool { return y <= 43 })

	// Band hugging the forehead.
	band := sCapsule(39, 41, 62, 42, 4.3).or(sCapsule(62, 42, 85, 42, 4.3))

	// Stiff forward-projecting scholar brim/bill.
	bill := sPoly(
		sPoint{77, 38.5}, sPoint{92, 38.5}, sPoint{101, 40}, sPoint{107, 43},
		sPoint{108, 46.5}, sPoint{104, 50}, sPoint{94, 51.5}, sPoint{83, 50}, sPoint{75, 45.5},
	)

	c.stamp(crown, base, 2)
	// Puffy panels and highlights.
	c.paint(crown.and(sEllipse(54, 24, 17, 10, -10)), mid)
	c.paint(crown.and(sEllipse(44, 21, 10, 5, -10)), light)
	c.paint(crown.and(sEllipse(62, 36, 18, 7, -4)), dark)
	c.paint(crown.and(sEllipse(35, 33, 8, 9, -5)), deep)
	c.paint(crown.and(sCapsule(40, 24, 61, 18, 0.9)), dark)
	c.paint(crown.and(sCapsule(52, 16, 70, 24, 0.9)), dark)
	c.paint(crown.and(sCapsule(44, 30, 62, 34, 0.8)), deep)
	// Small top button.
	btn := sEllipse(55, 14.5, 3.2, 2.2, -8)
	c.stamp(btn, light, 1)
	c.paint(btn.and(sEllipse(55, 14.5, 1.4, 0.9, -8)), dark)

	// Forehead band.
	c.stamp(band, dark, 2)
	c.paint(band.and(sCapsule(42, 39.5, 82, 40, 1.2)), mid)
	c.paint(band.and(sCapsule(40, 44, 84, 44.5, 1)), deep)
	// Tiny brass-like trim studs on the band.
	for _, sx := range []float64{48, 60, 72} {
		c.paint(band.and(sEllipse(sx, 41.5, 1, 1, 0)), light)
	}

	// Forward bill, drawn over the band front.
	c.stamp(bill, dark, 2)
	c.paint(bill.and(sCapsule(82, 41.5, 103, 43, 2.4)), mid)
	c.paint(bill.and(sCapsule(84, 48, 103, 48.5, 1.6)), deep)
	c.paint(bill.and(sCapsule(94, 42, 105, 44, 1.0)), light)
	c.paint(bill.and(sCapsule(85, 44, 100, 45, 0.7)), dark)
}

func drawRangerHoodSide(c *sideCanvas) {
	base := rgb(0x609060)
	dark := rgb(0x306030)
	olive := rgb(0x606030)
	light := rgb(0x909060)
	hi := rgb(0xc0c090)
	deep := rgb(0x303030)
	brown := rgb(0x603030)
	leather := rgb(0x906030)
	leatherHi := rgb(0xc09060)

	// Hood shell: solid crown/back with a C-shaped profile face opening on the right.
	hood := sPoly(
		sPoint{28, 84}, sPoint{26, 73}, sPoint{28, 61}, sPoint{32, 47},
		sPoint{38, 33}, sPoint{40, 20}, sPoint{35, 13}, sPoint{49, 15},
		sPoint{62, 18}, sPoint{74, 26}, sPoint{83, 35}, sPoint{89, 41},
		sPoint{83, 43}, sPoint{77, 45}, sPoint{73, 49}, sPoint{71, 55},
		sPoint{70, 62}, sPoint{71, 68}, sPoint{74, 73}, sPoint{77, 77},
		sPoint{74, 82}, sPoint{69, 86}, sPoint{55, 88}, sPoint{40, 87},
	)
	// Little folded peak highlight shape trailing off the back-top.
	c.stamp(hood, base, 2)
	// Shaded back/underside and collar folds.
	c.paint(hood.and(sCapsule(30, 52, 33, 83, 5)), dark)
	c.paint(hood.and(sCapsule(35, 76, 67, 84, 4)), dark)
	c.paint(hood.and(sCapsule(42, 33, 54, 22, 3.5)), light)
	c.paint(hood.and(sCapsule(56, 21, 72, 30, 2.6)), olive)
	c.paint(hood.and(sCapsule(74, 29, 84, 37, 1.8)), olive)
	c.paint(hood.and(sCapsule(48, 36, 46, 62, 2.2)), olive)
	c.paint(hood.and(sCapsule(45, 58, 52, 79, 1.8)), deep)
	c.paint(hood.and(sCapsule(54, 38, 58, 68, 1.8)), dark)
	c.paint(hood.and(sCapsule(64, 48, 66, 78, 1.6)), dark)
	// Rim highlight tracing the face opening (brow lip down to chin).
	rimPts := []sPoint{{85, 42}, {77, 45.5}, {72.5, 51}, {70, 57}, {69.5, 63}, {71, 69}, {75, 74.5}, {77, 78}}
	for i := 0; i+1 < len(rimPts); i++ {
		a, b := rimPts[i], rimPts[i+1]
		c.paintShape(hood, sCapsule(a.x, a.y, b.x, b.y, 2.2), light)
	}
	for i := 0; i+1 < len(rimPts); i++ {
		a, b := rimPts[i], rimPts[i+1]
		c.paintShape(hood, sCapsule(a.x, a.y, b.x, b.y, 0.9), hi)
	}
	// Inner shadow just inside the rim opening.
	inner := []sPoint{{82, 44}, {75, 47}, {71, 53}, {68.5, 60}, {68.5, 65}, {70, 71}, {73, 76}}
	for i := 0; i+1 < len(inner); i++ {
		a, b := inner[i], inner[i+1]
		c.paintShape(hood, sCapsule(a.x, a.y, b.x, b.y, 1.1), dark)
	}
	// Folded peak highlight.
	c.paintShape(hood, sCapsule(39, 16, 46, 16, 1.4), hi)
	c.paintShape(hood, sCapsule(38, 18, 43, 20, 1.0), light)
	// Leather clasp/toggle at the collar edge.
	clasp := sEllipse(68, 81, 3.4, 2.8, 0)
	c.stamp(hood.and(sEllipse(68, 81, 5.2, 4.4, 0)), leather, 1)
	c.paint(hood.and(clasp), leather)
	c.paint(hood.and(sEllipse(67, 80, 1.4, 1.0, 0)), leatherHi)
	c.paint(hood.and(sCapsule(63, 77, 56, 74, 0.8)), brown)
}

func drawIronHelmSide(c *sideCanvas) {
	mid := rgb(0x909090)
	dark := rgb(0x606060)
	deep := rgb(0x303030)
	steelHi := rgb(0xc8b8a0)
	cool := rgb(0x90c0c0)
	glint := rgb(0xc0f0f0)
	redDark := rgb(0x603030)
	red := rgb(0x903030)
	redHi := rgb(0xc03030)
	redGlow := rgb(0xf06060)
	slit := rgb(0x231b17)

	shell := sPoly(
		sPoint{64, 15}, sPoint{78, 17}, sPoint{88, 24}, sPoint{93, 34},
		sPoint{97, 44}, sPoint{98, 50}, sPoint{96, 58}, sPoint{92, 66},
		sPoint{86, 73}, sPoint{78, 79}, sPoint{70, 84}, sPoint{56, 87},
		sPoint{38, 87}, sPoint{28, 84}, sPoint{30, 76}, sPoint{33, 64},
		sPoint{35, 48}, sPoint{40, 32}, sPoint{48, 20},
	)

	// Flowing red crest plume behind the helm (drawn behind the dome).
	plume := sCapsule(63, 17, 54, 14, 4.8).
		or(sCapsule(54, 14, 44, 14, 4.3)).
		or(sCapsule(44, 14, 35, 18, 3.8)).
		or(sCapsule(35, 18, 27, 25, 3.2)).
		or(sCapsule(27, 25, 21, 34, 2.6)).
		or(sCapsule(21, 34, 17, 43, 1.9))
	c.stamp(plume, red, 2)
	c.paint(plume.and(sCapsule(58, 12.5, 40, 12.5, 1.8)), redHi)
	c.paint(plume.and(sCapsule(38, 15, 28, 22, 1.2)), redHi)
	c.paint(plume.and(sCapsule(26, 24, 19, 35, 1.0)), redGlow)
	c.paint(plume.and(sCapsule(60, 20, 34, 21, 1.6)), redDark)
	c.paint(plume.and(sCapsule(33, 23, 21, 36, 1.2)), redDark)
	c.paint(plume.and(sCapsule(43, 18, 55, 18, 1.0)), redDark)

	// Full helm shell.
	c.stamp(shell, mid, 2)
	// Broad shading: back/underside darker, front/top lit.
	c.paint(shell.and(sPoly(sPoint{28, 52}, sPoint{48, 46}, sPoint{56, 70}, sPoint{66, 88}, sPoint{26, 88})), dark)
	c.paint(shell.and(sPoly(sPoint{28, 72}, sPoint{52, 74}, sPoint{58, 88}, sPoint{26, 88})), deep)
	c.paint(shell.and(sCapsule(50, 26, 70, 20, 4.6)), steelHi)
	c.paint(shell.and(sCapsule(74, 21, 86, 27, 2.6)), cool)
	c.paint(shell.and(sCapsule(69, 23, 78, 22, 1.5)), glint)
	c.paint(shell.and(sCapsule(86, 30, 92, 44, 2.2)), cool)
	c.paint(shell.and(sCapsule(88, 54, 84, 70, 3.6)), steelHi)
	c.paint(shell.and(sCapsule(78, 74, 68, 82, 2.4)), steelHi)
	c.paint(shell.and(sCapsule(58, 60, 62, 82, 2.6)), dark)
	c.paint(shell.and(sCapsule(46, 48, 48, 76, 3.2)), dark)

	// Faceplate seam line and hinge rivet.
	c.paint(shell.and(sCapsule(74, 20, 76, 38, 1.0)), deep)
	c.paint(shell.and(sCapsule(76, 38, 74, 58, 1.0)), deep)
	c.paint(shell.and(sCapsule(74, 58, 80, 74, 1.0)), deep)
	rivet := sEllipse(75, 35, 2.2, 2.2, 0)
	c.paint(shell.and(rivet), steelHi)
	c.paint(shell.and(sEllipse(75, 35, 0.9, 0.9, 0)), deep)

	// Profile visor eye slit cut across the faceplate.
	visor := sPoly(sPoint{77, 47}, sPoint{95, 46}, sPoint{97, 51}, sPoint{80, 53})
	c.paint(shell.and(visor), slit)
	c.paint(shell.and(sCapsule(78, 45, 94, 44, 1.2)), steelHi)
	c.paint(shell.and(sCapsule(80, 54, 96, 52.5, 1.1)), deep)
	// Heavy brow ridge / nasal keel on the front edge.
	c.paint(shell.and(sCapsule(92, 34, 97, 48, 1.6)), steelHi)
	c.paint(shell.and(sCapsule(97, 49, 94, 60, 1.5)), deep)

	// Cheek breathing holes.
	for _, hole := range [][2]float64{{85, 59}, {90, 58}, {86, 64}, {91, 63}, {87, 69}} {
		c.paint(shell.and(sEllipse(hole[0], hole[1], 1.2, 1.2, 0)), deep)
	}

	// Neck guard plate lines and rim highlight.
	c.paint(shell.and(sCapsule(32, 79, 62, 84, 1.2)), deep)
	c.paint(shell.and(sCapsule(34, 76, 58, 80, 1.1)), steelHi)
	c.paint(shell.and(sCapsule(40, 84, 68, 84, 0.9)), deep)
	// Top comb ridge holding the crest.
	c.paint(shell.and(sCapsule(54, 17, 72, 17, 1.6)), steelHi)
	c.paint(shell.and(sCapsule(56, 20, 72, 20, 1.0)), deep)
}

// ensure color import stays used even if palette helpers change.
var _ = color.NRGBA{}
