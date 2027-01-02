package gfx

import (
	"bytes"
	"image/color"
	"testing"

	"github.com/silverogic/consolord/internal/game"
	"github.com/silverogic/consolord/internal/tavernbargen"
)

func TestTavernBarAssetsCommittedMatchGenerator(t *testing.T) {
	assets, err := tavernbargen.Assets()
	if err != nil {
		t.Fatal(err)
	}
	registered := map[string]bool{}
	for _, id := range hdPropIDs {
		registered[id] = true
	}
	if len(assets) != len(tavernbargen.AssetNames()) {
		t.Fatalf("generated assets = %d, want %d", len(assets), len(tavernbargen.AssetNames()))
	}
	for i, a := range assets {
		if a.Name != tavernbargen.AssetNames()[i] {
			t.Fatalf("asset order mismatch at %d: %q vs %q", i, a.Name, tavernbargen.AssetNames()[i])
		}
		if !registered[a.Name] {
			t.Errorf("%s not registered in hdPropIDs", a.Name)
		}
		committed := decodeEmbedded(t, "assets/sprites/props/"+a.Name+".png")
		if committed.Bounds() != a.Img.Bounds() {
			t.Fatalf("%s bounds = %v, want %v", a.Name, committed.Bounds(), a.Img.Bounds())
		}
		if !bytes.Equal(committed.Pix, a.Img.Pix) {
			t.Errorf("%s committed PNG differs from tavernbargen output; run go run ./cmd/tavernbargen", a.Name)
		}
	}
}

// TestTavernBarNoBakedPersonOrBeer verifies the retired tavern_bar prop and
// the new counter pieces contain only wood/iron/brass palette pixels: no
// baked bartender skin/hair and no baked beer/foam. Beer imagery is limited to
// the dedicated beer_keg / beer_mug / beer_mugs overlay props.
func TestTavernBarNoBakedPersonOrBeer(t *testing.T) {
	structural := map[color.RGBA]bool{
		tavernbargen.ColInk: true, tavernbargen.ColInkDeep: true,
		tavernbargen.ColWoodDeep: true, tavernbargen.ColWoodDark: true, tavernbargen.ColWoodShade: true,
		tavernbargen.ColWoodMid: true, tavernbargen.ColWoodMidHi: true,
		tavernbargen.ColWoodLight: true, tavernbargen.ColWoodLt2: true,
		tavernbargen.ColWoodHi: true, tavernbargen.ColWoodGlow: true,
		tavernbargen.ColBrassDark: true, tavernbargen.ColBrass: true,
		tavernbargen.ColGold: true, tavernbargen.ColGoldHi: true,
		tavernbargen.ColIronDark: true, tavernbargen.ColIron: true, tavernbargen.ColIronHi: true,
	}
	beerOnly := map[color.RGBA]bool{
		tavernbargen.ColBeerDark: true, tavernbargen.ColBeer: true, tavernbargen.ColBeerHi: true,
		tavernbargen.ColFoam: true, tavernbargen.ColFoamShade: true,
		tavernbargen.ColGlass: true, tavernbargen.ColGlassShd: true,
	}
	structuralIDs := []string{
		"tavern_bar", "tavern_counter_h", "tavern_counter_corner_left", "tavern_counter_corner_right",
		"tavern_counter_arm_left", "tavern_counter_arm_right",
	}
	for _, id := range structuralIDs {
		img := decodeEmbedded(t, "assets/sprites/props/"+id+".png")
		opaque := 0
		for y := 0; y < img.Bounds().Dy(); y++ {
			for x := 0; x < img.Bounds().Dx(); x++ {
				c := img.RGBAAt(x, y)
				if c.A == 0 {
					continue
				}
				if c.A != 255 {
					t.Fatalf("%s semi-transparent pixel at (%d,%d): %v", id, x, y, c)
				}
				opaque++
				rgb := color.RGBA{c.R, c.G, c.B, 0xFF}
				if !structural[rgb] {
					t.Fatalf("%s has non-structural pixel %v at (%d,%d) (baked person/beer regression)", id, rgb, x, y)
				}
			}
		}
		if opaque < 200 {
			t.Fatalf("%s nearly empty (%d opaque px)", id, opaque)
		}
		if c := img.RGBAAt(0, 0); c.A != 0 {
			t.Fatalf("%s top-left corner not transparent: %v", id, c)
		}
	}
	// Beer overlay props may use beer/foam/glass colours but no skin tones and
	// must keep the transparent bottom padding that anchors them to the
	// countertop surface when sharing the front counter baseline.
	for _, id := range []string{"beer_keg", "beer_mug", "beer_mugs"} {
		img := decodeEmbedded(t, "assets/sprites/props/"+id+".png")
		opaque := 0
		for y := 0; y < img.Bounds().Dy(); y++ {
			for x := 0; x < img.Bounds().Dx(); x++ {
				c := img.RGBAAt(x, y)
				if c.A == 0 {
					continue
				}
				if c.A != 255 {
					t.Fatalf("%s semi-transparent pixel at (%d,%d)", id, x, y)
				}
				opaque++
				rgb := color.RGBA{c.R, c.G, c.B, 0xFF}
				if !structural[rgb] && !beerOnly[rgb] {
					t.Fatalf("%s has off-palette pixel %v at (%d,%d)", id, rgb, x, y)
				}
				if y > img.Bounds().Dy()-tavernbargen.OverlayPadBelow {
					t.Fatalf("%s has opaque pixel in bottom padding at (%d,%d)", id, x, y)
				}
			}
		}
		if opaque < 80 {
			t.Fatalf("%s nearly empty (%d opaque px)", id, opaque)
		}
		if c := img.RGBAAt(0, 0); c.A != 0 {
			t.Fatalf("%s top-left corner not transparent: %v", id, c)
		}
	}
}

// TestTavernBackBarClean checks the north-wall shelf cabinet is only drawn
// above actual counter columns and its bottle art no longer paints tankards.
func TestTavernBackBarClean(t *testing.T) {
	tm := interiorTestMap(game.TavernInteriorRows())
	for _, x := range []int{9, 10, 11, 12} {
		if !isTavernBackBarColumn(tm, 0, x) {
			t.Errorf("expected clean wall cabinet above counter column x=%d", x)
		}
	}
	for _, x := range []int{7, 8, 13, 14} {
		if isTavernBackBarColumn(tm, 0, x) {
			t.Errorf("wall cabinet should not be drawn above non-counter column x=%d", x)
		}
	}
}
