package tui

import (
	"image/color"

	"charm.land/lipgloss/v2"
)

var (
	// Base Colors (Adaptive for Light & Dark terminal backgrounds)
	ColorPrimary   color.Color
	ColorSecondary color.Color
	ColorSuccess   color.Color
	ColorEasy      color.Color
	ColorWarning   color.Color
	ColorDanger    color.Color
	ColorMuted     color.Color
	ColorSubtle    color.Color
	ColorBorder    color.Color
	ColorBgCard    color.Color
	ColorText      color.Color

	// Styles
	StyleTitle        lipgloss.Style
	StyleDeckBadge    lipgloss.Style
	StyleProgress     lipgloss.Style
	StyleCountNew     lipgloss.Style
	StyleCountLearn   lipgloss.Style
	StyleCountReview  lipgloss.Style
	StyleCardBox      lipgloss.Style
	StyleDivider      lipgloss.Style
	StyleAnswerHeader lipgloss.Style

	// Buttons for grading
	StyleBtnAgain lipgloss.Style
	StyleBtnHard  lipgloss.Style
	StyleBtnGood  lipgloss.Style
	StyleBtnEasy  lipgloss.Style

	StyleInterval    lipgloss.Style
	StyleHelp        lipgloss.Style
	StyleHelpKey     lipgloss.Style
	StyleSummaryCard lipgloss.Style
	StyleStreak      lipgloss.Style
)

func init() {
	applyTheme(true)
}

func applyTheme(isDark bool) {
	lightDark := lipgloss.LightDark(isDark)

	ColorPrimary = lightDark(lipgloss.Color("#1d4ed8"), lipgloss.Color("#7aa2f7"))   // Blue
	ColorSecondary = lightDark(lipgloss.Color("#6d28d9"), lipgloss.Color("#bb9af7")) // Violet
	ColorSuccess = lightDark(lipgloss.Color("#15803d"), lipgloss.Color("#9ece6a"))   // Green (Good)
	ColorEasy = lightDark(lipgloss.Color("#0369a1"), lipgloss.Color("#7dcfff"))      // Cyan (Easy)
	ColorWarning = lightDark(lipgloss.Color("#b45309"), lipgloss.Color("#e0af68"))   // Amber (Hard)
	ColorDanger = lightDark(lipgloss.Color("#b91c1c"), lipgloss.Color("#f7768e"))    // Red (Again)
	ColorMuted = lightDark(lipgloss.Color("#6b7280"), lipgloss.Color("#565f89"))     // Grey
	ColorSubtle = lightDark(lipgloss.Color("#374151"), lipgloss.Color("#787c99"))    // Slate
	ColorBorder = lightDark(lipgloss.Color("#9ca3af"), lipgloss.Color("#414868"))    // Border
	ColorBgCard = lightDark(lipgloss.Color("#f3f4f6"), lipgloss.Color("#1f2335"))    // Surface
	ColorText = lightDark(lipgloss.Color("#111827"), lipgloss.Color("#f3f4f6"))      // Foreground

	StyleTitle = lipgloss.NewStyle().
		Bold(true).
		Foreground(ColorPrimary)

	StyleDeckBadge = lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#ffffff")).
		Background(lightDark(lipgloss.Color("#1e40af"), lipgloss.Color("#3d59a1"))).
		Padding(0, 1)

	StyleProgress = lipgloss.NewStyle().
		Foreground(ColorSubtle)

	StyleCountNew = lipgloss.NewStyle().
		Foreground(ColorEasy).
		Bold(true)

	StyleCountLearn = lipgloss.NewStyle().
		Foreground(ColorWarning).
		Bold(true)

	StyleCountReview = lipgloss.NewStyle().
		Foreground(ColorSuccess).
		Bold(true)

	StyleCardBox = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(ColorBorder).
		Padding(1, 2).
		Margin(0, 0)

	StyleDivider = lipgloss.NewStyle().
		Foreground(ColorBorder)

	StyleAnswerHeader = lipgloss.NewStyle().
		Foreground(ColorSecondary).
		Bold(true)

	StyleBtnAgain = lipgloss.NewStyle().
		Foreground(ColorDanger).
		Bold(true).
		Padding(0, 1)

	StyleBtnHard = lipgloss.NewStyle().
		Foreground(ColorWarning).
		Bold(true).
		Padding(0, 1)

	StyleBtnGood = lipgloss.NewStyle().
		Foreground(ColorSuccess).
		Bold(true).
		Padding(0, 1)

	StyleBtnEasy = lipgloss.NewStyle().
		Foreground(ColorEasy).
		Bold(true).
		Padding(0, 1)

	StyleInterval = lipgloss.NewStyle().
		Foreground(ColorSubtle)

	StyleHelp = lipgloss.NewStyle().
		Foreground(ColorMuted)

	StyleHelpKey = lipgloss.NewStyle().
		Foreground(ColorSubtle).
		Bold(true)

	StyleSummaryCard = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(ColorPrimary).
		Padding(1, 3)

	StyleStreak = lipgloss.NewStyle().
		Foreground(ColorWarning).
		Bold(true)
}
