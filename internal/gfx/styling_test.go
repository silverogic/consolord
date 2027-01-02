package gfx

import (
	"image"
	"testing"

	"github.com/silverogic/consolord/internal/data"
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

func TestCreationClassCardsRenderDistinctHeadgear(t *testing.T) {
	app := &App{}
	pose := creationPose()
	classes := []string{"knight", "archer", "merchant", "mage"}
	imgs := make(map[string]*image.NRGBA, len(classes))
	for _, classID := range classes {
		spec := app.creationCardSpec(classID)
		if spec.Headgear == "" || spec.Headgear == "none" {
			t.Fatalf("%s creation card spec lost headgear: %+v", classID, spec)
		}
		im, err := RenderAvatarCPU(spec, pose, 1)
		if err != nil {
			t.Fatalf("RenderAvatarCPU(%s creation card): %v", classID, err)
		}
		imgs[classID] = im
	}

	// Regression: the class cards used to render a.baseModel for every option,
	// so all four choices showed the same bald default body.
	bare, err := RenderAvatarCPU(data.AvatarSpec{BodyType: "balanced"}, pose, 1)
	if err != nil {
		t.Fatal(err)
	}
	for _, classID := range classes {
		if d, _ := diffPixels(imgs[classID], bare, false); d < 200 {
			t.Fatalf("%s creation card renders as bald base body (%d px differ)", classID, d)
		}
	}
	for i := 0; i < len(classes); i++ {
		for j := i + 1; j < len(classes); j++ {
			if d, _ := diffPixels(imgs[classes[i]], imgs[classes[j]], false); d < 200 {
				t.Fatalf("%s and %s creation cards are visually identical (%d px differ)", classes[i], classes[j], d)
			}
		}
	}
}
