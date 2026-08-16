package styles

import "charm.land/lipgloss/v2"

var (
	HeatNone = lipgloss.NewStyle().Foreground(lipgloss.Color("#2C2628"))
	HeatLow  = lipgloss.NewStyle().Foreground(lipgloss.Color("#5C2634"))
	HeatMid  = lipgloss.NewStyle().Foreground(lipgloss.Color("#86304A"))
	HeatHigh = lipgloss.NewStyle().Foreground(lipgloss.Color("#AF3C5F"))
	HeatPeak = lipgloss.NewStyle().Foreground(lipgloss.Color("#D64C75"))

	PaneBorder = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#555"))

	Selected = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#D64C75")).
			Bold(true)

	Muted = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#555"))

	Title = lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#fff"))
)
