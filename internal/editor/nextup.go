package editor

import "strings"

// FormatNextUpFile renders the next-up editor's temp content: the card's
// existing items as "- item" lines, plus one empty "- " line for the
// user to fill in, cursor landing there via +startinsert!/+$.
func FormatNextUpFile(items []string) string {
	var b strings.Builder
	for _, item := range items {
		b.WriteString("- " + item + "\n")
	}
	b.WriteString("- ")
	return b.String()
}

// ParseNextUpFile extracts the saved list: non-empty lines with any
// leading "-", "*", or "- [ ]" marker stripped.
func ParseNextUpFile(content string) []string {
	var out []string
	for _, line := range strings.Split(content, "\n") {
		item := strings.TrimSpace(line)
		if item == "" {
			continue
		}
		item = strings.TrimPrefix(item, "- [ ]")
		item = strings.TrimSpace(item)
		if strings.HasPrefix(item, "-") || strings.HasPrefix(item, "*") {
			item = item[1:]
		}
		item = strings.TrimSpace(item)
		if item != "" {
			out = append(out, item)
		}
	}
	return out
}
