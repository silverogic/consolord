package ui

import (
	"image/color"

	"github.com/silverogic/consolord/internal/data"
)

// MaterialRamp extends the canonical 4-step character ToneRamp with optional
// material-specific stops used by richer gear passes (specular glint / deep AO).
// Outline is always ColSpriteInk for character gear.
type MaterialRamp struct {
	ToneRamp
	Kind     string
	Specular color.RGBA
	Deep     color.RGBA
}

func hexToRGBA(hex uint32) color.RGBA {
	if hex == 0 {
		return color.RGBA{}
	}
	return RGB(hex)
}

// GearToken resolves a named gear palette token into a MaterialRamp.
func GearToken(name string) (MaterialRamp, bool) {
	def, ok := data.LookupGearToken(name)
	if !ok {
		return MaterialRamp{}, false
	}
	return MaterialRamp{
		ToneRamp: NewCharacterRamp(def.Ramp[0], def.Ramp[1], def.Ramp[2]),
		Kind:     def.Kind,
		Specular: hexToRGBA(def.Specular),
		Deep:     hexToRGBA(def.Deep),
	}, true
}

// GearTokenNames returns all gear token names in stable order.
func GearTokenNames() []string {
	return data.GearTokenNames()
}

// GearPaletteEntries exposes every gear token stop in PaletteEntry form so
// palette consistency tests can validate ordering, contrast, and Zero Pure Black.
func GearPaletteEntries() []PaletteEntry {
	defs := data.GearTokenDefs()
	out := make([]PaletteEntry, 0, len(defs)*4)
	for _, def := range defs {
		ramp := NewCharacterRamp(def.Ramp[0], def.Ramp[1], def.Ramp[2])
		out = append(out,
			PaletteEntry{Name: def.Name + ".outline", Domain: "material", Color: ramp.Outline},
			PaletteEntry{Name: def.Name + ".shadow", Domain: "material", Color: ramp.Shadow},
			PaletteEntry{Name: def.Name + ".mid", Domain: "material", Color: ramp.Mid},
			PaletteEntry{Name: def.Name + ".highlight", Domain: "material", Color: ramp.Highlight},
		)
		if def.Specular != 0 {
			out = append(out, PaletteEntry{Name: def.Name + ".specular", Domain: "material", Color: RGB(def.Specular)})
		}
		if def.Deep != 0 {
			out = append(out, PaletteEntry{Name: def.Name + ".deep", Domain: "material", Color: RGB(def.Deep)})
		}
	}
	return out
}
