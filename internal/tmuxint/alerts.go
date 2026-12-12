package tmuxint

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// AlertKind distinguishes the two thresholds.
type AlertKind int

const (
	AlertNone AlertKind = iota
	AlertWarn
	AlertOver
)

// DetermineAlert decides which alert (if any) should fire now, given the
// current burn ratio and which alerts have already fired this session.
// If a session starts already past a threshold, the highest one fires
// once (over takes precedence over warn).
func DetermineAlert(ratio float64, warnAt, overAt float64, alertedWarn, alertedOver bool) AlertKind {
	if ratio >= overAt && !alertedOver {
		return AlertOver
	}
	if ratio >= warnAt && !alertedWarn {
		return AlertWarn
	}
	return AlertNone
}

// ListClients returns the names of attached tmux clients.
func ListClients() []string {
	out, err := exec.Command("tmux", "list-clients", "-F", "#{client_name}").Output()
	if err != nil {
		return nil
	}
	var names []string
	for _, l := range strings.Split(string(out), "\n") {
		l = strings.TrimSpace(l)
		if l != "" {
			names = append(names, l)
		}
	}
	return names
}

// Toast shows a message on one attached client via tmux display-message.
func Toast(client, message string) error {
	return exec.Command("tmux", "display-message", "-c", client, "-d", "8000", message).Run()
}

// RefreshClient refreshes the tmux status bar immediately.
func RefreshClient() {
	// Ignored outside tmux and on failure: best-effort only.
	exec.Command("tmux", "refresh-client", "-S").Run()
}

// AlertMessage builds the toast text for a warn/over alert.
func AlertMessage(kind AlertKind, title string, spentMin, appetiteMin int) string {
	spent := hoursOneDecimal(spentMin)
	appetite := hoursOneDecimal(appetiteMin)
	switch kind {
	case AlertOver:
		return fmt.Sprintf("kb: \"%s\" used its full appetite (%s of %s)", title, spent, appetite)
	case AlertWarn:
		return fmt.Sprintf("kb: \"%s\" is at 80%% of its appetite (%s of %s)", title, spent, appetite)
	default:
		return ""
	}
}

// Fire sends the toast to every attached client, and optionally a bell
// and a notify_command invocation.
func Fire(kind AlertKind, title string, spentMin, appetiteMin int, bell bool, notifyCommand string) {
	msg := AlertMessage(kind, title, spentMin, appetiteMin)
	if msg == "" {
		return
	}
	for _, c := range ListClients() {
		Toast(c, msg)
	}
	if bell {
		os.Stderr.WriteString("\a")
	}
	if notifyCommand != "" {
		exec.Command(notifyCommand, msg).Run()
	}
}
