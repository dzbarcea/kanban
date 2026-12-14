package tui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"kb/internal/config"
	"kb/internal/store"
)

// The capture popup behind `kb capture` (tmux Alt+a). It fits a two-line
// popup: the title prompt on the first line; after Enter, the type picker
// on the second. Esc in the picker goes back to the title.

type captureStage int

const (
	captureTitle captureStage = iota
	captureType
)

// CaptureModel is the Bubble Tea model for the capture popup.
type CaptureModel struct {
	cfg   config.Config
	st    Styles
	stage captureStage
	title string
	pick  typePicker
	width int
	err   error
}

func NewCapture(cfg config.Config) *CaptureModel {
	t := cfg.CardTypes()
	return &CaptureModel{cfg: cfg, st: NewStyles(Mocha), pick: newTypePicker(t.List, t.Default)}
}

// RunCapture runs the capture popup until it saves or is cancelled.
func RunCapture(cfg config.Config) error {
	m := NewCapture(cfg)
	if _, err := tea.NewProgram(m).Run(); err != nil {
		return err
	}
	return m.err
}

func (m *CaptureModel) Init() tea.Cmd { return nil }

func (m *CaptureModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
	case tea.KeyMsg:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
		if m.stage == captureType {
			done, cancel := m.pick.handleKey(msg.String())
			if cancel {
				m.stage = captureTitle
			} else if done {
				m.err = store.AddToInbox(m.cfg.EffectiveDataDir(), m.title, m.pick.value())
				return m, tea.Quit
			}
			return m, nil
		}
		switch msg.Type {
		case tea.KeyEsc:
			return m, tea.Quit
		case tea.KeyEnter:
			m.title = strings.TrimSpace(m.title)
			if m.title == "" {
				return m, tea.Quit
			}
			m.stage = captureType
		case tea.KeyBackspace:
			if r := []rune(m.title); len(r) > 0 {
				m.title = string(r[:len(r)-1])
			}
		case tea.KeyRunes:
			m.title += string(msg.Runes)
		case tea.KeySpace:
			m.title += " "
		}
	}
	return m, nil
}

func (m *CaptureModel) View() string {
	st := m.st
	line1 := st.Info.Render(" idea: ") + m.title
	if m.stage == captureTitle {
		line1 += st.Info.Reverse(true).Render(" ")
		return line1 + "\n" + st.Dim.Render(" enter: pick a type · esc: cancel")
	}
	return line1 + "\n" + m.pick.render(st, m.width-1)
}
