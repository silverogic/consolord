package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/silverogic/consolord/internal/game"
)

var (
	tilePlayer  = lipgloss.NewStyle().Bold(true).Foreground(colorGold)
	tileWall    = lipgloss.NewStyle().Foreground(lipgloss.Color("#706A60"))
	tileRoad    = lipgloss.NewStyle().Foreground(lipgloss.Color("#4A4640"))
	tileWater   = lipgloss.NewStyle().Foreground(colorBlue)
	tileTree    = lipgloss.NewStyle().Foreground(colorGreen)
	tileTavern  = lipgloss.NewStyle().Bold(true).Foreground(colorAmber)
	tileMarket  = lipgloss.NewStyle().Bold(true).Foreground(colorCyan)
	tileBoard   = lipgloss.NewStyle().Bold(true).Foreground(colorPurple)
	tileGate    = lipgloss.NewStyle().Bold(true).Foreground(colorGreen)
	tileForage  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#A3E635"))
	tileChest   = lipgloss.NewStyle().Bold(true).Foreground(colorGold)
	tileMonster = lipgloss.NewStyle().Bold(true).Foreground(colorRed)
)

// RenderTileMap renders the 2D ASCII tilemap with Lip Gloss colors.
// Every tile is strictly single-width ASCII so alignment never breaks alongside CJK UI text.
func RenderTileMap(tm *game.TileMap) string {
	if tm == nil {
		return ""
	}
	var b strings.Builder
	for y, row := range tm.Tiles {
		for x, ch := range row {
			if x == tm.PlayerX && y == tm.PlayerY {
				b.WriteString(tilePlayer.Render("@"))
				continue
			}
			b.WriteString(styleTile(ch))
		}
		if y < len(tm.Tiles)-1 {
			b.WriteByte('\n')
		}
	}
	return b.String()
}

func styleTile(ch rune) string {
	s := string(ch)
	switch ch {
	case '#', '+', '-', '|':
		return tileWall.Render(s)
	case '.':
		return tileRoad.Render(s)
	case '~':
		return tileWater.Render(s)
	case '^', ',':
		return tileTree.Render(s)
	case 'T':
		return tileTavern.Render(s)
	case 'M':
		return tileMarket.Render(s)
	case 'B':
		return tileBoard.Render(s)
	case '>', '<':
		return tileGate.Render(s)
	case '*':
		return tileForage.Render(s)
	case '$':
		return tileChest.Render(s)
	default:
		// Monster symbols (s, w, g, G, p, S, k, K)
		if (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') {
			return tileMonster.Render(s)
		}
		return s
	}
}

func MonsterASCII(monsterID string) string {
	switch monsterID {
	case "slime":
		return "   .---.\n  / o o \\\n (  ___  )\n  '-----'"
	case "wolf":
		return "  /\\___/\\\n (  o o  )\n  \\  ^  /\n   '' '' "
	case "goblin":
		return "  <\\_o_/>\n   /| |\\\n    / \\ "
	case "rock_golem":
		return "  [#####]\n /[o   o]\\\n  [#####]\n   || || "
	case "dark_knight":
		return "   _[#]_\n  / |o| \\\n /|=====|\\\n   /   \\ "
	default:
		return "   .-'-.\n  / o o \\\n  \\  -  /\n  /|   |\\"
	}
}
