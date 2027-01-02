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
	removeStrayPixels(c.img)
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

// catmullPoint evaluates a uniform Catmull-Rom segment at t in [0,1].
func catmullPoint(p0, p1, p2, p3 sPoint, t float64) sPoint {
	t2, t3 := t*t, t*t*t
	f := func(a, b, c, d float64) float64 {
		return 0.5 * ((2 * b) + (-a+c)*t + (2*a-5*b+4*c-d)*t2 + (-a+3*b-3*c+d)*t3)
	}
	return sPoint{f(p0.x, p1.x, p2.x, p3.x), f(p0.y, p1.y, p2.y, p3.y)}
}

func sampleClosedCurve(pts []sPoint, perSeg int) []sPoint {
	n := len(pts)
	out := make([]sPoint, 0, n*perSeg)
	for i := 0; i < n; i++ {
		p0 := pts[(i-1+n)%n]
		p1 := pts[i]
		p2 := pts[(i+1)%n]
		p3 := pts[(i+2)%n]
		for s := 0; s < perSeg; s++ {
			out = append(out, catmullPoint(p0, p1, p2, p3, float64(s)/float64(perSeg)))
		}
	}
	return out
}

func sampleOpenCurve(pts []sPoint, perSeg int) []sPoint {
	n := len(pts)
	if n == 0 {
		return nil
	}
	if n == 1 {
		return []sPoint{pts[0]}
	}
	out := make([]sPoint, 0, (n-1)*perSeg+1)
	for i := 0; i < n-1; i++ {
		p0 := pts[max(0, i-1)]
		p1 := pts[i]
		p2 := pts[i+1]
		p3 := pts[min(n-1, i+2)]
		for s := 0; s < perSeg; s++ {
			out = append(out, catmullPoint(p0, p1, p2, p3, float64(s)/float64(perSeg)))
		}
	}
	out = append(out, pts[n-1])
	return out
}

// sClosedCurve builds a filled smooth closed curve through pts.
func sClosedCurve(pts ...sPoint) sPred {
	return sPoly(sampleClosedCurve(pts, 6)...)
}

// sOpenCurveRegion closes a smooth open curve with extra points to form a filled region.
func sOpenCurveRegion(pts []sPoint, extra ...sPoint) sPred {
	sampled := sampleOpenCurve(pts, 6)
	sampled = append(sampled, extra...)
	return sPoly(sampled...)
}

// sRibbon builds a smooth tapered stroke through pts with per-control-point radii.
func sRibbon(pts []sPoint, radii []float64) sPred {
	if len(pts) == 0 {
		return func(x, y float64) bool { return false }
	}
	sampled := sampleOpenCurve(pts, 4)
	n := len(sampled)
	radiusAt := func(t float64) float64 {
		if len(radii) == 1 {
			return radii[0]
		}
		f := t * float64(len(radii)-1)
		i := int(math.Floor(f))
		if i >= len(radii)-1 {
			return radii[len(radii)-1]
		}
		frac := f - float64(i)
		return radii[i]*(1-frac) + radii[i+1]*frac
	}
	var out sPred = func(x, y float64) bool { return false }
	for i := 0; i < n-1; i++ {
		t0 := float64(i) / float64(n-1)
		t1 := float64(i+1) / float64(n-1)
		r := (radiusAt(t0) + radiusAt(t1)) * 0.5
		out = out.or(sCapsule(sampled[i].x, sampled[i].y, sampled[i+1].x, sampled[i+1].y, r))
	}
	last := sampled[n-1]
	out = out.or(sCapsule(last.x, last.y, last.x, last.y, radiusAt(1)))
	first := sampled[0]
	out = out.or(sCapsule(first.x, first.y, first.x, first.y, radiusAt(0)))
	return out
}

func sideYAtMost(y float64) sPred  { return func(_, py float64) bool { return py <= y } }
func sideYAtLeast(y float64) sPred { return func(_, py float64) bool { return py >= y } }

type sideCanvas struct {
	img                *image.NRGBA
	sx, sy             float64
	pivotX, pivotY, dy float64
}

// sideInk matches the warm-brown outline used by the front paperdoll sprites.
var sideInk = rgb(0x3c2a22)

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

// stamp rasterizes pred with a crisp warm-brown ink border.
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
					c.set(x, y, sideInk)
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
// Ink outline pixels are preserved so the silhouette keeps a crisp uniform edge.
func (c *sideCanvas) paint(pred sPred, col color.NRGBA) {
	w, h := c.img.Rect.Dx(), c.img.Rect.Dy()
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			i := y*c.img.Stride + x*4
			if c.img.Pix[i+3] == 0 {
				continue
			}
			if c.img.Pix[i] == sideInk.R && c.img.Pix[i+1] == sideInk.G && c.img.Pix[i+2] == sideInk.B {
				continue
			}
			dx, dy := c.designAt(x, y)
			if pred(dx, dy) {
				c.set(x, y, col)
			}
		}
	}
}

// paintInk paints matte ink over opaque pixels matching pred (internal detail lines).
func (c *sideCanvas) paintInk(pred sPred) {
	w, h := c.img.Rect.Dx(), c.img.Rect.Dy()
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			i := y*c.img.Stride + x*4
			if c.img.Pix[i+3] == 0 {
				continue
			}
			dx, dy := c.designAt(x, y)
			if pred(dx, dy) {
				c.set(x, y, sideInk)
			}
		}
	}
}

// outlineExisting draws a 1px ink line on already-opaque pixels immediately
// outside pred. It is used to separate overlapping pieces inside a silhouette.
func (c *sideCanvas) outlineExisting(pred sPred, col color.NRGBA) {
	w, h := c.img.Rect.Dx(), c.img.Rect.Dy()
	in := make([]bool, w*h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			dx, dy := c.designAt(x, y)
			in[y*w+x] = pred(dx, dy)
		}
	}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if in[y*w+x] {
				continue
			}
			i := y*c.img.Stride + x*4
			if c.img.Pix[i+3] == 0 {
				continue
			}
			hit := false
		scan:
			for oy := -1; oy <= 1; oy++ {
				ny := y + oy
				if ny < 0 || ny >= h {
					continue
				}
				for ox := -1; ox <= 1; ox++ {
					nx := x + ox
					if nx < 0 || nx >= w {
						continue
					}
					if in[ny*w+nx] {
						hit = true
						break scan
					}
				}
			}
			if hit {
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

// removeStrayPixels clears isolated single-pixel specks with no opaque neighbor
// so exported sprites never carry stray dots.
func removeStrayPixels(img *image.NRGBA) {
	w, h := img.Rect.Dx(), img.Rect.Dy()
	type pt struct{ x, y int }
	var clear []pt
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if img.NRGBAAt(x, y).A == 0 {
				continue
			}
			neighbors := 0
			for oy := -1; oy <= 1; oy++ {
				for ox := -1; ox <= 1; ox++ {
					if ox == 0 && oy == 0 {
						continue
					}
					nx, ny := x+ox, y+oy
					if nx < 0 || ny < 0 || nx >= w || ny >= h {
						continue
					}
					if img.NRGBAAt(nx, ny).A != 0 {
						neighbors++
					}
				}
			}
			if neighbors == 0 {
				clear = append(clear, pt{x, y})
			}
		}
	}
	for _, p := range clear {
		img.SetNRGBA(p.x, p.y, color.NRGBA{})
	}
}

// --- individual headgear profile designs (right-facing, final 128x160 coords) ---

func drawWizardHatSide(c *sideCanvas) {
	base := rgb(0x306090)
	dark := rgb(0x2d3f6a)
	light := rgb(0x6090c0)
	hi := rgb(0x90c0e0)
	accent := rgb(0x606090)
	goldDark := rgb(0x8a5c1c)
	gold := rgb(0xd6a23c)
	goldHi := rgb(0xffe08a)

	// Wide brim tilted slightly so the front tip dips.
	brim := sEllipse(64, 48.2, 43.0, 4.6, 2)
	// Tall pointed cone with the tip curling forward over the brim.
	cone := sClosedCurve(
		sPoint{43, 47.5}, sPoint{44, 41}, sPoint{46.5, 34}, sPoint{50.5, 28},
		sPoint{56, 23}, sPoint{63, 19}, sPoint{71, 17}, sPoint{79, 16.2},
		sPoint{86, 17.2}, sPoint{92, 19.8}, sPoint{97, 23},
		sPoint{93.5, 24.2}, sPoint{88, 22.2}, sPoint{82, 21.8},
		sPoint{77, 23.5}, sPoint{73.5, 28}, sPoint{71.5, 34},
		sPoint{70.5, 40}, sPoint{71, 47.5},
	)
	c.stamp(brim.or(cone), base, 2)

	// Form shading on the cone only: lit back/left slope, cooler front/right fold.
	coneUpper := cone.and(sideYAtMost(44.5))
	c.paintShape(coneUpper, sCapsule(50, 36, 64, 21, 3.3), light)
	c.paintShape(coneUpper, sCapsule(56, 24, 72, 18.2, 1.5), hi)
	c.paintShape(coneUpper, sCapsule(80, 17.8, 92, 20.6, 0.8), light)
	c.paintShape(coneUpper, sCapsule(68.5, 38, 72, 27, 2.4), dark)
	c.paintShape(coneUpper, sCapsule(75, 25, 80, 22.5, 1.5), dark)
	c.paintShape(coneUpper, sCapsule(61, 25, 57, 34, 0.55), accent)
	c.paintShape(coneUpper, sCapsule(68, 20.5, 66, 31, 0.55), accent)

	// Brim top: sunlit upper surface, no under-brim shadow band.
	c.paintShape(brim, sEllipse(61, 46.5, 36, 2.0, 2), light)
	c.paintShape(brim, sEllipse(51, 45.1, 18, 1.05, 2), hi)
	c.paintShape(brim, sCapsule(86, 46.2, 100, 47.0, 0.55), accent)

	// Gold band wrapped around the cone base, with a small front buckle.
	band := sCapsule(43, 41.5, 71, 40.5, 2.55)
	c.paintShape(coneUpper, band, goldDark)
	c.paintShape(coneUpper, sCapsule(44, 40.3, 70, 39.4, 1.35), gold)
	c.paintShape(coneUpper, sCapsule(46, 39.3, 66, 38.5, 0.6), goldHi)

	buckle := sEllipse(65.5, 40.7, 3.4, 2.9, 0)
	c.stamp(coneUpper.and(buckle), gold, 1)
	c.paintShape(coneUpper, sEllipse(65.5, 40.7, 1.55, 1.2, 0), goldDark)
	c.paintShape(coneUpper, sCapsule(63.8, 39.5, 67.0, 39.2, 0.45), goldHi)
}

func drawStrawHatSide(c *sideCanvas) {
	base := rgb(0xc09060)
	dark := rgb(0x906030)
	light := rgb(0xf0c090)
	pale := rgb(0xffe4bc)
	olive := rgb(0x909060)
	brightOlive := rgb(0xc0c060)
	bandBrown := rgb(0x7a4c30)
	bandDark := rgb(0x5c3622)
	bandLight := rgb(0xc08a52)
	accent := rgb(0xf0c060)

	// Wide drooping brim, rounded crown, and two trailing back ribbon tails.
	brim := sClosedCurve(
		sPoint{18, 51.0}, sPoint{20, 45.5}, sPoint{27, 40.2}, sPoint{39, 36.4},
		sPoint{54, 34.6}, sPoint{70, 34.4}, sPoint{84, 36.0}, sPoint{96, 40.2},
		sPoint{106.0, 46.2}, sPoint{108.5, 50.5}, sPoint{104.5, 53.2},
		sPoint{96, 49.2}, sPoint{84, 45.6}, sPoint{70, 43.9}, sPoint{54, 44.3},
		sPoint{39, 47.2}, sPoint{27, 52.6}, sPoint{21, 53.4},
	)
	crown := sClosedCurve(
		sPoint{45, 44}, sPoint{45.5, 36}, sPoint{48, 29}, sPoint{52.5, 23.5},
		sPoint{59, 20.0}, sPoint{67, 19.2}, sPoint{74, 20.8}, sPoint{80, 24.8},
		sPoint{83.5, 31}, sPoint{85.5, 38}, sPoint{86, 44},
	)
	tail1 := sClosedCurve(
		sPoint{45, 39}, sPoint{37, 43}, sPoint{32.5, 48.0},
		sPoint{35.5, 50.0}, sPoint{41.5, 45}, sPoint{47, 41.5},
	)
	tail2 := sClosedCurve(
		sPoint{44.5, 41}, sPoint{39.5, 45.5}, sPoint{36, 50.8},
		sPoint{40, 51.6}, sPoint{45, 45.5}, sPoint{48, 42},
	)
	sil := brim.or(crown).or(tail1).or(tail2)
	c.stamp(sil, base, 2)

	// Brim top surface: warm straw with pale sunlit ridge; only the drooping
	// tips pick up a slightly deeper straw tone (never a dark underside band).
	brimFront := brim.and(crown.not()).and(tail1.not()).and(tail2.not())
	c.paintShape(brimFront, sEllipse(57, 39.2, 32, 3.5, -3), light)
	c.paintShape(brimFront, sCapsule(44, 37.0, 68, 35.5, 1.2), pale)
	c.paintShape(brimFront, sCapsule(78, 36.5, 90, 39.4, 0.7), pale)
	c.paintShape(brimFront, sEllipse(27, 49.0, 7, 3.0, -22), dark)
	c.paintShape(brimFront, sEllipse(101, 48.3, 6.5, 3.2, 20), dark)
	c.paintShape(brimFront, sCapsule(38, 43.4, 60, 41.7, 0.55), olive)
	c.paintShape(brimFront, sCapsule(70, 41.7, 84, 43.3, 0.55), olive)
	for _, seg := range [][4]float64{
		{25, 46.8, 30, 42.6}, {35, 41.6, 41, 38.3}, {47, 38.3, 53, 35.8},
		{64, 35.4, 69, 34.9}, {78, 36.1, 82, 35.8}, {91, 40.0, 95, 39.0},
		{99, 45.0, 103, 43.8},
	} {
		c.paintShape(brimFront, sCapsule(seg[0], seg[1], seg[2], seg[3], 0.45), dark)
	}
	c.paintShape(brimFront, sCapsule(58, 38.2, 74, 37.8, 0.45), brightOlive)
	c.paintShape(brimFront, sCapsule(54, 41.0, 68, 40.4, 0.45), accent)

	// Crown: repaint base over the brim joint, then light/shade form shading.
	c.paintShape(crown, func(_, _ float64) bool { return true }, base)
	c.paintShape(crown, sEllipse(56.5, 27.0, 11.5, 6.3, -8), light)
	c.paintShape(crown, sEllipse(54, 23.6, 5.6, 2.2, -8), pale)
	c.paintShape(crown, sEllipse(78, 35, 7.5, 7.4, 5), dark)
	c.paintShape(crown, sCapsule(80.5, 28.5, 84, 40, 0.95), dark)
	c.paintShape(crown, sCapsule(47, 30, 48.5, 40, 0.65), olive)
	for _, seg := range [][5]float64{
		{52, 22.5, 65, 20.8, 0.45}, {57, 20.2, 70, 21.0, 0.4},
		{48, 28.5, 80, 26.2, 0.45}, {47, 33.0, 83, 31.6, 0.45},
		{50, 37.2, 73, 37.8, 0.4},
	} {
		c.paintShape(crown, sCapsule(seg[0], seg[1], seg[2], seg[3], seg[4]), dark)
	}
	c.paintShape(crown, sCapsule(54, 25.4, 72, 24.2, 0.4), brightOlive)

	// Ribbon tails at the back.
	c.paintShape(sil, tail1, bandBrown)
	c.paintShape(sil, tail2, bandDark)
	c.outlineExisting(tail1.or(tail2), sideInk)
	c.paintShape(tail1, sCapsule(43.5, 40.5, 36.5, 47.5, 0.55), bandLight)
	c.paintShape(tail2, sCapsule(44.5, 42.0, 39.5, 49.5, 0.5), bandBrown)

	// Brown ribbon band around the crown base.
	band := sCapsule(45, 41.2, 85, 41.2, 2.25)
	c.paintShape(crown, band, bandBrown)
	c.paintShape(crown, sCapsule(46, 39.7, 84, 39.7, 0.75), bandLight)
	c.paintShape(crown, sCapsule(68, 39.7, 84, 39.7, 0.6), accent)
	c.paintShape(crown, sCapsule(46, 42.6, 84, 42.6, 0.4), bandDark)

	// Knot at the back of the band.
	knot := sEllipse(46.5, 41.0, 3.0, 2.6, 0)
	c.paintShape(sil, knot, bandBrown)
	c.outlineExisting(knot, sideInk)
	c.paintShape(sil, sEllipse(45.9, 40.3, 1.3, 0.85, 0), bandLight)
	c.paintShape(sil, sEllipse(47.0, 41.7, 1.0, 0.7, 0), bandDark)
}

func drawTricornHatSide(c *sideCanvas) {
	base := rgb(0x7e2a3a)
	dark := rgb(0x5a1c2c)
	mid := rgb(0x96323e)
	light := rgb(0xb84a4c)
	hi := rgb(0xd8705e)
	goldDark := rgb(0x8a6018)
	gold := rgb(0xd0a030)
	goldHi := rgb(0xffe090)
	cream := rgb(0xf7f0c8)
	creamShade := rgb(0xd4b078)
	olive := rgb(0x8a8a50)

	// Low rounded crown peeking between the two upturned brim corners.
	crown := sClosedCurve(
		sPoint{47, 45}, sPoint{49, 36}, sPoint{53, 28}, sPoint{58, 23},
		sPoint{64, 21}, sPoint{70, 22}, sPoint{75, 26}, sPoint{79, 33},
		sPoint{81, 40}, sPoint{81, 45},
	)
	// Wide triangular upturned brim crescent wrapping the crown base.
	brim := sClosedCurve(
		sPoint{15, 24.5}, sPoint{19, 21.5}, sPoint{25, 20.5}, sPoint{32, 22.5},
		sPoint{40, 27.5}, sPoint{48, 32.5}, sPoint{57, 35.5}, sPoint{66, 36.5},
		sPoint{75, 35.5}, sPoint{83, 32.5}, sPoint{91, 27.5}, sPoint{97, 22.5},
		sPoint{102.5, 21}, sPoint{107.5, 23}, sPoint{108.5, 26}, sPoint{105.5, 31},
		sPoint{99.5, 36.5}, sPoint{91.5, 42}, sPoint{82, 46.5}, sPoint{71, 49.5},
		sPoint{58, 50}, sPoint{45, 48}, sPoint{33, 43}, sPoint{23, 36},
		sPoint{17, 29.5},
	)
	// Cream plume pinned at the front band, sweeping up and back over the crown.
	feather := sRibbon(
		[]sPoint{
			{84, 34.5}, {78, 29}, {72, 24.5}, {65, 21.2},
			{57, 19.2}, {48, 18.4}, {40, 19.6}, {34, 22.2},
		},
		[]float64{2.2, 2.65, 2.95, 3.05, 2.95, 2.5, 1.8, 0.9},
	)
	sil := brim.or(crown).or(feather)
	c.stamp(sil, base, 2)

	// Crown form shading (no near-black crescent).
	c.paint(crown, base)
	c.paintShape(crown, sCapsule(57, 30, 65, 23.5, 3.0), mid)
	c.paintShape(crown, sCapsule(59, 25.5, 67, 22, 1.5), light)
	c.paintShape(crown, sCapsule(70, 25, 77, 40, 2.6), dark)
	c.paintShape(crown, sCapsule(50, 32, 53, 43, 1.6), dark)

	// Brim surface: lit upturned corners, mid top band, base lower crescent.
	c.paintShape(brim, sCapsule(49, 35, 79, 35.5, 2.0), mid)
	c.paintShape(brim, sCapsule(21, 24.5, 40, 31, 2.5), light)
	c.paintShape(brim, sCapsule(88, 28, 101.5, 22.5, 2.3), light)
	c.paintShape(brim, sCapsule(19.5, 22.8, 30, 23.0, 0.9), hi)
	c.paintShape(brim, sCapsule(94, 24.2, 103.5, 23.0, 0.9), hi)
	c.paintShape(brim, sCapsule(20, 25.5, 46, 33.5, 0.45), dark)
	c.paintShape(brim, sCapsule(83, 32.5, 104.5, 24.5, 0.45), dark)
	c.paintShape(brim, sCapsule(33, 33.5, 48, 39.5, 0.45), dark)
	c.paintShape(brim, sCapsule(82, 36.0, 99, 29.5, 0.45), dark)

	// Gold braid along the lower brim edge and gold piping on the upturned corners.
	lowerBraid := sBand(sPoint{20, 28.5}, sPoint{38, 41.2}, sPoint{64, 46.8}, sPoint{88, 40.5}, 1.9)
	lowerBraid = lowerBraid.or(sCapsule(88, 40.5, 104.5, 28.0, 1.9))
	c.paintShape(brim, lowerBraid, goldDark)
	c.paintShape(brim, sBand(sPoint{21, 27.6}, sPoint{38, 40.2}, sPoint{64, 45.8}, sPoint{88, 39.4}, 0.95), gold)
	c.paintShape(brim, sBand(sPoint{46, 45.4}, sPoint{64, 45.8}, sPoint{82, 41.5}, sPoint{90, 36.8}, 0.55), goldHi)
	c.paintShape(brim, sCapsule(17, 23.5, 38, 29.5, 1.0), goldDark)
	c.paintShape(brim, sCapsule(18.5, 23.1, 36.5, 28.5, 0.5), goldHi)
	c.paintShape(brim, sCapsule(86, 30.5, 105, 24, 1.0), goldDark)
	c.paintShape(brim, sCapsule(87, 29.6, 104.5, 24.2, 0.5), gold)

	// Plume: cream body, shaded lower/right edge and bright top-left edge.
	c.paintShape(sil, feather, cream)
	c.outlineExisting(feather, sideInk)
	c.paintShape(feather, sCapsule(75, 27.5, 65, 21.5, 0.8), creamShade)
	c.paintShape(feather, sCapsule(57, 19.6, 40, 21.0, 0.8), creamShade)
	c.paintShape(feather, sCapsule(79, 30.5, 69, 23.2, 0.45), goldHi)
	c.paintShape(feather, sCapsule(61, 18.0, 45, 18.2, 0.5), olive)
	c.paintShape(feather, sCapsule(39, 20.6, 35, 22.0, 0.5), goldHi)
	for _, seg := range [][4]float64{
		{71, 23.0, 68, 25.2}, {63, 20.6, 60, 22.8}, {54, 19.6, 51, 21.6},
		{45, 20.0, 43, 22.0}, {77, 26.8, 74.8, 28.6},
	} {
		c.paintShape(feather, sCapsule(seg[0], seg[1], seg[2], seg[3], 0.45), creamShade)
	}

	// Front cockade with gold rim and dark maroon centre.
	cockade := sEllipse(88, 33.2, 3.8, 3.3, -18)
	c.stamp(brim.and(cockade), gold, 1)
	c.paintShape(brim, sEllipse(88, 33.2, 1.6, 1.3, -18), dark)
	c.paintShape(brim, sCapsule(85.8, 31.4, 89.4, 31.0, 0.45), goldHi)
}

func drawScholarCapSide(c *sideCanvas) {
	base := rgb(0x603060)
	dark := rgb(0x452040)
	mid := rgb(0x7e3a6a)
	light := rgb(0xa85078)
	hi := rgb(0xd87a9c)
	trimDark := rgb(0x3d1428)
	trimMid := rgb(0x7a3058)
	trimLight := rgb(0xa85078)
	visor := rgb(0x5a2448)
	visorHi := rgb(0x9a5480)

	// Puffy academic tam leaning slightly back, with a soft top button.
	crown := sEllipse(57, 28.0, 29.0, 12.2, -8).
		or(sEllipse(64, 34.8, 22, 8.2, -4)).
		and(sideYAtMost(45.2))
	button := sEllipse(56, 16.8, 2.6, 1.55, -6)
	// Forehead band hugging the head.
	band := sCapsule(42.5, 42.3, 64, 42.9, 3.05).or(sCapsule(64, 42.9, 82, 42.3, 3.05))
	// Short neat curved academic bill.
	bill := sClosedCurve(
		sPoint{75.5, 42}, sPoint{76, 40.9}, sPoint{84, 40.8}, sPoint{94, 42.1},
		sPoint{102, 44.5}, sPoint{106, 47.2}, sPoint{105.5, 49.3},
		sPoint{99, 49.7}, sPoint{90, 49.0}, sPoint{81, 47.2}, sPoint{75.5, 45.3},
	).and(func(x, _ float64) bool { return x >= 75.4 })
	sil := crown.or(button).or(band).or(bill)
	c.stamp(sil, base, 2)

	// Crown form shading: lit upper-left, softer dark lower-right.
	c.paintShape(crown, sEllipse(52, 24.5, 18, 8.0, -11), mid)
	c.paintShape(crown, sEllipse(45, 20.5, 10.5, 4.2, -10), light)
	c.paintShape(crown, sEllipse(40, 18.8, 4.8, 2.0, -10), hi)
	c.paintShape(crown, sEllipse(73, 34, 14.5, 6.5, -3), dark)
	c.paintShape(crown, sCapsule(80, 26, 85, 34, 1.6), trimDark)
	for _, seg := range [][5]float64{
		{55, 15.5, 47, 26, 0.5}, {52, 17, 34, 31, 0.5},
		{60, 16, 68, 30, 0.5}, {58, 17, 77, 27, 0.5},
	} {
		c.paintShape(crown, sCapsule(seg[0], seg[1], seg[2], seg[3], seg[4]), dark)
	}
	c.paintShape(crown, sCapsule(42, 24, 54, 17.2, 0.55), hi)
	c.paintShape(crown, sCapsule(60, 28, 68, 36, 0.55), base)
	c.paintShape(button, sEllipse(55.4, 16.4, 1.4, 0.8, -6), hi)
	c.paintShape(button, sEllipse(56.8, 17.4, 0.9, 0.55, -6), dark)

	// Bill: clean purple fabric with a bright top edge and no dark underside stripe.
	c.paint(bill, visor)
	c.paintShape(bill, sCapsule(81, 41.8, 100, 44.3, 1.2), visorHi)
	c.paintShape(bill, sCapsule(80, 43.2, 102, 46.3, 1.0), trimMid)
	c.paintShape(bill, sCapsule(84, 42.1, 99, 43.8, 0.4), hi)
	c.outlineExisting(bill, sideInk)

	// Forehead band (in front of the bill's back edge).
	bandVisible := band.and(bill.not())
	c.paint(bandVisible, trimMid)
	c.paintShape(bandVisible, sCapsule(43.5, 40.7, 64, 41.2, 1.25), trimLight)
	c.paintShape(bandVisible, sCapsule(65, 41.2, 80.5, 40.7, 1.25), trimLight)
	c.paintShape(bandVisible, sCapsule(43.5, 40.0, 80.5, 40.0, 0.4), trimDark)
	for _, sx := range []float64{49, 60, 71} {
		c.paintShape(bandVisible, sEllipse(sx, 43.3, 0.75, 0.75, 0), light)
	}
	stud := sEllipse(76, 42.6, 2.1, 1.9, 0)
	c.stamp(bandVisible.and(stud), light, 1)
	c.paintShape(bandVisible, sEllipse(76, 42.6, 0.85, 0.7, 0), trimDark)
	c.paintShape(bandVisible, sCapsule(75, 41.7, 77, 41.6, 0.35), hi)
}

func drawRangerHoodSide(c *sideCanvas) {
	base := rgb(0x5f8f62)
	dark := rgb(0x356038)
	olive := rgb(0x66703e)
	light := rgb(0x90b082)
	hi := rgb(0xc4d4a0)
	brown := rgb(0x6e4a32)
	leather := rgb(0x9a6a3c)
	leatherHi := rgb(0xd0a068)
	tan := rgb(0xdcc49a)
	tanHi := rgb(0xf2e2ba)

	// Flared shoulder drape / cowl resting on the shoulders.
	drape := sClosedCurve(
		sPoint{17.5, 86}, sPoint{20, 79}, sPoint{29.5, 73.2}, sPoint{45, 72.8},
		sPoint{62, 74.8}, sPoint{76, 79.2}, sPoint{86, 85}, sPoint{83, 90},
		sPoint{64, 91.5}, sPoint{42, 90.5}, sPoint{26, 89.5},
	)
	// Hood shell dome with a smooth concave face opening on the right.
	dome := sClosedCurve(
		sPoint{27, 88}, sPoint{23.5, 76}, sPoint{24, 63}, sPoint{27, 50},
		sPoint{32, 39}, sPoint{39, 30}, sPoint{47, 23.5}, sPoint{57, 20.5},
		sPoint{67, 21.5}, sPoint{77, 25.5}, sPoint{86, 32}, sPoint{92, 39},
		sPoint{93, 46}, sPoint{91, 54}, sPoint{91, 66}, sPoint{88, 78},
		sPoint{83, 86}, sPoint{72, 90}, sPoint{54, 90}, sPoint{38, 88},
	)
	// Face opening boundary: smooth C-curve running from brow lip to chin.
	faceCurve := []sPoint{
		{92, 33}, {86, 37}, {80, 40.5}, {75, 45}, {71.5, 51},
		{69.5, 58}, {69.5, 64}, {71, 70}, {74.5, 75}, {79, 79}, {84.5, 82.5},
	}
	faceCut := sOpenCurveRegion(faceCurve, sPoint{126, 92}, sPoint{126, 25})
	hoodDome := dome.and(faceCut.not())
	// Long pointed peak flopped back over the crown.
	peak := sClosedCurve(
		sPoint{48, 25}, sPoint{44, 19.8}, sPoint{38, 17.2}, sPoint{30, 16.4},
		sPoint{24, 17.8}, sPoint{22.5, 20.2}, sPoint{29, 20.8}, sPoint{36, 21.8},
		sPoint{43, 24}, sPoint{49, 28},
	)
	hoodShape := hoodDome.or(peak)
	sil := drape.or(hoodShape)
	c.stamp(sil, base, 2)

	// Cowl drape sits under the hood: darker green with olive/light folds.
	c.paint(drape, dark)
	drapeOnly := drape.and(hoodShape.not())
	c.paintShape(drapeOnly, sEllipse(50, 82.5, 25, 4.6, 1), base)
	c.paintShape(drapeOnly, sCapsule(26, 85, 42, 88, 1.8), olive)
	c.paintShape(drapeOnly, sCapsule(56, 82, 78, 86.5, 1.5), olive)
	c.paintShape(drapeOnly, sCapsule(26, 80, 38, 77.2, 0.8), light)
	c.paintShape(drapeOnly, sCapsule(80, 83, 84.5, 86, 0.8), light)
	c.paintShape(drapeOnly, sCapsule(44, 89, 66, 89.8, 0.55), dark)

	// Hood body over the drape: repaint base, then broad form shading and folds.
	c.paintShape(hoodShape, func(_, _ float64) bool { return true }, base)
	c.paintShape(hoodShape, sCapsule(29, 55, 32, 70, 4.3), dark)
	c.paintShape(hoodShape, sCapsule(32, 70, 33, 84, 3.8), dark)
	c.paintShape(hoodShape, sCapsule(36, 82, 64, 86, 2.8), olive)
	c.paintShape(hoodShape, sCapsule(44, 33, 53, 23.8, 3.1), light)
	c.paintShape(hoodShape, sCapsule(51, 23.2, 61, 21.2, 1.1), hi)
	c.paintShape(hoodShape, sCapsule(60, 22.5, 76, 29.5, 2.3), olive)
	c.paintShape(hoodShape, sCapsule(76, 30, 86, 36, 1.6), olive)
	c.paintShape(hoodShape, sCapsule(42, 44, 40, 60, 1.5), olive)
	c.paintShape(hoodShape, sCapsule(40, 61, 46, 78, 1.4), dark)
	c.paintShape(hoodShape, sCapsule(54, 42, 57, 62, 1.3), dark)
	c.paintShape(hoodShape, sCapsule(57, 63, 60, 79, 1.2), dark)
	c.paintShape(hoodShape, sCapsule(64, 48, 66, 76, 1.0), olive)
	c.paintShape(hoodShape, sCapsule(34, 76, 46, 80, 1.0), olive)
	c.paintShape(hoodShape, sCapsule(50, 76, 62, 82, 0.9), olive)

	// Clean rim highlight tracing the face opening just inside the 2px outline.
	rimSampled := sampleOpenCurve(faceCurve, 6)
	for i := 0; i+1 < len(rimSampled); i++ {
		a, b := rimSampled[i], rimSampled[i+1]
		c.paintShape(hoodShape, sCapsule(a.x-1.2, a.y, b.x-1.2, b.y, 1.55), light)
	}
	for i := 0; i+1 < len(rimSampled); i++ {
		a, b := rimSampled[i], rimSampled[i+1]
		c.paintShape(hoodShape, sCapsule(a.x-1.0, a.y, b.x-1.0, b.y, 0.6), hi)
	}

	// Peak: pale folded flap over the crown with a crisp internal seam.
	c.outlineExisting(peak, sideInk)
	c.paintShape(peak, sCapsule(31, 21.8, 46, 25.0, 1.1), olive)
	c.paintShape(peak, sCapsule(25, 18.8, 40, 20.2, 2.1), tan)
	c.paintShape(peak, sCapsule(26, 18.1, 38, 19.4, 0.75), tanHi)
	c.paintShape(peak, sCapsule(42, 22.0, 45, 23.4, 0.45), light)

	// Internal hood-over-drape ink separation.
	c.outlineExisting(hoodShape, sideInk)

	// Leather clasp/toggle at the collar edge.
	clasp := sEllipse(72, 84.5, 3.1, 2.3, 0)
	c.stamp(sil.and(clasp), leather, 1)
	c.paintShape(sil, sEllipse(71.4, 83.8, 1.3, 0.9, 0), leatherHi)
	c.paintShape(sil, sEllipse(72.8, 85.0, 0.9, 0.65, 0), brown)
	c.paintShape(sil, sCapsule(65, 83.5, 69.5, 84.2, 0.55), brown)
}

func drawIronHelmSide(c *sideCanvas) {
	mid := rgb(0x8a9199)
	dark := rgb(0x5e666e)
	deep := rgb(0x3a4048)
	steelHi := rgb(0xc8c8c0)
	cool := rgb(0x9ec8cc)
	glint := rgb(0xd8f4f4)
	redDark := rgb(0x6a2430)
	red := rgb(0x9c3038)
	redHi := rgb(0xc84848)
	redGlow := rgb(0xee7068)
	slit := rgb(0x201a18)

	// Flowing red crest plume behind the helm dome.
	plume := sRibbon(
		[]sPoint{
			{68, 22}, {56, 15.8}, {42, 14.5}, {29, 17.5},
			{20, 24.5}, {16, 33.5}, {18, 41.5},
		},
		[]float64{4.3, 4.1, 3.7, 3.3, 2.7, 2.2, 1.45},
	)
	// Full profile helm shell covering head down to the neck guard.
	shell := sClosedCurve(
		sPoint{35, 77}, sPoint{32.5, 66}, sPoint{33.5, 54}, sPoint{37, 42},
		sPoint{44, 31}, sPoint{53, 23}, sPoint{64, 18.5}, sPoint{76, 18},
		sPoint{86, 21.5}, sPoint{92, 28.5}, sPoint{96, 36}, sPoint{100, 43},
		sPoint{99.5, 49}, sPoint{96.5, 54.5}, sPoint{95, 60}, sPoint{93.5, 67},
		sPoint{90, 73.5}, sPoint{83, 78.5}, sPoint{73, 81.5}, sPoint{59, 82},
		sPoint{46, 80.5}, sPoint{38, 79},
	)
	sil := shell.or(plume)
	c.stamp(sil, mid, 2)

	// Plume shading (visible portion outside the shell).
	plumeVis := plume.and(shell.not())
	c.paintShape(plumeVis, sCapsule(62, 11.5, 38, 10.5, 1.6), redHi)
	c.paintShape(plumeVis, sCapsule(38, 11.5, 22, 20, 1.2), redHi)
	c.paintShape(plumeVis, sCapsule(19, 22, 15, 33, 0.9), redGlow)
	c.paintShape(plumeVis, sCapsule(58, 18.5, 36, 17.2, 1.3), redDark)
	c.paintShape(plumeVis, sCapsule(33, 20.5, 20, 29.5, 1.1), redDark)
	c.paintShape(plumeVis, sCapsule(45, 14.5, 58, 15.5, 0.6), red)
	c.paintShape(plumeVis, sCapsule(52, 8.8, 44, 8.2, 0.55), redGlow)

	// Shell form shading: broad soft dark on back/left, no near-black bottom band.
	c.paintShape(shell, sClosedCurve(
		sPoint{33, 50}, sPoint{43, 44.5}, sPoint{53, 48.5},
		sPoint{59, 68}, sPoint{65, 82}, sPoint{33, 83},
	), dark)
	c.paintShape(shell, sCapsule(52, 30, 71, 22.2, 3.7), steelHi)
	c.paintShape(shell, sCapsule(73, 22.2, 85, 27.2, 2.1), cool)
	c.paintShape(shell, sCapsule(64, 23.6, 77, 21.4, 0.95), glint)
	c.paintShape(shell, sCapsule(89, 33, 94, 44, 1.7), cool)
	c.paintShape(shell, sCapsule(88, 58, 83, 72, 2.3), steelHi)
	c.paintShape(shell, sCapsule(78, 75.5, 68, 79.5, 1.8), steelHi)
	c.paintShape(shell, sCapsule(57, 52, 61, 79, 1.1), dark)
	c.paintShape(shell, sCapsule(46, 50, 48, 76, 1.2), dark)

	// Raised brow plate above the visor slit.
	c.paintShape(shell, sCapsule(76, 47.5, 93, 45.8, 1.45), steelHi)
	c.paintShape(shell, sCapsule(78, 49.5, 94, 47.7, 0.5), dark)

	// Profile T-visor eye slit plus the vertical nasal opening near the front edge.
	visor := sPoly(sPoint{75, 52.5}, sPoint{96.5, 50.5}, sPoint{97.5, 54.8}, sPoint{78, 58.6})
	c.paintShape(shell, visor, slit)
	nasal := sPoly(sPoint{90.5, 57.5}, sPoint{94, 56.8}, sPoint{91.8, 68.5}, sPoint{88, 69})
	c.paintShape(shell, nasal, slit)
	c.paintShape(shell, sCapsule(79, 60.4, 97, 56.5, 0.55), cool)
	c.paintShape(shell, sCapsule(93, 55, 96, 57, 0.45), deep)

	// Faceplate seam line, hinge rivet and cheek plate rivets.
	c.paintShape(shell, sCapsule(88, 26, 86, 42, 0.55), deep)
	c.paintShape(shell, sCapsule(86, 43, 84, 58, 0.55), deep)
	c.paintShape(shell, sCapsule(84, 59, 79, 75, 0.55), deep)
	c.paintShape(shell, sCapsule(89.2, 27, 87.2, 42, 0.35), steelHi)
	c.paintShape(shell, sEllipse(86.2, 38.5, 1.6, 1.6, 0), steelHi)
	c.paintShape(shell, sEllipse(86.2, 38.5, 0.65, 0.65, 0), deep)
	for _, rv := range [][2]float64{{83.5, 49}, {81.5, 63}, {77, 73}} {
		c.paintShape(shell, sEllipse(rv[0], rv[1], 0.9, 0.9, 0), steelHi)
		c.paintShape(shell, sEllipse(rv[0], rv[1], 0.38, 0.38, 0), deep)
	}

	// Brow ridge / nasal keel on the front edge.
	c.paintShape(shell, sCapsule(91, 32, 98, 45.5, 1.5), steelHi)
	c.paintShape(shell, sCapsule(98, 49.5, 96, 61, 0.75), dark)
	c.paintShape(shell, sCapsule(96.5, 43.5, 98, 51, 0.55), glint)

	// Cheek breathing holes.
	for _, hole := range [][2]float64{{85, 64}, {87.5, 63}, {85.5, 69}} {
		c.paintShape(shell, sEllipse(hole[0], hole[1], 0.75, 0.75, 0), deep)
	}
	// Neck guard plate seams and highlights.
	c.paintShape(shell, sCapsule(35, 76.5, 64, 79.5, 0.55), deep)
	c.paintShape(shell, sCapsule(37, 73.5, 60, 76.8, 0.7), steelHi)
	c.paintShape(shell, sCapsule(42, 80, 68, 81, 0.45), deep)
	for _, rv := range [][2]float64{{41, 77}, {52, 79}, {62, 79.5}} {
		c.paintShape(shell, sEllipse(rv[0], rv[1], 0.8, 0.8, 0), steelHi)
	}
	// Top comb ridge holding the crest.
	c.paintShape(shell, sCapsule(54, 19.5, 72, 17.5, 1.4), steelHi)
	c.paintShape(shell, sCapsule(56, 21.8, 72, 19.8, 0.55), dark)
}

// ensure color import stays used even if palette helpers change.
var _ = color.NRGBA{}
