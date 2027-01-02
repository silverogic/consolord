package tavernbargen

import (
	"bytes"
	"image"
	"image/color"
	"testing"
)

func TestTavernBarAssetsDeterministic(t *testing.T) {
	a, err := Assets()
	if err != nil {
		t.Fatal(err)
	}
	b, err := Assets()
	if err != nil {
		t.Fatal(err)
	}
	if len(a) != len(AssetNames()) {
		t.Fatalf("assets = %d, want %d", len(a), len(AssetNames()))
	}
	for i := range a {
		if a[i].Name != AssetNames()[i] || b[i].Name != a[i].Name {
			t.Fatalf("asset order mismatch at %d", i)
		}
		if !bytes.Equal(a[i].Img.Pix, b[i].Img.Pix) {
			t.Fatalf("%s pixels not deterministic", a[i].Name)
		}
		pa, _ := EncodePNG(a[i].Img)
		pb, _ := EncodePNG(b[i].Img)
		if !bytes.Equal(pa, pb) {
			t.Fatalf("%s PNG encoding not deterministic", a[i].Name)
		}
	}
}

func TestTavernBarAssetSanity(t *testing.T) {
	allowed := map[color.RGBA]bool{}
	for _, c := range []color.RGBA{
		ColInk, ColInkDeep, ColWoodDeep, ColWoodDark, ColWoodShade, ColWoodMid, ColWoodMidHi,
		ColWoodLight, ColWoodLt2, ColWoodHi, ColWoodGlow, ColBrassDark, ColBrass, ColGold, ColGoldHi,
		ColIronDark, ColIron, ColIronHi, ColBeerDark, ColBeer, ColBeerHi, ColFoam, ColFoamShade,
		ColGlass, ColGlassShd,
	} {
		allowed[c] = true
	}
	wantDims := map[string][2]int{
		"tavern_bar":                  {LegacyBarW, LegacyBarH},
		"tavern_counter_h":            {CounterW, CounterH},
		"tavern_counter_corner_left":  {CounterW, CounterH},
		"tavern_counter_corner_right": {CounterW, CounterH},
		"tavern_counter_arm_left":     {CounterW, CounterH},
		"tavern_counter_arm_right":    {CounterW, CounterH},
		"beer_keg":                    {KegW, KegH},
		"beer_mug":                    {MugW, MugH},
		"beer_mugs":                   {MugPairW, MugPairH},
	}
	assets, err := Assets()
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range assets {
		dim, ok := wantDims[a.Name]
		if !ok {
			t.Fatalf("unexpected asset %s", a.Name)
		}
		if a.Img.Rect != image.Rect(0, 0, dim[0], dim[1]) {
			t.Errorf("%s bounds = %v, want %dx%d", a.Name, a.Img.Rect, dim[0], dim[1])
		}
		if c := a.Img.NRGBAAt(0, 0); c.A != 0 {
			t.Errorf("%s top-left not transparent: %+v", a.Name, c)
		}
		opaque := 0
		for y := 0; y < dim[1]; y++ {
			for x := 0; x < dim[0]; x++ {
				c := a.Img.NRGBAAt(x, y)
				if c.A == 0 {
					continue
				}
				if c.A != 255 {
					t.Fatalf("%s semi-transparent pixel (%d,%d)", a.Name, x, y)
				}
				opaque++
				rgb := color.RGBA{c.R, c.G, c.B, 0xFF}
				if !allowed[rgb] {
					t.Fatalf("%s off-palette pixel %v at (%d,%d)", a.Name, rgb, x, y)
				}
			}
		}
		if opaque < 100 {
			t.Errorf("%s nearly empty (%d opaque px)", a.Name, opaque)
		}
	}
	// Overlay canvases must carry transparent padding below the countertop
	// baseline, and no beer/foam colours may appear in structural pieces.
	beerCols := map[color.RGBA]bool{
		ColBeerDark: true, ColBeer: true, ColBeerHi: true, ColFoam: true, ColFoamShade: true,
		ColGlass: true, ColGlassShd: true,
	}
	for _, a := range assets {
		if a.Name == "beer_keg" || a.Name == "beer_mug" || a.Name == "beer_mugs" {
			h := a.Img.Bounds().Dy()
			for y := h - OverlayPadBelow + 1; y < h; y++ {
				for x := 0; x < a.Img.Bounds().Dx(); x++ {
					if a.Img.NRGBAAt(x, y).A != 0 {
						t.Fatalf("%s has opaque pixel in bottom padding (%d,%d)", a.Name, x, y)
					}
				}
			}
			continue
		}
		for y := 0; y < a.Img.Bounds().Dy(); y++ {
			for x := 0; x < a.Img.Bounds().Dx(); x++ {
				c := a.Img.NRGBAAt(x, y)
				if c.A == 0 {
					continue
				}
				if beerCols[color.RGBA{c.R, c.G, c.B, 0xFF}] {
					t.Fatalf("%s contains beer/foam palette at (%d,%d)", a.Name, x, y)
				}
			}
		}
	}
}
