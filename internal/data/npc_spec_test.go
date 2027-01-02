package data

import (
	"sync"
	"testing"

	"github.com/silverogic/consolord/internal/i18n"
)

func i18nKO() i18n.Lang { return i18n.LangKO }

func TestLoadCatalogNPCLegacyCompatible(t *testing.T) {
	cat, err := LoadCatalog()
	if err != nil {
		t.Fatalf("LoadCatalog: %v", err)
	}
	if len(cat.NPCs) != 4 {
		t.Fatalf("npcs.yaml changed: got %d NPCs, want 4", len(cat.NPCs))
	}
	want := []string{"miller_thomas", "smith_bruno", "captain_hendrik", "scholar_edward"}
	for i, id := range want {
		n := cat.NPCs[i]
		if n.ID != id {
			t.Errorf("NPC[%d] = %q, want %q", i, n.ID, id)
		}
		if n.CityID == "" || n.PortraitID == "" || len(n.Dialogues) < 2 {
			t.Errorf("NPC %s lost legacy fields: %+v", id, n)
		}
		if n.Avatar.Outfit == "" {
			t.Errorf("NPC %s missing avatar outfit", id)
		}
		if got := cat.NPCByID[id]; got.ID != id {
			t.Errorf("NPCByID[%s] = %+v", id, got)
		}
	}
	if _, ok := cat.NPCByCity["alderbury"]; !ok {
		t.Error("NPCByCity missing alderbury")
	}
}

func TestResolveNpcSpecDeterministic(t *testing.T) {
	examples := P0ExampleNpcSpecs()
	if len(examples) != 2 {
		t.Fatalf("expected 2 P0 examples, got %d", len(examples))
	}
	for _, spec := range examples {
		r1, err := ResolveNpcSpec(spec)
		if err != nil {
			t.Fatalf("ResolveNpcSpec(%s): %v", spec.ID, err)
		}
		r2, err := ResolveNpcSpec(spec)
		if err != nil {
			t.Fatalf("ResolveNpcSpec(%s) second: %v", spec.ID, err)
		}
		if r1.Avatar != r2.Avatar || r1.Seed != r2.Seed || r1.Digest != r2.Digest || r1.PresetVersion != r2.PresetVersion {
			t.Fatalf("non-deterministic resolution for %s: %+v vs %+v", spec.ID, r1, r2)
		}
		if len(r1.Digest) != 16 {
			t.Errorf("digest %q length = %d, want 16", r1.Digest, len(r1.Digest))
		}
		// Concurrent resolution must agree as well (no shared mutable RNG state).
		const n = 8
		results := make([]ResolvedNpcSpec, n)
		var wg sync.WaitGroup
		for i := 0; i < n; i++ {
			wg.Add(1)
			go func(idx int) {
				defer wg.Done()
				r, err := ResolveNpcSpec(spec)
				if err != nil {
					t.Errorf("concurrent ResolveNpcSpec(%s): %v", spec.ID, err)
					return
				}
				results[idx] = r
			}(i)
		}
		wg.Wait()
		for i, got := range results {
			if got.Avatar != r1.Avatar || got.Digest != r1.Digest || got.Seed != r1.Seed {
				t.Fatalf("concurrent result[%d] differs for %s", i, spec.ID)
			}
		}
	}
}

func TestP0PresetResolvedAppearance(t *testing.T) {
	tavernSpec := P0ExampleNpcSpecs()[0]
	r, err := ResolveNpcSpec(tavernSpec)
	if err != nil {
		t.Fatalf("resolve tavern keeper: %v", err)
	}
	if r.Seed != 424242 {
		t.Errorf("explicit seed not preserved: got %d", r.Seed)
	}
	a := r.Avatar
	if a.BodyType != "broad" || a.Skin != "warm" ||
		a.HairStyle != "short" || a.HairColor != "brown" ||
		a.Beard != "full" || a.BeardColor != "brown" ||
		a.Expression != "cheerful" || a.Outfit != "tavern_overalls" ||
		a.Headgear != "none" || a.Weapon != "none" {
		t.Errorf("unexpected tavern_keeper avatar: %+v", a)
	}

	bishopSpec := P0ExampleNpcSpecs()[1]
	r, err = ResolveNpcSpec(bishopSpec)
	if err != nil {
		t.Fatalf("resolve bishop: %v", err)
	}
	if r.Seed != 515151 {
		t.Errorf("explicit seed not preserved: got %d", r.Seed)
	}
	a = r.Avatar
	if a.BodyType != "tall" || a.Skin != "light" ||
		a.HairStyle != "short" || a.HairColor != "silver" ||
		a.Beard != "long" || a.BeardColor != "silver" ||
		a.Expression != "calm" || a.Outfit != "bishop_robe" ||
		a.Headgear != "bishop_mitre" || a.Weapon != "none" {
		t.Errorf("unexpected bishop avatar: %+v", a)
	}
	if r.Spec.Facing != "down" || r.Spec.IdleAnim != "preach" {
		t.Errorf("bishop facing/idle_anim not preserved: %q/%q", r.Spec.Facing, r.Spec.IdleAnim)
	}
}

func TestResolveNpcSpecSeedVariesWithCityAndID(t *testing.T) {
	base := NpcSpec{ID: "villager_a", CityID: "alderbury", RoleKey: "villager"}
	rA, err := ResolveNpcSpec(base)
	if err != nil {
		t.Fatalf("resolve base: %v", err)
	}
	otherCity := base
	otherCity.CityID = "bruges"
	rCity, err := ResolveNpcSpec(otherCity)
	if err != nil {
		t.Fatalf("resolve other city: %v", err)
	}
	otherID := base
	otherID.ID = "villager_b"
	rID, err := ResolveNpcSpec(otherID)
	if err != nil {
		t.Fatalf("resolve other id: %v", err)
	}
	if rA.Seed == rCity.Seed || rA.Seed == rID.Seed {
		t.Fatalf("derived seed should depend on city and id: %d %d %d", rA.Seed, rCity.Seed, rID.Seed)
	}
	if rA.Digest == rCity.Digest || rA.Digest == rID.Digest {
		t.Fatalf("digest should differ when seed-derived fields differ")
	}

	// Search the 4 cities x several ids to confirm seed-derived appearance actually varies.
	seenAvatars := map[AvatarSpec]bool{}
	seenSeeds := map[uint64]bool{}
	for _, city := range []string{"alderbury", "eisenberg", "bruges", "winchester"} {
		for _, id := range []string{"villager_1", "villager_2", "villager_3", "villager_4", "villager_5"} {
			r, err := ResolveNpcSpec(NpcSpec{ID: id, CityID: city, RoleKey: "villager"})
			if err != nil {
				t.Fatalf("resolve villager %s/%s: %v", city, id, err)
			}
			seenAvatars[r.Avatar] = true
			seenSeeds[r.Seed] = true
		}
	}
	if len(seenSeeds) != 20 {
		t.Errorf("expected 20 distinct auto seeds, got %d", len(seenSeeds))
	}
	if len(seenAvatars) < 2 {
		t.Errorf("expected seed variation to produce multiple villager avatars, got %d", len(seenAvatars))
	}

	// Fixed P0 presets must never vary their approved appearance across city/id/seed.
	tavern1, err := ResolveNpcSpec(NpcSpec{ID: "innkeeper_borin", CityID: "alderbury", RoleKey: "tavern_keeper"})
	if err != nil {
		t.Fatal(err)
	}
	tavern2, err := ResolveNpcSpec(NpcSpec{ID: "innkeeper_other", CityID: "bruges", RoleKey: "tavern_keeper"})
	if err != nil {
		t.Fatal(err)
	}
	if tavern1.Avatar != tavern2.Avatar {
		t.Errorf("fixed tavern_keeper appearance varied by seed: %+v vs %+v", tavern1.Avatar, tavern2.Avatar)
	}
	if tavern1.Seed == tavern2.Seed || tavern1.Digest == tavern2.Digest {
		t.Errorf("seed/digest should still reflect city/id for fixed presets")
	}
}

func TestResolveNpcSpecExplicitOverrideAndLegacyNormalization(t *testing.T) {
	base := NpcSpec{ID: "x", CityID: "alderbury", RoleKey: "tavern_keeper"}
	beard := "none"
	noHeadgear := "none"
	base.Override = &NpcAvatarOverride{Beard: &beard, Headgear: &noHeadgear}
	r, err := ResolveNpcSpec(base)
	if err != nil {
		t.Fatalf("resolve override: %v", err)
	}
	if r.Avatar.Beard != "none" || r.Avatar.Headgear != "none" {
		t.Errorf("explicit override not applied: %+v", r.Avatar)
	}
	if r.Avatar.BodyType != "broad" || r.Avatar.Outfit != "tavern_overalls" {
		t.Errorf("base preset lost after override: %+v", r.Avatar)
	}

	// Legacy-only spec without preset resolves via Appearance().
	legacy := NpcSpec{ID: "legacy", CityID: "eisenberg", Avatar: AvatarSpec{
		Skin: "tan", Outfit: "smith_apron", Face: "brown_beard", Head: "short_brown", Weapon: "forge_hammer",
	}}
	r, err = ResolveNpcSpec(legacy)
	if err != nil {
		t.Fatalf("resolve legacy: %v", err)
	}
	if r.Avatar.Beard != "full" || r.Avatar.BeardColor != "brown" || r.Avatar.HairStyle != "short" {
		t.Errorf("legacy Appearance normalization failed: %+v", r.Avatar)
	}
}

func TestResolveNpcSpecRejectsUnknownIDs(t *testing.T) {
	cases := []struct {
		name string
		spec NpcSpec
	}{
		{"unknown preset", NpcSpec{ID: "x", Preset: "no_such_preset"}},
		{"unknown outfit", NpcSpec{ID: "x", Avatar: AvatarSpec{Outfit: "no_such_outfit"}}},
		{"unknown headgear", NpcSpec{ID: "x", Avatar: AvatarSpec{Headgear: "no_such_hat"}}},
		{"unknown weapon", NpcSpec{ID: "x", Avatar: AvatarSpec{Weapon: "no_such_weapon"}}},
		{"unknown skin", NpcSpec{ID: "x", Avatar: AvatarSpec{Skin: "green"}}},
		{"unknown hair style", NpcSpec{ID: "x", Avatar: AvatarSpec{HairStyle: "mohawk"}}},
		{"unknown hair color", NpcSpec{ID: "x", Avatar: AvatarSpec{HairColor: "pink"}}},
		{"unknown beard", NpcSpec{ID: "x", Avatar: AvatarSpec{Beard: "braided"}}},
		{"unknown expression", NpcSpec{ID: "x", Avatar: AvatarSpec{Expression: "angry"}}},
		{"unknown body type", NpcSpec{ID: "x", Avatar: AvatarSpec{BodyType: "giant"}}},
	}
	for _, tc := range cases {
		if _, err := ResolveNpcSpec(tc.spec); err == nil {
			t.Errorf("%s: expected error, got nil", tc.name)
		}
	}
}

func TestCatalogLegacyNPCResolutionAllValid(t *testing.T) {
	cat, err := LoadCatalog()
	if err != nil {
		t.Fatalf("LoadCatalog: %v", err)
	}
	digests := map[string]bool{}
	for _, npc := range cat.NPCs {
		resolved, err := ResolveNpcSpec(npc)
		if err != nil {
			t.Errorf("legacy NPC %s failed to resolve: %v", npc.ID, err)
			continue
		}
		if resolved.Avatar.BodyType == "" || resolved.Avatar.Outfit == "" {
			t.Errorf("legacy NPC %s resolved incomplete avatar: %+v", npc.ID, resolved.Avatar)
		}
		if digests[resolved.Digest] {
			t.Errorf("legacy NPC %s shares digest %s with another NPC", npc.ID, resolved.Digest)
		}
		digests[resolved.Digest] = true
		if npc.ID == "miller_thomas" {
			if resolved.Avatar.Weapon != "walking_cane" {
				t.Errorf("miller_thomas weapon = %q, want walking_cane", resolved.Avatar.Weapon)
			}
			if resolved.Avatar.Outfit != "miller_tunic" || resolved.Avatar.HairStyle != "bald" || resolved.Avatar.Beard != "long" {
				t.Errorf("miller_thomas normalized avatar unexpected: %+v", resolved.Avatar)
			}
		}
		if npc.ID == "smith_bruno" {
			if resolved.Avatar.Outfit != "smith_apron" || resolved.Avatar.Beard != "full" || resolved.Avatar.BeardColor != "brown" {
				t.Errorf("smith_bruno normalized avatar unexpected: %+v", resolved.Avatar)
			}
		}
	}

	// The 4 legacy NPCs use split-piece outfits whose bottom/shoes recipes were
	// missing before equip P0; verify the bindings now resolve them.
	book, err := LoadGearRecipes()
	if err != nil {
		t.Fatalf("LoadGearRecipes: %v", err)
	}
	for _, id := range []string{"miller_tunic_bottom", "smith_apron_bottom", "commoner_boots", "archer_gloves"} {
		if _, ok := book.ByID[id]; !ok {
			t.Errorf("legacy NPC companion recipe %q missing", id)
		}
	}
}

func TestNpcServicesSchemaAndFacilityLinking(t *testing.T) {
	cat, err := LoadCatalog()
	if err != nil {
		t.Fatalf("LoadCatalog: %v", err)
	}
	// Legacy npcs.yaml entries stay dialogue-only unless services are declared.
	for _, npc := range cat.NPCs {
		if npc.HasService("tavern") {
			t.Errorf("legacy town NPC %s unexpectedly claims tavern service", npc.ID)
		}
		if npc.ServiceRef("tavern") != "" {
			t.Errorf("legacy town NPC %s has tavern service ref", npc.ID)
		}
	}

	bishop := ChapelBishopSpec()
	if !bishop.HasService("chapel") || bishop.ServiceRef("chapel") != "" {
		t.Errorf("chapel bishop spec service schema not honored: %+v", bishop.Services)
	}

	for _, city := range []string{"alderbury", "eisenberg", "bruges", "winchester"} {
		spec, ok := cat.NPCForService(city, "tavern")
		if !ok {
			t.Fatalf("NPCForService(%s, tavern) missing", city)
		}
		if spec.ID != "tavern_keeper_"+city || spec.CityID != city {
			t.Errorf("tavern spec identity = %s/%s", spec.ID, spec.CityID)
		}
		if !spec.HasService("tavern") || spec.Preset != "tavern_keeper" || spec.PortraitID != "" {
			t.Errorf("tavern spec fields unexpected: %+v", spec)
		}
		if spec.Portrait.Mode != "auto" || spec.Portrait.Crop != "bust" || spec.Portrait.Scale != 5 {
			t.Errorf("tavern portrait spec unexpected: %+v", spec.Portrait)
		}
		if spec.Name.Get(i18nKO()) == "" || spec.Role.Get(i18nKO()) == "" || len(spec.Dialogues) < 2 {
			t.Errorf("tavern spec missing localized text: %+v", spec)
		}
		resolved, err := ResolveNpcSpec(spec)
		if err != nil {
			t.Fatalf("resolve tavern facility NPC %s: %v", city, err)
		}
		av := resolved.Avatar
		if av.BodyType != "broad" || av.Beard != "full" || av.BeardColor != "brown" ||
			av.Outfit != "tavern_overalls" || av.Headgear != "none" {
			t.Errorf("tavern facility avatar drifted: %+v", av)
		}
		if resolved.Seed != 424242 {
			t.Errorf("tavern facility seed = %d, want 424242", resolved.Seed)
		}
	}

	for _, kind := range []string{"market", "chapel", "quests", "travel"} {
		spec, ok := cat.NPCForService("alderbury", kind)
		if !ok {
			t.Errorf("P2 facility service %s missing for alderbury", kind)
			continue
		}
		if !spec.HasService(kind) || spec.CityID != "alderbury" {
			t.Errorf("facility service %s spec mismatch: %+v", kind, spec)
		}
		if _, err := ResolveNpcSpec(spec); err != nil {
			t.Errorf("facility service %s spec fails resolve: %v", kind, err)
		}
	}
	if _, ok := FacilityNpcSpec("alderbury", "unknown"); ok {
		t.Error("unknown facility kind should not resolve")
	}
}

func TestFacilityTavernDialoguesConstantAcrossCalls(t *testing.T) {
	a := TavernKeeperSpec("bruges")
	b := TavernKeeperSpec("bruges")
	if len(a.Dialogues) != len(b.Dialogues) {
		t.Fatalf("dialogue count changed between calls: %d vs %d", len(a.Dialogues), len(b.Dialogues))
	}
	for i := range a.Dialogues {
		if a.Dialogues[i] != b.Dialogues[i] {
			t.Errorf("dialogue[%d] not deterministic: %+v vs %+v", i, a.Dialogues[i], b.Dialogues[i])
		}
	}
	// Cities share the fixed preset appearance but get distinct identities.
	ra, _ := ResolveNpcSpec(a)
	rb, _ := ResolveNpcSpec(TavernKeeperSpec("alderbury"))
	if ra.Avatar != rb.Avatar {
		t.Errorf("tavern_keeper preset appearance varied by city: %+v vs %+v", ra.Avatar, rb.Avatar)
	}
	// Same fixed appearance + fixed seed intentionally shares the portrait digest.
	if ra.Digest != rb.Digest {
		t.Errorf("fixed tavern_keeper facility digest should be shared across cities: %s vs %s", ra.Digest, rb.Digest)
	}
}

func TestPresetTableEntriesAreValid(t *testing.T) {
	for _, preset := range NpcPresets {
		spec := NpcSpec{ID: "test_" + preset.Name, CityID: "alderbury", RoleKey: preset.Name}
		r, err := ResolveNpcSpec(spec)
		if err != nil {
			t.Errorf("preset %s failed to resolve: %v", preset.Name, err)
			continue
		}
		if err := ValidateNpcAvatar(r.Avatar); err != nil {
			t.Errorf("preset %s produced invalid avatar: %v", preset.Name, err)
		}
	}
	if gaps := NpcPresetGapAssets(); len(gaps) != 0 {
		t.Errorf("all P0 preset assets should exist now, remaining declared gaps: %v", gaps)
	}
	// Verify the P0 preset outfits/gear recipes really exist in the recipe book.
	book, err := LoadGearRecipes()
	if err != nil {
		t.Fatalf("LoadGearRecipes: %v", err)
	}
	for _, id := range []string{"tavern_overalls", "tavern_overalls_bottom", "commoner_boots", "bishop_robe", "bishop_boots", "bishop_gloves"} {
		if _, ok := book.ByID[id]; !ok {
			t.Errorf("missing P0 gear recipe %q", id)
		}
	}
}
