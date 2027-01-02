package gfx

import (
	"bytes"
	"image"
	"testing"

	"github.com/silverogic/consolord/internal/data"
)

func TestNpcP2RolesRenderBodyMatrixAndBaldVariants(t *testing.T) {
	roles := []string{"blacksmith", "merchant", "priest", "town_guard", "villager", "farmer", "noble", "fisher", "beggar"}
	dirs := []FacingDir{DirDown, DirRight, DirUp, DirLeft}
	for _, role := range roles {
		preset, ok := data.LookupNpcPreset(role)
		if !ok {
			t.Fatalf("role preset %q missing", role)
		}
		spec := data.NpcSpec{ID: "p2_" + role, CityID: "alderbury", RoleKey: role}
		resolved, err := data.ResolveNpcSpec(spec)
		if err != nil {
			t.Fatalf("resolve %s: %v", role, err)
		}
		if resolved.Avatar.Outfit != preset.Avatar.Outfit {
			t.Errorf("%s preset outfit changed: %q vs %q", role, resolved.Avatar.Outfit, preset.Avatar.Outfit)
		}
		// Seed/city variation stays deterministic and keeps the role's outfit
		// and signature weapon fixed.
		other := spec
		other.CityID = "winchester"
		other.Seed = 987654321
		r2, err := data.ResolveNpcSpec(other)
		if err != nil {
			t.Fatalf("resolve %s alt: %v", role, err)
		}
		if r2.Avatar.Outfit != resolved.Avatar.Outfit || r2.Avatar.Weapon != resolved.Avatar.Weapon {
			t.Errorf("%s fixed role fields varied by seed/city: %+v vs %+v", role, resolved.Avatar, r2.Avatar)
		}
		for _, body := range []string{"balanced", "compact", "broad", "tall"} {
			av := resolved.Avatar
			av.BodyType = body
			for _, dir := range dirs {
				pose := MotionPose{Action: MotionIdle, Frame: "idle", Facing: dir, ScaleY: 1}
				im, err := RenderAvatarCPU(av, pose, 1)
				if err != nil {
					t.Fatalf("%s/%s/%v: %v", role, body, dir, err)
				}
				if im.Bounds() != image.Rect(0, 0, 128, 160) {
					t.Fatalf("%s/%s/%v bounds = %v", role, body, dir, im.Bounds())
				}
				if n := countOpaque(im); n < 1200 {
					t.Errorf("%s/%s/%v too sparse: %d", role, body, dir, n)
				}
				if again, _ := RenderAvatarCPU(av, pose, 1); !bytes.Equal(im.Pix, again.Pix) {
					t.Errorf("%s/%s/%v non-deterministic render", role, body, dir)
				}
			}
		}
		// Owner rule: every role has a visible bald cut (no hair, no headgear,
		// no beard) distinct from its normal appearance.
		normal, _ := RenderAvatarCPU(resolved.Avatar, MotionPose{Action: MotionIdle, Frame: "idle", Facing: DirDown, ScaleY: 1}, 1)
		bald := resolved.Avatar
		bald.HairStyle = "bald"
		bald.Head = "bald"
		bald.Headgear = "none"
		bald.Beard = "none"
		bald.BeardColor = ""
		bIm, err := RenderAvatarCPU(bald, MotionPose{Action: MotionIdle, Frame: "idle", Facing: DirDown, ScaleY: 1}, 1)
		if err != nil {
			t.Fatalf("%s bald: %v", role, err)
		}
		if countOpaque(bIm) < 1200 {
			t.Errorf("%s bald too sparse: %d", role, countOpaque(bIm))
		}
		if bytes.Equal(normal.Pix, bIm.Pix) {
			t.Errorf("%s bald render identical to normal preset", role)
		}
	}
}

func TestNpcP2IdleAnimHookDeterministic(t *testing.T) {
	spec := data.NpcSpec{ID: "anim_hammer", CityID: "eisenberg", RoleKey: "blacksmith", IdleAnim: "hammer", Facing: "down"}
	sysA, sysB := newNpcSystem(), newNpcSystem()
	sawAttackA, sawAttackB := false, false
	for tick := 0; tick < 240; tick++ {
		sysA.update()
		sysB.update()
		pA := sysA.explorePose(spec, 10, 10, 30, 30, tick)
		pB := sysB.explorePose(spec, 10, 10, 30, 30, tick)
		if pA != pB {
			t.Fatalf("idle anim pose non-deterministic at tick %d: %+v vs %+v", tick, pA, pB)
		}
		if pA.Action == MotionAttack {
			sawAttackA = true
		}
		if pB.Action == MotionAttack {
			sawAttackB = true
		}
	}
	if !sawAttackA || !sawAttackB {
		t.Fatal("IdleAnim=hammer never triggered MotionAttack within 240 ticks")
	}
	// Empty/guard IdleAnim stay idle.
	guard := data.NpcSpec{ID: "anim_guard", CityID: "alderbury", RoleKey: "town_guard", IdleAnim: "guard", Facing: "right"}
	sysC := newNpcSystem()
	for tick := 0; tick < 240; tick++ {
		sysC.update()
		if p := sysC.explorePose(guard, 10, 10, 30, 30, tick); p.Action != MotionIdle {
			t.Fatalf("IdleAnim=guard unexpectedly changed action at tick %d: %+v", tick, p)
		}
	}
}
