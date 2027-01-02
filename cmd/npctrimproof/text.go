package main

import (
	"image"
	"image/color"
	"image/draw"
	"os"
	"strings"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

// trimFont wraps the game's embedded Korean/Latin OTF so proof labels render in
// both languages (the basicfont fallback only covers ASCII).
type trimFont struct {
	ttf *opentype.Font
}

func loadTrimFont() (*trimFont, error) {
	raw, err := os.ReadFile("internal/gfx/assets/font.otf")
	if err != nil {
		return nil, err
	}
	ttf, err := opentype.Parse(raw)
	if err != nil {
		return nil, err
	}
	return &trimFont{ttf: ttf}, nil
}

func (f *trimFont) face(size float64) font.Face {
	face, err := opentype.NewFace(f.ttf, &opentype.FaceOptions{
		Size:    size,
		DPI:     72,
		Hinting: font.HintingNone,
	})
	if err != nil {
		panic(err)
	}
	return face
}

func (f *trimFont) measure(face font.Face, s string) int {
	return font.MeasureString(face, s).Ceil()
}

func drawTrimText(dst draw.Image, face font.Face, x, baseline int, text string, c color.Color) {
	d := &font.Drawer{
		Dst:  dst,
		Src:  image.NewUniform(c),
		Face: face,
		Dot:  fixed.P(x, baseline),
	}
	d.DrawString(text)
}

func drawTrimTextRight(dst draw.Image, face font.Face, rightX, baseline int, text string, c color.Color) int {
	w := font.MeasureString(face, text).Ceil()
	drawTrimText(dst, face, rightX-w, baseline, text, c)
	return w
}

// drawTrimWrapped draws text wrapped to maxW (rune-aware for Korean) and
// returns the next baseline y.
func drawTrimWrapped(dst draw.Image, face font.Face, x, baseline, maxW, lineH int, text string, c color.Color) int {
	var line string
	y := baseline
	flush := func() {
		if line != "" {
			drawTrimText(dst, face, x, y, line, c)
			y += lineH
			line = ""
		}
	}
	for _, r := range text {
		if r == '\n' {
			flush()
			continue
		}
		cand := line + string(r)
		if line != "" && font.MeasureString(face, cand).Ceil() > maxW {
			flush()
			line = string(r)
		} else {
			line = cand
		}
	}
	if strings.TrimSpace(line) != "" {
		drawTrimText(dst, face, x, y, line, c)
		y += lineH
	}
	return y
}
