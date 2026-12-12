// Package views builds the read-only Completed and Weekly review text
// views shared by the CLI (kb completed / kb review) and the TUI
// overlays (D / w).
package views

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"kb/internal/config"
	"kb/internal/rules"
	"kb/internal/store"
)

// Completed renders the `D` / `kb completed` view as plain text.
func Completed(dataDir string, cfg config.Config) (string, error) {
	cards, err := store.ReadCompletedLike(dataDir + "/done.md")
	if err != nil {
		return "", err
	}
	entries, err := store.ReadSessionsLog(dataDir)
	if err != nil {
		return "", err
	}
	extended := map[string]bool{}
	for _, e := range entries {
		if e.Action == "extend" {
			extended[e.ID] = true
		}
	}

	var b strings.Builder

	totalMin := 0
	for _, c := range cards {
		totalMin += c.SpentMin
	}
	fmt.Fprintf(&b, "COMPLETED  %d tasks, %s tracked\n\n", len(cards), rules.FormatHoursOneDecimal(totalMin))

	// By type.
	type typeStat struct {
		typ   string
		count int
		min   int
	}
	byType := map[string]*typeStat{}
	var order []string
	for _, c := range cards {
		t := c.Type
		if t == "" {
			t = "untyped"
		}
		s, ok := byType[t]
		if !ok {
			s = &typeStat{typ: t}
			byType[t] = s
			order = append(order, t)
		}
		s.count++
		s.min += c.SpentMin
	}
	sort.Slice(order, func(i, j int) bool { return byType[order[i]].min > byType[order[j]].min })
	b.WriteString("BY TYPE\n")
	for _, t := range order {
		s := byType[t]
		avg := 0
		if s.count > 0 {
			avg = s.min / s.count
		}
		fmt.Fprintf(&b, "  %-12s %3d tasks  %7s total  %6s avg\n",
			s.typ, s.count, rules.FormatHoursOneDecimal(s.min), rules.FormatHoursOneDecimal(avg))
	}
	b.WriteString("\n")

	// Finished per week.
	type weekStat struct {
		key   rules.WeekKey
		count int
	}
	byWeek := map[rules.WeekKey]*weekStat{}
	var weekOrder []rules.WeekKey
	for _, c := range cards {
		t, err := time.ParseInLocation("2006-01-02", c.CompletedDate, time.Local)
		if err != nil {
			continue
		}
		k := rules.CurrentWeekKey(t)
		s, ok := byWeek[k]
		if !ok {
			s = &weekStat{key: k}
			byWeek[k] = s
			weekOrder = append(weekOrder, k)
		}
		s.count++
	}
	sort.Slice(weekOrder, func(i, j int) bool {
		a, c := weekOrder[i], weekOrder[j]
		if a.Year != c.Year {
			return a.Year > c.Year
		}
		return a.Week > c.Week
	})
	maxCount := 0
	for _, k := range weekOrder {
		if byWeek[k].count > maxCount {
			maxCount = byWeek[k].count
		}
	}
	b.WriteString("FINISHED PER WEEK\n")
	for _, k := range weekOrder {
		s := byWeek[k]
		fmt.Fprintf(&b, "  %d-W%02d  %-20s %d\n", k.Year, k.Week, bar(s.count, maxCount, 20), s.count)
	}
	b.WriteString("\n")

	// Estimates vs actual.
	if cfg.Features.Appetite {
		withOriginal := 0
		withinEstimate := 0
		extendedCount := 0
		sumPct := 0.0
		for _, c := range cards {
			if !c.HasOriginal || c.OriginalMin <= 0 {
				continue
			}
			withOriginal++
			if rules.WithinEstimate(c.SpentMin, c.OriginalMin) {
				withinEstimate++
			}
			if extended[c.ID] {
				extendedCount++
			}
			sumPct += float64(c.SpentMin)/float64(c.OriginalMin) - 1
		}
		b.WriteString("ESTIMATES VS ACTUAL\n")
		if withOriginal == 0 {
			b.WriteString("  no estimated tasks yet\n")
		} else {
			avgPct := sumPct / float64(withOriginal) * 100
			fmt.Fprintf(&b, "  %d/%d finished within estimate (<=110%%)\n", withinEstimate, withOriginal)
			fmt.Fprintf(&b, "  %d extended at least once\n", extendedCount)
			fmt.Fprintf(&b, "  average variance: %+.0f%%\n", avgPct)
		}
		b.WriteString("\n")
	}

	// All completed, newest first.
	sorted := append([]*store.Card{}, cards...)
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].CompletedDate > sorted[j].CompletedDate })
	b.WriteString("ALL COMPLETED\n")
	for _, c := range sorted {
		p := "-"
		if c.P != 0 {
			p = fmt.Sprintf("p%d", c.P)
		}
		est := ""
		if cfg.Features.Appetite {
			if c.HasOriginal && c.HasAppetite && c.OriginalMin != c.AppetiteMin {
				est = fmt.Sprintf("  est %s -> %s", rules.FormatHoursOneDecimal(c.OriginalMin), rules.FormatHoursOneDecimal(c.AppetiteMin))
			} else if c.HasAppetite {
				est = fmt.Sprintf("  est %s", rules.FormatHoursOneDecimal(c.AppetiteMin))
			}
		}
		fmt.Fprintf(&b, "  %s  %-5s %-4s %-40s %7s%s\n",
			c.CompletedDate, c.Type, p, truncate(c.Title, 40), rules.FormatHoursOneDecimal(c.SpentMin), est)
	}

	return b.String(), nil
}

func bar(n, max, width int) string {
	if max <= 0 {
		return ""
	}
	filled := n * width / max
	if filled > width {
		filled = width
	}
	return strings.Repeat("#", filled)
}

func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-1]) + "…"
}
