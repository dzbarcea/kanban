package tui

import (
	"os"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"kb/internal/config"
	"kb/internal/store"
)

func newTestModel(t *testing.T) *Model {
	t.Helper()
	dir := t.TempDir()
	cfg := config.Config{Profile: "test", DataDir: dir}
	cfg.Features.Appetite = true
	cfg.Features.ActiveCap = 2
	os.Setenv("KB_STATE_DIR", t.TempDir())
	t.Cleanup(func() { os.Unsetenv("KB_STATE_DIR") })

	board := `## Inbox
## Next
## Active
- [ ] write the thing id:aaaaa added:2026-12-01 type:fix spent:1h appetite:2h
## Review
## Someday
`
	if err := os.WriteFile(dir+"/board.md", []byte(board), 0o644); err != nil {
		t.Fatal(err)
	}
	return New(cfg)
}

func TestStartStopSessionFlow(t *testing.T) {
	m := newTestModel(t)
	m.selectCard(m.board.AllCards()[0], store.ColActive)

	m.toggleSession()
	if m.running == nil {
		t.Fatal("expected a running session")
	}

	// Simulate time passing.
	m.running.Start = m.running.Start.Add(-30 * time.Minute)

	m.toggleSession()
	if m.running != nil {
		t.Fatal("expected session to be stopped")
	}
	c := m.selectedCard()
	if c.SpentMin != 90 {
		t.Fatalf("spent = %d, want 90 (60 initial + 30 session)", c.SpentMin)
	}
}

func TestMoveGatesRefuseWithoutAppetite(t *testing.T) {
	m := newTestModel(t)
	// Add an Inbox card with no appetite and try to send straight to Active via two R presses.
	c := &store.Card{ID: "bbbbb", Title: "no appetite yet", Added: "2026-12-01"}
	m.board.AddCard(store.ColInbox, c)
	m.selectCard(c, store.ColInbox)

	m.moveRight() // Inbox -> Next: should prompt for appetite
	if m.prompt != promptAppetiteHours {
		t.Fatalf("expected appetite prompt, got prompt=%v col=%s", m.prompt, m.cardColumn(c))
	}
}

func TestPromptAcceptsSpaces(t *testing.T) {
	m := newTestModel(t)
	m.prompt = promptCapture
	for _, k := range []tea.KeyMsg{
		{Type: tea.KeyRunes, Runes: []rune("buy")},
		{Type: tea.KeySpace, Runes: []rune(" ")},
		{Type: tea.KeyRunes, Runes: []rune("milk")},
	} {
		m.handlePromptKey(k)
	}
	if m.promptInput != "buy milk" {
		t.Fatalf("promptInput = %q, want %q", m.promptInput, "buy milk")
	}
}

func TestParkKeepsCursorInColumn(t *testing.T) {
	m := newTestModel(t)
	b := &store.Card{ID: "bbbbb", Title: "second", Added: "2026-12-01", HasAppetite: true, AppetiteMin: 60}
	n := &store.Card{ID: "nnnnn", Title: "in next", Added: "2026-12-01", HasAppetite: true, AppetiteMin: 60}
	m.board.AddCard(store.ColActive, b)
	m.board.AddCard(store.ColNext, n)
	a, _ := m.board.FindCard("aaaaa")

	// Parking one of two Active cards stays in Active.
	m.selectCard(a, store.ColActive)
	m.parkCard()
	if m.cardColumn(a) != store.ColSomeday {
		t.Fatalf("card not parked: in %s", m.cardColumn(a))
	}
	if m.selCol != store.ColActive || m.selID != "bbbbb" {
		t.Fatalf("want cursor on bbbbb in Active, got %s in %s", m.selID, m.selCol)
	}

	// Parking the last Active card moves left to Next, not to Someday.
	m.parkCard()
	if m.selCol != store.ColNext || m.selID != "nnnnn" {
		t.Fatalf("want cursor on nnnnn in Next, got %s in %s", m.selID, m.selCol)
	}

	// Parking from Someday does nothing.
	m.selectCard(a, store.ColSomeday)
	m.parkCard()
	if m.cardColumn(a) != store.ColSomeday || m.selID != "aaaaa" {
		t.Fatalf("park from Someday should be a no-op")
	}
}

func TestParkLastReviewCardGoesLeft(t *testing.T) {
	m := newTestModel(t) // overrun_review off: Review shows only when non-empty
	r := &store.Card{ID: "rrrrr", Title: "review me", Added: "2026-12-01"}
	s := &store.Card{ID: "sssss", Title: "parked", Added: "2026-12-01"}
	m.board.AddCard(store.ColReview, r)
	m.board.AddCard(store.ColSomeday, s)
	m.selectCard(r, store.ColReview)
	m.parkCard()
	if m.selCol != store.ColActive || m.selID != "aaaaa" {
		t.Fatalf("want cursor on aaaaa in Active, got %s in %s", m.selID, m.selCol)
	}
}

func key(s string) tea.KeyMsg {
	switch s {
	case "enter":
		return tea.KeyMsg{Type: tea.KeyEnter}
	case "esc":
		return tea.KeyMsg{Type: tea.KeyEsc}
	case "right":
		return tea.KeyMsg{Type: tea.KeyRight}
	}
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)}
}

func TestCaptureThenPickType(t *testing.T) {
	m := newTestModel(t)
	m.handleKey(key("a"))
	m.handleKey(key("buy milk"))
	m.handleKey(key("enter"))
	if m.prompt != promptType || m.typePick.value() != "idea" {
		t.Fatalf("want type picker on default idea, got prompt %v %q", m.prompt, m.typePick.value())
	}
	m.handleKey(key("right")) // idea -> feature
	m.handleKey(key("enter"))
	c := m.selectedCard()
	if c == nil || c.Title != "buy milk" || c.Type != "feature" || m.cardColumn(c) != store.ColInbox {
		t.Fatalf("captured card wrong: %+v", c)
	}
}

func TestCaptureTypeEscGoesBackToTitle(t *testing.T) {
	m := newTestModel(t)
	m.handleKey(key("a"))
	m.handleKey(key("keep me"))
	m.handleKey(key("enter"))
	m.handleKey(key("esc"))
	if m.prompt != promptCapture || m.promptInput != "keep me" {
		t.Fatalf("esc should return to title prompt, got %v %q", m.prompt, m.promptInput)
	}
}

func TestRetypeWithNumberKey(t *testing.T) {
	m := newTestModel(t)
	c := m.board.AllCards()[0]
	m.selectCard(c, store.ColActive)
	m.handleKey(key("t"))
	m.handleKey(key("3")) // fix
	if m.prompt != promptNone || c.Type != "fix" {
		t.Fatalf("want type fix and prompt closed, got %q %v", c.Type, m.prompt)
	}
	// The number key in the picker must not set priority.
	if c.P != 0 {
		t.Fatalf("priority changed to %d", c.P)
	}
}

func TestCapturePopup(t *testing.T) {
	m := newTestModel(t)
	cm := NewCapture(m.cfg)
	for _, k := range []string{"tidy", " ", "desk", "enter", "4"} {
		if k == " " {
			cm.Update(tea.KeyMsg{Type: tea.KeySpace, Runes: []rune(" ")})
			continue
		}
		cm.Update(key(k))
	}
	if cm.err != nil {
		t.Fatal(cm.err)
	}
	b, _ := store.ReadBoard(m.dataDir)
	var found *store.Card
	for _, c := range b.AllCards() {
		if c.Title == "tidy desk" {
			found = c
		}
	}
	if found == nil || found.Type != "chore" {
		t.Fatalf("popup capture wrong: %+v", found)
	}
}

func TestPriorityKeys(t *testing.T) {
	m := newTestModel(t)
	c := m.board.AllCards()[0]
	m.selectCard(c, store.ColActive)
	m.handleKey(key("2"))
	if c.P != 2 {
		t.Fatalf("p = %d, want 2", c.P)
	}
	m.handleKey(key("0"))
	if c.P != 0 {
		t.Fatalf("p = %d, want 0 after clearing", c.P)
	}
}
