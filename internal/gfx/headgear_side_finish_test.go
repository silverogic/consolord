package gfx

import (
	"image"
	"image/color"
	"math"
	"testing"

	"github.com/silverogic/consolord/internal/data"
)

func sidePixelLum(c color.Color) float64 {
	r, g, b, _ := c.RGBA()
	return 0.299*float64(r>>8) + 0.587*float64(g>>8) + 0.114*float64(b>>8)
}

func isSideInkPixel(c color.Color) bool {
	r, g, b, a := c.RGBA()
	return a == 0xffff && r>>8 == 0x3c && g>>8 == 0x2a && b>>8 == 0x22
}

// TestSideHatSpritesCleanAlphaAndEdges enforces the finish contract for the six
// generated profile sprites: binary alpha only (no semi-transparent fringe),
// safe margins on every canvas edge (no clipped peaks/plumes), no stray pixels,
// and no baked dark under-brim shadow band directly above the bottom outline.
func TestSideHatSpritesCleanAlphaAndEdges(t *testing.T) {
	for _, id := range SideHeadgearIDs() {
		im := decodeSidePNG(t, id)
		b := im.Bounds()
		minX, minY, maxX, maxY := b.Max.X, b.Max.Y, -1, -1
		for y := b.Min.Y; y < b.Max.Y; y++ {
			for x := b.Min.X; x < b.Max.X; x++ {
				c := im.At(x, y)
				_, _, _, a := c.RGBA()
				if a == 0 {
					continue
				}
				if a != 0xffff {
					t.Errorf("%s_side.png has semi-transparent fringe pixel at (%d,%d) alpha=%d", id, x, y, a)
				}
				if x < minX {
					minX = x
				}
				if x > maxX {
					maxX = x
				}
				if y < minY {
					minY = y
				}
				if y > maxY {
					maxY = y
				}
				neighbors := 0
				for oy := -1; oy <= 1; oy++ {
					for ox := -1; ox <= 1; ox++ {
						if ox == 0 && oy == 0 {
							continue
						}
						nx, ny := x+ox, y+oy
						if nx < b.Min.X || ny < b.Min.Y || nx >= b.Max.X || ny >= b.Max.Y {
							continue
						}
						if _, _, _, na := im.At(nx, ny).RGBA(); na != 0 {
							neighbors++
						}
					}
				}
				if neighbors == 0 {
					t.Errorf("%s_side.png has stray isolated pixel at (%d,%d)", id, x, y)
				}
			}
		}
		if minY < 2 {
			t.Errorf("%s_side.png touches top canvas edge (minY=%d), want >=2 margin (no clipped tip/plume)", id, minY)
		}
		if maxY > b.Max.Y-3 {
			t.Errorf("%s_side.png touches bottom canvas edge (maxY=%d)", id, maxY)
		}
		if minX < 2 || maxX > b.Max.X-3 {
			t.Errorf("%s_side.png touches horizontal canvas edge (x=%d..%d)", id, minX, maxX)
		}

		// For every flat bottom-edge column, the first surface pixel above the
		// 2px ink outline must be real hat fill, not a dark baked shadow band.
		checked := 0
		for x := b.Min.X; x < b.Max.X; x++ {
			by := -1
			for y := b.Max.Y - 1; y >= b.Min.Y; y-- {
				if _, _, _, a := im.At(x, y).RGBA(); a != 0 {
					by = y
					break
				}
			}
			if by < 0 {
				continue
			}
			run := 0
			y := by
			for y >= b.Min.Y && isSideInkPixel(im.At(x, y)) {
				run++
				y--
			}
			if run == 0 || run > 3 || y < b.Min.Y {
				// skip tangent/tip columns whose bottom is mostly outline
				continue
			}
			c := im.At(x, y)
			_, _, _, a := c.RGBA()
			if a == 0 {
				continue
			}
			checked++
			if lum := sidePixelLum(c); lum < 54 {
				t.Errorf("%s_side.png has dark baked under-brim spill at (%d,%d) color=%v lum=%.1f (bottom y=%d, outline run=%d)", id, x, y, c, lum, by, run)
			}
		}
		if checked < 20 {
			t.Errorf("%s_side.png had only %d flat bottom-edge columns to inspect", id, checked)
		}
	}
}

// expectedHatPixelsForPose maps the headgear sprite for hat/dir/pose onto the
// final 128x160 canvas using the exact runtime fitting transform. It returns
// the expected opaque hat layer per canvas pixel (keyed y*width+x).
func expectedHatPixelsForPose(t *testing.T, hat string, pose MotionPose) map[int]color.NRGBA {
	t.Helper()
	spec := BaseCharacterSpec()
	mirror := pose.Facing == DirLeft || pose.FacingLeft
	basePose := pose
	if mirror {
		basePose.Facing = DirRight
		basePose.FacingLeft = false
	}
	fit := FittingOffsetsFor(spec, basePose.Facing)
	parts := loadCPUPaperDollParts()
	headWear := LookupHeadWearable(hat)
	src := resolveHeadDirectionalCPU(parts.heads, hat, basePose.Facing)
	if src == nil {
		t.Fatalf("no sprite for %s dir %v", hat, basePose.Facing)
	}
	var sx, sy, pivotY, dy float64
	pivotX := float64(spec.CanvasWidth) / 2
	headDX := int(math.Round(basePose.Rig.Head.DX * 2))
	headDY := int(math.Round(basePose.Rig.Head.DY * 2))
	if delta := HeadAnchorDeltaForPose(basePose, spec); delta != (image.Point{}) {
		headDX += delta.X
		headDY += delta.Y
	}
	switch headWear.Mode {
	case WearModeFullHelm:
		sx, sy = fit.HelmScaleX, fit.HelmScaleY
		pivotY = float64(LegacyWearableSockets.NeckY / 2)
		dy = float64(fit.HelmY)
	case WearModeHood:
		sx, sy = fit.HoodScaleX, fit.HoodScaleY
		pivotY = float64(LegacyWearableSockets.TopY)
		dy = float64(fit.HoodY)
	default:
		sx, sy = fit.CapScaleX, fit.CapScaleY
		pivotY = float64(LegacyWearableSockets.BrowLineY)
		dy = float64(fit.CapY)
	}
	hatPix := map[int]color.NRGBA{}
	w, h := spec.CanvasWidth, spec.CanvasHeight
	sb := src.Bounds()
	for ty := 0; ty < h; ty++ {
		for tx := 0; tx < w; tx++ {
			rtx := tx
			if mirror {
				rtx = w - 1 - tx
			}
			fx := (float64(rtx-headDX)-pivotX)/sx + pivotX
			fy := (float64(ty-headDY-int(dy))-pivotY)/sy + pivotY
			rx := int(math.Floor(fx))
			ry := int(math.Floor(fy))
			if rx < sb.Min.X || rx >= sb.Max.X || ry < sb.Min.Y || ry >= sb.Max.Y {
				continue
			}
			c := src.NRGBAAt(rx, ry)
			if c.A == 0 {
				continue
			}
			hatPix[ty*w+tx] = c
		}
	}
	return hatPix
}

// TestSideHatRendersHaveNoShadowSpill checks, for front/side, idle/walk/run,
// hair and bald, that nothing outside the hat's own opaque silhouette changes
// versus the same character without a hat, and that every hat pixel renders as
// its exact opaque sprite color (proving no contact/under-brim shadow darkens
// forehead, face or hair at runtime).
func TestSideHatRendersHaveNoShadowSpill(t *testing.T) {
	dirs := []FacingDir{DirDown, DirRight, DirLeft}
	poses := []struct {
		name string
		fn   func(FacingDir) MotionPose
	}{
		{"idle", sideIdlePose},
		{"walk", func(d FacingDir) MotionPose { return sideWalkPose(d, 250) }},
		{"run", func(d FacingDir) MotionPose { return sideRunPose(d, 250) }},
	}
	for _, hat := range SideHeadgearIDs() {
		for _, hair := range []string{"short_spiky", "bald"} {
			for _, dir := range dirs {
				for _, ps := range poses {
					pose := ps.fn(dir)
					withHatSpec := sideHatSpecForFinish(hat, hair)
					ctrl := withHatSpec
					ctrl.Head = ""
					ctrl.Headgear = ""
					withHat, err := RenderAvatarCPU(withHatSpec, pose, 2)
					if err != nil {
						t.Fatalf("%s/%s/%s/%v render: %v", hat, hair, dir, ps.name, err)
					}
					withoutHat, err := RenderAvatarCPU(ctrl, pose, 2)
					if err != nil {
						t.Fatalf("%s/%s/%s/%v control render: %v", hat, hair, dir, ps.name, err)
					}
					hatPix := expectedHatPixelsForPose(t, hat, pose)
					b := withHat.Bounds()
					for y := b.Min.Y; y < b.Max.Y; y++ {
						for x := b.Min.X; x < b.Max.X; x++ {
							idx := y*b.Dx() + x
							a := withHat.NRGBAAt(x, y)
							bp := withoutHat.NRGBAAt(x, y)
							if want, ok := hatPix[idx]; ok {
								if a != want {
									t.Errorf("%s/%s/%s/%s hat pixel (%d,%d) = %v, want exact opaque sprite color %v (no shadow/tint)",
										hat, hair, dir, ps.name, x, y, a, want)
									return
								}
								continue
							}
							if a == bp {
								continue
							}
							if a.A == 0 || bp.A == 0 {
								// Hat modes may mask the head/hair base (helm hides
								// the head, caps clip fringe) - removal is not shadow.
								continue
							}
							if hair == "bald" {
								t.Errorf("%s/bald/%s/%s pixel (%d,%d) outside hat silhouette changed from %v to %v (shadow/darkening spill)",
									hat, dir, ps.name, x, y, bp, a)
								return
							}
							// With hair, caps clip the fringe and hoods/helms omit the
							// procedural hair layer, which may reveal underlying body
							// outline; reject the renderer's 2px contact-shadow tone.
							wantShadow := color.NRGBA{
								R: uint8(int(bp.R) * 58 / 100),
								G: uint8(int(bp.G) * 52 / 100),
								B: uint8(int(bp.B) * 50 / 100),
								A: 255,
							}
							if bp.A == 255 && a == wantShadow {
								t.Errorf("%s/%s/%s/%s pixel (%d,%d) outside hat silhouette darkened by contact shadow from %v to %v",
									hat, hair, dir, ps.name, x, y, bp, a)
								return
							}
						}
					}
				}
			}
		}
	}
}

func sideHatSpecForFinish(hat, hair string) data.AvatarSpec {
	return data.AvatarSpec{
		BodyType:   "balanced",
		Skin:       "warm",
		Face:       "calm",
		Expression: "calm",
		HairStyle:  hair,
		HairColor:  "brown",
		Head:       hat,
		Headgear:   hat,
	}
}
