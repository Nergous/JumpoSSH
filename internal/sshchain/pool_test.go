package sshchain

import (
	"context"
	"errors"
	"net"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// --- fixture -------------------------------------------------------------------

// Saved test credentials of the fixture servers.
const (
	poolJumpPW   = "pool-jump-pass"
	poolTargetPW = "pool-target-pass"
)

// poolFix is a jump server (optionally behind a killable proxy), a target
// behind it and a Pool. Known hosts are trusted up front, so a test sees only
// the prompts it provokes; keepalive is off unless a test turns it on.
type poolFix struct {
	jlog   *authLog
	jump   *testServer
	px     *proxy // nil unless the jump is reached through a proxy
	target *testServer
	opt    Options
	jumps  []Hop
	tgt    Hop
	pool   *Pool
}

func newPoolFix(t *testing.T, viaProxy bool) *poolFix {
	t.Helper()
	f := &poolFix{jlog: &authLog{}, pool: NewPool()}
	f.jump = startServerWith(t, "ju", poolJumpPW, recordAuth(f.jlog))
	f.target = startServer(t, "tu", poolTargetPW)
	jumpPort := f.jump.port
	if viaProxy {
		f.px = startProxy(t, net.JoinHostPort("127.0.0.1", strconv.Itoa(f.jump.port)))
		jumpPort = f.px.port
	}
	f.opt = testOptions(t)
	f.opt.KeepAliveInterval = -1
	f.jumps = []Hop{{Host: "127.0.0.1", Port: jumpPort, User: "ju", Password: poolJumpPW}}
	f.tgt = Hop{Host: "127.0.0.1", Port: f.target.port, User: "tu", Password: poolTargetPW}

	// Trust both host keys with a private (pool-less) chain.
	c, err := Dial(ctxT(t), f.jumps, f.tgt, &fakePrompter{confirmOK: true}, f.opt)
	if err != nil {
		t.Fatal(err)
	}
	c.Close()
	f.jlog.passwords.Store(0)
	f.opt.Pool = f.pool
	return f
}

func (f *poolFix) dial(t *testing.T, p Prompter) *Conn {
	t.Helper()
	c, err := Dial(ctxT(t), f.jumps, f.tgt, p, f.opt)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	return c
}

// checkShell proves that a chain reaches its target.
func checkShell(t *testing.T, c *Conn) {
	t.Helper()
	var out safeBuffer
	term, _, err := c.OpenShell(24, 80, &out)
	if err != nil {
		t.Fatal(err)
	}
	defer term.Close()
	term.Write([]byte("hi"))
	waitFor(t, func() bool { return strings.Contains(out.String(), "got:hi") })
}

func isDone(c *Conn) bool {
	select {
	case <-c.Done():
		return true
	default:
		return false
	}
}

func waitDone(t *testing.T, c *Conn) {
	t.Helper()
	select {
	case <-c.Done():
	case <-time.After(5 * time.Second):
		t.Fatal("the connection was not ended")
	}
}

// --- tests -----------------------------------------------------------------------

func TestPoolSharesJumpHop(t *testing.T) {
	f := newPoolFix(t, false)
	p1, p2 := &fakePrompter{confirmOK: true}, &fakePrompter{confirmOK: true}
	c1 := f.dial(t, p1)
	c2 := f.dial(t, p2)

	if n := f.jlog.passwords.Load(); n != 1 {
		t.Errorf("the jump host saw %d logins, want 1", n)
	}
	if f.pool.Size() != 1 {
		t.Errorf("pool size = %d, want 1", f.pool.Size())
	}
	if c1.Target() == c2.Target() {
		t.Error("every Conn needs its own target client")
	}
	if c1.clients[0] != c2.clients[0] {
		t.Error("the jump client is not shared")
	}
	if len(p2.passAsked) != 0 || p2.confirms != 0 {
		t.Errorf("a reused hop must not prompt: passwords %v, confirms %d", p2.passAsked, p2.confirms)
	}
	checkShell(t, c1)
	checkShell(t, c2)
}

func TestPoolFirstCloseKeepsSecondAlive(t *testing.T) {
	f := newPoolFix(t, false)
	c1 := f.dial(t, &fakePrompter{confirmOK: true})
	c2 := f.dial(t, &fakePrompter{confirmOK: true})

	c1.Close()
	if f.pool.Size() != 1 {
		t.Fatalf("the hop must stay while a Conn uses it, size = %d", f.pool.Size())
	}
	time.Sleep(100 * time.Millisecond)
	if isDone(c2) {
		t.Fatal("closing one Conn ended the other")
	}
	checkShell(t, c2)

	c2.Close()
	if f.pool.Size() != 0 {
		t.Errorf("the last release must empty the pool, size = %d", f.pool.Size())
	}
	// The released hop is really closed: a later Dial logs in again.
	c3 := f.dial(t, &fakePrompter{confirmOK: true})
	checkShell(t, c3)
	if n := f.jlog.passwords.Load(); n != 2 {
		t.Errorf("the jump host saw %d logins, want 2", n)
	}
}

func TestPoolConcurrentDialsCreateHopOnce(t *testing.T) {
	f := newPoolFix(t, false)
	const n = 6
	conns := make([]*Conn, n)
	errs := make([]error, n)
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			conns[i], errs[i] = Dial(ctxT(t), f.jumps, f.tgt, &fakePrompter{confirmOK: true}, f.opt)
		}(i)
	}
	wg.Wait()
	for i := range conns {
		if errs[i] != nil {
			t.Fatalf("dial %d: %v", i, errs[i])
		}
		defer conns[i].Close()
	}
	if got := f.jlog.passwords.Load(); got != 1 {
		t.Errorf("the jump host saw %d logins, want 1", got)
	}
	if f.pool.Size() != 1 {
		t.Errorf("pool size = %d, want 1", f.pool.Size())
	}
	for _, c := range conns {
		checkShell(t, c)
	}
}

func TestPoolKilledJumpEndsAllConnsAndRecovers(t *testing.T) {
	f := newPoolFix(t, true)
	c1 := f.dial(t, &fakePrompter{confirmOK: true})
	c2 := f.dial(t, &fakePrompter{confirmOK: true})

	f.px.kill()
	waitDone(t, c1)
	waitDone(t, c2)
	waitFor(t, func() bool { return f.pool.Size() == 0 })

	c3 := f.dial(t, &fakePrompter{confirmOK: true})
	checkShell(t, c3)
	if f.pool.Size() != 1 {
		t.Errorf("pool size = %d, want 1", f.pool.Size())
	}
	if n := f.jlog.passwords.Load(); n != 2 {
		t.Errorf("the jump host saw %d logins, want 2 (the lost hop must not be reused)", n)
	}
}

func TestPoolKeepAliveKillsDeadSharedHop(t *testing.T) {
	f := newPoolFix(t, true)
	f.opt = fastKeepAlive(f.opt)
	c1 := f.dial(t, &fakePrompter{confirmOK: true})
	c2 := f.dial(t, &fakePrompter{confirmOK: true})

	f.px.black.Store(true) // half-open: only the keepalive can notice
	waitDone(t, c1)
	waitDone(t, c2)
	waitFor(t, func() bool { return f.pool.Size() == 0 })
}

func TestPoolDifferentIdentityIsNotShared(t *testing.T) {
	f := newPoolFix(t, false)
	keyPath, _ := writeKey(t, t.TempDir(), "k", "")

	dialWith := func(jump Hop) *Conn {
		t.Helper()
		c, err := Dial(ctxT(t), []Hop{jump}, f.tgt, &fakePrompter{confirmOK: true}, f.opt)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { c.Close() })
		return c
	}
	base := f.jumps[0]
	dialWith(base)
	if f.pool.Size() != 1 {
		t.Fatalf("size = %d, want 1", f.pool.Size())
	}

	same := base // an identical identity is shared
	dialWith(same)
	if f.pool.Size() != 1 {
		t.Errorf("an identical hop was not shared, size = %d", f.pool.Size())
	}

	byAuth := base
	byAuth.Auth = "password"
	dialWith(byAuth)
	if f.pool.Size() != 2 {
		t.Errorf("another Auth must not share the hop, size = %d", f.pool.Size())
	}

	byKey := base
	byKey.KeyPath = keyPath
	dialWith(byKey)
	if f.pool.Size() != 3 {
		t.Errorf("another KeyPath must not share the hop, size = %d", f.pool.Size())
	}
}

func TestHopKey(t *testing.T) {
	a := Hop{Host: "a", Port: 22, User: "u", Password: "secret"}
	b := Hop{Host: "b", Port: 22, User: "u"}
	c := Hop{Host: "c", Port: 22, User: "u"}

	base := hopKey([]Hop{a, b})
	if base != hopKey([]Hop{a, b}) {
		t.Error("the key must be stable")
	}
	if strings.Contains(base, "secret") {
		t.Errorf("the key leaks the password: %s", base)
	}
	if hopKey([]Hop{a}) == base || hopKey([]Hop{b}) == hopKey([]Hop{a, b}) {
		t.Error("the whole prefix must be part of the key")
	}
	if hopKey([]Hop{a, c}) == base {
		t.Error("another host must change the key")
	}
	other := []Hop{a, b}
	other[0].Password = "different"
	if hopKey(other) == base {
		t.Error("another saved password must change the key")
	}
	other = []Hop{a, b}
	other[1].Port = 2222
	if hopKey(other) == base {
		t.Error("another port must change the key")
	}
	other = []Hop{a, b}
	other[1].User = "v"
	if hopKey(other) == base {
		t.Error("another user must change the key")
	}
	// "" and "auto" resolve to the same mode and share.
	other = []Hop{a, b}
	other[0].Auth = "auto"
	if hopKey(other) != base {
		t.Error("an empty Auth and auto must give the same key")
	}
	other[0].Auth = "key"
	if hopKey(other) == base {
		t.Error("another auth mode must change the key")
	}
}

func TestPoolSharesOnlyTheCommonPrefix(t *testing.T) {
	const pw0, pw1, pwT = "pass-zero", "pass-one", "pass-target"
	jlog := &authLog{}
	j0 := startServerWith(t, "j0", pw0, recordAuth(jlog))
	j1 := startServer(t, "j1", pw1)
	target := startServer(t, "tu", pwT)
	opt := testOptions(t)
	opt.KeepAliveInterval = -1
	opt.Pool = NewPool()

	hop0 := Hop{Host: "127.0.0.1", Port: j0.port, User: "j0", Password: pw0}
	hop1 := Hop{Host: "127.0.0.1", Port: j1.port, User: "j1", Password: pw1}
	tgt := Hop{Host: "127.0.0.1", Port: target.port, User: "tu", Password: pwT}
	p := &fakePrompter{confirmOK: true}

	a, err := Dial(ctxT(t), []Hop{hop0}, tgt, p, opt)
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	b, err := Dial(ctxT(t), []Hop{hop0, hop1}, tgt, p, opt)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	checkShell(t, a)
	checkShell(t, b)

	if n := jlog.passwords.Load(); n != 1 {
		t.Errorf("the first jump saw %d logins, want 1", n)
	}
	if opt.Pool.Size() != 2 {
		t.Errorf("pool size = %d, want 2 (hop0 and hop0->hop1)", opt.Pool.Size())
	}
	if a.clients[0] != b.clients[0] {
		t.Error("the first jump must be shared")
	}

	a.Close()
	if opt.Pool.Size() != 2 {
		t.Errorf("both hops are still used by b, size = %d", opt.Pool.Size())
	}
	checkShell(t, b)
	b.Close()
	if opt.Pool.Size() != 0 {
		t.Errorf("pool size = %d, want 0", opt.Pool.Size())
	}
}

func TestPoolCancelWhileWaitingForPeer(t *testing.T) {
	f := newPoolFix(t, false)
	// Forget the trusted hosts: the first Dial blocks on the host key question.
	f.opt.KnownHostsPath = testOptions(t).KnownHostsPath
	bp := newBlockingPrompter(false)
	var releaseOnce sync.Once
	release := func() { releaseOnce.Do(func() { close(bp.release) }) }
	t.Cleanup(release)

	type result struct {
		c   *Conn
		err error
	}
	first := make(chan result, 1)
	go func() {
		c, err := Dial(ctxT(t), f.jumps, f.tgt, bp, f.opt)
		first <- result{c, err}
	}()
	select {
	case <-bp.started:
	case <-time.After(5 * time.Second):
		t.Fatal("the first Dial never asked")
	}

	ctx, cancel := context.WithCancel(ctxT(t))
	second := make(chan error, 1)
	go func() {
		c, err := Dial(ctx, f.jumps, f.tgt, &fakePrompter{confirmOK: true}, f.opt)
		if c != nil {
			c.Close()
		}
		second <- err
	}()
	time.Sleep(200 * time.Millisecond) // let it queue behind the first Dial
	cancel()
	select {
	case err := <-second:
		if !errors.Is(err, ErrCancelled) {
			t.Errorf("a cancelled waiter must return ErrCancelled, got %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("a waiting Dial ignores its context")
	}

	release()
	r := <-first
	if r.err != nil {
		t.Fatalf("the first Dial must not be affected: %v", r.err)
	}
	checkShell(t, r.c)
	if f.pool.Size() != 1 {
		t.Errorf("pool size = %d, want 1", f.pool.Size())
	}
	r.c.Close()
	if f.pool.Size() != 0 {
		t.Errorf("pool size = %d, want 0", f.pool.Size())
	}
}

// gatePrompter blocks the first host key question until release is closed and
// then declines the key.
type gatePrompter struct {
	fakePrompter
	started chan struct{}
	release chan struct{}
	once    sync.Once
}

func (g *gatePrompter) Confirm(context.Context, string, string) (bool, error) {
	g.once.Do(func() { close(g.started) })
	<-g.release
	return false, nil
}

func TestPoolWaiterCreatesHopWhenCreatorFails(t *testing.T) {
	f := newPoolFix(t, false)
	f.opt.KnownHostsPath = testOptions(t).KnownHostsPath // untrusted again
	gp := &gatePrompter{started: make(chan struct{}), release: make(chan struct{})}

	firstErr := make(chan error, 1)
	go func() {
		c, err := Dial(ctxT(t), f.jumps, f.tgt, gp, f.opt)
		if c != nil {
			c.Close()
		}
		firstErr <- err
	}()
	select {
	case <-gp.started:
	case <-time.After(5 * time.Second):
		t.Fatal("the first Dial never asked")
	}

	p2 := &fakePrompter{confirmOK: true}
	type result struct {
		c   *Conn
		err error
	}
	second := make(chan result, 1)
	go func() {
		c, err := Dial(ctxT(t), f.jumps, f.tgt, p2, f.opt)
		second <- result{c, err}
	}()
	time.Sleep(200 * time.Millisecond) // let it queue behind the first Dial
	close(gp.release)

	if err := <-firstErr; err == nil {
		t.Error("the first Dial must fail: its host key was declined")
	}
	r := <-second
	if r.err != nil {
		t.Fatalf("the waiter must build the hop itself: %v", r.err)
	}
	defer r.c.Close()
	checkShell(t, r.c)
	if p2.confirms == 0 {
		t.Error("the waiter's own prompter must have been asked")
	}
	if f.pool.Size() != 1 {
		t.Errorf("pool size = %d, want 1", f.pool.Size())
	}
}

func TestPoolFailedDialLeavesNothingBehind(t *testing.T) {
	f := newPoolFix(t, false)
	bad := f.tgt
	bad.Password = "wrong" // the target refuses; the jump hop was created for it
	if _, err := Dial(ctxT(t), f.jumps, bad, &fakePrompter{confirmOK: true}, f.opt); err == nil {
		t.Fatal("expected an error")
	}
	if f.pool.Size() != 0 {
		t.Errorf("a failed Dial must release its hops, size = %d", f.pool.Size())
	}
	// A failed jump hop is not cached either.
	badJump := f.jumps[0]
	badJump.Password = "wrong"
	if _, err := Dial(ctxT(t), []Hop{badJump}, f.tgt, &fakePrompter{confirmOK: true}, f.opt); err == nil {
		t.Fatal("expected an error")
	}
	if f.pool.Size() != 0 {
		t.Errorf("a failed hop must not stay in the pool, size = %d", f.pool.Size())
	}
}

func TestPoolDoesNotLeakGoroutines(t *testing.T) {
	f := newPoolFix(t, false)
	cycle := func() {
		c1 := f.dial(t, &fakePrompter{confirmOK: true})
		c2 := f.dial(t, &fakePrompter{confirmOK: true})
		checkShell(t, c1)
		c1.Close()
		c2.Close()
	}
	cycle() // warm up lazily started helpers
	settle := func() int {
		time.Sleep(100 * time.Millisecond)
		return runtime.NumGoroutine()
	}
	base := settle()
	for i := 0; i < 3; i++ {
		cycle()
	}
	waitFor(t, func() bool { return runtime.NumGoroutine() <= base })
	if f.pool.Size() != 0 {
		t.Errorf("pool size = %d, want 0", f.pool.Size())
	}
}
