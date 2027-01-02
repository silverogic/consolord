package ui

import (
	"image/color"
	"testing"
)

func TestLegacyDiagonalWallTileDrawsBand(t *testing.T) {
	for _, slash := range []bool{true, false} {
		fb := NewFramebuffer(8, 8)
		bg := color.RGBA{0x2E, 0x46, 0x22, 0xFF}
		fb.FillRect(0, 0, 8, 8, bg)
		DrawDiagonalWallTile(fb, 0, 0, slash)
		changed := 0
		for y := 0; y < 8; y++ {
			for x := 0; x < 8; x++ {
				if fb.Img.RGBAAt(x, y) != bg {
					changed++
				}
			}
		}
		if changed < 15 {
			t.Fatalf("legacy diagonal slash=%v drew only %d pixels", slash, changed)
		}
	}
	// Corner wedges must remain ground-colored (only the band is overlaid).
	fb := NewFramebuffer(8, 8)
	bg := color.RGBA{0x2E, 0x46, 0x22, 0xFF}
	fb.FillRect(0, 0, 8, 8, bg)
	DrawDiagonalWallTile(fb, 0, 0, true)
	if fb.Img.RGBAAt(0, 0) != bg || fb.Img.RGBAAt(7, 7) != bg {
		t.Fatalf("legacy slash corner wedges should remain ground")
	}
}
