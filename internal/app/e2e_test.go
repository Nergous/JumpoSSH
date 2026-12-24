package app

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"

	"jumpossh/internal/catalog"
	"jumpossh/internal/session"
	"jumpossh/internal/sshtest"
)

// End-to-end tests: the API as the frontend calls it, the real SSH code and SSH servers on local ports
// (internal/sshtest). Nothing between App and the network is replaced; the test plays the frontend: it
// calls the bound methods, receives the events and answers the questions.
//
// The settings folder, known_hosts and the credential store are temporary. Every saved login names its
// authentication mode: "auto" would offer the keys of the ssh-agent and of ~/.ssh of whoever runs the
// tests to the test servers.

const e2eWait = 15 * time.Second

// frontend is what the web interface is to the application: it receives the events and keeps what it
// was told.
type frontend struct {
	t *testing.T
	a *App
	// knownHosts is the known_hosts file of this test.
	knownHosts string

	mu      sync.Mutex
	states  map[string][]map[string]string // session -> its "term:state" events
	output  map[string]*bytes.Buffer       // session -> terminal output
	traces  map[string][]session.HopTrace
	prompts []session.PromptEvent
	taken   int      // prompts already handed to the test
	log     []string // every event as the frontend would receive it
}

func startFrontend(t *testing.T) *frontend {
	t.Helper()
	// A second fence around the data of whoever runs the tests: no home folder, no agent socket.
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("SSH_AUTH_SOCK", "")

	a, _ := testApp(t)
	f := &frontend{
		t: t, a: a, knownHosts: filepath.Join(t.TempDir(), "known_hosts"),
		states: map[string][]map[string]string{}, output: map[string]*bytes.Buffer{}, traces: map[string][]session.HopTrace{},
	}
	a.mgr.KnownHosts = f.knownHosts
	a.ui.EmitHook = f.receive
	t.Cleanup(func() {
		a.mgr.CloseAll()
		for end := time.Now().Add(e2eWait); a.mgr.Active() > 0 && time.Now().Before(end); {
			time.Sleep(5 * time.Millisecond)
		}
	})
	return f
}

// receive is the event handler. It runs on goroutines of the application, so it only records.
func (f *frontend) receive(name string, payload any) {
	raw, _ := json.Marshal(payload)
	f.mu.Lock()
	f.log = append(f.log, name+" "+string(raw))
	ack, size := "", 0
	switch p := payload.(type) {
	case map[string]string:
		if name == "term:state" {
			f.states[p["id"]] = append(f.states[p["id"]], p)
		}
	case map[string]any:
		if name == "term:data" {
			id, _ := p["id"].(string)
			text, _ := p["data"].(string)
			data, _ := base64.StdEncoding.DecodeString(text)
			if f.output[id] == nil {
				f.output[id] = &bytes.Buffer{}
			}
			f.output[id].Write(data)
			ack, size = id, len(data)
		}
	case session.Trace:
		f.traces[p.ID] = p.Hops
	case session.PromptEvent:
		f.prompts = append(f.prompts, p)
	}
	f.mu.Unlock()
	if ack != "" {
		go f.a.Ack(ack, size) // the page confirms what it has drawn
	}
}

// lastTrace returns the hops of the newest "route:state" event of a session.
func (f *frontend) lastTrace(sid string) []session.HopTrace {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.traces[sid]
}

func (f *frontend) events() string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return strings.Join(f.log, "\n")
}

func (f *frontend) wait(what string, cond func() bool) {
	f.t.Helper()
	deadline := time.Now().Add(e2eWait)
	for !cond() {
		if time.Now().After(deadline) {
			f.t.Fatalf("timed out waiting for %s; the events so far:\n%s", what, f.events())
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// save stores the list and fails the test when it is refused.
func (f *frontend) save(cfg EditableConfig) {
	f.t.Helper()
	if err := f.a.SaveConfig(cfg); err != nil {
		f.t.Fatal(err)
	}
}

func (f *frontend) serverID(name string) string {
	f.t.Helper()
	for _, s := range f.a.Servers().Servers {
		if s.Name == name {
			return s.ID
		}
	}
	f.t.Fatalf("no server %q in the list", name)
	return ""
}

// connect starts a session the way a click (auto = false) or an automatic reconnect (auto = true) does.
func (f *frontend) connect(sid, server string, auto bool) {
	f.t.Helper()
	if err := f.a.Connect(sid, f.serverID(server), 24, 80, auto); err != nil {
		f.t.Fatal(err)
	}
}

// state waits until the session has reported the state and returns that event. A session that ended
// in another way fails the test at once.
func (f *frontend) state(sid, want string) map[string]string {
	f.t.Helper()
	var got, other map[string]string
	f.wait("state "+want+" of "+sid, func() bool {
		f.mu.Lock()
		defer f.mu.Unlock()
		for _, ev := range f.states[sid] {
			if ev["state"] == want {
				got = ev
				return true
			}
		}
		if n := len(f.states[sid]); n > 0 {
			switch last := f.states[sid][n-1]; last["state"] {
			case session.StateFailed, session.StateClosed, session.StateLost:
				other = last
				return true
			}
		}
		return false
	})
	if got == nil {
		f.t.Fatalf("session %s: want state %s, got %v; the events:\n%s", sid, want, other, f.events())
	}
	return got
}

// prompt waits for the next question of the application.
func (f *frontend) prompt(kind string) session.PromptEvent {
	f.t.Helper()
	var p session.PromptEvent
	f.wait("a "+kind+" prompt", func() bool {
		f.mu.Lock()
		defer f.mu.Unlock()
		if len(f.prompts) <= f.taken {
			return false
		}
		p = f.prompts[f.taken]
		f.taken++
		return true
	})
	if p.Kind != kind {
		f.t.Fatalf("want a %s prompt, got %+v", kind, p)
	}
	return p
}

// trust answers "yes" to the host key question of every given server, in this order.
func (f *frontend) trust(servers ...*sshtest.Server) {
	f.t.Helper()
	for _, s := range servers {
		p := f.prompt("confirm")
		if fp := ssh.FingerprintSHA256(s.HostKey()); !strings.Contains(p.Text, fp) || !strings.Contains(p.Text, fmt.Sprint(s.Port)) {
			f.t.Fatalf("the question must show the server and the fingerprint %s of its key: %q", fp, p.Text)
		}
		f.a.AnswerPrompt(p.ID, nil, true)
	}
}

// askedNothingMore fails when a question is waiting that the test has not taken.
func (f *frontend) askedNothingMore() {
	f.t.Helper()
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.prompts) > f.taken {
		f.t.Fatalf("an unexpected question: %+v", f.prompts[f.taken])
	}
}

func (f *frontend) screen(sid string) string {
	f.mu.Lock()
	defer f.mu.Unlock()
	if b := f.output[sid]; b != nil {
		return b.String()
	}
	return ""
}

// typeAndSee sends input and waits for the echo of the test shell.
func (f *frontend) typeAndSee(sid, text string) {
	f.t.Helper()
	f.a.Write(sid, text)
	f.wait("the echo of "+text, func() bool { return strings.Contains(f.screen(sid), "got:"+text) })
}

// sawNoSecret fails when one of the secrets reached the frontend: in an event or on the terminal.
func (f *frontend) sawNoSecret(secrets ...string) {
	f.t.Helper()
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, s := range secrets {
		for _, line := range f.log {
			if strings.Contains(line, s) {
				f.t.Errorf("the secret %q reached the frontend: %s", s, line)
			}
		}
		for sid, out := range f.output {
			if strings.Contains(out.String(), s) {
				f.t.Errorf("the secret %q was printed in the terminal of %s", s, sid)
			}
		}
	}
}

func (f *frontend) knownHostsLines() []string {
	f.t.Helper()
	data, err := os.ReadFile(f.knownHosts)
	if err != nil && !os.IsNotExist(err) {
		f.t.Fatal(err)
	}
	var lines []string
	for _, l := range strings.Split(string(data), "\n") {
		if strings.TrimSpace(l) != "" {
			lines = append(lines, l)
		}
	}
	return lines
}

// login is a saved login on a test server with password authentication.
func login(s *sshtest.Server, user, password string) EndpointDTO {
	return EndpointDTO{Host: "127.0.0.1", Port: s.Port, User: user, Auth: catalog.AuthPassword, Password: password, PasswordAction: pwSet}
}

// again starts a server on the port of one that was closed (the address stays, the machine is another).
func again(t *testing.T, opt sshtest.Options) *sshtest.Server {
	t.Helper()
	var err error
	for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
		var s *sshtest.Server
		if s, err = sshtest.Listen(opt); err == nil {
			t.Cleanup(s.Close)
			return s
		}
	}
	t.Fatalf("port %d did not become free: %v", opt.Port, err)
	return nil
}

func sameStrings(a, b []string) bool {
	return strings.Join(a, "\x00") == strings.Join(b, "\x00") && len(a) == len(b)
}

// --- the chain ---------------------------------------------------------------------------------

func TestE2EShellThroughTwoJumpHosts(t *testing.T) {
	f := startFrontend(t)
	j1 := sshtest.Start(t, sshtest.Options{User: "j1", Password: "first-jump-pw"})
	j2 := sshtest.Start(t, sshtest.Options{User: "j2", Password: "second-jump-pw"})
	target := sshtest.Start(t, sshtest.Options{User: "tu", Password: "target-pw", Banner: "Authorized use only\n"})
	f.save(EditableConfig{
		Routes: []RouteDTO{{ID: "r", Name: "Two jumps", Hops: []EndpointDTO{
			login(j1, "j1", "first-jump-pw"), login(j2, "j2", "second-jump-pw"),
		}}},
		Servers: []ServerDTO{{EndpointDTO: login(target, "tu", "target-pw"), Name: "Target", Route: "r"}},
	})

	f.connect("s1", "Target", false)
	f.state("s1", session.StateConnecting)
	f.trust(j1, j2, target) // every hop is new: one question each, in the order of the chain
	f.state("s1", session.StateConnected)
	f.askedNothingMore() // the saved passwords were enough

	f.typeAndSee("s1", "hello")
	f.a.Resize("s1", 40, 120)
	if !strings.Contains(f.screen("s1"), "Authorized use only") {
		t.Errorf("the banner of the server is missing: %q", f.screen("s1"))
	}
	for _, srv := range []struct {
		s    *sshtest.Server
		want string
	}{{j1, "first-jump-pw"}, {j2, "second-jump-pw"}, {target, "target-pw"}} {
		if got := srv.s.Passwords(); !sameStrings(got, []string{srv.want}) {
			t.Errorf("port %d got the passwords %q, want only its own", srv.s.Port, got)
		}
		if srv.s.Logins() != 1 {
			t.Errorf("port %d: %d logins, want 1", srv.s.Port, srv.s.Logins())
		}
	}
	if n := len(f.knownHostsLines()); n != 3 {
		t.Errorf("known_hosts has %d keys, want 3", n)
	}

	f.a.Write("s1", "exit")
	if st := f.state("s1", session.StateClosed); !strings.Contains(st["message"], "3") {
		t.Errorf("the exit status of the shell is missing: %v", st)
	}
	f.wait("the end of the session", func() bool { return f.a.mgr.Active() == 0 })
	f.sawNoSecret("first-jump-pw", "second-jump-pw", "target-pw")
}

func TestE2EPanesBehindOneJumpHostShareItsConnection(t *testing.T) {
	f := startFrontend(t)
	jump := sshtest.Start(t, sshtest.Options{User: "ju", Password: "jump-pw"})
	a := sshtest.Start(t, sshtest.Options{User: "au", Password: "a-pw"})
	b := sshtest.Start(t, sshtest.Options{User: "bu", Password: "b-pw"})
	f.save(EditableConfig{
		Routes:       []RouteDTO{{ID: "r", Name: "Bastion", Hops: []EndpointDTO{login(jump, "ju", "jump-pw")}}},
		DefaultRoute: "r",
		Servers: []ServerDTO{
			{EndpointDTO: login(a, "au", "a-pw"), Name: "A"},
			{EndpointDTO: login(b, "bu", "b-pw"), Name: "B"},
		},
	})

	f.connect("sa", "A", false)
	f.trust(jump, a)
	f.state("sa", session.StateConnected)
	f.connect("sb", "B", false)
	f.trust(b) // the jump host is known and already logged in
	f.state("sb", session.StateConnected)
	if jump.Logins() != 1 {
		t.Errorf("the jump host saw %d logins, want one shared connection", jump.Logins())
	}

	// The first pane goes away; the second keeps the jump host.
	f.a.Close("sa")
	f.state("sa", session.StateClosed)
	f.typeAndSee("sb", "still here")

	// The jump host dies: what is behind it is lost, not closed.
	jump.Drop()
	f.state("sb", session.StateLost)
	f.sawNoSecret("jump-pw", "a-pw", "b-pw")
}

// --- reconnect ---------------------------------------------------------------------------------

func TestE2EReconnectAfterTheConnectionIsLost(t *testing.T) {
	f := startFrontend(t)
	jump := sshtest.Start(t, sshtest.Options{User: "ju", Password: "jump-pw"})
	target := sshtest.Start(t, sshtest.Options{User: "tu", Password: "target-pw"})
	f.save(EditableConfig{
		Routes:  []RouteDTO{{ID: "r", Name: "Bastion", Hops: []EndpointDTO{login(jump, "ju", "jump-pw")}}},
		Servers: []ServerDTO{{EndpointDTO: login(target, "tu", "target-pw"), Name: "Target", Route: "r"}},
	})
	f.connect("s1", "Target", false)
	f.trust(jump, target)
	f.state("s1", session.StateConnected)
	f.typeAndSee("s1", "before")

	target.Drop()
	f.state("s1", session.StateLost)

	// The page reconnects by itself: the keys are known and the passwords saved, so nobody is asked.
	f.connect("s2", "Target", true)
	f.state("s2", session.StateConnected)
	f.askedNothingMore()
	f.typeAndSee("s2", "after")

	// The server is gone for good: the automatic attempt fails as a network problem of that hop.
	target.Close()
	f.state("s2", session.StateLost)
	f.connect("s3", "Target", true)
	st := f.state("s3", session.StateFailed)
	if st["kind"] != "network" || !strings.Contains(st["hop"], fmt.Sprintf("tu@127.0.0.1:%d", target.Port)) {
		t.Errorf("want a network failure of the target, got %v", st)
	}
	f.askedNothingMore()
	f.sawNoSecret("jump-pw", "target-pw")
}

// The user types "exit" and the server hangs up at once: both the exit status and the closed connection
// arrive. That is a shell that ended, not a connection to restore.
func TestE2EExitFollowedByHangUpIsNotALostConnection(t *testing.T) {
	f := startFrontend(t)
	target := sshtest.Start(t, sshtest.Options{User: "tu", Password: "target-pw", Shell: func(s *sshtest.Server, ch ssh.Channel) {
		_, _ = ch.Read(make([]byte, 64))
		_, _ = ch.SendRequest("exit-status", false, ssh.Marshal(struct{ S uint32 }{0}))
		ch.Close()
		s.Drop()
	}})
	f.save(EditableConfig{Servers: []ServerDTO{{EndpointDTO: login(target, "tu", "target-pw"), Name: "Target", Route: catalog.RouteDirect}}})
	f.connect("s1", "Target", false)
	f.trust(target)
	f.state("s1", session.StateConnected)
	f.a.Write("s1", "exit\r")
	f.state("s1", session.StateClosed)
}

// --- host keys ---------------------------------------------------------------------------------

func TestE2EChangedHostKeyIsNeverAcceptedSilently(t *testing.T) {
	f := startFrontend(t)
	target := sshtest.Start(t, sshtest.Options{User: "tu", Password: "target-pw"})
	f.save(EditableConfig{Servers: []ServerDTO{{EndpointDTO: login(target, "tu", "target-pw"), Name: "Target", Route: catalog.RouteDirect}}})
	f.connect("s1", "Target", false)
	f.trust(target)
	f.state("s1", session.StateConnected)
	f.a.Close("s1")
	f.state("s1", session.StateClosed)
	before := f.knownHostsLines()

	// Another machine answers on the address now.
	target.Close()
	impostor := again(t, sshtest.Options{User: "tu", Password: "target-pw", Port: target.Port})
	oldFP, newFP := ssh.FingerprintSHA256(target.HostKey()), ssh.FingerprintSHA256(impostor.HostKey())

	var host string
	for i, auto := range []bool{false, true} {
		sid := fmt.Sprintf("changed%d", i)
		f.connect(sid, "Target", auto)
		st := f.state(sid, session.StateFailed)
		if st["kind"] != "hostkey_changed" || st["fingerprint"] != newFP || st["oldFingerprints"] != oldFP || st["knownHosts"] != f.knownHosts {
			t.Errorf("auto=%v: want a changed host key with both fingerprints, got %v", auto, st)
		}
		host = st["hostname"]
		f.askedNothingMore() // a changed key is not a question
	}
	if got := impostor.Passwords(); len(got) != 0 {
		t.Errorf("the saved password was sent to a server with a changed key: %q", got)
	}
	if impostor.Logins() != 0 {
		t.Error("a server with a changed key was logged in to")
	}
	if after := f.knownHostsLines(); !sameStrings(before, after) {
		t.Errorf("known_hosts changed by itself:\n%q\n%q", before, after)
	}

	// Only the user's decision replaces the key, and the new key is still a question.
	if err := f.a.ReplaceHostKey(host); err != nil {
		t.Fatal(err)
	}
	f.connect("s2", "Target", false)
	f.trust(impostor)
	f.state("s2", session.StateConnected)
	lines := f.knownHostsLines()
	if len(lines) != 1 || !strings.Contains(lines[0], base64.StdEncoding.EncodeToString(impostor.HostKey().Marshal())) {
		t.Errorf("known_hosts must hold the new key only: %q", lines)
	}
	f.sawNoSecret("target-pw")
}

func TestE2EChangedHostKeyOfAJumpHostStopsTheChain(t *testing.T) {
	f := startFrontend(t)
	jump := sshtest.Start(t, sshtest.Options{User: "ju", Password: "jump-pw"})
	target := sshtest.Start(t, sshtest.Options{User: "tu", Password: "target-pw"})
	f.save(EditableConfig{
		Routes:  []RouteDTO{{ID: "r", Name: "Bastion", Hops: []EndpointDTO{login(jump, "ju", "jump-pw")}}},
		Servers: []ServerDTO{{EndpointDTO: login(target, "tu", "target-pw"), Name: "Target", Route: "r"}},
	})
	f.connect("s1", "Target", false)
	f.trust(jump, target)
	f.state("s1", session.StateConnected)
	f.a.Close("s1")
	f.state("s1", session.StateClosed)
	f.wait("the end of the session", func() bool { return f.a.mgr.Active() == 0 })

	jump.Close()
	impostor := again(t, sshtest.Options{User: "ju", Password: "jump-pw", Port: jump.Port})
	f.connect("s2", "Target", false)
	st := f.state("s2", session.StateFailed)
	if st["kind"] != "hostkey_changed" || !strings.Contains(st["hop"], fmt.Sprintf("ju@127.0.0.1:%d", jump.Port)) {
		t.Errorf("want a changed host key of the jump host, got %v", st)
	}
	f.askedNothingMore()
	if len(impostor.Passwords()) != 0 || impostor.Logins() != 0 {
		t.Errorf("the jump host with a changed key was given a password: %q", impostor.Passwords())
	}
	if target.Logins() != 1 || len(target.Passwords()) != 1 {
		t.Errorf("the chain went on behind a jump host with a changed key: %d logins", target.Logins())
	}
}

func TestE2EDeclinedHostKeyStoresNothingAndSendsNoPassword(t *testing.T) {
	f := startFrontend(t)
	target := sshtest.Start(t, sshtest.Options{User: "tu", Password: "target-pw"})
	f.save(EditableConfig{Servers: []ServerDTO{{EndpointDTO: login(target, "tu", "target-pw"), Name: "Target", Route: catalog.RouteDirect}}})

	f.connect("s1", "Target", false)
	p := f.prompt("confirm")
	f.a.AnswerPrompt(p.ID, nil, false)
	f.state("s1", session.StateClosed) // "no" is the user giving up, not an error to show

	// An automatic attempt cannot ask, so it cannot trust a new key either.
	f.connect("s2", "Target", true)
	if st := f.state("s2", session.StateFailed); st["kind"] != "interactive" {
		t.Errorf("want a failure that needs the user, got %v", st)
	}
	f.askedNothingMore()

	if lines := f.knownHostsLines(); len(lines) != 0 {
		t.Errorf("a key nobody accepted was stored: %q", lines)
	}
	if len(target.Passwords()) != 0 || target.Logins() != 0 {
		t.Errorf("a password was sent to a server whose key nobody accepted: %q", target.Passwords())
	}
}

// --- passwords ---------------------------------------------------------------------------------

func TestE2EWrongPasswordIsNeverSentTwice(t *testing.T) {
	f := startFrontend(t)
	target := sshtest.Start(t, sshtest.Options{User: "tu", Password: "right-pw"})
	f.save(EditableConfig{Servers: []ServerDTO{{EndpointDTO: login(target, "tu", "stale-pw"), Name: "Target", Route: catalog.RouteDirect}}})
	id := f.serverID("Target")

	// By hand: the saved password is tried once, then the user is asked, and every further try is
	// something the user typed.
	f.connect("s1", "Target", false)
	f.trust(target)
	p := f.prompt("password")
	if got := target.Passwords(); !sameStrings(got, []string{"stale-pw"}) {
		t.Fatalf("before the first question the server must have seen the saved password once: %q", got)
	}
	f.a.AnswerPrompt(p.ID, []string{"typo-pw"}, true)
	p = f.prompt("password")
	f.a.AnswerPrompt(p.ID, []string{"right-pw"}, true)
	f.state("s1", session.StateConnected)
	if got := target.Passwords(); !sameStrings(got, []string{"stale-pw", "typo-pw", "right-pw"}) {
		t.Errorf("the server saw %q", got)
	}
	if saved, _ := f.a.RevealPassword(id); saved != "stale-pw" {
		t.Errorf("a typed password was saved without being asked for: %q", saved)
	}
	f.a.Close("s1")
	f.state("s1", session.StateClosed)

	// The user gives up: the session is closed, nothing more is sent.
	f.connect("s2", "Target", false)
	p = f.prompt("password")
	f.a.AnswerPrompt(p.ID, nil, false)
	f.state("s2", session.StateClosed)

	// Automatic: one try with the saved password, then a failure that says the user is needed.
	// Trying again would only repeat the same wrong password, and nobody may be asked.
	f.connect("s3", "Target", true)
	st := f.state("s3", session.StateFailed)
	if st["kind"] != "interactive" {
		t.Errorf("want a failure that needs the user, got %v", st)
	}
	f.askedNothingMore()
	if got := target.Passwords(); !sameStrings(got, []string{"stale-pw", "typo-pw", "right-pw", "stale-pw", "stale-pw"}) {
		t.Errorf("every attempt may send the saved password once; the server saw %q", got)
	}

	// What the user copies into a bug report has no secrets either.
	report := f.a.Diagnostics(id, st["kind"], st["hop"], st["message"], f.lastTrace(st["id"]))
	for _, secret := range []string{"stale-pw", "typo-pw", "right-pw"} {
		if strings.Contains(report, secret) {
			t.Errorf("the diagnostics contain the password %q:\n%s", secret, report)
		}
	}
	if !strings.Contains(report, fmt.Sprintf("tu@127.0.0.1:%d", target.Port)) || !strings.Contains(report, "failure: interactive") {
		t.Errorf("the diagnostics must name the server and the failure:\n%s", report)
	}
	f.sawNoSecret("stale-pw", "typo-pw", "right-pw")
}

// --- keys --------------------------------------------------------------------------------------

func TestE2EKeyWithPassphrase(t *testing.T) {
	f := startFrontend(t)
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	block, err := ssh.MarshalPrivateKeyWithPassphrase(priv, "", []byte("key-passphrase"))
	if err != nil {
		t.Fatal(err)
	}
	keyPath := filepath.Join(t.TempDir(), "id_test")
	if err := os.WriteFile(keyPath, pem.EncodeToMemory(block), 0o600); err != nil {
		t.Fatal(err)
	}
	accepted, err := ssh.NewPublicKey(pub)
	if err != nil {
		t.Fatal(err)
	}
	target := sshtest.Start(t, sshtest.Options{User: "tu", Keys: []ssh.PublicKey{accepted}})
	f.save(EditableConfig{Servers: []ServerDTO{{
		EndpointDTO: EndpointDTO{Host: "127.0.0.1", Port: target.Port, User: "tu", Auth: catalog.AuthKey, KeyPath: keyPath},
		Name:        "Target", Route: catalog.RouteDirect,
	}}})

	f.connect("s1", "Target", false)
	f.trust(target)
	p := f.prompt("password") // the passphrase of the key file
	if !strings.Contains(p.Text, filepath.Base(keyPath)) {
		t.Errorf("the question must name the key file: %q", p.Text)
	}
	f.a.AnswerPrompt(p.ID, []string{"key-passphrase"}, true)
	f.state("s1", session.StateConnected)
	f.typeAndSee("s1", "with a key")
	if got := target.Passwords(); len(got) != 0 {
		t.Errorf("key mode sent a password (the passphrase must stay on this machine): %q", got)
	}

	// An automatic attempt cannot ask for the passphrase.
	f.connect("s2", "Target", true)
	if st := f.state("s2", session.StateFailed); st["kind"] != "interactive" {
		t.Errorf("want a failure that needs the user, got %v", st)
	}
	f.askedNothingMore()
	f.sawNoSecret("key-passphrase")
}
