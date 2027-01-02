package gfx

import (
	"image"
	"testing"

	"github.com/silverogic/consolord/internal/data"
)

func TestEquipmentRecipesYAMLAndSixBodySlots(t *testing.T) {
	book, err := data.LoadGearRecipes()
	if err != nil {
		t.Fatalf("LoadGearRecipes: %v", err)
	}
	if len(book.Recipes) < 18 {
		t.Fatalf("expected at least 18 YAML recipes, got %d", len(book.Recipes))
	}

	// Verify all 6 procedural body-hugging slots are represented
	seenSlots := map[EquipmentSlot]bool{}
	for _, r := range book.Recipes {
		seenSlots[EquipmentSlot(r.Slot)] = true
	}
	for _, want := range []EquipmentSlot{SlotTop, SlotBottom, SlotFullBody, SlotGloves, SlotShoes, SlotCape} {
		if !seenSlots[want] {
			t.Errorf("missing YAML recipe coverage for slot %q", want)
		}
	}

	// Verify Mage default robe is configured as full_body slot in YAML
	mageRobe, ok := book.ByID["mage_robe"]
	if !ok {
		t.Fatal("missing mage_robe recipe in equipment_recipes.yaml")
	}
	if EquipmentSlot(mageRobe.Slot) != SlotFullBody {
		t.Fatalf("mage_robe slot = %q, want %q", mageRobe.Slot, SlotFullBody)
	}
}

func TestGearGeneratorProduces128x160ForAllClassesAndBodies(t *testing.T) {
	book, err := data.LoadGearRecipes()
	if err != nil {
		t.Fatalf("LoadGearRecipes: %v", err)
	}

	// Single-layer baking output check across representative slots & directions
	for _, id := range []string{"knight_plate", "knight_plate_bottom", "knight_gauntlets", "knight_boots", "crimson_cloak", "mage_robe"} {
		rec, ok := book.ByID[id]
		if !ok {
			t.Fatalf("missing recipe %q", id)
		}
		for _, dir := range []FacingDir{DirDown, DirRight, DirUp} {
			im := RenderGearLayerCPU(rec, MotionPose{Action: MotionIdle, Facing: dir, ScaleY: 1}, BaseCharacterSpec())
			if im.Bounds() != image.Rect(0, 0, 128, 160) {
				t.Fatalf("%s dir=%v bounds = %v, want 128x160", id, dir, im.Bounds())
			}
			opaque := 0
			for i := 3; i < len(im.Pix); i += 4 {
				if im.Pix[i] > 0 {
					opaque++
				}
			}
			if opaque == 0 {
				t.Errorf("%s dir=%v rendered empty image", id, dir)
			}
		}
	}

	// Hybrid RenderAvatarCPU check across 4 classes × 4 body types
	for _, cls := range []string{"knight", "archer", "merchant", "mage"} {
		for _, bt := range AllBodyTypes {
			spec := DefaultClassAvatar(cls, "warm", "calm", "", "brown")
			spec.BodyType = bt
			im, err := RenderAvatarCPU(spec, MotionPose{Action: MotionIdle, Facing: DirDown, ScaleY: 1}, 2)
			if err != nil {
				t.Fatalf("RenderAvatarCPU(%s, %s): %v", cls, bt, err)
			}
			if im.Bounds() != image.Rect(0, 0, 128, 160) {
				t.Fatalf("RenderAvatarCPU(%s, %s) bounds = %v, want 128x160", cls, bt, im.Bounds())
			}
		}
	}
}
