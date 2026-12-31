package ui

import (
	"fmt"
	"math"
	"strings"

	"github.com/silverogic/consolord/internal/game"
)

type rgb struct {
	r, g, b int
}

// RenderTileMap renders a 2x1 color-block tilemap centered around the player with
// day/night lighting tint, night torchlight radius, and animated water ripples.
func RenderTileMap(tm *game.TileMap, tod game.TimeOfDay, animFrame int, viewCols int) string {
	if tm == nil || tm.Height == 0 {
		return ""
	}
	if viewCols <= 0 || viewCols > tm.Width {
		viewCols = tm.Width
	}

	// Horizontal camera centered on player
	startX := tm.PlayerX - viewCols/2
	if startX < 0 {
		startX = 0
	}
	if startX+viewCols > tm.Width {
		startX = max(0, tm.Width-viewCols)
	}
	endX := min(tm.Width, startX+viewCols)

	var b strings.Builder
	for y := 0; y < tm.Height; y++ {
		row := tm.Tiles[y]
		for x := startX; x < endX; x++ {
			ch := '.'
			if x < len(row) {
				ch = row[x]
			}
			isPlayer := x == tm.PlayerX && y == tm.PlayerY
			glyph, fg, bg := tileAppearance(ch, isPlayer, animFrame)

			// Apply time-of-day & night torchlight lighting
			dx := float64(x - tm.PlayerX)
			dy := float64(y - tm.PlayerY)
			dist := math.Sqrt(dx*dx + dy*dy)
			fg = applyLighting(fg, tod, dist)
			bg = applyLighting(bg, tod, dist)

			if isPlayer {
				fmt.Fprintf(&b, "\x1b[1;38;2;%d;%d;%d;48;2;%d;%d;%dm%s\x1b[0m",
					fg.r, fg.g, fg.b, bg.r, bg.g, bg.b, glyph)
			} else {
				fmt.Fprintf(&b, "\x1b[38;2;%d;%d;%d;48;2;%d;%d;%dm%s\x1b[0m",
					fg.r, fg.g, fg.b, bg.r, bg.g, bg.b, glyph)
			}
		}
		if y < tm.Height-1 {
			b.WriteByte('\n')
		}
	}
	return b.String()
}

func tileAppearance(ch rune, isPlayer bool, animFrame int) (string, rgb, rgb) {
	if isPlayer {
		return "@@", rgb{255, 224, 112}, rgb{74, 58, 42}
	}
	switch ch {
	case '#':
		return "▓▒", rgb{124, 116, 106}, rgb{56, 52, 48}
	case '+', '-', '|':
		return "▓▓", rgb{156, 106, 68}, rgb{72, 48, 34}
	case '.':
		return "··", rgb{112, 100, 84}, rgb{46, 42, 36}
	case '~':
		if animFrame%2 == 0 {
			return "≈~", rgb{116, 192, 245}, rgb{32, 74, 128}
		}
		return "~≈", rgb{144, 212, 255}, rgb{28, 66, 118}
	case '^':
		return "▲▲", rgb{88, 166, 86}, rgb{36, 66, 38}
	case ',':
		return ",,", rgb{114, 178, 86}, rgb{42, 64, 38}
	case 'T':
		return "T!", rgb{255, 210, 102}, rgb{128, 62, 32}
	case 'M':
		return "M$", rgb{126, 232, 240}, rgb{34, 88, 106}
	case 'B':
		return "B?", rgb{224, 164, 248}, rgb{78, 46, 98}
	case '>':
		return ">>", rgb{162, 242, 122}, rgb{44, 88, 42}
	case '<':
		return "<<", rgb{162, 242, 122}, rgb{44, 88, 42}
	case '*':
		return "**", rgb{176, 246, 112}, rgb{42, 72, 38}
	case '$':
		return "$$", rgb{255, 218, 84}, rgb{92, 68, 28}
	default:
		if (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') {
			return string(ch) + "!", rgb{255, 112, 118}, rgb{92, 34, 38}
		}
		return "  ", rgb{180, 170, 155}, rgb{40, 36, 32}
	}
}

func applyLighting(c rgb, tod game.TimeOfDay, dist float64) rgb {
	r, g, b := float64(c.r), float64(c.g), float64(c.b)
	switch tod {
	case game.TimeMorning:
		r += 12
		g += 6
		b -= 6
	case game.TimeEvening:
		r += 16
		g -= 8
		b -= 18
	case game.TimeNight:
		// Torchlight warm glow near player (radius 5.5), deep indigo darkness outside
		if dist < 5.5 {
			warmth := 1.0 - (dist / 5.5)
			r = r*(0.45+0.60*warmth) + 28*warmth
			g = g*(0.45+0.50*warmth) + 14*warmth
			b = b*(0.58+0.25*warmth)
		} else {
			r *= 0.34
			g *= 0.38
			b *= 0.56
		}
	}
	return rgb{
		r: clampRGB(r),
		g: clampRGB(g),
		b: clampRGB(b),
	}
}

func clampRGB(v float64) int {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return int(v)
}
