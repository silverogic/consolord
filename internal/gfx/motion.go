package gfx

import (
	"fmt"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/silverogic/consolord/internal/ui"
)

// MotionState enumerates standardized character & creature animation states.
type MotionState int

const (
	MotionIdle MotionState = iota
	MotionWalk
	MotionAttack
	MotionTalk
	MotionHurt
	MotionRun
	MotionSit
	MotionStand
	MotionBow
	MotionPull
	MotionSupine
)

// Sit transition timings (ticks @60fps, ~0.10s each, matching plan §3.5).
const (
	sitDownFrames = 6
	standFrames   = 6
)

// PartOffset defines per-layer pixel offset & subtle tilt for MapleStory-style rigged animation.
type PartOffset struct {
	DX, DY float64
	Angle  float64 // radians (weapon swing / arm sway)
}

// RigPose describes the anatomical pose of every Paper-Doll layer at a given progress (0..1).
type RigPose struct {
	Head     PartOffset
	Face     PartOffset
	Torso    PartOffset
	LeftArm  PartOffset
	RightArm PartOffset
	LeftLeg  PartOffset
	RightLeg PartOffset
	Weapon   PartOffset
	Back     PartOffset
	RootBob  float64
	ScaleY   float64
	Blink    bool
}

// MotionClip is an extensible interface for any named character motion (idle, walk, attack, talk, hurt).
type MotionClip interface {
	Name() string
	Duration() int
	Loop() bool
	Evaluate(progress float64, stepIndex int) RigPose
}

// MotionPose is the resolved frame, rigged anatomy pose, and spatial transform produced by any MotionController.
type MotionPose struct {
	Action MotionState
	Phase  int // normalized action time in thousandths

	Frame      string     // "idle", "walk1", "walk_mid", "walk2", "attack", "move", "hurt"
	FootShift  PartOffset // sub-frame boot correction in canonical sprite pixels
	Rig        RigPose
	OffsetX    float64   // sub-tile horizontal interpolation offset (world px)
	OffsetY    float64   // sub-tile vertical interpolation offset (world px)
	Bob        float64   // subtle grounded vertical dip (<= 0.8px)
	ScaleY     float64   // strictly 1.0 (zero rubbery stretching)
	Facing     FacingDir // 4-directional facing (DirRight, DirLeft, DirDown, DirUp)
	FacingLeft bool      // true when Facing == DirLeft
	Sit        float64   // seated blend 0..1 for MotionSit/MotionStand
}

// MotionController is the shared animation interface implemented by players, layered NPCs, and monsters.
type MotionController interface {
	Update()
	Trigger(state MotionState, dx, dy float64)
	Pose(tick int) MotionPose
	IsMoving() bool
	StepCount() int
	Facing() FacingDir
	SetFacing(dir FacingDir)
	FacingLeft() bool
	SetFacingLeft(left bool)
}

// CharacterRenderer renders a character sprite for any given MotionPose (implemented by PaperDollRenderer).
type CharacterRenderer interface {
	Render(pose MotionPose) *ebiten.Image
}

// --- Built-in MotionClip Implementations (Idle, Walk, Attack, Talk, Hurt) ---

type IdleClip struct{}

func (IdleClip) Name() string  { return "idle" }
func (IdleClip) Duration() int { return 96 }
func (IdleClip) Loop() bool    { return true }
func (IdleClip) Evaluate(progress float64, _ int) RigPose {
	// Classic 16-bit pixel-art idle: feet stay 100% planted (ScaleY = 1.0, zero rubber stretch),
	// while chest/head/weapon step crisply up by exact integer 1px on inhale + periodic eye blink.
	step := 0.0
	if progress >= 0.35 && progress < 0.78 {
		step = -0.5 // *2 in PaperDollComposer = exact -1px integer shift
	}
	headOff := PartOffset{DY: step}
	return RigPose{
		Head:     headOff,
		Face:     headOff,
		Torso:    PartOffset{DY: step},
		LeftArm:  PartOffset{DY: step},
		RightArm: PartOffset{DY: step},
		Weapon:   PartOffset{DY: step},
		Back:     PartOffset{DY: step},
		ScaleY:   1.0,
		Blink:    progress > 0.91 && progress < 0.96,
	}
}

type WalkClip struct{}

func (WalkClip) Name() string  { return "walk" }
func (WalkClip) Duration() int { return walkDuration }
func (WalkClip) Loop() bool    { return false }
func (WalkClip) Evaluate(progress float64, stepIndex int) RigPose {
	// Alternating left/right stride sign with unhurried 3-beat weight transfer
	sign := 1.0
	if stepIndex%2 == 1 {
		sign = -1.0
	}
	swing := math.Sin(progress*math.Pi) * sign
	// Subtle grounded vertical cadence (exact 1px dip at mid-stride peak)
	bob := 0.0
	if progress >= 0.22 && progress <= 0.76 {
		bob = 0.5
	}
	headOff := PartOffset{DX: swing * 0.25, DY: -bob}
	return RigPose{
		Head:     headOff,
		Face:     headOff,
		Torso:    PartOffset{DX: swing * 0.25, DY: -bob},
		LeftLeg:  PartOffset{DX: -swing * 2.2, DY: -math.Max(0, swing) * 2.2},
		RightLeg: PartOffset{DX: swing * 2.2, DY: -math.Max(0, -swing) * 2.2},
		LeftArm:  PartOffset{DX: -swing * 1.4, DY: -bob * 0.5},
		RightArm: PartOffset{DX: swing * 1.4, DY: -bob * 0.5},
		Weapon:   PartOffset{DX: swing * 1.1, DY: -bob * 0.5, Angle: swing * 0.07},
		Back:     PartOffset{DX: -1.1 - math.Abs(swing)*0.9, DY: -bob * 0.5},
		RootBob:  bob,
		ScaleY:   1.0,
	}
}

type AttackClip struct{}

func (AttackClip) Name() string  { return "attack" }
func (AttackClip) Duration() int { return AttackDurationTicks }
func (AttackClip) Loop() bool    { return false }
func (AttackClip) Evaluate(progress float64, _ int) RigPose {
	p := clamp01(progress)
	// The lunge arc stays locked to meleeDisplacement (combat FX + impact
	// timing tests); the weapon angle follows the WP-7 four-key curve.
	arc := meleeDisplacement(p) / 150
	blade := attackBladeAngle(p, DirRight)
	return RigPose{
		Head:     PartOffset{DX: arc * 1.5, DY: -arc * 0.5},
		Face:     PartOffset{DX: arc * 1.5, DY: -arc * 0.5},
		Torso:    PartOffset{DX: arc * 2.0},
		LeftArm:  PartOffset{DX: -arc * 1.5, DY: -arc * 1.0},
		RightArm: PartOffset{DX: arc * 4.5, DY: -arc * 3.5},
		Weapon:   PartOffset{DX: arc * 4.5, DY: -arc * 3.5, Angle: blade},
		LeftLeg:  PartOffset{DX: -arc * 1.2},
		RightLeg: PartOffset{DX: arc * 2.0},
		Back:     PartOffset{DX: -arc * 2.5},
		ScaleY:   1.0,
	}
}

type TalkClip struct{}

func (TalkClip) Name() string  { return "talk" }
func (TalkClip) Duration() int { return 18 }
func (TalkClip) Loop() bool    { return false }
func (TalkClip) Evaluate(progress float64, _ int) RigPose {
	nod := math.Sin(progress * math.Pi * 2)
	return RigPose{
		Head:     PartOffset{DY: nod * 1.0},
		Face:     PartOffset{DY: nod * 1.0},
		RightArm: PartOffset{DX: math.Abs(nod) * 0.8, DY: -math.Abs(nod) * 1.0},
		Weapon:   PartOffset{DX: math.Abs(nod) * 0.8, DY: -math.Abs(nod) * 1.0},
		RootBob:  0,
		ScaleY:   1.0,
	}
}

type HurtClip struct{}

func (HurtClip) Name() string  { return "hurt" }
func (HurtClip) Duration() int { return 14 }
func (HurtClip) Loop() bool    { return false }
func (HurtClip) Evaluate(progress float64, _ int) RigPose {
	recoil := math.Sin(progress * math.Pi)
	return RigPose{
		Head:     PartOffset{DX: -recoil * 2.2, DY: -recoil * 0.6},
		Face:     PartOffset{DX: -recoil * 2.2, DY: -recoil * 0.6},
		Torso:    PartOffset{DX: -recoil * 1.8},
		LeftArm:  PartOffset{DX: -recoil * 2.0, DY: -recoil * 1.5},
		RightArm: PartOffset{DX: -recoil * 1.5, DY: -recoil * 1.5},
		Weapon:   PartOffset{DX: -recoil * 1.5, DY: -recoil * 1.5},
		ScaleY:   1.0,
	}
}

// MotionRegistry maps MotionState values to extensible MotionClip implementations.
type MotionRegistry struct {
	clips map[MotionState]MotionClip
}

func DefaultMotionRegistry() *MotionRegistry {
	return &MotionRegistry{
		clips: map[MotionState]MotionClip{
			MotionIdle:   IdleClip{},
			MotionWalk:   WalkClip{},
			MotionAttack: AttackClip{},
			MotionTalk:   TalkClip{},
			MotionHurt:   HurtClip{},
			MotionSit:    SitClip{},
			MotionStand:  SitClip{},
			MotionSupine: LyingClip{},
			MotionBow:    BowClip{},
			MotionPull:   PullClip{},
		},
	}
}

func (r *MotionRegistry) Register(state MotionState, clip MotionClip) {
	r.clips[state] = clip
}

func (r *MotionRegistry) Get(state MotionState) MotionClip {
	if c, ok := r.clips[state]; ok {
		return c
	}
	return IdleClip{}
}

// HumanoidMotion implements MotionController for both player heroes and layered Paper-Doll NPCs.
type HumanoidMotion struct {
	Registry   *MotionRegistry
	State      MotionState
	Timer      int
	MaxTime    int
	steps      int
	DX, DY     float64
	facing     FacingDir
	PhaseShift float64
	Run        bool // base body only: play the run sheet during a walk step
}

func NewHumanoidMotion(phaseShift float64) *HumanoidMotion {
	return &HumanoidMotion{
		Registry:   DefaultMotionRegistry(),
		State:      MotionIdle,
		facing:     DirDown,
		PhaseShift: phaseShift,
	}
}

func (m *HumanoidMotion) IsMoving() bool {
	return (m.State == MotionWalk || m.State == MotionRun) && m.Timer > 0
}
func (m *HumanoidMotion) StepCount() int        { return m.steps }
func (m *HumanoidMotion) Facing() FacingDir     { return m.facing }
func (m *HumanoidMotion) SetFacing(d FacingDir) { m.facing = d }
func (m *HumanoidMotion) FacingLeft() bool      { return m.facing == DirLeft }
func (m *HumanoidMotion) SetFacingLeft(l bool) {
	if l {
		m.facing = DirLeft
	} else {
		m.facing = DirRight
	}
}

func (m *HumanoidMotion) Reset() {
	m.State = MotionIdle
	m.Timer = 0
	m.DX, m.DY = 0, 0
}

func (m *HumanoidMotion) Update() {
	if m.Timer > 0 {
		m.Timer--
		if m.Timer == 0 {
			if m.State == MotionSit {
				// Seated idle loop persists until StandUp/Trigger(MotionStand).
				m.DX, m.DY = 0, 0
				return
			}
			m.State = MotionIdle
			m.DX, m.DY = 0, 0
		}
	}
}

func (m *HumanoidMotion) Trigger(state MotionState, dx, dy float64) {
	if dx < 0 {
		m.facing = DirLeft
	} else if dx > 0 {
		m.facing = DirRight
	} else if dy < 0 {
		m.facing = DirUp
	} else if dy > 0 {
		m.facing = DirDown
	}
	m.State = state
	m.DX, m.DY = dx, dy
	clip := m.Registry.Get(state)
	dur := clip.Duration()
	switch state {
	case MotionWalk, MotionRun:
		if state == MotionRun {
			dur = 9
		}
		m.steps++
		m.MaxTime = dur
		// Start immediately at frame 1 of stride (dur-1) for zero 1-frame keypress freeze
		m.Timer = max(1, dur-1)
	case MotionSit:
		m.MaxTime = sitDownFrames
		m.Timer = sitDownFrames
	case MotionStand:
		m.MaxTime = standFrames
		m.Timer = standFrames
	case MotionSupine, MotionBow, MotionPull:
		m.MaxTime = 64
		m.Timer = 64
	case MotionAttack, MotionTalk, MotionHurt:
		m.MaxTime = dur
		m.Timer = dur
	default:
		m.MaxTime = dur
		m.Timer = 0
	}
}

var strideFrames = [8]string{"stride0", "stride1", "stride2", "stride3", "stride4", "stride5", "stride6", "stride7"}

func stridePhase(elapsed, steps int) int { return steps%2*4 + min(3, max(0, elapsed)*4/walkDuration) }

// Cancel root travel while a contact drawing is held. Sprites are 160px
// high in the atlas and 72px high in the world. Mirroring happens later.
func footShift(elapsed int, dir FacingDir, bob float64) PartOffset {
	phase := stridePhase(elapsed, 0)
	mid := [4]float64{2, 5, 8.5, 12}[phase]
	travel := (mid - float64(elapsed)) * 32 * 160 / (walkDuration * 72)
	p := PartOffset{DY: bob*4*160/72 - 6}
	switch dir {
	case DirUp:
		p.DY -= travel
	case DirDown:
		p.DY += travel
	default:
		p.DX = travel
	}
	return p
}
func (m *HumanoidMotion) Pose(tick int) MotionPose {
	clip := m.Registry.Get(m.State)
	if m.State == MotionSit {
		if m.Timer > 0 && m.MaxTime > 0 {
			prog := 1.0 - float64(m.Timer)/float64(m.MaxTime)
			sitAmt := smoothStep(clamp01(prog))
			return MotionPose{
				Action: MotionSit, Phase: int(prog * 1000), Frame: "sit",
				Rig: RigPose{ScaleY: 1}, ScaleY: 1, Sit: sitAmt,
				Facing: m.facing, FacingLeft: m.facing == DirLeft,
			}
		}
		// Seated idle loop: 120-tick breathing cycle + periodic eye blink.
		dur := float64(max(1, clip.Duration()))
		prog := math.Mod(float64(tick)+m.PhaseShift*15.0, dur) / dur
		rig := clip.Evaluate(prog, m.steps)
		if rig.ScaleY == 0 {
			rig.ScaleY = 1
		}
		rig.Blink = (tick+int(m.PhaseShift*31))%191 >= 185
		return MotionPose{
			Action: MotionSit, Phase: int(prog * 1000), Frame: "sit",
			Rig: rig, ScaleY: rig.ScaleY, Sit: 1,
			Facing: m.facing, FacingLeft: m.facing == DirLeft,
		}
	}
	if m.State == MotionStand && m.Timer > 0 && m.MaxTime > 0 {
		prog := 1.0 - float64(m.Timer)/float64(m.MaxTime)
		frame := "idle"
		if prog < 0.5 {
			frame = "sit"
		}
		return MotionPose{
			Action: MotionStand, Phase: int(prog * 1000), Frame: frame,
			Rig: RigPose{ScaleY: 1}, ScaleY: 1, Sit: 1 - smoothStep(clamp01(prog)),
			Facing: m.facing, FacingLeft: m.facing == DirLeft,
		}
	}
	if m.IsMoving() {
		offX, offY, bob, _, scY := computeWalkTransform(m.Timer, m.steps, tick, m.DX, m.DY, 1.0)
		prog := 1.0 - float64(m.Timer)/float64(max(1, m.MaxTime))
		if m.State == MotionRun {
			offX = -m.DX * (1 - prog) * float64(ui.TileSize)
			offY = -m.DY * (1 - prog) * float64(ui.TileSize)
		}
		rig := clip.Evaluate(prog, m.steps)
		phase := stridePhase(m.MaxTime-m.Timer, m.steps)
		frame := strideFrames[phase]
		if m.Run {
			frame = fmt.Sprintf("run%d", phase/2)
		}
		// The baked lower body encodes both legs. Offset the sleeves in counterphase.
		swing := math.Cos(float64(phase) * math.Pi / 4)
		if m.facing == DirUp || m.facing == DirDown {
			swing *= .55
		}
		rig.LeftArm = PartOffset{DX: 2 * swing, DY: -math.Abs(swing) * .6}
		rig.RightArm = PartOffset{DX: -2 * swing, DY: -math.Abs(swing) * .6}
		rig.Weapon.DX = rig.RightArm.DX
		rig.Weapon.DY = rig.RightArm.DY
		rig.Weapon.Angle = -swing * .075
		rig.Back.DX = -math.Cos(float64(phase)*math.Pi/4-math.Pi/7) * 1.5
		// Decouple gait animation cadence from single-tile travel speed:
		// 1 full left+right gait cycle spans 2 tile steps (50% slower cadence, 2x period:
		// walk = 28 ticks/cycle, run = 18 ticks/cycle) while keeping move speed unchanged.
		gaitPhase := int(((float64(m.steps%2)+prog)*0.5)*1000) % 1000
		return MotionPose{
			Action: m.State, Phase: gaitPhase, Frame: frame, FootShift: footShift(m.MaxTime-m.Timer, m.facing, bob),
			Rig:        rig,
			OffsetX:    offX,
			OffsetY:    offY,
			Bob:        bob,
			ScaleY:     scY,
			Facing:     m.facing,
			FacingLeft: m.facing == DirLeft,
		}
	}
	if m.State != MotionIdle && m.Timer > 0 && m.MaxTime > 0 {
		prog := 1.0 - float64(m.Timer)/float64(m.MaxTime)
		rig := clip.Evaluate(prog, m.steps)
		frame := clip.Name()
		if m.State == MotionTalk {
			frame = "idle"
		}
		return MotionPose{
			Action: m.State, Phase: int(prog * 1000), Frame: frame,
			Rig:        rig,
			Bob:        rig.RootBob,
			ScaleY:     rig.ScaleY,
			Facing:     m.facing,
			FacingLeft: m.facing == DirLeft,
		}
	}
	// Looping idle pixel-step breathing & periodic natural eye blink
	idleClip := m.Registry.Get(MotionIdle)
	dur := float64(max(1, idleClip.Duration()))
	prog := math.Mod(float64(tick)+m.PhaseShift*15.0, dur) / dur
	rig := idleClip.Evaluate(prog, m.steps)
	rig.Blink = (tick+int(m.PhaseShift*31))%191 >= 185
	rig.Back.DX = math.Sin(float64(tick)*.045+m.PhaseShift) * .55
	return MotionPose{
		Frame:      "idle",
		Rig:        rig,
		ScaleY:     rig.ScaleY,
		Facing:     m.facing,
		FacingLeft: m.facing == DirLeft,
	}
}

// DirectionalClip handles static directional poses (sit, bow, lying)
type DirectionalClip struct {
	name string
}

func (d DirectionalClip) Name() string  { return d.name }
func (d DirectionalClip) Duration() int { return 1 }
func (d DirectionalClip) Loop() bool    { return false }
func (d DirectionalClip) Evaluate(progress float64, _ int) RigPose {
	return RigPose{ScaleY: 1.0}
}

type SitClip struct{}

func (SitClip) Name() string  { return "sit" }
func (SitClip) Duration() int { return 120 }
func (SitClip) Loop() bool    { return true }
func (SitClip) Evaluate(progress float64, _ int) RigPose {
	// Seated breathing is driven by the body pose phase (chest/head/shoulders
	// rise ~1 canvas px on inhale); head-mounted layers follow headCenterForPose.
	return RigPose{ScaleY: 1.0}
}

type BowClip struct{}

func (BowClip) Name() string  { return "bow" }
func (BowClip) Duration() int { return 1 }
func (BowClip) Loop() bool    { return false }
func (BowClip) Evaluate(progress float64, _ int) RigPose {
	return RigPose{ScaleY: 1.0}
}

type PullClip struct{}

func (PullClip) Name() string  { return "pull" }
func (PullClip) Duration() int { return 20 }
func (PullClip) Loop() bool    { return false }
func (PullClip) Evaluate(progress float64, _ int) RigPose {
	pull := math.Sin(progress*math.Pi) * 2.0
	return RigPose{
		Head:     PartOffset{DX: pull * 0.5},
		Face:     PartOffset{DX: pull * 0.5},
		Torso:    PartOffset{DX: pull * 1.5},
		RightArm: PartOffset{DX: pull * 2.5, DY: -pull * 1.5},
		Weapon:   PartOffset{DX: pull * 2.5, DY: -pull * 1.5},
		RightLeg: PartOffset{DX: pull * 1.0},
		ScaleY:   1.0,
	}
}

type LyingClip struct{}

func (LyingClip) Name() string  { return "lying" }
func (LyingClip) Duration() int { return 1 }
func (LyingClip) Loop() bool    { return false }
func (LyingClip) Evaluate(progress float64, _ int) RigPose {
	return RigPose{ScaleY: 1.0}
}

// MonsterMotion implements MotionController for wandering wilds creatures.
type MonsterMotion struct {
	Timer      int
	DX, DY     float64
	facing     FacingDir
	PhaseShift float64
}

func (m *MonsterMotion) IsMoving() bool        { return m.Timer > 0 }
func (m *MonsterMotion) StepCount() int        { return 0 }
func (m *MonsterMotion) Facing() FacingDir     { return m.facing }
func (m *MonsterMotion) SetFacing(d FacingDir) { m.facing = d }
func (m *MonsterMotion) FacingLeft() bool      { return m.facing == DirLeft }
func (m *MonsterMotion) SetFacingLeft(l bool) {
	if l {
		m.facing = DirLeft
	} else {
		m.facing = DirRight
	}
}

func (m *MonsterMotion) Update() {
	if m.Timer > 0 {
		m.Timer--
	}
}

func (m *MonsterMotion) Trigger(state MotionState, dx, dy float64) {
	if dx < 0 {
		m.facing = DirLeft
	} else if dx > 0 {
		m.facing = DirRight
	}
	if state == MotionWalk {
		m.DX, m.DY = dx, dy
		m.Timer = monWalkDuration
	}
}

func (m *MonsterMotion) Pose(tick int) MotionPose {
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
			ScaleY:     1.0,
			Facing:     m.facing,
			FacingLeft: m.facing == DirLeft,
		}
	}
	// Classic 16-bit 2-frame monster idle rhythm (zero ScaleY rubber stretching)
	idleFrame := "idle"
	if ((tick + int(m.PhaseShift*17)) / 36 % 2) == 1 {
		idleFrame = "move"
	}
	return MotionPose{
		Frame:      idleFrame,
		ScaleY:     1.0,
		Facing:     m.facing,
		FacingLeft: m.facing == DirLeft,
	}
}

// Keys printed on the explore bar. They drive the bald base body only.
var actionKeys = []struct {
	key    ebiten.Key
	action MotionState
}{
	{ebiten.KeyC, MotionSit}, {ebiten.KeyJ, MotionAttack}, {ebiten.KeyK, MotionBow},
	{ebiten.KeyL, MotionPull}, {ebiten.KeyP, MotionSupine},
}
