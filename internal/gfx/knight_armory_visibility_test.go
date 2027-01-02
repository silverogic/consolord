package gfx

import (
	"image"
	"testing"

	"github.com/silverogic/consolord/internal/data"
	"github.com/silverogic/consolord/internal/game"
)

func opaquePixelCount(im image.Image) int {
	b := im.Bounds()
	n := 0
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if _, _, _, a := im.At(x, y).RGBA(); a >= 0x8000 {
				n++
			}
		}
	}
	return n
}

// diffPixels counts pixels whose visible RGBA values differ and returns which side of the
// 128px canvas they fall on (left of x=64 vs right).
func diffPixels(a, b *image.NRGBA, leftSide bool) (total, side int) {
	bounds := a.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			ca := a.NRGBAAt(x, y)
			cb := b.NRGBAAt(x, y)
			if ca == cb {
				continue
			}
			total++
			if (leftSide && x < PaperDollW/2) || (!leftSide && x >= PaperDollW/2) {
				side++
			}
		}
	}
	return total, side
}

func testKnightSelectSpec() data.AvatarSpec {
	return (&App{}).createdAvatar("knight")
}

func testWalkPose(dir FacingDir, tick int) MotionPose {
	m := NewHumanoidMotion(0)
	m.SetFacing(dir)
	dx, dy := 1.0, 0.0
	switch dir {
	case DirDown:
		dx, dy = 0, 1
	case DirUp:
		dx, dy = 0, -1
	case DirLeft:
		dx = -1
	}
	m.Trigger(MotionWalk, dx, dy)
	for i := 0; i < tick; i++ {
		m.Update()
	}
	return m.Pose(tick)
}

func testCombatAttackPose(tick int) MotionPose {
	m := NewHumanoidMotion(0)
	m.Trigger(MotionAttack, 1, 0)
	for i := 0; i < tick; i++ {
		m.Update()
	}
	return battlePose(m.Pose(tick))
}

func testSelectAttackPose(dir FacingDir, tick int) MotionPose {
	m := NewHumanoidMotion(0)
	m.SetFacing(dir)
	m.State = MotionAttack
	m.MaxTime = 20
	m.Timer = 20 - tick%48
	return m.Pose(tick)
}

func testSelectWalkPose(dir FacingDir, tick int) MotionPose {
	m := NewHumanoidMotion(0)
	m.SetFacing(dir)
	m.State = MotionWalk
	m.MaxTime = walkDuration
	m.Timer = walkDuration - tick%walkDuration
	m.steps = tick / walkDuration
	return m.Pose(tick)
}

func TestKnightDefaultLoadoutRendersSwordOnSelectExploreAndCombat(t *testing.T) {
	knight := testKnightSelectSpec()
	if knight.Weapon != "knight_sword" {
		t.Fatalf("createdAvatar(knight).Weapon = %q, want knight_sword", knight.Weapon)
	}
	if knight.Head != "iron_helm" || knight.Headgear != "iron_helm" {
		t.Fatalf("createdAvatar(knight) head/headgear = %q/%q, want iron_helm", knight.Head, knight.Headgear)
	}

	loadout := ResolveLoadoutFromAvatarSpec(knight)
	if loadout.Get(SlotOneHandWeapon) != "knight_sword" {
		t.Fatalf("knight loadout one-hand weapon = %q, want knight_sword", loadout.Get(SlotOneHandWeapon))
	}
	if loadout.Get(SlotHat) != "iron_helm" {
		t.Fatalf("knight loadout hat = %q, want iron_helm", loadout.Get(SlotHat))
	}

	parts := loadCPUPaperDollParts()
	sword := resolveDirectionalCPU(parts.weapons, "knight_sword", DirDown)
	if sword == nil || sword.Bounds().Dx() != PaperDollW || sword.Bounds().Dy() != PaperDollH {
		t.Fatalf("knight_sword asset missing or wrong size: %v", sword)
	}
	if opaquePixelCount(sword) < 100 {
		t.Fatalf("knight_sword asset decoded with too few visible pixels: %d", opaquePixelCount(sword))
	}

	poses := []struct {
		name     string
		pose     MotionPose
		leftHand bool
	}{
		{"select_run_t0", creationRunPose(0), false},
		{"select_run_t4", creationRunPose(4), false},
		{"select_idle_down", creationPose(), false},
		{"select_walk_down", testSelectWalkPose(DirDown, 5), false},
		{"select_attack_down", testSelectAttackPose(DirDown, 8), false},
		{"explore_idle_down", MotionPose{Frame: "idle", ScaleY: 1, Facing: DirDown}, false},
		{"explore_idle_right", MotionPose{Frame: "idle", ScaleY: 1, Facing: DirRight}, false},
		{"explore_idle_up", MotionPose{Frame: "idle", ScaleY: 1, Facing: DirUp}, false},
		{"explore_idle_left", MotionPose{Frame: "idle", ScaleY: 1, Facing: DirLeft, FacingLeft: true}, true},
		{"explore_walk_down", testWalkPose(DirDown, 5), false},
		{"explore_walk_right", testWalkPose(DirRight, 5), false},
		{"explore_walk_up", testWalkPose(DirUp, 5), false},
		{"explore_walk_left", testWalkPose(DirLeft, 5), true},
		{"combat_attack_right_t6", testCombatAttackPose(6), false},
		{"combat_attack_right_t10", testCombatAttackPose(10), false},
		{"combat_attack_right_t14", testCombatAttackPose(14), false},
	}
	noWeapon := knight
	noWeapon.Weapon = ""

	for _, tc := range poses {
		withSword, err := RenderAvatarCPU(knight, tc.pose, 2)
		if err != nil {
			t.Fatalf("%s: render knight: %v", tc.name, err)
		}
		withoutSword, err := RenderAvatarCPU(noWeapon, tc.pose, 2)
		if err != nil {
			t.Fatalf("%s: render knight without weapon: %v", tc.name, err)
		}
		total, handSide := diffPixels(withSword, withoutSword, tc.leftHand)
		if total < 30 {
			t.Errorf("%s: weapon layer contributed only %d pixels (want >= 30); sword missing or clipped", tc.name, total)
		}
		if handSide == 0 {
			t.Errorf("%s: weapon layer has no pixels on the hand side of the canvas; detached from hand", tc.name)
		}
	}
}

func TestKnightSelectPreviewKeepsIronHelm(t *testing.T) {
	knight := testKnightSelectSpec()
	if knight.Head != "iron_helm" || knight.Headgear != "iron_helm" {
		t.Fatalf("knight default select appearance = head:%q headgear:%q, want iron_helm", knight.Head, knight.Headgear)
	}

	// The closed-stylist select preview goes through styling.undress -> withoutHat.
	// Clearing the legacy Head field must not strip the equipped iron helmet via HairStyle.
	selectSpec := (styling{}).undress(knight)
	if selectSpec.Headgear != "iron_helm" {
		t.Fatalf("select preview undress cleared helmet Headgear = %q, want iron_helm", selectSpec.Headgear)
	}
	pose := creationRunPose(2)
	fullImg, err := RenderAvatarCPU(knight, pose, 2)
	if err != nil {
		t.Fatal(err)
	}
	selectImg, err := RenderAvatarCPU(selectSpec, pose, 2)
	if err != nil {
		t.Fatal(err)
	}
	if diff, _ := diffPixels(fullImg, selectImg, false); diff != 0 {
		t.Fatalf("select preview undress changed rendered pixels (%d px); helmet was altered or removed", diff)
	}

	// HairStyle changes must not replace the full helm on the select preview.
	styled := selectSpec
	styled.HairStyle = "long_wavy"
	styledImg, err := RenderAvatarCPU(styled, pose, 2)
	if err != nil {
		t.Fatal(err)
	}
	if diff, _ := diffPixels(selectImg, styledImg, false); diff != 0 {
		t.Fatalf("HairStyle change affected full-helm render (%d px differ)", diff)
	}

	// Sanity: removing the helmet entirely must visibly change the head region,
	// proving the comparison detects helmet presence.
	noHelm := styled
	noHelm.Head = ""
	noHelm.Headgear = "none"
	noHelmImg, err := RenderAvatarCPU(noHelm, pose, 2)
	if err != nil {
		t.Fatal(err)
	}
	headDiff := 0
	for y := 0; y < 80; y++ {
		for x := 0; x < PaperDollW; x++ {
			if selectImg.NRGBAAt(x, y) != noHelmImg.NRGBAAt(x, y) {
				headDiff++
			}
		}
	}
	if headDiff < 100 {
		t.Fatalf("helmet comparison only found %d differing head pixels; expected visible iron helm", headDiff)
	}
}

func TestKnightPlayerRendererKeepsDefaultWeaponAndHelm(t *testing.T) {
	app := &App{engine: &game.Engine{Player: game.Player{ClassID: "knight"}}}
	rend, ok := app.playerRenderer().(*PaperDollRenderer)
	if !ok {
		t.Fatal("knight playerRenderer did not return *PaperDollRenderer")
	}
	if rend.Spec.Weapon != "knight_sword" || rend.Spec.Head != "iron_helm" {
		t.Fatalf("empty-avatar knight fallback spec = weapon:%q head:%q", rend.Spec.Weapon, rend.Spec.Head)
	}

	app.engine.Player.Avatar = (&App{}).createdAvatar("knight")
	rend, ok = app.playerRenderer().(*PaperDollRenderer)
	if !ok {
		t.Fatal("knight playerRenderer did not return *PaperDollRenderer")
	}
	if rend.Spec.Weapon != "knight_sword" || rend.Spec.Head != "iron_helm" || rend.Spec.Headgear != "iron_helm" {
		t.Fatalf("created knight player spec = weapon:%q head:%q headgear:%q",
			rend.Spec.Weapon, rend.Spec.Head, rend.Spec.Headgear)
	}

	// Weapon must draw behind the body only when facing up (back view), and in front otherwise.
	orderIndex := func(order []EquipmentSlot, slot EquipmentSlot) int {
		for i, s := range order {
			if s == slot {
				return i
			}
		}
		return -1
	}
	up := SlotZOrder(DirUp)
	if orderIndex(up, SlotOneHandWeapon) >= orderIndex(up, SlotTop) {
		t.Fatalf("DirUp weapon must be behind body/cape: %v", up)
	}
	down := SlotZOrder(DirDown)
	if orderIndex(down, SlotOneHandWeapon) <= orderIndex(down, SlotTop) {
		t.Fatalf("DirDown weapon must be in front of body: %v", down)
	}
	right := SlotZOrder(DirRight)
	if orderIndex(right, SlotOneHandWeapon) <= orderIndex(right, SlotTop) {
		t.Fatalf("DirRight weapon must be in front of body: %v", right)
	}
}
