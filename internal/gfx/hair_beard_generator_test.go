package gfx

import (
	"bytes"
	"image"
	"image/color"
	"math"
	"testing"

	"github.com/silverogic/consolord/internal/data"
)

var testFacings = []FacingDir{DirDown, DirRight, DirUp, DirLeft}

func (d FacingDir) String() string {
	switch d {
	case DirDown:
		return "down"
	case DirUp:
		return "up"
	case DirLeft:
		return "left"
	default:
		return "right"
	}
}

func opaqueStats(im *image.NRGBA) (count int, colors map[color.NRGBA]int, minLum, maxLum float64) {
	colors = map[color.NRGBA]int{}
	minLum, maxLum = 1e9, -1e9
	b := im.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := im.NRGBAAt(x, y)
			if c.A == 0 {
				continue
			}
			count++
			colors[c]++
			lum := 0.2126*float64(c.R) + 0.7152*float64(c.G) + 0.0722*float64(c.B)
			if lum < minLum {
				minLum = lum
			}
			if lum > maxLum {
				maxLum = lum
			}
		}
	}
	return
}

func TestHairStylesRenderAllFacingsBodyTypesAndAreDeterministic(t *testing.T) {
	for _, body := range AllBodyTypes {
		spec := GetSpecForBodyType(body)
		for _, facing := range testFacings {
			pose := MotionPose{Action: MotionIdle, Frame: "idle", ScaleY: 1, Facing: facing}
			for _, style := range AllHairStyles {
				im1 := RenderHairLayerCPU(style, "brown", pose, spec, false)
				im2 := RenderHairLayerCPU(style, "brown", pose, spec, false)
				if im1.Bounds().Dx() != 128 || im1.Bounds().Dy() != 160 {
					t.Fatalf("%s/%s/%s bad canvas %v", body, style, facing, im1.Bounds())
				}
				if !bytes.Equal(im1.Pix, im2.Pix) {
					t.Errorf("hair %s/%s/%s not deterministic", body, style, facing)
				}
				count, colors, minLum, maxLum := opaqueStats(im1)
				if style == "bald" {
					if count != 0 {
						t.Errorf("bald hair should be empty, got %d px", count)
					}
					continue
				}
				if count < 80 {
					t.Errorf("hair %s/%s/%s too small: %d px", body, style, facing, count)
				}
				if len(colors) < 3 {
					t.Errorf("hair %s/%s/%s has only %d distinct tones", body, style, facing, len(colors))
				}
				if maxLum-minLum < 20 {
					t.Errorf("hair %s/%s/%s lacks tonal range: %.1f..%.1f", body, style, facing, minLum, maxLum)
				}
				for c := range colors {
					if c.R == 0 && c.G == 0 && c.B == 0 {
						t.Errorf("hair %s/%s/%s contains pure black", body, style, facing)
					}
				}
			}
		}
	}
}

func TestHairStylesCoverMotionPoses(t *testing.T) {
	spec := BaseCharacterSpec()
	poses := []MotionPose{
		{Action: MotionWalk, Frame: "stride0", Phase: 250, ScaleY: 1, Facing: DirDown},
		{Action: MotionWalk, Frame: "stride0", Phase: 500, ScaleY: 1, Facing: DirRight},
		{Action: MotionAttack, Frame: "attack", Phase: 480, ScaleY: 1, Facing: DirRight},
		{Action: MotionRun, Frame: "run1", Phase: 200, ScaleY: 1, Facing: DirLeft},
	}
	for _, pose := range poses {
		for _, style := range AllHairStyles {
			im := RenderHairLayerCPU(style, "auburn", pose, spec, false)
			count, _, _, _ := opaqueStats(im)
			if style == "bald" && count != 0 {
				t.Errorf("bald hair non-empty in pose %+v", pose)
			}
			if style != "bald" && count < 80 {
				t.Errorf("hair %s empty/tiny in pose %+v (%d px)", style, pose, count)
			}
		}
		for _, beard := range AllBeardStyles {
			im := RenderBeardLayerCPU(beard, "", pose, spec)
			count, _, _, _ := opaqueStats(im)
			if pose.Facing == DirUp && count != 0 {
				t.Errorf("beard %s visible in back view", beard)
			}
			if pose.Facing != DirUp && count < 20 {
				t.Errorf("beard %s tiny in pose %+v (%d px)", beard, pose, count)
			}
		}
	}
}

func TestBeardStylesRenderAllFacingsBodyTypesAndAreDeterministic(t *testing.T) {
	for _, body := range AllBodyTypes {
		spec := GetSpecForBodyType(body)
		for _, facing := range testFacings {
			pose := MotionPose{Action: MotionIdle, Frame: "idle", ScaleY: 1, Facing: facing}
			for _, beard := range AllBeardStyles {
				im1 := RenderBeardLayerCPU(beard, "", pose, spec)
				im2 := RenderBeardLayerCPU(beard, "", pose, spec)
				if !bytes.Equal(im1.Pix, im2.Pix) {
					t.Errorf("beard %s/%s/%s not deterministic", body, beard, facing)
				}
				count, colors, minLum, maxLum := opaqueStats(im1)
				if facing == DirUp {
					if count != 0 {
						t.Errorf("beard %s/%s visible in DirUp back view (%d px)", body, beard, count)
					}
					continue
				}
				if count < 40 {
					t.Errorf("beard %s/%s/%s too small: %d px", body, beard, facing, count)
				}
				if len(colors) < 3 {
					t.Errorf("beard %s/%s/%s has only %d distinct tones", body, beard, facing, len(colors))
				}
				if maxLum-minLum < 15 {
					t.Errorf("beard %s/%s/%s lacks tonal range: %.1f..%.1f", body, beard, facing, minLum, maxLum)
				}
			}
		}
	}
}

func TestHairNeverCoversEyes(t *testing.T) {
	for _, body := range AllBodyTypes {
		spec := GetSpecForBodyType(body)
		for _, facing := range []FacingDir{DirDown, DirRight, DirLeft} {
			pose := MotionPose{Action: MotionIdle, Frame: "idle", ScaleY: 1, Facing: facing}
			hc := headCenterForPose(pose, spec)
			cx, cy := hc.X/2, hc.Y/2
			for _, style := range AllHairStyles {
				if style == "bald" {
					continue
				}
				for _, clip := range []bool{false, true} {
					im := RenderHairLayerCPU(style, "brown", pose, spec, clip)
					check := func(ox, oy int) {
						if im.NRGBAAt((cx+ox)*2, (cy+oy)*2).A != 0 {
							t.Errorf("hair %s/%s/%s clip=%v covers eye cell ox=%d oy=%d", body, style, facing, clip, ox, oy)
						}
					}
					if facing == DirDown {
						for oy := 2; oy <= 6; oy++ {
							for ox := -8; ox <= 8; ox++ {
								check(ox, oy)
							}
						}
					} else {
						for oy := 2; oy <= 6; oy++ {
							for ox := 4; ox <= 10; ox++ {
								check(ox, oy)
							}
						}
					}
				}
			}
		}
	}
}

func TestBeardKeepsUpperFaceAndMouthClear(t *testing.T) {
	spec := BaseCharacterSpec()
	for _, beard := range AllBeardStyles {
		for _, facing := range []FacingDir{DirDown, DirRight, DirLeft} {
			pose := MotionPose{Action: MotionIdle, Frame: "idle", ScaleY: 1, Facing: facing}
			hc := headCenterForPose(pose, spec)
			cx, cy := hc.X/2, hc.Y/2
			im := RenderBeardLayerCPU(beard, "", pose, spec)
			if facing == DirDown {
				// eyes + nose + upper cheeks must never be masked
				for oy := -2; oy <= 6; oy++ {
					for ox := -7; ox <= 7; ox++ {
						if im.NRGBAAt((cx+ox)*2, (cy+oy)*2).A != 0 {
							t.Errorf("beard %s/%s masks upper face ox=%d oy=%d", beard, facing, ox, oy)
						}
					}
				}
				// mouth stays readable for all beard styles
				for oy := 8; oy <= 9; oy++ {
					for ox := -2; ox <= 2; ox++ {
						if im.NRGBAAt((cx+ox)*2, (cy+oy)*2).A != 0 {
							t.Errorf("beard %s masks front mouth ox=%d oy=%d", beard, ox, oy)
						}
					}
				}
			} else {
				for oy := -2; oy <= 6; oy++ {
					for ox := 4; ox <= 10; ox++ {
						if im.NRGBAAt((cx+ox)*2, (cy+oy)*2).A != 0 {
							t.Errorf("beard %s/%s masks upper side face ox=%d oy=%d", beard, facing, ox, oy)
						}
					}
				}
				// side-profile mouth line sits below the mustache
				for ox := sideEyeCenter/2 - 1; ox <= sideEyeCenter/2+1; ox++ {
					if ox <= 4 {
						continue // beard jaw may sit behind the mouth
					}
					if im.NRGBAAt((cx+ox)*2, (cy+9)*2).A != 0 {
						t.Errorf("beard %s/%s masks side mouth ox=%d", beard, facing, ox)
					}
				}
			}
		}
	}
}

func TestBeardSilhouettesAreDistinct(t *testing.T) {
	spec := BaseCharacterSpec()
	pose := MotionPose{Action: MotionIdle, Frame: "idle", ScaleY: 1, Facing: DirDown}
	hc := headCenterForPose(pose, spec)
	cx, cy := hc.X/2, hc.Y/2
	maxBelow := func(beard string) int {
		im := RenderBeardLayerCPU(beard, "", pose, spec)
		b := im.Bounds()
		maxOy := -99
		for y := b.Min.Y; y < b.Max.Y; y++ {
			for x := b.Min.X; x < b.Max.X; x++ {
				if im.NRGBAAt(x, y).A != 0 {
					oy := y/2 - cy
					if oy > maxOy {
						maxOy = oy
					}
				}
			}
		}
		return maxOy
	}
	full := maxBelow("full")
	long := maxBelow("long")
	white := maxBelow("white_beard")
	short := maxBelow("short")
	if !(white > long && long > full && full > short) {
		t.Errorf("beard lengths not layered: short=%d full=%d long=%d white=%d", short, full, long, white)
	}
	// white_beard must not be pixel-identical to long
	a := RenderBeardLayerCPU("white_beard", "", pose, spec)
	b := RenderBeardLayerCPU("long", "", pose, spec)
	if bytes.Equal(a.Pix, b.Pix) {
		t.Errorf("white_beard and long render identically")
	}
	if cx == 0 && cy == 0 {
		t.Fatal("unexpected zero head center")
	}
}

func TestHairBeardAliasesMatchCanonical(t *testing.T) {
	spec := BaseCharacterSpec()
	pose := MotionPose{Action: MotionIdle, Frame: "idle", ScaleY: 1, Facing: DirDown}
	hairCases := [][2]string{
		{"short", "short_cut"},
		{"short", "short_brown"},
		{"long_wavy", "long_wave"},
		{"curly_messy", "curly"},
	}
	for _, pair := range hairCases {
		a := RenderHairLayerCPU(pair[0], "brown", pose, spec, false)
		b := RenderHairLayerCPU(pair[1], "brown", pose, spec, false)
		if !bytes.Equal(a.Pix, b.Pix) {
			t.Errorf("hair alias %q differs from canonical %q", pair[1], pair[0])
		}
		if CanonicalHairStyle(pair[1]) != CanonicalHairStyle(pair[0]) {
			t.Errorf("CanonicalHairStyle(%q) != CanonicalHairStyle(%q)", pair[1], pair[0])
		}
	}
	if CanonicalHairStyle("unknown_future_style") != "unknown_future_style" {
		t.Errorf("unknown style must pass through unchanged")
	}
	ba := RenderBeardLayerCPU("short", "", pose, spec)
	bb := RenderBeardLayerCPU("brown_beard", "", pose, spec)
	if !bytes.Equal(ba.Pix, bb.Pix) {
		t.Errorf("beard alias short differs from brown_beard")
	}
	whiteEmpty := RenderBeardLayerCPU("white_beard", "", pose, spec)
	whiteSilver := RenderBeardLayerCPU("white_beard", "silver", pose, spec)
	whiteMatch := RenderBeardLayerCPU("white_beard", "match", pose, spec)
	if !bytes.Equal(whiteEmpty.Pix, whiteSilver.Pix) || !bytes.Equal(whiteMatch.Pix, whiteSilver.Pix) {
		t.Errorf("white_beard default/match color must resolve to silver")
	}
}

func TestHatClippingRemovesCrownAndKeepsFringe(t *testing.T) {
	spec := BaseCharacterSpec()
	for _, facing := range testFacings {
		pose := MotionPose{Action: MotionIdle, Frame: "idle", ScaleY: 1, Facing: facing}
		hc := headCenterForPose(pose, spec)
		cx, cy := hc.X/2, hc.Y/2
		for _, style := range AllHairStyles {
			if style == "bald" {
				continue
			}
			clipped := RenderHairLayerCPU(style, "auburn", pose, spec, true)
			for ly := 0; ly < cy-1; ly++ {
				for lx := 0; lx < 64; lx++ {
					if clipped.NRGBAAt(lx*2, ly*2).A != 0 {
						t.Fatalf("clipped hair %s/%s still has crown cell at logical (%d,%d), head row cy-1=%d", style, facing, lx, ly, cy-1)
					}
				}
			}
			// Fringe/temple hair must remain visible below the clip line
			fringe := 0
			for oy := 0; oy <= 2; oy++ {
				for ox := -14; ox <= 14; ox++ {
					lx, ly := cx+ox, cy+oy
					if lx < 0 || ly < 0 || lx >= 64 || ly >= 80 {
						continue
					}
					if clipped.NRGBAAt(lx*2, ly*2).A != 0 {
						fringe++
					}
				}
			}
			if fringe < 6 {
				t.Errorf("clipped hair %s/%s left too little fringe (%d cells)", style, facing, fringe)
			}
		}
	}
}

func TestHatClippingCompositeNeverPokesAboveBrim(t *testing.T) {
	caps := []string{"wizard_hat", "straw_hat", "tricorn_hat", "scholar_cap", "bishop_mitre"}
	styles := []string{"short_spiky", "short", "long_wavy", "curly_messy", "slicked_back", "parted", "ponytail"}
	for _, hat := range caps {
		for _, style := range styles {
			for _, dir := range []FacingDir{DirDown, DirRight, DirUp} {
				pose := MotionPose{Frame: "idle", ScaleY: 1, Facing: dir}
				bald := data.AvatarSpec{BodyType: "balanced", Skin: "warm", HairStyle: "bald", Head: hat, Headgear: hat, Face: "calm"}
				haired := data.AvatarSpec{BodyType: "balanced", Skin: "warm", HairStyle: style, Head: hat, Headgear: hat, HairColor: "auburn", Face: "calm"}
				imA, err := RenderAvatarCPU(bald, pose, 2)
				if err != nil {
					t.Fatal(err)
				}
				imB, err := RenderAvatarCPU(haired, pose, 2)
				if err != nil {
					t.Fatal(err)
				}
				hc := headCenterForPose(pose, GetSpecForBodyType("balanced"))
				cy := hc.Y / 2
				// Hair may change pixels only at or below the brim line (logical row cy-1)
				for y := 0; y < (cy-1)*2; y++ {
					for x := 0; x < 128; x++ {
						a := imA.NRGBAAt(x, y)
						b := imB.NRGBAAt(x, y)
						if a != b {
							t.Fatalf("hat %s + hair %s dir %s changed pixel above brim at (%d,%d)", hat, style, dir, x, y)
						}
					}
				}
				if dir != DirUp {
					// hair must actually be visible beneath the cap (no bald gap)
					diff := 0
					for y := (cy - 1) * 2; y < (cy+6)*2 && y < 160; y++ {
						for x := 0; x < 128; x++ {
							if imA.NRGBAAt(x, y) != imB.NRGBAAt(x, y) {
								diff++
							}
						}
					}
					if diff < 20 {
						t.Errorf("hat %s + hair %s dir %s left a bald gap (diff=%d px)", hat, style, dir, diff)
					}
				}
			}
		}
	}
}

func TestHairAndBeardCompositeAllBodyTypes(t *testing.T) {
	for _, body := range AllBodyTypes {
		specs := []data.AvatarSpec{
			{BodyType: body, Skin: "warm", HairStyle: "short_spiky", HairColor: "brown", Beard: "full", BeardColor: "brown", Outfit: "knight_plate", Headgear: "iron_helm"},
			{BodyType: body, Skin: "light", HairStyle: "long_wavy", HairColor: "silver", Beard: "white_beard", BeardColor: "silver", Outfit: "scholar_robe", Headgear: "none"},
			{BodyType: body, Skin: "tan", HairStyle: "curly_messy", HairColor: "black", Beard: "brown_beard", BeardColor: "black", Outfit: "archer_tunic", Headgear: "ranger_hood"},
			{BodyType: body, Skin: "warm", HairStyle: "ponytail", HairColor: "auburn", Beard: "long", BeardColor: "auburn", Outfit: "merchant_coat", Headgear: "tricorn_hat"},
		}
		for _, spec := range specs {
			for _, dir := range testFacings {
				pose := MotionPose{Action: MotionIdle, Frame: "idle", ScaleY: 1, Facing: dir}
				im1, err := RenderAvatarCPU(spec, pose, 2)
				if err != nil {
					t.Fatalf("RenderAvatarCPU(%s/%s): %v", body, dir, err)
				}
				if im1.Bounds().Dx() != 128 || im1.Bounds().Dy() != 160 {
					t.Fatalf("unexpected bounds %v", im1.Bounds())
				}
				count, _, _, _ := opaqueStats(im1)
				if count < 1000 {
					t.Errorf("composite %s/%s/%s too sparse: %d px", body, spec.HairStyle, dir, count)
				}
			}
		}
	}
}

func TestHairBeardToneRampHasFourDistinctStops(t *testing.T) {
	for _, colorName := range []string{"brown", "black", "silver", "blonde", "auburn"} {
		ramp := hairRampNRGBA(colorName)
		if ramp[0] == ramp[1] || ramp[1] == ramp[2] || ramp[2] == ramp[3] {
			t.Errorf("hair ramp %s has duplicate stops: %+v", colorName, ramp)
		}
		for _, c := range ramp {
			if c.R == 0 && c.G == 0 && c.B == 0 {
				t.Errorf("hair ramp %s contains pure black", colorName)
			}
		}
		// Luminance must increase monotonically outline < shadow < mid < highlight
		lums := []float64{}
		for _, c := range ramp {
			lums = append(lums, 0.2126*float64(c.R)+0.7152*float64(c.G)+0.0722*float64(c.B))
		}
		if math.IsNaN(lums[0]) || !(lums[0] < lums[1] && lums[1] < lums[2] && lums[2] < lums[3]) {
			t.Errorf("hair ramp %s not monotonic: %v", colorName, lums)
		}
	}
}
