package sshchain

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/crypto/ssh"
)

func hopOf(srv *testServer, user string) Hop {
	return Hop{Host: "127.0.0.1", Port: srv.port, User: user}
}

// Auth "password" must never touch the agent or the key files.
func TestPasswordOnlyNeverTriesKeys(t *testing.T) {
	dir := t.TempDir()
	keyPath, pub := writeKey(t, dir, "id", "")
	var log authLog
	srv := startServerWith(t, "tu", "pw", recordAuth(&log, pub))
	opt := testOptions(t)
	opt.KeyPaths = []string{keyPath} // valid and accepted, yet must stay unused

	h := hopOf(srv, "tu")
	h.Auth, h.Password = "password", "pw"
	conn, err := Dial(ctxT(t), nil, h, &fakePrompter{confirmOK: true}, opt)
	if err != nil {
		t.Fatal(err)
	}
	conn.Close()
	if log.keys.Load() != 0 {
		t.Errorf("password mode made %d public key attempts", log.keys.Load())
	}

	// Sanity check of the recorder: auto mode does use the key file.
	h.Auth, h.Password = "auto", ""
	conn, err = Dial(ctxT(t), nil, h, &fakePrompter{confirmOK: true}, opt)
	if err != nil {
		t.Fatal(err)
	}
	conn.Close()
	if log.keys.Load() == 0 {
		t.Error("auto mode must try the key file")
	}
}

func TestKeyOnlyWithKeyPath(t *testing.T) {
	dir := t.TempDir()
	keyPath, pub := writeKey(t, dir, "id_special", "")
	var log authLog
	srv := startServerWith(t, "tu", "pw", recordAuth(&log, pub))
	opt := testOptions(t) // KeyPaths point to a missing file, the agent is off

	h := hopOf(srv, "tu")
	h.Auth, h.KeyPath, h.Password = "key", keyPath, "pw"
	p := &fakePrompter{confirmOK: true}
	conn, err := Dial(ctxT(t), nil, h, p, opt)
	if err != nil {
		t.Fatal(err)
	}
	conn.Close()
	if log.passwords.Load() != 0 {
		t.Error("key mode must not try passwords")
	}
	if len(p.passAsked) != 0 {
		t.Errorf("unexpected prompts: %v", p.passAsked)
	}
}

// KeyPath replaces the default key files instead of adding to them.
func TestKeyPathIgnoresDefaultKeys(t *testing.T) {
	dir := t.TempDir()
	defPath, defPub := writeKey(t, dir, "default", "")
	ownPath, _ := writeKey(t, dir, "own", "")
	var log authLog
	srv := startServerWith(t, "tu", "pw", recordAuth(&log, defPub)) // only the default key is accepted
	opt := testOptions(t)
	opt.KeyPaths = []string{defPath}

	h := hopOf(srv, "tu")
	h.Auth, h.KeyPath = "key", ownPath
	_, err := Dial(ctxT(t), nil, h, &fakePrompter{confirmOK: true}, opt)
	if err == nil {
		t.Fatal("the default key must not be offered when KeyPath is set")
	}
	if log.keys.Load() != 1 {
		t.Errorf("exactly the KeyPath key must be offered, got %d attempts", log.keys.Load())
	}
}

func TestKeyModeMissingKeyPathFailsClearly(t *testing.T) {
	srv := startServerWith(t, "tu", "pw", recordAuth(&authLog{}))
	missing := filepath.Join(t.TempDir(), "nope", "id_ed25519")
	h := hopOf(srv, "tu")
	h.Auth, h.KeyPath, h.Password = "key", missing, "pw"
	p := &fakePrompter{confirmOK: true}
	_, err := Dial(ctxT(t), nil, h, p, testOptions(t))
	if err == nil {
		t.Fatal("expected an error")
	}
	if errors.Is(err, ErrCancelled) {
		t.Fatalf("a missing key is not a cancellation: %v", err)
	}
	if !strings.Contains(err.Error(), missing) || !strings.Contains(err.Error(), "127.0.0.1") {
		t.Errorf("error must name the key file and the hop: %v", err)
	}
	if len(p.passAsked) != 0 {
		t.Errorf("no password may be asked in key mode: %v", p.passAsked)
	}
}

// In auto mode an unreadable KeyPath is skipped silently and the password works.
func TestAutoModeMissingKeyPathFallsBackToPassword(t *testing.T) {
	srv := startServer(t, "tu", "pw")
	h := hopOf(srv, "tu")
	h.KeyPath, h.Password = filepath.Join(t.TempDir(), "nope"), "pw"
	conn, err := Dial(ctxT(t), nil, h, &fakePrompter{confirmOK: true}, testOptions(t))
	if err != nil {
		t.Fatal(err)
	}
	conn.Close()
}

func TestRelativeKeyPathAndUnknownModeRejected(t *testing.T) {
	h := Hop{Host: "127.0.0.1", Port: 1, User: "u", Auth: "auto", KeyPath: filepath.Join("keys", "id")}
	_, err := Dial(ctxT(t), nil, h, &fakePrompter{}, testOptions(t))
	if err == nil || !strings.Contains(err.Error(), "absolute") {
		t.Fatalf("relative key path must be rejected, got %v", err)
	}
	h = Hop{Host: "127.0.0.1", Port: 1, User: "u", Auth: "magic"}
	_, err = Dial(ctxT(t), nil, h, &fakePrompter{}, testOptions(t))
	if err == nil || !strings.Contains(err.Error(), "magic") {
		t.Fatalf("unknown auth mode must be rejected, got %v", err)
	}
	if _, err := parseAuthMode(" KEY "); err != nil {
		t.Errorf("mode names are case-insensitive: %v", err)
	}
}

func TestExpandKeyPath(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip("no home directory")
	}
	for in, want := range map[string]string{
		"~/.ssh/id_x":            filepath.Join(home, ".ssh", "id_x"),
		`~\.ssh\id_x`:            filepath.Join(home, ".ssh", "id_x"),
		"~":                      home,
		filepath.Join(home, "k"): filepath.Join(home, "k"),
	} {
		got, err := expandKeyPath(in)
		if err != nil || got != want {
			t.Errorf("expandKeyPath(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	if _, err := expandKeyPath("id_rsa"); err == nil {
		t.Error("a relative path must be rejected")
	}
}

type namedSigner struct {
	ssh.Signer
	name string
}

func TestOrderSigners(t *testing.T) {
	mk := func(prefix string, n int) []ssh.Signer {
		var out []ssh.Signer
		for i := 0; i < n; i++ {
			out = append(out, namedSigner{name: prefix + string(rune('0'+i))})
		}
		return out
	}
	names := func(s []ssh.Signer) string {
		var b strings.Builder
		for _, x := range s {
			b.WriteString(x.(namedSigner).name + " ")
		}
		return b.String()
	}
	if got := names(orderSigners(mk("a", 2), mk("f", 1))); got != "a0 a1 f0 " {
		t.Errorf("few agent keys go first: %q", got)
	}
	if got := names(orderSigners(mk("a", 6), mk("f", 1))); got != "f0 a0 a1 a2 a3 a4 a5 " {
		t.Errorf("many agent keys go after key files, all kept: %q", got)
	}
}

// --- passphrases ------------------------------------------------------------------

func TestWrongPassphraseAsksAgain(t *testing.T) {
	dir := t.TempDir()
	keyPath, pub := writeKey(t, dir, "id", "good")
	srv := startServerWith(t, "tu", "pw", recordAuth(&authLog{}, pub))
	opt := testOptions(t)
	opt.KeyPaths = []string{keyPath}
	p := &scriptPrompter{confirmOK: true, onPassword: func(_ string, n int) (string, error) {
		if n == 0 {
			return "bad", nil
		}
		return "good", nil
	}}
	conn, err := Dial(ctxT(t), nil, hopOf(srv, "tu"), p, opt)
	if err != nil {
		t.Fatal(err)
	}
	conn.Close()
	asked := p.askedList()
	if len(asked) != 2 || asked[0] == asked[1] {
		t.Fatalf("want two different prompts (the 2nd says the passphrase was wrong), got %q", asked)
	}
}

func TestPassphraseGivenUpAfterThreeWrongTries(t *testing.T) {
	dir := t.TempDir()
	keyPath, pub := writeKey(t, dir, "id", "good")
	srv := startServerWith(t, "tu", "pw", recordAuth(&authLog{}, pub))
	opt := testOptions(t)
	opt.KeyPaths = []string{keyPath}
	p := &scriptPrompter{confirmOK: true, onPassword: func(_ string, n int) (string, error) {
		if n < 3 {
			return "bad", nil
		}
		return "pw", nil // the 4th prompt is the login password
	}}
	conn, err := Dial(ctxT(t), nil, hopOf(srv, "tu"), p, opt)
	if err != nil {
		t.Fatalf("after 3 wrong passphrases the key is skipped and the password is used: %v", err)
	}
	conn.Close()
	asked := p.askedList()
	if len(asked) != 4 || !strings.HasSuffix(asked[3], "password:") {
		t.Fatalf("prompts = %q", asked)
	}
}

// A cancelled passphrase skips the key; a later genuine failure must not be
// reported as "cancelled".
func TestCancelledPassphraseDoesNotMaskAuthFailure(t *testing.T) {
	dir := t.TempDir()
	keyPath, _ := writeKey(t, dir, "id", "good")
	srv := startServerWith(t, "tu", "right", recordAuth(&authLog{}))
	opt := testOptions(t)
	opt.KeyPaths = []string{keyPath}
	p := &scriptPrompter{confirmOK: true, onPassword: func(_ string, n int) (string, error) {
		if n == 0 {
			return "", ErrCancelled // the passphrase prompt
		}
		return "wrong", nil // every password prompt
	}}
	_, err := Dial(ctxT(t), nil, hopOf(srv, "tu"), p, opt)
	if err == nil {
		t.Fatal("expected an authentication failure")
	}
	if errors.Is(err, ErrCancelled) {
		t.Fatalf("a failed login must not be reported as cancelled: %v", err)
	}
	if len(p.askedList()) < 2 {
		t.Errorf("the password must be asked after skipping the key: %q", p.askedList())
	}
}

// Cancelling the password prompt after a skipped key is still a cancellation.
func TestCancelledPasswordAfterSkippedKeyIsCancelled(t *testing.T) {
	dir := t.TempDir()
	keyPath, _ := writeKey(t, dir, "id", "good")
	srv := startServerWith(t, "tu", "right", recordAuth(&authLog{}))
	opt := testOptions(t)
	opt.KeyPaths = []string{keyPath}
	p := &scriptPrompter{confirmOK: true} // cancels everything
	_, err := Dial(ctxT(t), nil, hopOf(srv, "tu"), p, opt)
	if !errors.Is(err, ErrCancelled) {
		t.Fatalf("want ErrCancelled, got %v", err)
	}
}

// One passphrase prompt per key file per Dial, however many hops accept the key.
func TestPassphraseAskedOncePerDial(t *testing.T) {
	dir := t.TempDir()
	keyPath, pub := writeKey(t, dir, "id", "good")
	jump := startServerWith(t, "ju", "x", recordAuth(&authLog{}, pub))
	target := startServerWith(t, "tu", "x", recordAuth(&authLog{}, pub))
	opt := testOptions(t)
	opt.KeyPaths = []string{keyPath}
	p := &scriptPrompter{confirmOK: true, onPassword: func(_ string, n int) (string, error) {
		return "good", nil
	}}
	conn, err := Dial(ctxT(t), []Hop{hopOf(jump, "ju")}, hopOf(target, "tu"), p, opt)
	if err != nil {
		t.Fatal(err)
	}
	conn.Close()
	if n := len(p.askedList()); n != 1 {
		t.Fatalf("passphrase asked %d times: %q", n, p.askedList())
	}
}
