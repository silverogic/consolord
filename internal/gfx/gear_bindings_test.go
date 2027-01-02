package gfx

import (
	"strings"
	"testing"

	"github.com/silverogic/consolord/internal/data"
)

func TestGearBindingsComplete(t *testing.T) {
	book, err := data.LoadGearRecipes()
	if err != nil {
		t.Fatalf("LoadGearRecipes: %v", err)
	}
	bindings, err := data.LoadGearBindings()
	if err != nil {
		t.Fatalf("LoadGearBindings: %v", err)
	}

	// Every top/full_body recipe must have a binding whose slot matches the recipe.
	outfits := 0
	for _, r := range book.Recipes {
		if r.Slot != string(SlotTop) && r.Slot != string(SlotFullBody) {
			continue
		}
		outfits++
		b, ok := bindings.LookupOutfitBinding(r.ID)
		if !ok {
			t.Errorf("recipe %q (%s) has no outfit binding", r.ID, r.Slot)
			continue
		}
		if b.Slot != r.Slot {
			t.Errorf("binding %q slot = %q, want recipe slot %q", r.ID, b.Slot, r.Slot)
		}
		if b.Wearable != "tunic" && b.Wearable != "robe" {
			t.Errorf("binding %q wearable = %q, want tunic or robe", r.ID, b.Wearable)
		}
		if LookupOutfitSlot(r.ID) != EquipmentSlot(r.Slot) {
			t.Errorf("LookupOutfitSlot(%q) = %q, want %q", r.ID, LookupOutfitSlot(r.ID), r.Slot)
		}
		w := LookupOutfitWearable(r.ID)
		if !w.HideUnderwear {
			t.Errorf("LookupOutfitWearable(%q) must hide underwear", r.ID)
		}
		wantRobe := b.Wearable == "robe"
		if wantRobe && w.Mode != WearModeRobe {
			t.Errorf("LookupOutfitWearable(%q) mode = %v, want robe", r.ID, w.Mode)
		}
		if !wantRobe && w.Mode != WearModeTunic {
			t.Errorf("LookupOutfitWearable(%q) mode = %v, want tunic", r.ID, w.Mode)
		}
	}
	if outfits == 0 {
		t.Fatal("no outfit recipes found")
	}

	// Every referenced companion recipe must exist and be in the right slot.
	checkRef := func(owner, field, id string, wantSlot EquipmentSlot) {
		if id == "" {
			return
		}
		r, ok := book.ByID[id]
		if !ok {
			t.Errorf("binding %q %s references missing recipe %q", owner, field, id)
			return
		}
		if EquipmentSlot(r.Slot) != wantSlot {
			t.Errorf("binding %q %s=%q slot = %q, want %q", owner, field, id, r.Slot, wantSlot)
		}
	}
	for _, b := range bindings.Outfits {
		if _, ok := book.ByID[b.ID]; !ok {
			t.Errorf("binding references missing outfit recipe %q", b.ID)
		}
		if b.Slot == string(SlotTop) && b.Bottom == "" {
			t.Errorf("top binding %q missing bottom recipe", b.ID)
		}
		if b.Slot == string(SlotFullBody) && b.Bottom != "" {
			t.Errorf("full_body binding %q should not have bottom", b.ID)
		}
		checkRef(b.ID, "bottom", b.Bottom, SlotBottom)
		checkRef(b.ID, "gloves", b.Gloves, SlotGloves)
		checkRef(b.ID, "shoes", b.Shoes, SlotShoes)
	}

	// Explicit P0 defaults requested for these three outfits.
	for _, id := range []string{"captain_coat", "smith_apron", "miller_tunic"} {
		b, ok := bindings.LookupOutfitBinding(id)
		if !ok {
			t.Errorf("missing binding for %q", id)
			continue
		}
		if b.Gloves == "" || b.Shoes == "" {
			t.Errorf("%s binding must define gloves and shoes: %+v", id, b)
		}
	}
	for _, id := range []string{"miller_tunic_bottom", "smith_apron_bottom"} {
		r, ok := book.ByID[id]
		if !ok || r.Slot != string(SlotBottom) {
			t.Errorf("missing/bad bottom recipe %q: %+v (ok=%v)", id, r, ok)
		}
	}

	// Back aliases must target existing cape recipes.
	for from, to := range bindings.BackAliases {
		r, ok := book.ByID[to]
		if !ok {
			t.Errorf("back alias %q -> %q missing recipe", from, to)
			continue
		}
		if EquipmentSlot(r.Slot) != SlotCape {
			t.Errorf("back alias %q -> %q slot = %q, want cape", from, to, r.Slot)
		}
	}

	// Every item avatar_part must resolve to a real recipe or explicit alias target.
	cat, err := data.LoadCatalog()
	if err != nil {
		t.Fatalf("LoadCatalog: %v", err)
	}
	for _, it := range cat.Items {
		if it.AvatarPart == "" {
			continue
		}
		switch it.Type {
		case data.ItemArmor:
			if _, ok := book.ByID[it.AvatarPart]; !ok {
				t.Errorf("armor item %q avatar_part %q missing recipe", it.ID, it.AvatarPart)
			}
		case data.ItemBack, data.ItemBag:
			target := bindings.NormalizeBackID(it.AvatarPart)
			r, ok := book.ByID[target]
			if !ok || EquipmentSlot(r.Slot) != SlotCape {
				t.Errorf("back item %q avatar_part %q -> %q not a cape recipe", it.ID, it.AvatarPart, target)
			}
		case data.ItemBoots:
			r, ok := book.ByID[it.AvatarPart]
			if !ok || EquipmentSlot(r.Slot) != SlotShoes {
				t.Errorf("boots item %q avatar_part %q not a shoes recipe", it.ID, it.AvatarPart)
			}
		case data.ItemHead:
			// Head visuals are validated by the wearable/asset tests.
		case data.ItemWeapon:
			norm := bindings.NormalizeWeaponID(it.AvatarPart)
			if norm == "" {
				t.Errorf("weapon item %q has empty normalized avatar_part", it.ID)
			}
		}
	}
}

func TestEquippedCapeNotDropped(t *testing.T) {
	book, err := data.LoadGearRecipes()
	if err != nil {
		t.Fatalf("LoadGearRecipes: %v", err)
	}
	bindings, err := data.LoadGearBindings()
	if err != nil {
		t.Fatalf("LoadGearBindings: %v", err)
	}

	// Legacy avatar_part back IDs must normalize to an actual cape recipe in hybrid mode.
	for _, tc := range []struct {
		backID  string
		wantID  string
		wantVis bool
	}{
		{"knight_cape", "crimson_cloak", true},
		{"traveler_pack", "pack_traveler", true},
		{"merchant_pack", "pack_merchant", true},
		{"crimson_cloak", "crimson_cloak", true},
	} {
		if got := bindings.NormalizeBackID(tc.backID); got != tc.wantID {
			t.Errorf("NormalizeBackID(%q) = %q, want %q", tc.backID, got, tc.wantID)
		}
		spec := data.AvatarSpec{
			BodyType: "balanced", Skin: "warm", HairStyle: "short", HairColor: "brown",
			Outfit: "knight_plate", Back: tc.backID, Face: "calm", Head: "short", Weapon: "knight_sword",
		}
		recipes := resolveEquippedRecipes(spec)
		cape, ok := recipes[SlotCape]
		if !ok || cape.ID != tc.wantID {
			t.Fatalf("spec.Back=%q resolved cape = %q (ok=%v), want %q", tc.backID, cape.ID, ok, tc.wantID)
		}
		if _, ok := book.ByID[cape.ID]; !ok {
			t.Fatalf("resolved cape %q missing from book", cape.ID)
		}

		for _, dir := range []FacingDir{DirDown, DirRight, DirUp, DirLeft} {
			pose := MotionPose{Action: MotionIdle, Frame: "idle", Facing: dir, ScaleY: 1}
			withBack, err := RenderAvatarCPU(spec, pose, 2)
			if err != nil {
				t.Fatalf("render with back %s/%v: %v", tc.backID, dir, err)
			}
			noBackSpec := spec
			noBackSpec.Back = ""
			withoutBack, err := RenderAvatarCPU(noBackSpec, pose, 2)
			if err != nil {
				t.Fatalf("render without back %s/%v: %v", tc.backID, dir, err)
			}
			// Packs intentionally sit behind the torso in front view; capes/back items must
			// still produce a visible layer in every direction (front/side/back).
			if tc.wantVis && !(strings.HasPrefix(cape.ID, "pack") && dir == DirDown) && string(withBack.Pix) == string(withoutBack.Pix) {
				t.Errorf("outfit+%s cape dropped in dir %v (identical to no-back render)", tc.backID, dir)
			}
		}
	}

	// Pack aliases render a visible backpack in all directions as well.
	spec := data.AvatarSpec{
		BodyType: "balanced", Skin: "warm", HairStyle: "short", HairColor: "brown",
		Outfit: "archer_tunic", Back: "traveler_pack", Face: "calm", Head: "short",
	}
	for _, dir := range []FacingDir{DirRight, DirUp} {
		pose := MotionPose{Action: MotionIdle, Frame: "idle", Facing: dir, ScaleY: 1}
		im, err := RenderAvatarCPU(spec, pose, 2)
		if err != nil {
			t.Fatal(err)
		}
		plain := spec
		plain.Back = ""
		im2, err := RenderAvatarCPU(plain, pose, 2)
		if err != nil {
			t.Fatal(err)
		}
		if string(im.Pix) == string(im2.Pix) {
			t.Errorf("traveler_pack dropped in hybrid render dir %v", dir)
		}
	}

	// The explicit legacy fallback path is still guarded by hasCapeRecipe logic; ensure
	// every legacy back PNG id has either an alias target or a recipe.
	for _, legacy := range []string{"knight_cape", "traveler_pack", "merchant_pack"} {
		if strings.TrimSpace(bindings.NormalizeBackID(legacy)) == "" {
			t.Errorf("legacy back id %q normalized empty", legacy)
		}
	}
}

func TestResolvedOutfitBindingsForNpcDefaults(t *testing.T) {
	for _, tc := range []struct {
		outfit string
		slot   EquipmentSlot
		want   map[EquipmentSlot]string
	}{
		{"miller_tunic", SlotTop, map[EquipmentSlot]string{SlotTop: "miller_tunic", SlotBottom: "miller_tunic_bottom", SlotGloves: "archer_gloves", SlotShoes: "commoner_boots"}},
		{"smith_apron", SlotTop, map[EquipmentSlot]string{SlotTop: "smith_apron", SlotBottom: "smith_apron_bottom", SlotGloves: "archer_gloves", SlotShoes: "commoner_boots"}},
		{"captain_coat", SlotFullBody, map[EquipmentSlot]string{SlotFullBody: "captain_coat", SlotGloves: "merchant_gloves", SlotShoes: "merchant_boots"}},
	} {
		spec := data.AvatarSpec{Outfit: tc.outfit}
		recipes := resolveEquippedRecipes(spec)
		for slot, want := range tc.want {
			got, ok := recipes[slot]
			if !ok || got.ID != want {
				t.Errorf("%s resolved %s = %q (ok=%v), want %q", tc.outfit, slot, got.ID, ok, want)
			}
		}
		if tc.outfit == "captain_coat" {
			if _, ok := recipes[SlotBottom]; ok {
				t.Errorf("full_body %s should not resolve a bottom recipe", tc.outfit)
			}
		}
	}
}
