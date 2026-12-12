package store

import (
	"os"
	"regexp"
	"strings"
)

var doneLineRe = regexp.MustCompile(`^- \[([x-])\] (\d{4}-\d{2}-\d{2}) (.*)$`)

// ReadCompletedLike parses done.md or dropped.md into cards with
// CompletedDate set, including description/next-up blocks.
func ReadCompletedLike(path string) ([]*Card, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	lines := splitLines(string(b))
	var out []*Card
	i := 0
	for i < len(lines) {
		line := lines[i]
		m := doneLineRe.FindStringSubmatch(line)
		if m == nil {
			i++
			continue
		}
		date := m[2]
		title, tags := parseTitleAndTags(m[3])
		c := &Card{Title: title, CompletedDate: date}
		if err := applyTags(c, tags); err != nil {
			return nil, &ParseErr{Line: i + 1, Msg: err.Error()}
		}
		i++
		var descLines []string
		inNext := false
		for i < len(lines) {
			l := lines[i]
			if inNext {
				if strings.HasPrefix(l, "    - ") {
					c.Next = append(c.Next, strings.TrimSpace(strings.TrimPrefix(l, "    - ")))
					i++
					continue
				}
				break
			}
			if strings.TrimRight(l, " ") == "  next:" {
				inNext = true
				i++
				continue
			}
			if strings.HasPrefix(l, "  ") && strings.TrimSpace(l) != "" {
				descLines = append(descLines, strings.TrimPrefix(l, "  "))
				i++
				continue
			}
			break
		}
		c.Description = strings.Join(descLines, "\n")
		out = append(out, c)
	}
	return out, nil
}

// AppendDone appends a card to done.md with today's completion date.
func AppendDone(dataDir string, c *Card, date string) error {
	return AppendCardBlock(dataDir+"/done.md", c, "x", date)
}

// AppendDropped appends a card to dropped.md with today's drop date.
func AppendDropped(dataDir string, c *Card, date string) error {
	return AppendCardBlock(dataDir+"/dropped.md", c, "-", date)
}
