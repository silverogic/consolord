package gfx

import (
	"bytes"
	"image"
	"image/color"
	"math"
	"testing"

	"github.com/silverogic/consolord/internal/data"
)

var wornCaps = []string{"wizard_hat", "straw_hat", "tricorn_hat", "scholar_cap"}

func decodeEmbeddedPNG(t *testing.T, path string) image.Image {
	t.Helper()
	raw, err := assetsFS.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	im, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("decode %s: %v", path, err)
	}
	return im
}

// TestCapsFrontBrimHasNoHollowOpening guards against the front-view cap artwork slipping
// back to a dark under-brim opening: the central brim zone above the eyes must be lit
// brim fabric, not the near-black inner hole that previously sat above the face.
func TestCapsFrontBrimHasNoHollowOpening(t *testing.T) {
	// Mean luminance floors measured in canonical front render region x=54..74, y=32..46.
	// Pre-fix values were wizard=54.6, straw=114.3, tricorn=61.3, scholar=50.1.
	minMeanLum := map[string]float64{
		"wizard_hat":  72,
		"straw_hat":   128,
		"tricorn_hat": 76,
		"scholar_cap": 60,
	}
	for _, hat := range wornCaps {
		av := data.AvatarSpec{
			BodyType: "balanced", Skin: "warm", Face: "calm",
			Head: hat, Headgear: hat, HairStyle: "short_spiky", HairColor: "brown",
		}
		im, err := RenderAvatarCPU(av, MotionPose{Action: MotionIdle, Frame: "idle", ScaleY: 1, Facing: DirDown}, 2)
		if err != nil {
			t.Fatalf("%s: %v", hat, err)
		}
		sum, n := 0, 0
		for y := 32; y <= 46; y++ {
			for x := 54; x <= 74; x++ {
				c := im.NRGBAAt(x, y)
				sum += (int(c.R)*299 + int(c.G)*587 + int(c.B)*114) / 1000
				n++
			}
		}
		mean := float64(sum) / float64(n)
		if mean < minMeanLum[hat] {
			t.Errorf("%s front brim looks like a hollow dark opening: mean luminance %.1f < %.0f", hat, mean, minMeanLum[hat])
		}
	}
}

// TestCapHairFringeColoredUnderBrim asserts the clipped hairline under caps is rendered in
// hair tones (not an ink-outlined dark band) for every body type and hair style, so the hat
// visually sits on hair/head instead of floating over a dark hole.
func TestCapHairFringeColoredUnderBrim(t *testing.T) {
	ramp := hairRampNRGBA("brown")
	isHair := func(c color.NRGBA) bool {
		for i := 1; i < 4; i++ {
			if c == ramp[i] {
				return true
			}
		}
		return false
	}
	styles := []string{"short_spiky", "long_wavy", "curly_messy", "slicked_back", "parted", "ponytail", "short"}
	for _, body := range AllBodyTypes {
		spec := GetSpecForBodyType(body)
		pose := MotionPose{Action: MotionIdle, Frame: "idle", ScaleY: 1, Facing: DirDown}
		hc := headCenterForPose(pose, spec)
		cx, cy := hc.X/2, hc.Y/2
		for _, hat := range wornCaps {
			for _, style := range styles {
				av := data.AvatarSpec{
					BodyType: body, Skin: "warm", Face: "calm",
					Head: hat, Headgear: hat, HairStyle: style, HairColor: "brown",
				}
				im, err := RenderAvatarCPU(av, pose, 2)
				if err != nil {
					t.Fatalf("%s/%s/%s: %v", body, hat, style, err)
				}
				// Main hairline band row (logical row cy): sample central cells ox -3..5
				// (the parted style intentionally leaves a 1-cell part groove at ox=-4).
				for ox := -3; ox <= 5; ox++ {
					for dx := 0; dx < 2; dx++ {
						for dy := 0; dy < 2; dy++ {
							px := (cx+ox)*2 + dx
							py := cy*2 + dy
							c := im.NRGBAAt(px, py)
							if !isHair(c) {
								t.Fatalf("%s/%s/%s hairline under brim at (%d,%d) = %v, want hair tone (not ink band)", body, hat, style, px, py, c)
							}
						}
					}
				}
			}
		}
	}
}

// TestHatsCastNoContactShadow guards against hats re-introducing the 2px contact
// occlusion shadow that used to darken the face/hair/forehead pixels just below the
// brim. A cast shadow pixel is exactly the 58/52/50% darkened version of the same
// pixel rendered without the hat. Covers every headgear wear mode (cap, full helm,
// hood), all hat assets, front and side views, haired and bald cuts.
func TestHatsCastNoContactShadow(t *testing.T) {
	hats := []string{
		"wizard_hat", "straw_hat", "tricorn_hat", "scholar_cap", "bishop_mitre",
		"iron_helm", "ranger_hood",
	}
	dirs := []FacingDir{DirDown, DirRight}
	hairVariants := []string{"short_spiky", "bald"}
	shadowTone := func(c color.NRGBA) color.NRGBA {
		return color.NRGBA{
			R: uint8(int(c.R) * 58 / 100),
			G: uint8(int(c.G) * 52 / 100),
			B: uint8(int(c.B) * 50 / 100),
			A: 255,
		}
	}
	for _, body := range []string{"balanced", "broad"} {
		for _, hat := range hats {
			for _, style := range hairVariants {
				for _, dir := range dirs {
					pose := MotionPose{Action: MotionIdle, Frame: "idle", ScaleY: 1, Facing: dir}
					base := data.AvatarSpec{
						BodyType: body, Skin: "warm", Face: "calm",
						HairStyle: style, HairColor: "brown",
						Head: hat, Headgear: hat,
					}
					control := base
					control.Head = ""
					control.Headgear = ""
					withHat, err := RenderAvatarCPU(base, pose, 2)
					if err != nil {
						t.Fatalf("%s/%s/%s/%s: %v", body, hat, style, dir, err)
					}
					withoutHat, err := RenderAvatarCPU(control, pose, 2)
					if err != nil {
						t.Fatalf("%s/%s/%s/%s control: %v", body, hat, style, dir, err)
					}
					// Head region covering brim, forehead, face and neck.
					for y := 16; y < 96; y++ {
						for x := 0; x < 128; x++ {
							a := withHat.NRGBAAt(x, y)
							b := withoutHat.NRGBAAt(x, y)
							if a.A != 255 || b.A != 255 {
								continue
							}
							if a != b && a == shadowTone(b) {
								t.Errorf("%s/%s/%s/%s: contact shadow pixel at (%d,%d): hat=%v control=%v",
									body, hat, style, dir, x, y, a, b)
								return
							}
						}
					}
				}
			}
		}
	}
}

// TestRangerHoodFaceWindowCentered checks the hood artwork's face opening is centered on the
// canvas axis so both eyes and the mouth are framed by the hood when worn.
func TestRangerHoodFaceWindowCentered(t *testing.T) {
	im := decodeEmbeddedPNG(t, "assets/sprites/paperdoll/head/ranger_hood.png")
	b := im.Bounds()
	// Inspect logical rows 16..28 (pixel rows 32..57) inside the hood's face window.
	sumCenter, rows := 0.0, 0
	for ly := 16; ly <= 28; ly++ {
		gapStart, gapEnd := -1, -1
		seenOpaque := false
		for lx := 16; lx < 48; lx++ {
			_, _, _, a := im.At(lx*2, ly*2).RGBA()
			opaque := a > 0x8000
			if opaque {
				seenOpaque = true
				if gapStart >= 0 && gapEnd < 0 && seenOpaque {
					// gap closed by right rim
					gapEnd = lx - 1
				}
			} else if seenOpaque && gapStart < 0 {
				gapStart = lx
			}
		}
		if gapStart < 0 || gapEnd < 0 {
			continue
		}
		widthLogical := gapEnd - gapStart + 1
		if widthLogical < 8 {
			t.Errorf("ranger_hood row %d face window too narrow: %d logical cells", ly, widthLogical)
		}
		// Center in source pixel coordinates.
		center := float64((gapStart*2 + gapEnd*2 + 2)) / 2.0
		sumCenter += center
		rows++
	}
	if rows < 6 {
		t.Fatalf("ranger_hood face window rows found = %d, want >= 6", rows)
	}
	center := sumCenter / float64(rows)
	if math.Abs(center-float64(b.Dx())/2) > 2.0 {
		t.Errorf("ranger_hood face window center x=%.1f, want %.1f ±2", center, float64(b.Dx())/2)
	}
}

// TestIronHelmVisorAtEyeLevel verifies the T-visor slit lands on the canonical eye band (y=55..64)
// in the fitted front view rather than riding above the face.
func TestIronHelmVisorAtEyeLevel(t *testing.T) {
	av := data.AvatarSpec{
		BodyType: "balanced", Skin: "warm", Face: "calm",
		Head: "iron_helm", Headgear: "iron_helm", HairStyle: "short_spiky", HairColor: "brown",
	}
	im, err := RenderAvatarCPU(av, MotionPose{Action: MotionIdle, Frame: "idle", ScaleY: 1, Facing: DirDown}, 2)
	if err != nil {
		t.Fatal(err)
	}
	// The T-visor horizontal slit is a wide run of #303030 pixels across the central face.
	// Smaller #303030 accents elsewhere on the helm are ignored.
	weightedY, pixels := 0, 0
	visorMinY, visorMaxY := 999, -1
	for y := 44; y <= 72; y++ {
		rowCount := 0
		for x := 52; x <= 76; x++ {
			c := im.NRGBAAt(x, y)
			if c.R == 0x30 && c.G == 0x30 && c.B == 0x30 {
				rowCount++
			}
		}
		if rowCount >= 8 {
			weightedY += y * rowCount
			pixels += rowCount
			if y < visorMinY {
				visorMinY = y
			}
			if y > visorMaxY {
				visorMaxY = y
			}
		}
	}
	if pixels < 12 {
		t.Fatalf("iron_helm front visor slit not found (pixels=%d)", pixels)
	}
	mid := float64(weightedY) / float64(pixels)
	if mid < 55 || mid > 64 {
		t.Errorf("iron_helm visor center y=%.1f (rows %d..%d) outside eye band 55..64", mid, visorMinY, visorMaxY)
	}
	// Ensure no stray horizontal opening on the forehead above the eyes.
	if visorMinY < 52 {
		t.Errorf("iron_helm visor starts too high at y=%d", visorMinY)
	}
}

// TestCapAssetsExistAndStayOpaque guards against the patched embedded PNGs being dropped
// or acquiring semi-transparent halo pixels.
func TestCapAssetsExistAndStayOpaque(t *testing.T) {
	for _, hat := range wornCaps {
		for _, suffix := range []string{"", "_up"} {
			path := "assets/sprites/paperdoll/head/" + hat + suffix + ".png"
			im := decodeEmbeddedPNG(t, path)
			if im.Bounds().Dx() != PaperDollW || im.Bounds().Dy() != PaperDollH {
				t.Errorf("%s bounds = %v, want 128x160", path, im.Bounds())
			}
			bb := im.Bounds()
			for y := bb.Min.Y; y < bb.Max.Y; y++ {
				for x := bb.Min.X; x < bb.Max.X; x++ {
					_, _, _, a := im.At(x, y).RGBA()
					if a != 0 && a>>8 < 250 {
						t.Fatalf("%s has semi-transparent pixel at (%d,%d) alpha=%d", path, x, y, a>>8)
					}
				}
			}
		}
	}
}
