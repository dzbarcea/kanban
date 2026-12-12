package store

import (
	"os"
	"testing"
)

func TestRoundTripByteIdentical(t *testing.T) {
	content, err := os.ReadFile("../../testdata/board_basic.md")
	if err != nil {
		t.Fatal(err)
	}
	b, err := ParseBoard(string(content))
	if err != nil {
		t.Fatal(err)
	}
	out := b.Serialize()
	if out != string(content) {
		t.Fatalf("round trip mismatch:\n--- got ---\n%s\n--- want ---\n%s", out, string(content))
	}
}

func TestEditOneCardRewritesOnlyThatCard(t *testing.T) {
	content, err := os.ReadFile("../../testdata/board_basic.md")
	if err != nil {
		t.Fatal(err)
	}
	b, err := ParseBoard(string(content))
	if err != nil {
		t.Fatal(err)
	}
	c, _ := b.FindCard("a81bc")
	if c == nil {
		t.Fatal("card a81bc not found")
	}
	c.P = 2
	c.MarkDirty()
	out := b.Serialize()

	b2, err := ParseBoard(out)
	if err != nil {
		t.Fatal(err)
	}
	other, _ := b2.FindCard("q92dd")
	if other == nil || other.SpentMin != 8*60+30 {
		t.Fatalf("untouched card q92dd changed: %+v", other)
	}
	changed, _ := b2.FindCard("a81bc")
	if changed.P != 2 {
		t.Fatalf("edited card not updated: %+v", changed)
	}
}

func TestTitleWithColonParsesTagsCorrectly(t *testing.T) {
	title, tags := parseTitleAndTags("fix: retry logic p:1")
	if title != "fix: retry logic" {
		t.Fatalf("title = %q, want %q", title, "fix: retry logic")
	}
	if tags["p"] != "1" {
		t.Fatalf("tags[p] = %q, want 1", tags["p"])
	}
}

func TestUnknownTagStopsParsing(t *testing.T) {
	title, tags := parseTitleAndTags("some title foo:bar p:1")
	// "foo" is not a known key, so parsing stops there; "p:1" was
	// consumed before we hit "foo:bar" since we scan right to left.
	if _, ok := tags["foo"]; ok {
		t.Fatalf("unexpected tag foo parsed: %+v", tags)
	}
	if title != "some title foo:bar" {
		t.Fatalf("title = %q", title)
	}
}

func TestDurationRoundTrips(t *testing.T) {
	cases := []string{"4.5h", "4.5", "270m", "4h30m"}
	for _, c := range cases {
		card := &Card{Title: "x"}
		if err := applyTags(card, map[string]string{"spent": c}); err != nil {
			t.Fatalf("%s: %v", c, err)
		}
		if card.SpentMin != 270 {
			t.Errorf("%s -> %d minutes, want 270", c, card.SpentMin)
		}
	}
	c := &Card{SpentMin: 270}
	if got := tagString(c); got != "spent:4h30m" {
		t.Errorf("format = %q, want spent:4h30m", got)
	}
}

func TestCardGetsIDOnFirstLoad(t *testing.T) {
	content := "## Inbox\n- [ ] no id yet\n"
	b, err := ParseBoard(content)
	if err != nil {
		t.Fatal(err)
	}
	cards := b.AllCards()
	if len(cards) != 1 || cards[0].ID == "" {
		t.Fatalf("expected an id to be assigned, got %+v", cards)
	}
	id1 := cards[0].ID

	out := b.Serialize()
	b2, err := ParseBoard(out)
	if err != nil {
		t.Fatal(err)
	}
	if b2.AllCards()[0].ID != id1 {
		t.Fatalf("id changed across reload: %s != %s", b2.AllCards()[0].ID, id1)
	}
}
