package tui

import "github.com/charmbracelet/lipgloss"

var (
	colAccent = lipgloss.Color("#7aa2f7")
	colGreen  = lipgloss.Color("#9ece6a")
	colRed    = lipgloss.Color("#f7768e")
	colYellow = lipgloss.Color("#e0af68")
	colDim    = lipgloss.Color("#8a93b2")
)

var (
	titleStyle     = lipgloss.NewStyle().Bold(true).Foreground(colAccent)
	cursorStyle    = lipgloss.NewStyle().Bold(true).Foreground(colAccent)
	checkedStyle   = lipgloss.NewStyle().Foreground(colGreen)
	uncheckedStyle = lipgloss.NewStyle().Foreground(colDim)
	dimStyle       = lipgloss.NewStyle().Foreground(colDim)
	okStyle        = lipgloss.NewStyle().Bold(true).Foreground(colGreen)
	errStyle       = lipgloss.NewStyle().Bold(true).Foreground(colRed)
	warnStyle      = lipgloss.NewStyle().Foreground(colYellow)
	runStyle       = lipgloss.NewStyle().Bold(true).Foreground(colAccent)
	stepDoneStyle  = lipgloss.NewStyle().Foreground(colGreen)
	stepPendStyle  = lipgloss.NewStyle().Foreground(colDim)
	stepFailStyle  = lipgloss.NewStyle().Bold(true).Foreground(colRed)
)
