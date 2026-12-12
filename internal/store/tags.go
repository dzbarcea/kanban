package store

import (
	"fmt"
	"strconv"
	"strings"

	"kb/internal/rules"
)

var knownTagKeys = map[string]bool{
	"id": true, "added": true, "type": true, "p": true, "due": true,
	"spent": true, "appetite": true, "original": true,
}

// parseTitleAndTags splits a card's text (everything after "- [ ] ") into
// the title and its recognized trailing tags, parsing tags right to left
// and stopping at the first token that is not a known key:value tag.
func parseTitleAndTags(text string) (title string, tags map[string]string) {
	tokens := strings.Fields(text)
	tags = map[string]string{}

	end := len(tokens)
	for end > 0 {
		tok := tokens[end-1]
		idx := strings.Index(tok, ":")
		if idx <= 0 {
			break
		}
		key := tok[:idx]
		val := tok[idx+1:]
		if !knownTagKeys[key] {
			break
		}
		tags[key] = val
		end--
	}

	title = strings.TrimSpace(strings.Join(tokens[:end], " "))
	return title, tags
}

// applyTags fills in Card fields from the parsed tag map.
func applyTags(c *Card, tags map[string]string) error {
	if v, ok := tags["id"]; ok {
		c.ID = v
	}
	if v, ok := tags["added"]; ok {
		c.Added = v
	}
	if v, ok := tags["type"]; ok {
		c.Type = v
	}
	if v, ok := tags["p"]; ok {
		p, err := strconv.Atoi(v)
		if err != nil {
			return fmt.Errorf("bad p tag %q", v)
		}
		c.P = p
	}
	if v, ok := tags["due"]; ok {
		c.Due = v
	}
	if v, ok := tags["spent"]; ok {
		m, err := rules.ParseDuration(v)
		if err != nil {
			return fmt.Errorf("bad spent tag %q: %w", v, err)
		}
		c.SpentMin = m
	}
	if v, ok := tags["appetite"]; ok {
		m, err := rules.ParseDuration(v)
		if err != nil {
			return fmt.Errorf("bad appetite tag %q: %w", v, err)
		}
		c.AppetiteMin = m
		c.HasAppetite = true
	}
	if v, ok := tags["original"]; ok {
		m, err := rules.ParseDuration(v)
		if err != nil {
			return fmt.Errorf("bad original tag %q: %w", v, err)
		}
		c.OriginalMin = m
		c.HasOriginal = true
	}
	return nil
}

// tagString renders a card's tags in the canonical order:
// id added type p due spent appetite original.
func tagString(c *Card) string {
	var parts []string
	if c.ID != "" {
		parts = append(parts, "id:"+c.ID)
	}
	if c.Added != "" {
		parts = append(parts, "added:"+c.Added)
	}
	if c.Type != "" {
		parts = append(parts, "type:"+c.Type)
	}
	if c.P != 0 {
		parts = append(parts, fmt.Sprintf("p:%d", c.P))
	}
	if c.Due != "" {
		parts = append(parts, "due:"+c.Due)
	}
	if c.SpentMin > 0 {
		parts = append(parts, "spent:"+rules.FormatDurationCompact(c.SpentMin))
	}
	if c.HasAppetite {
		parts = append(parts, "appetite:"+rules.FormatDurationCompact(c.AppetiteMin))
	}
	if c.HasOriginal {
		parts = append(parts, "original:"+rules.FormatDurationCompact(c.OriginalMin))
	}
	return strings.Join(parts, " ")
}
