package app

import (
	"reflect"
	"testing"
)

// The tests use a temporary folder and in-memory secrets: nothing of a real installation is touched.

func twoServers(t *testing.T) (*App, string, string) {
	t.Helper()
	a, _ := testApp(t)
	err := a.SaveConfig(EditableConfig{
		Groups:  []GroupDTO{{ID: "g1", Name: "Prod"}},
		Servers: []ServerDTO{server("A", "a.example.com", "secret-a"), server("B", "b.example.com", "secret-b")},
	})
	if err != nil {
		t.Fatal(err)
	}
	ov := a.Servers()
	return a, ov.Servers[0].ID, ov.Servers[1].ID
}

func TestSetServerTags(t *testing.T) {
	a, id, other := twoServers(t)
	if err := a.SetServerTags(id, []string{" web ", "db", "WEB", ""}); err != nil {
		t.Fatal(err)
	}
	ov := a.Servers()
	if got := ov.Servers[0].Tags; !reflect.DeepEqual(got, []string{"web", "db"}) {
		t.Errorf("tags %v, want [web db] (trimmed, duplicates dropped)", got)
	}
	if len(ov.Servers[1].Tags) != 0 {
		t.Errorf("another server got tags: %v", ov.Servers[1].Tags)
	}
	if err := a.SetServerTags(id, nil); err != nil || len(a.Servers().Servers[0].Tags) != 0 {
		t.Errorf("tags are not cleared: %v", err)
	}
	if err := a.SetServerTags("nope", []string{"x"}); err == nil {
		t.Error("an unknown server must be refused")
	}
	if pw, _ := a.RevealPassword(other); pw != "secret-b" {
		t.Errorf("password of another server changed: %q", pw)
	}
}

func TestSetServerGroup(t *testing.T) {
	a, id, _ := twoServers(t)
	if err := a.SetServerGroup(id, "g1"); err != nil {
		t.Fatal(err)
	}
	if got := a.Servers().Servers[0].Group; got != "g1" {
		t.Errorf("group %q, want g1", got)
	}
	if err := a.SetServerGroup(id, "no-such-group"); err == nil {
		t.Error("an unknown group must be refused")
	}
	if got := a.Servers().Servers[0].Group; got != "g1" {
		t.Errorf("a refused change altered the group: %q", got)
	}
	if err := a.SetServerGroup(id, ""); err != nil || a.Servers().Servers[0].Group != "" {
		t.Errorf("the group is not cleared: %v", err)
	}
}

func TestDeleteServerRemovesItsPassword(t *testing.T) {
	a, st := testApp(t)
	if err := a.SaveConfig(EditableConfig{Servers: []ServerDTO{server("A", "a.example.com", "secret-a"), server("B", "b.example.com", "secret-b")}}); err != nil {
		t.Fatal(err)
	}
	ov := a.Servers()
	gone, kept := ov.Servers[0].ID, ov.Servers[1].ID
	before := len(st.Accounts())

	if err := a.DeleteServer(gone); err != nil {
		t.Fatal(err)
	}
	ov = a.Servers()
	if len(ov.Servers) != 1 || ov.Servers[0].ID != kept {
		t.Fatalf("wrong servers left: %+v", ov.Servers)
	}
	if after := len(st.Accounts()); after != before-1 {
		t.Errorf("the saved password of the deleted server stayed in the store (%d -> %d accounts)", before, after)
	}
	if pw, _ := a.RevealPassword(kept); pw != "secret-b" {
		t.Errorf("the other password was damaged: %q", pw)
	}
	if err := a.DeleteServer(gone); err == nil {
		t.Error("deleting a server twice must report it")
	}
}

func TestSetServerColor(t *testing.T) {
	a, id, _ := twoServers(t)
	if err := a.SetServerColor(id, "red"); err != nil {
		t.Fatal(err)
	}
	if got := a.Servers().Servers[0].Color; got != "red" {
		t.Errorf("color %q, want red", got)
	}
	if err := a.SetServerColor(id, "magenta"); err == nil {
		t.Error("an unknown color must be refused")
	}
	if got := a.Servers().Servers[0].Color; got != "red" {
		t.Errorf("a refused change altered the color: %q", got)
	}
	if err := a.SetServerColor(id, ""); err != nil || a.Servers().Servers[0].Color != "" {
		t.Errorf("the color is not cleared: %v", err)
	}
	if err := a.SetServerColor("no-such-server", "red"); err == nil {
		t.Error("an unknown server must be refused")
	}
}

// The sidebar gets the color and the production mark already resolved; the editor gets what each row
// has of its own, and saving it back changes nothing.
func TestOverviewResolvesIdentityAndTheEditorKeepsItsParts(t *testing.T) {
	a, _ := testApp(t)
	own := server("Own", "own.example.com", "")
	own.Group, own.Color = "g1", "purple"
	inherits := server("Inherits", "in.example.com", "")
	inherits.Group = "g1"
	tagged := server("Tagged", "tag.example.com", "")
	tagged.Tags, tagged.Production = []string{"DB"}, true
	plain := server("Plain", "plain.example.com", "")
	in := EditableConfig{
		Groups:    []GroupDTO{{ID: "g1", Name: "Prod", Color: "red", Production: true}},
		Servers:   []ServerDTO{own, inherits, tagged, plain},
		TagColors: map[string]string{"db": "blue"},
	}
	if err := a.SaveConfig(in); err != nil {
		t.Fatal(err)
	}

	ov := a.Servers()
	want := []struct {
		color      string
		production bool
	}{{"purple", true}, {"red", true}, {"blue", true}, {"", false}}
	for i, w := range want {
		if s := ov.Servers[i]; s.Color != w.color || s.Production != w.production {
			t.Errorf("%s: %q production=%v, want %q production=%v", s.Name, s.Color, s.Production, w.color, w.production)
		}
	}
	if g := ov.Groups[0]; g.Color != "red" || !g.Production {
		t.Errorf("group view: %+v", g)
	}
	if ov.TagColors["db"] != "blue" {
		t.Errorf("tag colors: %v", ov.TagColors)
	}

	ed, err := a.EditableConfig()
	if err != nil {
		t.Fatal(err)
	}
	if ed.Servers[0].Color != "purple" || ed.Servers[1].Color != "" || ed.Servers[1].Production || !ed.Servers[2].Production {
		t.Errorf("the editor must get the rows' own settings, not the resolved ones: %+v", ed.Servers)
	}
	if ed.Groups[0].Color != "red" || !ed.Groups[0].Production || ed.TagColors["db"] != "blue" {
		t.Errorf("groups %+v, tag colors %v", ed.Groups, ed.TagColors)
	}
	if err := a.SaveConfig(ed); err != nil {
		t.Fatal(err)
	}
	after := a.Servers()
	for i := range ov.Servers {
		if after.Servers[i].Color != ov.Servers[i].Color || after.Servers[i].Production != ov.Servers[i].Production {
			t.Errorf("saving the editor unchanged altered %s", ov.Servers[i].Name)
		}
	}

	// A tag the editor no longer sends has no color afterwards.
	ed, _ = a.EditableConfig()
	ed.TagColors = map[string]string{}
	if err := a.SaveConfig(ed); err != nil {
		t.Fatal(err)
	}
	if got := a.Servers().Servers[2].Color; got != "" {
		t.Errorf("the color of a tag stayed after the editor removed it: %q", got)
	}
}

func TestSetTagColor(t *testing.T) {
	a, id, other := twoServers(t)
	if err := a.SetServerTags(id, []string{"DB"}); err != nil {
		t.Fatal(err)
	}
	if err := a.SetTagColor(" Db ", "teal"); err != nil {
		t.Fatal(err)
	}
	ov := a.Servers()
	if ov.Servers[0].Color != "teal" || ov.Servers[1].Color != "" || ov.TagColors["db"] != "teal" {
		t.Errorf("colors %q %q, tag colors %v", ov.Servers[0].Color, ov.Servers[1].Color, ov.TagColors)
	}
	if err := a.SetTagColor("db", "magenta"); err == nil {
		t.Error("an unknown color must be refused")
	}
	if err := a.SetTagColor("no-such-tag", "red"); err != nil {
		t.Errorf("coloring a tag no server has: %v", err)
	}
	if got := a.Servers().TagColors; len(got) != 1 || got["db"] != "teal" {
		t.Errorf("a refused change altered the tag colors: %v", got)
	}
	// The server's own color wins over the tag's.
	if err := a.SetServerColor(id, "pink"); err != nil || a.Servers().Servers[0].Color != "pink" {
		t.Errorf("own color: %v", err)
	}
	// An editor that knows nothing of tag colors (null) leaves them alone.
	ed, err := a.EditableConfig()
	if err != nil {
		t.Fatal(err)
	}
	ed.TagColors = nil
	if err := a.SaveConfig(ed); err != nil {
		t.Fatal(err)
	}
	if got := a.Servers().TagColors["db"]; got != "teal" {
		t.Errorf("a save without tag colors removed them: %q", got)
	}
	if err := a.SetTagColor("DB", ""); err != nil || len(a.Servers().TagColors) != 0 {
		t.Errorf("the color of the tag is not removed: %v", err)
	}
	_ = other
}

// The editor deletes a server by leaving it out; the last one too.
func TestEditorDeletesServers(t *testing.T) {
	a, _ := testApp(t)
	if err := a.SaveConfig(EditableConfig{Servers: []ServerDTO{server("A", "a.example.com", "secret-a"), server("B", "b.example.com", "secret-b")}}); err != nil {
		t.Fatal(err)
	}
	for left := 1; left >= 0; left-- {
		ed, err := a.EditableConfig()
		if err != nil {
			t.Fatal(err)
		}
		gone := ed.Servers[0].ID
		ed.Servers = ed.Servers[1:]
		if err := a.SaveConfig(ed); err != nil {
			t.Fatal(err)
		}
		if ed, err = a.EditableConfig(); err != nil || len(ed.Servers) != left {
			t.Fatalf("%d servers left, want %d (%v)", len(ed.Servers), left, err)
		}
		if pw, _ := a.RevealPassword(gone); pw != "" {
			t.Errorf("the password of a deleted server is still there: %q", pw)
		}
	}
}
