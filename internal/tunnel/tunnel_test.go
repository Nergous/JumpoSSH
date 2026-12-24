package tunnel

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"
	"sync"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"

	"jumpossh/internal/sshtest"
)

// fixture is a Hub over real SSH connections to a server of the test.
type fixture struct {
	t   *testing.T
	srv *sshtest.Server
	hub *Hub

	mu      sync.Mutex
	clients map[string]*ssh.Client
	rules   []Rule
	ruleErr error
	events  int
}

const srvID = "srv"

func setup(t *testing.T, opt sshtest.Options, rules ...Rule) *fixture {
	t.Helper()
	opt.User, opt.Password = "tu", "tp"
	f := &fixture{t: t, srv: sshtest.Start(t, opt), clients: map[string]*ssh.Client{}, rules: rules}
	f.hub = &Hub{
		SSH: func(sid string) (*ssh.Client, error) {
			f.mu.Lock()
			defer f.mu.Unlock()
			if c := f.clients[sid]; c != nil {
				return c, nil
			}
			return nil, errors.New("not connected")
		},
		Rules: func(string) ([]Rule, error) {
			f.mu.Lock()
			defer f.mu.Unlock()
			return append([]Rule(nil), f.rules...), f.ruleErr
		},
		Emit: func(name string, p any) {
			if name != "tunnel:state" || p.(Event).Server != srvID {
				t.Errorf("event %s %v", name, p)
			}
			f.mu.Lock()
			f.events++
			f.mu.Unlock()
		},
	}
	t.Cleanup(f.hub.CloseAll)
	return f
}

func (f *fixture) connect(sid string) {
	f.t.Helper()
	c, err := ssh.Dial("tcp", f.srv.Addr(), &ssh.ClientConfig{
		User: "tu", Auth: []ssh.AuthMethod{ssh.Password("tp")}, HostKeyCallback: ssh.FixedHostKey(f.srv.HostKey()), Timeout: 5 * time.Second,
	})
	if err != nil {
		f.t.Fatal(err)
	}
	f.t.Cleanup(func() { c.Close() })
	f.mu.Lock()
	f.clients[sid] = c
	f.mu.Unlock()
	f.hub.Open(sid, srvID)
	f.hub.Connected(sid)
}

// end closes a session the way session.Manager does: the connection first, then OnEnd.
func (f *fixture) end(sid string, lost bool) {
	f.mu.Lock()
	c := f.clients[sid]
	delete(f.clients, sid)
	f.mu.Unlock()
	c.Close()
	f.hub.Drop(sid, lost)
}

func (f *fixture) setRules(rules ...Rule) {
	f.mu.Lock()
	f.rules = rules
	f.mu.Unlock()
	f.hub.Refresh()
}

func (f *fixture) status(id string) Status {
	for _, s := range f.hub.List(srvID) {
		if s.ID == id {
			return s
		}
	}
	return Status{ID: id, State: StateOff}
}

func (f *fixture) wait(id, state string) Status {
	f.t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if s := f.status(id); s.State == state {
			return s
		}
		time.Sleep(5 * time.Millisecond)
	}
	f.t.Fatalf("tunnel %s is %+v, want %s", id, f.status(id), state)
	return Status{}
}

func (f *fixture) waitError(id, part string) {
	f.t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if s := f.status(id); s.State == StateOn && (part == "") == (s.Error == "") && strings.Contains(s.Error, part) {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	f.t.Fatalf("tunnel %s is %+v, want an error with %q", id, f.status(id), part)
}

func freePort(t *testing.T) int {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	return ln.Addr().(*net.TCPAddr).Port
}

// answerer is a service that reads to the end of the request and only then answers: it needs half-closed
// connections to be passed on.
func answerer(t *testing.T) int {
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
			go func() {
				defer c.Close()
				b, _ := io.ReadAll(c)
				fmt.Fprintf(c, "%d bytes", len(b))
			}()
		}
	}()
	return ln.Addr().(*net.TCPAddr).Port
}

func dial(t *testing.T, port int) *net.TCPConn {
	t.Helper()
	c, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", port), 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	_ = c.SetDeadline(time.Now().Add(10 * time.Second))
	return c.(*net.TCPConn)
}

func ask(t *testing.T, c *net.TCPConn, size int) string {
	t.Helper()
	if _, err := c.Write(make([]byte, size)); err != nil {
		t.Fatal(err)
	}
	if err := c.CloseWrite(); err != nil {
		t.Fatal(err)
	}
	b, err := io.ReadAll(c)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func portFree(port int) bool {
	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return false
	}
	ln.Close()
	return true
}

func waitFree(t *testing.T, port int) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for !portFree(port) {
		if time.Now().After(deadline) {
			t.Fatalf("port %d is still listened on", port)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func local(t *testing.T, target int) Rule {
	return Rule{ID: "l", Type: Local, BindHost: "127.0.0.1", BindPort: freePort(t), Host: "127.0.0.1", Port: target, Auto: true}
}

func TestLocalAndRemoteForward(t *testing.T) {
	target := answerer(t)
	for _, typ := range []string{Local, Remote} {
		t.Run(typ, func(t *testing.T) {
			r := Rule{ID: "x", Type: typ, BindHost: "127.0.0.1", BindPort: freePort(t), Host: "127.0.0.1", Port: target, Auto: true}
			f := setup(t, sshtest.Options{}, r)
			f.connect("s1")
			f.wait("x", StateOn)
			var wg sync.WaitGroup
			for i := range 20 {
				c := dial(t, r.BindPort)
				wg.Add(1)
				go func() {
					defer wg.Done()
					if got, want := ask(t, c, i*10_000), fmt.Sprintf("%d bytes", i*10_000); got != want {
						t.Errorf("answer %q, want %q", got, want)
					}
				}()
			}
			wg.Wait()

			open := dial(t, r.BindPort)
			if err := f.hub.Switch(srvID, "x", false); err != nil {
				t.Fatal(err)
			}
			if _, err := io.ReadAll(open); err != nil {
				var ne net.Error
				if errors.As(err, &ne) && ne.Timeout() {
					t.Error("a connection outlived its tunnel")
				}
			}
			waitFree(t, r.BindPort)
			if s := f.status("x"); s.State != StateOff {
				t.Errorf("status %+v", s)
			}
		})
	}
}

func TestTargetThatDoesNotAnswerIsReported(t *testing.T) {
	r := local(t, freePort(t)) // nobody listens there
	f := setup(t, sshtest.Options{}, r)
	f.connect("s1")
	f.wait("l", StateOn)
	_, _ = io.ReadAll(dial(t, r.BindPort))
	f.waitError("l", fmt.Sprint(r.Port))

	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", r.Port))
	if err != nil {
		t.Skip(err)
	}
	defer ln.Close()
	dial(t, r.BindPort)
	f.waitError("l", "") // it answers now: the old error is gone
}

func TestServerThatForbidsForwarding(t *testing.T) {
	r := local(t, 1)
	rem := Rule{ID: "r", Type: Remote, BindHost: "127.0.0.1", BindPort: freePort(t), Host: "127.0.0.1", Port: 1, Auto: true}
	f := setup(t, sshtest.Options{NoForwarding: true}, r, rem)
	f.connect("s1")
	f.wait("l", StateOn)
	_, _ = io.ReadAll(dial(t, r.BindPort))
	f.waitError("l", "AllowTcpForwarding")
	if s := f.wait("r", StateFailed); !strings.Contains(s.Error, fmt.Sprint(rem.BindPort)) {
		t.Errorf("error %q", s.Error)
	}
}

func TestBusyPortAndAnotherTry(t *testing.T) {
	r := local(t, answerer(t))
	ln, err := net.Listen("tcp", r.listenAddr())
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	f := setup(t, sshtest.Options{}, r)
	f.connect("s1")
	if s := f.wait("l", StateFailed); !strings.Contains(s.Error, r.listenAddr()+" is already used") {
		t.Errorf("error %q", s.Error)
	}
	ln.Close()
	f.hub.Refresh()
	if s := f.status("l"); s.State != StateFailed {
		t.Errorf("tried again without being asked: %+v", s)
	}
	if err := f.hub.Switch(srvID, "l", true); err != nil {
		t.Fatal(err)
	}
	f.wait("l", StateOn)
}

// Two panes of one server share the tunnel, and it survives the one it runs over.
func TestTunnelMovesToAnotherSession(t *testing.T) {
	r := local(t, answerer(t))
	f := setup(t, sshtest.Options{}, r)
	f.connect("s1")
	f.connect("s2")
	f.wait("l", StateOn)
	f.end("s1", false)
	f.wait("l", StateOn)
	if got := ask(t, dial(t, r.BindPort), 3); got != "3 bytes" {
		t.Fatalf("answer %q", got)
	}
	f.end("s2", false)
	waitFree(t, r.BindPort)
	if len(f.hub.servers) != 0 || len(f.hub.owner) != 0 {
		t.Errorf("left behind: %v %v", f.hub.servers, f.hub.owner)
	}
}

func TestSwitchIsRememberedOnlyOverALostConnection(t *testing.T) {
	auto, manual := local(t, 1), local(t, 1)
	manual.ID, manual.Auto = "m", false
	f := setup(t, sshtest.Options{}, auto, manual)
	if err := f.hub.Switch(srvID, "m", true); err == nil {
		t.Error("switched on without a connection")
	}
	f.connect("s1")
	f.wait("l", StateOn)
	if s := f.status("m"); s.State != StateOff {
		t.Fatalf("a manual tunnel started: %+v", s)
	}
	if err := f.hub.Switch(srvID, "nothing", true); err == nil {
		t.Error("an unknown tunnel was switched on")
	}
	for id, on := range map[string]bool{"m": true, "l": false} {
		if err := f.hub.Switch(srvID, id, on); err != nil {
			t.Fatal(err)
		}
	}
	f.wait("m", StateOn)

	f.end("s1", true)
	// An attempt to reconnect that fails changes nothing.
	f.hub.Open("s2", srvID)
	f.hub.Drop("s2", false)
	f.connect("s3")
	f.wait("m", StateOn)
	if s := f.status("l"); s.State != StateOff {
		t.Errorf("switched off, but back after a reconnect: %+v", s)
	}

	f.end("s3", false)
	f.connect("s4")
	f.wait("l", StateOn)
	if s := f.status("m"); s.State != StateOff {
		t.Errorf("a manual tunnel came back with a new session: %+v", s)
	}
}

func TestEditedRules(t *testing.T) {
	r := local(t, answerer(t))
	f := setup(t, sshtest.Options{}, r)
	f.connect("s1")
	f.wait("l", StateOn)
	kept := dial(t, r.BindPort)

	other := local(t, 1)
	other.ID = "o"
	r.Auto = false // not a reason to restart it... but nobody asked for it by hand either
	r2 := r
	r2.Auto = true
	f.setRules(r2, other)
	f.wait("o", StateOn)
	if got := ask(t, kept, 5); got != "5 bytes" {
		t.Errorf("an unchanged tunnel was cut: %q", got)
	}

	// The same port with another target: the old listener has to go first.
	r2.Port = answerer(t)
	for range 20 {
		r2.Port, r.Port = r.Port, r2.Port
		f.setRules(r2, other)
	}
	f.wait("l", StateOn)
	if got := ask(t, dial(t, r.BindPort), 7); got != "7 bytes" {
		t.Errorf("answer %q", got)
	}

	f.mu.Lock()
	f.ruleErr = errors.New("unreadable")
	f.mu.Unlock()
	f.hub.Refresh()
	f.wait("l", StateOn)
	f.mu.Lock()
	f.ruleErr = nil
	f.mu.Unlock()
	f.setRules()
	waitFree(t, r.BindPort)
	waitFree(t, other.BindPort)
}

func TestChangedRemoteTunnelKeepsItsPort(t *testing.T) {
	r := Rule{ID: "r", Type: Remote, BindHost: "127.0.0.1", BindPort: freePort(t), Host: "127.0.0.1", Port: answerer(t), Auto: true}
	f := setup(t, sshtest.Options{}, r)
	f.connect("s1")
	f.wait("r", StateOn)
	for range 10 {
		r.Host = map[string]string{"127.0.0.1": "localhost", "localhost": "127.0.0.1"}[r.Host]
		f.setRules(r)
		f.wait("r", StateOn)
	}
	if got := ask(t, dial(t, r.BindPort), 4); got != "4 bytes" {
		t.Errorf("answer %q", got)
	}
}

func TestSocksProxy(t *testing.T) {
	target := answerer(t)
	r := Rule{ID: "d", Type: Dynamic, BindHost: "127.0.0.1", BindPort: freePort(t), Auto: true}
	f := setup(t, sshtest.Options{}, r)
	f.connect("s1")
	f.wait("d", StateOn)
	port := func(p int) string { return string([]byte{byte(p >> 8), byte(p)}) }
	const hello, ok = "\x05\x01\x00", "\x05\x00"

	request := func(raw string) (*net.TCPConn, *bufio.Reader, string) {
		c := dial(t, r.BindPort)
		if _, err := io.WriteString(c, raw); err != nil {
			t.Fatal(err)
		}
		br := bufio.NewReader(c)
		got := make([]byte, 12)
		n, _ := io.ReadFull(br, got)
		return c, br, string(got[:n])
	}
	for name, addr := range map[string]string{"IPv4": "\x01\x7f\x00\x00\x01", "name": "\x03\x09localhost"} {
		c, br, got := request(hello + "\x05\x01\x00" + addr + port(target))
		if want := ok + "\x05\x00\x00\x01\x00\x00\x00\x00\x00\x00"; got != want {
			t.Fatalf("%s: reply %q", name, got)
		}
		_, _ = io.WriteString(c, "12345")
		_ = c.CloseWrite()
		if b, _ := io.ReadAll(br); string(b) != "5 bytes" {
			t.Errorf("%s: answer %q", name, b)
		}
	}

	for name, tc := range map[string]struct{ raw, want string }{
		"nobody there":       {hello + "\x05\x01\x00\x01\x7f\x00\x00\x01" + port(freePort(t)), ok + "\x05\x05\x00\x01"},
		"BIND":               {hello + "\x05\x02\x00\x01\x7f\x00\x00\x01" + port(target), ok + "\x05\x07\x00\x01"},
		"bad address kind":   {hello + "\x05\x01\x00\x09", ok + "\x05\x08\x00\x01"},
		"password only":      {"\x05\x01\x02", "\x05\xff"},
		"SOCKS4":             {"\x04\x01\x00\x50\x7f\x00\x00\x01\x00", ""},
		"HTTP":               {"GET / HTTP/1.1\r\n\r\n", ""},
		"version slips away": {hello + "\x04\x01\x00\x01\x7f\x00\x00\x01" + port(target), ok},
	} {
		if _, _, got := request(tc.raw); !strings.HasPrefix(got, tc.want) || (len(tc.want) <= 2 && got != tc.want) {
			t.Errorf("%s: reply %q, want %q", name, got, tc.want)
		}
	}
	// One address of many that does not answer is not a fault of the tunnel.
	if s := f.status("d"); s.State != StateOn || s.Error != "" {
		t.Errorf("status %+v", s)
	}
}
