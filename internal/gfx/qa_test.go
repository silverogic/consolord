package gfx

import (
	"bytes"
	"encoding/binary"
	"math"
	"testing"
)

func TestWalkTransformGroundedAndSmooth(t *testing.T) {
	// 1. Mid-step should glide smoothly, lift in a parabolic arc, and alternate stride tilt
	offX1, _, bob1, tilt1, scaleY1 := computeWalkTransform(walkDuration/2, 0, 10, 1, 0, 3)
	if offX1 >= 0 || offX1 <= -24 {
		t.Fatalf("expected mid-step offX between (-24, 0), got %v", offX1)
	}
	if bob1 <= 0 || bob1 > 4.6 {
		t.Fatalf("expected positive parabolic bob <= 4.6, got %v", bob1)
	}
	if scaleY1 <= 1.0 {
		t.Fatalf("expected slight upward stretch during stride, got %v", scaleY1)
	}

	_, _, _, tilt2, _ := computeWalkTransform(walkDuration/2, 1, 10, 1, 0, 3)
	if tilt1*tilt2 >= 0 {
		t.Fatalf("expected alternating left/right stride tilt signs, got %v and %v", tilt1, tilt2)
	}

	// 2. When stopped (moveTimer == 0), character must be strictly grounded (zero mid-air freeze)
	for tick := 0; tick < 120; tick += 7 {
		offX, offY, bob, tilt, scaleY := computeWalkTransform(0, 1, tick, 1, 0, 3)
		if offX != 0 || offY != 0 || bob != 0 || tilt != 0 {
			t.Fatalf("stopped character must be strictly grounded, got off=(%v,%v) bob=%v tilt=%v", offX, offY, bob, tilt)
		}
		if scaleY < 0.98 || scaleY > 1.02 {
			t.Fatalf("idle breathing scaleY out of gentle range: %v", scaleY)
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
