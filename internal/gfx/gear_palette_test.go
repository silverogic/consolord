package gfx

import (
	"testing"

	"github.com/silverogic/consolord/internal/data"
	"github.com/silverogic/consolord/internal/ui"
)

func TestGearRecipeTokensResolveToPaletteRamps(t *testing.T) {
	book, err := data.LoadGearRecipes()
	if err != nil {
		t.Fatalf("LoadGearRecipes: %v", err)
	}
	allowed := map[[3]uint32]bool{}
	for _, name := range ui.GearTokenNames() {
		tok, ok := ui.GearToken(name)
		if !ok {
			t.Fatalf("ui.GearToken(%q) missing", name)
		}
		allowed[[3]uint32{uint32(tok.Shadow.R)<<16 | uint32(tok.Shadow.G)<<8 | uint32(tok.Shadow.B),
			uint32(tok.Mid.R)<<16 | uint32(tok.Mid.G)<<8 | uint32(tok.Mid.B),
			uint32(tok.Highlight.R)<<16 | uint32(tok.Highlight.G)<<8 | uint32(tok.Highlight.B)}] = true
	}

	for _, r := range book.Recipes {
		if r.Version == 2 {
			if r.PrimaryToken == "" || !allowed[r.PrimaryRamp] {
				t.Errorf("%s primary ramp %x does not match any gear palette token", r.ID, r.PrimaryRamp)
			}
			if r.TrimToken == "" || !allowed[r.TrimRamp] {
				t.Errorf("%s trim ramp %x does not match any gear palette token", r.ID, r.TrimRamp)
			}
			if r.AccentToken != "" && !allowed[r.AccentRamp] {
				t.Errorf("%s accent ramp %x does not match any gear palette token", r.ID, r.AccentRamp)
			}
		}
		// Rendering with the recipe ramp must use only runtime palette colors and
		// never violate the Zero Pure Black rule.
		for _, field := range []struct {
			name string
			ramp [3]uint32
		}{{"primary", r.PrimaryRamp}, {"trim", r.TrimRamp}, {"accent", r.AccentRamp}} {
			if field.ramp == [3]uint32{} {
				continue
			}
			p := recipeRamp(field.ramp)
			for i, c := range p {
				if ui.IsPureBlack(ui.RGB(uint32(c.R)<<16 | uint32(c.G)<<8 | uint32(c.B))) {
					t.Errorf("%s %s ramp stop %d is pure black", r.ID, field.name, i)
				}
			}
		}
	}
}
