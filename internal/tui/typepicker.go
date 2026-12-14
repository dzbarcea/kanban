package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"kb/internal/config"
)

// typePicker chooses a card type from the configured list: arrows, h/l
// or tab to move, a digit to pick directly, Enter to confirm.
type typePicker struct {
	types []string
	icons []string // parallel to types; "" for none
	idx   int
}

func newTypePicker(cfg config.Types, current string) typePicker {
	types := cfg.List
	p := typePicker{types: types}
	for _, t := range types {
		p.icons = append(p.icons, cfg.Icon(t))
	}
	for i, t := range types {
		if t == current {
			p.idx = i
		}
	}
	return p
}

func (p typePicker) value() string {
	if len(p.types) == 0 {
		return ""
	}
	return p.types[p.idx]
}

// handleKey returns done when a type was chosen and cancel on Esc.
func (p *typePicker) handleKey(key string) (done, cancel bool) {
	n := len(p.types)
	if n == 0 {
		return false, key == "esc"
	}
	switch key {
	case "esc":
		return false, true
	case "enter":
		return true, false
	case "h", "left", "k", "up", "shift+tab":
		p.idx = (p.idx - 1 + n) % n
	case "l", "right", "j", "down", "tab", " ":
		p.idx = (p.idx + 1) % n
	default:
		if len(key) == 1 && key[0] >= '1' && key[0] <= '9' {
			if i := int(key[0] - '1'); i < n {
				p.idx = i
				return true, false
			}
		}
	}
	return false, false
}

// render draws the options on one line, the selected one highlighted.
// If they do not fit in width, it shows a window around the selection
// with ‹ › marking hidden options.
func (p typePicker) render(st Styles, width int) string {
	items := make([]string, len(p.types))
	for i, t := range p.types {
		label := t
		if p.icons[i] != "" {
			label = p.icons[i] + " " + t
		}
		if i < 9 {
			label = fmt.Sprintf("%d %s", i+1, t)
		}
		items[i] = " " + label + " "
	}
	widthOf := func(from, to int) int {
		w := 0
		for i := from; i < to; i++ {
			w += lipgloss.Width(items[i])
		}
		return w + 2 // room for ‹ ›
	}
	from, to := 0, len(items)
	if width > 0 {
		from, to = p.idx, p.idx+1
		for {
			grew := false
			if to < len(items) && widthOf(from, to+1) <= width {
				to++
				grew = true
			}
			if from > 0 && widthOf(from-1, to) <= width {
				from--
				grew = true
			}
			if !grew {
				break
			}
		}
	}
	var b strings.Builder
	if from > 0 {
		b.WriteString(st.Dim.Render("‹"))
	} else {
		b.WriteString(" ")
	}
	for i := from; i < to; i++ {
		if i == p.idx {
			b.WriteString(st.Info.Reverse(true).Bold(true).Render(items[i]))
		} else {
			b.WriteString(st.Dim.Render(items[i]))
		}
	}
	if to < len(items) {
		b.WriteString(st.Dim.Render("›"))
	}
	return b.String()
}
