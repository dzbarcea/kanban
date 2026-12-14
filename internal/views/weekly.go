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

// Weekly renders the `w` / `kb review` view as plain text. Caller must
// check cfg.Features.WeeklyReview first; this function always renders.
func Weekly(dataDir string, cfg config.Config, now time.Time) (string, error) {
	board, err := store.ReadBoard(dataDir)
	if err != nil {
		return "", err
	}
	done, err := store.ReadCompletedLike(dataDir + "/done.md")
	if err != nil {
		return "", err
	}
	dropped, err := store.ReadCompletedLike(dataDir + "/dropped.md")
	if err != nil {
		return "", err
	}
	entries, err := store.ReadSessionsLog(dataDir)
	if err != nil {
		return "", err
	}

	typeOf := map[string]string{}
	lastStop := map[string]time.Time{}
	for _, c := range board.AllCards() {
		typeOf[c.ID] = c.Type
	}
	for _, c := range done {
		typeOf[c.ID] = c.Type
	}
	for _, c := range dropped {
		typeOf[c.ID] = c.Type
	}
	for _, e := range entries {
		if e.Action == "stop" {
			if cur, ok := lastStop[e.ID]; !ok || e.Time.After(cur) {
				lastStop[e.ID] = e.Time
			}
		}
	}

	var events []rules.LogEvent
	for _, e := range entries {
		switch e.Action {
		case "stop":
			events = append(events, rules.LogEvent{Time: e.Time, Action: "stop", ID: e.ID, Minutes: e.Minutes})
		case "adjust":
			if e.Field == "spent" {
				oldM, err1 := rules.ParseDuration(e.OldStr)
				newM, err2 := rules.ParseDuration(e.NewStr)
				if err1 == nil && err2 == nil {
					events = append(events, rules.LogEvent{Time: e.Time, Action: "adjust", Field: "spent", ID: e.ID, Minutes: newM - oldM})
				}
			}
		}
	}

	var b strings.Builder

	// 1. Time this week.
	week := rules.CurrentWeekKey(now)
	byType := rules.MinutesByTypeInWeek(events, week, func(id string) (string, bool) {
		t, ok := typeOf[id]
		return t, ok
	})
	maxMin := 0
	var types []string
	for t, m := range byType {
		types = append(types, t)
		if m > maxMin {
			maxMin = m
		}
	}
	sort.Strings(types)
	b.WriteString("TIME THIS WEEK\n")
	if len(types) == 0 {
		b.WriteString("  nothing logged yet\n")
	}
	for _, t := range types {
		m := byType[t]
		fmt.Fprintf(&b, "  %-12s %-20s %s\n", t, bar(m, maxMin, 20), rules.FormatHoursOneDecimal(m))
	}
	b.WriteString("\n")

	// 2. Needs a decision (Review column).
	b.WriteString("NEEDS A DECISION\n")
	if col := board.Column(store.ColReview); col != nil && len(col.Cards) > 0 {
		for _, c := range col.Cards {
			budget := "no limit"
			if c.HasLimit() {
				budget = "of " + rules.FormatHoursOneDecimal(c.AppetiteMin)
			}
			fmt.Fprintf(&b, "  %-40s %s %s   [c p x]\n",
				truncate(c.Title, 40), rules.FormatHoursOneDecimal(c.SpentMin), budget)
		}
	} else {
		b.WriteString("  none\n")
	}
	b.WriteString("\n")

	// 3. Stale.
	staleDays := cfg.Review.StaleDays
	if staleDays <= 0 {
		staleDays = 14
	}
	cutoff := rules.StaleCutoff(now, staleDays)
	b.WriteString("STALE\n")
	anyStale := false
	for _, col := range board.Columns {
		if col.Name == store.ColInbox {
			continue
		}
		for _, c := range col.Cards {
			last, hasStop := lastStop[c.ID]
			if !hasStop {
				added, err := time.ParseInLocation("2006-01-02", c.Added, time.Local)
				if err != nil {
					continue
				}
				last = added
			}
			if last.Before(cutoff) {
				anyStale = true
				fmt.Fprintf(&b, "  %-40s since %s\n", truncate(c.Title, 40), last.Format("2006-01-02"))
			}
		}
	}
	if !anyStale {
		b.WriteString("  none\n")
	}
	b.WriteString("\n")

	// 4. Inbox.
	inboxCount := 0
	if col := board.Column(store.ColInbox); col != nil {
		inboxCount = len(col.Cards)
	}
	fmt.Fprintf(&b, "INBOX\n  %d waiting to be triaged\n\n", inboxCount)

	// 5. Due within 7 days.
	b.WriteString("DUE WITHIN 7 DAYS\n")
	type dueCard struct {
		due  time.Time
		card *store.Card
	}
	var dues []dueCard
	for _, col := range board.Columns {
		if col.Name == store.ColSomeday {
			continue
		}
		for _, c := range col.Cards {
			if c.Due == "" {
				continue
			}
			d, err := time.ParseInLocation("2006-01-02", c.Due, time.Local)
			if err != nil {
				continue
			}
			if rules.DueWithinDays(d, now, 7) {
				dues = append(dues, dueCard{due: d, card: c})
			}
		}
	}
	sort.Slice(dues, func(i, j int) bool { return dues[i].due.Before(dues[j].due) })
	if len(dues) == 0 {
		b.WriteString("  none\n")
	}
	for _, d := range dues {
		fmt.Fprintf(&b, "  %s  %s\n", d.card.Due, truncate(d.card.Title, 50))
	}

	return b.String(), nil
}
