package gfx

import (
	"image"
	"testing"
)

// WP-7: the four directional attack key poses share one aligned phase table.
func TestWP7AttackKeyTableAligned(t *testing.T) {
	if AttackKeyCount != 4 {
		t.Fatalf("AttackKeyCount = %d, want 4", AttackKeyCount)
	}
	prev := -1
	for k, ph := range AttackKeyPhases {
		if ph <= prev || ph < 0 || ph > 1000 {
			t.Fatalf("key phase %d = %d not strictly ordered in [0,1000]", k, ph)
		}
		prev = ph
		if AttackKeyName(k) == "" {
			t.Fatalf("missing key name for %d", k)
		}
	}
	cases := map[int]int{
		0:    int(AttackKeyWindup),
		240:  int(AttackKeyWindup),
		354:  int(AttackKeyWindup),
		355:  int(AttackKeyStrike),
		470:  int(AttackKeyStrike),
		534:  int(AttackKeyStrike),
		535:  int(AttackKeyFollow),
		600:  int(AttackKeyFollow),
		709:  int(AttackKeyFollow),
		710:  int(AttackKeyRecover),
		820:  int(AttackKeyRecover),
		1000: int(AttackKeyRecover),
	}
	for phase, want := range cases {
		if got := AttackKeyIndexAtPhase(phase); got != want {
			t.Fatalf("phase %d -> key %d, want %d", phase, got, want)
		}
	}
	clip := AttackClip{}
	if clip.Duration() != AttackDurationTicks || AttackDurationTicks != 20 {
		t.Fatalf("attack clip must stay 20 ticks for FX/lunge sync")
	}
}

// WP-7: every direction and body type renders the 4 keys and consecutive
// keys are visually distinct (guards against the old frames 2/3 duplicate).
func TestWP7AttackKeyPosesDistinctAndMatrixRenders(t *testing.T) {
	dirs := []FacingDir{DirDown, DirRight, DirUp, DirLeft}
	bodyTypes := []string{"balanced", "compact", "broad", "tall"}
	knight := DefaultClassAvatar("knight", "warm", "determined", "", "brown")

	diff := func(a, b *image.NRGBA) int {
		n := 0
		for i := 0; i < len(a.Pix); i += 4 {
			if a.Pix[i] != b.Pix[i] || a.Pix[i+1] != b.Pix[i+1] || a.Pix[i+2] != b.Pix[i+2] || a.Pix[i+3] != b.Pix[i+3] {
				n++
			}
		}
		return n
	}

	for _, bt := range bodyTypes {
		spec := knight
		spec.BodyType = bt
		for _, dir := range dirs {
			var frames [4]*image.NRGBA
			for k := 0; k < 4; k++ {
				pose := AttackPoseAt(dir, AttackKeyPhase(k))
				im, err := RenderAvatarCPU(spec, pose, 2)
				if err != nil {
					t.Fatalf("%s dir %d key %d: %v", bt, dir, k, err)
				}
				if im.Bounds() != image.Rect(0, 0, PaperDollW, PaperDollH) {
					t.Fatalf("%s key %d bounds %v", bt, k, im.Bounds())
				}
				frames[k] = im
			}
			for k := 1; k < 4; k++ {
				if d := diff(frames[k-1], frames[k]); d < 120 {
					t.Fatalf("%s dir %d key %d->%d differ by only %d px", bt, dir, k-1, k, d)
				}
			}
			// Each key must read as an attack, not as the idle guard.
			idle, err := RenderAvatarCPU(spec, MotionPose{Action: MotionIdle, Frame: "idle", Facing: dir, ScaleY: 1}, 2)
			if err != nil {
				t.Fatal(err)
			}
			for k := 0; k < 4; k++ {
				if d := diff(idle, frames[k]); d < 120 {
					t.Fatalf("%s dir %d key %d too close to idle (%d px)", bt, dir, k, d)
				}
			}
		}
	}

	// Bald procedural body keys stay distinct per direction as well.
	for _, dir := range dirs {
		var prev *image.NRGBA
		for k := 0; k < 4; k++ {
			im := BaseMotionImageForBody(AttackPoseAt(dir, AttackKeyPhase(k)), "balanced")
			if prev != nil {
				if d := diff(prev, im); d < 120 {
					t.Fatalf("bald dir %d key %d duplicate (%d px)", dir, k, d)
				}
			}
			prev = im
		}
	}
}

// WP-7: melee weapons track the fist inside the canvas and thrust forward;
// ranged/caster implements keep their authored static presentation.
func TestWP7WeaponRigProfiles(t *testing.T) {
	if !weaponIsSwing("knight_sword") || !weaponIsSwing("merchant_dagger") || !weaponIsSwing("forge_hammer") {
		t.Fatal("melee weapons must use the swing rig")
	}
	if weaponIsSwing("archer_bow") || weaponIsSwing("mage_staff") || weaponIsSwing("tome") {
		t.Fatal("ranged/caster items must keep the static rig")
	}
	spec := BaseCharacterSpec()
	for _, dir := range []FacingDir{DirDown, DirRight, DirUp} {
		for ph := 0; ph <= 1000; ph += 100 {
			gx, gy := attackWeaponGrip(float64(ph)/1000, spec, dir)
			if gx < 0 || gx >= PaperDollW || gy < 0 || gy >= PaperDollH {
				t.Fatalf("grip out of canvas dir %d phase %d: %d,%d", dir, ph, gx, gy)
			}
			if sc := AttackWeaponScaleAt(float64(ph)/1000, dir); sc < 0.7 || sc > 1.01 {
				t.Fatalf("weapon scale %.2f out of range", sc)
			}
		}
	}
	restX, _ := attackWeaponGrip(0, spec, DirRight)
	strikeX, _ := attackWeaponGrip(float64(AttackKeyPhases[1])/1000, spec, DirRight)
	if strikeX <= restX {
		t.Fatalf("side strike grip x=%d should advance past rest x=%d", strikeX, restX)
	}
}

// WP-7: the added hurt full-body recoil and talk nod actually move the body.
func TestWP7HurtAndTalkBodyReactions(t *testing.T) {
	hurt := solveBody(MotionHurt, 0.5)
	if hurt.tilt >= -0.1 {
		t.Fatalf("hurt should lean back, tilt=%.3f", hurt.tilt)
	}
	talkA := solveBody(MotionTalk, 0.0)
	talkB := solveBody(MotionTalk, 0.25)
	if talkA.head == talkB.head {
		t.Fatal("talk nod should move the head joint")
	}
}

// WP-7: all four playable class attack key poses render without error.
func TestWP7AllClassesAttackRender(t *testing.T) {
	for _, cls := range []string{"knight", "archer", "merchant", "mage"} {
		spec := DefaultClassAvatar(cls, "warm", "determined", "", "brown")
		if spec.Weapon == "" {
			t.Fatalf("class %s missing weapon", cls)
		}
		for k := 0; k < 4; k++ {
			if _, err := RenderAvatarCPU(spec, AttackPoseAt(DirRight, AttackKeyPhase(k)), 2); err != nil {
				t.Fatalf("%s key %d: %v", cls, k, err)
			}
		}
	}
}
