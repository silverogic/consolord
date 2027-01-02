package gfx

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
)

// BaseSheetName is the embedded class PNG for a bald base pose.
// Left uses the east sheet; the caller mirrors it.
func BaseSheetName(pose MotionPose) string {
	dir := pose.Facing
	if dir == DirLeft || pose.FacingLeft {
		dir = DirRight
	}
	d := "south"
	switch dir {
	case DirUp:
		d = "north"
	case DirRight:
		d = "east"
	}
	frame := pose.Frame
	if frame == "" {
		frame = "idle"
	}
	switch {
	case frame == "idle":
		if d == "south" {
			return "base"
		}
		return "base_idle_" + d
	case strings.HasPrefix(frame, "stride"):
		n := 1
		if len(frame) == 7 && frame[6] >= '0' && frame[6] <= '7' {
			n = int(frame[6]-'0') + 1
		}
		if d == "south" {
			return fmt.Sprintf("base_walk%d", n)
		}
		return fmt.Sprintf("base_walk_%s_%d", d, n)
	case strings.HasPrefix(frame, "run"):
		n := 1
		if len(frame) == 4 && frame[3] >= '0' && frame[3] <= '3' {
			n = int(frame[3]-'0') + 1
		}
		return fmt.Sprintf("base_run_%s_%d", d, n)
	case frame == "attack":
		return fmt.Sprintf("base_attack_%s_%d", d, slashIndex(pose))
	case frame == "sit":
		return "base_sit_" + d
	case frame == "bow":
		return "base_bow_" + d
	case frame == "lying" || frame == "lie":
		return "base_lying_" + d
	case frame == "pull" || strings.HasPrefix(frame, "pull"):
		return fmt.Sprintf("base_pull_%s_%d", d, pullIndex(pose))
	default:
		if d == "south" {
			return "base"
		}
		return "base_idle_" + d
	}
}

func slashIndex(pose MotionPose) int {
	switch {
	case pose.Rig.Weapon.DX >= 3.5:
		return 3
	case pose.Rig.Weapon.DX >= 1:
		return 2
	default:
		return 1
	}
}

func pullIndex(pose MotionPose) int {
	switch {
	case pose.Rig.RightArm.DX >= 3.5:
		return 3
	case pose.Rig.RightArm.DX >= 1.5:
		return 2
	default:
		return 1
	}
}

// CreationPreviewScale is the nearest-neighbor factor drawCreation uses.
// Base sheets stay at their authored size so an integer scale does not blur the face.
func CreationPreviewScale(classID string, spriteH int) float64 {
	if spriteH <= 0 {
		return 1
	}
	if classID == "base" {
		sc := math.Floor(400.0 / float64(spriteH))
		if sc < 1 {
			return 1
		}
		return sc
	}
	return 400.0 / float64(spriteH)
}

// CreationPreviewPose is the motion the class-select preview plays while the stylist is closed.
func CreationPreviewPose(tick int) MotionPose {
	return creationWalkPose(tick)
}

func (p *PaperDollComposer) basePoseSprite(pose MotionPose) *ebiten.Image {
	if p == nil || p.assets == nil || p.assets.BaseSheet == nil {
		return nil
	}
	if im := p.assets.BaseSheet[BaseSheetName(pose)]; im != nil {
		return im
	}
	return p.assets.BaseSheet["base"]
}

// CreationPreviewImage renders the base creation-preview blit at tick.
// It is the bald sheet the preview selects, scaled by CreationPreviewScale.
func CreationPreviewImage(tick int) (*image.NRGBA, error) {
	pose := CreationPreviewPose(tick)
	key := BaseSheetName(pose)
	raw, err := assetsFS.ReadFile("assets/sprites/classes/" + key + ".png")
	if err != nil {
		return nil, err
	}
	im, err := png.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	sc := int(CreationPreviewScale("base", im.Bounds().Dy()))
	return scaleNearest(im, sc), nil
}

func scaleNearest(src image.Image, factor int) *image.NRGBA {
	if factor < 1 {
		factor = 1
	}
	b := src.Bounds()
	dst := image.NewNRGBA(image.Rect(0, 0, b.Dx()*factor, b.Dy()*factor))
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			c := src.At(b.Min.X+x, b.Min.Y+y)
			for j := 0; j < factor; j++ {
				for i := 0; i < factor; i++ {
					dst.Set(x*factor+i, y*factor+j, c)
				}
			}
		}
	}
	return dst
}
