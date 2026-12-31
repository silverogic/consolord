package ui

import (
	"image"
	"image/color"
	"math"

	"github.com/silverogic/consolord/internal/game"
)

// TileSize is the master 1:1 pixel grid unit (8x8 px per tile; 2/3 scale for 2.25x wider view).
const TileSize = 8

// PointLight defines a warm or arcane light source in pixel coordinates (used at night/dusk).
type PointLight struct {
	X, Y   float64
	Radius float64
	Warmth float64 // 0..1 intensity
}

// Framebuffer is a unified RGBA pixel canvas rendered in one Half-Block pass (zero mixels).
type Framebuffer struct {
	Img      *image.RGBA
	Emissive []bool
	Lights   []PointLight
}

func NewFramebuffer(w, h int) *Framebuffer {
	return &Framebuffer{
		Img:      image.NewRGBA(image.Rect(0, 0, w, h)),
		Emissive: make([]bool, w*h),
	}
}

func (fb *Framebuffer) Width() int  { return fb.Img.Bounds().Dx() }
func (fb *Framebuffer) Height() int { return fb.Img.Bounds().Dy() }

func (fb *Framebuffer) AddLight(x, y, radius, warmth float64) {
	fb.Lights = append(fb.Lights, PointLight{X: x, Y: y, Radius: radius, Warmth: warmth})
}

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

// SetEmissivePixel writes a glowing pixel (e.g. lit windows or lanterns at night).
func (fb *Framebuffer) SetEmissivePixel(x, y int, c color.RGBA) {
	w, h := fb.Width(), fb.Height()
	if x < 0 || y < 0 || x >= w || y >= h {
		return
	}
	fb.Img.SetRGBA(x, y, c)
	fb.Emissive[y*w+x] = true
}

func (fb *Framebuffer) FillRect(x, y, w, h int, c color.RGBA) {
	for dy := 0; dy < h; dy++ {
		for dx := 0; dx < w; dx++ {
			fb.SetPixel(x+dx, y+dy, c)
		}
	}
}

// DrawEllipse draws a filled organic ellipse (used for shadows, trees, bushes, barrels).
func (fb *Framebuffer) DrawEllipse(cx, cy, rx, ry int, c color.RGBA) {
	for dy := -ry; dy <= ry; dy++ {
		for dx := -rx; dx <= rx; dx++ {
			nx := float64(dx) / math.Max(1, float64(rx))
			ny := float64(dy) / math.Max(1, float64(ry))
			if nx*nx+ny*ny <= 1.0 {
				fb.SetPixel(cx+dx, cy+dy, c)
			}
		}
	}
}

func (fb *Framebuffer) DrawContactShadow(cx, cy, rx, ry int) {
	fb.DrawEllipse(cx, cy, rx, ry, ColShadow)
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

// ApplyLighting applies time-of-day atmospheric tint and multi-point lighting (player torch,
// street lamps, tavern windows, gate torches) at night.
func (fb *Framebuffer) ApplyLighting(tod game.TimeOfDay) {
	if tod == game.TimeNoon {
		return
	}
	w, h := fb.Width(), fb.Height()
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
				g += 6
				b -= 6
			case game.TimeEvening:
				r += 18
				g -= 6
				b -= 16
			case game.TimeNight:
				// Accumulate strongest warmth from all active point lights
				best := 0.0
				for _, lt := range fb.Lights {
					dx := float64(x) - lt.X
					dy := float64(y) - lt.Y
					d2 := dx*dx + dy*dy
					r2 := lt.Radius * lt.Radius
					if d2 < r2 {
						t := 1.0 - math.Sqrt(d2)/lt.Radius
						wVal := t * t * lt.Warmth
						if wVal > best {
							best = wVal
						}
					}
				}
				if best > 0 {
					r = r*(0.38+0.68*best) + 30*best
					g = g*(0.40+0.55*best) + 16*best
					b = b*(0.56+0.24*best)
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

func clampU8(v float64) uint8 {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return uint8(v)
}
