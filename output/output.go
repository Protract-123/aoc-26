package output

import "charm.land/lipgloss/v2"

var (
	Label  = lipgloss.NewStyle().Foreground(lipgloss.White)
	Answer = lipgloss.NewStyle().Foreground(lipgloss.Magenta)
	Error  = lipgloss.NewStyle().Foreground(lipgloss.Red)
)
