package cli

import (
	"fmt"
	"os"

	"kb/internal/config"
	"kb/internal/tui"
)

// cmdSession is the quick start/stop popup (tmux Alt+s): with no session
// running it picks an Active card to start one on; otherwise it stops the
// running session and shows a short review.
func cmdSession(cfg config.Config, args []string) int {
	if len(args) > 0 {
		fmt.Fprintln(os.Stderr, "kb session: takes no arguments")
		return 2
	}
	if err := tui.RunQuickSession(cfg); err != nil {
		fmt.Fprintln(os.Stderr, "kb:", err)
		return 1
	}
	return 0
}
