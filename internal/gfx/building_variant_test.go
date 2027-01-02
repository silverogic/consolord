package gfx

import (
	"bytes"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

// P4 verification: every city facade variant must render at the exact base
// dimensions (anchors/window points/footprints/shadows stay valid), differ
// visually from the base art, keep the door anchor on opaque facade pixels,
// and leave the base palette untouched after rendering.

func TestBuildingVariantDimensions(t *testing.T) {
	for _, city := range BuildingVariantCities() {
		for _, id := range BuildingArtIDs() {
			base := RenderBuildingArt(id)
			v := RenderBuildingArtFor(id, city)
			if v == nil {
				t.Fatalf("%s/%s: variant render is nil", city, id)
			}
			bw, bh := base.Bounds().Dx(), base.Bounds().Dy()
			vw, vh := v.Bounds().Dx(), v.Bounds().Dy()
			if vw != bw || vh != bh {
				t.Fatalf("%s/%s: variant size %dx%d != base %dx%d — anchors would break", city, id, vw, vh, bw, bh)
			}
		}
	}
}

func TestBuildingVariantDiffersFromBase(t *testing.T) {
	for _, city := range BuildingVariantCities() {
		for _, id := range BuildingArtIDs() {
			base := RenderBuildingArt(id)
			v := RenderBuildingArtFor(id, city)
			diff := 0
			for y := 0; y < base.Bounds().Dy(); y++ {
				for x := 0; x < base.Bounds().Dx(); x++ {
					if base.RGBAAt(x, y) != v.RGBAAt(x, y) {
						diff++
					}
				}
			}
			if diff < 500 {
				t.Fatalf("%s/%s: variant differs from base by only %d px — theme not applied", city, id, diff)
			}
		}
	}
}

func TestBuildingVariantPaletteRestored(t *testing.T) {
	// Rendering a variant must not leak theme colours into the base palette:
	// a base render before and after variant renders must be byte-identical.
	before := RenderBuildingArt("tavern")
	for _, city := range BuildingVariantCities() {
		RenderBuildingArtFor("chapel", city)
		RenderBuildingArtFor("smithy", city)
	}
	after := RenderBuildingArt("tavern")
	if !bytes.Equal(before.Pix, after.Pix) {
		t.Fatal("base palette leaked after variant renders")
	}
	if bldBrickCourses || bldPointedArches {
		t.Fatal("variant flags leaked after render")
	}
}

func TestBuildingVariantDoorAnchorOpaque(t *testing.T) {
	// The door anchor column must still land on opaque facade pixels in every
	// variant (same geometry as base, but verify anyway as a regression net).
	for _, city := range BuildingVariantCities() {
		for _, id := range BuildingArtIDs() {
			im := RenderBuildingArtFor(id, city)
			m, _ := BuildingMetaFor(id)
			b := im.Bounds()
			dx := int(m.DoorAnchorX * float64(b.Dx()))
			opaque := 0
			for y := int(float64(b.Dy()) * 0.6); y < b.Dy()-2; y++ {
				for x := dx - 3; x <= dx+3; x++ {
					if x < 0 || x >= b.Dx() {
						continue
					}
					if im.RGBAAt(x, y).A > 40 {
						opaque++
					}
				}
			}
			// Count total samples the same way for a ratio check.
			total := 0
			for y := int(float64(b.Dy()) * 0.6); y < b.Dy()-2; y++ {
				for x := dx - 3; x <= dx+3; x++ {
					if x >= 0 && x < b.Dx() {
						total++
					}
				}
			}
			if total == 0 || opaque*2 < total {
				t.Fatalf("%s/%s: door anchor misses variant sprite (%d/%d opaque)", city, id, opaque, total)
			}
		}
	}
}

func TestBuildingVariantPNGsCommitted(t *testing.T) {
	// The variant PNGs are committed assets; make sure they exist, decode,
	// and match the procedural render dimensions.
	for _, city := range BuildingVariantCities() {
		for _, id := range BuildingArtIDs() {
			path := filepath.Join("assets", "sprites", "buildings", city+"_"+id+".png")
			f, err := os.Open(path)
			if err != nil {
				t.Fatalf("missing variant sprite %s: %v", path, err)
			}
			im, err := png.Decode(f)
			f.Close()
			if err != nil {
				t.Fatalf("cannot decode %s: %v", path, err)
			}
			want := RenderBuildingArtFor(id, city)
			if im.Bounds().Dx() != want.Bounds().Dx() || im.Bounds().Dy() != want.Bounds().Dy() {
				t.Fatalf("%s: size %v != procedural %v", path, im.Bounds(), want.Bounds())
			}
		}
	}
}

func TestBuildingMetaStateFXAnchors(t *testing.T) {
	// P5 anchors must sit inside the sprite and on the expected buildings.
	for _, id := range BuildingArtIDs() {
		m, _ := BuildingMetaFor(id)
		for _, p := range m.SmokePoints {
			if p.U <= 0 || p.U >= 1 || p.V <= 0 || p.V >= 1 {
				t.Fatalf("%s: smoke point (%v,%v) outside sprite", id, p.U, p.V)
			}
		}
		for _, p := range []*WindowPoint{m.ForgeGlow, m.SignGlow} {
			if p == nil {
				continue
			}
			if p.U <= 0 || p.U >= 1 || p.V <= 0 || p.V >= 1 {
				t.Fatalf("%s: glow anchor (%v,%v) outside sprite", id, p.U, p.V)
			}
		}
	}
	if m, _ := BuildingMetaFor("smithy"); m.ForgeGlow == nil {
		t.Fatal("smithy missing ForgeGlow anchor")
	}
	if m, _ := BuildingMetaFor("tavern"); m.SignGlow == nil {
		t.Fatal("tavern missing SignGlow anchor")
	}
	// Smoke emitters only on buildings that actually paint a chimney.
	for _, id := range BuildingArtIDs() {
		m, _ := BuildingMetaFor(id)
		switch id {
		case "cottage", "tavern", "smithy":
			if len(m.SmokePoints) == 0 {
				t.Fatalf("%s has a chimney but no SmokePoints", id)
			}
		default:
			if len(m.SmokePoints) != 0 {
				t.Fatalf("%s has SmokePoints but no chimney", id)
			}
		}
	}
}
