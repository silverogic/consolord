package gfx

import (
	"bytes"
	"image"
	_ "image/png"
	"testing"

	"github.com/silverogic/consolord/internal/game"
)

func TestBenchPropAssetDecodesAndMatchesPalette(t *testing.T) {
	raw, err := assetsFS.ReadFile("assets/sprites/props/bench.png")
	if err != nil || len(raw) == 0 {
		t.Fatalf("bench.png missing from embedded assets: %v", err)
	}
	im, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("decode bench.png: %v", err)
	}
	b := im.Bounds()
	if b.Dx() != 80 || b.Dy() != 40 {
		t.Fatalf("bench.png bounds = %v, want 80x40", b)
	}
	for _, pt := range []image.Point{{b.Min.X, b.Min.Y}, {b.Max.X - 1, b.Min.Y}, {b.Min.X, b.Max.Y - 1}, {b.Max.X - 1, b.Max.Y - 1}} {
		if _, _, _, a := im.At(pt.X, pt.Y).RGBA(); a != 0 {
			t.Fatalf("expected transparent corner at %v, got alpha=%d", pt, a>>8)
		}
	}
	opaque, warmWood, ink, iron := 0, 0, 0, 0
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, bl, a := im.At(x, y).RGBA()
			r8, g8, b8, a8 := r>>8, g>>8, bl>>8, a>>8
			if a8 == 0 {
				continue
			}
			if a8 < 250 {
				t.Fatalf("bench.png has semi-transparent pixel at (%d,%d) alpha=%d", x, y, a8)
			}
			if r8 < 26 && g8 < 26 && b8 < 26 {
				t.Fatalf("bench.png has harsh pure-black pixel at (%d,%d)", x, y)
			}
			opaque++
			switch {
			case r8 > g8 && g8 > b8 && r8-b8 >= 40:
				warmWood++
			case r8 < 60 && g8 < 50 && b8 < 45:
				ink++
			case b8 >= r8 && b8-r8 <= 40 && r8 < 220:
				iron++
			}
		}
	}
	if opaque < 1800 || opaque > 2800 { // silhouette fills most of the 80x40 sheet, with open space under the seat
		t.Fatalf("bench.png opaque pixels = %d, unexpected silhouette", opaque)
	}
	if warmWood < opaque*55/100 {
		t.Fatalf("bench.png warm oak pixels = %d / %d, want the bulk of the sprite", warmWood, opaque)
	}
	if ink < opaque*8/100 {
		t.Fatalf("bench.png warm-ink outline/shadow pixels = %d / %d, too few", ink, opaque)
	}
	if iron < 40 {
		t.Fatalf("bench.png iron armrest pixels = %d, want visible wrought-iron armrests", iron)
	}
}

func TestBenchPropRegisteredAndSized(t *testing.T) {
	if got := hdPropHeight("bench"); got != 40 {
		t.Fatalf("hdPropHeight(bench) = %v, want 40 (80x40 PNG drawn 1:1 = 2.5 tiles wide, 1.25 tiles tall)", got)
	}
	if noGroundShadow("bench") {
		t.Fatal("bench should receive the standard projected ground shadow")
	}
	town := &game.Engine{Zone: game.ZoneTown, CityID: "alderbury"}
	if got := regionalProp("bench", town, 18, 14); got != "bench" {
		t.Fatalf("regionalProp(bench) in alderbury town = %q, want bench", got)
	}
}
