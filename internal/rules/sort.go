package rules

import "sort"

// Prioritized is the minimal interface rules.SortByPriority needs; it
// lets store.Card satisfy it without an import cycle.
type Prioritized interface {
	Priority() int // 0 = unset
}

// SortIndices returns a stable ordering of indices [0, n) sorted by
// priority ascending (p1 first), with unprioritized (0) last, ties
// keeping original order. It never mutates the input.
func SortIndices(priorities []int) []int {
	idx := make([]int, len(priorities))
	for i := range idx {
		idx[i] = i
	}
	sort.SliceStable(idx, func(a, b int) bool {
		pa, pb := priorities[idx[a]], priorities[idx[b]]
		ra, rb := rank(pa), rank(pb)
		return ra < rb
	})
	return idx
}

func rank(p int) int {
	if p == 0 {
		return 999
	}
	return p
}
