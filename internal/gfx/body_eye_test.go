package gfx

import (
	"bytes"
	"image"
	"testing"

	"github.com/silverogic/consolord/internal/data"
)

func TestEyeShapeRoundedCorners(t *testing.T) {
	for _, dir := range []FacingDir{DirDown, DirLeft, DirRight} {
		for _, blink := range []bool{false, true} {
			top := eyeTop
			if blink {
				top = eyeBlinkTop
			}
			xs := []int{sideEyeCenter - eyeHalfWidth, sideEyeCenter, sideEyeCenter + eyeHalfWidth}
			if dir == DirDown {
				xs = []int{10 + -eyeHalfWidth, 10, 10 + eyeHalfWidth}
			}
			for _, x := range xs {
				h := x - sideEyeCenter
				if dir == DirDown {
					h = x - 10
				}
				for _, y := range []int{top, top + 1, eyeBottom - 1, eyeBottom} {
					want := absPixel(h) <= eyeHalfWidth
					if absPixel(h) == eyeHalfWidth && (y == top || y == eyeBottom) {
						want = false
					}
					if got := isEyePixel(dir, x, y, blink); got != want {
						t.Fatalf("isEyePixel(dir=%v, x=%d, y=%d, blink=%v) = %v, want %v", dir, x, y, blink, got, want)
					}
				}
			}
			// Outside the eye rect stays clear.
			if isEyePixel(dir, 16, top-1, blink) || isEyePixel(dir, 16, eyeBottom+1, blink) {
				t.Fatalf("eye leaked outside vertical bounds for dir=%v blink=%v", dir, blink)
			}
		}
	}
	if isEyePixel(DirUp, 10, 5, false) || isEyePixel(DirUp, 16, 5, false) {
		t.Fatal("back view must not draw eyes")
	}
}

func TestRenderedEyesHaveRoundedCorners(t *testing.T) {
	const cx, cy = 64, 64
	skin := rgb(0xffbc83)

	render := func(dir FacingDir, blink bool) *image.NRGBA {
		dst := image.NewNRGBA(image.Rect(0, 0, 128, 160))
		drawHead(dst, image.Pt(cx, cy), dir, bodyPose{}, blink)
		return dst
	}
	assertEyeRect := func(t *testing.T, im *image.NRGBA, x0, x1, y0, y1 int, blink bool) {
		t.Helper()
		top := y0
		if blink {
			top = y0 + (eyeBlinkTop - eyeTop)
		}
		// Corners of the visible eye rectangle must be rounded away back to skin.
		for _, p := range []image.Point{
			{x0, top}, {x1, top}, {x0, y1}, {x1, y1},
		} {
			if got := im.NRGBAAt(p.X, p.Y); got != skin {
				t.Errorf("corner (%d,%d) = %v, want skin %v", p.X, p.Y, got, skin)
			}
		}
		// Interior, top/bottom center, and side midpoints stay solid eye color.
		midX := (x0 + x1) / 2
		midY := (top + y1) / 2
		for _, p := range []image.Point{
			{midX, top}, {midX, midY}, {midX, y1},
			{x0, midY}, {x1, midY},
		} {
			if got := im.NRGBAAt(p.X, p.Y); got != edge {
				t.Errorf("interior (%d,%d) = %v, want eye %v", p.X, p.Y, got, edge)
			}
		}
		if blink {
			for y := y0; y < top; y++ {
				if got := im.NRGBAAt(midX, y); got != skin {
					t.Errorf("blink should hide row y=%d, got %v", y, got)
				}
			}
		}
	}

	frontOpen := render(DirDown, false)
	assertEyeRect(t, frontOpen, cx-12, cx-8, cy+3, cy+12, false)
	assertEyeRect(t, frontOpen, cx+8, cx+12, cy+3, cy+12, false)

	frontBlink := render(DirDown, true)
	assertEyeRect(t, frontBlink, cx-12, cx-8, cy+3, cy+12, true)
	assertEyeRect(t, frontBlink, cx+8, cx+12, cy+3, cy+12, true)

	for _, dir := range []FacingDir{DirLeft, DirRight} {
		sideOpen := render(dir, false)
		assertEyeRect(t, sideOpen, cx+sideEyeCenter-eyeHalfWidth, cx+sideEyeCenter+eyeHalfWidth, cy+3, cy+12, false)

		sideBlink := render(dir, true)
		assertEyeRect(t, sideBlink, cx+sideEyeCenter-eyeHalfWidth, cx+sideEyeCenter+eyeHalfWidth, cy+3, cy+12, true)
	}

	// Back view has no eye pixels at the eye coordinates.
	back := render(DirUp, false)
	if got := back.NRGBAAt(cx+10, cy+8); got == edge {
		t.Fatal("DirUp must not draw eye pixels")
	}

	// Rendering stays deterministic.
	if !bytes.Equal(frontOpen.Pix, render(DirDown, false).Pix) {
		t.Fatal("front open render is not deterministic")
	}
	if !bytes.Equal(frontBlink.Pix, render(DirDown, true).Pix) {
		t.Fatal("front blink render is not deterministic")
	}
	if !bytes.Equal(BaseMotionImage(MotionPose{Action: MotionIdle, Facing: DirDown, ScaleY: 1}).Pix,
		BaseMotionImage(MotionPose{Action: MotionIdle, Facing: DirDown, ScaleY: 1}).Pix) {
		t.Fatal("BaseMotionImage front idle is not deterministic")
	}
}

// TestSideProfileEyeKeepsSkinBufferBeforeOutline guards the side-profile eye from
// sitting flush against the front face outline (which made it read as creepy).
// At the in-game 72px display height (72/160 scale) the skin gap must be ~2px,
// which is ~4.5 atlas pixels on the 128x160 canvas.
func TestSideProfileEyeKeepsSkinBufferBeforeOutline(t *testing.T) {
	const minBufferPx = 4.5 // 2 display px at 72px sprite height
	skin := rgb(0xffbc83)

	for _, body := range AllBodyTypes {
		spec := data.AvatarSpec{BodyType: body, Skin: "warm", Face: "calm"}
		for _, dir := range []FacingDir{DirRight, DirLeft} {
			pose := MotionPose{Action: MotionIdle, Frame: "idle", ScaleY: 1, Facing: dir, FacingLeft: dir == DirLeft}
			im, err := RenderAvatarCPU(spec, pose, 2)
			if err != nil {
				t.Fatalf("%s/%v: %v", body, dir, err)
			}
			w := im.Bounds().Dx()
			hc := headCenterForPose(pose, GetSpecForBodyType(body))
			step := 1
			if dir == DirLeft {
				step = -1
			}
			minBuf := 1 << 30
			for y := hc.Y + eyeTop + 1; y <= hc.Y+eyeBottom-1; y++ {
				// Outer edge column of the 5px-wide eye on the front side of the face.
				var eyeOuterX int
				if dir == DirRight {
					eyeOuterX = hc.X + sideEyeCenter + eyeHalfWidth
				} else {
					eyeOuterX = (w - 1) - (hc.X + sideEyeCenter + eyeHalfWidth)
				}
				if got := im.NRGBAAt(eyeOuterX, y); got != edge {
					t.Fatalf("%s/%v eye missing at (%d,%d): got %v", body, dir, eyeOuterX, y, got)
				}
				buf := 0
				x := eyeOuterX + step
				for ; x >= 0 && x < w; x += step {
					if im.NRGBAAt(x, y) != skin {
						break
					}
					buf++
				}
				// The buffer must end at an opaque dark outline pixel, not empty canvas.
				if c := im.NRGBAAt(x, y); c.A == 0 || c.R > 64 || c.G > 64 || c.B > 64 {
					t.Fatalf("%s/%v eye row %d buffer ended at non-outline pixel (%d,%d)=%v", body, dir, y, x, y, c)
				}
				if buf < minBuf {
					minBuf = buf
				}
			}
			if float64(minBuf) < minBufferPx {
				t.Fatalf("%s/%v side eye skin buffer = %d atlas px (%.2f display px at 72px), want >= %.2f atlas px",
					body, dir, minBuf, float64(minBuf)*72.0/160.0, minBufferPx)
			}
		}
	}

	// Front view eyes stay at their original ±10 atlas centers with rounded corners;
	// back view draws no eyes.
	bald := data.AvatarSpec{BodyType: "balanced", Skin: "warm", Face: "calm"}
	frontPose := MotionPose{Action: MotionIdle, Frame: "idle", ScaleY: 1, Facing: DirDown}
	front, err := RenderAvatarCPU(bald, frontPose, 2)
	if err != nil {
		t.Fatal(err)
	}
	hc := headCenterForPose(frontPose, BaseCharacterSpec())
	for _, sign := range []int{-1, 1} {
		ex := hc.X + sign*10
		if got := front.NRGBAAt(ex, hc.Y+eyeTop+2); got != edge {
			t.Errorf("front eye center (%d,%d) = %v, want %v", ex, hc.Y+eyeTop+2, got, edge)
		}
		if got := front.NRGBAAt(ex+sign*eyeHalfWidth, hc.Y+eyeTop); got == edge {
			t.Errorf("front eye corner (%d,%d) must stay rounded, got %v", ex+sign*eyeHalfWidth, hc.Y+eyeTop, got)
		}
	}
	if isEyePixel(DirUp, 10, 7, false) || isEyePixel(DirUp, sideEyeCenter, 7, false) {
		t.Error("back view must not draw eyes")
	}
}
