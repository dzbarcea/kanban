package store

import (
	"os"
	"strings"
	"time"

	"kb/internal/rules"
)

// LogEntry is one parsed line of sessions.log.
type LogEntry struct {
	Time   time.Time
	Action string // start, stop, adjust, extend
	ID     string
	// stop/extend: Minutes is the elapsed/delta minutes logged.
	Minutes int
	// adjust: Field is "spent" or "appetite"; OldStr/NewStr are the
	// compact-form values as written.
	Field  string
	OldStr string
	NewStr string
}

// ParseSessionsLog parses sessions.log content into entries, skipping
// malformed lines rather than failing (it is an audit trail, not a
// format that blocks startup).
func ParseSessionsLog(content string) []LogEntry {
	var out []LogEntry
	for _, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 4 {
			continue
		}
		ts, err := time.ParseInLocation("2006-01-02 15:04", fields[0]+" "+fields[1], time.Local)
		if err != nil {
			continue
		}
		action := fields[2]
		e := LogEntry{Time: ts, Action: action}
		switch action {
		case "start":
			e.ID = strings.TrimPrefix(fields[3], "#")
		case "stop":
			e.ID = strings.TrimPrefix(fields[3], "#")
			if len(fields) >= 5 {
				if m, err := rules.ParseDuration(fields[4]); err == nil {
					e.Minutes = m
				}
			}
		case "adjust":
			e.ID = strings.TrimPrefix(fields[3], "#")
			// "adjust #id field old -> new"
			if len(fields) >= 7 {
				e.Field = fields[4]
				e.OldStr = fields[5]
				e.NewStr = fields[7]
			}
		case "extend":
			e.ID = strings.TrimPrefix(fields[3], "#")
			// "extend #id +2h (6h -> 8h)"
			if len(fields) >= 4 {
				if m, err := rules.ParseDuration(strings.TrimPrefix(fields[4], "+")); err == nil {
					e.Minutes = m
				}
			}
		default:
			continue
		}
		out = append(out, e)
	}
	return out
}

// ReadSessionsLog reads and parses sessions.log; a missing file is empty.
func ReadSessionsLog(dataDir string) ([]LogEntry, error) {
	b, err := os.ReadFile(sessionsLogPath(dataDir))
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	return ParseSessionsLog(string(b)), nil
}
