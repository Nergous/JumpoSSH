package sshchain

import (
	"context"
	"errors"
	"net"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"

	"jumpossh/internal/i18n"
)

// --- password change prompts ---------------------------------------------------

func TestIsPasswordChangePrompt(t *testing.T) {
	change := []string{
		"New password: ", "Enter new password:", "Retype new password: ", "(current) UNIX password: ",
		"Current password:", "Old password:", "Confirm password:", "Enter password again:",
		"Новый пароль (password):", "Старый password:", "Подтвердите password:", "Повторите password:",
	}
	for _, q := range change {
		if !isPasswordChangePrompt(q) {
			t.Errorf("%q must count as a password change prompt", q)
		}
	}
	plain := []string{"Password: ", "alice@host's password:", "Password for renewal-user:", "Verification code:"}
	for _, q := range plain {
		if isPasswordChangePrompt(q) {
			t.Errorf("%q must not count as a password change prompt", q)
		}
	}
}

type questionPrompter struct {
	mu      sync.Mutex
	asked   [][]Question
	answers []string
}

func (q *questionPrompter) Password(context.Context, string) (string, error) { return "", ErrCancelled }
func (q *questionPrompter) Confirm(context.Context, string, string) (bool, error) {
	return false, nil
}
func (q *questionPrompter) Questions(_ context.Context, _, _ string, qs []Question) ([]string, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.asked = append(q.asked, qs)
	out := make([]string, len(qs))
	for i := range qs {
		out[i] = q.answers[i%len(q.answers)]
	}
	return out, nil
}

func TestSavedPasswordNotSubmittedToChangePrompts(t *testing.T) {
	qp := &questionPrompter{answers: []string{"typed"}}
	a := newAuthenticator(qp, Options{})
	saved := &savedSecret{value: "saved-pw"}
	got, err := a.interactive(context.Background(), "u@h:22", saved, "change", "",
		[]string{"Current password: ", "New password: ", "Retype new password: "}, []bool{false, false, false})
	if err != nil {
		t.Fatal(err)
	}
	for i, v := range got {
		if v == "saved-pw" {
			t.Errorf("answer %d is the saved password", i)
		}
	}
	if len(qp.asked) != 1 || len(qp.asked[0]) != 3 {
		t.Fatalf("all three questions must go to the user: %+v", qp.asked)
	}
	if _, ok := saved.take(); !ok {
		t.Error("the saved password must stay unused for a later plain prompt")
	}

	// A plain password question still takes it.
	saved = &savedSecret{value: "saved-pw"}
	got, err = a.interactive(context.Background(), "u@h:22", saved, "", "", []string{"Password: "}, []bool{false})
	if err != nil || len(got) != 1 || got[0] != "saved-pw" {
		t.Errorf("plain prompt: %v %v", got, err)
	}
}

// --- key passphrase prompt does not hold the authenticator lock ------------------

func TestPassphrasePromptDoesNotHoldAuthLock(t *testing.T) {
	path, _ := writeKey(t, t.TempDir(), "k", "pp")
	var a *authenticator
	p := &scriptPrompter{}
	p.onPassword = func(string, int) (string, error) {
		done := make(chan struct{})
		go func() { a.clearErr(); _ = a.takeErr(); a.close(); close(done) }()
		select {
		case <-done:
		case <-time.After(3 * time.Second):
			t.Error("authenticator lock is held while the passphrase is asked")
		}
		return "pp", nil
	}
	a = newAuthenticator(p, Options{KeyPaths: []string{path}, DisableAgent: true})
	signers, err := a.keySigners(context.Background(), Hop{}, authAuto)
	if err != nil || len(signers) != 1 {
		t.Fatalf("signers=%d err=%v", len(signers), err)
	}
	// Cached: the second call must not ask again.
	if _, err := a.keySigners(context.Background(), Hop{}, authAuto); err != nil || len(p.askedList()) != 1 {
		t.Errorf("asked %v err %v", p.askedList(), err)
	}
}

// --- hop validation ------------------------------------------------------------

func TestValidateHopsRejectsBadEndpoint(t *testing.T) {
	ok := Hop{Host: "example.com", User: "u", Port: 22}
	if err := validateHops([]Hop{ok}); err != nil {
		t.Fatalf("valid hop: %v", err)
	}
	bad := map[string]Hop{
		"host":        {Host: "bad host!", User: "u", Port: 22},
		"empty host":  {Host: "", User: "u", Port: 22},
		"option host": {Host: "-oProxyCommand=x", User: "u", Port: 22},
		"user":        {Host: "h", User: "u v", Port: 22},
		"port":        {Host: "h", User: "u", Port: 0},
		"big port":    {Host: "h", User: "u", Port: 70000},
	}
	for name, h := range bad {
		if err := validateHops([]Hop{ok, h}); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	if _, err := Dial(context.Background(), []Hop{bad["host"]}, ok, &fakePrompter{}, testOptions(t)); err == nil {
		t.Error("Dial accepted a bad jump host")
	}
}

// --- host key confirmation -----------------------------------------------------

// blockingPrompter blocks Confirm until release is closed (or ctx ends when honourCtx).
type blockingPrompter struct {
	fakePrompter
	started   chan struct{}
	release   chan struct{}
	honourCtx bool
	once      sync.Once
}

func newBlockingPrompter(honourCtx bool) *blockingPrompter {
	return &blockingPrompter{started: make(chan struct{}), release: make(chan struct{}), honourCtx: honourCtx}
}

func (b *blockingPrompter) Confirm(ctx context.Context, _, _ string) (bool, error) {
	b.once.Do(func() { close(b.started) })
	if b.honourCtx {
		select {
		case <-b.release:
			return true, nil
		case <-ctx.Done():
			return false, ErrCancelled
		}
	}
	<-b.release
	return true, nil
}

func TestKnownHostsLockNotHeldWhileAsking(t *testing.T) {
	newHost := startServer(t, "tu", "pw")
	oldHost := startServer(t, "tu", "pw")
	opt := testOptions(t)

	// Trust oldHost first.
	c, err := Dial(ctxT(t), nil, Hop{Host: "127.0.0.1", Port: oldHost.port, User: "tu", Password: "pw"}, &fakePrompter{confirmOK: true}, opt)
	if err != nil {
		t.Fatal(err)
	}
	c.Close()

	bp := newBlockingPrompter(true)
	t.Cleanup(func() { close(bp.release) })
	errc := make(chan error, 1)
	go func() {
		c, err := Dial(ctxT(t), nil, Hop{Host: "127.0.0.1", Port: newHost.port, User: "tu", Password: "pw"}, bp, opt)
		if c != nil {
			c.Close()
		}
		errc <- err
	}()
	select {
	case <-bp.started:
	case <-time.After(5 * time.Second):
		t.Fatal("the confirmation never started")
	}

	// A known host connects while the question is open.
	done := make(chan error, 1)
	go func() {
		c, err := Dial(ctxT(t), nil, Hop{Host: "127.0.0.1", Port: oldHost.port, User: "tu", Password: "pw"}, &fakePrompter{}, opt)
		if c != nil {
			c.Close()
		}
		done <- err
	}()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("known host: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("a known host waits behind an open host key question")
	}
	// The lock itself is free too.
	unlock, err := lockKnownHosts(ctxT(t), opt.KnownHostsPath)
	if err != nil {
		t.Fatal(err)
	}
	unlock()
	_ = errc
}

func TestConfirmTimeoutRejectsKey(t *testing.T) {
	old := confirmTimeout
	confirmTimeout = 200 * time.Millisecond
	t.Cleanup(func() { confirmTimeout = old })

	for name, honour := range map[string]bool{"prompter honours ctx": true, "prompter ignores ctx": false} {
		t.Run(name, func(t *testing.T) {
			srv := startServer(t, "tu", "pw")
			opt := testOptions(t)
			bp := newBlockingPrompter(honour)
			t.Cleanup(func() { close(bp.release) })
			start := time.Now()
			_, err := Dial(ctxT(t), nil, Hop{Host: "127.0.0.1", Port: srv.port, User: "tu", Password: "pw"}, bp, opt)
			if err == nil {
				t.Fatal("key accepted without an answer")
			}
			if errors.Is(err, ErrCancelled) || !strings.Contains(err.Error(), i18n.T("hostkey.confirm_timeout")) {
				t.Errorf("want the confirmation timeout error, got %v", err)
			}
			if time.Since(start) > 5*time.Second {
				t.Errorf("took %v", time.Since(start))
			}
			if kh, _ := os.ReadFile(opt.KnownHostsPath); len(strings.TrimSpace(string(kh))) != 0 {
				t.Errorf("a rejected key was stored: %s", kh)
			}
		})
	}
}

// --- jump hop dial timeout -----------------------------------------------------

// startHangingJump starts an SSH server that accepts logins but never answers a
// direct-tcpip channel request.
func startHangingJump(t *testing.T) *testServer {
	t.Helper()
	cfg := &ssh.ServerConfig{PasswordCallback: func(ssh.ConnMetadata, []byte) (*ssh.Permissions, error) { return nil, nil }}
	key := newSigner(t)
	cfg.AddHostKey(key)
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
				sc, chans, reqs, err := ssh.NewServerConn(c, cfg)
				if err != nil {
					return
				}
				defer sc.Close()
				go ssh.DiscardRequests(reqs)
				for range chans { // never accepted, never rejected
				}
			}()
		}
	}()
	return &testServer{ln: ln, port: ln.Addr().(*net.TCPAddr).Port, key: key}
}

func TestSecondHopDialHasTimeout(t *testing.T) {
	jump := startHangingJump(t)
	opt := testOptions(t)
	opt.DialTimeout = 300 * time.Millisecond
	start := time.Now()
	_, err := Dial(ctxT(t), []Hop{{Host: "127.0.0.1", Port: jump.port, User: "ju", Password: "x"}},
		Hop{Host: "127.0.0.1", Port: 9, User: "tu", Password: "x"}, &fakePrompter{confirmOK: true}, opt)
	if err == nil {
		t.Fatal("expected a timeout")
	}
	if !strings.Contains(err.Error(), i18n.T("ssh.dial_timeout")) {
		t.Errorf("unexpected error: %v", err)
	}
	if time.Since(start) > 5*time.Second {
		t.Errorf("took %v", time.Since(start))
	}
}
