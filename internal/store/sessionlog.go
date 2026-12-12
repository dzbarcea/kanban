package store

import (
	"fmt"
	"time"

	"kb/internal/rules"
)

func logTimestamp(t time.Time) string {
	return t.Format("2006-01-02 15:04")
}

func logLine(t time.Time, action, rest string) string {
	return fmt.Sprintf("%s %-6s %s", logTimestamp(t), action, rest)
}

func sessionsLogPath(dataDir string) string {
	return dataDir + "/sessions.log"
}

// LogStart appends a "start" line.
func LogStart(dataDir, id string, t time.Time) error {
	return AppendLine(sessionsLogPath(dataDir), logLine(t, "start", "#"+id))
}

// LogStop appends a "stop" line with the rounded elapsed duration.
func LogStop(dataDir, id string, t time.Time, minutes int) error {
	rest := fmt.Sprintf("#%s %s", id, minutesCompact(minutes))
	return AppendLine(sessionsLogPath(dataDir), logLine(t, "stop", rest))
}

// LogAdjust appends an "adjust" line for a field change (spent or
// appetite), both sides formatted compactly.
func LogAdjust(dataDir, id, field, oldVal, newVal string, t time.Time) error {
	rest := fmt.Sprintf("#%s %s %s -> %s", id, field, oldVal, newVal)
	return AppendLine(sessionsLogPath(dataDir), logLine(t, "adjust", rest))
}

// LogExtend appends an "extend" line when a Review card's appetite is
// extended via continue.
func LogExtend(dataDir, id string, deltaMinutes int, oldVal, newVal string, t time.Time) error {
	rest := fmt.Sprintf("#%s +%s (%s -> %s)", id, minutesCompact(deltaMinutes), oldVal, newVal)
	return AppendLine(sessionsLogPath(dataDir), logLine(t, "extend", rest))
}

func minutesCompact(m int) string {
	return rules.FormatDurationCompact(m)
}
