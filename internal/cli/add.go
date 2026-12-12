package cli

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"kb/internal/config"
	"kb/internal/store"
)

// cmdAdd appends an idea to Inbox. Works while the TUI is open: takes the
// file lock, appends, releases.
func cmdAdd(cfg config.Config, args []string) int {
	text := strings.TrimSpace(strings.Join(args, " "))
	if text == "" {
		fmt.Fprintln(os.Stderr, "kb add: nothing to add")
		return 2
	}
	if err := addIdea(cfg, text); err != nil {
		fmt.Fprintln(os.Stderr, "kb:", err)
		return 1
	}
	return 0
}

func addIdea(cfg config.Config, text string) error {
	dataDir := cfg.EffectiveDataDir()
	lock, err := store.LockDataDir(dataDir)
	if err != nil {
		return err
	}
	defer lock.Unlock()

	board, err := store.ReadBoard(dataDir)
	if err != nil {
		return err
	}
	card := &store.Card{
		ID:    store.NewID(),
		Title: text,
		Type:  "idea",
		Added: store.Today(),
	}
	board.AddCard(store.ColInbox, card)
	return store.WriteBoard(dataDir, board)
}

// cmdCapture reads one line from the terminal with a short prompt, then
// does the same as kb add. Empty input adds nothing.
func cmdCapture(cfg config.Config, args []string) int {
	fmt.Print(" idea: ")
	reader := bufio.NewReader(os.Stdin)
	line, _ := reader.ReadString('\n')
	line = strings.TrimSpace(line)
	if line == "" {
		return 0
	}
	if err := addIdea(cfg, line); err != nil {
		fmt.Fprintln(os.Stderr, "kb:", err)
		return 1
	}
	return 0
}
