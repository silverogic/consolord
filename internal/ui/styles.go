package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

var (
	colorGold   = lipgloss.Color("#E5B85C")
	colorCream  = lipgloss.Color("#F2E9D8")
	colorMuted  = lipgloss.Color("#8B8579")
	colorBorder = lipgloss.Color("#5E5649")
	colorRed    = lipgloss.Color("#E06C75")
	colorGreen  = lipgloss.Color("#98C379")
	colorCyan   = lipgloss.Color("#56B6C2")
	colorBlue   = lipgloss.Color("#61AFEF")
	colorPurple = lipgloss.Color("#C678DD")
	colorAmber  = lipgloss.Color("#D19A66")
	colorBgDark = lipgloss.Color("#1E1B18")

	styleHeader = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorGold).
			Background(colorBgDark).
			Padding(0, 1)

	styleModeBadge = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#1E1B18")).
			Background(colorGold).
			Padding(0, 1)

	stylePanel = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colorBorder).
			Padding(0, 1)

	styleTitle = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorGold)

	styleSubtle = lipgloss.NewStyle().
			Foreground(colorMuted)

	styleSelected = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorGold)

	stylePrompt = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorGreen)

	styleHP      = lipgloss.NewStyle().Foreground(colorRed)
	styleHunger  = lipgloss.NewStyle().Foreground(colorAmber)
	styleStamina = lipgloss.NewStyle().Foreground(colorCyan)
	styleGoldTxt = lipgloss.NewStyle().Bold(true).Foreground(colorGold)
	styleDanger  = lipgloss.NewStyle().Bold(true).Foreground(colorRed)
	styleGood    = lipgloss.NewStyle().Foreground(colorGreen)
)

func renderBar(cur, maxVal, width int, st lipgloss.Style) string {
	if maxVal <= 0 {
		maxVal = 1
	}
	if cur < 0 {
		cur = 0
	}
	if cur > maxVal {
		cur = maxVal
	}
	filled := (cur * width) / maxVal
	if cur > 0 && filled == 0 {
		filled = 1
	}
	empty := width - filled
	return "[" + st.Render(strings.Repeat("#", filled)) + styleSubtle.Render(strings.Repeat("-", empty)) + "]"
}
