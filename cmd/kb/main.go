// Command kb is a terminal-first kanban board and time tracker.
package main

import (
	"os"

	"kb/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:]))
}
