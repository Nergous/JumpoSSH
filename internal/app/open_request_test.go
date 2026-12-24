package app

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"jumpossh/internal/catalog"
)

func TestParseConnectLink(t *testing.T) {
	good := map[string]string{
		"jumpossh://connect/web01":              "web01",
		"JumpoSSH://Connect/web01/":             "web01",
		"jumpossh://connect/My%20Server":        "My Server",
		"jumpossh://connect/%D0%B2%D0%B5%D0%B1": "веб",
	}
	for in, want := range good {
		if got, ok := parseConnectLink(in); !ok || got != want {
			t.Errorf("%q -> %q %v, want %q", in, got, ok, want)
		}
	}
	for _, bad := range []string{"", "web01", "https://connect/web01", "jumpossh://other/web01", "jumpossh://connect/", "jumpossh://connect/a/b", "--flag", `C:\x.exe`} {
		if got, ok := parseConnectLink(bad); ok {
			t.Errorf("%q must be refused, got %q", bad, got)
		}
	}
}

func TestOpenRequestsResolveSavedServersOnly(t *testing.T) {
	a, _ := testApp(t)
	if err := a.SaveConfig(EditableConfig{Servers: []ServerDTO{server("Web", "w.example.com", ""), server("db", "d.example.com", ""), server("DB", "d2.example.com", "")}}); err != nil {
		t.Fatal(err)
	}
	ov := a.Servers()
	var webID string
	for _, s := range ov.Servers {
		if s.Name == "Web" {
			webID = s.ID
		}
	}
	got := a.openRequests([]string{"--flag", "jumpossh://connect/web", "jumpossh://connect/" + webID, "jumpossh://connect/db", "jumpossh://connect/unknown"})
	if !reflect.DeepEqual(got, []string{webID, webID}) {
		t.Errorf("got %v (an ambiguous or unknown name must be ignored)", got)
	}
}

func TestOpenQueueWaitsForTheFrontend(t *testing.T) {
	a, _ := testApp(t)
	var sent []string
	a.ui.EmitHook = func(name string, payload any) {
		if m, ok := payload.(map[string]string); ok && name == "app:connect" {
			sent = append(sent, m["id"])
		}
	}
	a.queueOpen([]string{"a", "b"})
	if len(sent) != 0 {
		t.Fatalf("sent before the frontend was ready: %v", sent)
	}
	a.flushOpen()
	a.queueOpen([]string{"c"})
	if !reflect.DeepEqual(sent, []string{"a", "b", "c"}) {
		t.Errorf("sent %v", sent)
	}
	a.flushOpen() // a language change calls it again: nothing is repeated
	if len(sent) != 3 {
		t.Errorf("repeated: %v", sent)
	}
}

func TestPickConfigDir(t *testing.T) {
	root := t.TempDir()
	appDir := filepath.Join(root, "app")
	userBase := filepath.Join(root, "cfg")
	userDir := filepath.Join(userBase, "jumpossh")
	for _, d := range []string{appDir, userDir} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	exe := func() (string, error) { return filepath.Join(appDir, "JumpoSSH.exe"), nil }
	base := func() (string, error) { return userBase, nil }
	write := func(p string) {
		if err := os.WriteFile(p, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	if got := pickConfigDir(exe, base); got != userDir {
		t.Errorf("plain install: %q", got)
	}
	write(filepath.Join(appDir, catalog.ServersFile))
	if got := pickConfigDir(exe, base); got != appDir {
		t.Errorf("a v1 servers.txt without user settings means portable: %q", got)
	}
	write(filepath.Join(userDir, catalog.ConfigFile))
	if got := pickConfigDir(exe, base); got != userDir {
		t.Errorf("a forgotten servers.txt must not win over the user's servers.json: %q", got)
	}
	write(filepath.Join(appDir, catalog.ConfigFile))
	if got := pickConfigDir(exe, base); got != appDir {
		t.Errorf("servers.json next to the program is portable mode: %q", got)
	}
}
