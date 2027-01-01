package gfx

import (
	"math"

	"github.com/silverogic/consolord/internal/ui"
)

// MotionState enumerates standardized character & creature animation states.
type MotionState int

const (
	MotionIdle MotionState = iota
	MotionWalk
	MotionAttack
	MotionTalk
)

// MotionPose is the resolved frame and spatial transform produced by any MotionController.
type MotionPose struct {
	Frame      string  // "idle", "walk1", "walk_mid", "walk2", "attack", "move"
	OffsetX    float64 // sub-tile horizontal interpolation offset (world px)
	OffsetY    float64 // sub-tile vertical interpolation offset (world px)
	Bob        float64 // subtle grounded vertical dip (<= 0.8px)
	ScaleY     float64 // gentle breathing squash/stretch
	FacingLeft bool
}

// MotionController is the shared animation interface implemented by players, layered NPCs, and monsters.
type MotionController interface {
	Update()
	Trigger(state MotionState, dx, dy float64)
	Pose(tick int) MotionPose
}

// HumanoidMotion implements MotionController for both player heroes and layered Paper-Doll NPCs.
type HumanoidMotion struct {
	State      MotionState
	Timer      int
	MaxTime    int
	StepCount  int
	DX, DY     float64
	FacingLeft bool
	PhaseShift float64
}

func NewHumanoidMotion(phaseShift float64) *HumanoidMotion {
	return &HumanoidMotion{
		State:      MotionIdle,
		PhaseShift: phaseShift,
	}
}

func (m *HumanoidMotion) Update() {
	if m.Timer > 0 {
		m.Timer--
		if m.Timer == 0 {
			m.State = MotionIdle
			m.DX, m.DY = 0, 0
		}
	}
}

func (m *HumanoidMotion) Trigger(state MotionState, dx, dy float64) {
	if dx < 0 {
		m.FacingLeft = true
	} else if dx > 0 {
		m.FacingLeft = false
	}
	m.State = state
	m.DX, m.DY = dx, dy
	switch state {
	case MotionWalk:
		m.StepCount++
		m.MaxTime = walkDuration
		m.Timer = walkDuration - 1
	case MotionAttack:
		m.MaxTime = 18
		m.Timer = 18
	case MotionTalk:
		m.MaxTime = 16
		m.Timer = 16
	default:
		m.Timer = 0
	}
}

func (m *HumanoidMotion) Pose(tick int) MotionPose {
	switch m.State {
	case MotionWalk:
		if m.Timer > 0 {
			offX, offY, bob, fIdx, scY := computeWalkTransform(m.Timer, m.StepCount, tick, m.DX, m.DY, 1.0)
			frame := "idle"
			switch fIdx {
			case 1:
				frame = "walk1"
			case 2:
				frame = "walk_mid"
			case 3:
				frame = "walk2"
			}
			return MotionPose{
				Frame:      frame,
				OffsetX:    offX,
				OffsetY:    offY,
				Bob:        bob,
				ScaleY:     scY,
				FacingLeft: m.FacingLeft,
			}
		}
	case MotionAttack:
		if m.Timer > 0 {
			return MotionPose{
				Frame:      "attack",
				ScaleY:     1.0,
				FacingLeft: m.FacingLeft,
			}
		}
	case MotionTalk:
		if m.Timer > 0 && m.MaxTime > 0 {
			prog := 1.0 - float64(m.Timer)/float64(m.MaxTime)
			return MotionPose{
				Frame:      "idle",
				Bob:        math.Sin(prog*math.Pi*2) * 0.6,
				ScaleY:     1.0 + 0.025*math.Sin(prog*math.Pi),
				FacingLeft: m.FacingLeft,
			}
		}
	}
	return MotionPose{
		Frame:      "idle",
		ScaleY:     1.0 + 0.012*math.Sin(float64(tick)*0.07+m.PhaseShift),
		FacingLeft: m.FacingLeft,
	}
}

// MonsterMotion implements MotionController for wandering wilds creatures.
type MonsterMotion struct {
	Timer      int
	DX, DY     float64
	FacingLeft bool
	PhaseShift float64
}

func (m *MonsterMotion) Update() {
	if m.Timer > 0 {
		m.Timer--
	}
}

func (m *MonsterMotion) Trigger(state MotionState, dx, dy float64) {
	if dx < 0 {
		m.FacingLeft = true
	} else if dx > 0 {
		m.FacingLeft = false
	}
	if state == MotionWalk {
		m.DX, m.DY = dx, dy
		m.Timer = monWalkDuration
	}
}

func (m *MonsterMotion) Pose(tick int) MotionPose {
	scaleY := 1.0 + 0.02*math.Sin(float64(tick)*0.07+m.PhaseShift)
	if m.Timer > 0 {
		prog := 1.0 - float64(m.Timer)/float64(monWalkDuration)
		rem := 1.0 - prog
		frame := "idle"
		if prog < 0.72 {
			frame = "move"
		}
		return MotionPose{
			Frame:      frame,
			OffsetX:    -m.DX * rem * float64(ui.TileSize),
			OffsetY:    -m.DY * rem * float64(ui.TileSize),
			ScaleY:     scaleY,
			FacingLeft: m.FacingLeft,
		}
	}
	return MotionPose{
		Frame:      "idle",
		ScaleY:     scaleY,
		FacingLeft: m.FacingLeft,
	}
}
