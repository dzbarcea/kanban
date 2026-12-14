package editor

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"kb/internal/rules"
)

// CardFields is the editable shape of a card, as hours (not minutes) for
// the appetite/spent fields, matching what the user types.
type CardFields struct {
	Title       string
	Type        string
	P           string // "", "1", "2", "3"
	Due         string // YYYY-MM-DD or ""
	Appetite    string // hours as typed, "" = clear/unset
	Spent       string // hours as typed
	Description string
	Next        []string
}

// FormatOpts controls which optional sections appear, per feature flags.
type FormatOpts struct {
	ShowAppetite bool
	ShowNextUp   bool
	// Types, when set, is the allowed list: it is shown as a comment under
	// the type line and enforced on save. CurrentType (the card's type
	// before editing) is always accepted, so off-list legacy types survive.
	Types       []string
	CurrentType string
}

var dateRe = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

// FormatHoursPlain renders minutes as a plain hours number: "6", "4.5".
func FormatHoursPlain(minutes int) string {
	if minutes <= 0 {
		return ""
	}
	hours := float64(minutes) / 60.0
	if hours == float64(int(hours)) {
		return strconv.Itoa(int(hours))
	}
	s := strconv.FormatFloat(hours, 'f', 2, 64)
	s = strings.TrimRight(s, "0")
	s = strings.TrimRight(s, ".")
	return s
}

// FormatCardFile renders the card-editor temp-file content.
func FormatCardFile(f CardFields, opts FormatOpts) string {
	var b strings.Builder
	fmt.Fprintf(&b, "title: %s\n", f.Title)
	fmt.Fprintf(&b, "type: %s\n", f.Type)
	if len(opts.Types) > 0 {
		fmt.Fprintf(&b, "# type is one of: %s\n", strings.Join(opts.Types, " "))
	}
	fmt.Fprintf(&b, "p: %s\n", f.P)
	fmt.Fprintf(&b, "due: %s\n", f.Due)
	if opts.ShowAppetite {
		fmt.Fprintf(&b, "appetite: %s\n", f.Appetite)
	}
	fmt.Fprintf(&b, "spent: %s\n", f.Spent)
	b.WriteString("---\n")
	if f.Description != "" {
		b.WriteString(f.Description)
		if !strings.HasSuffix(f.Description, "\n") {
			b.WriteString("\n")
		}
	}
	if opts.ShowNextUp {
		b.WriteString("--- next\n")
		for _, item := range f.Next {
			fmt.Fprintf(&b, "- %s\n", item)
		}
	}
	return b.String()
}

// ParseCardFile parses the card-editor temp-file content back into
// fields. It strips a leading "# error: ..." line if present (left over
// from a previous failed validation). On a validation error it returns
// a non-empty errMsg.
func ParseCardFile(content string, opts FormatOpts) (CardFields, string) {
	lines := strings.Split(strings.TrimRight(content, "\n"), "\n")
	if len(lines) > 0 && strings.HasPrefix(lines[0], "# error:") {
		lines = lines[1:]
	}

	var f CardFields
	i := 0
	for i < len(lines) {
		line := lines[i]
		if line == "---" {
			i++
			break
		}
		if strings.HasPrefix(strings.TrimSpace(line), "#") {
			i++
			continue
		}
		key, val, ok := splitHeaderLine(line)
		if !ok {
			i++
			continue
		}
		switch key {
		case "title":
			f.Title = val
		case "type":
			f.Type = strings.ToLower(val)
		case "p":
			f.P = val
		case "due":
			f.Due = val
		case "appetite":
			f.Appetite = val
		case "spent":
			f.Spent = val
		}
		i++
	}

	// description, until "--- next" or EOF
	var descLines []string
	for i < len(lines) {
		if strings.TrimSpace(lines[i]) == "--- next" {
			i++
			break
		}
		descLines = append(descLines, lines[i])
		i++
	}
	// trim trailing blank lines from description
	for len(descLines) > 0 && strings.TrimSpace(descLines[len(descLines)-1]) == "" {
		descLines = descLines[:len(descLines)-1]
	}
	f.Description = strings.Join(descLines, "\n")

	for i < len(lines) {
		l := strings.TrimSpace(lines[i])
		if l != "" {
			item := strings.TrimPrefix(l, "-")
			item = strings.TrimSpace(item)
			f.Next = append(f.Next, item)
		}
		i++
	}

	// Validation.
	if strings.TrimSpace(f.Title) == "" {
		return f, "title is required"
	}
	if len(opts.Types) > 0 && f.Type != opts.CurrentType && !contains(opts.Types, f.Type) {
		return f, "type must be one of: " + strings.Join(opts.Types, " ")
	}
	if f.P != "" && f.P != "1" && f.P != "2" && f.P != "3" {
		return f, "p must be 1, 2, 3 or empty"
	}
	if f.Due != "" && !dateRe.MatchString(f.Due) {
		return f, "due must be YYYY-MM-DD or empty"
	}
	if opts.ShowAppetite && f.Appetite != "" {
		if _, err := rules.ParseDuration(f.Appetite); err != nil {
			return f, "appetite must be a number of hours"
		}
	}
	if strings.TrimSpace(f.Spent) == "" {
		return f, "spent is required"
	}
	if _, err := rules.ParseDuration(f.Spent); err != nil {
		return f, "spent must be a number of hours"
	}

	return f, ""
}

func splitHeaderLine(line string) (key, val string, ok bool) {
	idx := strings.Index(line, ":")
	if idx < 0 {
		return "", "", false
	}
	key = strings.TrimSpace(line[:idx])
	val = strings.TrimSpace(line[idx+1:])
	return key, val, true
}

// WithError prepends a "# error: <message>" line to content, replacing
// any existing error line.
func WithError(content, message string) string {
	lines := strings.Split(content, "\n")
	if len(lines) > 0 && strings.HasPrefix(lines[0], "# error:") {
		lines = lines[1:]
	}
	return "# error: " + message + "\n" + strings.Join(lines, "\n")
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}
