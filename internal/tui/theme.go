package tui

import "github.com/charmbracelet/lipgloss"

// Theme is the Catppuccin Mocha palette, kept in one struct so it can be
// swapped.
type Theme struct {
	Background    lipgloss.Color
	BarBackground lipgloss.Color
	Surface       lipgloss.Color
	Text          lipgloss.Color
	DimText       lipgloss.Color
	Accent        lipgloss.Color // selection accent, info
	OK            lipgloss.Color // ok, running
	Warning       lipgloss.Color // warning, 80%
	P2            lipgloss.Color
	P1            lipgloss.Color // p1, over limit
	TmuxTag       lipgloss.Color
}

var Mocha = Theme{
	Background:    lipgloss.Color("#1e1e2e"),
	BarBackground: lipgloss.Color("#181825"),
	Surface:       lipgloss.Color("#313244"),
	Text:          lipgloss.Color("#cdd6f4"),
	DimText:       lipgloss.Color("#9399b2"),
	Accent:        lipgloss.Color("#89b4fa"),
	OK:            lipgloss.Color("#a6e3a1"),
	Warning:       lipgloss.Color("#fab387"),
	P2:            lipgloss.Color("#f9e2af"),
	P1:            lipgloss.Color("#f38ba8"),
	TmuxTag:       lipgloss.Color("#cba6f7"),
}

type Styles struct {
	Base         lipgloss.Style
	ColHeader    lipgloss.Style
	ColHeaderHot lipgloss.Style
	Selected     lipgloss.Style
	Dim          lipgloss.Style
	P1           lipgloss.Style
	P2           lipgloss.Style
	P3           lipgloss.Style
	OK           lipgloss.Style
	Warning      lipgloss.Style
	Info         lipgloss.Style
	StatusBar    lipgloss.Style
	Bold         lipgloss.Style
}

func NewStyles(t Theme) Styles {
	return Styles{
		Base:         lipgloss.NewStyle().Foreground(t.Text),
		ColHeader:    lipgloss.NewStyle().Foreground(t.DimText).Bold(true),
		ColHeaderHot: lipgloss.NewStyle().Foreground(t.Warning).Bold(true),
		Selected:     lipgloss.NewStyle().Background(t.Surface).Foreground(t.Text),
		Dim:          lipgloss.NewStyle().Foreground(t.DimText),
		P1:           lipgloss.NewStyle().Foreground(t.P1),
		P2:           lipgloss.NewStyle().Foreground(t.P2),
		P3:           lipgloss.NewStyle().Foreground(t.DimText),
		OK:           lipgloss.NewStyle().Foreground(t.OK),
		Warning:      lipgloss.NewStyle().Foreground(t.Warning),
		Info:         lipgloss.NewStyle().Foreground(t.Accent),
		StatusBar:    lipgloss.NewStyle().Background(t.BarBackground).Foreground(t.DimText),
		Bold:         lipgloss.NewStyle().Bold(true),
	}
}
