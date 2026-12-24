package sshchain

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"io"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"
)

// --- in-process SSH server: password auth, direct-tcpip, echo shell ---------

type testServer struct {
	ln   net.Listener
	port int
	key  ssh.Signer
}

func newSigner(t *testing.T) ssh.Signer {
	t.Helper()
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	s, err := ssh.NewSignerFromKey(priv)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func startServer(t *testing.T, user, pass string) *testServer {
	t.Helper()
	return startServerWith(t, user, pass, nil)
}

// startServerWith is startServer with a hook that may adjust the ssh server config.
func startServerWith(t *testing.T, user, pass string, tweak func(*ssh.ServerConfig)) *testServer {
	t.Helper()
	cfg := &ssh.ServerConfig{
		PasswordCallback: func(c ssh.ConnMetadata, p []byte) (*ssh.Permissions, error) {
			if c.User() == user && string(p) == pass {
				return nil, nil
			}
			return nil, errors.New("denied")
		},
	}
	if tweak != nil {
		tweak(cfg)
	}
	key := newSigner(t)
	cfg.AddHostKey(key)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	s := &testServer{ln: ln, port: ln.Addr().(*net.TCPAddr).Port, key: key}
	t.Cleanup(func() { ln.Close() })
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go serve(c, cfg)
		}
	}()
	return s
}

func serve(c net.Conn, cfg *ssh.ServerConfig) {
	sc, chans, reqs, err := ssh.NewServerConn(c, cfg)
	if err != nil {
		return
	}
	defer sc.Close()
	go ssh.DiscardRequests(reqs)
	for nc := range chans {
		switch nc.ChannelType() {
		case "direct-tcpip":
			var p struct {
				Host     string
				Port     uint32
				OrigHost string
				OrigPort uint32
			}
			if err := ssh.Unmarshal(nc.ExtraData(), &p); err != nil {
				nc.Reject(ssh.ConnectionFailed, "bad payload")
				continue
			}
			dst, err := net.Dial("tcp", net.JoinHostPort(p.Host, strconv.Itoa(int(p.Port))))
			if err != nil {
				nc.Reject(ssh.ConnectionFailed, err.Error())
				continue
			}
			ch, creqs, _ := nc.Accept()
			go ssh.DiscardRequests(creqs)
			go func() { io.Copy(dst, ch); dst.Close() }()
			go func() { io.Copy(ch, dst); ch.Close() }()
		case "session":
			ch, creqs, _ := nc.Accept()
			go func() {
				for r := range creqs {
					ok := r.Type == "pty-req" || r.Type == "shell" || r.Type == "window-change"
					if r.WantReply {
						r.Reply(ok, nil)
					}
					if r.Type == "shell" {
						go func() {
							buf := make([]byte, 256)
							for {
								n, err := ch.Read(buf)
								if err != nil {
									return
								}
								if bytes.Contains(buf[:n], []byte("exit")) {
									ch.SendRequest("exit-status", false, ssh.Marshal(struct{ S uint32 }{3}))
									ch.Close()
									return
								}
								ch.Write(append([]byte("got:"), buf[:n]...))
							}
						}()
					}
				}
			}()
		default:
			nc.Reject(ssh.UnknownChannelType, "no")
		}
	}
}

// --- fake prompter -----------------------------------------------------------

type fakePrompter struct {
	mu        sync.Mutex
	passwords []string // answers handed out in order
	passAsked []string
	confirms  int
	confirmOK bool
	cancel    bool
}

func (f *fakePrompter) Password(_ context.Context, prompt string) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.passAsked = append(f.passAsked, prompt)
	if f.cancel || len(f.passwords) == 0 {
		return "", ErrCancelled
	}
	p := f.passwords[0]
	f.passwords = f.passwords[1:]
	return p, nil
}

func (f *fakePrompter) Confirm(context.Context, string, string) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.confirms++
	return f.confirmOK, nil
}

func (f *fakePrompter) Questions(context.Context, string, string, []Question) ([]string, error) {
	return nil, ErrCancelled
}

func testOptions(t *testing.T) Options {
	dir := t.TempDir()
	return Options{
		KnownHostsPath: filepath.Join(dir, "known_hosts"),
		KeyPaths:       []string{filepath.Join(dir, "no-such-key")},
		DisableAgent:   true,
		DialTimeout:    5 * time.Second,
	}
}

func ctxT(t *testing.T) context.Context {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	t.Cleanup(cancel)
	return ctx
}

// --- tests -------------------------------------------------------------------

func TestChainSavedPasswordsAndShell(t *testing.T) {
	jump := startServer(t, "ju", "jpass")
	target := startServer(t, "tu", "tpass")
	opt := testOptions(t)
	p := &fakePrompter{confirmOK: true}

	jumps := []Hop{{Host: "127.0.0.1", Port: jump.port, User: "ju", Password: "jpass"}}
	tgt := Hop{Host: "127.0.0.1", Port: target.port, User: "tu", Password: "tpass"}

	conn, err := Dial(ctxT(t), jumps, tgt, p, opt)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if len(p.passAsked) != 0 {
		t.Errorf("saved passwords must not be prompted, asked: %v", p.passAsked)
	}
	if p.confirms != 2 {
		t.Errorf("want 2 host key confirmations, got %d", p.confirms)
	}
	kh, _ := os.ReadFile(opt.KnownHostsPath)
	if strings.Count(string(kh), "\n") != 2 {
		t.Errorf("known_hosts should have 2 lines:\n%s", kh)
	}

	var out safeBuffer
	term, done, err := conn.OpenShell(30, 100, &out)
	if err != nil {
		t.Fatal(err)
	}
	term.Write([]byte("hi"))
	waitFor(t, func() bool { return strings.Contains(out.String(), "got:hi") })
	if err := term.Resize(40, 120); err != nil {
		t.Error(err)
	}
	term.Write([]byte("exit"))
	select {
	case err := <-done:
		if code, ok := ExitCode(err); !ok || code != 3 {
			t.Errorf("exit code = %d ok=%v err=%v", code, ok, err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("shell did not end")
	}

	// Known hosts are now remembered: no new confirmations, and the algorithm
	// pinning path is exercised.
	conn2, err := Dial(ctxT(t), jumps, tgt, p, opt)
	if err != nil {
		t.Fatal(err)
	}
	conn2.Close()
	if p.confirms != 2 {
		t.Errorf("known hosts must not be confirmed again, confirms=%d", p.confirms)
	}
}

func TestWrongSavedPasswordFallsBackToPrompt(t *testing.T) {
	target := startServer(t, "tu", "right")
	p := &fakePrompter{confirmOK: true, passwords: []string{"right"}}
	conn, err := Dial(ctxT(t), nil, Hop{Host: "127.0.0.1", Port: target.port, User: "tu", Password: "wrong"}, p, testOptions(t))
	if err != nil {
		t.Fatal(err)
	}
	conn.Close()
	if len(p.passAsked) != 1 {
		t.Errorf("want one manual prompt after the saved password failed, got %v", p.passAsked)
	}
}

func TestCancelPrompt(t *testing.T) {
	target := startServer(t, "tu", "x")
	p := &fakePrompter{confirmOK: true, cancel: true}
	_, err := Dial(ctxT(t), nil, Hop{Host: "127.0.0.1", Port: target.port, User: "tu"}, p, testOptions(t))
	if !errors.Is(err, ErrCancelled) {
		t.Fatalf("want ErrCancelled, got %v", err)
	}
}

func TestDeclinedHostKey(t *testing.T) {
	target := startServer(t, "tu", "x")
	p := &fakePrompter{confirmOK: false}
	opt := testOptions(t)
	_, err := Dial(ctxT(t), nil, Hop{Host: "127.0.0.1", Port: target.port, User: "tu", Password: "x"}, p, opt)
	if err == nil {
		t.Fatal("expected error")
	}
	if kh, _ := os.ReadFile(opt.KnownHostsPath); len(kh) != 0 {
		t.Errorf("declined key must not be stored: %s", kh)
	}
}

func TestChangedHostKeyIsRejected(t *testing.T) {
	target := startServer(t, "tu", "x")
	opt := testOptions(t)
	other := newSigner(t)
	addr := net.JoinHostPort("127.0.0.1", strconv.Itoa(target.port))
	line := knownhosts.Line([]string{knownhosts.Normalize(addr)}, other.PublicKey()) + "\n"
	if err := os.WriteFile(opt.KnownHostsPath, []byte(line), 0o600); err != nil {
		t.Fatal(err)
	}
	p := &fakePrompter{confirmOK: true}
	_, err := Dial(ctxT(t), nil, Hop{Host: "127.0.0.1", Port: target.port, User: "tu", Password: "x"}, p, opt)
	if err == nil || !strings.Contains(err.Error(), "CHANGED") {
		t.Fatalf("want changed-key error, got %v", err)
	}
	if p.confirms != 0 {
		t.Error("a changed key must never be offered for confirmation")
	}
}

// A session is closed by the user and by its own end, often at the same moment (found by the race
// detector in the end-to-end tests).
func TestTerminalCloseFromSeveralGoroutines(t *testing.T) {
	target := startServer(t, "tu", "tpass")
	conn, err := Dial(ctxT(t), nil, Hop{Host: "127.0.0.1", Port: target.port, User: "tu", Password: "tpass"}, &fakePrompter{confirmOK: true}, testOptions(t))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	term, _, err := conn.OpenShell(24, 80, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = term.Close()
		}()
	}
	wg.Wait()
}

// --- helpers -----------------------------------------------------------------
type safeBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *safeBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}
func (s *safeBuffer) String() string { s.mu.Lock(); defer s.mu.Unlock(); return s.b.String() }

func waitFor(t *testing.T, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("condition not met in time")
}
