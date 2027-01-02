package gfx

import (
	"github.com/hajimehoshi/ebiten/v2"
	"image"
	"image/png"
	"sync"
)

// The approved four-view sheet is the sole source of the player's appearance.
// Other characters continue to use the wardrobe renderer.
var standing = sync.OnceValue(func() map[FacingDir]*image.NRGBA {
	f, err := assetsFS.Open("assets/sprites/model/approved.png")
	if err != nil {
		panic(err)
	}
	defer f.Close()
	src, err := png.Decode(f)
	if err != nil {
		panic(err)
	}
	spec := BaseCharacterSpec()
	w, h := spec.CanvasWidth, spec.CanvasHeight
	views := map[FacingDir]*image.NRGBA{}
	for dir, origin := range map[FacingDir]image.Point{
		DirDown: {296, 501}, DirUp: {296, 1000}, DirRight: {726, 1000}, DirLeft: {726, 503},
	} {
		b := image.Rect(-124, -488, 124, 10)
		im := image.NewNRGBA(image.Rect(0, 0, w, h))
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				u, v := (x-w/2)*13/4, (y-(h-4))*13/4
				if dir == DirLeft {
					u = -u
				}
				if image.Pt(u, v).In(b) {
					c := src.At(origin.X+u, origin.Y+v)
					if _, _, _, alpha := c.RGBA(); alpha >= 32768 {
						im.Set(x, y, c)
					}
				}
			}
		}
		views[dir] = im
	}
	return views
})

type baseRenderer struct{ frames map[MotionPose]*ebiten.Image }

func (r *baseRenderer) Render(p MotionPose) *ebiten.Image {
	p.OffsetX, p.OffsetY, p.Bob = 0, 0, 0
	if r.frames == nil || len(r.frames) > 96 {
		r.frames = make(map[MotionPose]*ebiten.Image)
	}
	if im := r.frames[p]; im != nil {
		return im
	}
	im := ebiten.NewImageFromImage(baseFrame(p))
	r.frames[p] = im
	return im
}

// BaseMotionImage is the bald-body raster baseRenderer uploads to the screen (balanced bodyType).
func BaseMotionImage(p MotionPose) *image.NRGBA {
	return baseFrame(p)
}

// BaseMotionImageForBody renders the 128x160 bald base body for any bodyType
// ("balanced", "compact", "broad", "tall") driven by CharacterSpec.
func BaseMotionImageForBody(p MotionPose, bodyType string) *image.NRGBA {
	return baseFrameForSpec(p, GetSpecForBodyType(bodyType))
}
