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

func TestTypeIcons(t *testing.T) {
	ty := Config{}.CardTypes()
	if ty.Icon("fix") != "" || ty.Icon("unknown") != "" {
		t.Fatalf("default icons wrong: %q %q", ty.Icon("fix"), ty.Icon("unknown"))
	}
	off := false
	c := Config{Types: Types{ShowIcons: &off}}
	if c.CardTypes().Icon("fix") != "" {
		t.Fatal("show_icons = false should hide icons")
	}
	c = Config{Types: Types{Icons: map[string]string{"Fix": "F", "idea": ""}}}
	if c.CardTypes().Icon("fix") != "F" || c.CardTypes().Icon("idea") != "" {
		t.Fatal("icon overrides not applied")
	}
}
