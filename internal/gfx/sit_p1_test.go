package gfx

import (
	"image"
	"testing"

	"github.com/silverogic/consolord/internal/data"
	"github.com/silverogic/consolord/internal/game"
)

func TestDrawSortLessLayerTieBreak(t *testing.T) {
	// Same groundY: back (-1) < actor (0) < front (+1).
	if !drawSortLess(100, -1, 100, 0) || !drawSortLess(100, 0, 100, 1) || !drawSortLess(100, -1, 100, 1) {
		t.Fatal("layer order at equal groundY is wrong")
	}
	if drawSortLess(100, 1, 100, 0) || drawSortLess(100, 0, 100, -1) {
		t.Fatal("layer order reversed at equal groundY")
	}
	// Depth always wins over layer.
	if !drawSortLess(99, 1, 100, -1) {
		t.Fatal("lower groundY must draw before higher groundY regardless of layer")
	}
	if drawSortLess(101, -1, 100, 1) {
		t.Fatal("higher groundY must draw after lower groundY regardless of layer")
	}
}

func TestChairPairLayeringFromSeats(t *testing.T) {
	tm := interiorTestMap(game.TavernInteriorRows())
	seats := game.SeatsForMap(tm, game.ZoneTavern)
	props := InteriorProps(tm, game.ZoneTavern)
	bySeat := map[string][]InteriorProp{}
	for _, p := range props {
		if p.SeatID != "" {
			bySeat[p.SeatID] = append(bySeat[p.SeatID], p)
		}
	}
	if len(seats) != 20 {
		t.Fatalf("seats = %d, want 20", len(seats))
	}
	for _, s := range seats {
		pair := bySeat[s.ID]
		if len(pair) != 2 {
			t.Fatalf("seat %s emits %d chair layers, want 2", s.ID, len(pair))
		}
		back, front := pair[0], pair[1]
		if back.Layer != -1 || front.Layer != 1 {
			t.Fatalf("seat %s layers = %d/%d, want -1/+1", s.ID, back.Layer, front.Layer)
		}
		if back.FootX != s.FootX || back.FootY != s.FootY || front.FootX != s.FootX || front.FootY != s.FootY {
			t.Fatalf("seat %s chair layers do not share seat foot anchor", s.ID)
		}
		if back.Flip != s.Flip || front.Flip != s.Flip || back.TargetH != 32 || front.TargetH != 32 {
			t.Fatalf("seat %s flip/target mismatch: %+v / %+v", s.ID, back, front)
		}
		wantBack := "tavern_chair_" + s.Variant + "_back"
		wantFront := "tavern_chair_" + s.Variant + "_front"
		if back.ID != wantBack || front.ID != wantFront {
			t.Fatalf("seat %s props = %s/%s, want %s/%s", s.ID, back.ID, front.ID, wantBack, wantFront)
		}
	}
	// Seated player must draw between chair back and front at the same baseline.
	seatFootY := seats[0].FootY
	if !drawSortLess(seatFootY, -1, seatFootY, 0) || !drawSortLess(seatFootY, 0, seatFootY, 1) {
		t.Fatal("chair back/player/front layer order broken")
	}
}

func TestMotionSitTimeline(t *testing.T) {
	hm := NewHumanoidMotion(0)
	hm.SetFacing(DirLeft)
	hm.Trigger(MotionSit, 0, 0)
	if hm.State != MotionSit {
		t.Fatalf("state after Trigger(MotionSit) = %v", hm.State)
	}
	p0 := hm.Pose(0)
	if p0.Action != MotionSit || p0.Frame != "sit" || p0.Facing != DirLeft || !p0.FacingLeft {
		t.Fatalf("initial sit pose = %+v", p0)
	}
	if p0.Sit > 0.05 {
		t.Fatalf("sit blend should start near 0, got %v", p0.Sit)
	}
	// Enter transition: 6 frames, then seated idle loop stays in MotionSit.
	for i := 0; i < sitDownFrames; i++ {
		hm.Update()
	}
	if hm.State != MotionSit {
		t.Fatalf("Update auto-reset MotionSit to %v after %d ticks", hm.State, sitDownFrames)
	}
	seated := hm.Pose(sitDownFrames)
	if seated.Action != MotionSit || seated.Frame != "sit" || seated.Sit != 1 {
		t.Fatalf("fully seated pose = %+v", seated)
	}
	if seated.Facing != DirLeft || !seated.FacingLeft {
		t.Fatalf("seated facing not preserved: %+v", seated)
	}
	for i := 0; i < 240; i++ {
		hm.Update()
	}
	if hm.State != MotionSit || hm.Timer != 0 {
		t.Fatalf("MotionSit must persist in idle loop; state=%v timer=%d", hm.State, hm.Timer)
	}
	// 120-tick breathing loop: phases differ over the cycle, and blink happens.
	a := hm.Pose(0)
	b := hm.Pose(30)
	if a.Phase == b.Phase {
		t.Fatalf("seated idle breathing phase did not advance: %d vs %d", a.Phase, b.Phase)
	}
	blink := false
	for tick := 0; tick < 200; tick++ {
		if hm.Pose(tick).Rig.Blink {
			blink = true
			break
		}
	}
	if !blink {
		t.Fatal("seated idle loop never blinks")
	}
	// Stand transition: 6 frames then Idle, seated blend decreases to 0.
	hm.Trigger(MotionStand, 0, 0)
	st0 := hm.Pose(0)
	if st0.Action != MotionStand || st0.Sit < 0.99 {
		t.Fatalf("stand start pose = %+v", st0)
	}
	hm.Update()
	hm.Update()
	hm.Update()
	stMid := hm.Pose(3)
	if stMid.Action != MotionStand || stMid.Sit <= 0 || stMid.Sit >= 1 {
		t.Fatalf("stand mid pose = %+v", stMid)
	}
	hm.Update()
	hm.Update()
	hm.Update()
	if hm.State != MotionIdle {
		t.Fatalf("state after stand transition = %v, want Idle", hm.State)
	}
	idle := hm.Pose(10)
	if idle.Action != MotionIdle || idle.Frame != "idle" || idle.Sit != 0 {
		t.Fatalf("pose after stand = %+v", idle)
	}
}

func TestSitIdleBreathingRenders(t *testing.T) {
	spec := data.AvatarSpec{Skin: "light", Face: "calm", HairStyle: "short_cut", HairColor: "brown", Outfit: "merchant_coat"}
	a, err := RenderPoseRGBA(spec, MotionPose{Action: MotionSit, Sit: 1, Phase: 250, Frame: "sit", Facing: DirDown, ScaleY: 1})
	if err != nil {
		t.Fatal(err)
	}
	b, err := RenderPoseRGBA(spec, MotionPose{Action: MotionSit, Sit: 1, Phase: 750, Frame: "sit", Facing: DirDown, ScaleY: 1})
	if err != nil {
		t.Fatal(err)
	}
	if bytesEqualNRGBA(a, b) {
		t.Fatal("seated breathing phases 250 vs 750 rendered identically")
	}
	// Blink changes the seated face pixels too.
	c, err := RenderPoseRGBA(spec, MotionPose{Action: MotionSit, Sit: 1, Phase: 500, Frame: "sit", Facing: DirDown, ScaleY: 1, Rig: RigPose{ScaleY: 1, Blink: true}})
	if err != nil {
		t.Fatal(err)
	}
	d, err := RenderPoseRGBA(spec, MotionPose{Action: MotionSit, Sit: 1, Phase: 500, Frame: "sit", Facing: DirDown, ScaleY: 1, Rig: RigPose{ScaleY: 1}})
	if err != nil {
		t.Fatal(err)
	}
	if bytesEqualNRGBA(c, d) {
		t.Fatal("seated blink did not change rendered pixels")
	}
}

func bytesEqualNRGBA(a, b *image.NRGBA) bool {
	if len(a.Pix) != len(b.Pix) {
		return false
	}
	for i := range a.Pix {
		if a.Pix[i] != b.Pix[i] {
			return false
		}
	}
	return true
}

func TestSitGearMatrixAndLongWeapons(t *testing.T) {
	specs := []struct {
		name string
		spec data.AvatarSpec
	}{
		{"bald_base", data.AvatarSpec{Skin: "light", Face: "calm", HairStyle: "bald", Headgear: "none"}},
		{"bald_robe", data.AvatarSpec{Skin: "tan", Face: "calm", HairStyle: "bald", Headgear: "none", Outfit: "mage_robe"}},
		{"adventurer", data.AvatarSpec{Skin: "light", Face: "calm", HairStyle: "short_cut", HairColor: "brown", Headgear: "none", Outfit: "merchant_coat", Weapon: "merchant_dagger"}},
		{"knight_helm_cloak", data.AvatarSpec{Skin: "warm", Face: "calm", HairStyle: "short", HairColor: "black", Head: "iron_helm", Outfit: "knight_plate", Back: "crimson_cloak", Weapon: "knight_sword"}},
		{"archer_hood_bow", data.AvatarSpec{Skin: "tan", Face: "calm", HairStyle: "ponytail", HairColor: "ginger", Head: "ranger_hood", Outfit: "archer_tunic", Back: "green_cloak", Weapon: "archer_bow"}},
		{"mage_staff_longhair", data.AvatarSpec{Skin: "pale", Face: "calm", HairStyle: "long_wavy", HairColor: "silver", Beard: "long", BeardColor: "silver", Head: "wizard_hat", Outfit: "mage_robe", Back: "blue_cloak", Weapon: "mage_staff"}},
		{"merchant_hat_beard", data.AvatarSpec{Skin: "warm", Face: "cheerful", HairStyle: "curly_messy", HairColor: "brown", Beard: "mustache", Head: "tricorn_hat", Outfit: "merchant_coat", Back: "pack", Weapon: "merchant_dagger"}},
		{"strawhat_spectacles", data.AvatarSpec{Skin: "tan", Face: "spectacles", HairStyle: "slicked_back", HairColor: "black", Head: "straw_hat", Outfit: "miller_tunic", Weapon: "spyglass"}},
	}
	dirs := []FacingDir{DirDown, DirUp, DirRight, DirLeft}
	for _, tc := range specs {
		for _, dir := range dirs {
			pose := SitP0Pose(dir)
			im, err := RenderPoseRGBA(tc.spec, pose)
			if err != nil {
				t.Fatalf("%s/%v: %v", tc.name, dir, err)
			}
			if im.Rect != image.Rect(0, 0, 128, 160) {
				t.Fatalf("%s/%v bounds %v", tc.name, dir, im.Rect)
			}
			if opaquePixelCount(im) < 150 {
				t.Fatalf("%s/%v rendered nearly empty (%d opaque px)", tc.name, dir, opaquePixelCount(im))
			}
			again, err := RenderPoseRGBA(tc.spec, pose)
			if err != nil {
				t.Fatal(err)
			}
			if !bytesEqualNRGBA(im, again) {
				t.Fatalf("%s/%v render is not deterministic", tc.name, dir)
			}
		}
	}
	// Long weapons (mage staff / archer bow) are hidden while seated.
	for _, weapon := range []string{"mage_staff", "archer_bow"} {
		base := data.AvatarSpec{Skin: "tan", Face: "calm", HairStyle: "bald", Headgear: "none", Outfit: "mage_robe"}
		withWeapon := base
		withWeapon.Weapon = weapon
		for _, dir := range dirs {
			a, err := RenderPoseRGBA(withWeapon, SitP0Pose(dir))
			if err != nil {
				t.Fatal(err)
			}
			b, err := RenderPoseRGBA(base, SitP0Pose(dir))
			if err != nil {
				t.Fatal(err)
			}
			if !bytesEqualNRGBA(a, b) {
				t.Fatalf("long weapon %s still visible while seated (%v)", weapon, dir)
			}
		}
	}
	// Short blades stay on the seated lap and must differ from unarmed.
	armed := data.AvatarSpec{Skin: "light", Face: "calm", HairStyle: "bald", Headgear: "none", Outfit: "merchant_coat", Weapon: "merchant_dagger"}
	unarmed := armed
	unarmed.Weapon = ""
	a, err := RenderPoseRGBA(armed, SitP0Pose(DirDown))
	if err != nil {
		t.Fatal(err)
	}
	b, err := RenderPoseRGBA(unarmed, SitP0Pose(DirDown))
	if err != nil {
		t.Fatal(err)
	}
	if bytesEqualNRGBA(a, b) {
		t.Fatal("short dagger should remain visible on the seated lap")
	}
}
