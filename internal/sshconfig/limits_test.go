package sshconfig

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// A configuration is compared host by host with every Host block, so its size alone does not bound
// the time of an import: these are the limits that do.

func jumpList(n int) string {
	names := make([]string, n)
	for i := range names {
		names[i] = fmt.Sprintf("j%d", i)
	}
	return strings.Join(names, ",")
}

func TestRouteLongerThanTheLimitIsSkipped(t *testing.T) {
	r := parse(t, "Host fits\n  ProxyJump "+jumpList(maxHops)+"\nHost toolong\n  ProxyJump "+jumpList(maxHops+1)+"\n", opts(t))
	if r.Servers != 1 || r.Skipped != 1 || r.Warnings != 1 {
		t.Fatalf("want one server imported and one skipped: %+v", r)
	}
	if got := len(route(t, r, server(t, r, "fits").Route).Hops); got != maxHops {
		t.Errorf("the route has %d hops, want %d", got, maxHops)
	}
}

// The file that made the import run for many minutes: 33 KB, a "Host *" whose long ProxyJump applies to
// every host and to every jump host of the list.
func TestLongJumpListForEveryHostEndsAtOnce(t *testing.T) {
	var sb strings.Builder
	sb.WriteString("Host *\n  ProxyJump " + jumpList(4000) + "\n")
	for i := 0; i < 1000; i++ {
		fmt.Fprintf(&sb, "Host s%d\n", i)
	}
	start := time.Now()
	r := parse(t, sb.String(), opts(t))
	if took := time.Since(start); took > 10*time.Second {
		t.Errorf("the import took %v", took)
	}
	if r.Hosts != 1000 || r.Servers != 0 || r.Skipped != 1000 {
		t.Errorf("no host can be reached through 4000 jump hosts: %+v", r)
	}
}

func TestWorkLimitImportsOnlyWholeHosts(t *testing.T) {
	const hosts = 200
	var sb strings.Builder
	for i := 0; i < hosts; i++ {
		fmt.Fprintf(&sb, "Host s%d\n  ProxyJump gate\n", i)
	}
	// The settings every host needs are at the end of the file: a host that was compared with a
	// part of the blocks only would be imported with wrong ones.
	sb.WriteString("Host gate\n  HostName gate.example.com\n  ProxyJump none\nHost *\n  User ops\n  Port 2222\n")

	old := maxMatchWork
	maxMatchWork = 30 * (hosts + 2) * 2 // enough for some thirty names, each compared with every block
	t.Cleanup(func() { maxMatchWork = old })

	r := parse(t, sb.String(), opts(t))
	if r.Hosts != hosts+1 || r.Servers+r.Skipped != r.Hosts || r.Servers == 0 || r.Servers >= hosts {
		t.Fatalf("want a part of the hosts imported and the rest counted as skipped: %+v", r)
	}
	for i, s := range r.Bundle.Servers {
		if s.Name != fmt.Sprintf("s%d", i) {
			t.Fatalf("server %d is %q: the hosts are imported in the order of the file", i, s.Name)
		}
		if s.User != "ops" || s.Port != 2222 {
			t.Errorf("%s was imported with %s and port %d: resolved in part", s.Name, s.User, s.Port)
		}
		if hops := route(t, r, s.Route).Hops; len(hops) != 1 || hops[0].Host != "gate.example.com" || hops[0].Port != 2222 {
			t.Errorf("%s goes through %+v", s.Name, hops)
		}
	}

	// Without the limit the same file is imported whole.
	maxMatchWork = old
	if r := parse(t, sb.String(), opts(t)); r.Servers != hosts+1 || r.Skipped != 0 {
		t.Errorf("%+v", r)
	}
}

func TestSettingsOfANameAreResolvedOnce(t *testing.T) {
	var sb strings.Builder
	for i := 0; i < 50; i++ {
		fmt.Fprintf(&sb, "Host s%d\n  ProxyJump GATE\n", i)
	}
	sb.WriteString("Host gate\n  HostName gate.example.com\n")
	p := &parser{opt: opts(t).withDefaults(), seen: map[string]bool{}, resolved: map[string]effective{}}
	p.cur = &block{patterns: []string{"*"}, opts: map[string]string{}}
	p.blocks = []*block{p.cur}
	p.parseText(sb.String(), 0)
	res := p.build()
	if res.Servers != 51 || res.Routes != 1 {
		t.Fatalf("%+v", res)
	}
	// 51 names, each compared once with the 52 blocks (one pattern each): the jump host that fifty
	// hosts share is not resolved fifty times.
	if want := 51 * 52 * 2; p.work != want {
		t.Errorf("%d pattern comparisons, want %d", p.work, want)
	}
}

// Found by FuzzParse: the route was named after the jump host as the file spells it, control characters
// included, and the saved list then refused the whole import.
func TestRouteNameHasNoControlCharacters(t *testing.T) {
	r := parse(t, "Host web\n  ProxyJump \x00\nHost *\n  HostName 10.0.0.1\n", opts(t))
	if r.Servers != 1 || r.Routes != 1 {
		t.Fatalf("%+v", r)
	}
	if name := r.Bundle.Routes[0].Name; name != "via 10.0.0.1" || !validName(name) {
		t.Errorf("route name %q", name)
	}
}
