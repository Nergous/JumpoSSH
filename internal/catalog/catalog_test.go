package catalog

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"jumpossh/internal/secrets"
	"jumpossh/internal/transfer"
)

// All tests use a temp dir and the in-memory store: never the real files or credential store.

func newCat(t *testing.T, store secrets.Store) *Catalog {
	t.Helper()
	return &Catalog{Dir: t.TempDir(), Secrets: store}
}

func write(t *testing.T, c *Catalog, name, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(c.Dir, name), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, c *Catalog, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(c.Dir, name))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func srv(name, host, pw string) Server {
	return Server{Name: name, Endpoint: Endpoint{Host: host, User: "u", Port: 22, Password: pw}}
}

func TestLegacyFilesAreConverted(t *testing.T) {
	st := secrets.NewMemory()
	_ = st.Set("db-user@db.example.com:22", "from-old-store") // version 1.x kept it under the login
	c := newCat(t, st)
	write(t, c, ServersFile, "# comment\n\nWeb;web.example.com;admin;22;pa;ss\nDB;db.example.com;db-user;22\n#Hash;h.example.com;u;22\n")
	write(t, c, JumpsFile, "10.0.0.1;ju;2201;jpass\n")

	cfg, err := c.Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Servers) != 2 || cfg.Servers[0].Password != "pa;ss" || cfg.Servers[1].Password != "from-old-store" {
		t.Fatalf("servers: %+v", cfg.Servers)
	}
	if len(cfg.Routes) != 1 || cfg.Settings.DefaultRoute != cfg.Routes[0].ID || cfg.Routes[0].Hops[0].Password != "jpass" {
		t.Fatalf("jump hosts must become the default route: %+v %+v", cfg.Routes, cfg.Settings)
	}
	if body := read(t, c, ConfigFile); strings.Contains(body, "pa;ss") || strings.Contains(body, "jpass") || strings.Contains(body, "from-old-store") {
		t.Errorf("servers.json holds a password:\n%s", body)
	}
	for _, name := range []string{ServersFile, JumpsFile} {
		if _, err := os.Stat(filepath.Join(c.Dir, name)); err == nil {
			t.Errorf("%s was not retired", name)
		}
		if body := read(t, c, name+".migrated"); strings.Contains(body, "pa;ss") || strings.Contains(body, "jpass") {
			t.Errorf("%s.migrated keeps a password", name)
		}
	}
	for _, acc := range st.Accounts() {
		if !strings.HasPrefix(acc, "id:") {
			t.Errorf("legacy account %q left behind", acc)
		}
	}

	again, err := c.Load()
	if err != nil || again.Servers[0].Password != "pa;ss" || again.Servers[0].ID != cfg.Servers[0].ID {
		t.Fatalf("second load: %v %+v", err, again.Servers)
	}
}

func TestLegacyMigrationFallsBackToFileWhenStoreFails(t *testing.T) {
	st := secrets.NewMemory()
	st.Fail = errors.New("locked")
	c := newCat(t, st)
	write(t, c, ServersFile, "Web;web.example.com;admin;22;secret\n")

	cfg, err := c.Load()
	if err != nil || cfg.Servers[0].Password != "secret" {
		t.Fatalf("must still work from the file: %v %+v", err, cfg)
	}

	// The store comes back: the next start moves the password out of servers.json.
	st.Fail = nil
	c2 := &Catalog{Dir: c.Dir, Secrets: st}
	cfg, err = c2.Load()
	if err != nil || cfg.Servers[0].Password != "secret" {
		t.Fatalf("after recovery: %v %+v", err, cfg)
	}
	if strings.Contains(read(t, c2, ConfigFile), "secret") {
		t.Error("password still in servers.json after the store recovered")
	}
}

func TestSaveStoresPasswordsInStoreOnly(t *testing.T) {
	st := secrets.NewMemory()
	c := newCat(t, st)
	cfg := emptyConfig()
	cfg.Servers = []Server{srv("Web", "web.example.com", "s3cret")}
	cfg.Routes = []Route{{Name: "R", Hops: []Endpoint{{Host: "j.example.com", User: "ju", Port: 22, Password: "jp"}}}}
	if err := c.Save(cfg); err != nil {
		t.Fatal(err)
	}
	if body := read(t, c, ConfigFile); strings.Contains(body, "s3cret") || strings.Contains(body, "\"jp\"") {
		t.Errorf("password written to the file:\n%s", body)
	}
	got, err := c.Load()
	if err != nil || got.Servers[0].Password != "s3cret" || got.Routes[0].Hops[0].Password != "jp" {
		t.Fatalf("load: %v %+v", err, got)
	}
}

func TestSameLoginKeepsSeparatePasswords(t *testing.T) {
	c := newCat(t, secrets.NewMemory())
	cfg := emptyConfig()
	cfg.Servers = []Server{srv("A", "h.example.com", "one"), srv("B", "h.example.com", "two")}
	if err := c.Save(cfg); err != nil {
		t.Fatal(err)
	}
	got, _ := c.Load()
	if got.Servers[0].Password != "one" || got.Servers[1].Password != "two" {
		t.Errorf("%+v", got.Servers)
	}
	// Clearing one row does not affect the other.
	got.Servers[0].Password = ""
	got.ClearPassword(got.Servers[0].ID)
	if err := c.Save(got); err != nil {
		t.Fatal(err)
	}
	again, _ := c.Load()
	if again.Servers[0].Password != "" || again.Servers[1].Password != "two" {
		t.Errorf("%+v", again.Servers)
	}
}

func TestSaveRemovesStaleAndClearedPasswords(t *testing.T) {
	st := secrets.NewMemory()
	c := newCat(t, st)
	cfg := emptyConfig()
	cfg.Servers = []Server{srv("A", "a.example.com", "pa"), srv("B", "b.example.com", "pb")}
	if err := c.Save(cfg); err != nil {
		t.Fatal(err)
	}
	got, _ := c.Load()
	got.Servers[0].Password = "" // cleared in the editor
	got.ClearPassword(got.Servers[0].ID)
	got.Servers = got.Servers[:1] // b removed
	if err := c.Save(got); err != nil {
		t.Fatal(err)
	}
	if accs := st.Accounts(); len(accs) != 0 {
		t.Errorf("leftover secrets: %v", accs)
	}
}

func TestRenameKeepsPassword(t *testing.T) {
	c := newCat(t, secrets.NewMemory())
	cfg := emptyConfig()
	cfg.Servers = []Server{srv("Old", "h.example.com", "pw")}
	if err := c.Save(cfg); err != nil {
		t.Fatal(err)
	}
	got, _ := c.Load()
	got.Servers[0].Name, got.Servers[0].Host = "New", "other.example.com"
	if err := c.Save(got); err != nil {
		t.Fatal(err)
	}
	again, _ := c.Load()
	if again.Servers[0].Name != "New" || again.Servers[0].Password != "pw" {
		t.Errorf("%+v", again.Servers[0])
	}
}

func TestSaveFailsBeforeWritingWhenStoreRefuses(t *testing.T) {
	st := secrets.NewMemory()
	c := newCat(t, st)
	cfg := emptyConfig()
	cfg.Servers = []Server{srv("A", "a.example.com", "keep")}
	if err := c.Save(cfg); err != nil {
		t.Fatal(err)
	}
	before := read(t, c, ConfigFile)
	got, _ := c.Load()
	got.Servers = append(got.Servers, srv("B", "b.example.com", "pb"))
	got.Servers[0].Password = "changed"
	st.Fail = errors.New("locked")
	if err := c.Save(got); err == nil || read(t, c, ConfigFile) != before {
		t.Errorf("err=%v, file changed=%v", err, read(t, c, ConfigFile) != before)
	}
	st.Fail = nil
	if again, _ := c.Load(); again.Servers[0].Password != "keep" {
		t.Errorf("password changed although the save failed: %q", again.Servers[0].Password)
	}
}

func TestSaveValidates(t *testing.T) {
	c := newCat(t, secrets.NewMemory())
	bad := []func(*Config){
		func(cfg *Config) { cfg.Servers[0].Name = "" },
		func(cfg *Config) { cfg.Servers[0].Port = 0 },
		func(cfg *Config) { cfg.Servers[0].Host = "http://x" },
		func(cfg *Config) { cfg.Servers[0].Group = "missing" },
		func(cfg *Config) { cfg.Servers[0].Route = "missing" },
		func(cfg *Config) { cfg.Servers[0].Tags = []string{"a,b"} },
		func(cfg *Config) { cfg.Servers[0].Auth = "magic" },
		func(cfg *Config) { cfg.Settings.DefaultRoute = "missing" },
		func(cfg *Config) { cfg.Settings.UpdateURL = "http://example.com/m.json" },
		func(cfg *Config) { cfg.Groups = []Group{{Name: "x"}, {Name: "X"}} },
	}
	for i, mutate := range bad {
		cfg := emptyConfig()
		cfg.Servers = []Server{srv("A", "a.example.com", "")}
		mutate(cfg)
		if err := c.Save(cfg); err == nil {
			t.Errorf("case %d: invalid config accepted", i)
		}
	}
	if _, err := os.Stat(filepath.Join(c.Dir, ConfigFile)); err == nil {
		t.Error("file written for invalid input")
	}
}

func TestNamesWithSpecialCharactersSurvive(t *testing.T) {
	c := newCat(t, secrets.NewMemory())
	cfg := emptyConfig()
	cfg.Servers = []Server{srv("#prod; db", "h.example.com", ""), srv("my_host", "my_host.internal", "")}
	if err := c.Save(cfg); err != nil {
		t.Fatal(err)
	}
	got, err := c.Load()
	if err != nil || len(got.Servers) != 2 || got.Servers[0].Name != "#prod; db" {
		t.Fatalf("%v %+v", err, got)
	}
}

func TestFallbackKeepsPasswordsInFile(t *testing.T) {
	c := newCat(t, nil)
	cfg := emptyConfig()
	cfg.Servers = []Server{srv("A", "a.example.com", "pw")}
	if err := c.Save(cfg); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(read(t, c, ConfigFile), `"password": "pw"`) {
		t.Error("fallback mode must keep the password in the file")
	}
	if got, _ := c.Load(); got.Servers[0].Password != "pw" {
		t.Errorf("%+v", got.Servers[0])
	}
}

func TestPurge(t *testing.T) {
	st := secrets.NewMemory()
	c := newCat(t, st)
	cfg := emptyConfig()
	cfg.Servers = []Server{srv("A", "a.example.com", "pw")}
	if err := c.Save(cfg); err != nil {
		t.Fatal(err)
	}
	if err := c.Purge(); err != nil || len(st.Accounts()) != 0 {
		t.Errorf("err=%v accounts=%v", err, st.Accounts())
	}
}

func TestNewerFileIsRefused(t *testing.T) {
	c := newCat(t, secrets.NewMemory())
	write(t, c, ConfigFile, `{"version": 99}`)
	if _, err := c.Load(); err == nil {
		t.Error("a file of a newer version must not be read (and later overwritten)")
	}
}

func TestRouteResolution(t *testing.T) {
	cfg := emptyConfig()
	cfg.Routes = []Route{
		{ID: "r1", Name: "one", Hops: []Endpoint{{Host: "h1.example.com"}}},
		{ID: "r2", Name: "two", Hops: []Endpoint{{Host: "h2.example.com"}}},
		{ID: "r3", Name: "three", Hops: []Endpoint{{Host: "h3.example.com"}}},
	}
	cfg.Groups = []Group{{ID: "g1", Name: "G", Route: "r2"}, {ID: "g2", Name: "H", Route: RouteDirect}, {ID: "g3", Name: "I"}}
	cfg.Settings.DefaultRoute = "r1"

	host := func(s Server) string {
		hops, _ := cfg.RouteOf(s)
		if len(hops) == 0 {
			return "direct"
		}
		return hops[0].Host
	}
	cases := []struct {
		s    Server
		want string
	}{
		{Server{}, "h1.example.com"},                         // default
		{Server{Group: "g3"}, "h1.example.com"},              // group without route -> default
		{Server{Group: "g1"}, "h2.example.com"},              // group route
		{Server{Group: "g1", Route: "r3"}, "h3.example.com"}, // server beats group
		{Server{Group: "g1", Route: RouteDirect}, "direct"},  // explicit direct
		{Server{Group: "g2"}, "direct"},                      // group says direct
		{Server{Route: "gone"}, "direct"},                    // dangling reference never panics
	}
	for i, c := range cases {
		if got := host(c.s); got != c.want {
			t.Errorf("case %d: %s, want %s", i, got, c.want)
		}
	}
}

func TestMergeAndReplace(t *testing.T) {
	cfg := emptyConfig()
	cfg.Servers = []Server{srv("A", "a.example.com", "")}
	in := transfer.Bundle{
		Routes:       []transfer.RouteItem{{Name: "Bastion", Hops: []transfer.Item{{Host: "j.example.com", User: "u", Port: 22}}}},
		Groups:       []transfer.GroupItem{{Name: "Prod", Route: "Bastion"}},
		DefaultRoute: "Bastion",
		Servers: []transfer.Item{
			{Name: "a", Host: "A.example.com", User: "U", Port: 22}, // duplicate of A up to case
			{Name: "B", Host: "b.example.com", User: "u", Port: 22, Group: "Prod", Tags: []string{"web"}, Favorite: true},
			{Name: "C", Host: "c.example.com", User: "u", Port: 22, Route: "direct"},
		},
	}
	res := cfg.Merge(in)
	if res.Added != 2 || res.Skipped != 1 || res.RoutesAdded != 1 || res.GroupsAdded != 1 || !res.DefaultTaken {
		t.Fatalf("result %+v", res)
	}
	if err := func() error { cfg.Normalize(); return cfg.Validate() }(); err != nil {
		t.Fatalf("merged config invalid: %v", err)
	}
	b := cfg.Servers[1]
	if b.Name != "B" || !b.Favorite || len(b.Tags) != 1 || b.Group == "" {
		t.Errorf("%+v", b)
	}
	if hops, _ := cfg.RouteOf(b); len(hops) != 1 {
		t.Errorf("B must use the group's route: %v", hops)
	}
	if hops, _ := cfg.RouteOf(cfg.Servers[2]); len(hops) != 0 {
		t.Errorf("C is direct: %v", hops)
	}

	// An existing default route is left alone.
	cfg2 := emptyConfig()
	cfg2.Routes = []Route{{ID: "mine", Name: "Mine", Hops: []Endpoint{{ID: "h", Host: "m.example.com", User: "u", Port: 22}}}}
	cfg2.Settings.DefaultRoute = "mine"
	if res := cfg2.Merge(in); res.DefaultTaken || cfg2.Settings.DefaultRoute != "mine" {
		t.Errorf("default route replaced: %+v", res)
	}

	// Replace drops everything not in the file but keeps settings such as the update address.
	cfg.Settings.UpdateURL = "https://example.com/m.json"
	cfg.Replace(in)
	if len(cfg.Servers) != 3 || cfg.Settings.UpdateURL == "" {
		t.Errorf("replace: %d servers, settings %+v", len(cfg.Servers), cfg.Settings)
	}
}

func TestMergeKeepsRouteNamesUnique(t *testing.T) {
	cfg := emptyConfig()
	cfg.Routes = []Route{{ID: "x", Name: "Bastion", Hops: []Endpoint{{ID: "h", Host: "old.example.com", User: "u", Port: 22}}}}
	in := transfer.Bundle{Routes: []transfer.RouteItem{{Name: "bastion", Hops: []transfer.Item{{Host: "new.example.com", User: "u", Port: 22}}}}}
	cfg.Merge(in)
	if len(cfg.Routes) != 2 || cfg.Routes[1].Name == "bastion" {
		t.Errorf("a different route with a taken name must be renamed: %+v", cfg.Routes)
	}
	cfg.Normalize()
	if err := cfg.Validate(); err != nil {
		t.Error(err)
	}
}

func TestVersion1ExportBecomesDefaultRoute(t *testing.T) {
	cfg := emptyConfig()
	in := transfer.Bundle{
		Jumps:   []transfer.Item{{Host: "j.example.com", User: "u", Port: 22}},
		Servers: []transfer.Item{{Name: "A", Host: "a.example.com", User: "u", Port: 22}},
	}
	res := cfg.Merge(in)
	if !res.DefaultTaken || len(cfg.Routes) != 1 || cfg.Settings.DefaultRoute != cfg.Routes[0].ID {
		t.Errorf("%+v %+v", res, cfg.Settings)
	}
}

func TestToBundleRoundTrip(t *testing.T) {
	cfg := emptyConfig()
	cfg.Routes = []Route{{ID: "r", Name: "R", Hops: []Endpoint{{ID: "h", Host: "j.example.com", User: "u", Port: 22, Password: "jp"}}}}
	cfg.Groups = []Group{{ID: "g", Name: "G", Route: "r"}}
	cfg.Settings.DefaultRoute = "r"
	s := srv("A", "a.example.com", "pw")
	s.Group, s.Tags, s.Favorite = "g", []string{"x"}, true
	cfg.Servers = []Server{s}

	b := cfg.ToBundle(false)
	if b.Servers[0].Password != "" || b.Routes[0].Hops[0].Password != "" {
		t.Error("passwords exported without being asked")
	}
	data, err := transfer.Export(cfg.ToBundle(true), "passphrase")
	if err != nil {
		t.Fatal(err)
	}
	in, err := transfer.Import(data, "passphrase")
	if err != nil {
		t.Fatal(err)
	}
	copyCfg := emptyConfig()
	copyCfg.Merge(in)
	if got := copyCfg.Servers[0]; got.Password != "pw" || !got.Favorite || got.Tags[0] != "x" || got.Group == "" {
		t.Errorf("%+v", got)
	}
	if hops, _ := copyCfg.RouteOf(copyCfg.Servers[0]); len(hops) != 1 || hops[0].Password != "jp" {
		t.Errorf("route lost: %+v", hops)
	}
}
