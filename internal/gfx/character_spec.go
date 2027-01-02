package gfx

// CharacterSpec defines the single source of truth for character proportions,
// canvas sizes, socket positions, body-type scaling, and rendering standards (unified 128×160 standard).
type CharacterSpec struct {
	// BodyType identifier ("balanced", "compact", "broad", "tall")
	BodyType string

	// Canvas dimensions (logical game pixels before display scaling)
	CanvasWidth  int
	CanvasHeight int

	// Display scale factor (logical → screen pixels)
	DisplayScale int

	// Body proportions (in logical pixels from top of head)
	HeadHeight      int
	TorsoHeight     int
	LegsHeight      int
	TotalBodyHeight int

	// Head dimensions
	HeadWidth int

	// Proportions ratio (for documentation)
	BodyRatio float64 // e.g., 2.7 for 2.7 head-heights

	// Parametric body-type engine multipliers (1.0 = balanced canonical)
	TorsoWidthScale  float64
	ShoulderScale    float64
	TorsoLengthScale float64
	LegLengthScale   float64
	HeadScale        float64
	LimbRadiusDelta  float64

	// Canonical socket positions (relative to 128×160 canvas)
	Sockets BodySockets

	// Palette (shared with tileset)
	PrimaryOutlineColor uint32 // Main outline (e.g., 0x1A1A1A black)
	SecondaryOutline    uint32 // Alternative outline (e.g., 0x3D3D3D dark gray)

	// Animation frames
	WalkFrameCount int
	RunFrameCount  int
	IdleFrameCount int
}

// AllBodyTypes enumerates the 4 canonical character body builds.
var AllBodyTypes = []string{"balanced", "compact", "broad", "tall"}

// BaseCharacterSpec returns the canonical 128×160 spec for the "balanced" bald character.
// All renderers, sockets, generators, and QA tests reference this specification as the single source of truth.
func BaseCharacterSpec() CharacterSpec {
	// Unified human pixel standard: 128×160 logical pixels
	// Classic chunky RPG silhouette (~2.7 head-heights):
	//   Head ~36% (45px), Torso ~39% (48px), Legs ~25% (31px) → Total 124px
	headHeight := 45  // pixels (~36.3%)
	torsoHeight := 48 // pixels (~38.7%)
	legsHeight := 31  // pixels (~25.0%)

	return CharacterSpec{
		BodyType:     "balanced",
		CanvasWidth:  128,
		CanvasHeight: 160,
		DisplayScale: 2,

		HeadHeight:      headHeight,
		TorsoHeight:     torsoHeight,
		LegsHeight:      legsHeight,
		TotalBodyHeight: headHeight + torsoHeight + legsHeight, // 124 pixels

		HeadWidth: 46,

		BodyRatio: 2.7,

		TorsoWidthScale:  1.00,
		ShoulderScale:    1.00,
		TorsoLengthScale: 1.00,
		LegLengthScale:   1.00,
		HeadScale:        1.00,
		LimbRadiusDelta:  0.0,

		Sockets: BodySockets{
			TopY:      27,  // measured crown top of 2.7-head 128x160 base body
			BrowLineY: 48,  // brow/hat-brim line above eyes (eyes sit at y=55..64)
			NeckY:     72,  // chin/collar junction
			HipY:      116, // hip/pelvis line
			HandX:     82,  // right-hand palm grip X (front/back view)
			HandY:     112, // right-hand palm grip Y
			OffHandX:  46,  // left/off-hand shield socket X (mirrored around cx=64)
			OffHandY:  112, // left/off-hand shield socket Y
			FootY:     155, // grounded foot/shoe sole baseline
			CapeNeckY: 72,  // cape clasp anchor at collar
		},

		PrimaryOutlineColor: 0x1A1A1A,
		SecondaryOutline:    0x3D3D3D,

		WalkFrameCount: 8,
		RunFrameCount:  8,
		IdleFrameCount: 1,
	}
}

// applyBodyTypeSockets recomputes socket coordinates from the base spec so feet stay
// grounded at y=155 while vertical/horizontal anchors track each body type's proportions.
func applyBodyTypeSockets(base CharacterSpec, spec *CharacterSpec) {
	dLeg := spec.LegsHeight - base.LegsHeight
	dTorso := spec.TorsoHeight - base.TorsoHeight
	dHead := spec.HeadHeight - base.HeadHeight

	hipY := base.Sockets.HipY - dLeg
	neckY := base.Sockets.NeckY - (dLeg + dTorso)
	topY := base.Sockets.TopY - (dLeg + dTorso + dHead)
	browY := base.Sockets.BrowLineY - (dLeg + dTorso + dHead/2)

	// HandX shifts outward with shoulder width; HandY tracks waist/hip height.
	handDX := int((spec.ShoulderScale - 1.0) * 18.0)
	handY := base.Sockets.HandY - (dLeg + dTorso/2)

	spec.Sockets = BodySockets{
		TopY:      topY,
		BrowLineY: browY,
		NeckY:     neckY,
		HipY:      hipY,
		HandX:     base.Sockets.HandX + handDX,
		HandY:     handY,
		OffHandX:  base.Sockets.OffHandX - handDX,
		OffHandY:  handY,
		FootY:     base.Sockets.FootY,
		CapeNeckY: neckY,
	}
}

// CompactCharacterSpec returns the spec for compact/short stocky builds (128×160 canvas).
func CompactCharacterSpec() CharacterSpec {
	base := BaseCharacterSpec()
	spec := base
	spec.BodyType = "compact"
	spec.HeadHeight = 44
	spec.TorsoHeight = 42
	spec.LegsHeight = 26
	spec.TotalBodyHeight = spec.HeadHeight + spec.TorsoHeight + spec.LegsHeight // 112px
	spec.BodyRatio = 2.5
	spec.TorsoWidthScale = 0.96
	spec.ShoulderScale = 0.95
	spec.TorsoLengthScale = 0.86
	spec.LegLengthScale = 0.84
	spec.HeadScale = 1.00
	spec.LimbRadiusDelta = -0.10
	applyBodyTypeSockets(base, &spec)
	return spec
}

// BroadCharacterSpec returns the spec for broad/muscular wide-shouldered builds (128×160 canvas).
func BroadCharacterSpec() CharacterSpec {
	base := BaseCharacterSpec()
	spec := base
	spec.BodyType = "broad"
	spec.HeadHeight = 46
	spec.TorsoHeight = 50
	spec.LegsHeight = 30
	spec.TotalBodyHeight = spec.HeadHeight + spec.TorsoHeight + spec.LegsHeight // 126px
	spec.HeadWidth = 48
	spec.BodyRatio = 2.7
	spec.TorsoWidthScale = 1.24
	spec.ShoulderScale = 1.24
	spec.TorsoLengthScale = 1.04
	spec.LegLengthScale = 0.98
	spec.HeadScale = 1.00
	spec.LimbRadiusDelta = 0.55
	applyBodyTypeSockets(base, &spec)
	return spec
}

// TallCharacterSpec returns the spec for tall/slender builds (128×160 canvas).
func TallCharacterSpec() CharacterSpec {
	base := BaseCharacterSpec()
	spec := base
	spec.BodyType = "tall"
	spec.HeadHeight = 44
	spec.TorsoHeight = 54
	spec.LegsHeight = 38
	spec.TotalBodyHeight = spec.HeadHeight + spec.TorsoHeight + spec.LegsHeight // 136px
	spec.HeadWidth = 44
	spec.BodyRatio = 3.0
	spec.TorsoWidthScale = 0.88
	spec.ShoulderScale = 0.88
	spec.TorsoLengthScale = 1.14
	spec.LegLengthScale = 1.20
	spec.HeadScale = 0.96
	spec.LimbRadiusDelta = -0.35
	applyBodyTypeSockets(base, &spec)
	return spec
}

// GetSpecForBodyType returns the canonical CharacterSpec for a bodyType ("balanced", "compact", "broad", "tall").
func GetSpecForBodyType(bodyType string) CharacterSpec {
	switch bodyType {
	case "compact":
		return CompactCharacterSpec()
	case "broad":
		return BroadCharacterSpec()
	case "tall":
		return TallCharacterSpec()
	default:
		return BaseCharacterSpec()
	}
}

// GetSpecForClass returns the appropriate spec for a given class or build ID.
func GetSpecForClass(classID string) CharacterSpec {
	return GetSpecForBodyType(classID)
}
