package gfx

import (
	"fmt"
	"image"
	"strings"

	"github.com/silverogic/consolord/internal/data"
)

// Sit P0 numeric prototype (docs/SIT_CHAIR_MOTION_PLAN.md §3.2).
//
// Prototype space: 64x80 logical units scaled 2x to the canonical 128x160
// canvas (1 unit = 2 canvas px, displayed at targetH 72 HD px in the interior).
// The chair PNGs are 56x56 canvases displayed at TargetH 32 HD px and anchored
// to the same FootY baseline as the player, so 1 chair source px = 32/56 HD px
// = 0.5714 HD px and 1 chair source px = (32/56)/0.9 = 0.6349 prototype units.
//
// Tuned P0 numbers (validated by proof/sit-p0 composites):
//   - chair seat top plane: source rows 35..41 -> 9.7..12.0 HD px above
//     baseline (centre ~10.3 HD px; the 10-11 HD px chibi leg budget)
//   - SitP0PelvisDrop = 3 units: standing waist 63 -> seated waist 66 (the low
//     seat puts the pelvis 3 units / 2.7 HD px lower than standing)
//   - SitP0Hunch = 4 units: torso neck 43 -> 50 (waist 66 + 3 pelvis drop +
//     4 compression => torso length 20 -> 16 units, seated height ~49 HD px
//     vs standing ~55.8 HD px, i.e. -12%)
//   - down/up: hips at x=32±5, y=63 (waist-3); knees at x=32±6, y=67
//     (thighs slope forward/down 4 units, 34° below horizontal in 2.5D)
//   - side: hips at x=29±1 (body shifted 3 units back toward the backrest),
//     knees at x=36, y=65 (thigh forward 7 units, 16° below horizontal);
//     shins vertical down to the boots
const (
	SitP0SeatTopRearRow  = 35
	SitP0SeatTopFrontRow = 41
	SitP0PelvisDrop      = 3  // waist y += 3 (pelvis lowered onto the 10-11 px seat)
	SitP0Hunch           = 4  // neck y += 3 + 4 (torso compressed 4 units)
	SitP0HandRelWaist    = 1  // seated hand anchor y = waist + 1
	SitP0HipSpread       = 5  // down/up hip x offset from centre
	SitP0KneeSpread      = 6  // down/up knee/boot x offset from centre
	SitP0KneeDrop        = 4  // down/up knee y = hipY + 4
	SitP0SideBodyShift   = -3 // side view: torso/head/hips shifted 3 units back
	SitP0SideKneeForward = 7  // side view: knee x forward of body centre
	SitP0SideKneeDrop    = 2  // side view: knee y = hipY + 2
	SitP0ShinBottom      = 71 // shin line ends here; boot stamp spans y 66..77
	SitP0BootTop         = 66
)

// isSitFrame reports whether a motion frame uses the seated rig. It matches
// "sit" and any sit transition variant ("sit_down", "sit_idle", ...).
func isSitFrame(frame string) bool {
	return strings.HasPrefix(frame, "sit")
}

// SitP0Pose returns the prototype seated MotionPose for a facing direction.
// Side directions shift the torso/head/back 3 units toward the chair backrest
// (matching the main-line side renderer convention where DirLeft is flipped
// from DirRight).
func SitP0Pose(dir FacingDir) MotionPose {
	p := MotionPose{Action: MotionSit, Phase: 500, Frame: "sit", Facing: dir, ScaleY: 1, Sit: 1}
	if dir == DirRight || dir == DirLeft {
		p.Rig.Torso.DX = SitP0SideBodyShift
		p.Rig.Head.DX = SitP0SideBodyShift
		p.Rig.Back.DX = SitP0SideBodyShift
	}
	return p
}

// SitP0Numbers summarises the tuned numeric prototype for reports/tests.
func SitP0Numbers() string {
	return fmt.Sprintf(
		"chair canvas=56x56 targetH=%d seatTop=%.1f HD px (source rows %d..%d); "+
			"prototype: unit=0.9 HD px, sitLift(pelvisDrop)=%d units (waist %d->%d), "+
			"sitHunch=%d units (torso %d->%d), down/up hips=±%d knees=±%d kneesY=hipY+%d, "+
			"side bodyShift=%d forwardKnee=%d kneeDrop=%d",
		SitP0ChairTargetH, SeatSurfacePxForCanvas((SitP0SeatTopRearRow+SitP0SeatTopFrontRow)/2), SitP0SeatTopRearRow, SitP0SeatTopFrontRow,
		SitP0PelvisDrop, 63, 63+SitP0PelvisDrop,
		SitP0Hunch, 20, 20-SitP0Hunch,
		SitP0HipSpread, SitP0KneeSpread, SitP0KneeDrop,
		SitP0SideBodyShift, SitP0SideKneeForward, SitP0SideKneeDrop,
	)
}

// SitP0ChairTargetH mirrors chairgen.ChairTargetH so internal/gfx stays free
// of generator imports in production code.
const SitP0ChairTargetH = 32

// SeatSurfacePxForCanvas converts a source row of the 56x56 chair canvas to HD
// pixels above the sprite baseline at TargetH 32.
func SeatSurfacePxForCanvas(row int) float64 {
	return (56.0 - float64(row)) * float64(SitP0ChairTargetH) / 56.0
}

// RenderPoseRGBA is a CPU-only export of the unified 128x160 body/paper-doll
// renderer. It is intended for offline proofs and tests (no Ebiten window /
// image upload) and keeps the seated P0 prototype reproducible from
// cmd/sitproof. Seated frames are routed through the main-line MotionSit pose.
func RenderPoseRGBA(spec data.AvatarSpec, pose MotionPose) (*image.NRGBA, error) {
	if isSitFrame(pose.Frame) && pose.Action == MotionIdle {
		pose.Action = MotionSit
		if pose.Phase == 0 {
			pose.Phase = 500
		}
		if pose.Sit == 0 {
			pose.Sit = 1
		}
	}
	return RenderAvatarCPU(spec, pose, 1)
}
