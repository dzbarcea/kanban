// Package session manages the running session: session.json and its
// lifecycle, computed always from the wall clock against a stored start
// time, never from a running counter.
package session

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"kb/internal/store"
)

// State is the on-disk shape of <state>/session.json.
type State struct {
	ID          string    `json:"id"`
	Start       time.Time `json:"start"`
	AlertedWarn bool      `json:"alerted_warn"`
	AlertedOver bool      `json:"alerted_over"`
}

func path(stateDir string) string {
	return filepath.Join(stateDir, "session.json")
}

// Load reads the running session, if any. A missing file is not an
// error: it returns (nil, nil).
func Load(stateDir string) (*State, error) {
	b, err := os.ReadFile(path(stateDir))
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var s State
	if err := json.Unmarshal(b, &s); err != nil {
		return nil, err
	}
	return &s, nil
}

// Save writes the running session atomically.
func Save(stateDir string, s *State) error {
	if err := os.MkdirAll(stateDir, 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(stateDir, ".tmp-session-*")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)
	if _, err := tmp.Write(b); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpPath, path(stateDir))
}

// Clear deletes session.json (on stop).
func Clear(stateDir string) error {
	err := os.Remove(path(stateDir))
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

// ElapsedMinutes computes elapsed minutes from the wall clock, rounded to
// the nearest minute.
func ElapsedMinutes(s *State, now time.Time) int {
	d := now.Sub(s.Start)
	return int(d.Minutes() + 0.5)
}

// Start begins a session on card id: writes session.json and appends a
// start line to sessions.log.
func Start(dataDir, stateDir, id string, now time.Time) error {
	s := &State{ID: id, Start: now}
	if err := Save(stateDir, s); err != nil {
		return err
	}
	return store.LogStart(dataDir, id, now)
}

// StopResult carries what Stop computed, so the caller can apply it to
// the card and continue with next-up / overrun handling.
type StopResult struct {
	ID      string
	Minutes int
}

// Stop ends the running session: computes elapsed minutes against stopAt
// (normally now), appends a stop line, and clears session.json. It does
// not touch the card's spent tag; the caller applies Minutes to the card
// and rewrites board.md.
func Stop(dataDir, stateDir string, s *State, stopAt time.Time) (StopResult, error) {
	minutes := ElapsedMinutes(s, stopAt)
	if minutes < 0 {
		minutes = 0
	}
	if err := store.LogStop(dataDir, s.ID, stopAt, minutes); err != nil {
		return StopResult{}, err
	}
	if err := Clear(stateDir); err != nil {
		return StopResult{}, err
	}
	return StopResult{ID: s.ID, Minutes: minutes}, nil
}

// IsStale reports whether the running session has gone on longer than
// staleHours.
func IsStale(s *State, now time.Time, staleHours float64) bool {
	return now.Sub(s.Start).Hours() >= staleHours
}
