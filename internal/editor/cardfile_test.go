package editor

import "testing"

func TestFormatAndParseCardFileRoundTrip(t *testing.T) {
	f := CardFields{
		Title: "migrate log triage to ripgrep", Type: "automation", P: "1",
		Due: "2026-12-18", Appetite: "6", Spent: "4.5",
		Description: "Replace the grep pipeline.",
		Next:        []string{"date-range filter", "port the 3rd filter"},
	}
	opts := FormatOpts{ShowAppetite: true, ShowNextUp: true}
	content := FormatCardFile(f, opts)

	got, errMsg := ParseCardFile(content, opts)
	if errMsg != "" {
		t.Fatalf("parse error: %s\ncontent:\n%s", errMsg, content)
	}
	if got.Title != f.Title || got.P != "1" || got.Due != f.Due {
		t.Fatalf("got %+v", got)
	}
	if len(got.Next) != 2 || got.Next[0] != "date-range filter" {
		t.Fatalf("next = %+v", got.Next)
	}
}

func TestParseCardFileValidation(t *testing.T) {
	opts := FormatOpts{ShowAppetite: true}
	_, errMsg := ParseCardFile("title: \ntype: x\np: \ndue: \nappetite: \nspent: 1\n---\n", opts)
	if errMsg == "" {
		t.Fatal("expected title-required error")
	}
}

func TestParseCardFileStripsErrorLine(t *testing.T) {
	opts := FormatOpts{}
	content := "# error: title is required\ntitle: fixed\ntype: x\np: \ndue: \nspent: 1\n---\n"
	got, errMsg := ParseCardFile(content, opts)
	if errMsg != "" {
		t.Fatalf("unexpected error: %s", errMsg)
	}
	if got.Title != "fixed" {
		t.Fatalf("title = %q", got.Title)
	}
}

func TestNextUpParseStripsMarkers(t *testing.T) {
	content := "- one\n* two\n- [ ] three\n\n"
	items := ParseNextUpFile(content)
	if len(items) != 3 || items[0] != "one" || items[1] != "two" || items[2] != "three" {
		t.Fatalf("items = %+v", items)
	}
}
