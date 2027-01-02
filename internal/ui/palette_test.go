package ui

import (
	"image/color"
	"testing"
)

func TestMasterPaletteZeroPureBlackAndValidEntries(t *testing.T) {
	entries := MasterPaletteEntries()
	if len(entries) == 0 {
		t.Fatal("MasterPaletteEntries must not be empty")
	}
	seen := make(map[string]bool, len(entries))
	validDomains := map[string]bool{"outline": true, "world": true, "character": true, "ui": true}

	for _, e := range entries {
		if e.Name == "" {
			t.Fatal("palette entry missing name")
		}
		if seen[e.Name] {
			t.Errorf("duplicate palette entry %q", e.Name)
		}
		seen[e.Name] = true
		if !validDomains[e.Domain] {
			t.Errorf("%s has invalid domain %q", e.Name, e.Domain)
		}
		if e.Color.A == 0 {
			t.Errorf("%s has zero alpha", e.Name)
		}
		if IsPureBlack(e.Color) {
			t.Errorf("%s violates Zero Pure Black (#000000) rule: %+v", e.Name, e.Color)
		}
	}
}

func TestOutlineRulesConsistency(t *testing.T) {
	cases := []struct {
		name string
		role OutlineRole
		want color.RGBA
	}{
		{"world", OutlineWorld, ColInk},
		{"character", OutlineCharacter, ColSpriteInk},
		{"ui", OutlineUI, ColUIFrameOuter},
	}
	for _, tc := range cases {
		got := OutlineColor(tc.role)
		if got != tc.want {
			t.Errorf("OutlineColor(%s) = %+v, want %+v", tc.name, got, tc.want)
		}
		if got.A != 0xFF {
			t.Errorf("OutlineColor(%s) must be opaque, got A=%d", tc.name, got.A)
		}
		if IsPureBlack(got) {
			t.Errorf("OutlineColor(%s) must not be pure black", tc.name)
		}
		if lum := Luminance(got); lum >= 70 {
			t.Errorf("OutlineColor(%s) luminance %.2f is too bright for crisp outline contrast", tc.name, lum)
		}
		if gotN := OutlineNRGBA(tc.role); gotN != ToNRGBA(got) {
			t.Errorf("OutlineNRGBA(%s) = %+v, want %+v", tc.name, gotN, ToNRGBA(got))
		}
	}
}

func assertValidToneRamp(t *testing.T, name string, r ToneRamp, wantOutline color.RGBA) {
	t.Helper()
	if r.Outline != wantOutline {
		t.Errorf("%s outline = %+v, want %+v", name, r.Outline, wantOutline)
	}
	stops := r.RGBA()
	nStops := r.NRGBA()
	for i, c := range stops {
		if c.A != 0xFF {
			t.Errorf("%s stop[%d] must be opaque, got A=%d", name, i, c.A)
		}
		if IsPureBlack(c) {
			t.Errorf("%s stop[%d] violates Zero Pure Black rule", name, i)
		}
		if nStops[i] != ToNRGBA(c) {
			t.Errorf("%s NRGBA[%d] mismatch", name, i)
		}
	}
	for i := 0; i < len(stops)-1; i++ {
		l0, l1 := Luminance(stops[i]), Luminance(stops[i+1])
		if l0 >= l1 {
			t.Errorf("%s luminance not strictly increasing at step %d->%d: %.2f >= %.2f (%+v -> %+v)",
				name, i, i+1, l0, l1, stops[i], stops[i+1])
		}
	}
}

func TestToneRampsMonotonicLuminance(t *testing.T) {
	worldRamps := map[string]ToneRamp{
		"RampCobble": RampCobble,
		"RampStone":  RampStone,
		"RampCave":   RampCave,
		"RampWood":   RampWood,
		"RampGrass":  RampGrass,
		"RampWater":  RampWater,
	}
	for name, ramp := range worldRamps {
		assertValidToneRamp(t, name, ramp, ColInk)
	}

	for _, city := range []string{"alderbury", "eisenberg", "bruges", "winchester"} {
		assertValidToneRamp(t, "CityRoofRamp("+city+")", CityRoofRamp(city).ToneRamp(), ColInk)
	}

	charRamps := map[string]ToneRamp{
		"RampLeatherBoot":   RampLeatherBoot,
		"RampPlateBoot":     RampPlateBoot,
		"RampPlateGauntlet": RampPlateGauntlet,
		"RampLeatherGlove":  RampLeatherGlove,
	}
	for name, ramp := range charRamps {
		assertValidToneRamp(t, name, ramp, ColSpriteInk)
	}

	for _, hair := range []string{"brown", "black", "silver", "blonde", "auburn"} {
		assertValidToneRamp(t, "HairToneRamp("+hair+")", HairToneRamp(hair), ColSpriteInk)
	}
	for _, skin := range []string{"warm", "light", "tan", "bronze"} {
		assertValidToneRamp(t, "SkinToneRamp("+skin+")", SkinToneRamp(skin), ColSpriteInk)
	}
}

func TestColorScaleHelpers(t *testing.T) {
	for _, skin := range []string{"light", "tan", "bronze"} {
		c, ok := SkinColorScale(skin)
		if !ok || c.A != 0xFF || IsPureBlack(c) {
			t.Errorf("SkinColorScale(%q) = (%+v, %v), want opaque non-black tint", skin, c, ok)
		}
	}
	if _, ok := SkinColorScale("warm"); ok {
		t.Error("SkinColorScale(warm) should return false (unmodified base)")
	}

	for _, hair := range []string{"black", "blonde", "silver", "auburn"} {
		c, ok := HairColorScale(hair)
		if !ok || c.A != 0xFF || IsPureBlack(c) {
			t.Errorf("HairColorScale(%q) = (%+v, %v), want opaque non-black tint", hair, c, ok)
		}
	}
	if _, ok := HairColorScale("brown"); ok {
		t.Error("HairColorScale(brown) should return false (unmodified base)")
	}
}

func TestPaletteHelpers(t *testing.T) {
	c := RGB(0x231B17)
	if c != ColInk {
		t.Fatalf("RGB(0x231B17) = %+v, want ColInk %+v", c, ColInk)
	}
	if NRGBA(0x311F27) != ToNRGBA(ColSpriteInk) {
		t.Fatal("NRGBA(0x311F27) did not match ColSpriteInk")
	}
	if wa := WithAlpha(ColInk, 0x80); wa.R != ColInk.R || wa.G != ColInk.G || wa.B != ColInk.B || wa.A != 0x80 {
		t.Fatalf("WithAlpha returned %+v", wa)
	}
	if !IsPureBlack(color.RGBA{0, 0, 0, 255}) {
		t.Fatal("expected opaque #000000 to be detected as pure black")
	}
	if IsPureBlack(color.RGBA{0, 0, 0, 0}) {
		t.Fatal("expected transparent zero color not to be flagged as pure black")
	}
	wr := NewWorldRamp(0x403028, 0x806050, 0xC0A090)
	assertValidToneRamp(t, "NewWorldRamp", wr, ColInk)
	cr := NewCharacterRamp(0x403038, 0x806070, 0xC0A0B0)
	assertValidToneRamp(t, "NewCharacterRamp", cr, ColSpriteInk)
}
