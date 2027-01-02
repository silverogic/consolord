package gfx

import (
	"image"
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/silverogic/consolord/internal/game"
)

// ---------------------------------------------------------------------------
// Time-of-day projected ground shadows.
// Ported from the main repo's shadow engine and adapted to this branch's
// baked building contact shadows (BakeBuildingShadowRGBA): buildings keep
// their contour-hugging contact shadow and additionally receive a weaker
// directional cast shadow via DrawCastShadow, while characters, monsters and
// props receive the full DrawGroundShadow (contact drop + projection) in
// place of the old flat ellipse.
// ---------------------------------------------------------------------------

// ShadowLight describes the sun/moon. Azimuth is the direction the shadow
// points on screen (radians, 0 = right, +pi/2 = toward the viewer); Elevation
// is the light height above the ground (radians, 0..pi/2). ShadowRGB tints
// the projected shadow (warm earth by day, cool blue by night).
type ShadowLight struct {
	Azimuth   float64
	Elevation float64
	Strength  float64 // 0..1 overall opacity
	ShadowRGB [3]float64
}

var (
	shadowWarm = [3]float64{0.04, 0.03, 0.02}
	shadowCool = [3]float64{0.025, 0.045, 0.085}
)

// DayLight is the shadow light for a time of day:
// morning = long soft east light, noon = short dark overhead,
// evening = long westward light, night = short cool moonlight.
func DayLight(t game.TimeOfDay) ShadowLight {
	switch t {
	case game.TimeMorning:
		return ShadowLight{Azimuth: math.Pi * 0.16, Elevation: 0.48, Strength: 0.36, ShadowRGB: shadowWarm}
	case game.TimeEvening:
		return ShadowLight{Azimuth: math.Pi * 0.18, Elevation: 0.40, Strength: 0.42, ShadowRGB: shadowWarm}
	case game.TimeNight:
		return ShadowLight{Azimuth: math.Pi * 0.30, Elevation: 1.05, Strength: 0.24, ShadowRGB: shadowCool}
	default: // TimeNoon
		return ShadowLight{Azimuth: math.Pi * 0.28, Elevation: 0.85, Strength: 0.44, ShadowRGB: shadowWarm}
	}
}

// ShadowProj is the ground-plane transform of a shadow, relative to the foot.
type ShadowProj struct {
	Shear   float64 // horizontal skew per unit of projected depth
	ScaleY  float64 // vertical squash of the flipped silhouette (ground foreshortening)
	OffsetX float64 // shadow displacement from airborne height, px
	OffsetY float64
	Blur    float64 // penumbra spread in px
	Alpha   float64 // opacity 0..1
	RGB     [3]float64
}

// ProjectShadow computes the ground projection for an object of the given
// pixel height floating lift pixels above the floor.
func ProjectShadow(l ShadowLight, height, lift float64) ShadowProj {
	el := math.Max(0.15, math.Min(math.Pi/2-0.05, l.Elevation))
	length := 1 / math.Tan(el) // shadow length per unit of height
	cosA, sinA := math.Cos(l.Azimuth), math.Sin(l.Azimuth)
	// Ground plane foreshortening: depth (screen Y) is compressed versus width.
	const foreshorten = 0.5
	p := ShadowProj{
		ScaleY:  math.Min(0.24, 0.06+length*math.Abs(sinA)*0.12),
		Shear:   length * cosA * 0.3,
		OffsetX: lift * length * cosA,
		OffsetY: lift * length * sinA * foreshorten,
		RGB:     l.ShadowRGB,
	}
	if p.RGB == [3]float64{} {
		p.RGB = shadowWarm
	}
	p.Blur = 0.6 + height*0.012*length + lift*0.05
	a := l.Strength / (1 + lift*0.02)
	p.Alpha = math.Max(0, math.Min(1, a))
	return p
}

var opaqueBottomCache = map[*ebiten.Image]int{}

// opaqueBottom returns the row index just below the lowest non-transparent
// pixel, so transparent padding under a sprite never becomes a ground line.
func opaqueBottom(sp *ebiten.Image) int {
	if v, ok := opaqueBottomCache[sp]; ok {
		return v
	}
	b := sp.Bounds()
	w, h := b.Dx(), b.Dy()
	pix := make([]byte, 4*w*h)
	sp.ReadPixels(pix)
	bottom := h
	for y := h - 1; y >= 0; y-- {
		found := false
		for x := 0; x < w; x++ {
			if pix[(y*w+x)*4+3] >= 32 {
				found = true
				break
			}
		}
		if found {
			bottom = y + 1
			break
		}
	}
	opaqueBottomCache[sp] = bottom
	return bottom
}

func newPixelDrawOptions() *ebiten.DrawImageOptions {
	return &ebiten.DrawImageOptions{Filter: ebiten.FilterNearest}
}

// drawGroundShadow is the shared rasterizer. When contact is true it also
// draws the small outline-following drop that acts as the sprite's contact
// shadow; buildings pass contact=false because BakeBuildingShadowRGBA already
// supplies their ground-contact layer.
func drawGroundShadow(dst, sp *ebiten.Image, footX, groundY, sx, sy, anchorX float64, flip bool, p ShadowProj, contact bool) {
	if p.Alpha <= 0.01 {
		return
	}
	b := sp.Bounds()
	sw, sh := float64(b.Dx()), float64(b.Dy())
	bottom := opaqueBottom(sp)
	trimmed := sp
	if bottom < b.Dy() {
		trimmed = sp.SubImage(image.Rect(b.Min.X, b.Min.Y, b.Max.X, b.Min.Y+bottom)).(*ebiten.Image)
	}
	th := float64(bottom)
	fx := sx
	if flip {
		fx = -sx
	}

	if contact {
		// Outline drop: the silhouette shifted slightly along the light direction.
		op := newPixelDrawOptions()
		op.GeoM.Translate(-sw*anchorX, -sh)
		op.GeoM.Scale(fx, sy)
		dx := math.Max(-3, math.Min(3, p.Shear*4))
		op.GeoM.Translate(footX+dx, groundY+math.Max(1, p.ScaleY*4))
		op.ColorScale.Scale(float32(p.RGB[0]), float32(p.RGB[1]), float32(p.RGB[2]), 1)
		op.ColorScale.ScaleAlpha(float32(p.Alpha * 0.45))
		dst.DrawImage(sp, op)
	}

	taps := [][3]float64{{0, 0, 1}}
	if p.Blur > 0.9 {
		k := math.Min(p.Blur, 3)
		taps = [][3]float64{{0, 0, 0.5}, {-k, 0, 0.25}, {k, 0, 0.25}, {0, k * 0.6, 0.2}}
	}
	for _, t := range taps {
		op := newPixelDrawOptions()
		op.GeoM.Translate(-sw*anchorX, -th)
		op.GeoM.Scale(fx, -sy*p.ScaleY)
		op.GeoM.Skew(math.Atan(p.Shear), 0)
		op.GeoM.Translate(footX+p.OffsetX+t[0], groundY+p.OffsetY+t[1])
		op.ColorScale.Scale(float32(p.RGB[0]), float32(p.RGB[1]), float32(p.RGB[2]), 1)
		op.ColorScale.ScaleAlpha(float32(p.Alpha * t[2]))
		dst.DrawImage(trimmed, op)
	}
}

// DrawGroundShadow draws the full ground shadow for depth: contact drop plus
// the light-direction projected silhouette.
func DrawGroundShadow(dst, sp *ebiten.Image, footX, groundY, sx, sy, anchorX float64, flip bool, p ShadowProj) {
	drawGroundShadow(dst, sp, footX, groundY, sx, sy, anchorX, flip, p, true)
}

// DrawCastShadow draws only the directional projected silhouette — used for
// buildings whose contact shadow is already baked by BakeBuildingShadowRGBA,
// so the two systems complement instead of double-drawing the same pixels.
func DrawCastShadow(dst, sp *ebiten.Image, footX, groundY, sx, sy, anchorX float64, flip bool, p ShadowProj) {
	drawGroundShadow(dst, sp, footX, groundY, sx, sy, anchorX, flip, p, false)
}

// noGroundShadow reports flat or light-emitting props that cast no projected shadow.
func noGroundShadow(id string) bool {
	switch id {
	case "campfire", "candles", "lantern", "flowers", "mushrooms", "reeds", "shells", "planter":
		return true
	}
	return len(id) > 7 && (id[:7] == "tavern_" || id[:7] == "chapel_")
}
