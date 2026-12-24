package catalog

import (
	"reflect"
	"testing"

	"jumpossh/internal/transfer"
)

func tunnelServer(tunnels ...Tunnel) *Config {
	cfg := emptyConfig()
	cfg.Servers = []Server{{Endpoint: Endpoint{ID: "s1", Host: "a", User: "u", Port: 22}, Name: "alpha", Tunnels: tunnels}}
	return cfg
}

func TestTunnelsAreStoredWithTheirServer(t *testing.T) {
	c := &Catalog{Dir: t.TempDir()}
	if err := c.Save(tunnelServer(
		Tunnel{Name: " db ", Type: TunnelLocal, BindPort: 5433, Host: " db.internal ", Port: 5432, Auto: true},
		Tunnel{ID: "p", Type: TunnelDynamic, BindHost: "[::1]", BindPort: 1080, Host: "left over", Port: 1},
	)); err != nil {
		t.Fatal(err)
	}
	cfg, err := c.Load()
	if err != nil {
		t.Fatal(err)
	}
	got := cfg.Servers[0].Tunnels
	if got[0].ID == "" {
		t.Error("a new tunnel got no ID")
	}
	got[0].ID = "x"
	want := []Tunnel{
		{ID: "x", Name: "db", Type: TunnelLocal, BindPort: 5433, Host: "db.internal", Port: 5432, Auto: true},
		{ID: "p", Type: TunnelDynamic, BindHost: "::1", BindPort: 1080},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("loaded %+v", got)
	}
	if got[0].ListenHost() != "127.0.0.1" || got[1].ListenHost() != "::1" || (Tunnel{}).TargetHost() != "localhost" {
		t.Error("wrong defaults: a port must not be open to the network unless asked for")
	}
}

func TestBadTunnelsAreRefused(t *testing.T) {
	ok := Tunnel{ID: "t", Type: TunnelLocal, BindPort: 1, Host: "h", Port: 1}
	if err := tunnelServer(ok).Validate(); err != nil {
		t.Fatal(err)
	}
	for name, change := range map[string]func(*Tunnel){
		"type":        func(x *Tunnel) { x.Type = "udp" },
		"listen port": func(x *Tunnel) { x.BindPort = 0 },
		"big port":    func(x *Tunnel) { x.BindPort = 65536 },
		"target port": func(x *Tunnel) { x.Port = 0 },
		"target host": func(x *Tunnel) { x.Host = "a b" },
		"listen host": func(x *Tunnel) { x.BindHost = "example.com" },
		"name":        func(x *Tunnel) { x.Name = "a\x1b" },
	} {
		bad := ok
		change(&bad)
		if err := tunnelServer(bad).Validate(); err == nil {
			t.Errorf("%s: accepted %+v", name, bad)
		}
	}
	if err := tunnelServer(ok, ok).Validate(); err == nil {
		t.Error("two tunnels with one ID were accepted")
	}
	if err := tunnelServer(make([]Tunnel, maxTunnels+1)...).Validate(); err == nil {
		t.Error("too many tunnels were accepted")
	}
}

func TestTunnelsTravelWithExportAndImport(t *testing.T) {
	src := tunnelServer(
		Tunnel{ID: "a", Name: "db", Type: TunnelLocal, BindHost: "0.0.0.0", BindPort: 5433, Host: "db", Port: 5432, Auto: true},
		Tunnel{ID: "b", Type: TunnelRemote, BindPort: 8080, Port: 3000},
	)
	data, err := transfer.Export(src.ToBundle(false), "")
	if err != nil {
		t.Fatal(err)
	}
	b, err := transfer.Import(data, "")
	if err != nil {
		t.Fatal(err)
	}
	dst := emptyConfig()
	res := dst.Merge(b)
	if res.Added != 1 || res.AutoTunnels != 1 {
		t.Fatalf("result %+v", res)
	}
	got := dst.Servers[0].Tunnels
	for i := range got {
		if got[i].ID == "" || got[i].ID == src.Servers[0].Tunnels[i].ID {
			t.Errorf("tunnel %d kept the ID %q", i, got[i].ID)
		}
		got[i].ID = src.Servers[0].Tunnels[i].ID
	}
	if !reflect.DeepEqual(got, src.Servers[0].Tunnels) {
		t.Fatalf("imported %+v", got)
	}
	// A server that is skipped as a duplicate opens no ports.
	if res := dst.Merge(b); res.Skipped != 1 || res.AutoTunnels != 0 {
		t.Errorf("second import %+v", res)
	}
}

func TestCloneDoesNotShareTunnels(t *testing.T) {
	cfg := tunnelServer(Tunnel{ID: "a", Type: TunnelDynamic, BindPort: 1})
	cp := cfg.Clone()
	cp.Servers[0].Tunnels[0].BindPort = 2
	if cfg.Servers[0].Tunnels[0].BindPort != 1 {
		t.Error("a copy changed the original")
	}
}
