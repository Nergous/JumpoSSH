package sshchain

import (
	"net"
	"strconv"
	"testing"
	"time"
)

func fastKeepAlive(opt Options) Options {
	opt.KeepAliveInterval = 50 * time.Millisecond
	opt.KeepAliveTimeout = 150 * time.Millisecond
	opt.KeepAliveMaxMissed = 2
	return opt
}

func dialViaProxy(t *testing.T) (*Conn, *proxy) {
	t.Helper()
	srv := startServer(t, "tu", "pw")
	px := startProxy(t, net.JoinHostPort("127.0.0.1", strconv.Itoa(srv.port)))
	p := &fakePrompter{confirmOK: true}
	conn, err := Dial(ctxT(t), nil, Hop{Host: "127.0.0.1", Port: px.port, User: "tu", Password: "pw"}, p, fastKeepAlive(testOptions(t)))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	return conn, px
}

// A server that replies "request denied" to keepalive@openssh.com (the test
// server does) is alive: the chain must stay open.
func TestKeepAliveDeniedReplyKeepsConnection(t *testing.T) {
	conn, _ := dialViaProxy(t)
	select {
	case <-conn.Done():
		t.Fatal("a healthy connection must not be closed by the keepalive")
	case <-time.After(600 * time.Millisecond): // several ticks, MaxMissed is 2
	}
}

func TestKeepAliveDetectsHalfOpenConnection(t *testing.T) {
	conn, px := dialViaProxy(t)
	px.black.Store(true) // packets vanish, the TCP connection stays "open"
	select {
	case <-conn.Done():
	case <-time.After(5 * time.Second):
		t.Fatal("keepalive did not detect the dead connection")
	}
	waited := make(chan struct{})
	go func() { conn.Wait(); close(waited) }()
	select {
	case <-waited:
	case <-time.After(2 * time.Second):
		t.Fatal("Wait must return after the chain was closed")
	}
}

func TestDoneClosedWhenConnectionIsLost(t *testing.T) {
	conn, px := dialViaProxy(t)
	px.kill()
	select {
	case <-conn.Done():
	case <-time.After(5 * time.Second):
		t.Fatal("Done must be closed when the connection drops")
	}
}

func TestDoneClosedOnClose(t *testing.T) {
	conn, _ := dialViaProxy(t)
	select {
	case <-conn.Done():
		t.Fatal("Done closed too early")
	default:
	}
	conn.Close()
	conn.Close() // idempotent
	select {
	case <-conn.Done():
	default:
		t.Fatal("Done must be closed after Close")
	}
}

func TestDoneClosedWhenAJumpHostDies(t *testing.T) {
	jump := startServer(t, "ju", "jp")
	target := startServer(t, "tu", "tp")
	px := startProxy(t, net.JoinHostPort("127.0.0.1", strconv.Itoa(jump.port)))
	p := &fakePrompter{confirmOK: true}
	opt := testOptions(t)
	opt.KeepAliveInterval = -1 // only the Wait watcher may notice
	conn, err := Dial(ctxT(t),
		[]Hop{{Host: "127.0.0.1", Port: px.port, User: "ju", Password: "jp"}},
		Hop{Host: "127.0.0.1", Port: target.port, User: "tu", Password: "tp"}, p, opt)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	px.kill()
	select {
	case <-conn.Done():
	case <-time.After(5 * time.Second):
		t.Fatal("losing a jump host must close the whole chain")
	}
}

func TestCountMiss(t *testing.T) {
	n := 0
	first := countMiss(&n, pingMissed, 3)
	second := countMiss(&n, pingMissed, 3)
	if !first || !second || n != 2 {
		t.Fatalf("two misses of three must be tolerated, n=%d", n)
	}
	if !countMiss(&n, pingOK, 3) || n != 0 {
		t.Fatalf("a successful ping must reset the counter, n=%d", n)
	}
	countMiss(&n, pingMissed, 3)
	countMiss(&n, pingMissed, 3)
	if countMiss(&n, pingMissed, 3) {
		t.Fatal("the third consecutive miss must report a dead client")
	}
	if countMiss(new(int), pingBroken, 3) {
		t.Fatal("a request error must report a dead client at once")
	}
}
