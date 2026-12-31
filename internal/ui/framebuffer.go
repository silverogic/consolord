package ui

import (
	"image"
	"image/color"
	"math"

	"github.com/silverogic/consolord/internal/game"
)

// TileSize is the master 1:1 pixel grid unit (8x8 px per tile).
const TileSize = 8

// Framebuffer is a unified RGBA pixel canvas rendered in one Half-Block pass (zero mixels).
type Framebuffer struct {
	Img      *image.RGBA
	Emissive []bool // pixels marked true (e.g. lit windows at night) stay warm/bright
}

func NewFramebuffer(w, h int) *Framebuffer {
	return &Framebuffer{
		Img:      image.NewRGBA(image.Rect(0, 0, w, h)),
		Emissive: make([]bool, w*h),
	}
}

func (fb *Framebuffer) Width() int  { return fb.Img.Bounds().Dx() }
func (fb *Framebuffer) Height() int { return fb.Img.Bounds().Dy() }

// SetPixel alpha-blends c onto (x, y).
func (fb *Framebuffer) SetPixel(x, y int, c color.RGBA) {
	w, h := fb.Width(), fb.Height()
	if x < 0 || y < 0 || x >= w || y >= h || c.A == 0 {
		return
	}
	if c.A == 255 {
		fb.Img.SetRGBA(x, y, c)
		return
	}
	dst := fb.Img.RGBAAt(x, y)
	a := float64(c.A) / 255.0
	inv := 1.0 - a
	fb.Img.SetRGBA(x, y, color.RGBA{
		R: clampU8(float64(c.R)*a + float64(dst.R)*inv),
		G: clampU8(float64(c.G)*a + float64(dst.G)*inv),
		B: clampU8(float64(c.B)*a + float64(dst.B)*inv),
		A: 255,
	})
}

// SetEmissivePixel writes a glowing pixel (e.g. warm window light at night).
func (fb *Framebuffer) SetEmissivePixel(x, y int, c color.RGBA) {
	w, h := fb.Width(), fb.Height()
	if x < 0 || y < 0 || x >= w || y >= h {
		return
	}
	fb.Img.SetRGBA(x, y, c)
	fb.Emissive[y*w+x] = true
}

// FillRect draws a filled rectangle with alpha blending.
func (fb *Framebuffer) FillRect(x, y, w, h int, c color.RGBA) {
	for dy := 0; dy < h; dy++ {
		for dx := 0; dx < w; dx++ {
			fb.SetPixel(x+dx, y+dy, c)
		}
	}
}

// Blit copies a pixel sprite 1:1 (no scaling) onto the framebuffer, optionally flipped horizontally.
func (fb *Framebuffer) Blit(src *image.RGBA, dstX, dstY int, flipX bool) {
	if src == nil {
		return
	}
	sw, sh := src.Bounds().Dx(), src.Bounds().Dy()
	for sy := 0; sy < sh; sy++ {
		for sx := 0; sx < sw; sx++ {
			c := src.RGBAAt(sx, sy)
			if c.A == 0 {
				continue
			}
			tx := dstX + sx
			if flipX {
				tx = dstX + (sw - 1 - sx)
			}
			fb.SetPixel(tx, dstY+sy, c)
		}
	}
}

// DrawContactShadow draws a soft oval ground shadow beneath characters, trees, or buildings.
func (fb *Framebuffer) DrawContactShadow(cx, cy, rx, ry int) {
	for dy := -ry; dy <= ry; dy++ {
		for dx := -rx; dx <= rx; dx++ {
			nx := float64(dx) / math.Max(1, float64(rx))
			ny := float64(dy) / math.Max(1, float64(ry))
			if nx*nx+ny*ny <= 1.0 {
				fb.SetPixel(cx+dx, cy+dy, ColShadow)
			}
		}
	}
}

// ApplyLighting applies time-of-day atmospheric tint and night torchlight around the player.
func (fb *Framebuffer) ApplyLighting(tod game.TimeOfDay, torchX, torchY float64) {
	w, h := fb.Width(), fb.Height()
	if tod == game.TimeNoon {
		return
	}
	const torchRadius = 38.0 // ~4.75 tiles in pixel units
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if fb.Emissive[y*w+x] {
				continue
			}
			c := fb.Img.RGBAAt(x, y)
			r, g, b := float64(c.R), float64(c.G), float64(c.B)
			switch tod {
			case game.TimeMorning:
				r += 10
				g += 5
				b -= 6
			case game.TimeEvening:
				r += 16
				g -= 7
				b -= 16
			case game.TimeNight:
				dx := float64(x) - torchX
				dy := float64(y) - torchY
				dist := math.Sqrt(dx*dx + dy*dy)
				if dist < torchRadius {
					warmth := 1.0 - (dist / torchRadius)
					warmth = warmth * warmth
					r = r*(0.40+0.64*warmth) + 28*warmth
					g = g*(0.42+0.52*warmth) + 14*warmth
					b = b*(0.58+0.22*warmth)
				} else {
					r *= 0.34
					g *= 0.38
					b *= 0.56
				}
			}
			fb.Img.SetRGBA(x, y, color.RGBA{
				R: clampU8(r),
				G: clampU8(g),
				B: clampU8(b),
				A: c.A,
			})
		}
	}
}
