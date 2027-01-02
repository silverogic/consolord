package gfx

import (
	"fmt"
	"image/color"
	"math"
	"strings"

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
	cache *spriteLRU
}

func NewPaperDollComposer() *PaperDollComposer {
	return &PaperDollComposer{cache: newSpriteLRU(PaperDollCacheCap)}
}

func newPaperDollComposerWithCapacity(capacity int) *PaperDollComposer {
	return &PaperDollComposer{cache: newSpriteLRU(capacity)}
}

func (p *PaperDollComposer) ensureCache() {
	if p.cache == nil {
		p.cache = newSpriteLRU(PaperDollCacheCap)
	}
}

// paperDollCacheKey builds the canonical cache key for a rendered 128x160
// sprite. It includes every AvatarSpec field that affects composePaperDollCPU
// (including Headgear, which could previously collide with Head) plus the
// quantized rig offsets (breathing head/weapon offsets, blink, bob) so NPC
// idle animation cannot freeze behind a stale cache entry.
func paperDollCacheKey(spec data.AvatarSpec, pose MotionPose) string {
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
	q2 := func(v float64) int { return int(math.Round(v * 2)) }     // 2x sprite pixel offsets
	q100 := func(v float64) int { return int(math.Round(v * 100)) } // angles / fractions
	rig := fmt.Sprintf("%d,%d,%d,%d,%d,%d,%d,%d,%d,%d,%d,%d,%d,%d,%d,%d,%d,%d,%d,%d,%d,%d,%d,%d,%d,%d",
		q2(pose.Rig.Head.DX), q2(pose.Rig.Head.DY),
		q2(pose.Rig.Face.DX), q2(pose.Rig.Face.DY),
		q2(pose.Rig.Torso.DX), q2(pose.Rig.Torso.DY),
		q2(pose.Rig.LeftArm.DX), q2(pose.Rig.LeftArm.DY),
		q2(pose.Rig.RightArm.DX), q2(pose.Rig.RightArm.DY),
		q2(pose.Rig.LeftLeg.DX), q2(pose.Rig.LeftLeg.DY),
		q2(pose.Rig.RightLeg.DX), q2(pose.Rig.RightLeg.DY),
		q2(pose.Rig.Weapon.DX), q2(pose.Rig.Weapon.DY),
		q2(pose.Rig.Back.DX), q2(pose.Rig.Back.DY),
		q100(pose.Rig.Head.Angle), q100(pose.Rig.Weapon.Angle),
		q100(pose.Rig.RootBob), q100(pose.Rig.ScaleY),
		q100(pose.Rig.LeftArm.Angle), q100(pose.Rig.RightArm.Angle),
		q100(pose.Rig.LeftLeg.Angle), q100(pose.Rig.RightLeg.Angle))

	fields := []string{
		"cpu", "v2",
		spec.BodyType, spec.FaceShape, spec.Eyes, spec.Brows, spec.Expression,
		spec.Beard, spec.BeardColor, spec.Eyewear, spec.HairStyle, spec.HairColor,
		spec.Headgear, spec.Skin, spec.Back, spec.Outfit, spec.Face, spec.Head,
		spec.Weapon, spec.Boots,
		fmt.Sprintf("dir=%d", int(drawDir)),
		fmt.Sprintf("action=%d", int(pose.Action)),
		fmt.Sprintf("phase=%d", quantPhase),
		"frame=" + frame,
		fmt.Sprintf("blink=%d", blink),
		fmt.Sprintf("sit=%d", int(math.Round(pose.Sit*100))),
		"rig=" + rig,
	}
	return strings.Join(fields, "|")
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
	p.ensureCache()

	drawDir := pose.Facing
	if drawDir == DirLeft {
		// Callers flip DirLeft horizontally at draw time.
		drawDir = DirRight
	}
	quantPhase := (pose.Phase / 60) * 60
	cacheKey := paperDollCacheKey(spec, pose)
	if cached, ok := p.cache.Get(cacheKey); ok {
		return cached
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
	p.cache.Put(cacheKey, out)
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
