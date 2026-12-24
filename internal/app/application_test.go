package app

import (
	"testing"

	"jumpossh/internal/secrets"
	"jumpossh/internal/transfer"
)

// A temp dir and the in-memory store: never the real settings or credential store.
func testApp(t *testing.T) (*App, *secrets.Memory) {
	t.Helper()
	st := secrets.NewMemory()
	return newApp(t.TempDir(), st), st
}

func server(name, host, pw string) ServerDTO {
	return ServerDTO{
		EndpointDTO: EndpointDTO{Host: host, User: "u", Port: 22, Password: pw, PasswordAction: pwSet},
		Name:        name,
	}
}

func TestSaveConfigPasswordActions(t *testing.T) {
	a, _ := testApp(t)
	if err := a.SaveConfig(EditableConfig{Servers: []ServerDTO{server("A", "a.example.com", "secret")}}); err != nil {
		t.Fatal(err)
	}
	ed, err := a.EditableConfig()
	if err != nil || len(ed.Servers) != 1 || !ed.Servers[0].HasPassword || ed.Servers[0].Password != "" {
		t.Fatalf("the editor must learn that a password exists, not what it is: %+v %v", ed, err)
	}
	id := ed.Servers[0].ID

	// "keep" leaves the password alone although the UI never saw it.
	ed.Servers[0].Name = "Renamed"
	if err := a.SaveConfig(ed); err != nil {
		t.Fatal(err)
	}
	if pw, _ := a.RevealPassword(id); pw != "secret" {
		t.Errorf("password after keep = %q", pw)
	}

	ed, _ = a.EditableConfig()
	ed.Servers[0].PasswordAction = pwSet
	ed.Servers[0].Password = "new"
	if err := a.SaveConfig(ed); err != nil {
		t.Fatal(err)
	}
	if pw, _ := a.RevealPassword(id); pw != "new" {
		t.Errorf("password after set = %q", pw)
	}

	ed, _ = a.EditableConfig()
	ed.Servers[0].PasswordAction = pwClear
	if err := a.SaveConfig(ed); err != nil {
		t.Fatal(err)
	}
	if pw, _ := a.RevealPassword(id); pw != "" {
		t.Errorf("password after clear = %q", pw)
	}
}

func TestOverviewHasNoPasswordsAndResolvesRoutes(t *testing.T) {
	a, _ := testApp(t)
	in := EditableConfig{
		Routes: []RouteDTO{{ID: "r1", Name: "Bastion", Hops: []EndpointDTO{{Host: "j.example.com", User: "ju", Port: 22, Password: "jp", PasswordAction: pwSet}}}},
		Groups: []GroupDTO{{ID: "g1", Name: "Prod", Route: "r1"}},
		Servers: []ServerDTO{
			func() ServerDTO {
				s := server("Web", "web.example.com", "pw")
				s.Group = "g1"
				s.Tags = []string{"web"}
				return s
			}(),
			func() ServerDTO {
				s := server("Direct", "d.example.com", "")
				s.Group = "g1"
				s.Route = "direct"
				return s
			}(),
		},
	}
	if err := a.SaveConfig(in); err != nil {
		t.Fatal(err)
	}
	ov := a.Servers()
	if ov.Error != "" || len(ov.Servers) != 2 || ov.Storage != "system" {
		t.Fatalf("%+v", ov)
	}
	if ov.Servers[0].RouteName != "Bastion" || ov.Servers[1].RouteName != "" || !ov.Servers[0].HasPassword {
		t.Errorf("%+v", ov.Servers)
	}
}

func TestSetFavorite(t *testing.T) {
	a, _ := testApp(t)
	_ = a.SaveConfig(EditableConfig{Servers: []ServerDTO{server("A", "a.example.com", "pw")}})
	id := a.Servers().Servers[0].ID
	if err := a.SetFavorite(id, true); err != nil {
		t.Fatal(err)
	}
	if !a.Servers().Servers[0].Favorite {
		t.Error("favourite not saved")
	}
	if pw, _ := a.RevealPassword(id); pw != "pw" {
		t.Error("toggling a favourite must not lose the password")
	}
	if err := a.SetFavorite("nope", true); err == nil {
		t.Error("unknown server accepted")
	}
}

func TestConnectUnknownServer(t *testing.T) {
	a, _ := testApp(t)
	if err := a.Connect("s1", "missing", 24, 80, false); err == nil {
		t.Error("expected an error for an unknown server")
	}
}

func TestImportApplyMergeAndReplace(t *testing.T) {
	a, st := testApp(t)
	if err := a.SaveConfig(EditableConfig{Servers: []ServerDTO{server("Keep", "keep.example.com", "old")}}); err != nil {
		t.Fatal(err)
	}
	data, err := transfer.Export(transfer.Bundle{
		Routes: []transfer.RouteItem{{Name: "J", Hops: []transfer.Item{{Host: "j.example.com", User: "ju", Port: 22, Password: "jp"}}}},
		Servers: []transfer.Item{
			{Name: "Keep", Host: "keep.example.com", User: "u", Port: 22},
			{Name: "New", Host: "new.example.com", User: "u", Port: 22, Password: "np", Route: "J"},
		},
	}, "pass phrase")
	if err != nil {
		t.Fatal(err)
	}

	if _, err := a.setImport(data); err != nil {
		t.Fatal(err)
	}
	if _, err := a.ImportApply("wrong", "merge"); err == nil {
		t.Fatal("wrong passphrase accepted")
	}
	res, err := a.ImportApply("pass phrase", "merge")
	if err != nil {
		t.Fatal(err)
	}
	if res.Added != 1 || res.Skipped != 1 || res.RoutesAdded != 1 || res.TotalServers != 2 {
		t.Errorf("merge result %+v", res)
	}
	if a.importData != nil {
		t.Error("pending import not cleared")
	}
	cfg, _ := a.cat.Load()
	if cfg.Servers[1].Password != "np" || cfg.Servers[0].Password != "old" {
		t.Errorf("passwords after merge: %+v", cfg.Servers)
	}

	if _, err := a.setImport(data); err != nil {
		t.Fatal(err)
	}
	before := len(st.Accounts())
	res, err = a.ImportApply("pass phrase", "replace")
	if err != nil || res.TotalServers != 2 {
		t.Fatalf("replace: %+v %v", res, err)
	}
	cfg, _ = a.cat.Load()
	if cfg.Servers[0].Password != "" {
		t.Errorf("replaced entry must not keep its old password, got %q", cfg.Servers[0].Password)
	}
	if after := len(st.Accounts()); after > before {
		t.Errorf("secrets leaked on replace: %d -> %d", before, after)
	}
}

func TestImportApplyWithoutPick(t *testing.T) {
	a, _ := testApp(t)
	if _, err := a.ImportApply("", "merge"); err == nil {
		t.Error("expected an error when no file was picked")
	}
}

func TestExportNeedsStrongPassphrase(t *testing.T) {
	a, _ := testApp(t)
	if _, err := a.Export(true, "short"); err == nil {
		t.Error("a 5 character passphrase must be refused on the Go side too")
	}
	if _, err := a.Export(true, ""); err == nil {
		t.Error("an empty passphrase must be refused")
	}
}

func TestServersReportsStorage(t *testing.T) {
	a, _ := testApp(t)
	if got := a.Servers().Storage; got != "system" {
		t.Errorf("storage = %q", got)
	}
	a.cat.Secrets = nil
	if got := a.Servers().Storage; got != "file" {
		t.Errorf("storage = %q", got)
	}
}

func TestDroppedFilesSayWhichWindowTheyCameFrom(t *testing.T) {
	a, _ := testApp(t)
	var events []string
	a.ui.EmitHook = func(name string, payload any) {
		if m, ok := payload.(map[string]any); ok {
			if w, ok := m["window"].(string); ok {
				name += ":" + w
			}
		}
		events = append(events, name)
	}
	a.filesDropped("w-2", []string{`C:\a.txt`}, nil)
	a.filesDropped("w-2", nil, nil)
	if len(events) != 1 || events[0] != "files:dropped:w-2" {
		t.Fatalf("events %v", events)
	}
}
