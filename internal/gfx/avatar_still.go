package gfx

import (
	"image"
	"image/draw"

	"github.com/silverogic/consolord/internal/data"
)

// RenderAvatarStillRGBA paints a single static avatar frame on the CPU with
// the fitted atelier sprite pipeline. It needs no Ebiten GPU context, so
// offline proof sheets and QA tests can render arbitrary AvatarSpecs
// (including a bald character with HairStyle "bald" and Headgear "none").
func RenderAvatarStillRGBA(spec data.AvatarSpec, facing FacingDir) *image.RGBA {
	a := loadAtelier()
	if a == nil {
		return nil
	}
	im := a.paint(poseKey(spec, MotionPose{Facing: facing}))
	if im == nil || im.Rect.Empty() {
		return nil
	}
	out := image.NewRGBA(im.Rect)
	draw.Draw(out, out.Bounds(), im, im.Rect.Min, draw.Src)
	return out
}
