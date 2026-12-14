package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"kb/internal/config"
	"kb/internal/session"
	"kb/internal/store"
)

func timeNow() time.Time { return time.Now() }

func cmdConfig(cfg config.Config, args []string) int {
	if len(args) > 0 && args[0] == "path" {
		fmt.Println(config.ConfigPath())
		return 0
	}
	fmt.Fprintln(os.Stderr, "kb config: unknown subcommand")
	return 2
}

// cmdDoctor validates board.md, reports a running session older than
// sessions.stale_hours, and warns (exit 1, non-blocking) when data_dir
// sits inside a git work tree.
func cmdDoctor(cfg config.Config, args []string) int {
	exitCode := 0
	dataDir := cfg.EffectiveDataDir()

	if _, err := store.ReadBoard(dataDir); err != nil {
		fmt.Println("board.md:", err)
		exitCode = 1
	} else {
		fmt.Println("board.md: ok")
	}

	if cfg.TypesWarning != "" {
		fmt.Println("warning: " + cfg.TypesWarning)
	}

	if cfg.ImpliedAppetite {
		fmt.Println("warning: overrun_review is on but appetite is off; treating appetite as on")
	}

	if s, err := session.Load(cfg.StateDir()); err == nil && s != nil {
		staleHours := cfg.Sessions.StaleHours
		if staleHours <= 0 {
			staleHours = 4
		}
		if session.IsStale(s, timeNow(), staleHours) {
			fmt.Printf("warning: a session on #%s has been running longer than %.0fh\n", s.ID, staleHours)
		}
	}

	if gitDir := findGitWorkTree(dataDir); gitDir != "" {
		fmt.Printf("warning: data directory %s is inside a git work tree (%s)\n", dataDir, gitDir)
		exitCode = 1
	}

	return exitCode
}

// findGitWorkTree walks up from dir looking for a .git entry, returning
// the directory that contains it, or "" if none is found.
func findGitWorkTree(dir string) string {
	d := dir
	for {
		if _, err := os.Stat(filepath.Join(d, ".git")); err == nil {
			return d
		}
		parent := filepath.Dir(d)
		if parent == d {
			return ""
		}
		d = parent
	}
}
