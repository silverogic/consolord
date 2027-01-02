package gfx

import (
	"bytes"
	"image"
	_ "image/png"
	"testing"

	"github.com/silverogic/consolord/internal/game"
)

func TestAnvilPropAssetEmbeddedAndRegistered(t *testing.T) {
	raw, err := assetsFS.ReadFile("assets/sprites/props/anvil.png")
	if err != nil || len(raw) == 0 {
		t.Fatalf("anvil.png missing from embedded assets: %v", err)
	}
	im, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("decode anvil.png: %v", err)
	}
	b := im.Bounds()
	if b.Dx() != 84 || b.Dy() != 76 {
		t.Fatalf("anvil.png bounds = %v, want 84x76", b)
	}
	for _, pt := range []image.Point{{b.Min.X, b.Min.Y}, {b.Max.X - 1, b.Min.Y}, {b.Min.X, b.Max.Y - 1}, {b.Max.X - 1, b.Max.Y - 1}} {
		if _, _, _, a := im.At(pt.X, pt.Y).RGBA(); a != 0 {
			t.Fatalf("expected transparent corner at %v, got alpha=%d", pt, a>>8)
		}
	}
	opaque, warmWood, iron, ink := 0, 0, 0, 0
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, bl, a := im.At(x, y).RGBA()
			r8, g8, b8, a8 := int(r>>8), int(g>>8), int(bl>>8), int(a>>8)
			if a8 == 0 {
				continue
			}
			if a8 != 255 {
				t.Fatalf("anvil.png has semi-transparent pixel at (%d,%d) alpha=%d", x, y, a8)
			}
			if r8 < 26 && g8 < 26 && b8 < 26 {
				t.Fatalf("anvil.png has harsh pure-black pixel at (%d,%d)", x, y)
			}
			opaque++
			switch {
			case r8 > g8 && g8 > b8 && r8-b8 >= 30:
				warmWood++
			case maxInt3(r8, g8, b8)-minInt3(r8, g8, b8) <= 26 && r8 >= 30 && r8 <= 230:
				iron++
			}
			if r8 < 70 && g8 < 55 && b8 < 50 {
				ink++
			}
		}
	}
	if opaque < 2200 || opaque > 3600 {
		t.Fatalf("anvil.png opaque pixels = %d, unexpected silhouette", opaque)
	}
	if warmWood < opaque*30/100 {
		t.Fatalf("anvil.png warm wood (stump) pixels = %d / %d, want heavy wooden stump", warmWood, opaque)
	}
	if iron < opaque*25/100 {
		t.Fatalf("anvil.png neutral iron pixels = %d / %d, want dark iron anvil body", iron, opaque)
	}
	if ink < opaque*10/100 {
		t.Fatalf("anvil.png warm-ink outline/shadow pixels = %d / %d, too few", ink, opaque)
	}

	registered := false
	for _, id := range hdPropIDs {
		if id == "anvil" {
			registered = true
			break
		}
	}
	if !registered {
		t.Fatal("anvil is not registered in hdPropIDs (assets.go)")
	}
	if got := hdPropHeight("anvil"); got != 36 {
		t.Fatalf("hdPropHeight(anvil) = %v, want 36", got)
	}
	if noGroundShadow("anvil") {
		t.Fatal("anvil should receive the standard projected ground shadow")
	}
	for _, city := range []string{"alderbury", "eisenberg", "winchester"} {
		town := &game.Engine{Zone: game.ZoneTown, CityID: city}
		if got := regionalProp("anvil", town, 38, 18); got != "anvil" {
			t.Fatalf("regionalProp(anvil) in %s town = %q, want anvil", city, got)
		}
	}
}

func maxInt3(a, b, c int) int {
	if b > a {
		a = b
	}
	if c > a {
		a = c
	}
	return a
}

func minInt3(a, b, c int) int {
	if b < a {
		a = b
	}
	if c < a {
		a = c
	}
	return a
}
