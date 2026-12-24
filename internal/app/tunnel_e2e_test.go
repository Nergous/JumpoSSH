package app

import (
	"fmt"
	"io"
	"net"
	"strings"
	"testing"
	"time"

	"jumpossh/internal/catalog"
	"jumpossh/internal/sshtest"
	"jumpossh/internal/tunnel"
)

func e2ePort(t *testing.T) int {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	return ln.Addr().(*net.TCPAddr).Port
}

// greeter sends its text to whoever connects.
func greeter(t *testing.T, text string) int {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			_, _ = io.WriteString(c, text)
			c.Close()
		}
	}()
	return ln.Addr().(*net.TCPAddr).Port
}

func readAll(port int) string {
	c, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", port), 2*time.Second)
	if err != nil {
		return ""
	}
	defer c.Close()
	_ = c.SetDeadline(time.Now().Add(5 * time.Second))
	b, _ := io.ReadAll(c)
	return string(b)
}

// A tunnel goes the way of the terminal, over the jump host; it starts with the connection, can be
// switched, follows an edit of the list and ends with the last session.
func TestE2ETunnelOverAJumpHost(t *testing.T) {
	jump := sshtest.Start(t, sshtest.Options{User: "ju", Password: "jp"})
	target := sshtest.Start(t, sshtest.Options{User: "tu", Password: "tp"})
	f := startFrontend(t)
	t.Cleanup(f.a.tn.CloseAll)
	one, two := greeter(t, "one"), greeter(t, "two")
	auto, manual := e2ePort(t), e2ePort(t)

	login := func(id string, port int, user, pw string) EndpointDTO {
		return EndpointDTO{ID: id, Host: "127.0.0.1", User: user, Port: port, Auth: catalog.AuthPassword, Password: pw, PasswordAction: pwSet}
	}
	f.save(EditableConfig{
		Routes: []RouteDTO{{ID: "r", Name: "via", Hops: []EndpointDTO{login("h", jump.Port, "ju", "jp")}}},
		Servers: []ServerDTO{{EndpointDTO: login("s", target.Port, "tu", "tp"), Name: "web", Route: "r", Tunnels: []TunnelDTO{
			{ID: "a", Type: catalog.TunnelLocal, BindPort: auto, Host: "127.0.0.1", Port: one, Auto: true},
			{ID: "m", Type: catalog.TunnelRemote, BindPort: manual, Host: "127.0.0.1", Port: one},
		}}},
	})
	if got := f.a.Servers().Servers[0].Tunnels; len(got) != 2 {
		t.Fatalf("the sidebar sees %+v", got)
	}
	if err := f.a.SwitchTunnel("s", "m", true); err == nil {
		t.Error("a tunnel was switched on without a connection")
	}

	// Both hosts are new: say yes to their keys.
	go func() {
		for f.a.mgr.Active() == 0 {
			time.Sleep(time.Millisecond)
		}
		for f.a.mgr.Active() > 0 {
			f.mu.Lock()
			open := f.prompts[f.taken:]
			f.taken = len(f.prompts)
			f.mu.Unlock()
			for _, p := range open {
				f.a.AnswerPrompt(p.ID, []string{"yes"}, true)
			}
			time.Sleep(5 * time.Millisecond)
		}
	}()
	f.connect("one", "web", false)
	f.state("one", "connected")
	f.wait("the automatic tunnel", func() bool { return readAll(auto) == "one" })
	if s := f.a.TunnelStates("s"); len(s) != 1 || s[0].ID != "a" || s[0].State != tunnel.StateOn {
		t.Errorf("states %+v", s)
	}
	if !strings.Contains(f.events(), `tunnel:state {"server":"s","tunnels":[{"id":"a","state":"on","error":""}]}`) {
		t.Errorf("no event; got\n%s", f.events())
	}

	if err := f.a.SwitchTunnel("s", "m", true); err != nil {
		t.Fatal(err)
	}
	f.wait("the remote tunnel", func() bool { return readAll(manual) == "one" })

	cfg, err := f.a.EditableConfig()
	if err != nil {
		t.Fatal(err)
	}
	cfg.Servers[0].Tunnels[0].Port = two
	f.save(cfg)
	f.wait("the edited tunnel", func() bool { return readAll(auto) == "two" })

	f.a.Close("one")
	f.wait("the end of the tunnels", func() bool { return readAll(auto) == "" && readAll(manual) == "" })
	if s := f.a.TunnelStates("s"); len(s) != 0 {
		t.Errorf("states after the end: %+v", s)
	}
}
