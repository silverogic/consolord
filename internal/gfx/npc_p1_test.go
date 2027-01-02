package gfx

import (
	"bytes"
	"image"
	"image/color"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/silverogic/consolord/internal/data"
	"github.com/silverogic/consolord/internal/i18n"
)

func TestPerNpcMotionsAreDeterministicAndOutOfPhase(t *testing.T) {
	cat, err := data.LoadCatalog()
	if err != nil {
		t.Fatalf("LoadCatalog: %v", err)
	}
	if len(cat.NPCs) != 4 {
		t.Fatalf("expected 4 legacy NPCs, got %d", len(cat.NPCs))
	}

	sysA := newNpcSystem()
	sysB := newNpcSystem()
	phases := map[float64]string{}
	for _, npc := range cat.NPCs {
		mA := sysA.motion(npc)
		mB := sysB.motion(npc)
		if mA == mB {
			t.Fatalf("%s reused motion pointer across systems", npc.ID)
		}
		if mA.PhaseShift != mB.PhaseShift {
			t.Errorf("%s phase not deterministic: %v vs %v", npc.ID, mA.PhaseShift, mB.PhaseShift)
		}
		if mA.PhaseShift < 0.2 || mA.PhaseShift >= 1.2 {
			t.Errorf("%s phase %v out of [0.2,1.2)", npc.ID, mA.PhaseShift)
		}
		if prev, dup := phases[mA.PhaseShift]; dup {
			t.Errorf("%s shares idle phase %v with %s", npc.ID, mA.PhaseShift, prev)
		}
		phases[mA.PhaseShift] = npc.ID

		// Legacy NPCs have no explicit facing -> default DirDown.
		if got := FacingFromString(npc.Facing); got != DirDown {
			t.Errorf("%s default facing = %v, want DirDown", npc.ID, got)
		}
		// Separate systems produce identical poses for the same tick.
		for _, tick := range []int{0, 17, 45, 96, 250} {
			pA := mA.Pose(tick)
			pB := mB.Pose(tick)
			if pA != pB {
				t.Fatalf("%s pose at tick %d not deterministic: %+v vs %+v", npc.ID, tick, pA, pB)
			}
		}
	}
	if len(sysA.motions) != 4 {
		t.Fatalf("expected 4 per-NPC motions, got %d", len(sysA.motions))
	}

	// Talking to one NPC must not trigger the talk animation on another.
	m0 := sysA.motion(cat.NPCs[0])
	m1 := sysA.motion(cat.NPCs[1])
	m0.Trigger(MotionTalk, 0, 0)
	if p := m0.Pose(3); p.Action != MotionTalk {
		t.Fatalf("talked NPC action = %v, want MotionTalk", p.Action)
	}
	if p := m1.Pose(3); p.Action != MotionIdle {
		t.Fatalf("other NPC action = %v, want MotionIdle", p.Action)
	}
	// Update ticks down the talk timer back to idle.
	for i := 0; i < 25; i++ {
		sysA.update()
	}
	if m0.State != MotionIdle {
		t.Fatalf("talked NPC did not return to idle after update, state=%v", m0.State)
	}

	// Explicit spec facing is honored on initial motion creation.
	upSpec := data.NpcSpec{ID: "facing_up", Facing: "up", RoleKey: "tavern_keeper"}
	if got := sysA.motion(upSpec).Facing(); got != DirUp {
		t.Fatalf("spec facing up gave %v, want DirUp", got)
	}
}

func TestNpcFacingTowardPlayerAndSpecDefault(t *testing.T) {
	if got := FacingFromString(""); got != DirDown {
		t.Errorf("empty facing = %v, want DirDown", got)
	}
	for raw, want := range map[string]FacingDir{
		"down": DirDown, "right": DirRight, "up": DirUp, "left": DirLeft,
		"DIRLEFT": DirLeft, "east": DirRight, "north": DirUp, "bogus": DirDown,
	} {
		if got := FacingFromString(raw); got != want {
			t.Errorf("FacingFromString(%q) = %v, want %v", raw, got, want)
		}
	}

	spec := data.NpcSpec{ID: "f", Facing: "left"}
	// Player out of the 2-tile radius -> spec default.
	if got := NpcFacingFor(spec, 10, 10, 13, 10); got != DirLeft {
		t.Errorf("far player facing = %v, want spec default DirLeft", got)
	}
	if got := NpcFacingFor(spec, 10, 10, 13, 9); got != DirLeft {
		t.Errorf("3-tile diagonal facing = %v, want spec default DirLeft", got)
	}
	// Within radius -> face the player on the dominant axis (ties prefer dx).
	cases := []struct {
		name   string
		px, py int
		want   FacingDir
	}{
		{"right", 12, 10, DirRight},
		{"left", 8, 10, DirLeft},
		{"up", 10, 9, DirUp},
		{"down", 10, 11, DirDown},
		{"diag right-down", 12, 12, DirRight},
		{"diag left-up", 8, 8, DirLeft},
		{"vertical dominant up", 11, 8, DirUp},
		{"vertical dominant down", 9, 12, DirDown},
		{"same tile keeps base", 10, 10, DirLeft},
	}
	for _, tc := range cases {
		if got := NpcFacingFor(spec, 10, 10, tc.px, tc.py); got != tc.want {
			t.Errorf("%s: facing = %v, want %v", tc.name, got, tc.want)
		}
	}
	// Boundary exactly 2 tiles still faces the player.
	if got := NpcFacingFor(spec, 10, 10, 12, 10); got != DirRight {
		t.Errorf("2-tile player facing = %v, want DirRight", got)
	}
	// Without a spec facing, the default is DirDown and still turns to the player.
	if got := NpcFacingFor(data.NpcSpec{ID: "d"}, 5, 5, 5, 4); got != DirUp {
		t.Errorf("default-facing NPC near player above = %v, want DirUp", got)
	}
}

func TestNpcRuntimeExplorePoseAllDirectionsAndDeterministic(t *testing.T) {
	cat, err := data.LoadCatalog()
	if err != nil {
		t.Fatalf("LoadCatalog: %v", err)
	}
	tick := 37
	for _, npc := range cat.NPCs {
		resolved, err := data.ResolveNpcSpec(npc)
		if err != nil {
			t.Fatalf("%s resolve: %v", npc.ID, err)
		}
		sysA := newNpcSystem()
		sysB := newNpcSystem()
		if got := sysA.resolve(npc).Avatar; got != resolved.Avatar {
			t.Errorf("%s runtime resolve drifted: %+v vs %+v", npc.ID, got, resolved.Avatar)
		}
		for _, tc := range []struct {
			name     string
			px, py   int
			wantFace FacingDir
		}{
			{"far", 10, 7, DirDown},
			{"down", 10, 11, DirDown},
			{"right", 11, 10, DirRight},
			{"left", 9, 10, DirLeft},
			{"up", 10, 9, DirUp},
		} {
			poseA := sysA.explorePose(npc, 10, 10, tc.px, tc.py, tick)
			poseB := sysB.explorePose(npc, 10, 10, tc.px, tc.py, tick)
			if poseA.Facing != tc.wantFace {
				t.Errorf("%s %s: facing = %v, want %v", npc.ID, tc.name, poseA.Facing, tc.wantFace)
			}
			if poseA.FacingLeft != (poseA.Facing == DirLeft) {
				t.Errorf("%s %s: FacingLeft flag inconsistent with facing %v", npc.ID, tc.name, poseA.Facing)
			}
			if poseA != poseB {
				t.Errorf("%s %s: explore pose not deterministic", npc.ID, tc.name)
			}

			// Render the runtime pose through the same CPU engine used by the
			// explore PaperDollRenderer path.
			im, err := RenderAvatarCPU(resolved.Avatar, poseA, 1)
			if err != nil {
				t.Fatalf("%s %s RenderAvatarCPU: %v", npc.ID, tc.name, err)
			}
			if im.Bounds() != image.Rect(0, 0, 128, 160) {
				t.Fatalf("%s %s bounds = %v, want 128x160", npc.ID, tc.name, im.Bounds())
			}
			if n := countOpaque(im); n < 1200 {
				t.Errorf("%s %s too sparse: %d opaque px", npc.ID, tc.name, n)
			}
			im2, err := RenderAvatarCPU(resolved.Avatar, poseA, 1)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(im.Pix, im2.Pix) {
				t.Errorf("%s %s runtime render not deterministic", npc.ID, tc.name)
			}
		}
	}
}

func TestLegacyNPCsResolveWithWalkingCaneAndClothes(t *testing.T) {
	cat, err := data.LoadCatalog()
	if err != nil {
		t.Fatalf("LoadCatalog: %v", err)
	}
	for _, npc := range cat.NPCs {
		resolved, err := data.ResolveNpcSpec(npc)
		if err != nil {
			t.Fatalf("%s failed to resolve: %v", npc.ID, err)
		}
		// Split-piece outfits must resolve their bottom + shoes recipes (equip P0).
		if npc.ID == "miller_thomas" || npc.ID == "smith_bruno" {
			recipes := resolveEquippedRecipes(resolved.Avatar)
			wantBottom := npc.Avatar.Outfit + "_bottom"
			if got, ok := recipes[SlotBottom]; !ok || got.ID != wantBottom {
				t.Errorf("%s bottom recipe = %q (ok=%v), want %q", npc.ID, got.ID, ok, wantBottom)
			}
			if got, ok := recipes[SlotShoes]; !ok || got.ID != "commoner_boots" {
				t.Errorf("%s shoes recipe = %q (ok=%v), want commoner_boots", npc.ID, got.ID, ok)
			}
		}
		// Render all 4 directions through the runtime pose path.
		sys := newNpcSystem()
		for _, dir := range []FacingDir{DirDown, DirRight, DirUp, DirLeft} {
			pose := MotionPose{Action: MotionIdle, Frame: "idle", Facing: dir, ScaleY: 1}
			im, err := RenderAvatarCPU(resolved.Avatar, pose, 1)
			if err != nil {
				t.Fatalf("%s/%v render: %v", npc.ID, dir, err)
			}
			if n := countOpaque(im); n < 1200 {
				t.Errorf("%s/%v too sparse: %d", npc.ID, dir, n)
			}
		}
		// System resolution uses the same normalized avatar.
		if got := sys.resolve(npc); got.Avatar != resolved.Avatar || got.Digest != resolved.Digest {
			t.Errorf("%s npcSystem.resolve mismatch", npc.ID)
		}
	}

	// walking_cane is a real embedded 128x160 part, opaque at the hand socket,
	// and visibly changes the miller render compared to an empty hand.
	raw, err := assetsFS.ReadFile("assets/sprites/paperdoll/weapon/walking_cane.png")
	if err != nil || len(raw) == 0 {
		t.Fatalf("missing embedded walking_cane.png: %v", err)
	}
	decoded, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("decode walking_cane.png: %v", err)
	}
	if decoded.Bounds() != image.Rect(0, 0, 128, 160) {
		t.Fatalf("walking_cane bounds = %v, want 128x160", decoded.Bounds())
	}
	if _, _, _, a := decoded.At(LegacyWearableSockets.HandX, LegacyWearableSockets.HandY).RGBA(); a < 32768 {
		t.Fatalf("walking_cane misses opaque grip at (%d,%d)", LegacyWearableSockets.HandX, LegacyWearableSockets.HandY)
	}
	miller, err := data.ResolveNpcSpec(cat.NPCByID["miller_thomas"])
	if err != nil {
		t.Fatal(err)
	}
	withCane, err := RenderAvatarCPU(miller.Avatar, MotionPose{Action: MotionIdle, Frame: "idle", Facing: DirDown, ScaleY: 1}, 1)
	if err != nil {
		t.Fatal(err)
	}
	noCane := miller.Avatar
	noCane.Weapon = "none"
	withoutCane, err := RenderAvatarCPU(noCane, MotionPose{Action: MotionIdle, Frame: "idle", Facing: DirDown, ScaleY: 1}, 1)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(withCane.Pix, withoutCane.Pix) {
		t.Error("miller walking_cane produced no visible pixels")
	}
}

func TestNpcPortraitModeSelectionAndCacheKeys(t *testing.T) {
	legacyStatic := data.NpcSpec{ID: "legacy", PortraitID: "npc_miller"} // empty mode => auto
	renderedOverride := legacyStatic
	renderedOverride.Portrait.Mode = "rendered"
	noStatic := data.NpcSpec{ID: "generated"}
	staticOnly := data.NpcSpec{ID: "static", PortraitID: "npc_x", Portrait: data.NpcPortraitSpec{Mode: "static"}}
	noneMode := data.NpcSpec{ID: "none", PortraitID: "npc_x", Portrait: data.NpcPortraitSpec{Mode: "none"}}

	if got := NpcPortraitKind(legacyStatic, true); got != NpcPortraitModeStatic {
		t.Errorf("auto+static = %q, want static", got)
	}
	if got := NpcPortraitKind(legacyStatic, false); got != NpcPortraitModeRendered {
		t.Errorf("auto without static = %q, want rendered", got)
	}
	if got := NpcPortraitKind(renderedOverride, true); got != NpcPortraitModeRendered {
		t.Errorf("rendered with static present = %q, want rendered", got)
	}
	if got := NpcPortraitKind(noStatic, false); got != NpcPortraitModeRendered {
		t.Errorf("no PortraitID = %q, want rendered", got)
	}
	if got := NpcPortraitKind(staticOnly, true); got != NpcPortraitModeStatic {
		t.Errorf("static with asset = %q, want static", got)
	}
	if got := NpcPortraitKind(staticOnly, false); got != NpcPortraitModeRendered {
		t.Errorf("static without asset = %q, want rendered fallback", got)
	}
	if got := NpcPortraitKind(noneMode, true); got != NpcPortraitModeNone {
		t.Errorf("none mode = %q, want none", got)
	}

	// App.npcPortrait routes static mode to the existing PNG untouched.
	dummy := new(ebiten.Image)
	app := &App{assets: &Assets{Portraits: map[string]*ebiten.Image{"npc_miller": dummy}}}
	npc := data.NpcSpec{ID: "miller", PortraitID: "npc_miller"}
	if got := app.npcPortrait(npc, 128); got != dummy {
		t.Error("auto+PortraitID did not return the static portrait image")
	}
	none := npc
	none.Portrait.Mode = "none"
	if got := app.npcPortrait(none, 128); got != nil {
		t.Error("portrait mode none should return nil")
	}

	// Portrait cache keys include digest, size, crop and source scale.
	tavern, err := data.ResolveNpcSpec(data.TavernKeeperSpec("alderbury"))
	if err != nil {
		t.Fatal(err)
	}
	k1 := NpcPortraitKey(tavern, 128, "bust", 5)
	k2 := NpcPortraitKey(tavern, 64, "bust", 5)
	k3 := NpcPortraitKey(tavern, 128, "full", 5)
	k4 := NpcPortraitKey(tavern, 128, "bust", 4)
	if k1 == k2 || k1 == k3 || k1 == k4 {
		t.Errorf("portrait keys collide: %q %q %q %q", k1, k2, k3, k4)
	}
	if k1 != NpcPortraitKey(tavern, 128, "bust", 5) {
		t.Error("portrait key not deterministic")
	}
}

func TestRenderNpcPortraitCPUAndBaldVariant(t *testing.T) {
	specs := []data.NpcSpec{
		data.TavernKeeperSpec("alderbury"),
		data.P0ExampleNpcSpecs()[1],
	}
	for _, spec := range specs {
		resolved, err := data.ResolveNpcSpec(spec)
		if err != nil {
			t.Fatalf("resolve %s: %v", spec.ID, err)
		}
		av := resolved.Avatar
		im := RenderNpcPortraitRGBA(av, 128, "bust")
		if im.Bounds() != image.Rect(0, 0, 128, 128) {
			t.Fatalf("%s bust bounds = %v, want 128x128", spec.ID, im.Bounds())
		}
		if n := countOpaque(im); n < 3500 {
			t.Fatalf("%s bust portrait too sparse: %d opaque px", spec.ID, n)
		}
		if again := RenderNpcPortraitRGBA(av, 128, "bust"); !bytes.Equal(im.Pix, again.Pix) {
			t.Fatalf("%s portrait not deterministic", spec.ID)
		}
		full := RenderNpcPortraitRGBA(av, 128, "full")
		if full.Bounds() != image.Rect(0, 0, 128, 128) || countOpaque(full) < 1500 {
			t.Fatalf("%s full portrait invalid: bounds=%v opaque=%d", spec.ID, full.Bounds(), countOpaque(full))
		}
		// Different target sizes scale from the same source.
		small := RenderNpcPortraitRGBA(av, 64, "bust")
		if small.Bounds() != image.Rect(0, 0, 64, 64) || countOpaque(small) == 0 {
			t.Fatalf("%s 64px portrait invalid: %v", spec.ID, small.Bounds())
		}

		// Owner rule: bald cut must remain visible and distinct from the haired
		// / headgear silhouette so face and outfit are never hidden.
		bald := av
		bald.HairStyle = "bald"
		bald.Head = "bald"
		bald.Headgear = "none"
		bald.Beard = "none"
		bald.BeardColor = ""
		baldIm := RenderNpcPortraitRGBA(bald, 128, "bust")
		if baldIm.Bounds() != image.Rect(0, 0, 128, 128) {
			t.Fatalf("%s bald bust bounds = %v", spec.ID, baldIm.Bounds())
		}
		if n := countOpaque(baldIm); n < 3200 {
			t.Fatalf("%s bald bust too sparse: %d", spec.ID, n)
		}
		if bytes.Equal(baldIm.Pix, im.Pix) {
			t.Fatalf("%s bald portrait identical to haired/headgear portrait", spec.ID)
		}
		// Skin tones must still be present in the bald bust face area (uncovered).
		sk := color.NRGBA{R: 0xF1, G: 0x9B, B: 0x62, A: 0xFF}
		skLight := color.NRGBA{R: 0xF6, G: 0xC7, B: 0xA1, A: 0xFF}
		skTan := color.NRGBA{R: 0xD9, G: 0x8B, B: 0x56, A: 0xFF}
		skBrown := color.NRGBA{R: 0x9C, G: 0x5B, B: 0x38, A: 0xFF}
		if !hasColorNear(baldIm, sk, 40) && !hasColorNear(baldIm, skLight, 40) &&
			!hasColorNear(baldIm, skTan, 40) && !hasColorNear(baldIm, skBrown, 40) {
			t.Errorf("%s bald bust has no visible skin pixels", spec.ID)
		}
	}
}

func TestNpcPortraitRGBCacheReusesEntry(t *testing.T) {
	sys := newNpcSystem()
	spec := data.TavernKeeperSpec("alderbury")
	im1, key1 := sys.portraitRGBA(spec, 128)
	im2, key2 := sys.portraitRGBA(spec, 128)
	if im1 == nil || im2 == nil || im1 != im2 || key1 != key2 {
		t.Fatalf("portrait cache miss/reallocation: keys %q vs %q", key1, key2)
	}
	if len(sys.portraitCPUs) != 1 {
		t.Fatalf("portrait cache entries = %d, want 1", len(sys.portraitCPUs))
	}
	if _, key64 := sys.portraitRGBA(spec, 64); key64 == key1 {
		t.Fatal("different size reused cache key")
	}
	if len(sys.portraitCPUs) != 2 {
		t.Fatalf("portrait cache entries after 64px = %d, want 2", len(sys.portraitCPUs))
	}
}

func TestTavernKeeperFacilityWiring(t *testing.T) {
	cat, err := data.LoadCatalog()
	if err != nil {
		t.Fatalf("LoadCatalog: %v", err)
	}
	ko, err := i18n.NewBundle(i18n.LangKO)
	if err != nil {
		t.Fatal(err)
	}
	en, err := i18n.NewBundle(i18n.LangEN)
	if err != nil {
		t.Fatal(err)
	}
	app := &App{cat: cat}

	spec, ok := app.facilityNpcFor("alderbury", "tavern")
	if !ok {
		t.Fatal("tavern facility NPC missing")
	}
	if spec.ID != "tavern_keeper_alderbury" || spec.Preset != "tavern_keeper" || !spec.HasService("tavern") {
		t.Fatalf("unexpected tavern spec: %+v", spec)
	}
	if got := NpcPortraitKind(spec, false); got != NpcPortraitModeRendered {
		t.Fatalf("tavern keeper portrait kind = %q, want rendered (generated)", got)
	}
	koDisp := facilityNpcDisplayFor(spec, i18n.LangKO)
	enDisp := facilityNpcDisplayFor(spec, i18n.LangEN)
	if koDisp.Name != "여관 주인 보린" || enDisp.Name != "Innkeeper Borin" {
		t.Errorf("tavern display names = %q / %q", koDisp.Name, enDisp.Name)
	}
	if koDisp.Role == "" || enDisp.Role == "" || !bytes.Contains([]byte(koDisp.Role), []byte("알더베리")) ||
		!bytes.Contains([]byte(enDisp.Role), []byte("Alderbury")) {
		t.Errorf("tavern display roles = %q / %q", koDisp.Role, enDisp.Role)
	}
	if koDisp.Greeting != spec.Dialogues[0].KO || enDisp.Greeting != spec.Dialogues[0].EN {
		t.Errorf("tavern greeting mismatch: %q / %q", koDisp.Greeting, enDisp.Greeting)
	}
	if koDisp.Line != spec.Dialogues[1].KO || enDisp.Line != spec.Dialogues[1].EN {
		t.Errorf("tavern second line mismatch: %q / %q", koDisp.Line, enDisp.Line)
	}
	if len(koDisp.Greeting) == 0 || koDisp.Role == enDisp.Role {
		t.Errorf("tavern display not localized: %+v", koDisp)
	}
	_ = ko
	_ = en

	// A city without explicit tavern NPC still gets its own city-labeled spec.
	specBruges, ok := app.facilityNpcFor("bruges", "tavern")
	if !ok || !bytes.Contains([]byte(facilityNpcDisplayFor(specBruges, i18n.LangEN).Role), []byte("Bruges")) {
		t.Fatalf("bruges tavern spec not city-linked: %+v", specBruges)
	}

	// P2-3: market/chapel/quests/travel now resolve service NPCs too; an
	// unknown service still falls back to the legacy static portrait.
	marketSpec, ok := app.facilityNpcFor("alderbury", "market")
	if !ok || marketSpec.ID != "merchant_alderbury" || marketSpec.Preset != "merchant" || !marketSpec.HasService("market") {
		t.Fatalf("P2 market facility NPC missing/mismatched: %+v ok=%v", marketSpec, ok)
	}
	if got := NpcPortraitKind(marketSpec, false); got != NpcPortraitModeRendered {
		t.Errorf("market merchant portrait kind = %q, want rendered", got)
	}
	fallback := new(ebiten.Image)
	app.assets = &Assets{Portraits: map[string]*ebiten.Image{"npc_merchant": fallback}}
	if got := app.servicePortrait("alderbury", "unknown_service", "npc_merchant", 64); got != fallback {
		t.Error("unknown facility service portrait did not fall back to static npc_merchant")
	}
	for _, kind := range []string{"chapel", "quests", "travel"} {
		if s, ok := app.facilityNpcFor("alderbury", kind); !ok || s.CityID != "alderbury" || !s.HasService(kind) {
			t.Errorf("P2 %s service NPC missing/mismatched: %+v ok=%v", kind, s, ok)
		}
	}
	if chapelWin, ok := app.facilityNpcFor("winchester", "chapel"); !ok || chapelWin.Preset != "bishop" {
		t.Errorf("winchester chapel should use bishop preset: %+v ok=%v", chapelWin, ok)
	}
	// Nil catalog path uses the data-level facility table.
	appNoCat := &App{}
	if s, ok := appNoCat.facilityNpcFor("eisenberg", "tavern"); !ok || s.ID != "tavern_keeper_eisenberg" {
		t.Errorf("nil-catalog tavern lookup = %+v, ok=%v", s, ok)
	}
}
