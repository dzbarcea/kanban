// Package store parses and writes board.md, done.md, dropped.md and
// sessions.log. It owns locking, atomic writes and the lossless round
// trip described in the build spec.
package store

// Card is one card. SpentMin/AppetiteMin/OriginalMin are exact minutes;
// zero means "unset" for Appetite/Original (Spent legitimately can be 0).
type Card struct {
	ID    string
	Title string
	Type  string
	P     int    // 0 = unset, else 1/2/3
	Due   string // YYYY-MM-DD, "" if unset
	Added string // YYYY-MM-DD

	SpentMin    int
	AppetiteMin int // 0 = no limit (see HasLimit)
	HasAppetite bool
	OriginalMin int // 0 = unset
	HasOriginal bool

	Description string   // first paragraph of free text (may be multi-line)
	Next        []string // next-up items, "" slice if none

	// Done/Dropped only:
	CompletedDate string

	// rawLines remembers the exact original line bytes (title line plus
	// description/next-up lines) for round-trip when the card has not
	// changed. dirty marks a card that must be regenerated on write.
	rawLines []string
	dirty    bool
}

// HasLimit reports whether the card has a time budget. An appetite that is
// unset or 0 means no limit: time is still tracked, but there is no burn
// bar, alert or overrun.
func (c *Card) HasLimit() bool { return c.HasAppetite && c.AppetiteMin > 0 }

// MarkDirty flags the card to be regenerated (not byte-reproduced) on the
// next write.
func (c *Card) MarkDirty() { c.dirty = true }

// Column names, in display order.
const (
	ColInbox   = "Inbox"
	ColNext    = "Next"
	ColActive  = "Active"
	ColReview  = "Review"
	ColSomeday = "Someday"
)

// ColumnOrder is the canonical left-to-right order.
var ColumnOrder = []string{ColInbox, ColNext, ColActive, ColReview, ColSomeday}

// Column holds cards for one board column, preserving file order.
type Column struct {
	Name  string // canonical name (Inbox, Next, Active, Review, Someday)
	Cards []*Card
}

// Board is the parsed, in-memory form of board.md.
type Board struct {
	Columns []*Column // only columns present in the file, in file order

	// doc keeps the raw line structure for lossless round trip.
	doc *document
}

func (b *Board) Column(name string) *Column {
	for _, c := range b.Columns {
		if c.Name == name {
			return c
		}
	}
	return nil
}

// EnsureColumn returns the column, creating it (empty, appended at the
// canonical position) if missing.
func (b *Board) EnsureColumn(name string) *Column {
	if c := b.Column(name); c != nil {
		return c
	}
	c := &Column{Name: name}
	b.Columns = append(b.Columns, c)
	return c
}

// AllCards returns every card on the board, column by column.
func (b *Board) AllCards() []*Card {
	var out []*Card
	for _, col := range b.Columns {
		out = append(out, col.Cards...)
	}
	return out
}

// FindCard locates a card and its column by id.
func (b *Board) FindCard(id string) (*Card, *Column) {
	for _, col := range b.Columns {
		for _, c := range col.Cards {
			if c.ID == id {
				return c, col
			}
		}
	}
	return nil, nil
}
