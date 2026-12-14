package tmuxint

import (
	"strings"
	"testing"
)

func TestFormatStatusShowsTimeLeft(t *testing.T) {
	in := StatusInput{
		HasSession: true, Title: "write docs", ElapsedMin: 25,
		AppetiteOn: true, HasAppetite: true,
		SpentPlusNow: 48, AppetiteMin: 120, WarnAt: 0.8, OverAt: 1.0,
	}
	if got := FormatStatus(in); !strings.Contains(got, "1:12 left") {
		t.Fatalf("want 1:12 left in %q", got)
	}
	in.SpentPlusNow = 138
	if got := FormatStatus(in); !strings.Contains(got, "0:18 over") {
		t.Fatalf("want 0:18 over in %q", got)
	}
}
