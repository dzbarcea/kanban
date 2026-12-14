package tui

import (
	"os"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"kb/internal/config"
	"kb/internal/session"
	"kb/internal/store"
)

func TestQuickSessionStartThenStop(t *testing.T) {
	dir := t.TempDir()
	cfg := config.Config{Profile: "test", DataDir: dir}
	cfg.Features.Appetite = true
	cfg.Features.NextUp = true
	cfg.Features.OverrunReview = true
	t.Setenv("KB_STATE_DIR", t.TempDir())
	board := `## Inbox
## Next
## Active
- [ ] low one id:bbbbb added:2026-12-01 type:fix spent:0 appetite:2h
- [ ] write the thing id:aaaaa added:2026-12-01 type:fix p:1 spent:1h appetite:2h
## Review
## Someday
`
	if err := os.WriteFile(dir+"/board.md", []byte(board), 0o644); err != nil {
		t.Fatal(err)
	}

	m, err := NewQuick(cfg, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if m.stage != quickPick || len(m.cards) != 2 || m.cards[0].ID != "aaaaa" {
		t.Fatalf("want picker with p1 card first, got stage %d cards %v", m.stage, m.cards)
	}
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("start should quit the popup")
	}
	s, _ := session.Load(cfg.StateDir())
	if s == nil || s.ID != "aaaaa" {
		t.Fatalf("session not started on aaaaa: %+v", s)
	}

	// Pretend it ran 70 minutes: crosses the 2h appetite.
	s.Start = s.Start.Add(-70 * time.Minute)
	session.Save(cfg.StateDir(), s)

	m, err = NewQuick(cfg, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if m.stage != quickReview || m.sessionMin != 70 || m.spentMin != 130 || !m.movedReview {
		t.Fatalf("bad review: stage %d session %d spent %d moved %v", m.stage, m.sessionMin, m.spentMin, m.movedReview)
	}
	if s, _ := session.Load(cfg.StateDir()); s != nil {
		t.Fatal("session should be cleared")
	}
	b, _ := store.ReadBoard(dir)
	c, col := b.FindCard("aaaaa")
	if c.SpentMin != 130 || col.Name != store.ColReview {
		t.Fatalf("card not updated: spent %d in %s", c.SpentMin, col.Name)
	}
	if v := m.View(); !strings.Contains(v, "1:10") || !strings.Contains(v, "left off") {
		t.Fatalf("review view missing fields:\n%s", v)
	}

	if err := m.saveNext([]string{"wire up the parser"}); err != nil {
		t.Fatal(err)
	}
	b, _ = store.ReadBoard(dir)
	c, _ = b.FindCard("aaaaa")
	if len(c.Next) != 1 || c.Next[0] != "wire up the parser" {
		t.Fatalf("next-up not saved: %v", c.Next)
	}
}

func TestQuickSessionNoLimitTracksTimeWithoutOverrun(t *testing.T) {
	dir := t.TempDir()
	cfg := config.Config{Profile: "test", DataDir: dir}
	cfg.Features.Appetite = true
	cfg.Features.OverrunReview = true
	t.Setenv("KB_STATE_DIR", t.TempDir())
	board := `## Inbox
## Next
## Active
- [ ] open ended id:ccccc added:2026-12-01 type:learning spent:5h appetite:0
## Review
## Someday
`
	if err := os.WriteFile(dir+"/board.md", []byte(board), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := session.Save(cfg.StateDir(), &session.State{ID: "ccccc", Start: time.Now().Add(-90 * time.Minute)}); err != nil {
		t.Fatal(err)
	}

	m, err := NewQuick(cfg, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if m.stage != quickReview || m.spentMin != 390 || m.movedReview {
		t.Fatalf("bad review: stage %d spent %d moved %v", m.stage, m.spentMin, m.movedReview)
	}
	b, _ := store.ReadBoard(dir)
	c, col := b.FindCard("ccccc")
	if c.SpentMin != 390 || col.Name != store.ColActive {
		t.Fatalf("want 390m spent and still Active, got %d in %s", c.SpentMin, col.Name)
	}
	if v := m.View(); !strings.Contains(v, "6.5h") || strings.Contains(v, "over") {
		t.Fatalf("review view should show plain total:\n%s", v)
	}
}
