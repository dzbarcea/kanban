package tui

import (
	"strconv"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"kb/internal/editor"
	"kb/internal/rules"
	"kb/internal/store"
)

type execDoneMsg struct{ err error }

func (m *Model) cardFormatOpts(c *store.Card) editor.FormatOpts {
	o := editor.FormatOpts{
		ShowAppetite: m.cfg.Features.Appetite,
		ShowNextUp:   m.cfg.Features.NextUp,
		Types:        m.cfg.CardTypes().List,
	}
	if c != nil {
		o.CurrentType = c.Type
	}
	return o
}

func cardFieldsFromCard(c *store.Card) editor.CardFields {
	p := ""
	if c.P != 0 {
		p = strconv.Itoa(c.P)
	}
	appetite := ""
	if c.HasAppetite {
		appetite = editor.FormatHoursPlain(c.AppetiteMin)
	}
	spent := editor.FormatHoursPlain(c.SpentMin)
	if spent == "" {
		spent = "0"
	}
	return editor.CardFields{
		Title: c.Title, Type: c.Type, P: p, Due: c.Due,
		Appetite: appetite, Spent: spent,
		Description: c.Description, Next: append([]string{}, c.Next...),
	}
}

func (m *Model) beginCardEdit(c *store.Card) tea.Cmd {
	path := editor.TempPath(c.ID)
	content := editor.FormatCardFile(cardFieldsFromCard(c), m.cardFormatOpts(c))
	if err := editor.WriteTemp(path, content); err != nil {
		m.setMessage(msgWarn, "Could not open editor: "+err.Error())
		return nil
	}
	m.pending = &pendingEdit{kind: editCardKind, path: path, cardID: c.ID, lastWritten: content}
	return m.launchEditor(path, false)
}

func (m *Model) beginNextUpEdit(c *store.Card) tea.Cmd {
	path := editor.TempPath(c.ID)
	content := editor.FormatNextUpFile(c.Next)
	if err := editor.WriteTemp(path, content); err != nil {
		m.afterNextUp(c)
		return nil
	}
	m.pending = &pendingEdit{kind: editNextUpKind, path: path, cardID: c.ID, lastWritten: content}
	return m.launchEditor(path, true)
}

func (m *Model) beginBoardFileEdit() tea.Cmd {
	path := m.dataDir + "/board.md"
	m.pending = &pendingEdit{kind: editBoardFileKind, path: path}
	return m.launchEditor(path, false)
}

func (m *Model) launchEditor(path string, insertAtEnd bool) tea.Cmd {
	cmd := editor.BuildCmd(editor.ResolveEditor(m.cfg.Editor), path, insertAtEnd)
	return tea.ExecProcess(cmd, func(err error) tea.Msg { return execDoneMsg{err: err} })
}

func (m *Model) handleExecDone(msg execDoneMsg) tea.Cmd {
	p := m.pending
	if p == nil {
		return nil
	}

	switch p.kind {
	case editCardKind:
		return m.handleCardEditDone(p, msg.err)
	case editNextUpKind:
		return m.handleNextUpEditDone(p, msg.err)
	case editBoardFileKind:
		m.pending = nil
		m.reload()
		return nil
	}
	m.pending = nil
	return nil
}

func (m *Model) handleCardEditDone(p *pendingEdit, execErr error) tea.Cmd {
	c, _ := m.board.FindCard(p.cardID)
	content, readErr := editor.ReadTemp(p.path)
	if execErr != nil || readErr != nil || content == p.lastWritten {
		editor.RemoveTemp(p.path)
		m.pending = nil
		return nil
	}

	fields, errMsg := editor.ParseCardFile(content, m.cardFormatOpts(c))
	if errMsg != "" {
		newContent := editor.WithError(content, errMsg)
		editor.WriteTemp(p.path, newContent)
		p.lastWritten = newContent
		return m.launchEditor(p.path, false)
	}

	if c != nil {
		m.applyCardEdit(c, fields)
	}
	editor.RemoveTemp(p.path)
	m.pending = nil
	return nil
}

func (m *Model) applyCardEdit(c *store.Card, f editor.CardFields) {
	now := time.Now()
	c.Title = f.Title
	c.Type = f.Type
	if f.P == "" {
		c.P = 0
	} else {
		p, _ := strconv.Atoi(f.P)
		c.P = p
	}
	c.Due = f.Due
	c.Description = f.Description
	if m.cfg.Features.NextUp {
		c.Next = f.Next
	}

	newSpentMin, _ := rules.ParseDuration(f.Spent)
	if newSpentMin != c.SpentMin {
		store.LogAdjust(m.dataDir, c.ID, "spent",
			rules.FormatDurationCompact(c.SpentMin), rules.FormatDurationCompact(newSpentMin), now)
		c.SpentMin = newSpentMin
	}

	if m.cfg.Features.Appetite {
		if f.Appetite == "" {
			if c.HasAppetite {
				store.LogAdjust(m.dataDir, c.ID, "appetite",
					rules.FormatDurationCompact(c.AppetiteMin), "0", now)
			}
			c.HasAppetite = false
			c.AppetiteMin = 0
		} else {
			newMin, _ := rules.ParseDuration(f.Appetite)
			if !c.HasAppetite || newMin != c.AppetiteMin {
				oldStr := "0"
				if c.HasAppetite {
					oldStr = rules.FormatDurationCompact(c.AppetiteMin)
				}
				store.LogAdjust(m.dataDir, c.ID, "appetite", oldStr, rules.FormatDurationCompact(newMin), now)
				if newMin > 0 && (c.SpentMin == 0 || !c.HasOriginal) {
					c.OriginalMin = newMin
					c.HasOriginal = true
				}
			}
			c.AppetiteMin = newMin
			c.HasAppetite = true
		}
	}

	c.MarkDirty()
	m.writeBoard()
}

func (m *Model) handleNextUpEditDone(p *pendingEdit, execErr error) tea.Cmd {
	c, _ := m.board.FindCard(p.cardID)
	content, readErr := editor.ReadTemp(p.path)
	editor.RemoveTemp(p.path)
	m.pending = nil

	if c == nil {
		return nil
	}

	if execErr != nil || readErr != nil || content == p.lastWritten {
		m.setMessage(msgDim, "Skipped. The earlier list is unchanged.")
		m.afterNextUp(c)
		return nil
	}

	items := editor.ParseNextUpFile(content)
	c.Next = items
	c.MarkDirty()
	m.writeBoard()
	m.afterNextUp(c)
	return nil
}
