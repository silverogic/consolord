package ui

import (
	"bytes"
	"embed"
	"fmt"
	"image"
	"image/color"
	_ "image/png"
	"strings"
	"sync"
)

//go:embed sprites/*/*.png sprites/overworld/*/*.png
var spriteFS embed.FS

var (
	spriteMu    sync.RWMutex
	spriteCache = make(map[string]string)
	imageCache  = make(map[string]*image.RGBA)
)

// LoadOverworldImage loads and caches a 12x14/12x12 overworld PNG sprite for 1:1 framebuffer blitting.
func LoadOverworldImage(category, id string) *image.RGBA {
	im, err := loadSpriteImage("overworld/"+category, id)
	if err != nil {
		return nil
	}
	return im
}

// RenderSprite returns a 24-bit TrueColor Half-Block (▀/▄) ANSI rendering of an embedded PNG sprite.
func RenderSprite(category, id string) string {
	key := category + "/" + id
	spriteMu.RLock()
	if s, ok := spriteCache[key]; ok {
		spriteMu.RUnlock()
		return s
	}
	spriteMu.RUnlock()

	img, err := loadSpriteImage(category, id)
	if err != nil {
		return ""
	}
	rendered := RenderRGBA(img, nil, 0)

	spriteMu.Lock()
	spriteCache[key] = rendered
	spriteMu.Unlock()
	return rendered
}

// RenderSpriteFlash renders a sprite blended with a flash tint color (e.g. red hit flash or gold skill glow).
func RenderSpriteFlash(category, id string, tint color.RGBA, strength float64) string {
	img, err := loadSpriteImage(category, id)
	if err != nil {
		return ""
	}
	return RenderRGBA(img, &tint, strength)
}

func loadSpriteImage(category, id string) (*image.RGBA, error) {
	key := category + "/" + id
	spriteMu.RLock()
	if im, ok := imageCache[key]; ok {
		spriteMu.RUnlock()
		return im, nil
	}
	spriteMu.RUnlock()

	raw, err := spriteFS.ReadFile(fmt.Sprintf("sprites/%s/%s.png", category, id))
	if err != nil {
		return nil, err
	}
	decoded, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	bounds := decoded.Bounds()
	rgba := image.NewRGBA(image.Rect(0, 0, bounds.Dx(), bounds.Dy()))
	for y := 0; y < bounds.Dy(); y++ {
		for x := 0; x < bounds.Dx(); x++ {
			rgba.Set(x, y, decoded.At(bounds.Min.X+x, bounds.Min.Y+y))
		}
	}

	spriteMu.Lock()
	imageCache[key] = rgba
	spriteMu.Unlock()
	return rgba, nil
}

// RenderRGBA converts an RGBA image into 24-bit TrueColor Half-Block ANSI art.
// Each terminal cell encodes 2 vertical pixels (top foreground + bottom background).
func RenderRGBA(img *image.RGBA, tint *color.RGBA, strength float64) string {
	if img == nil {
		return ""
	}
	w := img.Bounds().Dx()
	h := img.Bounds().Dy()
	var b strings.Builder

	for y := 0; y < h; y += 2 {
		for x := 0; x < w; x++ {
			top := img.RGBAAt(x, y)
			var bot color.RGBA
			if y+1 < h {
				bot = img.RGBAAt(x, y+1)
			}

			topVis := top.A >= 128
			botVis := bot.A >= 128

			if tint != nil && strength > 0 {
				if topVis {
					top = blendColor(top, *tint, strength)
				}
				if botVis {
					bot = blendColor(bot, *tint, strength)
				}
			}

			switch {
			case topVis && botVis:
				fmt.Fprintf(&b, "\x1b[38;2;%d;%d;%d;48;2;%d;%d;%dm▀\x1b[0m",
					top.R, top.G, top.B, bot.R, bot.G, bot.B)
			case topVis:
				fmt.Fprintf(&b, "\x1b[38;2;%d;%d;%dm▀\x1b[0m", top.R, top.G, top.B)
			case botVis:
				fmt.Fprintf(&b, "\x1b[38;2;%d;%d;%dm▄\x1b[0m", bot.R, bot.G, bot.B)
			default:
				b.WriteByte(' ')
			}
		}
		if y+2 < h {
			b.WriteByte('\n')
		}
	}
	return b.String()
}

func blendColor(base, tint color.RGBA, strength float64) color.RGBA {
	inv := 1.0 - strength
	return color.RGBA{
		R: clampU8(float64(base.R)*inv + float64(tint.R)*strength),
		G: clampU8(float64(base.G)*inv + float64(tint.G)*strength),
		B: clampU8(float64(base.B)*inv + float64(tint.B)*strength),
		A: base.A,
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
