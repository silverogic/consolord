package gfx

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"

	"github.com/hajimehoshi/ebiten/v2"
)

// WriteBaseMotionProof renders the bald body through baseRenderer and writes
// one PNG per pose. The poses come from HumanoidMotion, the same controller
// the printed keys trigger.
func WriteBaseMotionProof(dir string) error {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	g := &motionProof{dir: dir, poses: proofPoses()}
	ebiten.SetWindowSize(16, 16)
	ebiten.SetWindowTitle("base motion proof")
	if err := ebiten.RunGame(g); err != nil {
		return err
	}
	return g.err
}

func proofPoses() []struct {
	name string
	pose MotionPose
} {
	step := func(state MotionState, dx, dy float64, ticks int) MotionPose {
		m := NewHumanoidMotion(0)
		m.Trigger(state, dx, dy)
		for i := 0; i < ticks; i++ {
			m.Update()
		}
		return m.Pose(ticks)
	}
	idle := NewHumanoidMotion(0)
	idle.SetFacing(DirDown)
	return []struct {
		name string
		pose MotionPose
	}{
		{"idle", idle.Pose(8)},
		{"walk-a", MotionPose{Action: MotionWalk, Phase: 250, Facing: DirDown, ScaleY: 1}},
		{"walk-b", MotionPose{Action: MotionWalk, Phase: 750, Facing: DirDown, ScaleY: 1}},
		{"walk-south", MotionPose{Action: MotionWalk, Phase: 250, Facing: DirDown, ScaleY: 1}},
		{"run-a", MotionPose{Action: MotionRun, Phase: 250, Facing: DirDown, ScaleY: 1}},
		{"run-b", MotionPose{Action: MotionRun, Phase: 750, Facing: DirDown, ScaleY: 1}},
		{"sit", step(MotionSit, 0, 0, 32)},
		{"slash", step(MotionAttack, 0, 0, 8)},
		{"shoot", step(MotionBow, 0, 0, 32)},
		{"pull", step(MotionPull, 0, 0, 32)},
		{"lie", step(MotionSupine, 0, 0, 32)},
	}
}

type motionProof struct {
	dir   string
	poses []struct {
		name string
		pose MotionPose
	}
	err error
}

func (g *motionProof) Update() error {
	if g.err != nil {
		return ebiten.Termination
	}
	r := &baseRenderer{}
	var idle *image.NRGBA
	var walkA *image.NRGBA
	for _, item := range g.poses {
		frame := r.Render(item.pose)
		b := frame.Bounds()
		pix := make([]byte, 4*b.Dx()*b.Dy())
		frame.ReadPixels(pix)
		im := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
		copy(im.Pix, pix)
		if err := writeProofPNG(filepath.Join(g.dir, item.name+".png"), im); err != nil {
			g.err = err
			return ebiten.Termination
		}
		switch item.name {
		case "idle":
			idle = im
		case "walk-a":
			walkA = im
		case "walk-b":
			if n := proofDiff(walkA, im); n < 40 {
				g.err = fmt.Errorf("walk frames differ by only %d pixels", n)
				return ebiten.Termination
			}
		default:
			if idle != nil && proofDiff(idle, im) < 40 {
				g.err = fmt.Errorf("%s matches idle", item.name)
				return ebiten.Termination
			}
		}
	}
	return ebiten.Termination
}

func (g *motionProof) Draw(*ebiten.Image) {}

func (g *motionProof) Layout(_, _ int) (int, int) { return 16, 16 }

func writeProofPNG(path string, im image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, im)
}

func proofDiff(a, b *image.NRGBA) int {
	n := 0
	if len(a.Pix) != len(b.Pix) {
		return -1
	}
	for i := 0; i < len(a.Pix); i += 4 {
		if a.Pix[i] != b.Pix[i] || a.Pix[i+1] != b.Pix[i+1] || a.Pix[i+2] != b.Pix[i+2] || a.Pix[i+3] != b.Pix[i+3] {
			n++
		}
	}
	return n
}
