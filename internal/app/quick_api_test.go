package app

import (
	"strings"
	"testing"
)

func TestParseQuickSpec(t *testing.T) {
	ok := []struct {
		in, user, host string
		port           int
	}{
		{"root@10.0.0.5", "root", "10.0.0.5", 22},
		{"deploy@web.example.com:2222", "deploy", "web.example.com", 2222},
		{" me@host_1 ", "me", "host_1", 22},
		{"u@[fe80::1]:2200", "u", "fe80::1", 2200},
		{"u@[fe80::1]", "u", "fe80::1", 22},
		{"u@fe80::1", "u", "fe80::1", 22},
	}
	for _, c := range ok {
		user, host, port, err := parseQuickSpec(c.in)
		if err != nil || user != c.user || host != c.host || port != c.port {
			t.Errorf("%q -> %q %q %d %v", c.in, user, host, port, err)
		}
	}
	for _, bad := range []string{"", "u@", "u@host:0", "u@host:70000", "u@host:abc", "u@bad host", "u@ho/st", "-oProxyCommand=x@h"} {
		if _, _, _, err := parseQuickSpec(bad); err == nil {
			t.Errorf("%q must be refused", bad)
		}
	}
	// Without a user the current system user is taken (when it has a valid name).
	if user, _, _, err := parseQuickSpec("example.com"); err == nil && user == "" {
		t.Error("the default user is empty")
	}
}

func TestQuickConnectIsNotSaved(t *testing.T) {
	a, _ := testApp(t)
	v, err := a.QuickConnect("ops@srv.example.com:2200")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(v.ID, quickPrefix) || v.Name != "ops@srv.example.com:2200" || v.Port != 2200 {
		t.Fatalf("%+v", v)
	}
	if n := len(a.Servers().Servers); n != 0 {
		t.Errorf("a quick server must not appear in the saved list (%d)", n)
	}
	cfg, _ := a.cat.Load()
	if s, ok := a.serverByID(cfg, v.ID); !ok || s.Host != "srv.example.com" || s.User != "ops" {
		t.Errorf("a quick server must be found by its id: %+v %v", s, ok)
	}
	if err := a.Connect("s2", quickPrefix+"nope", 24, 80, false); err == nil {
		t.Error("an unknown quick id must be refused")
	}
}

func TestDiagnosticsHasNoSecrets(t *testing.T) {
	a, _ := testApp(t)
	if err := a.SaveConfig(EditableConfig{Servers: []ServerDTO{server("Web", "web.example.com", "TopSecret!")}}); err != nil {
		t.Fatal(err)
	}
	id := a.Servers().Servers[0].ID
	text := a.Diagnostics(id, "auth", "u@web.example.com:22", "ssh: unable to authenticate", nil)
	for _, want := range []string{"JumpoSSH", "u@web.example.com:22", "failure: auth", "unable to authenticate", "route: direct"} {
		if !strings.Contains(text, want) {
			t.Errorf("missing %q in\n%s", want, text)
		}
	}
	if strings.Contains(text, "TopSecret!") {
		t.Error("the report contains a password")
	}
}
