package gfx

import (
	"image"
	"math"
	"testing"
)

func TestWalkStaysUnderBody(t *testing.T) {
	dirs := []FacingDir{DirDown, DirUp, DirRight, DirLeft}
	for _, phase := range []int{0, 125, 250, 375, 500, 625, 750, 875} {
		b := solveBody(MotionWalk, float64(phase)/1000)
		for i := 0; i < 2; i++ {
			dz := b.ankle[i].z - b.hip.z
			if dz > 1.2 || dz < -1.2 {
				t.Fatalf("phase %d leg %d leads hip by %.2f", phase, i, dz)
			}
		}
		for _, dir := range dirs {
			im := baseFrame(MotionPose{Action: MotionWalk, Phase: phase, Facing: dir, ScaleY: 1})
			if n := countOrphans(im); n != 0 {
				t.Fatalf("phase %d dir %d has %d orphan pixels", phase, dir, n)
			}
			hip := b.project(b.hip, dir)
			chest := b.project(b.chest, dir)
			for i := 0; i < 2; i++ {
				foot := b.project(b.ankle[i], dir)
				if absPixel(foot.X-hip.X) > 8 || absPixel(foot.X-chest.X) > 10 {
					t.Fatalf("phase %d dir %d leg %d foot %v hip %v chest %v", phase, dir, i, foot, hip, chest)
				}
			}
		}
	}
}

func TestWalkStepIsVisible(t *testing.T) {
	spec := BaseCharacterSpec()
	lx0, lx1 := spec.CanvasWidth*96/256, spec.CanvasWidth*128/256
	rx0, rx1 := spec.CanvasWidth*132/256, spec.CanvasWidth*168/256
	walk := baseFrame(MotionPose{Action: MotionWalk, Phase: 250, Facing: DirDown, ScaleY: 1})
	if d := footBottom(walk, lx0, lx1) - footBottom(walk, rx0, rx1); d < 2 {
		t.Fatalf("south walk step is only %d px", d)
	}
	other := baseFrame(MotionPose{Action: MotionWalk, Phase: 750, Facing: DirDown, ScaleY: 1})
	if d := footBottom(other, rx0, rx1) - footBottom(other, lx0, lx1); d < 2 {
		t.Fatalf("south walk other step is only %d px", d)
	}
	run := baseFrame(MotionPose{Action: MotionRun, Phase: 250, Facing: DirDown, ScaleY: 1})
	if d := footBottom(run, lx0, lx1) - footBottom(run, rx0, rx1); d < 4 {
		t.Fatalf("south run step is only %d px", d)
	}
	planted := baseFrame(MotionPose{Action: MotionWalk, Phase: 0, Facing: DirDown, ScaleY: 1})
	if d := footBottom(planted, lx0, lx1) - footBottom(planted, rx0, rx1); d > 1 || d < -1 {
		t.Fatalf("planted feet differ by %d px", d)
	}
}

func footBottom(im *image.NRGBA, x0, x1 int) int {
	best := 0
	for y := im.Rect.Min.Y; y < im.Rect.Max.Y; y++ {
		for x := x0; x < x1; x++ {
			if im.NRGBAAt(x, y).A > 0 {
				best = y
			}
		}
	}
	return best
}

func TestOuterOutlineIsBlack(t *testing.T) {
	poses := []MotionPose{
		{Action: MotionIdle, Phase: 0, Facing: DirDown, ScaleY: 1},
		{Action: MotionWalk, Phase: 250, Facing: DirDown, ScaleY: 1},
		{Action: MotionRun, Phase: 250, Facing: DirDown, ScaleY: 1},
	}
	for _, pose := range poses {
		im := baseFrame(pose)
		n := 0
		w, h := im.Rect.Dx(), im.Rect.Dy()
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				o := y*im.Stride + x*4
				if im.Pix[o+3] == 0 {
					continue
				}
				if !touchesClear(im, x, y) {
					continue
				}
				n++
				if im.Pix[o] != 0 || im.Pix[o+1] != 0 || im.Pix[o+2] != 0 {
					t.Fatalf("pose %v outline at %d,%d is %d,%d,%d", pose.Action, x, y, im.Pix[o], im.Pix[o+1], im.Pix[o+2])
				}
			}
		}
		if n < 100 {
			t.Fatalf("pose %v has only %d outline pixels", pose.Action, n)
		}
	}
}

func touchesClear(im *image.NRGBA, x, y int) bool {
	w, h := im.Rect.Dx(), im.Rect.Dy()
	for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
		xx, yy := x+d[0], y+d[1]
		if xx < 0 || yy < 0 || xx >= w || yy >= h || im.Pix[yy*im.Stride+xx*4+3] == 0 {
			return true
		}
	}
	return false
}

func TestStraightColumns(t *testing.T) {
	actions := []MotionState{MotionIdle, MotionWalk, MotionRun, MotionSit, MotionAttack, MotionBow, MotionPull, MotionSupine}
	for _, action := range actions {
		for _, phase := range []int{0, 250, 500, 750} {
			b := solveBody(action, float64(phase)/1000)
			for i := 0; i < 2; i++ {
				if math.Abs(b.knee[i].x-b.ankle[i].x) > 0.45 || math.Abs(b.ankle[i].x-b.pelvis[i].x) > 0.45 {
					t.Fatalf("%v phase %d leg %d pelvis %.2f knee %.2f ankle %.2f", action, phase, i, b.pelvis[i].x, b.knee[i].x, b.ankle[i].x)
				}
			}
		}
	}
}

func countOrphans(im *image.NRGBA) int {
	w, h := im.Rect.Dx(), im.Rect.Dy()
	seen := make([]byte, w*h)
	n := 0
	var stack []int
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			i := y*w + x
			if seen[i] != 0 || im.Pix[y*im.Stride+x*4+3] == 0 {
				continue
			}
			size := 0
			stack = append(stack[:0], i)
			seen[i] = 1
			for len(stack) > 0 {
				p := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				size++
				cx, cy := p%w, p/w
				for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
					nx, ny := cx+d[0], cy+d[1]
					if nx < 0 || ny < 0 || nx >= w || ny >= h {
						continue
					}
					j := ny*w + nx
					if seen[j] != 0 || im.Pix[ny*im.Stride+nx*4+3] == 0 {
						continue
					}
					seen[j] = 1
					stack = append(stack, j)
				}
			}
			if size <= 6 {
				n += size
			}
		}
	}
	return n
}
