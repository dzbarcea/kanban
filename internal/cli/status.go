package cli

import (
	"fmt"
	"time"

	"kb/internal/config"
	"kb/internal/session"
	"kb/internal/store"
	"kb/internal/tmuxint"
)

// cmdStatus prints one tmux-formatted line and exits. It must be fast
// and must never fail loudly: on any error it prints nothing (and still
// exits 0).
func cmdStatus(cfg config.Config, args []string) int {
	defer func() { recover() }()

	now := time.Now()
	s, err := session.Load(cfg.StateDir())
	if err != nil || s == nil {
		fmt.Print(tmuxint.FormatStatus(tmuxint.StatusInput{HasSession: false}))
		return 0
	}

	dataDir := cfg.EffectiveDataDir()
	board, err := store.ReadBoard(dataDir)
	if err != nil {
		return 0
	}
	card, _ := board.FindCard(s.ID)
	if card == nil {
		fmt.Print(tmuxint.FormatStatus(tmuxint.StatusInput{HasSession: false}))
		return 0
	}

	elapsed := session.ElapsedMinutes(s, now)
	spentNow := card.SpentMin + elapsed

	in := tmuxint.StatusInput{
		HasSession:   true,
		Title:        card.Title,
		ElapsedMin:   elapsed,
		AppetiteOn:   cfg.Features.Appetite,
		HasAppetite:  card.HasAppetite,
		SpentPlusNow: spentNow,
		AppetiteMin:  card.AppetiteMin,
		WarnAt:       cfg.Alerts.WarnAt,
		OverAt:       cfg.Alerts.OverAt,
	}
	fmt.Print(tmuxint.FormatStatus(in))

	maybeFireAlert(cfg, s, card, spentNow, now)
	return 0
}

func maybeFireAlert(cfg config.Config, s *session.State, card *store.Card, spentNow int, now time.Time) {
	if !cfg.Features.Appetite || !card.HasAppetite || card.AppetiteMin <= 0 {
		return
	}
	ratio := float64(spentNow) / float64(card.AppetiteMin)
	kind := tmuxint.DetermineAlert(ratio, cfg.Alerts.WarnAt, cfg.Alerts.OverAt, s.AlertedWarn, s.AlertedOver)
	if kind == tmuxint.AlertNone {
		return
	}
	switch kind {
	case tmuxint.AlertWarn:
		s.AlertedWarn = true
	case tmuxint.AlertOver:
		s.AlertedOver = true
	}
	_ = session.Save(cfg.StateDir(), s)
	tmuxint.Fire(kind, card.Title, spentNow, card.AppetiteMin, cfg.Alerts.Bell, cfg.Alerts.NotifyCommand)
}
