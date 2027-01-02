package gfx

import "image"

// WP-7 모션 프레임 최적화 — 공격 4키포즈 정렬 및 타이밍.
//
// Every directional melee attack (south/east/north/west, all 4 body types,
// bald base and equipped avatars) shares one timeline:
//
//	ready -> windup -> strike -> follow-through -> recover -> ready
//
// The four key poses are Windup, Strike, Follow and Recover. The body solver
// (body_pose.go), the rig offsets (motion.go), the weapon rig (weapon_rig.go)
// and the motion proof suite (cmd/basemotionproof) all read the phase table
// below so the rendered frames and the proof images can never drift apart.

// AttackDurationTicks is the canonical attack clip length at 60 tps.
// The combat FX window (combatFX.Timer) uses the same count so the lunge,
// slash arc and body key poses hit together.
const AttackDurationTicks = 20

// weaponIsSwing reports whether a weapon ID is a melee implement whose
// authored orientation tolerates the WP-7 chop/thrust arc. Bows keep their
// dedicated draw pose, staves/items use the static socket blit, so their
// distinct silhouettes never spin through a sword arc.
func weaponIsSwing(weaponID string) bool {
	switch weaponID {
	case "knight_sword", "merchant_dagger", "forge_hammer":
		return true
	default:
		return false
	}
}

// AttackWeaponScaleAt returns the weapon layer scale for a clip phase.
// Side-view thrusts keep full scale (the fist translation carries the motion);
// front/back cross-body chops dip slightly mid-swing so the long authored
// blade stays inside the 128x160 canvas, and return to 1 at the rest poses.
func AttackWeaponScaleAt(t float64, dir FacingDir) float64 {
	if dir == DirRight || dir == DirLeft {
		return 1
	}
	k := attackMotionAt(t)
	if k.wscale <= 0 {
		return 1
	}
	return k.wscale
}

// AttackKey identifies one of the four directional attack key poses.
type AttackKey int

const (
	// AttackKeyWindup is the coiled anticipation pose (weapon drawn back/up).
	AttackKeyWindup AttackKey = iota
	// AttackKeyStrike is the fast extension / contact pose.
	AttackKeyStrike
	// AttackKeyFollow is the committed follow-through after contact.
	AttackKeyFollow
	// AttackKeyRecover eases the weapon and weight back to the guard.
	AttackKeyRecover
)

// AttackKeyPhases are the canonical sample points (thousandths of the clip)
// at which the four key poses are rendered in the proof matrix.
var AttackKeyPhases = [AttackKeyCount]int{240, 470, 600, 820}

// AttackKeyCount is the number of attack key poses per direction.
const AttackKeyCount = 4

// attackKeyBands are the phase thresholds (thousandths) that map a live
// attack phase to the nearest key frame. Boundaries are the midpoints
// between adjacent AttackKeyPhases.
var attackKeyBands = [AttackKeyCount - 1]int{355, 535, 710}

// AttackKeyIndexAtPhase returns the key pose index (0..3) for a normalized
// attack phase in thousandths.
func AttackKeyIndexAtPhase(phase int) int {
	switch {
	case phase < attackKeyBands[0]:
		return int(AttackKeyWindup)
	case phase < attackKeyBands[1]:
		return int(AttackKeyStrike)
	case phase < attackKeyBands[2]:
		return int(AttackKeyFollow)
	default:
		return int(AttackKeyRecover)
	}
}

// AttackKeyPhase returns the canonical sample phase for key k, clamped.
func AttackKeyPhase(k int) int {
	if k < 0 {
		k = 0
	}
	if k >= AttackKeyCount {
		k = AttackKeyCount - 1
	}
	return AttackKeyPhases[k]
}

// AttackKeyName returns the English proof label for a key pose.
func AttackKeyName(k int) string {
	switch AttackKey(k) {
	case AttackKeyWindup:
		return "windup"
	case AttackKeyStrike:
		return "strike"
	case AttackKeyFollow:
		return "follow"
	default:
		return "recover"
	}
}

// attackMotionFrame is one keyframed full-body attack target. Hand goals are
// shoulder-relative local-space offsets (x across shoulders, y up, z forward)
// in the balanced-spec units used by solveBodyForSpec.
type attackMotionFrame struct {
	lean  float64 // spine forward lean (radians, + forward)
	shift float64 // hip forward displacement along z
	dip   float64 // hip downward crouch amount

	wx, wy, wz float64 // weapon-side arm (local +x, index 1) hand goal
	ox, oy, oz float64 // off arm (index 0) hand goal

	// blade rotation added on top of the authored weapon PNG orientation,
	// image-space radians (positive rotates clockwise on screen).
	bladeSide  float64 // east/west side projection
	bladeFront float64 // south/north front/back projection

	// wscale is the front/back weapon layer scale at this key (0 -> 1).
	wscale float64
}

// attackRestFrame matches the default hanging-arm pose so the clip starts and
// ends with zero pop.
func attackRestFrame() attackMotionFrame {
	return attackMotionFrame{
		lean: 0, shift: 0, dip: 0,
		wx: 1.2, wy: -14.5, wz: 0.3,
		ox: -1.2, oy: -14.5, oz: 0.3,
		wscale: 1,
	}
}

// attackMotionKeys is the single source of truth for the attack rhythm.
// The strike interval (.24 -> .47) is deliberately short (fast swing), the
// follow pose holds the extension, and recover eases home.
var attackMotionKeys = []struct {
	at float64
	f  attackMotionFrame
}{
	{at: 0.00, f: attackRestFrame()},
	{at: 0.24, f: attackMotionFrame{
		lean: -0.16, shift: -1.8, dip: 1.3,
		// Weapon hand cocks out to the weapon side and up; off hand balances.
		wx: 6.5, wy: 3.0, wz: -4.5,
		ox: -5.5, oy: -5.0, oz: 4.0,
		// Side: cock the blade up-back behind the helmet. Front: raise overhead.
		bladeSide: -0.80, bladeFront: -0.28, wscale: 0.97,
	}},
	{at: 0.47, f: attackMotionFrame{
		lean: 0.20, shift: 3.0, dip: 0.3,
		// Fast extension: forward in z (side thrust) and slightly across in x.
		wx: -1.5, wy: -2.5, wz: 11.5,
		ox: -3.0, oy: -8.0, oz: 1.5,
		// Side keeps the authored blade angle: fist translation + lunge carry
		// the thrust (a positive rotation would clip the 128px canvas edge).
		// Front blade sweeps diagonally across (the chop midpoint); the
		// follow key completes it into the horizontal finish.
		bladeSide: 0.0, bladeFront: -0.85, wscale: 0.9,
	}},
	{at: 0.60, f: attackMotionFrame{
		lean: 0.34, shift: 4.0, dip: 0.9,
		// Follow-through sweeps the fist across the torso (front read) while
		// staying extended forward (side read).
		wx: -9.0, wy: -8.5, wz: 8.0,
		ox: 3.5, oy: -10.5, oz: -1.5,
		// Follow-through: slight forward tip; front chop lands across the
		// lower body on the off side.
		bladeSide: 0.08, bladeFront: -1.72, wscale: 0.85,
	}},
	{at: 0.82, f: attackMotionFrame{
		lean: 0.12, shift: 1.1, dip: 0.2,
		wx: 0.5, wy: -12.5, wz: 2.5,
		ox: -1.5, oy: -13.0, oz: 0.6,
		bladeSide: 0.04, bladeFront: -0.18, wscale: 0.96,
	}},
	{at: 1.00, f: attackRestFrame()},
}

func lerpAttackFrame(a, b attackMotionFrame, u float64) attackMotionFrame {
	return attackMotionFrame{
		lean:       a.lean + (b.lean-a.lean)*u,
		shift:      a.shift + (b.shift-a.shift)*u,
		dip:        a.dip + (b.dip-a.dip)*u,
		wx:         a.wx + (b.wx-a.wx)*u,
		wy:         a.wy + (b.wy-a.wy)*u,
		wz:         a.wz + (b.wz-a.wz)*u,
		ox:         a.ox + (b.ox-a.ox)*u,
		oy:         a.oy + (b.oy-a.oy)*u,
		oz:         a.oz + (b.oz-a.oz)*u,
		bladeSide:  a.bladeSide + (b.bladeSide-a.bladeSide)*u,
		bladeFront: a.bladeFront + (b.bladeFront-a.bladeFront)*u,
		wscale:     a.wscale + (b.wscale-a.wscale)*u,
	}
}

// attackMotionAt returns the smoothly interpolated attack target at clip
// progress t in [0,1].
func attackMotionAt(t float64) attackMotionFrame {
	if t <= 0 {
		return attackMotionKeys[0].f
	}
	last := len(attackMotionKeys) - 1
	if t >= 1 {
		return attackMotionKeys[last].f
	}
	for i := 0; i < last; i++ {
		a, b := attackMotionKeys[i], attackMotionKeys[i+1]
		if t >= a.at && t <= b.at {
			u := ramp(t, a.at, b.at)
			return lerpAttackFrame(a.f, b.f, u)
		}
	}
	return attackMotionKeys[last].f
}

// attackBladeAngle returns the designed weapon rotation offset (radians) for
// the given facing at progress t. Side views swing in the horizontal plane;
// front/back views use a slightly compressed overhead/diagonal arc.
func attackBladeAngle(t float64, dir FacingDir) float64 {
	k := attackMotionAt(t)
	if dir == DirRight || dir == DirLeft {
		return k.bladeSide
	}
	return k.bladeFront
}

// attackRestGripAnchor returns the canvas grip point the legacy weapon layer
// uses at rest (the socket the weapon PNG was authored against).
func attackRestGripAnchor(spec CharacterSpec, dir FacingDir) image.Point {
	handX := spec.Sockets.HandX
	if dir == DirRight || dir == DirLeft {
		handX = spec.CanvasWidth/2 + 4
	}
	return image.Pt(handX, spec.Sockets.HandY)
}

// attackWeaponGrip returns the destination canvas grip point for the weapon
// layer at progress t. It tracks the solved weapon fist with a one-time rest
// calibration so frame 0 matches the legacy socket placement exactly.
func attackWeaponGrip(t float64, spec CharacterSpec, dir FacingDir) (int, int) {
	sc := max(1, spec.CanvasWidth/64)
	b := solveBodyForSpec(MotionAttack, t, spec)
	b0 := solveBodyForSpec(MotionAttack, 0, spec)

	fist := b.fist[1]
	fist0 := b0.fist[1]
	// Back view projects the local +x arm to the viewer-left while the
	// authored weapon convention keeps the blade on the viewer-right side;
	// mirror the local x before projection to preserve that visible side.
	if dir == DirUp {
		fist.x = -fist.x
		fist0.x = -fist0.x
	}
	g := b.project(fist, dir)
	g0 := b0.project(fist0, dir)

	anchor := attackRestGripAnchor(spec, dir)
	calX := anchor.X - g0.X*sc
	calY := anchor.Y - g0.Y*sc
	return g.X*sc + calX, g.Y*sc + calY
}

// AttackPoseAt builds the exact attack MotionPose the controller produces at
// a thousandths phase for dir, including the rig offsets clips emit. Proof
// tooling and tests use it so rendered frames match runtime poses.
func AttackPoseAt(dir FacingDir, phase int) MotionPose {
	p := clamp01(float64(phase) / 1000)
	pose := MotionPose{
		Action: MotionAttack,
		Frame:  "attack",
		Phase:  phase,
		Facing: dir,
		ScaleY: 1,
	}
	pose.Rig = AttackClip{}.Evaluate(p, 0)
	return pose
}
