package ui

import "testing"

func TestGearMaterialTokensValid(t *testing.T) {
	required := []string{
		"cloth_linen_beige", "cloth_ivory", "cloth_crimson", "cloth_forest", "cloth_royal_blue",
		"leather", "leather_dark", "iron", "steel_plate", "steel", "brass", "gold", "chain", "ivory", "wood",
		"city_alderbury", "city_eisenberg", "city_bruges", "city_winchester",
	}
	for _, name := range required {
		if _, ok := GearToken(name); !ok {
			t.Errorf("missing required gear token %q", name)
		}
	}

	seenNames := map[string]bool{}
	for _, e := range GearPaletteEntries() {
		if e.Name == "" || e.Domain != "material" {
			t.Errorf("bad palette entry %+v", e)
		}
		if seenNames[e.Name] {
			t.Errorf("duplicate gear palette entry %q", e.Name)
		}
		seenNames[e.Name] = true
		if e.Color.A != 0xFF {
			t.Errorf("%s alpha = %d, want opaque", e.Name, e.Color.A)
		}
		if IsPureBlack(e.Color) {
			t.Errorf("%s violates Zero Pure Black", e.Name)
		}
	}

	for _, def := range GearTokenNames() {
		ramp, ok := GearToken("" + def)
		if !ok {
			t.Errorf("GearToken(%q) not found", def)
			continue
		}
		if ramp.Outline != ColSpriteInk {
			t.Errorf("%s outline = %+v, want ColSpriteInk", def, ramp.Outline)
		}
		for i, c := range ramp.RGBA() {
			if c.A != 0xFF {
				t.Errorf("%s stop[%d] must be opaque", def, i)
			}
			if IsPureBlack(c) {
				t.Errorf("%s stop[%d] violates Zero Pure Black", def, i)
			}
		}
		if !(Luminance(ramp.Shadow) < Luminance(ramp.Mid) && Luminance(ramp.Mid) < Luminance(ramp.Highlight)) {
			t.Errorf("%s shadow/mid/highlight not strictly increasing: %.2f %.2f %.2f",
				def, Luminance(ramp.Shadow), Luminance(ramp.Mid), Luminance(ramp.Highlight))
		}
		if diff := Luminance(ramp.Mid) - Luminance(ramp.Shadow); diff < 14 {
			t.Errorf("%s shadow->mid contrast %.2f too low", def, diff)
		}
		if diff := Luminance(ramp.Highlight) - Luminance(ramp.Mid); diff < 14 {
			t.Errorf("%s mid->highlight contrast %.2f too low", def, diff)
		}
		if ramp.Specular.A != 0 && IsPureBlack(ramp.Specular) {
			t.Errorf("%s specular is pure black", def)
		}
		if ramp.Deep.A != 0 && IsPureBlack(ramp.Deep) {
			t.Errorf("%s deep is pure black", def)
		}
	}
}
