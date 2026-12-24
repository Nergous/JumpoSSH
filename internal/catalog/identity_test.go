package catalog

import (
	"testing"

	"jumpossh/internal/transfer"
)

func identityConfig() *Config {
	cfg := emptyConfig()
	cfg.Groups = []Group{{ID: "prod", Name: "Prod", Color: "red", Production: true}, {ID: "lab", Name: "Lab"}}
	cfg.Settings.TagColors = map[string]string{"db": "blue", "web": "green"}
	return cfg
}

func TestIdentityOwnColorThenGroupThenTag(t *testing.T) {
	cfg := identityConfig()
	server := func(group, color string, production bool, tags ...string) Server {
		s := srv("S", "s.example.com", "")
		s.Group, s.Color, s.Production, s.Tags = group, color, production, tags
		return s
	}
	for _, c := range []struct {
		name       string
		s          Server
		color      string
		production bool
	}{
		{"nothing", server("", "", false), "", false},
		{"own color", server("prod", "purple", false, "db"), "purple", true},
		{"the group's color before a tag's", server("prod", "", false, "db"), "red", true},
		{"a tag's color in a group without one", server("lab", "", false, "DB"), "blue", false},
		{"the first tag that has a color", server("", "", false, "misc", "Web", "db"), "green", false},
		{"own production flag", server("lab", "", true), "", true},
		{"a group that is gone", server("deleted", "", false, "web"), "green", false},
	} {
		if color, production := cfg.Identity(c.s); color != c.color || production != c.production {
			t.Errorf("%s: %q production=%v, want %q production=%v", c.name, color, production, c.color, c.production)
		}
	}
}

func TestColorsAreNormalizedAndValidated(t *testing.T) {
	cfg := identityConfig()
	s := srv("A", "a.example.com", "")
	s.Color, s.Tags = " Red ", []string{"Db", "empty", "plain"}
	cfg.Servers = []Server{s}
	// "gone" is a tag no server has any more: its color could never be removed, so it is not kept.
	cfg.Settings.TagColors = map[string]string{" DB ": "Blue", "empty": "", "": "red", "gone": "green"}
	cfg.Normalize()
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
	if cfg.Servers[0].Color != "red" {
		t.Errorf("server color %q", cfg.Servers[0].Color)
	}
	if got := cfg.Settings.TagColors; len(got) != 1 || got["db"] != "blue" {
		t.Errorf("tag colors %v, want only db: blue", got)
	}

	for name, spoil := range map[string]func(c *Config){
		"server":    func(c *Config) { c.Servers[0].Color = "magenta" },
		"group":     func(c *Config) { c.Groups[0].Color = "#ff0000" },
		"tag color": func(c *Config) { c.Settings.TagColors = map[string]string{"db": "magenta"} },
	} {
		bad := cfg.Clone()
		spoil(bad)
		bad.Normalize()
		if err := bad.Validate(); err == nil {
			t.Errorf("%s: an invalid color setting was accepted", name)
		}
	}
}

func TestCloneCopiesTagColors(t *testing.T) {
	cfg := identityConfig()
	c := cfg.Clone()
	c.Settings.TagColors["db"] = "pink"
	if cfg.Settings.TagColors["db"] != "blue" {
		t.Error("the clone shares the tag colors with the original")
	}
}

func TestColorsTravelWithExportAndImport(t *testing.T) {
	cfg := identityConfig()
	s := srv("A", "a.example.com", "")
	s.Group, s.Color, s.Production, s.Tags = "prod", "orange", true, []string{"db", "web"}
	cfg.Servers = []Server{s}

	data, err := transfer.Export(cfg.ToBundle(false), "")
	if err != nil {
		t.Fatal(err)
	}
	in, err := transfer.Import(data, "")
	if err != nil {
		t.Fatal(err)
	}

	// Into an empty list: everything arrives.
	fresh := emptyConfig()
	fresh.Merge(in)
	fresh.Normalize()
	if err := fresh.Validate(); err != nil {
		t.Fatal(err)
	}
	if got := fresh.Servers[0]; got.Color != "orange" || !got.Production {
		t.Errorf("server: %+v", got)
	}
	if got := fresh.Groups[0]; got.Name != "Prod" || got.Color != "red" || !got.Production {
		t.Errorf("group: %+v", got)
	}
	if got := fresh.Settings.TagColors; got["db"] != "blue" || got["web"] != "green" {
		t.Errorf("tag colors: %v", got)
	}

	// Into a list that has its own: a group and a tag keep what they have here.
	own := emptyConfig()
	own.Groups = []Group{{ID: "p", Name: "prod", Color: "teal"}}
	own.Settings.TagColors = map[string]string{"db": "gray"}
	own.Merge(in)
	if got := own.Groups[0]; got.Color != "teal" || got.Production {
		t.Errorf("an existing group was changed by the import: %+v", got)
	}
	if got := own.Settings.TagColors; got["db"] != "gray" || got["web"] != "green" {
		t.Errorf("tag colors after a merge: %v", got)
	}

	// A replace takes the colors of the file.
	own.Replace(in)
	if got := own.Settings.TagColors; got["db"] != "blue" {
		t.Errorf("tag colors after a replace: %v", got)
	}
}

// A file of a newer version (or an edited one) may name a color this version does not have: the
// import must not fail over a decoration.
func TestImportDropsUnknownColors(t *testing.T) {
	b := transfer.Bundle{
		Groups:    []transfer.GroupItem{{Name: "G", Color: "ultraviolet"}},
		Servers:   []transfer.Item{{Name: "A", Host: "a.example.com", User: "u", Port: 22, Group: "G", Color: "Magenta", Tags: []string{"x", "y"}}},
		TagColors: map[string]string{"x": "infrared", "unused": "red", "y": " RED "},
	}
	cfg := emptyConfig()
	cfg.Merge(b)
	cfg.Normalize()
	if err := cfg.Validate(); err != nil {
		t.Fatalf("the list refuses the import: %v", err)
	}
	if cfg.Servers[0].Color != "" || cfg.Groups[0].Color != "" {
		t.Errorf("unknown colors were kept: %q %q", cfg.Servers[0].Color, cfg.Groups[0].Color)
	}
	if got := cfg.Settings.TagColors; len(got) != 1 || got["y"] != "red" {
		t.Errorf("tag colors %v, want only y: red", got)
	}
}
