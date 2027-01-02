package gfx

import (
	"fmt"
	"image"
	"strings"
	"sync"

	"github.com/silverogic/consolord/internal/data"
)

// Sit P0 numeric prototype (docs/SIT_CHAIR_MOTION_PLAN.md §3.2).
//
// Atelier space: 64x80 canvas units, 1 unit = 0.9 HD px (the 128x160 painted
// canvas is displayed at targetH 72 HD px in the interior). The chair PNGs are
// 56x56 canvases displayed at TargetH 32 HD px and anchored to the same FootY
// baseline as the player, so 1 chair source px = 32/56 HD px = 0.5714 HD px and
// 1 chair source px = (32/56)/0.9 = 0.6349 atelier units.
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
// (the atelier draws DirLeft as the DirRight sprite and the renderer flips it,
// matching FacingLeft).
func SitP0Pose(dir FacingDir) MotionPose {
	p := MotionPose{Facing: dir, Frame: "sit"}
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
			"atelier: unit=0.9 HD px, sitLift(pelvisDrop)=%d units (waist %d->%d), "+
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

// sitAdjustBuild applies the seated pelvis drop / torso hunch to a local copy
// of the build proportions. callers must not mutate the shared builds table.
func sitAdjustBuild(b build) build {
	b.waist += SitP0PelvisDrop
	b.neck += SitP0PelvisDrop + SitP0Hunch
	b.hand = b.waist + SitP0HandRelWaist
	return b
}

// sitHandTargets returns the seated (screen-left, screen-right) hand targets.
// Side view faces right (DirLeft is mirrored by the renderer flip).
func sitHandTargets(k lookKey, b build) (left, right image.Point) {
	switch k.dir {
	case DirRight, DirLeft:
		nearX := 32 + SitP0SideBodyShift + SitP0SideKneeForward - 1
		y := b.waist + 1
		return image.Pt(nearX-4, y), image.Pt(nearX, y-1)
	default:
		y := b.waist + 1
		return image.Pt(32-SitP0KneeSpread, y), image.Pt(32+SitP0KneeSpread, y)
	}
}

// sitLegs renders the bent seated legs (thigh - knee - vertical shin - boot).
// It reuses the standing boot outfit stamps so clothing matches when standing
// up. Standing/walking frames never call this function.
func (c portrait) sitLegs(k lookKey, b build, side bool) {
	shoe := colors(0x512d29, 0x915339, 0xcd8050)
	if k.spec.Outfit == "knight_plate" {
		shoe = colors(0x3c394e, 0x646783, 0xb9c1d1)
	}
	hipY := b.waist - 3
	for i := 0; i < 2; i++ {
		sign := 2*i - 1
		far := side && i == 0

		lineCol := shoe[1]
		if far {
			// far leg uses the existing 3/4 darkened shade convention
			lineCol = shade{R: uint8(int(shoe[1].R) * 3 / 4), G: uint8(int(shoe[1].G) * 3 / 4), B: uint8(int(shoe[1].B) * 3 / 4), A: 255}
		}

		var hx, kx, ky int
		if side {
			hx = 32 + SitP0SideBodyShift + sign
			kx = 32 + SitP0SideBodyShift + SitP0SideKneeForward - i
			ky = hipY + SitP0SideKneeDrop + i
		} else {
			hx = 32 + sign*SitP0HipSpread
			kx = 32 + sign*SitP0KneeSpread
			ky = hipY + SitP0KneeDrop
		}

		// thigh: hip -> knee (thick chibi leg line)
		c.line(hx, hipY, kx, ky, 3, outline)
		c.line(hx, hipY, kx, ky, 2, shade{R: lineCol.R, G: lineCol.G, B: lineCol.B, A: 255})
		// shin: knee -> straight down to the boot
		c.line(kx, ky, kx, SitP0ShinBottom, 3, outline)
		c.line(kx, ky, kx, SitP0ShinBottom, 2, shade{R: lineCol.R, G: lineCol.G, B: lineCol.B, A: 255})

		// boot stamp (same outfit dimensions as the standing legs)
		bootTop, bootH := 66, 11
		if k.spec.Outfit != "" {
			bootTop, bootH = 65, 10
		}
		adjust := func(u, v int, col shade) (int, int, shade) {
			if far {
				col.R = uint8(int(col.R) * 3 / 4)
				col.G = uint8(int(col.G) * 3 / 4)
				col.B = uint8(int(col.B) * 3 / 4)
			}
			return u, v, col
		}
		if k.spec.Outfit == "" {
			c.layer("boot"+view(k), kx, bootTop, 11, bootH, !side && i == 0, adjust)
			continue
		}
		name := "kit1"
		switch k.spec.Outfit {
		case "knight_plate":
			name = "plateBoot"
		case "mage_robe", "scholar_robe":
			name = "kit3"
		case "archer_tunic":
			name = "kit2"
		}
		c.layer(name, kx, bootTop, 11, bootH, !side && i == 0, adjust)
	}
}

var (
	sitAtelierOnce sync.Once
	sitAtelier     *atelier
)

// RenderPoseRGBA is a CPU-only export of the procedural atelier painter. It is
// intended for offline proofs and tests (no Ebiten window / image upload) and
// keeps the seated P0 prototype reproducible from cmd/sitproof.
func RenderPoseRGBA(spec data.AvatarSpec, pose MotionPose) (*image.NRGBA, error) {
	sitAtelierOnce.Do(func() { sitAtelier = loadAtelier() })
	if sitAtelier == nil {
		return nil, fmt.Errorf("gfx: atelier parts unavailable")
	}
	return sitAtelier.paint(poseKey(spec, pose)), nil
}
