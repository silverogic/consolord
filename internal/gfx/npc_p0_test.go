package gfx

import (
	"bytes"
	"image"
	"image/color"
	_ "image/png"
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
		baldClean := bald
		baldClean.Beard = "none"
		baldClean.BeardColor = ""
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
				imClean, err := RenderAvatarCPU(func() data.AvatarSpec { a := baldClean; a.BodyType = body; return a }(), pose, 2)
				if err != nil {
					t.Fatalf("bald clean RenderAvatarCPU(%s/%s/%v): %v", spec.ID, body, dir, err)
				}
				if n := countOpaque(imClean); n < 1800 {
					t.Errorf("bald clean %s %s/%v too sparse: %d opaque px", spec.ID, body, dir, n)
				}
				imHair, err := RenderAvatarCPU(func() data.AvatarSpec { a := base; a.BodyType = body; return a }(), pose, 2)
				if err != nil {
					t.Fatalf("RenderAvatarCPU(%s/%s/%v): %v", spec.ID, body, dir, err)
				}
				if string(imBald.Pix) == string(imHair.Pix) || string(imClean.Pix) == string(imHair.Pix) {
					t.Errorf("bald variant of %s/%s/%v identical to hair/headgear variant", spec.ID, body, dir)
				}
			}
		}
	}
}

func TestBishopPresetRobeAndMitre(t *testing.T) {
	specs := data.P0ExampleNpcSpecs()
	resolved, err := data.ResolveNpcSpec(specs[1])
	if err != nil {
		t.Fatalf("resolve bishop: %v", err)
	}
	av := resolved.Avatar
	if av.BodyType != "tall" || av.Skin != "light" || av.HairStyle != "short" || av.HairColor != "silver" ||
		av.Beard != "long" || av.BeardColor != "silver" || av.Expression != "calm" ||
		av.Outfit != "bishop_robe" || av.Headgear != "bishop_mitre" {
		t.Fatalf("unexpected bishop avatar: %+v", av)
	}

	book, err := data.LoadGearRecipes()
	if err != nil {
		t.Fatalf("LoadGearRecipes: %v", err)
	}
	robe, ok := book.ByID["bishop_robe"]
	if !ok {
		t.Fatal("missing bishop_robe recipe")
	}
	if EquipmentSlot(robe.Slot) != SlotFullBody || robe.Hem != "robe" || robe.Collar != "high" || !robe.Stole {
		t.Fatalf("bishop_robe recipe mismatch: %+v", robe)
	}
	if robe.PrimaryRamp != [3]uint32{0xB7B1A4, 0xE6E1D6, 0xFAF7F0} {
		t.Fatalf("bishop_robe primary ramp = %x, want ivory ramp", robe.PrimaryRamp)
	}
	for _, id := range []string{"bishop_robe", "bishop_boots", "bishop_gloves"} {
		r, ok := book.ByID[id]
		if !ok {
			t.Fatalf("missing gear recipe %q", id)
		}
		for _, body := range AllBodyTypes {
			for _, dir := range []FacingDir{DirDown, DirRight, DirUp} {
				im := RenderGearLayerCPU(r, MotionPose{Action: MotionIdle, Facing: dir, ScaleY: 1}, GetSpecForBodyType(body))
				if im.Bounds() != image.Rect(0, 0, 128, 160) {
					t.Fatalf("%s bounds = %v", id, im.Bounds())
				}
				if countOpaque(im) == 0 {
					t.Fatalf("%s/%s/%v rendered empty", id, body, dir)
				}
			}
		}
	}

	if got := LookupOutfitSlot("bishop_robe"); got != SlotFullBody {
		t.Fatalf("LookupOutfitSlot(bishop_robe) = %q, want full_body", got)
	}
	if w := LookupOutfitWearable("bishop_robe"); w.Mode != WearModeRobe || !w.HideUnderwear {
		t.Fatalf("bishop_robe wearable = %+v, want robe", w)
	}
	mitre := LookupHeadWearable("bishop_mitre")
	if mitre.Mode != WearModeCap || mitre.ClipHairAbove != LegacyWearableSockets.BrowLineY {
		t.Fatalf("bishop_mitre wearable = %+v, want cap clipping at brow line", mitre)
	}
	if got := (data.AvatarSpec{Head: "bishop_mitre"}).Appearance().Headgear; got != "bishop_mitre" {
		t.Fatalf("legacy head mapping for bishop_mitre = %q", got)
	}

	recipes := resolveEquippedRecipes(av)
	for slot, wantID := range map[EquipmentSlot]string{
		SlotFullBody: "bishop_robe",
		SlotGloves:   "bishop_gloves",
		SlotShoes:    "bishop_boots",
	} {
		got, ok := recipes[slot]
		if !ok || got.ID != wantID {
			t.Errorf("resolved recipe %s = %+v (ok=%v), want %s", slot, got.ID, ok, wantID)
		}
	}

	ivory := color.NRGBA{R: 0xE6, G: 0xE1, B: 0xD6, A: 0xFF}
	gold := color.NRGBA{R: 0xD4, G: 0xA0, B: 0x42, A: 0xFF}
	for _, body := range []string{"tall", "balanced"} {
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
			if countOpaque(im) < 1800 {
				t.Errorf("bishop %s/%v too sparse: %d", body, dir, countOpaque(im))
			}
			if !hasColorNear(im, ivory, 24) {
				t.Errorf("bishop %s/%v missing white/ivory robe pixels", body, dir)
			}
			if (dir == DirDown || dir == DirRight) && !hasColorNear(im, gold, 26) {
				t.Errorf("bishop %s/%v missing gold stole/trim pixels", body, dir)
			}
		}
	}

	// Mitre PNG assets: 128x160, opaque pixels only, near-white cloth + gold band/cross.
	for _, name := range []string{"bishop_mitre.png", "bishop_mitre_up.png"} {
		raw, err := assetsFS.ReadFile("assets/sprites/paperdoll/head/" + name)
		if err != nil || len(raw) == 0 {
			t.Fatalf("missing embedded bishop mitre asset %s: %v", name, err)
		}
		img, _, err := decodePNG(raw)
		if err != nil {
			t.Fatalf("decode %s: %v", name, err)
		}
		if img.Bounds() != image.Rect(0, 0, 128, 160) {
			t.Fatalf("%s bounds = %v, want 128x160", name, img.Bounds())
		}
		hasIvory, hasGold := false, false
		for y := 0; y < 160; y++ {
			for x := 0; x < 128; x++ {
				r, g, b, a := img.At(x, y).RGBA()
				a8 := a >> 8
				if a8 == 0 {
					continue
				}
				if a8 < 250 {
					t.Fatalf("%s has semi-transparent pixel at (%d,%d)", name, x, y)
				}
				if y >= 40 {
					t.Fatalf("%s has opaque pixel at y=%d (must stay above eyes)", name, y)
				}
				if near(int(r>>8), int(g>>8), int(b>>8), 0xE6, 0xE1, 0xD6, 20) {
					hasIvory = true
				}
				if near(int(r>>8), int(g>>8), int(b>>8), 0xD4, 0xA0, 0x42, 28) {
					hasGold = true
				}
			}
		}
		if !hasIvory || !hasGold {
			t.Errorf("%s missing white/gold art (ivory=%v gold=%v)", name, hasIvory, hasGold)
		}
	}
}

func near(r, g, b, tr, tg, tb, tol int) bool {
	return absi(int(r)-tr) <= tol && absi(int(g)-tg) <= tol && absi(int(b)-tb) <= tol
}

func absi(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func decodePNG(raw []byte) (image.Image, string, error) {
	return image.Decode(bytes.NewReader(raw))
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
