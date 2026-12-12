package rules

import "testing"

func TestParseDurationVariants(t *testing.T) {
	cases := map[string]int{
		"4.5h":  270,
		"4.5":   270,
		"270m":  270,
		"4h30m": 270,
		"4h":    240,
		"45m":   45,
		"90m":   90,
	}
	for in, want := range cases {
		got, err := ParseDuration(in)
		if err != nil {
			t.Fatalf("%s: %v", in, err)
		}
		if got != want {
			t.Errorf("ParseDuration(%q) = %d, want %d", in, got, want)
		}
	}
}

func TestFormatDurationCompact(t *testing.T) {
	cases := map[int]string{
		270: "4h30m",
		240: "4h",
		45:  "45m",
		0:   "0m",
	}
	for in, want := range cases {
		if got := FormatDurationCompact(in); got != want {
			t.Errorf("FormatDurationCompact(%d) = %q, want %q", in, got, want)
		}
	}
}

func TestSortIndicesPriority(t *testing.T) {
	// p1, p0(unset), p2, p1 -> expect order 0,3,2,1 (p1s first in file
	// order, then p2, then unset last)
	idx := SortIndices([]int{1, 0, 2, 1})
	want := []int{0, 3, 2, 1}
	if len(idx) != len(want) {
		t.Fatalf("got %v", idx)
	}
	for i := range want {
		if idx[i] != want[i] {
			t.Fatalf("SortIndices = %v, want %v", idx, want)
		}
	}
}
