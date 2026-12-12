package cli

import (
	"fmt"
	"os"
	"time"

	"kb/internal/config"
	"kb/internal/views"
)

func cmdCompleted(cfg config.Config, args []string) int {
	text, err := views.Completed(cfg.EffectiveDataDir(), cfg)
	if err != nil {
		fmt.Fprintln(os.Stderr, "kb:", err)
		return 1
	}
	fmt.Print(text)
	return 0
}

func cmdReview(cfg config.Config, args []string) int {
	if !cfg.Features.WeeklyReview {
		fmt.Println("The weekly review page is switched off.")
		return 0
	}
	text, err := views.Weekly(cfg.EffectiveDataDir(), cfg, time.Now())
	if err != nil {
		fmt.Fprintln(os.Stderr, "kb:", err)
		return 1
	}
	fmt.Print(text)
	return 0
}
