package rules

// IsOverrun reports whether a card in Active has used up its appetite. An
// appetite of 0 means no limit, so it never overruns.
func IsOverrun(appetiteOn bool, hasAppetite bool, spentMin, appetiteMin int) bool {
	if !appetiteOn || !hasAppetite || appetiteMin <= 0 {
		return false
	}
	return spentMin >= appetiteMin
}

// WithinEstimate reports whether a finished card's spent time stayed
// within 110% of its original estimate, for the completed-view stats.
func WithinEstimate(spentMin, originalMin int) bool {
	if originalMin <= 0 {
		return false
	}
	return float64(spentMin) <= float64(originalMin)*1.10
}
