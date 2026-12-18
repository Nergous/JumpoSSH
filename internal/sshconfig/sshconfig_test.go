package sshconfig

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"jumpossh/internal/transfer"
)

func opts(t *testing.T) Options {
	t.Helper()
	home := t.TempDir()
	return Options{Home: home, SSHDir: filepath.Join(home, ".ssh"), User: "me"}
}

func server(t *testing.T, r Result, name string) transfer.Item {
	t.Helper()
	for _, s := range r.Bundle.Servers {
		if s.Name == name {
			return s
		}
	}
	t.Fatalf("server %q not found in %+v", name, r.Bundle.Servers)
	return transfer.Item{}
}

func route(t *testing.T, r Result, name string) transfer.RouteItem {
	t.Helper()
	for _, x := range r.Bundle.Routes {
		if x.Name == name {
			return x
		}
	}
	t.Fatalf("route %q not found in %+v", name, r.Bundle.Routes)
	return transfer.RouteItem{}
}

func parse(t *testing.T, text string, o Options) Result {
	t.Helper()
	r, err := Parse([]byte(text), o)
	if err != nil {
		t.Fatal(err)
	}
	// Whatever is produced must be acceptable to the importer.
	if _, err := transfer.Export(r.Bundle, ""); err != nil {
		t.Fatalf("export: %v", err)
	}
	data, _ := transfer.Export(r.Bundle, "")
	if _, err := transfer.Import(data, ""); err != nil {
		t.Fatalf("import: %v", err)
	}
	return r
}

func TestBasicHostsAndDefaults(t *testing.T) {
	o := opts(t)
	r := parse(t, `
# comment
Host web
    HostName web.example.com
    User deploy
    Port 2222
    IdentityFile ~/.ssh/id_web

HOST db
  hostname=10.0.0.5
  PORT = 2200

Host nohost
Host *.wild !skip
    User wildcard
Host *
    User fallback
    Port 2022
`, o)
	if r.Hosts != 3 || r.Servers != 3 || r.Skipped != 0 {
		t.Fatalf("%+v", r)
	}
	web := server(t, r, "web")
	if web.Host != "web.example.com" || web.User != "deploy" || web.Port != 2222 || web.Auth != "key" ||
		web.KeyPath != filepath.Join(o.Home, ".ssh", "id_web") || web.Route != "direct" {
		t.Errorf("web %+v", web)
	}
	db := server(t, r, "db")
	if db.Host != "10.0.0.5" || db.Port != 2200 || db.User != "fallback" || db.Auth != "" {
		t.Errorf("db %+v (Host * must supply the user)", db)
	}
	nh := server(t, r, "nohost")
	if nh.Host != "nohost" || nh.User != "fallback" || nh.Port != 2022 {
		t.Errorf("nohost %+v", nh)
	}
}

func TestFirstMatchWinsAndDefaultUser(t *testing.T) {
	r := parse(t, `
Host a
    User first
Host *
    User second
    HostName ignored-for-a.example.com
Host b
    User late
`, opts(t))
	if a := server(t, r, "a"); a.User != "first" || a.Host != "ignored-for-a.example.com" {
		t.Errorf("a %+v", a)
	}
	// b is matched by "Host *" before its own block: the earlier value wins, as in OpenSSH.
	if b := server(t, r, "b"); b.User != "second" {
		t.Errorf("b %+v", b)
	}
	r = parse(t, "Host x\n  HostName x.example.com\n", opts(t))
	if x := server(t, r, "x"); x.User != "me" || x.Port != 22 {
		t.Errorf("defaults %+v", x)
	}
}

func TestQuotesCommentsAndMultipleAliases(t *testing.T) {
	o := opts(t)
	r := parse(t, `
Host one two # trailing comment
    HostName "h.example.com" # another
    IdentityFile "~/with space/id"
`, o)
	if r.Hosts != 2 || server(t, r, "two").Host != "h.example.com" {
		t.Fatalf("%+v", r)
	}
	if kp := server(t, r, "one").KeyPath; kp != filepath.Join(o.Home, "with space", "id") {
		t.Errorf("quoted path %q", kp)
	}
}

func TestProxyJumpChains(t *testing.T) {
	r := parse(t, `
Host bastion
    HostName bastion.example.com
    User ops
    IdentityFile ~/.ssh/id_b
    ProxyJump none
Host inner
    HostName inner.example.com
    ProxyJump bastion
Host app1
    HostName 10.1.0.1
    ProxyJump bastion, inner
Host app2
    HostName 10.1.0.2
    ProxyJump bastion,inner
Host raw
    HostName raw.example.com
    ProxyJump jumper@jump.example.com:2201
Host v6
    HostName fe80::1
    ProxyJump [::1]:2222
Host direct
    HostName d.example.com
    ProxyJump none
Host *
    ProxyJump bastion
`, opts(t))
	// "bastion" and "direct" say "none"; everything else goes through "Host *" or its own jump.
	if s := server(t, r, "bastion"); s.Route != "direct" {
		t.Errorf("bastion %+v", s)
	}
	if s := server(t, r, "direct"); s.Route != "direct" {
		t.Errorf("direct %+v", s)
	}
	inner := route(t, r, "via bastion")
	if len(inner.Hops) != 1 || inner.Hops[0].Host != "bastion.example.com" || inner.Hops[0].User != "ops" || inner.Hops[0].Auth != "key" {
		t.Errorf("%+v", inner)
	}
	if server(t, r, "inner").Route != "via bastion" {
		t.Errorf("inner %+v", server(t, r, "inner"))
	}
	// inner itself has ProxyJump bastion, so a chain through it is bastion -> inner.
	chain := route(t, r, "via bastion, inner")
	if len(chain.Hops) != 2 || chain.Hops[0].Host != "bastion.example.com" || chain.Hops[1].Host != "inner.example.com" {
		t.Errorf("%+v", chain)
	}
	// Identical chains share one route.
	if server(t, r, "app1").Route != server(t, r, "app2").Route {
		t.Error("equal chains must share a route")
	}
	raw := route(t, r, server(t, r, "raw").Route)
	// "Host *" also gives the jump host itself a ProxyJump, so bastion comes first.
	if l := raw.Hops[len(raw.Hops)-1]; len(raw.Hops) != 2 || l.User != "jumper" || l.Host != "jump.example.com" || l.Port != 2201 {
		t.Errorf("raw %+v", raw)
	}
	v6 := route(t, r, server(t, r, "v6").Route)
	if l := v6.Hops[len(v6.Hops)-1]; l.Host != "::1" || l.Port != 2222 {
		t.Errorf("v6 %+v", v6)
	}
	// Names are unique.
	seen := map[string]bool{}
	for _, x := range r.Bundle.Routes {
		if seen[strings.ToLower(x.Name)] {
			t.Errorf("duplicate route name %q", x.Name)
		}
		seen[strings.ToLower(x.Name)] = true
	}
}

func TestProxyJumpLoopDoesNotHang(t *testing.T) {
	r := parse(t, `
Host a
    HostName a.example.com
    ProxyJump b
Host b
    HostName b.example.com
    ProxyJump a
`, opts(t))
	if r.Servers != 2 {
		t.Fatalf("%+v", r)
	}
}

func TestProxyCommandIsCountedNotImported(t *testing.T) {
	r := parse(t, `
Host viacmd
    HostName c.example.com
    ProxyCommand ssh -W %h:%p gw
Host plain
    HostName p.example.com
    ProxyCommand none
`, opts(t))
	if r.ProxyCommands != 1 || r.Warnings != 1 || r.Servers != 2 {
		t.Errorf("%+v", r)
	}
	if server(t, r, "viacmd").Route != "direct" {
		t.Error("a server with ProxyCommand is imported without a route")
	}
}

func TestInvalidEntriesAreSkippedAndCounted(t *testing.T) {
	r := parse(t, `
Host ok
    HostName ok.example.com
Host badport
    HostName h.example.com
    Port 99999
Host textport
    HostName h.example.com
    Port abc
Host badhost
    HostName http://x
Host baduser
    HostName h.example.com
    User "bad user!"
Host badjump
    HostName h.example.com
    ProxyJump a@b@:x
Host relkey
    HostName k.example.com
    IdentityFile relative/key
`, opts(t))
	if r.Hosts != 7 || r.Servers != 2 || r.Skipped != 5 || r.BadIdentities != 1 || r.Warnings != 6 {
		t.Errorf("%+v", r)
	}
	if k := server(t, r, "relkey"); k.KeyPath != "" || k.Auth != "" {
		t.Errorf("a relative identity must be dropped: %+v", k)
	}
}

func TestIncludeGlobAndDepthLimit(t *testing.T) {
	o := opts(t)
	dir := o.SSHDir
	if err := os.MkdirAll(filepath.Join(dir, "conf.d"), 0o700); err != nil {
		t.Fatal(err)
	}
	w := func(rel, body string) {
		if err := os.WriteFile(filepath.Join(dir, rel), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	w("conf.d/a.conf", "Host fromA\n  HostName a.example.com\n")
	w("conf.d/b.conf", "Host fromB\n  HostName b.example.com\n")
	w("conf.d/skip.txt", "Host nope\n  HostName n.example.com\n")
	w("config", "Include conf.d/*.conf\nInclude missing/*\nHost last\n  HostName l.example.com\n")

	r, err := ParseFile(filepath.Join(dir, "config"), o)
	if err != nil {
		t.Fatal(err)
	}
	if r.Hosts != 3 {
		t.Fatalf("%+v", r.Bundle.Servers)
	}
	server(t, r, "fromA")
	server(t, r, "fromB")

	// Depth: file i includes file i+1; the host behind more than five levels is not read.
	for i := 0; i < 8; i++ {
		body := "Host level" + string(rune('0'+i)) + "\n  HostName l" + string(rune('0'+i)) + ".example.com\n"
		if i < 7 {
			body += "Include chain" + string(rune('0'+i+1)) + "\n"
		}
		w("chain"+string(rune('0'+i)), body)
	}
	w("deep", "Include chain0\n")
	r, err = ParseFile(filepath.Join(dir, "deep"), o)
	if err != nil {
		t.Fatal(err)
	}
	if r.Hosts < 4 || r.Hosts > 6 {
		t.Errorf("depth limit not applied: %d hosts", r.Hosts)
	}

	// A file that includes itself terminates.
	w("self", "Host s\n  HostName s.example.com\nInclude self\n")
	if _, err := ParseFile(filepath.Join(dir, "self"), o); err != nil {
		t.Fatal(err)
	}
}

func TestMatchBlocksAreIgnored(t *testing.T) {
	r := parse(t, `
Match host foo
    User matched
Host foo
    HostName foo.example.com
`, opts(t))
	if r.IgnoredMatch != 1 || server(t, r, "foo").User != "me" {
		t.Errorf("%+v %+v", r, r.Bundle.Servers)
	}
}

func TestIdentityTokens(t *testing.T) {
	o := opts(t)
	r := parse(t, "Host t\n  HostName t.example.com\n  IdentityFile %d/.ssh/id_%h\n", o)
	if got := server(t, r, "t").KeyPath; got != filepath.Join(o.Home, ".ssh", "id_t.example.com") {
		t.Errorf("%q", got)
	}
	r = parse(t, "Host t\n  HostName t.example.com\n  IdentityFile %z\n", o)
	if r.BadIdentities != 1 {
		t.Errorf("%+v", r)
	}
}

func TestWildMatch(t *testing.T) {
	cases := []struct {
		pat, name string
		want      bool
	}{
		{"*", "anything", true}, {"web*", "web01", true}, {"web?", "web01", false}, {"*.example.com", "a.example.com", true},
		{"a*b*c", "aXXbYYc", true}, {"a*b*c", "aXXbYY", false}, {"WEB", "web", true}, {"", "", true}, {"", "x", false},
	}
	for _, c := range cases {
		if got := wildMatch(c.pat, c.name); got != c.want {
			t.Errorf("wildMatch(%q, %q) = %v", c.pat, c.name, got)
		}
	}
}

func TestEmptyAndGarbage(t *testing.T) {
	for _, text := range []string{"", "\n\n# only comments\n", "Host\n", "= = =\n", "Host a b c\n", "Include\n"} {
		if _, err := Parse([]byte(text), opts(t)); err != nil {
			t.Errorf("%q: %v", text, err)
		}
	}
}
