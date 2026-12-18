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
