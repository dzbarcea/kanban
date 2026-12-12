package rules

// mainOrder is the left-to-right order H/L move along: Review is skipped
// when hidden, by the caller passing reviewVisible.
var mainOrder = []string{"Inbox", "Next", "Active", "Review"}

func indexOf(order []string, name string) int {
	for i, n := range order {
		if n == name {
			return i
		}
	}
	return -1
}

func effectiveOrder(reviewVisible bool) []string {
	if reviewVisible {
		return mainOrder
	}
	out := make([]string, 0, len(mainOrder))
	for _, n := range mainOrder {
		if n != "Review" {
			out = append(out, n)
		}
	}
	return out
}

// MoveResult describes what L/H should do.
type MoveResult struct {
	Dest    string
	OK      bool
	Message string
}

// MoveRight computes the destination for pressing L on a card currently
// in `current`.
func MoveRight(current string, reviewVisible bool) MoveResult {
	if current == "Someday" {
		return MoveResult{OK: false}
	}
	order := effectiveOrder(reviewVisible)
	i := indexOf(order, current)
	if i == -1 || i == len(order)-1 {
		return MoveResult{OK: false, Message: "Already at the end."}
	}
	return MoveResult{Dest: order[i+1], OK: true}
}

// MoveLeft computes the destination for pressing H on a card currently in
// `current`.
func MoveLeft(current string, reviewVisible bool) MoveResult {
	if current == "Someday" {
		return MoveResult{Dest: "Inbox", OK: true}
	}
	order := effectiveOrder(reviewVisible)
	i := indexOf(order, current)
	if i <= 0 {
		return MoveResult{OK: false, Message: "Already at the start."}
	}
	return MoveResult{Dest: order[i-1], OK: true}
}

// CanEnterActive reports whether a card may enter Active, given whether
// the appetite feature is on and whether the card has an appetite set,
// and the Active cap (0 = no cap) and current Active count.
func CanEnterActive(appetiteOn, hasAppetite bool, cap, activeCount int) (ok bool, message string) {
	if appetiteOn && !hasAppetite {
		return false, "Set an appetite before starting this."
	}
	if cap > 0 && activeCount >= cap {
		return false, "Active is full. Park or finish something first."
	}
	return true, ""
}

// NeedsAppetitePrompt reports whether entering Next requires prompting for
// an appetite value first (appetite feature on, card has none yet).
func NeedsAppetitePrompt(appetiteOn, hasAppetite bool) bool {
	return appetiteOn && !hasAppetite
}

// CanDrop reports whether `x` is allowed from the given column.
func CanDrop(column string) bool {
	switch column {
	case "Inbox", "Review", "Someday":
		return true
	default:
		return false
	}
}

// CanMarkDone reports whether `d` is allowed from the given column.
func CanMarkDone(column string) bool {
	return column != "Inbox"
}
