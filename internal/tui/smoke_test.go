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
