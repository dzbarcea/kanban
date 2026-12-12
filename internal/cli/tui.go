package cli

import (
	"fmt"
	"os"

	"kb/internal/config"
	"kb/internal/tui"
)

func runTUI(cfg config.Config) int {
	if gitDir := findGitWorkTree(cfg.EffectiveDataDir()); gitDir != "" {
		fmt.Fprintf(os.Stderr, "kb: warning: data directory is inside a git work tree (%s)\n", gitDir)
	}
	if err := tui.Run(cfg); err != nil {
		fmt.Fprintln(os.Stderr, "kb:", err)
		return 1
	}
	return 0
}
