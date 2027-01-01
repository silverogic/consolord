package gfx

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	_ "image/png"
	"math"
	"testing"
)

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
		"bgm_town":     synthTownBGM(),
		"bgm_wilds":    synthWildsBGM(),
		"bgm_combat":   synthCombatBGM(),
		"step_stone_l": synthFootstepSFX(true, false),
		"step_stone_r": synthFootstepSFX(true, true),
		"step_grass_l": synthFootstepSFX(false, false),
		"step_grass_r": synthFootstepSFX(false, true),
		"click":        synthClickSFX(),
		"coin":         synthCoinSFX(),
		"eat":          synthEatSFX(),
		"attack":       synthAttackSFX(),
		"skill":        synthSkillSFX(),
		"hit":          synthHitSFX(),
		"victory":      synthVictorySFX(),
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
		"tree", "fountain", "well", "cart", "crates", "haystack", "chest", "campfire", "boulder", "ruin_pillar", "quest_board",
		"tavern_hearth", "tavern_bar", "tavern_table", "tavern_bed",
		"chapel_altar", "chapel_pew", "chapel_candelabra", "chapel_font",
	} {
		checkSprite(fmt.Sprintf("assets/sprites/props/%s.png", id), true)
	}
	for _, id := range []string{"tavern_interior", "npc_innkeeper", "npc_merchant", "npc_guildmaster", "npc_coachman", "npc_priest"} {
		checkSprite(fmt.Sprintf("assets/sprites/portraits/%s.png", id), false)
	}
}
