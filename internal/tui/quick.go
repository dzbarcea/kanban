package tui

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"kb/internal/config"
	"kb/internal/editor"
	"kb/internal/rules"
	"kb/internal/session"
	"kb/internal/store"
	"kb/internal/tmuxint"
)

// The quick-session popup behind `kb session` (tmux Alt+s). With no
// session running it is a picker over the Active column; with one
// running it stops it straight away and shows a short review, from
// which the card's next-up ("left off") list can be edited.

type quickStage int

const (
	quickPick quickStage = iota
	quickReview
	quickNotice
)

type quickEditDoneMsg struct{ err error }

// QuickModel is the Bubble Tea model for the quick-session popup.
type QuickModel struct {
	cfg      config.Config
	dataDir  string
	stateDir string
	st       Styles

	stage quickStage

	// picker
	cards  []*store.Card
	cursor int

	// review
	cardID       string
	title        string
	found        bool
	start, end   time.Time
	sessionMin   int
	todayMin     int
	spentMin     int
	appetiteMin  int
	hasAppetite  bool
	next         []string
	movedReview  bool
	stale        bool
	editPath     string
	editInitial  string
	reviewStatus string
	statusKind   msgKind

	notice string

	width, height int
}

// RunQuickSession runs the popup to completion.
func RunQuickSession(cfg config.Config) error {
	m, err := NewQuick(cfg, time.Now())
	if err != nil {
		return err
	}
	_, err = tea.NewProgram(m, tea.WithAltScreen()).Run()
	return err
}

// NewQuick decides which mode to open in. When a session is running it
// is stopped here, before anything is drawn, so closing the popup early
// never leaves the session half-stopped.
func NewQuick(cfg config.Config, now time.Time) (*QuickModel, error) {
	m := &QuickModel{
		cfg:      cfg,
		dataDir:  cfg.EffectiveDataDir(),
		stateDir: cfg.StateDir(),
		st:       NewStyles(Mocha),
	}
	running, err := session.Load(m.stateDir)
	if err != nil {
		return nil, fmt.Errorf("reading session: %w", err)
	}
	if running != nil {
		return m, m.stop(running, now)
	}

	board, err := store.ReadBoard(m.dataDir)
	if err != nil {
		return nil, err
	}
	m.cards = sortedColumn(board, store.ColActive)
	if len(m.cards) == 0 {
		m.stage = quickNotice
		m.notice = "Nothing in Active. Move a card there from the board first."
		return m, nil
	}
	m.stage = quickPick
	return m, nil
}

func sortedColumn(b *store.Board, name string) []*store.Card {
	col := b.Column(name)
	if col == nil {
		return nil
	}
	prios := make([]int, len(col.Cards))
	for i, c := range col.Cards {
		prios[i] = c.P
	}
	out := make([]*store.Card, 0, len(col.Cards))
	for _, j := range rules.SortIndices(prios) {
		out = append(out, col.Cards[j])
	}
	return out
}

// stop ends the running session, adds the time to the card and runs the
// overrun check, mirroring the board's stop flow.
func (m *QuickModel) stop(s *session.State, now time.Time) error {
	lock, err := store.LockDataDir(m.dataDir)
	if err != nil {
		return err
	}
	defer lock.Unlock()

	board, err := store.ReadBoard(m.dataDir)
	if err != nil {
		return err
	}
	res, err := session.Stop(m.dataDir, m.stateDir, s, now)
	if err != nil {
		return fmt.Errorf("stopping session: %w", err)
	}
	defer tmuxint.RefreshClient()

	m.stage = quickReview
	m.cardID = s.ID
	m.start = s.Start
	m.end = now
	m.sessionMin = res.Minutes
	m.stale = m.cfg.Sessions.StaleHours > 0 && session.IsStale(s, now, m.cfg.Sessions.StaleHours)
	m.todayMin = minutesToday(m.dataDir, s.ID, now)

	c, col := board.FindCard(s.ID)
	if c == nil {
		m.title = "#" + s.ID + " (no longer on the board)"
		return nil
	}
	m.found = true
	c.SpentMin += res.Minutes
	c.MarkDirty()
	if m.cfg.Features.OverrunReview && col.Name == store.ColActive &&
		rules.IsOverrun(m.cfg.Features.Appetite, c.HasAppetite, c.SpentMin, c.AppetiteMin) {
		board.MoveCard(c.ID, store.ColReview)
		m.movedReview = true
	}
	if err := store.WriteBoard(m.dataDir, board); err != nil {
		return err
	}
	m.title = c.Title
	m.spentMin = c.SpentMin
	m.appetiteMin = c.AppetiteMin
	m.hasAppetite = c.HasLimit()
	m.next = append([]string{}, c.Next...)
	return nil
}

// minutesToday sums today's stopped sessions on id from sessions.log
// (including the one just stopped).
func minutesToday(dataDir, id string, now time.Time) int {
	entries, err := store.ReadSessionsLog(dataDir)
	if err != nil {
		return 0
	}
	y, mo, d := now.Date()
	total := 0
	for _, e := range entries {
		if e.Action != "stop" || e.ID != id {
			continue
		}
		ey, emo, ed := e.Time.Date()
		if ey == y && emo == mo && ed == d {
			total += e.Minutes
		}
	}
	return total
}

func (m *QuickModel) Init() tea.Cmd { return nil }

func (m *QuickModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		return m, nil
	case quickEditDoneMsg:
		m.finishEdit(msg.err)
		return m, nil
	case tea.KeyMsg:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
		switch m.stage {
		case quickPick:
			return m.pickKey(msg)
		case quickReview:
			return m.reviewKey(msg)
		default:
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m *QuickModel) pickKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "esc":
		return m, tea.Quit
	case "j", "down":
		if m.cursor < len(m.cards)-1 {
			m.cursor++
		}
	case "k", "up":
		if m.cursor > 0 {
			m.cursor--
		}
	case "enter", "s":
		if err := m.startSelected(time.Now()); err != nil {
			m.stage = quickNotice
			m.notice = "Could not start session: " + err.Error()
			return m, nil
		}
		return m, tea.Quit
	}
	return m, nil
}

func (m *QuickModel) startSelected(now time.Time) error {
	c := m.cards[m.cursor]
	// Re-check under the lock: the board or session may have changed
	// while the picker was open.
	lock, err := store.LockDataDir(m.dataDir)
	if err != nil {
		return err
	}
	defer lock.Unlock()
	if s, _ := session.Load(m.stateDir); s != nil {
		return fmt.Errorf("a session is already running")
	}
	board, err := store.ReadBoard(m.dataDir)
	if err != nil {
		return err
	}
	if _, col := board.FindCard(c.ID); col == nil || col.Name != store.ColActive {
		return fmt.Errorf("%q is no longer in Active", c.Title)
	}
	if err := session.Start(m.dataDir, m.stateDir, c.ID, now); err != nil {
		return err
	}
	tmuxint.RefreshClient()
	if m.cfg.Features.NextUp && len(c.Next) > 0 {
		msg := "kb: picking up: " + pickingUpText(c.Next)
		for _, cl := range tmuxint.ListClients() {
			tmuxint.Toast(cl, msg)
		}
	}
	return nil
}

func (m *QuickModel) reviewKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "esc":
		return m, tea.Quit
	case "e", "enter":
		if m.found && m.cfg.Features.NextUp {
			return m, m.beginEdit()
		}
		if msg.String() == "enter" {
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m *QuickModel) beginEdit() tea.Cmd {
	path := editor.TempPath(m.cardID)
	content := editor.FormatNextUpFile(m.next)
	if err := editor.WriteTemp(path, content); err != nil {
		m.reviewStatus, m.statusKind = "Could not open editor: "+err.Error(), msgWarn
		return nil
	}
	m.editPath, m.editInitial = path, content
	cmd := editor.BuildCmd(editor.ResolveEditor(m.cfg.Editor), path, true)
	return tea.ExecProcess(cmd, func(err error) tea.Msg { return quickEditDoneMsg{err: err} })
}

func (m *QuickModel) finishEdit(execErr error) {
	content, readErr := editor.ReadTemp(m.editPath)
	editor.RemoveTemp(m.editPath)
	if execErr != nil || readErr != nil || content == m.editInitial {
		m.reviewStatus, m.statusKind = "Unchanged.", msgDim
		return
	}
	items := editor.ParseNextUpFile(content)
	if err := m.saveNext(items); err != nil {
		m.reviewStatus, m.statusKind = "Could not save: "+err.Error(), msgWarn
		return
	}
	m.next = items
	m.reviewStatus, m.statusKind = "Saved.", msgOK
}

func (m *QuickModel) saveNext(items []string) error {
	lock, err := store.LockDataDir(m.dataDir)
	if err != nil {
		return err
	}
	defer lock.Unlock()
	board, err := store.ReadBoard(m.dataDir)
	if err != nil {
		return err
	}
	c, _ := board.FindCard(m.cardID)
	if c == nil {
		return fmt.Errorf("card is no longer on the board")
	}
	c.Next = items
	c.MarkDirty()
	return store.WriteBoard(m.dataDir, board)
}

func (m *QuickModel) View() string {
	switch m.stage {
	case quickPick:
		return m.viewPick()
	case quickReview:
		return m.viewReview()
	default:
		return m.st.Warning.Render(m.notice) + "\n\n" + m.st.Dim.Render("any key to close")
	}
}

func (m *QuickModel) innerWidth() int {
	w := m.width - 2
	if w < 30 {
		w = 70
	}
	return w
}

func (m *QuickModel) viewPick() string {
	st := m.st
	w := m.innerWidth()
	var b strings.Builder
	b.WriteString(st.Bold.Render("START A SESSION"))
	b.WriteString("\n\n")
	for i, c := range m.cards {
		r := newRowPainter(st, i == m.cursor, false)
		p := priorityLabel(st, r, c.P)
		if p == "" {
			p = r.text("   ")
		}
		meta := rules.FormatHoursOneDecimal(c.SpentMin)
		if m.cfg.Features.Appetite && c.HasLimit() {
			meta = fmt.Sprintf("%s %s/%s", burnBarCells(c.SpentMin, c.AppetiteMin),
				rules.FormatHoursOneDecimal(c.SpentMin), rules.FormatHoursOneDecimal(c.AppetiteMin))
		}
		icon := typeIcon(st, r, m.cfg.CardTypes(), c.Type)
		titleW := w - 4 - lipgloss.Width(meta) - 2 - lipgloss.Width(icon)
		line := r.text(" ") + p + icon + r.text(truncateDisplay(c.Title, titleW))
		line = r.pad(line, w-lipgloss.Width(meta)-1) + r.seg(st.Dim, meta) + r.text(" ")
		if i == m.cursor {
			line = r.pad(line, w)
		}
		b.WriteString(line)
		b.WriteString("\n")
		if i == m.cursor && m.cfg.Features.NextUp && len(c.Next) > 0 {
			b.WriteString(st.Dim.Render("     › " + truncateDisplay(pickingUpText(c.Next), w-8)))
			b.WriteString("\n")
		}
	}
	b.WriteString("\n")
	b.WriteString(st.Dim.Render("j/k move · enter start · esc cancel"))
	return b.String()
}

func (m *QuickModel) viewReview() string {
	st := m.st
	var b strings.Builder
	b.WriteString(st.Bold.Render("SESSION STOPPED"))
	b.WriteString("\n\n")
	b.WriteString(st.Bold.Render(m.title))
	b.WriteString("\n\n")

	row := func(label, value string) {
		b.WriteString(st.Dim.Render(fmt.Sprintf("  %-10s", label)))
		b.WriteString(value)
		b.WriteString("\n")
	}
	row("session", st.OK.Render(rules.FormatHMM(m.sessionMin))+
		st.Dim.Render(fmt.Sprintf("  %s – %s", m.start.Format("15:04"), m.end.Format("15:04"))))
	row("today", rules.FormatHMM(m.todayMin)+st.Dim.Render(" on this card"))
	if m.found {
		if m.cfg.Features.Appetite && m.hasAppetite {
			total := fmt.Sprintf("%s %s of %s", burnBarCells(m.spentMin, m.appetiteMin),
				rules.FormatHoursOneDecimal(m.spentMin), rules.FormatHoursOneDecimal(m.appetiteMin))
			left := m.appetiteMin - m.spentMin
			if left > 0 {
				row("total", total+st.Dim.Render(fmt.Sprintf("  (%s left)", rules.FormatHMM(left))))
			} else {
				row("total", st.Warning.Render(total+fmt.Sprintf("  (%s over)", rules.FormatHMM(-left))))
			}
		} else {
			row("total", rules.FormatHoursOneDecimal(m.spentMin))
		}
	}
	if m.movedReview {
		b.WriteString("\n")
		b.WriteString(st.Info.Render("  Appetite used up. Moved to Review for a decision."))
		b.WriteString("\n")
	}
	if m.stale {
		b.WriteString("\n")
		b.WriteString(st.Warning.Render(fmt.Sprintf("  Ran longer than %g h. Fix spent in the card editor if you forgot to stop.", m.cfg.Sessions.StaleHours)))
		b.WriteString("\n")
	}

	hint := "q/esc close"
	if m.found && m.cfg.Features.NextUp {
		b.WriteString("\n")
		b.WriteString(st.Dim.Render("  left off"))
		b.WriteString("\n")
		if len(m.next) == 0 {
			b.WriteString(st.Dim.Render("    (nothing noted)"))
			b.WriteString("\n")
		}
		for _, it := range m.next {
			b.WriteString("    › " + truncateDisplay(it, m.innerWidth()-8))
			b.WriteString("\n")
		}
		hint = "e/enter edit left off · q/esc close"
	}
	b.WriteString("\n")
	if m.reviewStatus != "" {
		var s string
		switch m.statusKind {
		case msgOK:
			s = st.OK.Render(m.reviewStatus)
		case msgWarn:
			s = st.Warning.Render(m.reviewStatus)
		default:
			s = st.Dim.Render(m.reviewStatus)
		}
		b.WriteString("  " + s + "\n")
	}
	b.WriteString(st.Dim.Render(hint))
	return b.String()
}
