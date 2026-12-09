package tui

import "github.com/charmbracelet/lipgloss"

var (
	colorBlurple = lipgloss.Color("#5865F2")
	colorGreen   = lipgloss.Color("#57F287")
	colorYellow  = lipgloss.Color("#FEE75C")
	colorRed     = lipgloss.Color("#ED4245")
	colorText    = lipgloss.Color("#F2F3F5")
	colorSubtext = lipgloss.Color("#B5BAC1")
	colorMuted   = lipgloss.Color("#80848E")
	colorBorder  = lipgloss.Color("#3F4147")
	colorCardBg  = lipgloss.Color("#232428")
	colorPanelBg = lipgloss.Color("#1E1F22")

	styleTitle = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorText).
			Background(colorBlurple).
			Padding(0, 1)

	styleSubtitle = lipgloss.NewStyle().
			Foreground(colorSubtext)

	stylePanel = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colorBorder).
			Padding(1, 2)

	styleActivePanel = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(colorBlurple).
				Padding(1, 2)

	styleDiscordCard = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(colorBlurple).
				Background(colorCardBg).
				Padding(1, 2)

	styleTabActive = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorText).
			Background(colorBlurple).
			Padding(0, 2)

	styleTabInactive = lipgloss.NewStyle().
				Foreground(colorSubtext).
				Background(colorPanelBg).
				Padding(0, 2)

	stylePillGreen = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#111214")).
			Background(colorGreen).
			Padding(0, 1)

	stylePillRed = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorText).
			Background(colorRed).
			Padding(0, 1)

	stylePillYellow = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#111214")).
			Background(colorYellow).
			Padding(0, 1)

	stylePillMuted = lipgloss.NewStyle().
			Foreground(colorSubtext).
			Background(colorBorder).
			Padding(0, 1)

	styleSectionHeader = lipgloss.NewStyle().
				Bold(true).
				Foreground(colorBlurple)

	styleCursor = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorBlurple)

	styleSelectedRow = lipgloss.NewStyle().
				Bold(true).
				Foreground(colorText)

	styleNormalRow = lipgloss.NewStyle().
			Foreground(colorSubtext)

	styleHint = lipgloss.NewStyle().
			Foreground(colorMuted)

	styleError = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorRed)

	styleSuccess = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorGreen)
)
