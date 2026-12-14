// Package cli implements kb's subcommands and global flag handling.
package cli

import (
	"fmt"
	"os"
	"strings"

	"kb/internal/config"
)

// Run is the entry point called from main(). It returns the process exit
// code: 0 success, 1 runtime error, 2 usage error.
func Run(args []string) int {
	var profile string
	var rest []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--profile":
			if i+1 >= len(args) {
				fmt.Fprintln(os.Stderr, "--profile needs a value")
				return 2
			}
			profile = args[i+1]
			i++
		case strings.HasPrefix(a, "--profile="):
			profile = strings.TrimPrefix(a, "--profile=")
		default:
			rest = append(rest, a)
		}
	}

	cfg, err := config.Load(profile)
	if err != nil {
		fmt.Fprintln(os.Stderr, "kb:", err)
		return 1
	}

	if len(rest) == 0 {
		return runTUI(cfg)
	}

	cmd := rest[0]
	cmdArgs := rest[1:]

	switch cmd {
	case "add":
		return cmdAdd(cfg, cmdArgs)
	case "capture":
		return cmdCapture(cfg, cmdArgs)
	case "session":
		return cmdSession(cfg, cmdArgs)
	case "status":
		return cmdStatus(cfg, cmdArgs)
	case "completed":
		return cmdCompleted(cfg, cmdArgs)
	case "review":
		return cmdReview(cfg, cmdArgs)
	case "doctor":
		return cmdDoctor(cfg, cmdArgs)
	case "config":
		return cmdConfig(cfg, cmdArgs)
	case "--version":
		fmt.Println(versionString())
		return 0
	default:
		fmt.Fprintf(os.Stderr, "kb: unknown command %q\n", cmd)
		return 2
	}
}

// Version and Commit are injected at build time via -ldflags.
var (
	Version = "dev"
	Commit  = "unknown"
)

func versionString() string {
	return fmt.Sprintf("kb %s (%s)", Version, Commit)
}
