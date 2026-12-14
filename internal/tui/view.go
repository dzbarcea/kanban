package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"

	"kb/internal/config"
	"kb/internal/rules"
	"kb/internal/store"
)

func (m *Model) View() string {
	if m.quitting {
		return ""
	}
	st := NewStyles(Mocha)

	switch m.mode {
	case viewHelp:
		return m.renderOverlay(st, "HELP", helpText())
	case viewCompleted:
		return m.renderOverlay(st, "COMPLETED", m.overlay)
	case viewWeekly:
		return m.renderOverlay(st, "WEEKLY REVIEW", m.overlay)
	}

	var b strings.Builder
	b.WriteString(m.renderBoard(st))
	b.WriteString("\n")
	b.WriteString(m.renderDetail(st))
	b.WriteString("\n")
	b.WriteString(m.renderMessageOrPrompt(st))
	b.WriteString("\n")
	b.WriteString(m.renderStatusLine(st))
	return b.String()
}

// outerColWidth is the full width (borders included) given to each
// column box.
func outerColWidth(n, total int) int {
	if n <= 0 {
		n = 1
	}
	w := total / n
	if w < 20 {
		w = 20
	}
	return w
}

func (m *Model) renderBoard(st Styles) string {
	cols := m.visibleCols()
	width := m.width
	if width <= 0 {
		width = 100
	}
	outer := outerColWidth(len(cols), width)
	// Border (1) + padding (1) on each side = 4 columns of overhead.
	inner := outer - 4
	if inner < 12 {
		inner = 12
	}

	var boxes []string
	for _, name := range cols {
		boxes = append(boxes, m.columnBox(st, name, inner))
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, boxes...)
}

// padLine right-pads (or truncates) s to exactly `width` visible
// columns, measuring width with lipgloss so embedded ANSI color codes
// don't throw off the count. Lines are pre-padded like this, rather than
// relying on lipgloss's own Width()/wordwrap machinery on multi-line
// blocks, because nesting several Width() calls (per-line, then again
// on the whole box body) produced inconsistent wrapping between
// columns.
func padLine(s string, width int) string {
	w := lipgloss.Width(s)
	if w >= width {
		return s
	}
	return s + strings.Repeat(" ", width-w)
}

func (m *Model) columnBox(st Styles, name string, inner int) string {
	focused := name == m.selCol

	borderColor := Mocha.Surface
	if focused {
		borderColor = Mocha.Accent
	}

	box := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(borderColor).
		Padding(0, 1)

	var lines []string
	lines = append(lines, padLine(m.columnHeaderLine(st, name, inner), inner))
	lines = append(lines, st.Dim.Render(strings.Repeat("─", inner)))

	cards := m.sortedCards(name)
	for _, c := range cards {
		for _, line := range m.renderCardRow(st, c, name, inner) {
			lines = append(lines, padLine(line, inner))
		}
	}
	if len(cards) == 0 {
		lines = append(lines, padLine(st.Dim.Render("(empty)"), inner))
	}

	return box.Render(strings.Join(lines, "\n"))
}

func (m *Model) columnHeaderLine(st Styles, name string, inner int) string {
	count := len(m.sortedCards(name))
	label := fmt.Sprintf("%s %d", strings.ToUpper(name), count)
	style := st.ColHeader
	if name == store.ColActive && m.cfg.Features.ActiveCap > 0 {
		label = fmt.Sprintf("%s %d/%d", strings.ToUpper(name), count, m.cfg.Features.ActiveCap)
		if count >= m.cfg.Features.ActiveCap {
			style = st.ColHeaderHot
		}
	}
	if name == store.ColSomeday {
		style = st.Dim
	}
	return style.Render(label)
}

// rowPainter styles the pieces of one row. Each piece is rendered on its
// own with the row's background, because a styled piece ends with a reset
// that would cut off a background wrapped around the whole line.
type rowPainter struct {
	selected bool
	dimmed   bool
	bg       lipgloss.TerminalColor
	base     lipgloss.Style
}

func newRowPainter(st Styles, selected, dimmed bool) rowPainter {
	base := lipgloss.NewStyle()
	if selected {
		base = st.Selected
	}
	if dimmed {
		base = base.Foreground(st.Dim.GetForeground())
	}
	return rowPainter{selected: selected, dimmed: dimmed, bg: st.Selected.GetBackground(), base: base}
}

// seg renders text in style s, on the row background when selected.
func (r rowPainter) seg(s lipgloss.Style, text string) string {
	if r.selected {
		s = s.Background(r.bg)
	}
	return s.Render(text)
}

// text renders text in the row's base style.
func (r rowPainter) text(text string) string { return r.base.Render(text) }

// pad fills line out to width with the row background.
func (r rowPainter) pad(line string, width int) string {
	if n := width - lipgloss.Width(line); n > 0 {
		return line + r.text(strings.Repeat(" ", n))
	}
	return line
}

// typeIcon is the type's icon plus a space, in the accent colour, or ""
// when icons are off. A type with no icon gets blanks when icons are on,
// so titles stay aligned.
func typeIcon(st Styles, r rowPainter, types config.Types, typ string) string {
	if !types.IconsOn() {
		return ""
	}
	icon := types.Icon(typ)
	if icon == "" {
		return r.text("  ")
	}
	if r.dimmed {
		return r.text(icon + " ")
	}
	return r.seg(st.Info, icon) + r.text(" ")
}

// priorityLabel is "p1 " etc. in the priority colour, or "" when unset.
func priorityLabel(st Styles, r rowPainter, p int) string {
	switch p {
	case 1:
		return r.seg(st.P1, "p1") + r.text(" ")
	case 2:
		return r.seg(st.P2, "p2") + r.text(" ")
	case 3:
		return r.seg(st.P3, "p3") + r.text(" ")
	}
	return ""
}

func (m *Model) renderCardRow(st Styles, c *store.Card, colName string, w int) []string {
	selected := c.ID == m.selID
	r := newRowPainter(st, selected, colName == store.ColSomeday)
	dot := r.text(" ")
	if m.running != nil && m.running.ID == c.ID {
		dot = r.seg(st.OK, "●")
	}
	icon := typeIcon(st, r, m.cfg.CardTypes(), c.Type)
	title := truncateDisplay(c.Title, w-6-lipgloss.Width(icon))
	line := dot + r.text(" ") + priorityLabel(st, r, c.P) + icon + r.text(title)
	if selected {
		line = r.pad(line, w)
	}
	lines := []string{line}

	if m.cfg.Features.Appetite && (colName == store.ColNext || colName == store.ColActive) {
		if !c.HasLimit() {
			lines = append(lines, st.Dim.Render(fmt.Sprintf("  %s · no limit", rules.FormatHoursOneDecimal(c.SpentMin))))
		} else {
			spent := c.SpentMin
			bar := burnBarCells(spent, c.AppetiteMin)
			text := fmt.Sprintf("  %s %s/%s", bar, rules.FormatHoursOneDecimal(spent), rules.FormatHoursOneDecimal(c.AppetiteMin))
			if spent >= c.AppetiteMin {
				lines = append(lines, st.Warning.Render(text))
			} else {
				lines = append(lines, st.Dim.Render(text))
			}
		}
	}
	return lines
}

func burnBarCells(spent, appetite int) string {
	const cells = 6
	filled := 0
	if appetite > 0 {
		filled = int(float64(spent) / float64(appetite) * cells)
	}
	if filled > cells {
		filled = cells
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

func truncateDisplay(s string, n int) string {
	if n < 1 {
		n = 1
	}
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-1]) + "…"
}

func (m *Model) renderDetail(st Styles) string {
	c := m.selectedCard()
	if c == nil {
		return st.Dim.Render("(no card selected)")
	}
	var b strings.Builder
	b.WriteString(st.Bold.Render(c.Title))
	b.WriteString("\n")

	meta := c.Type
	if icon := m.cfg.CardTypes().Icon(c.Type); icon != "" {
		meta = icon + " " + meta
	}
	if c.P != 0 {
		meta += fmt.Sprintf(" · p%d", c.P)
	}
	if c.Due != "" {
		meta += " · due " + c.Due[5:]
	}
	if m.cfg.Features.Appetite && c.HasLimit() {
		if c.HasOriginal && c.OriginalMin != c.AppetiteMin {
			meta += fmt.Sprintf(" · %s of %s (was %s)",
				rules.FormatHoursOneDecimal(c.SpentMin), rules.FormatHoursOneDecimal(c.AppetiteMin), rules.FormatHoursOneDecimal(c.OriginalMin))
		} else {
			meta += fmt.Sprintf(" · %s of %s", rules.FormatHoursOneDecimal(c.SpentMin), rules.FormatHoursOneDecimal(c.AppetiteMin))
		}
	} else {
		meta += fmt.Sprintf(" · %s spent", rules.FormatHoursOneDecimal(c.SpentMin))
		if m.cfg.Features.Appetite {
			meta += " · no limit"
		}
	}
	b.WriteString(st.Dim.Render(meta))
	b.WriteString("\n")

	if c.Description != "" {
		firstLine := strings.SplitN(c.Description, "\n", 2)[0]
		b.WriteString(firstLine)
		b.WriteString("\n")
	}

	if m.cfg.Features.NextUp && len(c.Next) > 0 {
		shown := c.Next
		extra := 0
		if len(shown) > 3 {
			shown = shown[:3]
			extra = len(c.Next) - 3
		}
		for i, item := range shown {
			if i == 2 && extra > 0 {
				b.WriteString(fmt.Sprintf("  › %s (+%d more)\n", item, extra))
			} else {
				b.WriteString(fmt.Sprintf("  › %s\n", item))
			}
		}
	}

	b.WriteString(st.Dim.Render(hintForColumn(m.cardColumn(c))))
	return b.String()
}

func hintForColumn(col string) string {
	switch col {
	case store.ColInbox:
		return "l next/active · p park · x drop · a capture · t type · 1-3 priority (0 clears)"
	case store.ColNext:
		return "h/l move · d done · p park · s session (in Active) · t type · 1-3 priority (0 clears)"
	case store.ColActive:
		return "s start/stop · h/l move · d done · p park · t type · 1-3 priority (0 clears)"
	case store.ColReview:
		return "c continue · d done · p park · x drop · t type · 1-3 priority (0 clears)"
	case store.ColSomeday:
		return "h triage to Inbox · p already parked · d done · t type · 1-3 priority (0 clears)"
	}
	return ""
}

func (m *Model) renderMessageOrPrompt(st Styles) string {
	if m.prompt == promptType {
		label := "type: "
		if m.typeCardID != "" {
			if c, _ := m.board.FindCard(m.typeCardID); c != nil {
				label = fmt.Sprintf("type for %q: ", truncateDisplay(c.Title, 30))
			}
		} else {
			label = fmt.Sprintf("type for %q: ", truncateDisplay(m.captureTitle, 30))
		}
		hint := "  ←/→ choose · enter ok · esc back"
		avail := m.width - lipgloss.Width(label)
		if m.width <= 0 {
			avail = 0
		} else if avail-lipgloss.Width(hint) > 40 {
			avail -= lipgloss.Width(hint)
		} else {
			hint = ""
		}
		return st.Info.Render(label) + m.typePick.render(st, avail) + st.Dim.Render(hint)
	}
	if m.prompt != promptNone {
		label := ""
		switch m.prompt {
		case promptCapture:
			label = "idea: "
		case promptAppetiteHours:
			label = "hours for this card (blank = no limit)> "
		case promptContinueHours:
			label = "continue with how many more hours> "
		}
		// Typing always happens at the end, so draw a block cursor there.
		cursor := st.Info.Reverse(true).Render(" ")
		return st.Info.Render(label+m.promptInput) + cursor
	}
	if m.message == "" {
		return ""
	}
	switch m.messageKind {
	case msgOK:
		return st.OK.Render(m.message)
	case msgWarn:
		return st.Warning.Render(m.message)
	case msgInfo:
		return st.Info.Render(m.message)
	default:
		return st.Dim.Render(m.message)
	}
}

func (m *Model) renderStatusLine(st Styles) string {
	left := "board.md · sorted by priority"
	inboxCount := 0
	if col := m.board.Column(store.ColInbox); col != nil {
		inboxCount = len(col.Cards)
	}
	doneThisWeek := m.doneThisWeekCount()
	right := fmt.Sprintf("inbox %d · done this week %d · ? help", inboxCount, doneThisWeek)
	width := m.width
	if width <= 0 {
		width = 100
	}
	pad := width - len([]rune(left)) - len([]rune(right))
	if pad < 1 {
		pad = 1
	}
	return st.StatusBar.Render(left + strings.Repeat(" ", pad) + right)
}

func (m *Model) doneThisWeekCount() int {
	cards, err := store.ReadCompletedLike(m.dataDir + "/done.md")
	if err != nil {
		return 0
	}
	y, w := time.Now().ISOWeek()
	n := 0
	for _, c := range cards {
		t, err := time.ParseInLocation("2006-01-02", c.CompletedDate, time.Local)
		if err != nil {
			continue
		}
		cy, cw := t.ISOWeek()
		if cy == y && cw == w {
			n++
		}
	}
	return n
}

func (m *Model) renderOverlay(st Styles, title, body string) string {
	lines := strings.Split(body, "\n")
	height := m.height - 2
	if height < 5 {
		height = 20
	}
	start := m.overlayScroll
	if start > len(lines) {
		start = len(lines)
	}
	end := start + height
	if end > len(lines) {
		end = len(lines)
	}
	var b strings.Builder
	b.WriteString(st.Bold.Render(title))
	b.WriteString("\n\n")
	b.WriteString(strings.Join(lines[start:end], "\n"))
	b.WriteString("\n\n")
	b.WriteString(st.Dim.Render("j/k scroll · esc/q close"))
	return b.String()
}

func helpText() string {
	return strings.TrimSpace(`
h j k l, arrows   Move the cursor
H  L              Move the card left/right
1 2 3 0           Set priority / clear
s                 Start or stop session on the selected Active card
e, i, Enter       Edit the card in $EDITOR
a                 Capture an idea (title, then pick a type)
t                 Change the card's type from the list
d  p  x  c        Done, park, drop, continue (Review)
w                 Weekly review view
D                 Completed view
f                 Open board.md in $EDITOR
?                 Toggle this help
q                 Close a view, else quit
Esc               Close a view or cancel a prompt
`)
}
