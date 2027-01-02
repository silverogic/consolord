package gfx

import (
	"bytes"
	"image"
	"testing"
)

func TestEyeShapeRoundedCorners(t *testing.T) {
	for _, dir := range []FacingDir{DirDown, DirLeft, DirRight} {
		for _, blink := range []bool{false, true} {
			top := eyeTop
			if blink {
				top = eyeBlinkTop
			}
			xs := []int{16 + -eyeHalfWidth, 16, 16 + eyeHalfWidth}
			if dir == DirDown {
				xs = []int{10 + -eyeHalfWidth, 10, 10 + eyeHalfWidth}
			}
			for _, x := range xs {
				h := x - 16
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
		assertEyeRect(t, sideOpen, cx+14, cx+18, cy+3, cy+12, false)

		sideBlink := render(dir, true)
		assertEyeRect(t, sideBlink, cx+14, cx+18, cy+3, cy+12, true)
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
