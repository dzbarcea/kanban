package rules

import "time"

// LogEvent is a store-independent view of one sessions.log line, enough
// to compute weekly statistics without rules importing store.
type LogEvent struct {
	Time    time.Time
	Action  string // start, stop, adjust, extend
	ID      string
	Minutes int    // stop: elapsed; adjust: delta (new-old); extend: delta
	Field   string // adjust only: "spent" or "appetite"
}

// WeekOf returns the ISO (year, week) for a time, Monday-Sunday weeks.
func WeekOf(t time.Time) (int, int) {
	return t.ISOWeek()
}

// WeekKey identifies one ISO week.
type WeekKey struct {
	Year, Week int
}

// MinutesByTypeInWeek sums, for the given week, stop-event minutes plus
// adjust-spent deltas, grouped by the card's type (via typeOf). Entries
// for unknown ids are skipped.
func MinutesByTypeInWeek(events []LogEvent, week WeekKey, typeOf func(id string) (string, bool)) map[string]int {
	out := map[string]int{}
	for _, e := range events {
		y, w := WeekOf(e.Time)
		if y != week.Year || w != week.Week {
			continue
		}
		var delta int
		switch e.Action {
		case "stop":
			delta = e.Minutes
		case "adjust":
			if e.Field != "spent" {
				continue
			}
			delta = e.Minutes
		default:
			continue
		}
		typ, ok := typeOf(e.ID)
		if !ok {
			typ = "unknown"
		}
		out[typ] += delta
	}
	return out
}

// CurrentWeekKey returns the WeekKey for "now".
func CurrentWeekKey(now time.Time) WeekKey {
	y, w := now.ISOWeek()
	return WeekKey{Year: y, Week: w}
}

// StaleCutoff returns the cutoff time before which a card with no stop
// events (or no stop since) counts as stale, given now and the
// configured stale-days threshold.
func StaleCutoff(now time.Time, staleDays int) time.Time {
	return now.AddDate(0, 0, -staleDays)
}

// DueWithinDays reports whether a due date (YYYY-MM-DD) falls within the
// next n days inclusive, relative to today (also YYYY-MM-DD semantics via
// now's date).
func DueWithinDays(due time.Time, now time.Time, days int) bool {
	cutoff := now.AddDate(0, 0, days)
	return !due.Before(dateOnly(now)) && !due.After(dateOnly(cutoff))
}

func dateOnly(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}
