// Package rules holds pure functions with no terminal or file I/O: time
// math, sorting, movement gates, overrun checks and weekly statistics.
package rules

import (
	"fmt"
	"strconv"
	"strings"
)

// ParseDuration accepts the compact form (4h30m, 4h, 45m), decimal hours
// (4.5h, 4.5) and bare minutes (90m), returning exact minutes.
func ParseDuration(s string) (int, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, fmt.Errorf("empty duration")
	}

	// Bare decimal (hours), e.g. "4.5"
	if v, err := strconv.ParseFloat(s, 64); err == nil {
		return int(v*60 + 0.5), nil
	}

	lower := strings.ToLower(s)

	// Pure minutes, e.g. "90m" or "270m" (no "h" present).
	if strings.HasSuffix(lower, "m") && !strings.Contains(lower, "h") {
		numPart := strings.TrimSuffix(lower, "m")
		v, err := strconv.ParseFloat(numPart, 64)
		if err != nil {
			return 0, fmt.Errorf("bad duration %q", s)
		}
		return int(v + 0.5), nil
	}

	// Compact Hh[Mm] or decimal hours with "h" suffix, e.g. "4h30m", "4h", "4.5h".
	if idx := strings.Index(lower, "h"); idx >= 0 {
		hoursPart := lower[:idx]
		rest := lower[idx+1:]

		hv, err := strconv.ParseFloat(hoursPart, 64)
		if err != nil {
			return 0, fmt.Errorf("bad duration %q", s)
		}

		minutes := 0
		if rest != "" {
			rest = strings.TrimSuffix(rest, "m")
			mv, err := strconv.Atoi(rest)
			if err != nil {
				return 0, fmt.Errorf("bad duration %q", s)
			}
			minutes = mv
		}

		total := hv * 60
		if hoursPart != "" && !strings.Contains(hoursPart, ".") {
			// integer hours part: minutes are additive exactly
			return int(total+0.5) + minutes, nil
		}
		// decimal hours with trailing minutes doesn't really happen, but
		// handle gracefully by summing.
		return int(total+0.5) + minutes, nil
	}

	return 0, fmt.Errorf("bad duration %q", s)
}

// FormatDurationCompact renders minutes as the compact file form: 4h30m,
// 4h, or 45m.
func FormatDurationCompact(minutes int) string {
	if minutes <= 0 {
		return "0m"
	}
	h := minutes / 60
	m := minutes % 60
	switch {
	case h > 0 && m > 0:
		return fmt.Sprintf("%dh%dm", h, m)
	case h > 0:
		return fmt.Sprintf("%dh", h)
	default:
		return fmt.Sprintf("%dm", m)
	}
}

// FormatHoursOneDecimal renders minutes as hours with one decimal, for TUI
// display: "4.5h".
func FormatHoursOneDecimal(minutes int) string {
	hours := float64(minutes) / 60.0
	return fmt.Sprintf("%.1fh", hours)
}

// FormatHMM renders minutes as H:MM, for elapsed-session display.
func FormatHMM(minutes int) string {
	h := minutes / 60
	m := minutes % 60
	return fmt.Sprintf("%d:%02d", h, m)
}

// MinutesToHoursFloat converts minutes to a plain float hour count, for the
// card-editor fields (appetite/spent are shown as hours).
func MinutesToHoursFloat(minutes int) float64 {
	return float64(minutes) / 60.0
}

// HoursFloatToMinutes converts an hours float (as typed in the card editor)
// to minutes, rounded to the nearest minute.
func HoursFloatToMinutes(hours float64) int {
	return int(hours*60 + 0.5)
}
