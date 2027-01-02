package gfx

import (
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
