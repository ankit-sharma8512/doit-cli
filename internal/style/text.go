package style

import "charm.land/lipgloss/v2"

var Title = lipgloss.NewStyle().Foreground(lipgloss.Color("99"))   // orange
var Command = lipgloss.NewStyle().Foreground(lipgloss.Color("67")) // yellow
var Accent = lipgloss.NewStyle().Foreground(lipgloss.Color("244")) // gray
var Error = lipgloss.NewStyle().Foreground(lipgloss.Color("196"))  // red
var Success = lipgloss.NewStyle().Foreground(lipgloss.Green)       // green
