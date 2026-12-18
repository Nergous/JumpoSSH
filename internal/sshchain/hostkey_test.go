package sshchain

import (
	"context"
	"errors"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"golang.org/x/crypto/ssh/knownhosts"
)

func TestKnownHostsParallelDialsAppendOnce(t *testing.T) {
	srv := startServer(t, "tu", "pw")
	opt := testOptions(t)
	p := &scriptPrompter{confirmOK: true, confirmDelay: 150 * time.Millisecond}
	h := Hop{Host: "127.0.0.1", Port: srv.port, User: "tu", Password: "pw"}

	var wg sync.WaitGroup
	conns := make([]*Conn, 3)
	errs := make([]error, 3)
	for i := range conns {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			conns[i], errs[i] = Dial(ctxT(t), nil, h, p, opt)
		}(i)
	}
	wg.Wait()
	for i := range conns {
		if errs[i] != nil {
			t.Fatalf("dial %d: %v", i, errs[i])
		}
		conns[i].Close()
	}
	kh, _ := os.ReadFile(opt.KnownHostsPath)
	if n := strings.Count(strings.TrimSpace(string(kh)), "\n") + 1; n != 1 {
		t.Fatalf("known_hosts must hold exactly one line, got %d:\n%s", n, kh)
	}
	if p.confirmCount() != 1 {
		t.Errorf("the key must be confirmed once, got %d", p.confirmCount())
	}
}

func TestKnownHostsMissingTrailingNewline(t *testing.T) {
	srv := startServer(t, "tu", "pw")
	opt := testOptions(t)
	other := newSigner(t)
	old := knownhosts.Line([]string{"other.example:22"}, other.PublicKey()) // no "\n"
	if err := os.WriteFile(opt.KnownHostsPath, []byte(old), 0o600); err != nil {
		t.Fatal(err)
	}
	conn, err := Dial(ctxT(t), nil, Hop{Host: "127.0.0.1", Port: srv.port, User: "tu", Password: "pw"},
		&fakePrompter{confirmOK: true}, opt)
	if err != nil {
		t.Fatal(err)
	}
	conn.Close()
	kh, _ := os.ReadFile(opt.KnownHostsPath)
	lines := strings.Split(strings.TrimRight(string(kh), "\n"), "\n")
	if len(lines) != 2 || lines[0] != old || !strings.HasSuffix(string(kh), "\n") {
		t.Fatalf("the new entry must start on its own line:\n%q", kh)
	}
	// And the file is still parseable and trusts the server.
	if _, err := Dial(ctxT(t), nil, Hop{Host: "127.0.0.1", Port: srv.port, User: "tu", Password: "pw"},
		&fakePrompter{confirmOK: false}, opt); err != nil {
		t.Fatalf("stored key must be accepted without a prompt: %v", err)
	}
}

func TestKnownHostsLockHonoursContext(t *testing.T) {
	path := t.TempDir() + string(os.PathSeparator) + "known_hosts"
	unlock, err := lockKnownHosts(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	if _, err := lockKnownHosts(ctx, path); !errors.Is(err, ErrCancelled) {
		t.Fatalf("want ErrCancelled while the lock is held, got %v", err)
	}
	unlock()
	unlock2, err := lockKnownHosts(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	unlock2()
}
