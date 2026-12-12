package store

import (
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"time"
)

// Lock is an advisory file lock on <data_dir>/.lock, held for the
// duration of a board.md read-modify-write cycle.
type Lock struct {
	f *os.File
}

// LockDataDir takes an advisory, blocking lock on the data directory.
func LockDataDir(dataDir string) (*Lock, error) {
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		return nil, err
	}
	path := filepath.Join(dataDir, ".lock")
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
		f.Close()
		return nil, err
	}
	return &Lock{f: f}, nil
}

func (l *Lock) Unlock() error {
	if l == nil || l.f == nil {
		return nil
	}
	syscall.Flock(int(l.f.Fd()), syscall.LOCK_UN)
	return l.f.Close()
}

// ReadBoard reads and parses board.md. A missing file parses as an empty
// board.
func ReadBoard(dataDir string) (*Board, error) {
	path := filepath.Join(dataDir, "board.md")
	b, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return ParseBoard("")
		}
		return nil, err
	}
	return ParseBoard(string(b))
}

// WriteBoard writes board.md atomically: temp file in the same directory,
// then rename over the original.
func WriteBoard(dataDir string, b *Board) error {
	path := filepath.Join(dataDir, "board.md")
	content := b.Serialize()
	return atomicWrite(path, content)
}

func atomicWrite(path, content string) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".tmp-*")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath) // no-op once renamed

	if _, err := tmp.WriteString(content); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpPath, path)
}

// AppendLine appends one line (with a trailing newline) to a file,
// creating it if necessary. Used for done.md, dropped.md and
// sessions.log, all append-only.
func AppendLine(path, line string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.WriteString(line + "\n")
	return err
}

// AppendCardBlock appends a completed/dropped card to done.md or
// dropped.md in the shape: "- [x] DATE title tags" (or "- [-]"),
// followed by its description/next-up lines.
func AppendCardBlock(path string, c *Card, mark, date string) error {
	title := c.Title
	tags := tagString(c)
	line := fmt.Sprintf("- [%s] %s %s", mark, date, title)
	if tags != "" {
		line += " " + tags
	}
	lines := []string{line}
	if c.Description != "" {
		for _, dl := range splitDesc(c.Description) {
			lines = append(lines, "  "+dl)
		}
	}
	if len(c.Next) > 0 {
		lines = append(lines, "  next:")
		for _, item := range c.Next {
			lines = append(lines, "    - "+item)
		}
	}
	content := ""
	for _, l := range lines {
		content += l + "\n"
	}
	return appendRaw(path, content)
}

func splitDesc(s string) []string {
	if s == "" {
		return nil
	}
	var out []string
	cur := ""
	for _, r := range s {
		if r == '\n' {
			out = append(out, cur)
			cur = ""
			continue
		}
		cur += string(r)
	}
	out = append(out, cur)
	return out
}

func appendRaw(path, content string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.WriteString(content)
	return err
}

// NowLocal is a seam for tests to control "now".
var NowLocal = func() time.Time { return time.Now() }

// Today returns the current local date in YYYY-MM-DD.
func Today() string {
	return NowLocal().Format("2006-01-02")
}
