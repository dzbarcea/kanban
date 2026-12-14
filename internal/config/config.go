// Package config loads kb's configuration from ~/.config/kb/config.toml
// (or $XDG_CONFIG_HOME/kb/config.toml), applying defaults and the
// --profile / KB_PROFILE override.
package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"
)

type Features struct {
	NextUp        bool `toml:"next_up"`
	Appetite      bool `toml:"appetite"`
	ActiveCap     int  `toml:"active_cap"`
	OverrunReview bool `toml:"overrun_review"`
	WeeklyReview  bool `toml:"weekly_review"`
}

type Alerts struct {
	WarnAt        float64 `toml:"warn_at"`
	OverAt        float64 `toml:"over_at"`
	Bell          bool    `toml:"bell"`
	NotifyCommand string  `toml:"notify_command"`
}

type Sessions struct {
	StaleHours float64 `toml:"stale_hours"`
}

type Review struct {
	StaleDays int `toml:"stale_days"`
}

// Types is the standard list of card types. Pickers offer exactly this
// list; Default is what capture preselects.
type Types struct {
	List    []string `toml:"list"`
	Default string   `toml:"default"`
	// ShowIcons turns the type icons on or off (default on). Icons
	// overrides or adds per-type icons; "" hides one type's icon.
	ShowIcons *bool             `toml:"show_icons"`
	Icons     map[string]string `toml:"icons"`
}

// DefaultIcons are Nerd Font (Font Awesome) glyphs for the baseline types.
var DefaultIcons = map[string]string{
	"idea":       "\uf0eb", // lightbulb
	"feature":    "\uf135", // rocket
	"fix":        "\uf188", // bug
	"chore":      "\uf0ad", // wrench
	"automation": "\uf085", // cogs
	"experiment": "\uf0c3", // flask
	"learning":   "\uf19d", // graduation cap
	"enabler":    "\uf09c", // unlock
	"doc":        "\uf040", // pencil
}

// IconsOn reports whether type icons are shown.
func (t Types) IconsOn() bool { return t.ShowIcons == nil || *t.ShowIcons }

// Icon returns the icon for a type, or "" if icons are off or the type
// has none.
func (t Types) Icon(name string) string {
	if !t.IconsOn() {
		return ""
	}
	if v, ok := t.Icons[name]; ok {
		return v
	}
	return DefaultIcons[name]
}

// DefaultTypes is the baseline list used when config.toml has no [types].
var DefaultTypes = []string{"idea", "feature", "fix", "chore", "automation", "experiment", "learning", "enabler", "doc"}

// Has reports whether t is one of the configured types.
func (t Types) Has(name string) bool {
	for _, n := range t.List {
		if n == name {
			return true
		}
	}
	return false
}

// normalize lowercases, trims and dedupes the list, falls back to the
// baseline when empty, and keeps Default inside the list. It returns a
// warning when the configured default had to be replaced.
func (t *Types) normalize() string {
	seen := map[string]bool{}
	var out []string
	for _, n := range t.List {
		n = strings.ToLower(strings.TrimSpace(n))
		if n == "" || strings.ContainsAny(n, " \t") || seen[n] {
			continue
		}
		seen[n] = true
		out = append(out, n)
	}
	if len(out) == 0 {
		out = append([]string{}, DefaultTypes...)
	}
	t.List = out
	if len(t.Icons) > 0 {
		icons := make(map[string]string, len(t.Icons))
		for k, v := range t.Icons {
			icons[strings.ToLower(strings.TrimSpace(k))] = strings.TrimSpace(v)
		}
		t.Icons = icons
	}
	t.Default = strings.ToLower(strings.TrimSpace(t.Default))
	if t.Default == "" {
		t.Default = out[0]
		if t.Has("idea") {
			t.Default = "idea"
		}
		return ""
	}
	if !t.Has(t.Default) {
		warn := fmt.Sprintf("[types] default %q is not in the list; using %q", t.Default, out[0])
		t.Default = out[0]
		return warn
	}
	return ""
}

type Config struct {
	Profile  string `toml:"profile"`
	DataDir  string `toml:"data_dir"`
	Editor   string `toml:"editor"`
	Theme    string `toml:"theme"`
	Features Features
	Alerts   Alerts
	Sessions Sessions
	Review   Review
	Types    Types

	// Path is where this config was loaded from (or would be written).
	Path string `toml:"-"`

	// ImpliedAppetite is true when overrun_review was on but appetite was
	// off in the file, so Load turned appetite on implicitly. kb doctor
	// warns once in this case.
	ImpliedAppetite bool `toml:"-"`

	// TypesWarning is set when [types] needed fixing up; kb doctor shows it.
	TypesWarning string `toml:"-"`
}

func defaults() Config {
	return Config{
		Profile: "work",
		Theme:   "catppuccin-mocha",
		Features: Features{
			ActiveCap: 0,
		},
		Alerts: Alerts{
			WarnAt: 0.8,
			OverAt: 1.0,
		},
		Sessions: Sessions{
			StaleHours: 4,
		},
		Review: Review{
			StaleDays: 14,
		},
	}
}

// ConfigPath resolves the config file location without reading it.
func ConfigPath() string {
	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		return filepath.Join(xdg, "kb", "config.toml")
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "kb", "config.toml")
}

// Load reads the config file (if present), applies defaults, then applies
// the profile override from flag/env, and finally resolves DataDir and
// StateDir.
func Load(profileOverride string) (Config, error) {
	cfg := defaults()
	path := ConfigPath()
	cfg.Path = path

	if b, err := os.ReadFile(path); err == nil {
		if _, err := toml.Decode(string(b), &cfg); err != nil {
			return cfg, fmt.Errorf("parsing %s: %w", path, err)
		}
	} else if !os.IsNotExist(err) {
		return cfg, fmt.Errorf("reading %s: %w", path, err)
	}

	if profileOverride != "" {
		cfg.Profile = profileOverride
	} else if env := os.Getenv("KB_PROFILE"); env != "" {
		cfg.Profile = env
	}

	if cfg.DataDir == "" {
		home, _ := os.UserHomeDir()
		cfg.DataDir = filepath.Join(home, "notes", cfg.Profile)
	}
	cfg.DataDir = expandHome(cfg.DataDir)

	cfg.TypesWarning = cfg.Types.normalize()

	// overrun_review implies appetite.
	if cfg.Features.OverrunReview && !cfg.Features.Appetite {
		cfg.Features.Appetite = true
		cfg.ImpliedAppetite = true
	}

	return cfg, nil
}

func expandHome(p string) string {
	if p == "~" || len(p) == 0 {
		home, _ := os.UserHomeDir()
		return home
	}
	if len(p) >= 2 && p[:2] == "~/" {
		home, _ := os.UserHomeDir()
		return filepath.Join(home, p[2:])
	}
	return p
}

// StateDir returns the directory for the running profile's runtime state
// (session.json, snapshots). Respects $KB_STATE_DIR for tests.
func (c Config) StateDir() string {
	if d := os.Getenv("KB_STATE_DIR"); d != "" {
		return d
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".local", "state", "kb", c.Profile)
}

// EffectiveDataDir allows tests to override the data directory via
// $KB_DATA_DIR without touching config.toml.
func (c Config) EffectiveDataDir() string {
	if d := os.Getenv("KB_DATA_DIR"); d != "" {
		return d
	}
	return c.DataDir
}

// CardTypes returns the normalized type list and default, falling back to
// the baseline for a Config that did not come from Load.
func (c Config) CardTypes() Types {
	t := c.Types
	t.normalize()
	return t
}
