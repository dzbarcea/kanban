package tui

import (
	"fmt"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"kb/internal/rules"
	"kb/internal/session"
	"kb/internal/store"
	"kb/internal/tmuxint"
)

func (m *Model) cardColumn(c *store.Card) string {
	_, col := m.board.FindCard(c.ID)
	if col == nil {
		return ""
	}
	return col.Name
}

// moveCursorCol moves the cursor across columns, skipping empty ones.
func (m *Model) moveCursorCol(delta int) {
	cols := m.visibleCols()
	if len(cols) == 0 {
		return
	}
	i := m.cursorCol
	for step := 0; step < len(cols); step++ {
		i += delta
		if i < 0 || i >= len(cols) {
			return
		}
		if len(m.sortedCards(cols[i])) > 0 {
			m.cursorCol = i
			sorted := m.sortedCards(cols[i])
			m.selCol = cols[i]
			m.selID = sorted[0].ID
			return
		}
	}
}

// moveCursorRow moves the cursor within the current column.
func (m *Model) moveCursorRow(delta int) {
	sorted := m.sortedCards(m.selCol)
	if len(sorted) == 0 {
		return
	}
	idx := 0
	for i, c := range sorted {
		if c.ID == m.selID {
			idx = i
			break
		}
	}
	idx += delta
	if idx < 0 {
		idx = 0
	}
	if idx >= len(sorted) {
		idx = len(sorted) - 1
	}
	m.selID = sorted[idx].ID
}

func (m *Model) setPriority(p int) {
	c := m.selectedCard()
	if c == nil {
		return
	}
	c.P = p
	c.MarkDirty()
	m.writeBoard()
}

// silentStopIfRunning stops the running session on c, without the
// next-up prompt, as required when moving/parking/finishing/dropping the
// running card.
func (m *Model) silentStopIfRunning(c *store.Card) {
	if m.running == nil || m.running.ID != c.ID {
		return
	}
	res, err := session.Stop(m.dataDir, m.stateDir, m.running, time.Now())
	if err == nil {
		c.SpentMin += res.Minutes
		c.MarkDirty()
	}
	m.running = nil
	tmuxint.RefreshClient()
}

func (m *Model) moveRight() {
	c := m.selectedCard()
	if c == nil {
		return
	}
	cur := m.cardColumn(c)
	res := rules.MoveRight(cur, m.reviewVisible())
	if !res.OK {
		if res.Message != "" {
			m.setMessage(msgWarn, res.Message)
		}
		return
	}
	m.tryMoveTo(c, cur, res.Dest)
}

func (m *Model) moveLeft() {
	c := m.selectedCard()
	if c == nil {
		return
	}
	cur := m.cardColumn(c)
	res := rules.MoveLeft(cur, m.reviewVisible())
	if !res.OK {
		if res.Message != "" {
			m.setMessage(msgWarn, res.Message)
		}
		return
	}
	m.tryMoveTo(c, cur, res.Dest)
}

// tryMoveTo applies gates, then performs the move.
func (m *Model) tryMoveTo(c *store.Card, from, dest string) {
	if dest == store.ColNext && rules.NeedsAppetitePrompt(m.cfg.Features.Appetite, c.HasAppetite) {
		m.beginAppetitePrompt(c, dest)
		return
	}
	if dest == store.ColActive {
		ok, msg := rules.CanEnterActive(m.cfg.Features.Appetite, c.HasAppetite, m.cfg.Features.ActiveCap, m.activeCount())
		if !ok {
			m.setMessage(msgWarn, msg)
			return
		}
	}
	m.performMove(c, from, dest)
}

func (m *Model) performMove(c *store.Card, from, dest string) {
	m.silentStopIfRunning(c)
	idx := m.indexInColumn(from, c.ID)
	m.board.MoveCard(c.ID, dest)
	m.writeBoard()
	m.selectCard(c, dest)
	_ = idx
}

func (m *Model) indexInColumn(colName, id string) int {
	sorted := m.sortedCards(colName)
	for i, c := range sorted {
		if c.ID == id {
			return i
		}
	}
	return 0
}

func (m *Model) parkCard() {
	c := m.selectedCard()
	if c == nil {
		return
	}
	from := m.cardColumn(c)
	m.silentStopIfRunning(c)
	idx := m.indexInColumn(from, c.ID)
	m.board.MoveCard(c.ID, store.ColSomeday)
	m.writeBoard()
	m.selectAfterRemoval(from, idx)
	// selectAfterRemoval picked a card in `from`; but the moved card now
	// lives in Someday, so point the cursor at it explicitly instead.
	m.selectCard(c, store.ColSomeday)
}

func (m *Model) markDone() {
	c := m.selectedCard()
	if c == nil {
		return
	}
	from := m.cardColumn(c)
	if !rules.CanMarkDone(from) {
		m.setMessage(msgWarn, "Not allowed from Inbox.")
		return
	}
	m.silentStopIfRunning(c)
	idx := m.indexInColumn(from, c.ID)
	m.board.RemoveCard(c.ID)
	store.AppendDone(m.dataDir, c, store.Today())
	m.writeBoard()
	m.selectAfterRemoval(from, idx)
}

func (m *Model) dropCard() {
	c := m.selectedCard()
	if c == nil {
		return
	}
	from := m.cardColumn(c)
	if !rules.CanDrop(from) {
		m.setMessage(msgWarn, "Park it or finish it.")
		return
	}
	m.silentStopIfRunning(c)
	idx := m.indexInColumn(from, c.ID)
	m.board.RemoveCard(c.ID)
	store.AppendDropped(m.dataDir, c, store.Today())
	m.writeBoard()
	m.selectAfterRemoval(from, idx)
}

func (m *Model) toggleSession() tea.Cmd {
	c := m.selectedCard()
	if c == nil {
		return nil
	}
	now := time.Now()
	if m.running != nil {
		if m.running.ID != c.ID {
			other, _ := m.board.FindCard(m.running.ID)
			title := "another card"
			if other != nil {
				title = other.Title
			}
			m.setMessage(msgWarn, fmt.Sprintf("A session is running on %s. Stop it first.", title))
			return nil
		}
		return m.stopSessionWithFollowups(c, now)
	}
	if m.cardColumn(c) != store.ColActive {
		m.setMessage(msgWarn, "Sessions run on cards in Active. Send this one there first.")
		return nil
	}
	if err := session.Start(m.dataDir, m.stateDir, c.ID, now); err != nil {
		m.setMessage(msgWarn, "Could not start session: "+err.Error())
		return nil
	}
	s, _ := session.Load(m.stateDir)
	m.running = s
	tmuxint.RefreshClient()
	if m.cfg.Features.NextUp && len(c.Next) > 0 {
		m.setMessage(msgInfo, "Picking up: "+pickingUpText(c.Next))
	}
	return nil
}

func pickingUpText(items []string) string {
	n := len(items)
	shown := items
	extra := 0
	if n > 3 {
		shown = items[:3]
		extra = n - 3
	}
	s := ""
	for i, it := range shown {
		if i > 0 {
			s += " · "
		}
		s += it
	}
	if extra > 0 {
		s += fmt.Sprintf(" (+%d)", extra)
	}
	return s
}

// stopSessionWithFollowups stops the running session, then (per the
// Sessions section) the next-up editor if that feature is on, then the
// overrun check if that feature is on.
func (m *Model) stopSessionWithFollowups(c *store.Card, now time.Time) tea.Cmd {
	res, err := session.Stop(m.dataDir, m.stateDir, m.running, now)
	if err != nil {
		m.setMessage(msgWarn, "Could not stop session: "+err.Error())
		return nil
	}
	c.SpentMin += res.Minutes
	c.MarkDirty()
	m.running = nil
	m.writeBoard()
	tmuxint.RefreshClient()

	if m.cfg.Features.NextUp {
		// The returned command launches the editor; dropping it means the
		// prompt never appears.
		return m.beginNextUpEdit(c)
	}
	m.afterNextUp(c)
	return nil
}

// afterNextUp runs the overrun check once the next-up editor (if any)
// has closed.
func (m *Model) afterNextUp(c *store.Card) {
	if m.cfg.Features.OverrunReview && m.cardColumn(c) == store.ColActive {
		if rules.IsOverrun(m.cfg.Features.Appetite, c.HasAppetite, c.SpentMin, c.AppetiteMin) {
			m.board.MoveCard(c.ID, store.ColReview)
			m.writeBoard()
			m.selectCard(c, store.ColReview)
			m.setMessage(msgInfo, fmt.Sprintf("Used %s of %s. Moved to Review for a decision.",
				rules.FormatHoursOneDecimal(c.SpentMin), rules.FormatHoursOneDecimal(c.AppetiteMin)))
		}
	}
}

func (m *Model) continueCard(hours float64) {
	c := m.selectedCard()
	if c == nil || m.cardColumn(c) != store.ColReview {
		return
	}
	if m.cfg.Features.ActiveCap > 0 && m.activeCount() >= m.cfg.Features.ActiveCap {
		m.setMessage(msgWarn, "Active is full. Park or finish something first.")
		return
	}
	oldAppetiteMin := c.AppetiteMin
	oldHasOriginal := c.HasOriginal
	if !oldHasOriginal {
		c.OriginalMin = oldAppetiteMin
		c.HasOriginal = true
	}
	deltaMin := rules.HoursFloatToMinutes(hours)
	newAppetiteMin := c.SpentMin + deltaMin
	c.AppetiteMin = newAppetiteMin
	c.HasAppetite = true
	c.MarkDirty()
	store.LogExtend(m.dataDir, c.ID, deltaMin,
		rules.FormatDurationCompact(oldAppetiteMin), rules.FormatDurationCompact(newAppetiteMin), time.Now())
	m.board.MoveCard(c.ID, store.ColActive)
	m.writeBoard()
	m.selectCard(c, store.ColActive)
}

func (m *Model) captureIdea(text string) {
	if text == "" {
		return
	}
	c := &store.Card{
		ID:    store.NewID(),
		Title: text,
		Type:  "idea",
		Added: store.Today(),
	}
	m.board.AddCard(store.ColInbox, c)
	m.writeBoard()
	m.selectCard(c, store.ColInbox)
}

func (m *Model) beginAppetitePrompt(c *store.Card, dest string) {
	m.prompt = promptAppetiteHours
	m.promptInput = "2"
	m.pendingMoveCard = c
	m.pendingMoveDest = dest
}
