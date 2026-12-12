package tui

import (
	"kb/internal/rules"
	"kb/internal/store"
)

// visibleCols returns the columns to render, left to right. Review is
// shown only when the overrun feature is on or the column holds cards.
func (m *Model) visibleCols() []string {
	cols := []string{store.ColInbox, store.ColNext, store.ColActive}
	if m.reviewVisible() {
		cols = append(cols, store.ColReview)
	}
	cols = append(cols, store.ColSomeday)
	return cols
}

func (m *Model) reviewVisible() bool {
	if m.cfg.Features.OverrunReview {
		return true
	}
	col := m.board.Column(store.ColReview)
	return col != nil && len(col.Cards) > 0
}

// sortedCards returns the cards of a column sorted for display: priority
// ascending, unprioritized last, ties keep file order.
func (m *Model) sortedCards(colName string) []*store.Card {
	col := m.board.Column(colName)
	if col == nil {
		return nil
	}
	prios := make([]int, len(col.Cards))
	for i, c := range col.Cards {
		prios[i] = c.P
	}
	idx := rules.SortIndices(prios)
	out := make([]*store.Card, len(idx))
	for i, j := range idx {
		out[i] = col.Cards[j]
	}
	return out
}

func (m *Model) selectedCard() *store.Card {
	if m.selID == "" {
		return nil
	}
	c, _ := m.board.FindCard(m.selID)
	return c
}

func (m *Model) activeCount() int {
	col := m.board.Column(store.ColActive)
	if col == nil {
		return 0
	}
	return len(col.Cards)
}

// selectCard points the cursor at a specific card, updating the column
// cursor to match.
func (m *Model) selectCard(c *store.Card, colName string) {
	m.selID = c.ID
	m.selCol = colName
	for i, name := range m.visibleCols() {
		if name == colName {
			m.cursorCol = i
			return
		}
	}
}

// selectAfterRemoval implements the "Selection" rule after done/drop:
// select the next card in the same column, else the previous one, else
// the nearest non-empty column.
func (m *Model) selectAfterRemoval(colName string, removedIndex int) {
	sorted := m.sortedCards(colName)
	if len(sorted) > 0 {
		idx := removedIndex
		if idx >= len(sorted) {
			idx = len(sorted) - 1
		}
		if idx < 0 {
			idx = 0
		}
		m.selectCard(sorted[idx], colName)
		return
	}
	// Nearest non-empty column, starting from this column's position.
	cols := m.visibleCols()
	pos := 0
	for i, n := range cols {
		if n == colName {
			pos = i
			break
		}
	}
	for d := 1; d < len(cols); d++ {
		if pos-d >= 0 {
			name := cols[pos-d]
			if s := m.sortedCards(name); len(s) > 0 {
				m.selectCard(s[0], name)
				return
			}
		}
		if pos+d < len(cols) {
			name := cols[pos+d]
			if s := m.sortedCards(name); len(s) > 0 {
				m.selectCard(s[0], name)
				return
			}
		}
	}
	m.selID = ""
	m.selCol = colName
}

func (m *Model) writeBoard() {
	store.WriteBoard(m.dataDir, m.board)
}
