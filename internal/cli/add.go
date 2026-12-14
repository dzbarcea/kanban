package cli

import (
	"fmt"
	"os"
	"strings"

	"kb/internal/config"
	"kb/internal/store"
	"kb/internal/tui"
)

// cmdAdd appends an idea to Inbox. Works while the TUI is open: takes the
// file lock, appends, releases. `--type X` / `-t X` picks the type from
// the configured list; otherwise the configured default is used.
func cmdAdd(cfg config.Config, args []string) int {
	types := cfg.CardTypes()
	typ := types.Default
	var words []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--type" || a == "-t":
			if i+1 >= len(args) {
				fmt.Fprintln(os.Stderr, "kb add: --type needs a value")
				return 2
			}
			typ = args[i+1]
			i++
		case strings.HasPrefix(a, "--type="):
			typ = strings.TrimPrefix(a, "--type=")
		default:
			words = append(words, a)
		}
	}
	typ = strings.ToLower(strings.TrimSpace(typ))
	if !types.Has(typ) {
		fmt.Fprintf(os.Stderr, "kb add: unknown type %q (one of: %s)\n", typ, strings.Join(types.List, " "))
		return 2
	}
	text := strings.TrimSpace(strings.Join(words, " "))
	if text == "" {
		fmt.Fprintln(os.Stderr, "kb add: nothing to add")
		return 2
	}
	if err := store.AddToInbox(cfg.EffectiveDataDir(), text, typ); err != nil {
		fmt.Fprintln(os.Stderr, "kb:", err)
		return 1
	}
	return 0
}

// cmdCapture is the one-line capture popup (tmux Alt+a): type a title,
// press Enter, pick a type from the list, Enter again.
func cmdCapture(cfg config.Config, args []string) int {
	if err := tui.RunCapture(cfg); err != nil {
		fmt.Fprintln(os.Stderr, "kb:", err)
		return 1
	}
	return 0
}
