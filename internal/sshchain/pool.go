package sshchain

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net"
	"strconv"
	"strings"
	"sync"

	"golang.org/x/crypto/ssh"
)

// Pool shares the jump hops of SSH chains between Dial calls (see
// Options.Pool): several connections to servers behind the same jump host
// reuse one authenticated client of that host instead of handshaking (and
// prompting) again. The target hop is never shared.
//
// A shared hop is reference counted: every Conn that uses it holds a
// reference until Conn.Close; the last release closes it. A hop whose
// connection ends is removed from the pool and ends every Conn that uses it.
// The zero Pool is not usable, create one with NewPool. A Pool is safe for
// concurrent use.
type Pool struct {
	mu   sync.Mutex
	hops map[string]*sharedHop // by hopKey of the whole prefix
}

// NewPool returns an empty Pool.
func NewPool() *Pool { return &Pool{hops: map[string]*sharedHop{}} }

// Size returns the number of live (or being established) shared hops.
func (p *Pool) Size() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return len(p.hops)
}

// sharedHop is one jump hop client owned by a Pool and used by many Conns.
type sharedHop struct {
	pool *Pool
	key  string

	// ready is closed when the creator finished: client and raw are set (or
	// err is). It is never written afterwards.
	ready  chan struct{}
	client *ssh.Client
	raw    net.Conn
	err    error

	// dead is closed when the client's connection ended (for any reason, also
	// when the pool closed it).
	dead chan struct{}

	// Guarded by pool.mu.
	refs   int
	closed bool // removed from the pool: no new references

	shutOnce sync.Once
}

// hopKey identifies a hop client by its whole prefix of the chain: for each
// hop its address, login, resolved auth mode, key file and a digest of the
// saved password (never the password itself). The same jump reached through
// different previous hops or with another identity therefore gets its own client.
func hopKey(prefix []Hop) string {
	var b strings.Builder
	for _, h := range prefix {
		mode, _ := parseAuthMode(h.Auth) // validated by Dial
		sum := sha256.Sum256([]byte(h.Password))
		b.WriteString(strconv.Quote(h.Host))
		b.WriteByte('|')
		b.WriteString(strconv.Itoa(h.Port))
		b.WriteByte('|')
		b.WriteString(strconv.Quote(h.User))
		b.WriteByte('|')
		b.WriteString(strconv.Itoa(int(mode)))
		b.WriteByte('|')
		b.WriteString(strconv.Quote(h.KeyPath))
		b.WriteByte('|')
		b.WriteString(hex.EncodeToString(sum[:]))
		b.WriteByte(';')
	}
	return b.String()
}

// acquire returns the shared hop for key holding one reference for the
// caller. When there is none, create builds it (the other callers needing the
// same key wait for it); when the creator fails, a waiter tries to create the
// hop itself. A waiter gives up with ErrCancelled when ctx ends.
func (p *Pool) acquire(ctx context.Context, key string, create func() (*ssh.Client, net.Conn, error)) (*sharedHop, error) {
	for {
		p.mu.Lock()
		h := p.hops[key]
		if h == nil {
			h = &sharedHop{pool: p, key: key, ready: make(chan struct{}), dead: make(chan struct{}), refs: 1}
			p.hops[key] = h
			p.mu.Unlock()
			if err := h.build(create); err != nil {
				return nil, err
			}
			return h, nil
		}
		select {
		case <-h.ready:
			// Established: a failed or closed hop is already out of the pool,
			// so this one is usable.
			h.refs++
			p.mu.Unlock()
			return h, nil
		default:
		}
		p.mu.Unlock()

		// Another Dial is creating it: wait for the result.
		select {
		case <-h.ready:
		case <-ctx.Done():
			return nil, ErrCancelled
		}
		p.mu.Lock()
		if h.err == nil && !h.closed {
			h.refs++
			p.mu.Unlock()
			return h, nil
		}
		p.mu.Unlock()
		// The creator failed (or the hop was lost meanwhile): try again.
		if ctx.Err() != nil {
			return nil, ErrCancelled
		}
	}
}

// build runs create for a hop just added to the pool and publishes the
// result. On failure the hop leaves the pool and the error is returned.
func (h *sharedHop) build(create func() (*ssh.Client, net.Conn, error)) error {
	cl, raw, err := create()
	p := h.pool
	p.mu.Lock()
	if err != nil {
		h.err = err
		h.closed = true
		if p.hops[h.key] == h {
			delete(p.hops, h.key)
		}
		close(h.ready)
		p.mu.Unlock()
		return err
	}
	h.client, h.raw = cl, raw
	close(h.ready)
	p.mu.Unlock()
	go h.watch()
	return nil
}

// watch removes the hop from the pool and ends its users once its
// connection is gone. It returns when the client is closed, so it never
// outlives the hop.
func (h *sharedHop) watch() {
	_ = h.client.Wait()
	h.remove()
	h.shutdown()
	close(h.dead)
}

// remove takes the hop out of the pool; false when it already was out.
func (h *sharedHop) remove() bool {
	p := h.pool
	p.mu.Lock()
	defer p.mu.Unlock()
	if h.closed {
		return false
	}
	h.closed = true
	if p.hops[h.key] == h {
		delete(p.hops, h.key)
	}
	return true
}

// shutdown closes the client and its transport (once).
func (h *sharedHop) shutdown() {
	h.shutOnce.Do(func() {
		h.client.Close()
		h.raw.Close()
	})
}

// kill declares the hop dead (for instance after lost keepalives): it leaves
// the pool and its connection is closed, which ends every Conn using it.
func (h *sharedHop) kill() {
	h.remove()
	h.shutdown()
}

// release gives back one reference; the last one closes the hop.
func (h *sharedHop) release() {
	p := h.pool
	p.mu.Lock()
	h.refs--
	last := h.refs <= 0 && !h.closed
	if last {
		h.closed = true
		if p.hops[h.key] == h {
			delete(p.hops, h.key)
		}
	}
	p.mu.Unlock()
	if last {
		h.shutdown()
	}
}
