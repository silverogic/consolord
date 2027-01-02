package gfx

import (
	"image"
	"image/color"
	"os"
	"strings"
	"testing"

	"github.com/silverogic/consolord/internal/ui"
)

func TestGfxUsesMasterPaletteSingleSourceOfTruth(t *testing.T) {
	if outline != ui.OutlineNRGBA(ui.OutlineCharacter) {
		t.Fatalf("character outline = %+v, want ui.OutlineNRGBA(ui.OutlineCharacter) %+v",
			outline, ui.OutlineNRGBA(ui.OutlineCharacter))
	}

	for _, hair := range []string{"brown", "black", "silver", "blonde", "auburn"} {
		gotC, gotOK := hairColorScale(hair)
		wantC, wantOK := ui.HairColorScale(hair)
		if gotC != wantC || gotOK != wantOK {
			t.Errorf("hairColorScale(%q) = (%+v, %v), want (%+v, %v)", hair, gotC, gotOK, wantC, wantOK)
		}
	}

	for _, skin := range []string{"warm", "light", "tan", "bronze"} {
		gotC, gotOK := skinColorScale(skin)
		wantC, wantOK := ui.SkinColorScale(skin)
		if gotC != wantC || gotOK != wantOK {
			t.Errorf("skinColorScale(%q) = (%+v, %v), want (%+v, %v)", skin, gotC, gotOK, wantC, wantOK)
		}
	}
}

func TestNoDuplicateInlineOutlineLiteralsInUnifiedGfxFiles(t *testing.T) {
	files := []string{
		"paperdoll.go",
		"tileset.go",
		"landscape.go",
		"body_pose.go",
	}
	forbidden := []string{
		"0x311f27",
		"0x311F27",
		"color.RGBA{0x23, 0x1B, 0x17",
		"color.RGBA{0x00, 0x00, 0x00, 0xFF}",
		"color.RGBA{0, 0, 0, 255}",
	}
	for _, name := range files {
		raw, err := os.ReadFile(name)
		if err != nil {
			t.Fatalf("ReadFile(%s): %v", name, err)
		}
		src := string(raw)
		for _, bad := range forbidden {
			if strings.Contains(src, bad) {
				t.Errorf("%s still contains forbidden inline outline/black literal %q; reference internal/ui palette instead", name, bad)
			}
		}
	}
}

// The 03 body has its own silhouette and skin, distinct from the portrait ramp.
// Compare colors independently of pose geometry and pixel counts.
func TestBaseCharacterPalette03(t *testing.T) {
	if edge != (color.NRGBA{0, 0, 0, 255}) || outline != (color.NRGBA{0x31, 0x1f, 0x27, 255}) {
		t.Fatalf("03 silhouette = %v, shared character ink = %v", edge, outline)
	}
	for _, body := range []string{"balanced", "compact", "broad", "tall"} {
		im := BaseMotionImageForBody(MotionPose{Action: MotionIdle, Facing: DirDown, ScaleY: 1}, body)
		if im.Bounds() != image.Rect(0, 0, 128, 160) {
			t.Fatalf("%s bounds = %v, want 128x160", body, im.Bounds())
		}
		seen := make(map[color.NRGBA]bool)
		for y := 0; y < 160; y++ {
			for x := 0; x < 128; x++ {
				seen[im.NRGBAAt(x, y)] = true
			}
		}
		for _, want := range []color.NRGBA{
			{0, 0, 0, 255},
			{0xb4, 0x5d, 0x3a, 255},
			{0xf1, 0x9b, 0x62, 255},
			{0xff, 0xbe, 0x86, 255},
		} {
			if !seen[want] {
				t.Errorf("%s missing opaque color %v", body, want)
			}
		}
	}
}
