package config

import "testing"

func TestTypesNormalize(t *testing.T) {
	ty := Types{List: []string{" Fix ", "fix", "bad type", "Chore"}, Default: "nope"}
	warn := ty.normalize()
	if len(ty.List) != 2 || ty.List[0] != "fix" || ty.List[1] != "chore" {
		t.Fatalf("list = %v", ty.List)
	}
	if ty.Default != "fix" || warn == "" {
		t.Fatalf("default = %q warn = %q", ty.Default, warn)
	}
	empty := Config{}.CardTypes()
	if len(empty.List) != len(DefaultTypes) || empty.Default != "idea" {
		t.Fatalf("baseline not applied: %+v", empty)
	}
}
