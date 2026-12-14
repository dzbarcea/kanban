// Package tmuxint formats the kb status tmux-bar line, fires the
// warn/over alerts, and wraps the tmux CLI calls (display-message,
// refresh-client).
package tmuxint

import (
	"fmt"
	"strings"
)

const (
	colorDim     = "#9399b2"
	colorRunning = "#a6e3a1"
	colorWarnBg  = "#fab387"
	colorOverBg  = "#f38ba8"
	colorDark    = "#1e1e2e"
)

// StatusInput is everything FormatStatus needs, decoupled from the
// session/store packages so this stays a pure, fast function.
type StatusInput struct {
	HasSession   bool
	Title        string
	ElapsedMin   int // elapsed time on the running session, for display
	AppetiteOn   bool
	HasAppetite  bool
	SpentPlusNow int // card.spent + elapsed, in minutes (burn bar numerator)
	AppetiteMin  int
	WarnAt       float64
	OverAt       float64
}

// FormatStatus renders one line of tmux-formatted status text.
func FormatStatus(in StatusInput) string {
	if !in.HasSession {
		return fmt.Sprintf("#[fg=%s]no session#[default]", colorDim)
	}

	title := escapeHashes(truncate(in.Title, 40))
	body := fmt.Sprintf("● %s %s", title, formatHMM(in.ElapsedMin))

	ratio := 0.0
	showBar := in.AppetiteOn && in.HasAppetite && in.AppetiteMin > 0
	if showBar {
		bar := burnBar(in.SpentPlusNow, in.AppetiteMin)
		body = fmt.Sprintf("%s  %s %s/%s %s", body, bar,
			hoursOneDecimal(in.SpentPlusNow), hoursOneDecimal(in.AppetiteMin),
			remaining(in.SpentPlusNow, in.AppetiteMin))
		ratio = float64(in.SpentPlusNow) / float64(in.AppetiteMin)
	}

	switch {
	case showBar && ratio >= in.OverAt:
		return fmt.Sprintf("#[fg=%s,bg=%s]%s#[default]", colorDark, colorOverBg, body)
	case showBar && ratio >= in.WarnAt:
		return fmt.Sprintf("#[fg=%s,bg=%s]%s#[default]", colorDark, colorWarnBg, body)
	default:
		return fmt.Sprintf("#[fg=%s]%s#[default]", colorRunning, body)
	}
}

func escapeHashes(s string) string {
	return strings.ReplaceAll(s, "#", "##")
}

func truncate(s string, n int) string {
	if len([]rune(s)) <= n {
		return s
	}
	r := []rune(s)
	return string(r[:n-1]) + "…"
}

func formatHMM(minutes int) string {
	h := minutes / 60
	m := minutes % 60
	return fmt.Sprintf("%d:%02d", h, m)
}

// remaining renders the time left on the appetite ("1:12 left"), or how
// far past it the card has gone ("0:18 over").
func remaining(spent, appetite int) string {
	left := appetite - spent
	if left < 0 {
		return formatHMM(-left) + " over"
	}
	return formatHMM(left) + " left"
}

func hoursOneDecimal(minutes int) string {
	return fmt.Sprintf("%.1fh", float64(minutes)/60.0)
}

func burnBar(spent, appetite int) string {
	const cells = 6
	filled := 0
	if appetite > 0 {
		filled = int(float64(spent) / float64(appetite) * cells)
	}
	if filled > cells {
		filled = cells
	}
	if filled < 0 {
		filled = 0
	}
	var b strings.Builder
	for i := 0; i < cells; i++ {
		if i < filled {
			b.WriteString("▰")
		} else {
			b.WriteString("▱")
		}
	}
	return b.String()
}
