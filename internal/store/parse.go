package store

import (
	"fmt"
	"math/rand"
	"regexp"
	"strings"
	"time"
)

var headerRe = regexp.MustCompile(`^##\s+(\S+)`)
var cardRe = regexp.MustCompile(`^- \[([ x-])\] (.*)$`)

var canonicalColumn = map[string]string{
	"inbox": ColInbox, "next": ColNext, "active": ColActive,
	"review": ColReview, "someday": ColSomeday,
}

// node is one line-oriented element of the document, used to reproduce the
// file byte-for-byte except where a card actually changed.
type node struct {
	kind string // "raw", "header", "card"
	raw  string // raw/header text (single line)
	card *Card  // for kind=="card"
	col  string // canonical column this card/header belongs to
}

type document struct {
	nodes           []*node
	endsWithNewline bool
}

// ParseErr carries a line number for kb doctor / editor error reporting.
type ParseErr struct {
	Line int
	Msg  string
}

func (e *ParseErr) Error() string {
	return fmt.Sprintf("line %d: %s", e.Line, e.Msg)
}

// ParseBoard parses board.md content (unmodified yet) into a Board that
// remembers enough raw structure for a lossless round trip.
func ParseBoard(content string) (*Board, error) {
	lines := splitLines(content)
	doc := &document{endsWithNewline: content == "" || strings.HasSuffix(content, "\n")}
	b := &Board{doc: doc}

	curCol := ""
	i := 0
	for i < len(lines) {
		line := lines[i]

		if m := headerRe.FindStringSubmatch(line); m != nil {
			name, ok := canonicalColumn[strings.ToLower(m[1])]
			if !ok {
				// Unknown header: preserve as raw, do not change curCol.
				doc.nodes = append(doc.nodes, &node{kind: "raw", raw: line})
				i++
				continue
			}
			curCol = name
			b.EnsureColumn(name)
			doc.nodes = append(doc.nodes, &node{kind: "header", raw: line, col: name})
			i++
			continue
		}

		if m := cardRe.FindStringSubmatch(line); m != nil {
			startLine := i
			checkChar := m[1]
			text := m[2]
			title, tags := parseTitleAndTags(text)

			card := &Card{Title: title}
			if err := applyTags(card, tags); err != nil {
				return nil, &ParseErr{Line: i + 1, Msg: err.Error()}
			}

			// consume description + next-up block
			i++
			var descLines []string
			inNext := false
			for i < len(lines) {
				l := lines[i]
				if inNext {
					if strings.HasPrefix(l, "    - ") {
						card.Next = append(card.Next, strings.TrimSpace(strings.TrimPrefix(l, "    - ")))
						i++
						continue
					}
					if strings.HasPrefix(l, "    ") && strings.TrimSpace(l) != "" {
						// tolerate "    -item" variants
						t := strings.TrimSpace(l)
						t = strings.TrimPrefix(t, "-")
						card.Next = append(card.Next, strings.TrimSpace(t))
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
			card.Description = strings.Join(descLines, "\n")
			card.rawLines = append([]string{}, lines[startLine:i]...)
			_ = checkChar

			idWasMissing := card.ID == ""
			if idWasMissing {
				card.ID = newID()
				card.dirty = true // id tag must be written back
			}

			if curCol == "" {
				return nil, &ParseErr{Line: startLine + 1, Msg: "card appears before any column header"}
			}

			col := b.EnsureColumn(curCol)
			col.Cards = append(col.Cards, card)
			doc.nodes = append(doc.nodes, &node{kind: "card", card: card, col: curCol})
			continue
		}

		// raw line: blank, comment, or anything unrecognized.
		doc.nodes = append(doc.nodes, &node{kind: "raw", raw: line})
		i++
	}

	return b, nil
}

func splitLines(content string) []string {
	if content == "" {
		return nil
	}
	// Preserve a trailing newline by not producing a spurious final empty
	// element unless the content truly ends without one.
	trimmed := strings.TrimSuffix(content, "\n")
	return strings.Split(trimmed, "\n")
}

var idRand = rand.New(rand.NewSource(time.Now().UnixNano()))

const base36 = "0123456789abcdefghijklmnopqrstuvwxyz"

// NewID generates a fresh 5-character base36 card id.
func NewID() string { return newID() }

func newID() string {
	b := make([]byte, 5)
	for i := range b {
		b[i] = base36[idRand.Intn(len(base36))]
	}
	return string(b)
}
