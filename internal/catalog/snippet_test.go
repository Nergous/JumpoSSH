package catalog

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"jumpossh/internal/transfer"
)

func snippetConfig(t *testing.T) *Config {
	t.Helper()
	cfg := emptyConfig()
	cfg.Groups = []Group{{ID: "g1", Name: "Web"}}
	cfg.Servers = []Server{
		{Endpoint: Endpoint{ID: "s1", Host: "a", User: "u", Port: 22}, Name: "alpha", Group: "g1"},
		{Endpoint: Endpoint{ID: "s2", Host: "b", User: "u", Port: 22}, Name: "beta"},
	}
	return cfg
}

func TestSnippetIsCleanedAndStored(t *testing.T) {
	c := &Catalog{Dir: t.TempDir()}
	var saved Snippet
	if err := c.Update(func(cfg *Config) (err error) {
		saved, err = cfg.SaveSnippet(Snippet{Name: "  Uptime ", Text: "uptime\r\nw\r\n\n", Tags: []string{" ops", "OPS", ""}, Run: true, Servers: []string{"x", "x", ""}})
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if saved.ID == "" || saved.Name != "Uptime" || saved.Text != "uptime\nw" || !reflect.DeepEqual(saved.Tags, []string{"ops"}) || !reflect.DeepEqual(saved.Servers, []string{"x"}) {
		t.Fatalf("saved %+v", saved)
	}
	cfg, err := c.Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Snippets) != 1 || !reflect.DeepEqual(cfg.Snippets[0], saved) {
		t.Fatalf("loaded %+v, want %+v", cfg.Snippets, saved)
	}

	saved.Text = "uptime -p"
	if err := c.Update(func(cfg *Config) error { _, err := cfg.SaveSnippet(saved); return err }); err != nil {
		t.Fatal(err)
	}
	if err := c.Update(func(cfg *Config) error { cfg.DeleteSnippet("nothing"); return nil }); err != nil {
		t.Fatal(err)
	}
	if cfg, _ = c.Load(); len(cfg.Snippets) != 1 || cfg.Snippets[0].Text != "uptime -p" {
		t.Fatalf("after an edit: %+v", cfg.Snippets)
	}
	if err := c.Update(func(cfg *Config) error { cfg.DeleteSnippet(saved.ID); return nil }); err != nil {
		t.Fatal(err)
	}
	// An edit of a snippet that another window deleted must not bring it back under a new row unnoticed.
	if err := c.Update(func(cfg *Config) error { _, err := cfg.SaveSnippet(saved); return err }); err == nil {
		t.Fatal("a deleted snippet was saved")
	}
}

func TestBadSnippetsAreRefused(t *testing.T) {
	for name, s := range map[string]Snippet{
		"no name":            {Text: "ls"},
		"no text":            {Name: "x", Text: " \n"},
		"an escape sequence": {Name: "x", Text: "ls\x1b[A"},
		"Ctrl+C":             {Name: "x", Text: "\x03ls"},
		"too long":           {Name: "x", Text: strings.Repeat("a", maxSnippetText+1)},
		"a comma in a tag":   {Name: "x", Text: "ls", Tags: []string{"a,b"}},
	} {
		if _, err := emptyConfig().SaveSnippet(s); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	if _, err := emptyConfig().SaveSnippet(Snippet{Name: "x", Text: "a\n\tb"}); err != nil {
		t.Errorf("a line break and a tab: %v", err)
	}
}

// A snippet made for one server must not be offered for all of them once that server is deleted.
func TestSnippetKeepsTheBindingToADeletedServer(t *testing.T) {
	c := &Catalog{Dir: t.TempDir()}
	cfg := snippetConfig(t)
	cfg.Snippets = []Snippet{{ID: "n1", Name: "x", Text: "ls", Servers: []string{"s1"}}}
	if err := c.Save(cfg); err != nil {
		t.Fatal(err)
	}
	if err := c.Update(func(cfg *Config) error { cfg.Servers = cfg.Servers[1:]; return nil }); err != nil {
		t.Fatal(err)
	}
	cfg, err := c.Load()
	if err != nil {
		t.Fatal(err)
	}
	if got := cfg.Snippets[0].Servers; !reflect.DeepEqual(got, []string{"s1"}) {
		t.Fatalf("bindings %v", got)
	}
	// Nor after an export and an import elsewhere.
	other := emptyConfig()
	other.Merge(cfg.ToBundle(false))
	if got := other.Snippets[0].Servers; len(got) != 1 {
		t.Fatalf("bindings after an import: %v", got)
	}
}

func TestSnippetsTravelWithExportAndImport(t *testing.T) {
	src := snippetConfig(t)
	src.Snippets = []Snippet{
		{ID: "n1", Name: "Logs", Text: "tail -f {{file}}", Tags: []string{"ops"}, Run: true, Confirm: true, Servers: []string{"s2"}, Groups: []string{"g1"}},
		{ID: "n2", Name: "Who", Text: "w"},
	}
	data, err := transfer.Export(src.ToBundle(false), "")
	if err != nil {
		t.Fatal(err)
	}
	b, err := transfer.Import(data, "")
	if err != nil {
		t.Fatal(err)
	}

	dst := emptyConfig()
	dst.Snippets = []Snippet{{ID: "o1", Name: "logs", Text: "something else"}, {ID: "o2", Name: "WHO", Text: "w"}}
	if res := dst.Merge(b); res.SnippetsAdded != 1 { // "Who" is there already
		t.Fatalf("added %d", res.SnippetsAdded)
	}
	got := dst.Snippets[2]
	if got.Name != "Logs (2)" || got.Text != "tail -f {{file}}" || !got.Run || !got.Confirm || !reflect.DeepEqual(got.Tags, []string{"ops"}) {
		t.Fatalf("imported %+v", got)
	}
	if sv, _ := dst.ServerByID(got.Servers[0]); sv.Name != "beta" {
		t.Errorf("bound to server %q", sv.Name)
	}
	if g, _ := dst.Group(got.Groups[0]); g.Name != "Web" {
		t.Errorf("bound to group %q", g.Name)
	}
	if err := dst.Validate(); err != nil {
		t.Error(err)
	}
	// The same file again: the copy that had to be renamed is recognized too.
	if res := dst.Merge(b); res.SnippetsAdded != 0 {
		t.Errorf("the second import added %d", res.SnippetsAdded)
	}
}

func TestReplaceTakesSnippetsOnlyFromAFileThatHasThem(t *testing.T) {
	cfg := snippetConfig(t)
	cfg.Snippets = []Snippet{{ID: "n1", Name: "x", Text: "ls", Servers: []string{"s1"}}}
	b := cfg.ToBundle(false)

	b.Snippets = nil // an SSH config, or a file of an older version
	if res := cfg.Replace(b); res.SnippetsAdded != 0 || len(cfg.Snippets) != 1 {
		t.Fatalf("result %+v, snippets %+v", res, cfg.Snippets)
	}
	// The servers are new rows now; the snippet found its own by name.
	if sv, _ := cfg.ServerByID(cfg.Snippets[0].Servers[0]); sv.Name != "alpha" {
		t.Fatalf("bound to %q", sv.Name)
	}

	b.Snippets = []transfer.SnippetItem{{Name: "y", Text: "w"}}
	if res := cfg.Replace(b); res.SnippetsAdded != 1 || len(cfg.Snippets) != 1 || cfg.Snippets[0].Name != "y" {
		t.Fatalf("result %+v, snippets %+v", res, cfg.Snippets)
	}
}

func TestImportRefusesHiddenKeysInASnippet(t *testing.T) {
	for _, text := range []string{"ls\x1b[A", "\x03", "", "\n"} {
		b := transfer.Bundle{Servers: []transfer.Item{}, Snippets: []transfer.SnippetItem{{Name: "x", Text: "ls"}}}
		data, err := transfer.Export(b, "")
		if err != nil {
			t.Fatal(err)
		}
		quoted := strings.NewReplacer("\x1b", `\u001b`, "\x03", `\u0003`, "\n", `\n`).Replace(text)
		bad := strings.Replace(string(data), `"text": "ls"`, `"text": "`+quoted+`"`, 1)
		if bad == string(data) {
			t.Fatal("the test did not change the file")
		}
		if _, err := transfer.Import([]byte(bad), ""); err == nil {
			t.Errorf("%q was imported", text)
		}
	}
}

func TestFileWithoutSnippetsIsUnchanged(t *testing.T) {
	c := &Catalog{Dir: t.TempDir()}
	if err := c.Save(snippetConfig(t)); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(c.Dir, ConfigFile))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "snippets") {
		t.Error("an empty list was written to the file")
	}
}
