package tunnel

import (
	"context"
	"errors"
	"io"
	"net"
	"strconv"
	"sync"
	"syscall"
	"time"

	"golang.org/x/crypto/ssh"

	"jumpossh/internal/i18n"
)

// Types of a tunnel.
const (
	Local   = "local"   // -L: listen here, connect from the server
	Remote  = "remote"  // -R: listen on the server, connect from here
	Dynamic = "dynamic" // -D: listen here as a SOCKS5 proxy, connect from the server
)

const (
	dialTimeout   = 15 * time.Second
	acceptBackoff = 50 * time.Millisecond

	// Windows reports these for a port in use and for one reserved by the system; package syscall has
	// no portable names for them.
	wsaAddrInUse = syscall.Errno(10048)
	wsaAccess    = syscall.Errno(10013)
)

// Rule describes one tunnel. It is comparable: a changed rule restarts its tunnel.
type Rule struct {
	ID   string
	Type string
	// BindHost and BindPort are listened on: on this computer, or on the server for Remote.
	BindHost string
	BindPort int
	// Host and Port are connected to: from the server, or from this computer for Remote. Unused by Dynamic.
	Host string
	Port int
	// Auto starts the tunnel as soon as its server is connected.
	Auto bool
}

func (r Rule) listenAddr() string { return net.JoinHostPort(r.BindHost, strconv.Itoa(r.BindPort)) }
func (r Rule) targetAddr() string { return net.JoinHostPort(r.Host, strconv.Itoa(r.Port)) }

// sameTunnel reports whether a running tunnel of r still is what o asks for.
func (r Rule) sameTunnel(o Rule) bool {
	r.Auto = o.Auto
	return r == o
}

// tunnel is one running tunnel.
type tunnel struct {
	rule   Rule
	client *ssh.Client
	ctx    context.Context
	cancel context.CancelFunc
	// done is closed when nothing listens any more.
	done chan struct{}
	// report tells how connecting to the target went: nil, or why it failed.
	report func(error)

	mu     sync.Mutex
	conns  map[net.Conn]struct{}
	closed bool
}

func newTunnel(r Rule, client *ssh.Client, report func(error)) *tunnel {
	ctx, cancel := context.WithCancel(context.Background())
	return &tunnel{rule: r, client: client, ctx: ctx, cancel: cancel, done: make(chan struct{}), report: report, conns: map[net.Conn]struct{}{}}
}

// run listens and serves until the tunnel is stopped or its connection ends. started is called once,
// when it listens or could not; a tunnel stopped before that never calls it.
func (t *tunnel) run(after <-chan struct{}, started func(error)) {
	defer close(t.done)
	defer t.closeConns()
	if after != nil {
		// The tunnel this one replaces may hold the same port. Waited for even when this one is stopped
		// meanwhile: the next in line relies on done meaning that the port is free.
		<-after
	}
	if t.ctx.Err() != nil {
		return
	}
	var ln net.Listener
	var err error
	if t.rule.Type == Remote {
		ln, err = t.client.Listen("tcp", t.rule.listenAddr())
	} else {
		ln, err = new(net.ListenConfig).Listen(t.ctx, "tcp", t.rule.listenAddr())
	}
	if t.ctx.Err() != nil {
		if ln != nil {
			ln.Close()
		}
		return
	}
	if err != nil {
		started(t.listenError(err))
		return
	}
	// Stopping closes the listener; accept goes on until it says so. For Remote that matters: package
	// ssh blocks the whole connection when a listener is no longer served.
	// Once: a second "cancel" could reach the server after the next tunnel has asked for the same port.
	closeOnce := sync.OnceFunc(func() { ln.Close() })
	stop := context.AfterFunc(t.ctx, closeOnce)
	defer stop()
	defer closeOnce()
	started(nil)
	t.accept(ln)
}

func (t *tunnel) accept(ln net.Listener) {
	for {
		c, err := ln.Accept()
		if err != nil {
			if errors.Is(err, net.ErrClosed) || errors.Is(err, io.EOF) {
				return
			}
			// One connection failed, or there are no free descriptors for the moment.
			time.Sleep(acceptBackoff)
			continue
		}
		if !t.track(c) {
			c.Close()
			continue
		}
		go func() {
			defer t.release(c)
			t.serve(c)
		}()
	}
}

func (t *tunnel) serve(c net.Conn) {
	addr, reply := t.rule.targetAddr(), func(error) error { return nil }
	if t.rule.Type == Dynamic {
		var err error
		if addr, reply, err = socksRequest(c); err != nil {
			return
		}
	}
	ctx, cancel := context.WithTimeout(t.ctx, dialTimeout)
	defer cancel()
	var out net.Conn
	var err error
	if t.rule.Type == Remote {
		out, err = new(net.Dialer).DialContext(ctx, "tcp", addr)
	} else {
		out, err = t.client.DialContext(ctx, "tcp", addr)
	}
	if t.ctx.Err() == nil {
		t.reportDial(err)
	}
	if rerr := reply(err); err != nil || rerr != nil {
		if out != nil {
			out.Close()
		}
		return
	}
	if !t.track(out) {
		out.Close()
		return
	}
	defer t.release(out)
	pipe(c, out)
}

// reportDial passes on whether the target could be reached. A proxy has many targets, and one that does
// not answer says nothing about the tunnel: there only a server that forbids forwarding counts.
func (t *tunnel) reportDial(err error) {
	if err == nil {
		t.report(nil)
		return
	}
	var oe *ssh.OpenChannelError
	refused := errors.As(err, &oe) && oe.Reason == ssh.Prohibited
	switch {
	case refused:
		t.report(errors.New(i18n.T("tunnel.forbidden")))
	case t.rule.Type != Dynamic:
		t.report(errors.New(i18n.T("tunnel.target", t.rule.targetAddr(), err)))
	}
}

func (t *tunnel) listenError(err error) error {
	addr := t.rule.listenAddr()
	if t.rule.Type == Remote {
		return errors.New(i18n.T("tunnel.remote_listen", addr, err))
	}
	switch {
	case errors.Is(err, syscall.EADDRINUSE), errors.Is(err, wsaAddrInUse):
		return errors.New(i18n.T("tunnel.port_busy", addr))
	case errors.Is(err, syscall.EACCES), errors.Is(err, wsaAccess):
		return errors.New(i18n.T("tunnel.port_denied", addr))
	}
	return errors.New(i18n.T("tunnel.listen", addr, err))
}

// track remembers a connection so that stopping can close it; false when the tunnel is stopped already.
func (t *tunnel) track(c net.Conn) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.closed || t.ctx.Err() != nil {
		return false
	}
	t.conns[c] = struct{}{}
	return true
}

func (t *tunnel) release(c net.Conn) {
	c.Close()
	t.mu.Lock()
	delete(t.conns, c)
	t.mu.Unlock()
}

func (t *tunnel) closeConns() {
	t.mu.Lock()
	t.closed = true
	all := make([]net.Conn, 0, len(t.conns))
	for c := range t.conns {
		all = append(all, c)
	}
	t.mu.Unlock()
	for _, c := range all {
		c.Close()
	}
}

// pipe copies both ways until both sides are done. The end of one direction is passed on alone (a
// client may close its half and still wait for the answer); an error ends both.
func pipe(a, b net.Conn) {
	var wg sync.WaitGroup
	one := func(dst, src net.Conn) {
		defer wg.Done()
		_, err := io.Copy(dst, src)
		if half, ok := dst.(interface{ CloseWrite() error }); err == nil && ok {
			if half.CloseWrite() == nil {
				return
			}
		}
		a.Close()
		b.Close()
	}
	wg.Add(2)
	go one(a, b)
	go one(b, a)
	wg.Wait()
}
