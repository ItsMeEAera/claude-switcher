package tui

import "github.com/charmbracelet/lipgloss"

var (
	Purple      = lipgloss.Color("99")
	Cyan        = lipgloss.Color("87")
	Green       = lipgloss.Color("42")
	Red         = lipgloss.Color("196")
	Dim         = lipgloss.Color("241")
	DimBorder   = lipgloss.Color("238")
	White       = lipgloss.Color("255")
	BgHighlight = lipgloss.Color("236")

	TitleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(White)

	SubtitleStyle = lipgloss.NewStyle().
			Foreground(Dim)

	ActiveStyle = lipgloss.NewStyle().
			Foreground(Green).
			Bold(true)

	InactiveStyle = lipgloss.NewStyle().
			Foreground(Dim)

	CursorStyle = lipgloss.NewStyle().
			Foreground(Cyan).
			Bold(true)

	URLStyle = lipgloss.NewStyle().
			Foreground(Dim)

	SuccessStyle = lipgloss.NewStyle().
			Foreground(Green)

	ErrorStyle = lipgloss.NewStyle().
			Foreground(Red)

	HelpStyle = lipgloss.NewStyle().
			Foreground(Dim)

	HeaderStyle = lipgloss.NewStyle().
			Foreground(Purple).
			Bold(true)

	CardSelectedStyle = lipgloss.NewStyle().
				Background(BgHighlight).
				Padding(0, 1)
)
