package gfx

import (
	"image"
	"image/color"
	"math"
	"testing"

	"github.com/silverogic/consolord/internal/data"
)

func TestTavernKeeperPresetAndOverallsRecipes(t *testing.T) {
	specs := data.P0ExampleNpcSpecs()
	resolved, err := data.ResolveNpcSpec(specs[0])
	if err != nil {
		t.Fatalf("resolve tavern_keeper: %v", err)
	}
	av := resolved.Avatar
	if av.BodyType != "broad" || av.Beard != "full" || av.BeardColor != "brown" || av.Outfit != "tavern_overalls" {
		t.Fatalf("unexpected tavern_keeper avatar: %+v", av)
	}

	book, err := data.LoadGearRecipes()
	if err != nil {
		t.Fatalf("LoadGearRecipes: %v", err)
	}
	for _, id := range []string{"tavern_overalls", "tavern_overalls_bottom", "commoner_boots"} {
		r, ok := book.ByID[id]
		if !ok {
			t.Fatalf("missing gear recipe %q", id)
		}
		for _, body := range AllBodyTypes {
			for _, dir := range []FacingDir{DirDown, DirRight, DirUp} {
				im := RenderGearLayerCPU(r, MotionPose{Action: MotionIdle, Facing: dir, ScaleY: 1}, GetSpecForBodyType(body))
				if im.Bounds() != image.Rect(0, 0, 128, 160) {
					t.Fatalf("%s bounds = %v, want 128x160", id, im.Bounds())
				}
				if countOpaque(im) == 0 {
					t.Fatalf("%s/%s/%v rendered empty", id, body, dir)
				}
			}
		}
	}

	if got := LookupOutfitSlot("tavern_overalls"); got != SlotTop {
		t.Fatalf("LookupOutfitSlot(tavern_overalls) = %q, want top", got)
	}
	if w := LookupOutfitWearable("tavern_overalls"); !w.HideUnderwear || w.Mode != WearModeTunic {
		t.Fatalf("tavern_overalls wearable = %+v, want tunic hiding underwear", w)
	}

	recipes := resolveEquippedRecipes(av)
	for slot, wantID := range map[EquipmentSlot]string{
		SlotTop:    "tavern_overalls",
		SlotBottom: "tavern_overalls_bottom",
		SlotShoes:  "commoner_boots",
	} {
		got, ok := recipes[slot]
		if !ok || got.ID != wantID {
			t.Errorf("resolved recipe %s = %+v (ok=%v), want %s", slot, got.ID, ok, wantID)
		}
	}

	// Render the full avatar in all 4 directions for broad & balanced and verify beige overalls pixels show.
	beige := color.NRGBA{R: 0xC2, G: 0xA9, B: 0x80, A: 0xFF}
	for _, body := range []string{"broad", "balanced"} {
		a := av
		a.BodyType = body
		for _, dir := range []FacingDir{DirDown, DirRight, DirUp, DirLeft} {
			im, err := RenderAvatarCPU(a, MotionPose{Action: MotionIdle, Frame: "idle", Facing: dir, ScaleY: 1}, 2)
			if err != nil {
				t.Fatalf("RenderAvatarCPU(%s/%v): %v", body, dir, err)
			}
			if im.Bounds() != image.Rect(0, 0, 128, 160) {
				t.Fatalf("bounds = %v", im.Bounds())
			}
			if countOpaque(im) < 2000 {
				t.Errorf("tavern_keeper %s/%v too sparse: %d", body, dir, countOpaque(im))
			}
			if dir == DirDown || dir == DirRight {
				if !hasColorNear(im, beige, 28) {
					t.Errorf("tavern_keeper %s/%v missing beige overalls pixels", body, dir)
				}
			}
		}
	}
}

func TestNpcP0BaldVariantVisible(t *testing.T) {
	// Owner instruction: verification must include a bald character (no hair, no headgear)
	// so silhouette, face, outfit and robe are confirmed unobstructed.
	for _, spec := range data.P0ExampleNpcSpecs() {
		resolved, err := data.ResolveNpcSpec(spec)
		if err != nil {
			t.Fatalf("resolve %s: %v", spec.ID, err)
		}
		base := resolved.Avatar
		bald := base
		bald.HairStyle = "bald"
		bald.Headgear = "none"
		bald.Head = "bald"
		for _, body := range []string{base.BodyType, "balanced"} {
			for _, dir := range []FacingDir{DirDown, DirRight, DirUp, DirLeft} {
				pose := MotionPose{Action: MotionIdle, Frame: "idle", Facing: dir, ScaleY: 1}
				imBald, err := RenderAvatarCPU(func() data.AvatarSpec { a := bald; a.BodyType = body; return a }(), pose, 2)
				if err != nil {
					t.Fatalf("bald RenderAvatarCPU(%s/%s/%v): %v", spec.ID, body, dir, err)
				}
				if imBald.Bounds() != image.Rect(0, 0, 128, 160) {
					t.Fatalf("bald %s bounds = %v", spec.ID, imBald.Bounds())
				}
				if n := countOpaque(imBald); n < 1800 {
					t.Errorf("bald %s %s/%v too sparse: %d opaque px", spec.ID, body, dir, n)
				}
				imHair, err := RenderAvatarCPU(func() data.AvatarSpec { a := base; a.BodyType = body; return a }(), pose, 2)
				if err != nil {
					t.Fatalf("RenderAvatarCPU(%s/%s/%v): %v", spec.ID, body, dir, err)
				}
				if string(imBald.Pix) == string(imHair.Pix) {
					t.Errorf("bald variant of %s/%s/%v identical to hair/headgear variant", spec.ID, body, dir)
				}
			}
		}
	}
}

func countOpaque(im *image.NRGBA) int {
	n := 0
	for i := 3; i < len(im.Pix); i += 4 {
		if im.Pix[i] > 0 {
			n++
		}
	}
	return n
}

func hasColorNear(im *image.NRGBA, target color.NRGBA, tol int) bool {
	b := im.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := im.NRGBAAt(x, y)
			if c.A < 200 {
				continue
			}
			d := math.Abs(float64(c.R)-float64(target.R)) +
				math.Abs(float64(c.G)-float64(target.G)) +
				math.Abs(float64(c.B)-float64(target.B))
			if d <= float64(tol*3) {
				return true
			}
		}
	}
	return false
}
