package sshchain

import (
	"errors"
	"net"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"
)

// A server that accepts TCP and never speaks: Dial must fail by the watchdog.
func TestHandshakeTimeoutOnSilentServer(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	var mu sync.Mutex
	var held []net.Conn
	t.Cleanup(func() {
		ln.Close()
		mu.Lock()
		defer mu.Unlock()
		for _, c := range held {
			c.Close()
		}
	})
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			mu.Lock()
			held = append(held, c)
			mu.Unlock()
		}
	}()

	opt := testOptions(t)
	opt.HandshakeTimeout = 200 * time.Millisecond
	start := time.Now()
	_, err = Dial(ctxT(t), nil, Hop{Host: "127.0.0.1", Port: ln.Addr().(*net.TCPAddr).Port, User: "u", Password: "p"},
		&fakePrompter{confirmOK: true}, opt)
	if !errors.Is(err, ErrHandshakeTimeout) {
		t.Fatalf("want ErrHandshakeTimeout, got %v", err)
	}
	if errors.Is(err, ErrCancelled) {
		t.Fatal("a timeout is not a cancellation")
	}
	if !strings.Contains(err.Error(), "u@127.0.0.1:") {
		t.Errorf("the error must name the hop: %v", err)
	}
	if d := time.Since(start); d > 5*time.Second {
		t.Fatalf("timeout took too long: %v", d)
	}
}

// Time spent in user prompts (host key confirmation, password) must not count.
func TestHandshakeTimeoutPausedWhilePrompting(t *testing.T) {
	srv := startServer(t, "tu", "secret")
	opt := testOptions(t)
	opt.HandshakeTimeout = 200 * time.Millisecond
	p := &scriptPrompter{
		confirmOK:    true,
		confirmDelay: 500 * time.Millisecond,
		onPassword: func(string, int) (string, error) {
			time.Sleep(500 * time.Millisecond)
			return "secret", nil
		},
	}
	conn, err := Dial(ctxT(t), nil, Hop{Host: "127.0.0.1", Port: srv.port, User: "tu"}, p, opt)
	if err != nil {
		t.Fatalf("slow prompts must not trigger the handshake watchdog: %v", err)
	}
	conn.Close()
	if p.confirmCount() != 1 || len(p.askedList()) != 1 {
		t.Errorf("confirms=%d passwords=%v", p.confirmCount(), p.askedList())
	}
}

func TestWatchdogPauseResume(t *testing.T) {
	var fired sync.WaitGroup
	fired.Add(1)
	var once sync.Once
	w := newWatchdog(100*time.Millisecond, func() { once.Do(fired.Done) })
	w.pause()
	time.Sleep(250 * time.Millisecond)
	if w.timedOut() {
		t.Fatal("a paused watchdog must not fire")
	}
	w.resume()
	time.Sleep(50 * time.Millisecond)
	if w.timedOut() {
		t.Fatal("resume must re-arm the full timeout")
	}
	fired.Wait()
	if !w.timedOut() {
		t.Fatal("watchdog must fire after resume")
	}

	w2 := newWatchdog(50*time.Millisecond, func() { t.Error("stopped watchdog fired") })
	w2.stop()
	time.Sleep(150 * time.Millisecond)
	var nilWd *watchdog
	nilWd.pause()
	nilWd.resume()
	nilWd.stop()
	if nilWd.timedOut() {
		t.Fatal("nil watchdog never times out")
	}
}

func TestBannerCallback(t *testing.T) {
	srv := startServerWith(t, "tu", "pw", func(cfg *ssh.ServerConfig) {
		cfg.BannerCallback = func(ssh.ConnMetadata) string { return "Welcome, authorised users only\n" }
	})
	var mu sync.Mutex
	var hops, msgs []string
	opt := testOptions(t)
	opt.Banner = func(hop, message string) {
		mu.Lock()
		defer mu.Unlock()
		hops = append(hops, hop)
		msgs = append(msgs, message)
	}
	conn, err := Dial(ctxT(t), nil, Hop{Host: "127.0.0.1", Port: srv.port, User: "tu", Password: "pw"}, &fakePrompter{confirmOK: true}, opt)
	if err != nil {
		t.Fatal(err)
	}
	conn.Close()
	mu.Lock()
	defer mu.Unlock()
	if len(msgs) != 1 || !strings.Contains(msgs[0], "Welcome") {
		t.Fatalf("banner = %q", msgs)
	}
	if want := "tu@127.0.0.1:" + strconv.Itoa(srv.port); hops[0] != want {
		t.Errorf("hop label = %q, want %q", hops[0], want)
	}
}

func TestErrorNamesFailedHop(t *testing.T) {
	jump := startServer(t, "ju", "jp")
	target := startServer(t, "tu", "right")
	p := &scriptPrompter{confirmOK: true, onPassword: func(string, int) (string, error) { return "wrong", nil }}
	_, err := Dial(ctxT(t),
		[]Hop{{Host: "127.0.0.1", Port: jump.port, User: "ju", Password: "jp"}},
		Hop{Host: "127.0.0.1", Port: target.port, User: "tu"}, p, testOptions(t))
	if err == nil || !strings.Contains(err.Error(), "tu@127.0.0.1:"+strconv.Itoa(target.port)) {
		t.Fatalf("error must name the target hop, got %v", err)
	}
	if errors.Is(err, ErrCancelled) {
		t.Fatal("not a cancellation")
	}
}
