package gfx

import (
	"testing"

	"github.com/silverogic/consolord/internal/data"
)

// TestBaldCharacterVisibleForChapelValidation enforces the owner rule that
// validation always includes a bald character (no hair, no headgear) so the
// silhouette and face are verified without hair/hat coverage.
func TestBaldCharacterVisibleForChapelValidation(t *testing.T) {
	bald := data.AvatarSpec{
		BodyType: "balanced", FaceShape: "oval", Eyes: "normal", Brows: "normal",
		Expression: "calm", Beard: "none", HairStyle: "bald", Headgear: "none",
		Skin: "warm", Outfit: "miller_tunic",
	}
	for _, dir := range []FacingDir{DirDown, DirLeft, DirRight, DirUp} {
		img := RenderAvatarStillRGBA(bald, dir)
		if img == nil {
			t.Fatalf("bald avatar render returned nil for direction %v", dir)
		}
		if img.Bounds().Dx() != PaperDollW || img.Bounds().Dy() != PaperDollH {
			t.Fatalf("bald sprite size = %v, want %dx%d", img.Bounds(), PaperDollW, PaperDollH)
		}
	}
	img := RenderAvatarStillRGBA(bald, DirDown)
	opaque := 0
	skinHead := 0
	for y := 0; y < img.Bounds().Dy(); y++ {
		for x := 0; x < img.Bounds().Dx(); x++ {
			c := img.RGBAAt(x, y)
			if c.A < 128 {
				continue
			}
			opaque++
			// Warm skin ramp in the scalp/face band (y<80): bald head must show skin.
			if y < 80 && c.R > 140 && c.G > 70 && c.B > 40 && c.R > c.G && c.G > c.B {
				skinHead++
			}
		}
	}
	if opaque < 4000 {
		t.Fatalf("bald sprite almost empty: opaque pixels = %d", opaque)
	}
	if skinHead < 400 {
		t.Fatalf("bald head/face skin pixels = %d, want >= 400 (scalp/face covered?)", skinHead)
	}
	// Adding hair must change the upper-head silhouette, proving the bald cut
	// really renders without hair rather than reusing haired art.
	haired := bald
	haired.HairStyle = "short_cut"
	imgHair := RenderAvatarStillRGBA(haired, DirDown)
	if imgHair == nil {
		t.Fatal("haired comparison render returned nil")
	}
	diff := 0
	for y := 0; y < 60; y++ {
		for x := 0; x < img.Bounds().Dx(); x++ {
			if img.RGBAAt(x, y) != imgHair.RGBAAt(x, y) {
				diff++
			}
		}
	}
	if diff < 100 {
		t.Fatalf("bald vs short_cut head pixels differ by only %d; bald cut may still carry hair", diff)
	}
}
