package sshchain

import (
	"context"
	"errors"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"golang.org/x/crypto/ssh/knownhosts"
)

// noAskPrompter refuses to ask anybody, like the prompter of an automatic reconnect.
type noAskPrompter struct{}

func (noAskPrompter) Password(context.Context, string) (string, error) {
	return "", ErrInteractionNeeded
}
func (noAskPrompter) Confirm(context.Context, string, string) (bool, error) {
	return false, ErrInteractionNeeded
}
func (noAskPrompter) Questions(context.Context, string, string, []Question) ([]string, error) {
	return nil, ErrInteractionNeeded
}

func TestFailureKinds(t *testing.T) {
	target := startServer(t, "tu", "right")
	hop := func(pw string) Hop { return Hop{Host: "127.0.0.1", Port: target.port, User: "tu", Password: pw} }
	trust := &fakePrompter{confirmOK: true}

	t.Run("auth", func(t *testing.T) {
		_, err := Dial(ctxT(t), nil, hop("wrong"), &fakePrompter{confirmOK: true, cancel: false, passwords: []string{"bad", "bad", "bad", "bad"}}, testOptions(t))
		kind, h := Describe(err)
		if kind != KindAuth || !strings.Contains(h, "tu@127.0.0.1") {
			t.Fatalf("kind=%q hop=%q err=%v", kind, h, err)
		}
	})
	t.Run("network", func(t *testing.T) {
		ln, _ := net.Listen("tcp", "127.0.0.1:0")
		port := ln.Addr().(*net.TCPAddr).Port
		ln.Close() // nothing listens there now
		_, err := Dial(ctxT(t), nil, Hop{Host: "127.0.0.1", Port: port, User: "tu"}, trust, testOptions(t))
		if kind, _ := Describe(err); kind != KindNetwork {
			t.Fatalf("kind=%q err=%v", kind, err)
		}
	})
	t.Run("hostkey changed", func(t *testing.T) {
		opt := testOptions(t)
		addr := net.JoinHostPort("127.0.0.1", strconv.Itoa(target.port))
		old := newSigner(t)
		line := knownhosts.Line([]string{knownhosts.Normalize(addr)}, old.PublicKey()) + "\n"
		if err := os.WriteFile(opt.KnownHostsPath, []byte(line), 0o600); err != nil {
			t.Fatal(err)
		}
		_, err := Dial(ctxT(t), nil, hop("right"), trust, opt)
		kind, _ := Describe(err)
		var hk *HostKeyChangedError
		if kind != KindHostKeyChanged || !errors.As(err, &hk) {
			t.Fatalf("kind=%q err=%v", kind, err)
		}
		if hk.Host != knownhosts.Normalize(addr) || len(hk.OldFingerprints) != 1 || hk.Fingerprint == "" || hk.OldFingerprints[0] == hk.Fingerprint {
			t.Errorf("%+v", hk)
		}
	})
	t.Run("hostkey rejected", func(t *testing.T) {
		_, err := Dial(ctxT(t), nil, hop("right"), &fakePrompter{confirmOK: false}, testOptions(t))
		if kind, _ := Describe(err); kind != KindHostKeyRejected {
			t.Fatalf("kind=%q err=%v", kind, err)
		}
	})
	t.Run("interactive", func(t *testing.T) {
		// A new host key needs an answer.
		_, err := Dial(ctxT(t), nil, hop("right"), noAskPrompter{}, testOptions(t))
		if kind, _ := Describe(err); kind != KindInteractive || !errors.Is(err, ErrInteractionNeeded) {
			t.Fatalf("host key: kind=%q err=%v", kind, err)
		}
		// A missing password needs an answer too (the host is already trusted).
		opt := testOptions(t)
		conn, err := Dial(ctxT(t), nil, hop("right"), trust, opt)
		if err != nil {
			t.Fatal(err)
		}
		conn.Close()
		_, err = Dial(ctxT(t), nil, hop(""), noAskPrompter{}, opt)
		if kind, _ := Describe(err); kind != KindInteractive {
			t.Fatalf("password: kind=%q err=%v", kind, err)
		}
	})
	t.Run("cancelled stays cancelled", func(t *testing.T) {
		_, err := Dial(ctxT(t), nil, hop(""), &fakePrompter{confirmOK: true, cancel: true}, testOptions(t))
		if !errors.Is(err, ErrCancelled) {
			t.Fatalf("%v", err)
		}
	})
}

func TestHopErrorKeepsTheOldText(t *testing.T) {
	err := hopErr(Hop{Host: "h", User: "u", Port: 22}, KindNetwork, errors.New("boom"))
	if err.Error() != "u@h:22: boom" {
		t.Errorf("%q", err.Error())
	}
}

func TestReplaceHostKey(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "known_hosts")
	a, b := newSigner(t), newSigner(t)
	other := knownhosts.Line([]string{"other.example.com"}, b.PublicKey())
	multi := knownhosts.Line([]string{"[10.0.0.1]:2200", "alias.example.com"}, a.PublicKey())
	hashed := knownhosts.Line([]string{knownhosts.HashHostname("[10.0.0.1]:2200")}, a.PublicKey())
	plain := knownhosts.Line([]string{"[10.0.0.1]:2200"}, a.PublicKey())
	text := "# comment\n" + other + "\n" + multi + "\n" + hashed + "\n" + plain + "\n"
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := ReplaceHostKey(context.Background(), path, "[10.0.0.1]:2200"); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(path)
	s := string(got)
	if !strings.Contains(s, "# comment") || !strings.Contains(s, "other.example.com") {
		t.Errorf("other entries were lost:\n%s", s)
	}
	if strings.Contains(s, "[10.0.0.1]:2200") || strings.Contains(s, "|1|") {
		t.Errorf("the host is still listed:\n%s", s)
	}
	if !strings.Contains(s, "alias.example.com") {
		t.Errorf("the other name of a shared line must stay:\n%s", s)
	}
	if bak, err := os.ReadFile(path + ".bak"); err != nil || string(bak) != text {
		t.Errorf("the backup is wrong: %v", err)
	}
	if err := ReplaceHostKey(context.Background(), path, "[10.0.0.1]:2200"); err == nil {
		t.Error("replacing an unknown host must be an error")
	}
}

func TestKnownHostsCacheSeesChanges(t *testing.T) {
	path := filepath.Join(t.TempDir(), "known_hosts")
	a := newSigner(t)
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	h := &hostKeyChecker{path: path}
	addr := &net.TCPAddr{IP: net.ParseIP("127.0.0.1"), Port: 2222}
	if known, err := h.lookup("127.0.0.1:2222", addr, a.PublicKey()); known || err != nil {
		t.Fatalf("known=%v err=%v", known, err)
	}
	if err := h.appendKey("127.0.0.1:2222", a.PublicKey()); err != nil {
		t.Fatal(err)
	}
	if known, err := h.lookup("127.0.0.1:2222", addr, a.PublicKey()); !known || err != nil {
		t.Fatalf("a key appended after the first read must be seen: known=%v err=%v", known, err)
	}
}
