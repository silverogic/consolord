package gfx

import (
	"image"
	"math"
	"testing"

	"github.com/silverogic/consolord/internal/data"
)

func sideHatSpec(hat string) data.AvatarSpec {
	return data.AvatarSpec{
		BodyType:   "balanced",
		Skin:       "warm",
		Face:       "calm",
		Expression: "calm",
		HairStyle:  "bald",
		HairColor:  "brown",
		Head:       hat,
		Headgear:   hat,
	}
}

func sideIdlePose(dir FacingDir) MotionPose {
	return MotionPose{Action: MotionIdle, Frame: "idle", Facing: dir, ScaleY: 1}
}

func sideWalkPose(dir FacingDir, phase int) MotionPose {
	return MotionPose{Action: MotionWalk, Frame: "walk1", Phase: phase, Facing: dir, ScaleY: 1}
}

func sideRunPose(dir FacingDir, phase int) MotionPose {
	return MotionPose{Action: MotionRun, Frame: "run1", Phase: phase, Facing: dir, ScaleY: 1}
}

// renderedHatLayerBounds returns the opaque bounding box of the hat layer
// contribution, measured by diffing the with-hat render against the same
// character with no hat (bald, so no hat-clipped hair interferes).
func renderedHatLayerBounds(t *testing.T, hat string, pose MotionPose) image.Rectangle {
	t.Helper()
	withHat := sideHatSpec(hat)
	ctrl := sideHatSpec(hat)
	ctrl.Head = ""
	ctrl.Headgear = ""
	w, err := RenderAvatarCPU(withHat, pose, 2)
	if err != nil {
		t.Fatalf("%s render: %v", hat, err)
	}
	c, err := RenderAvatarCPU(ctrl, pose, 2)
	if err != nil {
		t.Fatalf("%s control render: %v", hat, err)
	}
	minX, minY, maxX, maxY := w.Bounds().Dx(), w.Bounds().Dy(), -1, -1
	for y := 0; y < w.Bounds().Dy(); y++ {
		for x := 0; x < w.Bounds().Dx(); x++ {
			if w.NRGBAAt(x, y) == c.NRGBAAt(x, y) {
				continue
			}
			if x < minX {
				minX = x
			}
			if x > maxX {
				maxX = x
			}
			if y < minY {
				minY = y
			}
			if y > maxY {
				maxY = y
			}
		}
	}
	if maxX < minX || maxY < minY {
		t.Fatalf("%s rendered no hat layer pixels", hat)
	}
	return image.Rect(minX, minY, maxX+1, maxY+1)
}

// expectedIdleSideHatBounds computes where the committed side PNG must land in
// the idle right-facing render (zero head-anchor delta) through the exact
// runtime fitting transform.
func expectedIdleSideHatBounds(t *testing.T, hat string) image.Rectangle {
	t.Helper()
	spec := BaseCharacterSpec()
	fit := FittingOffsetsFor(spec, DirRight)
	src := decodeSidePNG(t, hat)
	w := LookupHeadWearable(hat)
	var sx, sy, pivotX, pivotY, dy float64
	switch w.Mode {
	case WearModeFullHelm:
		sx, sy = fit.HelmScaleX, fit.HelmScaleY
		pivotY = float64(LegacyWearableSockets.NeckY / 2)
		dy = float64(fit.HelmY)
	case WearModeHood:
		sx, sy = fit.HoodScaleX, fit.HoodScaleY
		pivotY = float64(LegacyWearableSockets.TopY)
		dy = float64(fit.HoodY)
	default:
		sx, sy = fit.CapScaleX, fit.CapScaleY
		pivotY = float64(LegacyWearableSockets.BrowLineY)
		dy = float64(fit.CapY)
	}
	pivotX = float64(spec.CanvasWidth) / 2
	minX, minY, maxX, maxY := spec.CanvasWidth, spec.CanvasHeight, -1, -1
	for ty := 0; ty < spec.CanvasHeight; ty++ {
		ry := int(math.Floor((float64(ty)-dy-pivotY)/sy + pivotY))
		if ry < src.Bounds().Min.Y || ry >= src.Bounds().Max.Y {
			continue
		}
		for tx := 0; tx < spec.CanvasWidth; tx++ {
			rx := int(math.Floor((float64(tx)-0-pivotX)/sx + pivotX))
			if rx < src.Bounds().Min.X || rx >= src.Bounds().Max.X {
				continue
			}
			if _, _, _, a := src.At(rx, ry).RGBA(); a == 0 {
				continue
			}
			if tx < minX {
				minX = tx
			}
			if tx > maxX {
				maxX = tx
			}
			if ty < minY {
				minY = ty
			}
			if ty > maxY {
				maxY = ty
			}
		}
	}
	if maxX < minX {
		t.Fatalf("%s expected idle bounds empty", hat)
	}
	return image.Rect(minX, minY, maxX+1, maxY+1)
}

func mirrorRectX(r image.Rectangle, width int) image.Rectangle {
	return image.Rect(width-r.Max.X, r.Min.Y, width-r.Min.X, r.Max.Y)
}

func layerBounds(t *testing.T, im *image.NRGBA) image.Rectangle {
	t.Helper()
	minX, minY, maxX, maxY := im.Bounds().Dx(), im.Bounds().Dy(), -1, -1
	for y := 0; y < im.Bounds().Dy(); y++ {
		for x := 0; x < im.Bounds().Dx(); x++ {
			if im.NRGBAAt(x, y).A == 0 {
				continue
			}
			if x < minX {
				minX = x
			}
			if x > maxX {
				maxX = x
			}
			if y < minY {
				minY = y
			}
			if y > maxY {
				maxY = y
			}
		}
	}
	if maxX < minX {
		t.Fatalf("empty layer bounds")
	}
	return image.Rect(minX, minY, maxX+1, maxY+1)
}

// TestSideHatTracksHeadInRunAndWalk asserts idle hats stay on their authored
// fitting anchor and walk/run side hats move forward by exactly the same delta
// as the face/hair/head reference (the projected body-pose head center used to
// place the procedural face, hair and beard layers), for both right-facing art
// and the mirrored left view.
func TestSideHatTracksHeadInRunAndWalk(t *testing.T) {
	charSpec := GetSpecForBodyType("balanced")
	idlePose := sideIdlePose(DirRight)
	walkPose := sideWalkPose(DirRight, 250)
	runPose := sideRunPose(DirRight, 250)
	runLiftPose := sideRunPose(DirRight, 0)

	if got := HeadAnchorDeltaForPose(idlePose, charSpec); got != image.Pt(0, 0) {
		t.Fatalf("idle head anchor delta = %v, want (0,0)", got)
	}
	if got := HeadAnchorDeltaForPose(walkPose, charSpec); got != image.Pt(2, 0) {
		t.Fatalf("walk head anchor delta = %v, want (2,0)", got)
	}
	if got := HeadAnchorDeltaForPose(runPose, charSpec); got != image.Pt(16, 0) {
		t.Fatalf("run head anchor delta = %v, want (16,0)", got)
	}
	if got := HeadAnchorDeltaForPose(runLiftPose, charSpec); got != image.Pt(14, 2) {
		t.Fatalf("run phase-0 head anchor delta = %v, want (14,2)", got)
	}

	// The procedural hair/face reference layers really do shift by the same
	// reference delta (they are re-rendered at the projected head center).
	hairIdle := layerBounds(t, RenderHairLayerCPU("short_spiky", "brown", idlePose, charSpec, false))
	for _, tc := range []struct {
		name string
		pose MotionPose
	}{
		{"walk", walkPose},
		{"run", runPose},
		{"run-lift", runLiftPose},
	} {
		ref := HeadAnchorDeltaForPose(tc.pose, charSpec)
		hairRun := layerBounds(t, RenderHairLayerCPU("short_spiky", "brown", tc.pose, charSpec, false))
		if shift := hairRun.Min.Sub(hairIdle.Min); shift != ref {
			t.Errorf("%s hair reference shift = %v, want %v", tc.name, shift, ref)
		}
	}

	for _, hat := range SideHeadgearIDs() {
		expectedIdle := expectedIdleSideHatBounds(t, hat)
		idleBox := renderedHatLayerBounds(t, hat, idlePose)
		if idleBox != expectedIdle {
			t.Errorf("%s idle right hat bounds = %v, want authored anchor %v", hat, idleBox, expectedIdle)
		}
		leftIdle := renderedHatLayerBounds(t, hat, sideIdlePose(DirLeft))
		wantLeftIdle := mirrorRectX(expectedIdle, BaseCharacterSpec().CanvasWidth)
		if leftIdle != wantLeftIdle {
			t.Errorf("%s idle left hat bounds = %v, want mirrored anchor %v", hat, leftIdle, wantLeftIdle)
		}

		for _, tc := range []struct {
			name   string
			pose   MotionPose
			anchor image.Point
		}{
			{"walk", walkPose, HeadAnchorDeltaForPose(walkPose, charSpec)},
			{"run", runPose, HeadAnchorDeltaForPose(runPose, charSpec)},
			{"run-lift", runLiftPose, HeadAnchorDeltaForPose(runLiftPose, charSpec)},
		} {
			ref := tc.anchor
			box := renderedHatLayerBounds(t, hat, tc.pose)
			if shift := box.Min.Sub(idleBox.Min); shift != ref {
				t.Errorf("%s %s right hat shift = %v, want face/head delta %v", hat, tc.name, shift, ref)
			}
			leftPose := tc.pose
			leftPose.Facing = DirLeft
			leftPose.FacingLeft = true
			leftBox := renderedHatLayerBounds(t, hat, leftPose)
			mirroredRef := image.Pt(-ref.X, ref.Y)
			if shift := leftBox.Min.Sub(leftIdle.Min); shift != mirroredRef {
				t.Errorf("%s %s left hat shift = %v, want mirrored face/head delta %v (idle=%v run=%v)", hat, tc.name, shift, mirroredRef, leftIdle, leftBox)
			}
		}
	}
}

// TestHatFollowsHeadInFrontAndBackRun keeps the up/down views consistent: the
// same smooth head-center delta is applied to front/back headgear too, so hats
// never detach from the body lean while idle remains on the authored anchor.
func TestHatFollowsHeadInFrontAndBackRun(t *testing.T) {
	charSpec := GetSpecForBodyType("balanced")
	for _, dir := range []FacingDir{DirDown, DirUp} {
		idlePose := sideIdlePose(dir)
		runPose := sideRunPose(dir, 250)
		ref := HeadAnchorDeltaForPose(runPose, charSpec)
		if ref == (image.Point{}) {
			t.Fatalf("dir %v run head anchor unexpectedly zero", dir)
		}
		for _, hat := range SideHeadgearIDs() {
			idleBox := renderedHatLayerBounds(t, hat, idlePose)
			runBox := renderedHatLayerBounds(t, hat, runPose)
			if shift := runBox.Min.Sub(idleBox.Min); shift != ref {
				t.Errorf("dir %v %s run hat shift = %v, want head delta %v", dir, hat, shift, ref)
			}
		}
	}
}
