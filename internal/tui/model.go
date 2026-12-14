package tui

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"kb/internal/config"
	"kb/internal/session"
	"kb/internal/store"
)

type viewMode int

const (
	viewBoard viewMode = iota
	viewHelp
	viewCompleted
	viewWeekly
)

type msgKind int

const (
	msgNone msgKind = iota
	msgOK
	msgWarn
	msgInfo
	msgDim
)

type promptKind int

const (
	promptNone promptKind = iota
	promptCapture
	promptAppetiteHours
	promptContinueHours
	promptStopAt
	promptType
)

type editKind int

const (
	editNone editKind = iota
	editCardKind
	editNextUpKind
	editBoardFileKind
)

type pendingEdit struct {
	kind        editKind
	path        string
	cardID      string
	lastWritten string
}

// Model is the Bubble Tea model for the whole TUI.
type Model struct {
	cfg      config.Config
	dataDir  string
	stateDir string

	board    *store.Board
	boardErr error

	running *session.State

	cursorCol int // index into visibleCols()
	selID     string
	selCol    string

	mode          viewMode
	overlay       string // rendered text for completed/weekly overlays
	overlayScroll int

	message     string
	messageKind msgKind

	prompt      promptKind
	promptInput string

	// Type picker (promptType): typeCardID is the card being retyped, or
	// "" when choosing the type for a capture titled captureTitle.
	typePick     typePicker
	typeCardID   string
	captureTitle string

	pending *pendingEdit

	pendingMoveCard *store.Card
	pendingMoveDest string

	width, height int

	quitting bool
}

// New builds the initial model: loads config-derived paths, the board,
// and any running session.
func New(cfg config.Config) *Model {
	m := &Model{
		cfg:      cfg,
		dataDir:  cfg.EffectiveDataDir(),
		stateDir: cfg.StateDir(),
	}
	m.reload()
	if s, err := session.Load(m.stateDir); err == nil {
		m.running = s
	}
	m.selectDefault()
	return m
}

func (m *Model) reload() {
	b, err := store.ReadBoard(m.dataDir)
	m.board = b
	m.boardErr = err
	if err == nil && b != nil {
		// Write back any newly-assigned ids immediately.
		store.WriteBoard(m.dataDir, b)
	}
}

func (m *Model) selectDefault() {
	for _, name := range m.visibleCols() {
		col := m.board.Column(name)
		if col != nil && len(col.Cards) > 0 {
			sorted := m.sortedCards(name)
			m.selCol = name
			m.selID = sorted[0].ID
			return
		}
	}
	if len(m.visibleCols()) > 0 {
		m.selCol = m.visibleCols()[0]
	}
}

// Run starts the Bubble Tea program.
func Run(cfg config.Config) error {
	m := New(cfg)
	p := tea.NewProgram(m, tea.WithAltScreen())
	_, err := p.Run()
	return err
}

func (m *Model) Init() tea.Cmd {
	return tick()
}

func tick() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg { return tickMsg(t) })
}

type tickMsg time.Time

func (m *Model) setMessage(kind msgKind, text string) {
	m.messageKind = kind
	m.message = text
}
