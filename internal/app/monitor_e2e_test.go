package app

import (
	"reflect"
	"strings"
	"testing"

	"jumpossh/internal/catalog"
	"jumpossh/internal/sshtest"
)

func TestE2ELoadOfAConnectedServer(t *testing.T) {
	srv := sshtest.Start(t, sshtest.Options{User: "tu", Password: "tp", Exec: func(string) string {
		return "@jumpossh-monitor\n60.5 1\n0.1 0.2 0.3 1/2 3\n@mem\nMemTotal: 100 kB\nMemAvailable: 40 kB\n@cpu\ncpu 1 0 1 8\ncpu0 1 0 1 8\n@df\n"
	}})
	f := startFrontend(t)
	f.save(EditableConfig{Servers: []ServerDTO{{
		EndpointDTO: EndpointDTO{ID: "s", Host: "127.0.0.1", User: "tu", Port: srv.Port, Auth: catalog.AuthPassword, Password: "tp", PasswordAction: pwSet},
		Name:        "web",
	}}})
	if got := f.a.PollLoad([]string{"s"}); len(got) != 0 {
		t.Errorf("connected before the connection: %v", got)
	}
	f.connect("one", "web", false)
	f.wait("the question about the host key", func() bool { f.mu.Lock(); defer f.mu.Unlock(); return len(f.prompts) > 0 })
	f.a.AnswerPrompt(f.prompts[0].ID, []string{"yes"}, true)
	f.state("one", "connected")
	if got := f.a.PollLoad([]string{"s", "gone"}); !reflect.DeepEqual(got, []string{"s"}) {
		t.Fatalf("connected: %v", got)
	}
	f.wait("a measurement", func() bool {
		return strings.Contains(f.events(), `monitor:sample {"server":"s","sample":{"cpu":null,"cores":1,"load":[0.1,0.2,0.3],"memUsed":61440,"memTotal":102400,`)
	})
	f.a.Close("one")
	f.wait("the end of the session", func() bool { return len(f.a.PollLoad([]string{"s"})) == 0 })
}

func TestMonitorSwitchIsKept(t *testing.T) {
	a, _ := testApp(t)
	if err := a.SaveConfig(EditableConfig{Servers: []ServerDTO{{EndpointDTO: EndpointDTO{ID: "s", Host: "h", User: "u", Port: 22}, Name: "web"}}}); err != nil {
		t.Fatal(err)
	}
	if err := a.SetServerMonitor("s", false); err != nil {
		t.Fatal(err)
	}
	cfg, err := a.EditableConfig()
	if err != nil {
		t.Fatal(err)
	}
	if err := a.SaveConfig(cfg); err != nil { // the editor must not lose it
		t.Fatal(err)
	}
	if !a.Servers().Servers[0].NoMonitor {
		t.Error("the switch was lost")
	}
	saved, err := a.cat.Load()
	if err != nil {
		t.Fatal(err)
	}
	var copied catalog.Config
	copied.Merge(saved.ToBundle(false))
	if !copied.Servers[0].NoMonitor {
		t.Error("the switch was lost by export and import")
	}
	if err := a.SetServerMonitor("s", true); err != nil || a.Servers().Servers[0].NoMonitor {
		t.Errorf("not switched on again: %v", err)
	}
}
