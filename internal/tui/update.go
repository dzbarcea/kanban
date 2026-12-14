package tui

import (
	"strconv"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"kb/internal/rules"
	"kb/internal/views"
)

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		return m, nil

	case tickMsg:
		return m, tick()

	case execDoneMsg:
		cmd := m.handleExecDone(msg)
		return m, cmd

	case tea.KeyMsg:
		return m.handleKey(msg)
	}
	return m, nil
}

func (m *Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	// Clear the message line on the next keypress.
	defer func() { m.message = "" }()

	if m.prompt != promptNone {
		return m.handlePromptKey(msg)
	}

	switch m.mode {
	case viewHelp, viewCompleted, viewWeekly:
		return m.handleOverlayKey(msg)
	}

	switch msg.String() {
	case "q":
		m.quitting = true
		return m, tea.Quit
	case "esc":
		return m, nil
	case "ctrl+c":
		m.quitting = true
		return m, tea.Quit

	case "j", "down":
		m.moveCursorRow(1)
	case "k", "up":
		m.moveCursorRow(-1)
	case "h", "left":
		m.moveCursorCol(-1)
	case "l", "right":
		m.moveCursorCol(1)

	case "H":
		m.moveLeft()
	case "L":
		m.moveRight()

	case "1":
		m.setPriority(1)
	case "2":
		m.setPriority(2)
	case "3":
		m.setPriority(3)
	case "0":
		m.setPriority(0)

	case "s":
		return m, m.toggleSession()

	case "e", "i", "enter":
		if c := m.selectedCard(); c != nil {
			return m, m.beginCardEdit(c)
		}

	case "a":
		m.prompt = promptCapture
		m.promptInput = ""
	case "t":
		if c := m.selectedCard(); c != nil {
			m.beginTypePick(c.ID, c.Type)
		}

	case "d":
		m.markDone()
	case "p":
		m.parkCard()
	case "x":
		m.dropCard()
	case "c":
		if c := m.selectedCard(); c != nil && m.cardColumn(c) == "Review" {
			m.prompt = promptContinueHours
			m.promptInput = "2"
		}

	case "w":
		if !m.cfg.Features.WeeklyReview {
			m.setMessage(msgDim, "The weekly review page is switched off.")
			return m, nil
		}
		text, err := views.Weekly(m.dataDir, m.cfg, time.Now())
		if err == nil {
			m.overlay = text
			m.overlayScroll = 0
			m.mode = viewWeekly
		}
	case "D":
		text, err := views.Completed(m.dataDir, m.cfg)
		if err == nil {
			m.overlay = text
			m.overlayScroll = 0
			m.mode = viewCompleted
		}
	case "f":
		return m, m.beginBoardFileEdit()
	case "?":
		m.mode = viewHelp
	}
	return m, nil
}

func (m *Model) handleOverlayKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc", "q":
		m.mode = viewBoard
		return m, nil
	case "?":
		if m.mode == viewHelp {
			m.mode = viewBoard
		} else {
			m.mode = viewHelp
		}
		return m, nil
	case "w":
		if m.mode == viewWeekly {
			m.mode = viewBoard
			return m, nil
		}
	case "D":
		if m.mode == viewCompleted {
			m.mode = viewBoard
			return m, nil
		}
	case "j", "down":
		m.overlayScroll++
	case "k", "up":
		if m.overlayScroll > 0 {
			m.overlayScroll--
		}
	}
	return m, nil
}

func (m *Model) handlePromptKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.prompt == promptType {
		m.handleTypeKey(msg.String())
		return m, nil
	}
	switch msg.String() {
	case "esc":
		m.cancelPrompt()
		return m, nil
	case "enter":
		return m.submitPrompt()
	case "backspace":
		if len(m.promptInput) > 0 {
			m.promptInput = m.promptInput[:len(m.promptInput)-1]
		}
		return m, nil
	}
	switch msg.Type {
	case tea.KeyRunes:
		m.promptInput += string(msg.Runes)
	case tea.KeySpace:
		m.promptInput += " "
	}
	return m, nil
}

func (m *Model) beginTypePick(cardID, current string) {
	m.prompt = promptType
	m.typeCardID = cardID
	m.typePick = newTypePicker(m.cfg.CardTypes().List, current)
}

func (m *Model) handleTypeKey(key string) {
	done, cancel := m.typePick.handleKey(key)
	switch {
	case cancel:
		m.prompt = promptNone
		if m.typeCardID == "" {
			// Back to the title, text kept, rather than losing it.
			m.prompt = promptCapture
			m.promptInput = m.captureTitle
		}
		m.captureTitle = ""
		m.typeCardID = ""
	case done:
		m.prompt = promptNone
		typ := m.typePick.value()
		if m.typeCardID == "" {
			m.captureIdea(m.captureTitle, typ)
		} else if c, _ := m.board.FindCard(m.typeCardID); c != nil && c.Type != typ {
			c.Type = typ
			c.MarkDirty()
			m.writeBoard()
		}
		m.captureTitle = ""
		m.typeCardID = ""
	}
}

func (m *Model) cancelPrompt() {
	m.prompt = promptNone
	m.promptInput = ""
	m.pendingMoveCard = nil
	m.pendingMoveDest = ""
}

func (m *Model) submitPrompt() (tea.Model, tea.Cmd) {
	kind := m.prompt
	input := m.promptInput
	m.prompt = promptNone
	m.promptInput = ""

	switch kind {
	case promptCapture:
		if title := strings.TrimSpace(input); title != "" {
			m.captureTitle = title
			m.beginTypePick("", m.cfg.CardTypes().Default)
		}

	case promptAppetiteHours:
		// Blank or 0 means no limit: stored as appetite:0 so the card is
		// not asked again, while sessions still add to spent.
		hours := 0.0
		if input != "" {
			if v, err := strconv.ParseFloat(strings.TrimSpace(input), 64); err == nil && v > 0 {
				hours = v
			}
		}
		c := m.pendingMoveCard
		dest := m.pendingMoveDest
		m.pendingMoveCard = nil
		m.pendingMoveDest = ""
		if c != nil {
			c.AppetiteMin = rules.HoursFloatToMinutes(hours)
			c.HasAppetite = true
			c.MarkDirty()
			from := m.cardColumn(c)
			m.tryMoveTo(c, from, dest)
		}

	case promptContinueHours:
		hours := 2.0
		if input != "" {
			if v, err := strconv.ParseFloat(input, 64); err == nil {
				hours = v
			}
		}
		m.continueCard(hours)
	}
	return m, nil
}
