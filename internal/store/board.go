package store

import "strings"

// formatCard renders a (possibly new) card's lines from its struct fields.
func formatCard(c *Card) []string {
	title := strings.TrimSpace(c.Title)
	tags := tagString(c)
	first := "- [ ] " + title
	if tags != "" {
		first += " " + tags
	}
	lines := []string{first}

	if c.Description != "" {
		for _, dl := range strings.Split(c.Description, "\n") {
			lines = append(lines, "  "+dl)
		}
	}
	if len(c.Next) > 0 {
		lines = append(lines, "  next:")
		for _, item := range c.Next {
			lines = append(lines, "    - "+item)
		}
	}
	return lines
}

// AddCard appends a new card to the end of the named column, both in the
// logical Columns slice and in the underlying document, so the written
// file places it at the end of that column's section.
func (b *Board) AddCard(colName string, c *Card) {
	c.dirty = true
	col := b.EnsureColumn(colName)
	col.Cards = append(col.Cards, c)

	n := &node{kind: "card", card: c, col: colName}

	// Insert after the last node belonging to this column (its header, or
	// its last existing card), so the card lands at the end of the
	// column's section.
	insertAt := -1
	for i, nd := range b.doc.nodes {
		if nd.col == colName {
			insertAt = i
		}
	}
	if insertAt == -1 {
		// Column has no nodes yet (header missing from file): create one.
		header := &node{kind: "header", raw: "## " + colName, col: colName}
		b.doc.nodes = append(b.doc.nodes, header, n)
		return
	}
	nodes := b.doc.nodes
	newNodes := make([]*node, 0, len(nodes)+1)
	newNodes = append(newNodes, nodes[:insertAt+1]...)
	newNodes = append(newNodes, n)
	newNodes = append(newNodes, nodes[insertAt+1:]...)
	b.doc.nodes = newNodes
}

// MoveCard relocates a card (by id) from its current column to dest,
// appending it at the end of dest's section. It marks the card dirty
// since its file position changes.
func (b *Board) MoveCard(id, dest string) *Card {
	card, srcCol := b.FindCard(id)
	if card == nil {
		return nil
	}
	// Remove from source column slice.
	for i, cc := range srcCol.Cards {
		if cc.ID == id {
			srcCol.Cards = append(srcCol.Cards[:i], srcCol.Cards[i+1:]...)
			break
		}
	}
	// Remove its node from the document.
	for i, nd := range b.doc.nodes {
		if nd.kind == "card" && nd.card == card {
			b.doc.nodes = append(b.doc.nodes[:i], b.doc.nodes[i+1:]...)
			break
		}
	}
	// Re-add at destination.
	b.AddCard(dest, card)
	return card
}

// RemoveCard deletes a card from the board entirely (used when marking
// done or dropping).
func (b *Board) RemoveCard(id string) *Card {
	card, col := b.FindCard(id)
	if card == nil {
		return nil
	}
	for i, cc := range col.Cards {
		if cc.ID == id {
			col.Cards = append(col.Cards[:i], col.Cards[i+1:]...)
			break
		}
	}
	for i, nd := range b.doc.nodes {
		if nd.kind == "card" && nd.card == card {
			b.doc.nodes = append(b.doc.nodes[:i], b.doc.nodes[i+1:]...)
			break
		}
	}
	return card
}

// Serialize renders the board back to board.md text, reproducing
// unchanged lines byte-for-byte and regenerating only dirty cards.
func (b *Board) Serialize() string {
	var out []string
	for _, nd := range b.doc.nodes {
		switch nd.kind {
		case "raw", "header":
			out = append(out, nd.raw)
		case "card":
			if nd.card.dirty {
				out = append(out, formatCard(nd.card)...)
			} else {
				out = append(out, nd.card.rawLines...)
			}
		}
	}
	s := strings.Join(out, "\n")
	if b.doc.endsWithNewline && s != "" {
		s += "\n"
	}
	return s
}

// AddToInbox appends a new card to Inbox under the data-dir lock, so it
// is safe while the TUI is open.
func AddToInbox(dataDir, title, typ string) error {
	lock, err := LockDataDir(dataDir)
	if err != nil {
		return err
	}
	defer lock.Unlock()

	board, err := ReadBoard(dataDir)
	if err != nil {
		return err
	}
	board.AddCard(ColInbox, &Card{ID: NewID(), Title: title, Type: typ, Added: Today()})
	return WriteBoard(dataDir, board)
}
