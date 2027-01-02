package gfx

import (
	"testing"
)

func TestStylingHideHidesHeadgear(t *testing.T) {
	for _, classID := range []string{"knight", "archer", "merchant", "mage"} {
		full := (&App{}).createdAvatar(classID)
		if full.Headgear == "" || full.Headgear == "none" {
			t.Fatalf("%s default avatar has no headgear: %+v", classID, full)
		}

		// Closed select preview still keeps the class helmet/hat.
		selectSpec := (styling{}).undress(full)
		if selectSpec.Headgear != full.Headgear {
			t.Fatalf("%s select preview cleared headgear: %q", classID, selectSpec.Headgear)
		}

		hidden := (styling{open: true, hide: true}).undress(full)
		if hidden.Headgear != "none" || hidden.Head != "" {
			t.Fatalf("%s hide mode kept headgear: head=%q headgear=%q", classID, hidden.Head, hidden.Headgear)
		}

		pose := creationRunPose(2)
		shownImg, err := RenderAvatarCPU(full, pose, 2)
		if err != nil {
			t.Fatal(err)
		}
		hiddenImg, err := RenderAvatarCPU(hidden, pose, 2)
		if err != nil {
			t.Fatal(err)
		}
		changed := 0
		for y := 0; y < 80; y++ {
			for x := 0; x < PaperDollW; x++ {
				if shownImg.NRGBAAt(x, y) != hiddenImg.NRGBAAt(x, y) {
					changed++
				}
			}
		}
		if changed < 100 {
			t.Fatalf("%s hide mode only changed %d head pixels; headgear still visible", classID, changed)
		}
	}
}
