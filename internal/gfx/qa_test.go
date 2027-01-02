package gfx

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	_ "image/png"
	"math"
	"strings"
	"testing"

	"github.com/silverogic/consolord/internal/data"
	"github.com/silverogic/consolord/internal/game"
)

func checkParts(t *testing.T, folder string, check func(string, image.Image)) {
	spec := BaseCharacterSpec()
	dir := "assets/sprites/paperdoll/" + folder + "/"
	files, err := assetsFS.ReadDir(strings.TrimSuffix(dir, "/"))
	if err != nil || len(files) == 0 {
		t.Fatalf("%s: %v", dir, err)
	}
	for _, f := range files {
		if !strings.HasSuffix(f.Name(), ".png") {
			continue
		}
		raw, err := assetsFS.ReadFile(dir + f.Name())
		if err != nil {
			t.Fatal(err)
		}
		im, _, err := image.Decode(bytes.NewReader(raw))
		if err != nil {
			t.Fatal(err)
		}
		if im.Bounds() != image.Rect(0, 0, spec.CanvasWidth, spec.CanvasHeight) {
			t.Fatal(f.Name(), im.Bounds())
		}
		check(strings.TrimSuffix(f.Name(), ".png"), im)
	}
}

func TestCharacterSpecUnified128x160(t *testing.T) {
	spec := BaseCharacterSpec()
	if spec.CanvasWidth != 128 || spec.CanvasHeight != 160 {
		t.Fatalf("BaseCharacterSpec canvas = %dx%d, want 128x160", spec.CanvasWidth, spec.CanvasHeight)
	}
	if PaperDollW != spec.CanvasWidth || PaperDollH != spec.CanvasHeight {
		t.Fatalf("PaperDoll %dx%d != CharacterSpec %dx%d", PaperDollW, PaperDollH, spec.CanvasWidth, spec.CanvasHeight)
	}
	if CanonicalSockets != spec.Sockets {
		t.Fatalf("CanonicalSockets %+v != CharacterSpec.Sockets %+v", CanonicalSockets, spec.Sockets)
	}

	// Verify base_model / body_pose renders directly at 128x160
	for _, dir := range []FacingDir{DirDown, DirUp, DirRight, DirLeft} {
		im := BaseMotionImage(MotionPose{Action: MotionIdle, Facing: dir, ScaleY: 1})
		if im.Bounds() != image.Rect(0, 0, spec.CanvasWidth, spec.CanvasHeight) {
			t.Fatalf("BaseMotionImage(dir=%v) bounds = %v, want %dx%d", dir, im.Bounds(), spec.CanvasWidth, spec.CanvasHeight)
		}
	}

	// Verify all embedded base*.png class sheets are unified at 128x160
	entries, err := assetsFS.ReadDir("assets/sprites/classes")
	if err != nil {
		t.Fatalf("readdir classes: %v", err)
	}
	baseCount := 0
	for _, ent := range entries {
		name := ent.Name()
		if ent.IsDir() || !strings.HasSuffix(name, ".png") {
			continue
		}
		if name != "base.png" && !strings.HasPrefix(name, "base_") {
			continue
		}
		raw, err := assetsFS.ReadFile("assets/sprites/classes/" + name)
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		im, _, err := image.Decode(bytes.NewReader(raw))
		if err != nil {
			t.Fatalf("decode %s: %v", name, err)
		}
		if im.Bounds().Dx() != spec.CanvasWidth || im.Bounds().Dy() != spec.CanvasHeight {
			t.Fatalf("classes/%s bounds = %v, want %dx%d", name, im.Bounds(), spec.CanvasWidth, spec.CanvasHeight)
		}
		baseCount++
	}
	if baseCount == 0 {
		t.Fatal("no embedded base*.png class sheets found")
	}

	// Verify generator and normalizer conform to CharacterSpec
	if sil := GenerateBodySilhouette("balanced", "F", "light"); sil.Bounds() != image.Rect(0, 0, spec.CanvasWidth, spec.CanvasHeight) {
		t.Fatalf("GenerateBodySilhouette bounds = %v, want %dx%d", sil.Bounds(), spec.CanvasWidth, spec.CanvasHeight)
	}
	if norm := NormalizeHumanSprite(image.NewNRGBA(image.Rect(0, 0, 54, 36)), spec); norm.Bounds() != image.Rect(0, 0, spec.CanvasWidth, spec.CanvasHeight) {
		t.Fatalf("NormalizeHumanSprite bounds = %v, want %dx%d", norm.Bounds(), spec.CanvasWidth, spec.CanvasHeight)
	}
}

func TestFourBodyTypesDistinctAndGrounded(t *testing.T) {
	measure := func(bt string) (topY, botY, width int) {
		spec := GetSpecForBodyType(bt)
		if spec.CanvasWidth != 128 || spec.CanvasHeight != 160 {
			t.Fatalf("%s canvas = %dx%d, want 128x160", bt, spec.CanvasWidth, spec.CanvasHeight)
		}
		im := BaseMotionImageForBody(MotionPose{Action: MotionIdle, Facing: DirDown, ScaleY: 1}, bt)
		if im.Bounds() != image.Rect(0, 0, 128, 160) {
			t.Fatalf("%s image bounds = %v, want 128x160", bt, im.Bounds())
		}
		if n := countOrphans(im); n != 0 {
			t.Fatalf("%s has %d orphan pixels", bt, n)
		}
		minX, maxX := 128, -1
		minY, maxY := 160, -1
		for y := 0; y < 160; y++ {
			for x := 0; x < 128; x++ {
				if im.NRGBAAt(x, y).A > 0 {
					minY = min(minY, y)
					maxY = max(maxY, y)
					if y >= spec.Sockets.NeckY+6 && y <= spec.Sockets.HipY {
						minX = min(minX, x)
						maxX = max(maxX, x)
					}
				}
			}
		}
		return minY, maxY, maxX - minX + 1
	}

	balTop, balBot, balW := measure("balanced")
	cmpTop, cmpBot, _ := measure("compact")
	brdTop, brdBot, brdW := measure("broad")
	talTop, talBot, talW := measure("tall")

	// All 4 body types stay grounded on the same floor line (within 2px)
	for name, bot := range map[string]int{"compact": cmpBot, "broad": brdBot, "tall": talBot} {
		if absPixel(bot-balBot) > 2 {
			t.Fatalf("%s foot baseline %d drifts from balanced %d", name, bot, balBot)
		}
	}
	// Height hierarchy: compact < balanced < tall (smaller topY = taller)
	if !(cmpTop > balTop && balTop > talTop) {
		t.Fatalf("expected compact(%d) > balanced(%d) > tall(%d) topY", cmpTop, balTop, talTop)
	}
	// Width hierarchy: broad > balanced > tall
	if !(brdW > balW && balW > talW) {
		t.Fatalf("expected broad(%d) > balanced(%d) > tall(%d) width", brdW, balW, talW)
	}
	_ = brdTop
}

func TestTenEquipmentSlotsAndMutualExclusion(t *testing.T) {
	if len(AllEquipmentSlots) != 10 {
		t.Fatalf("expected 10 canonical equipment slots, got %d", len(AllEquipmentSlots))
	}

	// FullBody <-> Top/Bottom mutual exclusion
	l := NewEquipmentLoadout()
	l.Equip(SlotTop, "knight_plate")
	l.Equip(SlotBottom, "knight_greaves")
	l.Equip(SlotFullBody, "mage_robe")
	if l.Get(SlotFullBody) != "mage_robe" || l.Get(SlotTop) != "" || l.Get(SlotBottom) != "" {
		t.Fatalf("FullBody must clear Top and Bottom: %+v", l.Slots)
	}
	l.Equip(SlotTop, "archer_tunic")
	if l.Get(SlotTop) != "archer_tunic" || l.Get(SlotFullBody) != "" {
		t.Fatalf("Top must clear FullBody: %+v", l.Slots)
	}

	// OneHandWeapon + Shield coexist; TwoHandWeapon <-> Shield mutually exclusive
	l.Equip(SlotOneHandWeapon, "knight_sword")
	l.Equip(SlotShield, "iron_shield")
	if l.Get(SlotOneHandWeapon) != "knight_sword" || l.Get(SlotShield) != "iron_shield" {
		t.Fatalf("OneHandWeapon and Shield must coexist: %+v", l.Slots)
	}
	l.Equip(SlotTwoHandWeapon, "mage_staff")
	if l.Get(SlotTwoHandWeapon) != "mage_staff" || l.Get(SlotShield) != "" {
		t.Fatalf("TwoHandWeapon must clear Shield: %+v", l.Slots)
	}
	l.Equip(SlotShield, "oak_buckler")
	if l.Get(SlotShield) != "oak_buckler" || l.Get(SlotTwoHandWeapon) != "" {
		t.Fatalf("Shield must clear TwoHandWeapon: %+v", l.Slots)
	}

	// Mage default outfit uses SlotFullBody
	mageSpec := DefaultClassAvatar("mage", "warm", "calm", "", "brown")
	mageLoadout := ResolveLoadoutFromAvatarSpec(mageSpec)
	if mageLoadout.Get(SlotFullBody) != "mage_robe" || mageLoadout.Get(SlotTop) != "" || mageLoadout.Get(SlotBottom) != "" {
		t.Fatalf("Mage default outfit must occupy SlotFullBody: %+v", mageLoadout.Slots)
	}

	// Cape Z-order: first (behind) in front/side, last (on top) in DirUp
	downOrder := SlotZOrder(DirDown)
	upOrder := SlotZOrder(DirUp)
	if downOrder[0] != SlotCape || upOrder[len(upOrder)-1] != SlotCape {
		t.Fatalf("unexpected Cape Z-order: down=%v up=%v", downOrder, upOrder)
	}
}

func TestBackViewHeadgearDomeCentered(t *testing.T) {
	spec := BaseCharacterSpec()
	checkParts(t, "head", func(id string, im image.Image) {
		if !strings.HasSuffix(id, "_up") && id != "iron_helm" {
			return
		}
		lo, hi := spec.CanvasWidth, -1
		for y := 0; y <= 52; y++ {
			for x := 0; x < spec.CanvasWidth; x++ {
				r, g, _, a := im.At(x, y).RGBA()
				if a < 32768 || strings.HasPrefix(id, "iron_helm") && (y < 28 || r > g*13/10) || id == "tricorn_hat_up" && y < 14 {
					continue
				}
				lo = min(lo, x)
				hi = max(hi, x)
			}
		}
		if hi < lo || math.Abs(float64(lo+hi)/2-float64(spec.CanvasWidth)/2) > 2 {
			t.Errorf("%s dome %d..%d", id, lo, hi)
		}
	})
}
func TestHatsNeverCoverEyes(t *testing.T) {
	spec := BaseCharacterSpec()
	fit := FittingOffsetsFor(spec, DirDown)
	checkParts(t, "head", func(id string, im image.Image) {
		w := LookupHeadWearable(id)
		if w.Mode != WearModeCap {
			return
		}
		if w.ClipHairAbove != LegacyWearableSockets.BrowLineY {
			t.Errorf("%s clipping = %d, want %d", id, w.ClipHairAbove, LegacyWearableSockets.BrowLineY)
		}
		// After fitting CapY onto the 2.7-head base body, hat brim must stay <= BrowLineY (48),
		// strictly above the eyes (y=55..64).
		for y := 0; y < spec.CanvasHeight; y++ {
			if y+fit.CapY <= spec.Sockets.BrowLineY {
				continue
			}
			for x := 0; x < spec.CanvasWidth; x++ {
				if _, _, _, a := im.At(x, y).RGBA(); a != 0 {
					t.Errorf("%s fitted pixel at y=%d (src %d + CapY %d) exceeds BrowLineY=%d", id, y+fit.CapY, y, fit.CapY, spec.Sockets.BrowLineY)
					return
				}
			}
		}
	})
}
func TestWeaponGripAlignedToHandSocket(t *testing.T) {
	spec := BaseCharacterSpec()
	if spec.Sockets.HandX != 82 || spec.Sockets.HandY != 112 {
		t.Fatal(spec.Sockets)
	}
	fit := FittingOffsetsFor(spec, DirDown)
	if LegacyWearableSockets.HandX+fit.WeaponX != spec.Sockets.HandX || LegacyWearableSockets.HandY+fit.WeaponY != spec.Sockets.HandY {
		t.Fatalf("weapon fitting (%d,%d)+(%d,%d) != Hand socket (%d,%d)",
			LegacyWearableSockets.HandX, LegacyWearableSockets.HandY, fit.WeaponX, fit.WeaponY, spec.Sockets.HandX, spec.Sockets.HandY)
	}
	checkParts(t, "weapon", func(id string, im image.Image) {
		if _, _, _, a := im.At(LegacyWearableSockets.HandX, LegacyWearableSockets.HandY).RGBA(); a < 32768 {
			t.Errorf("%s misses grip at (%d,%d)", id, LegacyWearableSockets.HandX, LegacyWearableSockets.HandY)
		}
	})
}
func TestCharacterScreensDefaultToFrontFacing(t *testing.T) {
	a := App{engine: &game.Engine{}, invPreviewDir: 2}
	a.openInventory()
	p := battlePose(MotionPose{Facing: DirUp, FacingLeft: true})
	if a.invPreviewFacingDir() != DirDown || creationPose().Facing != DirDown || p.Facing != DirRight || p.FacingLeft {
		t.Fatal("unexpected screen facing")
	}
}

func TestWalkTransformGroundedAndCycle(t *testing.T) {
	// 1. Mid-step should glide horizontally with real alternating walk1/walk2 frames and NO hopping (bob <= 0.85px)
	offX1, _, bob1, frame1, _ := computeWalkTransform(walkDuration/2, 0, 10, 1, 0, 3)
	if offX1 >= 0 || offX1 <= -24 {
		t.Fatalf("expected mid-step offX between (-24, 0), got %v", offX1)
	}
	if bob1 < 0 || bob1 > 0.85 {
		t.Fatalf("character must not hop like a jiangshi: bob=%v (want <= 0.85)", bob1)
	}
	if frame1 != 1 {
		t.Fatalf("expected walk1 frame (1) on even step, got %d", frame1)
	}

	_, _, _, frame2, _ := computeWalkTransform(walkDuration/2, 1, 10, 1, 0, 3)
	if frame2 != 3 {
		t.Fatalf("expected walk2 frame (3) on odd step, got %d", frame2)
	}

	// Late stride transitions smoothly through walk_mid passing frame (2)
	_, _, _, frameMid, _ := computeWalkTransform(1, 0, 10, 1, 0, 3)
	if frameMid != 2 {
		t.Fatalf("expected passing walk_mid frame (2) near end of stride, got %d", frameMid)
	}

	// 2. When stopped (moveTimer == 0), strictly grounded idle
	for tick := 0; tick < 120; tick += 7 {
		offX, offY, bob, frame, scaleY := computeWalkTransform(0, 1, tick, 1, 0, 3)
		if offX != 0 || offY != 0 || bob != 0 || frame != 0 {
			t.Fatalf("stopped character must be strictly grounded idle, got off=(%v,%v) bob=%v frame=%d", offX, offY, bob, frame)
		}
		if scaleY < 0.98 || scaleY > 1.02 {
			t.Fatalf("idle breathing scaleY out of gentle range: %v", scaleY)
		}
	}
}

func TestAllWalkAndMonsterMoveAssetsEmbedded(t *testing.T) {
	for _, cid := range []string{"knight", "archer", "merchant", "mage"} {
		for _, suffix := range []string{"", "_walk1", "_walk_mid", "_walk2", "_attack"} {
			p := fmt.Sprintf("assets/sprites/classes/%s%s.png", cid, suffix)
			raw, err := assetsFS.ReadFile(p)
			if err != nil || len(raw) == 0 {
				t.Fatalf("missing embedded class sprite %s: %v", p, err)
			}
		}
	}
	for _, mid := range []string{"slime", "wolf", "goblin", "rock_golem", "pirate", "sea_serpent", "skeleton", "dark_knight", "bandit"} {
		for _, suffix := range []string{"", "_move"} {
			p := fmt.Sprintf("assets/sprites/monsters/%s%s.png", mid, suffix)
			raw, err := assetsFS.ReadFile(p)
			if err != nil || len(raw) == 0 {
				t.Fatalf("missing embedded monster sprite %s: %v", p, err)
			}
		}
	}
}

func TestAudioSynthesisIntegrity(t *testing.T) {
	tracks := map[string][]byte{
		"bgm_town":       synthTownBGM(),
		"bgm_eisenberg":  synthEisenbergBGM(),
		"bgm_bruges":     synthBrugesBGM(),
		"bgm_winchester": synthWinchesterBGM(),
		"bgm_tavern":     synthTavernBGM(),
		"bgm_chapel":     synthChapelBGM(),
		"bgm_wilds":      synthWildsBGM(),
		"bgm_combat":     synthCombatBGM(),
		"step_stone_l":   synthFootstepSFX(true, false),
		"step_stone_r":   synthFootstepSFX(true, true),
		"step_grass_l":   synthFootstepSFX(false, false),
		"step_grass_r":   synthFootstepSFX(false, true),
		"click":          synthClickSFX(),
		"coin":           synthCoinSFX(),
		"eat":            synthEatSFX(),
		"attack":         synthAttackSFX(),
		"skill":          synthSkillSFX(),
		"hit":            synthHitSFX(),
		"victory":        synthVictorySFX(),
		"door":           synthDoorSFX(),
	}

	for name, pcm := range tracks {
		if len(pcm) == 0 || len(pcm)%4 != 0 {
			t.Fatalf("%s invalid 16-bit stereo PCM length: %d", name, len(pcm))
		}
		peak := 0
		for i := 0; i < len(pcm); i += 4 {
			sample := int(int16(binary.LittleEndian.Uint16(pcm[i : i+2])))
			a := int(math.Abs(float64(sample)))
			if a > peak {
				peak = a
			}
		}
		if peak < 1000 {
			t.Fatalf("%s appears silent or too quiet (peak=%d)", name, peak)
		}
	}

	if bytes.Equal(tracks["step_stone_l"], tracks["step_stone_r"]) {
		t.Fatalf("left and right cobblestone footsteps should have distinct pitch/timbre")
	}
	if bytes.Equal(tracks["step_stone_l"], tracks["step_grass_l"]) {
		t.Fatalf("stone and grass footsteps should have distinct acoustic profiles")
	}
}

func TestWeaponFXKindForAllClasses(t *testing.T) {
	want := map[string]string{
		"knight":   "sword",
		"archer":   "arrow",
		"merchant": "dagger",
		"mage":     "fireball",
	}
	for cid, w := range want {
		if got := weaponFXKind(cid); got != w {
			t.Fatalf("weaponFXKind(%q) = %q, want %q", cid, got, w)
		}
	}
}

func TestFirstFrameImmediateMotion(t *testing.T) {
	// On the exact frame a direction key is pressed, moveTimer is initialized to walkDuration-1
	// so the sprite and camera move immediately with zero 1-frame freeze.
	offX, _, _, frameIdx, _ := computeWalkTransform(walkDuration-1, 1, 10, 1, 0, 1.0)
	if offX <= -8.0 || offX >= 0.0 {
		t.Fatalf("expected immediate first-frame stride offset in (-8, 0), got %v", offX)
	}
	if frameIdx == 0 {
		t.Fatalf("expected active walk stride frame on first frame, got idle (0)")
	}
}

func TestArcherBowInteriorTransparent(t *testing.T) {
	for _, suffix := range []string{"", "_walk1", "_walk2"} {
		p := fmt.Sprintf("assets/sprites/classes/archer%s.png", suffix)
		raw, err := assetsFS.ReadFile(p)
		if err != nil {
			t.Fatalf("read %s: %v", p, err)
		}
		img, _, err := image.Decode(bytes.NewReader(raw))
		if err != nil {
			t.Fatalf("decode %s: %v", p, err)
		}
		b := img.Bounds()
		whiteOpaque := 0
		for y := 30; y <= 90 && y < b.Max.Y; y++ {
			for x := 66; x <= 80 && x < b.Max.X; x++ {
				r, g, bl, a := img.At(x, y).RGBA()
				r8, g8, b8, a8 := r>>8, g>>8, bl>>8, a>>8
				if a8 > 200 && r8 > 228 && g8 > 228 && b8 > 228 {
					whiteOpaque++
				}
			}
		}
		if whiteOpaque > 0 {
			t.Fatalf("%s still has %d opaque near-white pixels trapped inside bow interior", p, whiteOpaque)
		}
	}
}

func TestAllHDBuildingsPropsAndPortraitsEmbedded(t *testing.T) {
	checkSprite := func(path string, expectTransparentCorners bool) {
		raw, err := assetsFS.ReadFile(path)
		if err != nil || len(raw) == 0 {
			t.Fatalf("missing embedded HD asset %s: %v", path, err)
		}
		img, _, err := image.Decode(bytes.NewReader(raw))
		if err != nil {
			t.Fatalf("failed to decode %s: %v", path, err)
		}
		b := img.Bounds()
		if b.Dx() < 32 || b.Dy() < 32 {
			t.Fatalf("unexpected tiny bounds for %s: %v", path, b)
		}
		if expectTransparentCorners {
			_, _, _, a := img.At(0, 0).RGBA()
			if a != 0 {
				t.Fatalf("expected transparent top-left corner for %s, got alpha=%d", path, a>>8)
			}
		}
	}

	for _, id := range []string{"tavern", "cottage", "market", "smithy", "chapel", "dock_warehouse", "watchtower"} {
		checkSprite(fmt.Sprintf("assets/sprites/buildings/%s.png", id), true)
	}
	for _, id := range []string{
		"tree", "fountain", "well", "cart", "crates", "haystack", "chest", "campfire", "boulder", "ruin_pillar", "quest_board", "bench",
		"tavern_hearth", "tavern_bar", "tavern_table", "tavern_table_plain", "tavern_bed",
		"tavern_chair_down_back", "tavern_chair_down_front",
		"tavern_chair_up_back", "tavern_chair_up_front",
		"tavern_chair_side_back", "tavern_chair_side_front",
		"chapel_altar", "chapel_pew", "chapel_candelabra", "chapel_font", "chapel_pulpit",
	} {
		checkSprite(fmt.Sprintf("assets/sprites/props/%s.png", id), true)
	}
	for _, id := range []string{
		"tavern_interior", "npc_innkeeper", "npc_merchant", "npc_guildmaster", "npc_coachman", "npc_priest",
		"npc_miller", "npc_smith", "npc_captain", "npc_scholar",
	} {
		checkSprite(fmt.Sprintf("assets/sprites/portraits/%s.png", id), false)
	}

	icons := LoadWindowIcons()
	if len(icons) == 0 {
		t.Fatalf("expected embedded window icon from LoadWindowIcons()")
	}
}

func TestPaperDollAndMotionController(t *testing.T) {
	var ctrl MotionController = NewHumanoidMotion(0)
	ctrl.Trigger(MotionWalk, 1, 0)
	pose := ctrl.Pose(5)
	if pose.Frame == "idle" {
		t.Fatalf("expected active walk frame after MotionWalk trigger, got idle")
	}
	ctrl.Trigger(MotionTalk, 0, 0)
	ctrl.Update()
	talkPose := ctrl.Pose(10)
	if talkPose.Frame != "idle" {
		t.Fatalf("expected idle base frame during MotionTalk nod, got %s", talkPose.Frame)
	}

	var mCtrl MotionController = &MonsterMotion{}
	mCtrl.Trigger(MotionWalk, -1, 0)
	mPose := mCtrl.Pose(1)
	if !mPose.FacingLeft || mPose.Frame != "move" {
		t.Fatalf("expected MonsterMotion walk left with move frame, got %+v", mPose)
	}

	// Verify all 4 NPC definitions carry valid Paper-Doll specs and fallback HD assets decode cleanly
	cat, err := data.LoadCatalog()
	if err != nil {
		t.Fatalf("load catalog: %v", err)
	}
	for _, npc := range cat.NPCs {
		if npc.Avatar.Outfit == "" || npc.Avatar.Head == "" || npc.Avatar.Face == "" {
			t.Fatalf("NPC %s missing modular AvatarSpec parts: %+v", npc.ID, npc.Avatar)
		}
	}
}

func TestZeroBlackOrSemiAlphaArtifactsOnAllSprites(t *testing.T) {
	dirs := []string{
		"assets/sprites/classes", "assets/sprites/monsters", "assets/sprites/buildings", "assets/sprites/props",
		"assets/sprites/paperdoll/body", "assets/sprites/paperdoll/face", "assets/sprites/paperdoll/head",
		"assets/sprites/paperdoll/outfit", "assets/sprites/paperdoll/weapon",
	}
	for _, dir := range dirs {
		entries, err := assetsFS.ReadDir(strings.TrimSuffix(dir, "/"))
		if err != nil {
			t.Fatalf("readdir %s: %v", dir, err)
		}
		for _, ent := range entries {
			if ent.IsDir() {
				continue
			}
			p := dir + "/" + ent.Name()
			raw, err := assetsFS.ReadFile(p)
			if err != nil {
				t.Fatalf("read %s: %v", p, err)
			}
			img, _, err := image.Decode(bytes.NewReader(raw))
			if err != nil {
				t.Fatalf("decode %s: %v", p, err)
			}
			b := img.Bounds()
			semi, harshBlack := 0, 0
			for y := b.Min.Y; y < b.Max.Y; y++ {
				for x := b.Min.X; x < b.Max.X; x++ {
					r, g, bl, a := img.At(x, y).RGBA()
					a8 := a >> 8
					if a8 == 0 {
						continue
					}
					if a8 < 250 {
						semi++
						continue
					}
					if (r>>8) < 26 && (g>>8) < 26 && (bl>>8) < 26 {
						harshBlack++
					}
				}
			}
			if semi > 0 {
				t.Fatalf("%s has %d semi-transparent halo pixels", p, semi)
			}
			if harshBlack > 0 {
				t.Fatalf("%s has %d harsh pure-black pixels (should use warm dark brown #231B17)", p, harshBlack)
			}
		}
	}
}

func TestAllPaperDollPNGPartsEmbedded(t *testing.T) {
	expected := map[string][]string{
		"body":   {"base_idle", "base_walk1", "base_walk_mid", "base_walk2", "base_idle_down", "base_walk1_down", "base_walk_mid_down", "base_walk2_down", "base_attack"},
		"face":   {"calm", "determined", "cheerful", "white_beard", "brown_beard", "spectacles", "mustache"},
		"head":   {"short_cut", "short_brown", "long_wave", "ponytail", "straw_hat", "iron_helm", "ranger_hood", "tricorn_hat", "wizard_hat", "scholar_cap", "bishop_mitre"},
		"outfit": {"knight_plate", "archer_tunic", "merchant_coat", "mage_robe", "miller_tunic", "smith_apron", "captain_coat", "scholar_robe"},
		"weapon": {"knight_sword", "archer_bow", "merchant_dagger", "mage_staff", "wheat_sack", "forge_hammer", "spyglass", "tome", "grip"},
	}
	for sub, names := range expected {
		for _, id := range names {
			p := fmt.Sprintf("assets/sprites/paperdoll/%s/%s.png", sub, id)
			raw, err := assetsFS.ReadFile(p)
			if err != nil || len(raw) == 0 {
				t.Fatalf("missing embedded HD paperdoll part %s: %v", p, err)
			}
			im, _, err := image.Decode(bytes.NewReader(raw))
			if err != nil {
				t.Fatalf("decode %s: %v", p, err)
			}
			if im.Bounds().Dx() != PaperDollW || im.Bounds().Dy() != PaperDollH {
				t.Fatalf("paperdoll part %s bounds = %v, want %dx%d", p, im.Bounds(), PaperDollW, PaperDollH)
			}
		}
	}
}

func TestMotionClipsAndAllClassPaperDolls(t *testing.T) {
	reg := DefaultMotionRegistry()
	for _, st := range []MotionState{MotionIdle, MotionWalk, MotionAttack, MotionTalk, MotionHurt} {
		clip := reg.Get(st)
		if clip.Duration() <= 0 || clip.Name() == "" {
			t.Fatalf("invalid MotionClip for state %v", st)
		}
		rig := clip.Evaluate(0.5, 0)
		if rig.ScaleY != 1.0 {
			t.Fatalf("MotionClip %s ScaleY = %v, want 1.0 (no rubbery stretching)", clip.Name(), rig.ScaleY)
		}
		if st == MotionWalk && rig.LeftLeg.DX == 0 && rig.RightLeg.DX == 0 {
			t.Fatalf("expected WalkClip to articulate legs at mid-stride")
		}
		if st == MotionAttack && rig.Weapon.DX == 0 {
			t.Fatalf("expected AttackClip to swing weapon")
		}
	}

	for _, cid := range []string{"knight", "merchant", "archer", "mage"} {
		spec := DefaultClassAvatar(cid, "warm", "determined", "", "brown")
		if spec.Outfit == "" || spec.Weapon == "" {
			t.Fatalf("DefaultClassAvatar(%s) incomplete: %+v", cid, spec)
		}
		for _, frame := range []string{"idle", "walk1", "walk_mid", "walk2", "attack"} {
			im, err := DecodeFallbackClassRGBA(cid, frame)
			if err != nil {
				t.Fatalf("DecodeFallbackClassRGBA(%s, %s): %v", cid, frame, err)
			}
			if im.Bounds().Dx() < 128 || im.Bounds().Dy() < 160 {
				t.Fatalf("expected HD >=128x160 sprite for %s %s, got %v", cid, frame, im.Bounds())
			}
		}
	}
}

func TestZeroWhiteGrayEdgeFringeOnAllSprites(t *testing.T) {
	dirs := []string{
		"assets/sprites/classes",
		"assets/sprites/monsters",
		"assets/sprites/buildings",
		"assets/sprites/props",
		"assets/sprites/paperdoll/body",
		"assets/sprites/paperdoll/face",
		"assets/sprites/paperdoll/head",
		"assets/sprites/paperdoll/outfit",
	}
	for _, dir := range dirs {
		entries, err := assetsFS.ReadDir(strings.TrimSuffix(dir, "/"))
		if err != nil {
			t.Fatalf("ReadDir %s: %v", dir, err)
		}
		for _, ent := range entries {
			name := ent.Name()
			if ent.IsDir() || len(name) <= 4 || name[len(name)-4:] != ".png" || name == "white_beard.png" {
				continue
			}
			p := dir + "/" + name
			raw, err := assetsFS.ReadFile(p)
			if err != nil {
				t.Fatalf("ReadFile %s: %v", p, err)
			}
			im, _, err := image.Decode(bytes.NewReader(raw))
			if err != nil {
				t.Fatalf("Decode %s: %v", p, err)
			}
			b := im.Bounds()
			fringe := 0
			for y := b.Min.Y; y < b.Max.Y; y++ {
				for x := b.Min.X; x < b.Max.X; x++ {
					r16, g16, b16, a16 := im.At(x, y).RGBA()
					if a16>>8 != 255 {
						continue
					}
					r, g, bl := int(r16>>8), int(g16>>8), int(b16>>8)
					mx := max(r, max(g, bl))
					mn := min(r, min(g, bl))
					if r >= 185 && g >= 185 && bl >= 185 && mx-mn <= 28 {
						touchT := false
						for _, d := range [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
							nx, ny := x+d[0], y+d[1]
							if nx >= b.Min.X && nx < b.Max.X && ny >= b.Min.Y && ny < b.Max.Y {
								_, _, _, na := im.At(nx, ny).RGBA()
								if na>>8 == 0 {
									touchT = true
									break
								}
							}
						}
						if touchT {
							fringe++
						}
					}
				}
			}
			if fringe > 0 {
				t.Errorf("%s has %d outer pale white/gray matting fringe pixels", p, fringe)
			}
		}
	}
}

func TestWearableEngineRulesAnd4DirFacing(t *testing.T) {
	helm := LookupHeadWearable("iron_helm")
	if helm.Mode != WearModeFullHelm || !helm.HideHeadBase || !helm.HideHair {
		t.Fatalf("iron_helm must use WearModeFullHelm with HideHeadBase & HideHair, got %+v", helm)
	}
	hat := LookupHeadWearable("wizard_hat")
	if hat.Mode != WearModeCap || hat.ClipHairAbove != LegacyWearableSockets.BrowLineY {
		t.Fatalf("wizard_hat must use WearModeCap clipping at LegacyWearableSockets.BrowLineY, got %+v", hat)
	}
	plate := LookupOutfitWearable("knight_plate")
	if !plate.HideUnderwear {
		t.Fatalf("knight_plate must mask mannequin underwear torso")
	}

	// Verify 4-directional facing transitions on HumanoidMotion
	hm := NewHumanoidMotion(0)
	hm.Trigger(MotionWalk, 0, -1)
	if hm.Facing() != DirUp {
		t.Fatalf("walking up should set DirUp, got %v", hm.Facing())
	}
	hm.Trigger(MotionWalk, 0, 1)
	if hm.Facing() != DirDown {
		t.Fatalf("walking down should set DirDown, got %v", hm.Facing())
	}
	hm.Trigger(MotionWalk, -1, 0)
	if hm.Facing() != DirLeft || !hm.FacingLeft() {
		t.Fatalf("walking left should set DirLeft, got %v", hm.Facing())
	}
	hm.Trigger(MotionWalk, 1, 0)
	if hm.Facing() != DirRight || hm.FacingLeft() {
		t.Fatalf("walking right should set DirRight, got %v", hm.Facing())
	}

	// Verify directional _up / _down / back assets are embedded
	for _, p := range []string{
		"assets/sprites/paperdoll/body/base_idle_up.png",
		"assets/sprites/paperdoll/body/base_walk1_up.png",
		"assets/sprites/paperdoll/body/base_walk2_up.png",
		"assets/sprites/paperdoll/outfit/knight_plate_down.png",
		"assets/sprites/paperdoll/outfit/knight_plate_up.png",
		"assets/sprites/paperdoll/head/iron_helm_up.png",
		"assets/sprites/paperdoll/head/wizard_hat_up.png",
		"assets/sprites/paperdoll/head/bishop_mitre.png",
		"assets/sprites/paperdoll/head/bishop_mitre_up.png",
		"assets/sprites/paperdoll/back/knight_cape.png",
		"assets/sprites/paperdoll/back/knight_cape_up.png",
		"assets/sprites/paperdoll/back/traveler_pack_up.png",
		"assets/sprites/paperdoll/back/merchant_pack_up.png",
	} {
		raw, err := assetsFS.ReadFile(p)
		if err != nil || len(raw) == 0 {
			t.Fatalf("missing embedded directional/back wearable asset %s: %v", p, err)
		}
	}
}

func TestAllHD32x32TilesEmbedded(t *testing.T) {
	for _, tid := range []string{
		"grass", "grass_flower", "cobble", "plaza",
		"wall", "cliff", "stairs", "water1",
		"water2", "bridge", "wheat", "cave_floor",
		"cave_wall", "tavern_floor", "chapel_floor", "dirt_path",
	} {
		p := fmt.Sprintf("assets/tiles/%s.png", tid)
		raw, err := assetsFS.ReadFile(p)
		if err != nil || len(raw) == 0 {
			t.Fatalf("missing embedded HD tile %s: %v", p, err)
		}
		im, _, err := image.Decode(bytes.NewReader(raw))
		if err != nil {
			t.Fatalf("decode tile %s: %v", p, err)
		}
		if im.Bounds().Dx() != HDTilePx || im.Bounds().Dy() != HDTilePx {
			t.Fatalf("tile %s bounds = %v, want %dx%d", p, im.Bounds(), HDTilePx, HDTilePx)
		}
	}
}
