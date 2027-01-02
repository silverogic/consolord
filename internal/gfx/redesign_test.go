package gfx

import (
	"image"
	"math"
	"testing"

	"github.com/silverogic/consolord/internal/game"
)

func TestStrideContacts(t *testing.T) {
	for _, dir := range []FacingDir{DirRight, DirLeft, DirDown, DirUp} {
		m := NewHumanoidMotion(0)
		m.SetFacing(dir)
		m.State = MotionWalk
		m.MaxTime = walkDuration
		m.DX = 1
		if dir == DirUp || dir == DirDown {
			m.DX = 0
			m.DY = 1
		}
		if dir == DirUp {
			m.DY = -1
		}
		var last string
		var first float64
		count := 0
		for tick := 0; tick < walkDuration*2; tick++ {
			m.steps = tick / walkDuration
			m.Timer = walkDuration - tick%walkDuration
			p := m.Pose(tick)
			if p.Rig.Weapon.DX != p.Rig.RightArm.DX || p.Rig.Weapon.DY != p.Rig.RightArm.DY {
				t.Fatal("weapon left cuff")
			}
			if im := BaseMotionImage(p); im.Bounds() != image.Rect(0, 0, PaperDollW, PaperDollH) {
				t.Fatalf("BaseMotionImage bounds = %v, want %dx%d", im.Bounds(), PaperDollW, PaperDollH)
			}
			pos := p.OffsetX*4 + math.Round(p.FootShift.DX)*72/160
			if m.DY != 0 {
				pos = p.OffsetY*4 - p.Bob*4 + footBaseline(p) + math.Round(p.FootShift.DY)*72/160
			}
			if last != p.Frame {
				first = pos
				last = p.Frame
				count++
			}
			if math.Abs(pos-first) > 2 {
				t.Fatalf("%v %s drifts %.1f px", dir, p.Frame, pos-first)
			}
		}
		if count != 8 {
			t.Fatalf("%d poses", count)
		}
	}
}

func TestGroundTransitions(t *testing.T) {
	e := &game.TileMap{BaseTiles: [][]rune{[]rune("~."), []rune("..")}}
	for y, row := range e.BaseTiles {
		for x, c := range row {
			if (terrainWeight(e, x*32+16, y*32+16, true) > 490) != (c == '~') {
				t.Fatal("incorrect terrain centre")
			}
		}
	}
	if terrainWeight(e, 32, 32, true) != 256 {
		t.Fatal("diagonal corner not rounded")
	}
}

func TestImpactTiming(t *testing.T) {
	for tick, want := range map[int]float64{0: 0, 6: -12, 10: 150, 11: 150, 20: 0} {
		if math.Abs(meleeDisplacement(float64(tick)/20)-want) > .01 {
			t.Fatal(tick)
		}
	}
}
