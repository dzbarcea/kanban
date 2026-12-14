package rules

import "testing"

func TestMoveRightLeftFollowOrder(t *testing.T) {
	r := MoveRight("Inbox", true)
	if !r.OK || r.Dest != "Next" {
		t.Fatalf("Inbox -> %+v", r)
	}
	r = MoveRight("Review", true)
	if r.OK {
		t.Fatalf("Review is the end when visible, got %+v", r)
	}
	r = MoveRight("Active", false)
	if r.OK {
		t.Fatalf("Active is the end when Review hidden, got %+v", r)
	}
}

func TestSomedayMovement(t *testing.T) {
	r := MoveLeft("Someday", true)
	if !r.OK || r.Dest != "Inbox" {
		t.Fatalf("Someday H -> %+v, want Inbox", r)
	}
	r = MoveRight("Someday", true)
	if r.OK {
		t.Fatalf("Someday L should do nothing, got %+v", r)
	}
}

func TestCanEnterActiveGates(t *testing.T) {
	ok, _ := CanEnterActive(0, 0)
	if !ok {
		t.Fatal("no cap: should allow (no appetite means no limit)")
	}
	ok, _ = CanEnterActive(3, 3)
	if ok {
		t.Fatal("cap full: should refuse")
	}
	ok, _ = CanEnterActive(3, 2)
	if !ok {
		t.Fatal("cap not full: should allow")
	}
}

func TestCanDropAndDone(t *testing.T) {
	if !CanDrop("Inbox") || !CanDrop("Review") || !CanDrop("Someday") {
		t.Fatal("drop should be allowed from Inbox/Review/Someday")
	}
	if CanDrop("Next") || CanDrop("Active") {
		t.Fatal("drop should be refused from Next/Active")
	}
	if CanMarkDone("Inbox") {
		t.Fatal("done should be refused from Inbox")
	}
	if !CanMarkDone("Next") {
		t.Fatal("done should be allowed from Next")
	}
}

func TestNoLimitNeverOverruns(t *testing.T) {
	if IsOverrun(true, true, 600, 0) {
		t.Fatal("appetite 0 means no limit: should never overrun")
	}
	if IsOverrun(true, false, 600, 0) {
		t.Fatal("unset appetite: should never overrun")
	}
	if !IsOverrun(true, true, 120, 120) {
		t.Fatal("spent == appetite: should overrun")
	}
}
