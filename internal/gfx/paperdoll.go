package gfx

import (
	"fmt"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/silverogic/consolord/internal/data"
	"github.com/silverogic/consolord/internal/ui"
)

// Canonical HD Paper-Doll dimensions matching BaseCharacterSpec() (128x160 unified standard).
const (
	PaperDollW = 128
	PaperDollH = 160
)

// PaperDollComposer renders the unified 128x160 CPU character pipeline
// (CharacterSpec body pose + procedural hair/beard/face + gear recipes +
// headgear/weapon PNG layers) and caches the resulting GPU sprites.
type PaperDollComposer struct {
	cache map[string]*ebiten.Image
}

func NewPaperDollComposer() *PaperDollComposer {
	return &PaperDollComposer{cache: make(map[string]*ebiten.Image)}
}

// PaperDollRenderer binds an AvatarSpec (and optional class fallback ID) to PaperDollComposer
// and implements the CharacterRenderer interface.
type PaperDollRenderer struct {
	Composer        *PaperDollComposer
	Spec            data.AvatarSpec
	FallbackClassID string
}

func (r *PaperDollRenderer) Render(pose MotionPose) *ebiten.Image {
	if r == nil || r.Composer == nil {
		return nil
	}
	return r.Composer.ComposePose(r.Spec, pose, r.FallbackClassID)
}

// renderDetail renders a character sprite for UI portrait previews using the unified 128x160 pipeline.
func renderDetail(r CharacterRenderer, p MotionPose) *ebiten.Image {
	if r == nil {
		return nil
	}
	return r.Render(p)
}

// ComposePose renders the unified 128x160 CPU character pipeline and caches the GPU sprite.
// Every AvatarSpec (including the bald base class) goes through RenderAvatarCPU so in-game
// output stays pixel-identical to previewproof across all body types, directions, and motions.
func (p *PaperDollComposer) ComposePose(spec data.AvatarSpec, pose MotionPose, fallbackClassID string) *ebiten.Image {
	if p == nil {
		return nil
	}
	// The bald base class is always rendered as the bare base body regardless of
	// customizer hair/outfit selections, matching its creation-card silhouette.
	if fallbackClassID == "base" {
		spec = data.AvatarSpec{BodyType: spec.BodyType}
	}
	if p.cache == nil {
		p.cache = make(map[string]*ebiten.Image)
	}

	frame := pose.Frame
	if frame == "" {
		frame = "idle"
	}
	drawDir := pose.Facing
	if drawDir == DirLeft {
		// Callers flip DirLeft horizontally at draw time.
		drawDir = DirRight
	}
	blink := 0
	if pose.Rig.Blink {
		blink = 1
	}
	quantPhase := (pose.Phase / 60) * 60
	cacheKey := fmt.Sprintf("cpu|%s|%d|%d|%d|%s|%s|%s|%s|%s|%s|%s|%s|%s|%s|%s|%s|%s|%s|%s|%s|%s|%d|%d",
		spec.BodyType, int(drawDir), int(pose.Action), quantPhase, frame,
		spec.FaceShape, spec.Eyes, spec.Brows, spec.Expression, spec.Skin,
		spec.Back, spec.Outfit, spec.Face, spec.Head, spec.HairStyle, spec.HairColor,
		spec.Beard, spec.BeardColor, spec.Eyewear, spec.Weapon, spec.Boots, blink, int(pose.Sit*100))
	if cached, ok := p.cache[cacheKey]; ok {
		return cached
	}
	if len(p.cache) > 512 {
		clear(p.cache)
	}

	cpuPose := pose
	cpuPose.Facing = drawDir
	cpuPose.FacingLeft = false
	cpuPose.Phase = quantPhase
	// Cache native 128x160 pixels. Only the destination draw chooses a display size.
	im, err := RenderAvatarCPU(spec, cpuPose, 1)
	if err != nil || im == nil {
		return nil
	}
	out := ebiten.NewImageFromImage(im)
	p.cache[cacheKey] = out
	return out
}

func skinColorScale(skin string) (color.RGBA, bool) {
	return ui.SkinColorScale(skin)
}

func hairColorScale(hair string) (color.RGBA, bool) {
	return ui.HairColorScale(hair)
}

// DefaultClassAvatar returns the default Paper-Doll AvatarSpec for each playable medieval class,
// customized by skin, face, hair style, and hair color.
func DefaultClassAvatar(classID, skin, face, head, hairColor string) data.AvatarSpec {
	spec := data.AvatarSpec{
		Skin:      skin,
		Face:      face,
		Head:      head,
		HairColor: hairColor,
	}
	if spec.Skin == "" {
		spec.Skin = "warm"
	}
	if spec.Face == "" {
		spec.Face = "calm"
	}
	if spec.HairColor == "" {
		spec.HairColor = "brown"
	}
	switch classID {
	case "knight":
		spec.Back = "crimson_cloak"
		spec.Outfit = "knight_plate"
		spec.Weapon = "knight_sword"
		if spec.Head == "" {
			spec.Head = "iron_helm"
		}
	case "archer":
		spec.Back = "green_cloak"
		spec.Outfit = "archer_tunic"
		spec.Weapon = "archer_bow"
		if spec.Head == "" {
			spec.Head = "ranger_hood"
		}
	case "merchant":
		spec.Back = "pack"
		spec.Outfit = "merchant_coat"
		spec.Weapon = "merchant_dagger"
		if spec.Head == "" {
			spec.Head = "tricorn_hat"
		}
	case "mage":
		spec.Back = "blue_cloak"
		spec.Outfit = "mage_robe"
		spec.Weapon = "mage_staff"
		if spec.Head == "" {
			spec.Head = "wizard_hat"
		}
	case "base":
		// Base character: no outfit, no back, no weapon, bare head
		spec.Outfit = ""
		spec.Back = ""
		spec.Weapon = ""
		if spec.Head == "" {
			spec.Head = "bald"
		}
	default:
		spec.Outfit = "archer_tunic"
		spec.Weapon = "knight_sword"
	}
	return spec
}
