package sshchain

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"strconv"
	"sync"
	"time"

	"golang.org/x/crypto/ssh"

	"jumpossh/internal/config"
	"jumpossh/internal/i18n"
)

// Hop is one SSH server in the chain.
type Hop struct {
	Host     string
	User     string
	Port     int
	Password string // optional saved password
	// Auth selects the authentication methods of this hop: "" or "auto" (agent,
	// key files, password, keyboard-interactive), "password" (password and
	// keyboard-interactive only; agent and key files are never touched) or
	// "key" (public key only).
	Auth string
	// KeyPath, when not empty, restricts public-key authentication of this hop
	// to that single private key file (agent and default keys are not used).
	// "~" and "~/" are expanded to the home directory; other relative paths
	// are rejected.
	KeyPath string
}

func (h Hop) addr() string { return net.JoinHostPort(h.Host, strconv.Itoa(h.Port)) }

func (h Hop) label() string { return fmt.Sprintf("%s@%s", h.User, h.addr()) }

// Options tune Dial. Zero values pick defaults.
type Options struct {
	// KnownHostsPath is an OpenSSH-format file; default ~/.ssh/known_hosts.
	KnownHostsPath string
	// KeyPaths are private key files tried after the agent; default ~/.ssh/id_*.
	KeyPaths []string
	// DisableAgent turns off ssh-agent lookup.
	DisableAgent bool
	// DialTimeout limits the TCP connect of the first hop.
	DialTimeout time.Duration
	// HandshakeTimeout limits the key exchange and authentication of every hop
	// (default 30s, negative disables). The time the user spends answering a
	// prompt does not count.
	HandshakeTimeout time.Duration
	// KeepAliveInterval is the period of keepalive pings (default 30s,
	// negative disables the keepalive).
	KeepAliveInterval time.Duration
	// KeepAliveTimeout limits how long one ping may wait for its reply (default 10s).
	KeepAliveTimeout time.Duration
	// KeepAliveMaxMissed is the number of consecutive lost pings of one hop
	// after which the whole chain is closed (default 3).
	KeepAliveMaxMissed int
	// Banner receives the pre-authentication banner a server sends (hop is
	// the "user@host:port" label of that server). May be nil.
	Banner func(hop string, message string)
	// Progress is told how the hops connect, one after another. May be nil.
	Progress Progress
	// Pool, when not nil, shares the jump hops of this chain with the other
	// Dial calls that use the same Pool: a jump reached through the same
	// previous hops with the same identity is connected (and authenticated)
	// once. The target hop is never shared. Nil means a private chain.
	Pool *Pool
}

// withDefaults fills the zero values of o.
func (o Options) withDefaults() Options {
	if o.DialTimeout == 0 {
		o.DialTimeout = 20 * time.Second
	}
	if o.HandshakeTimeout == 0 {
		o.HandshakeTimeout = 30 * time.Second
	}
	if o.KeepAliveInterval == 0 {
		o.KeepAliveInterval = 30 * time.Second
	}
	if o.KeepAliveTimeout == 0 {
		o.KeepAliveTimeout = 10 * time.Second
	}
	if o.KeepAliveMaxMissed <= 0 {
		o.KeepAliveMaxMissed = 3
	}
	return o
}

// Conn is an established chain: every hop's client, the last one reaches the target.
type Conn struct {
	clients []*ssh.Client
	// hops is parallel to clients: the pooled hop behind clients[i] (the Conn
	// holds one reference of it), or nil when the Conn owns that client.
	hops    []*sharedHop
	closers []io.Closer // transports of the owned clients
	once    sync.Once
	done    chan struct{} // closed when the chain is closed or lost
}

// Done returns a channel that is closed when the whole chain is closed or
// lost: Close was called, any hop's connection ended, or the keepalive
// declared a hop dead.
func (c *Conn) Done() <-chan struct{} { return c.done }

// dialer carries the state shared by all hops of one Dial.
type dialer struct {
	ctx  context.Context
	opt  Options
	tp   *trackedPrompter
	auth *authenticator
	hk   *hostKeyChecker
}

// Dial connects hops[0] -> hops[1] -> ... -> target. The prompter is used for
// every question that cannot be answered from saved data. Errors of a
// particular hop are prefixed with its "user@host:port" label.
func Dial(ctx context.Context, jumps []Hop, target Hop, p Prompter, opt Options) (*Conn, error) {
	opt = opt.withDefaults()
	chain := append(append([]Hop{}, jumps...), target)
	if err := validateHops(chain); err != nil {
		return nil, err
	}
	tp := &trackedPrompter{Prompter: p}
	c := &Conn{done: make(chan struct{})}
	ok := false
	defer func() {
		if !ok {
			c.Close()
		}
	}()

	d := &dialer{ctx: ctx, opt: opt, tp: tp, auth: newAuthenticator(tp, opt), hk: newHostKeyChecker(tp, opt.KnownHostsPath)}
	defer d.auth.close()

	for i, hop := range chain {
		var parent *ssh.Client
		if i > 0 {
			parent = c.clients[i-1]
		}
		if opt.Progress != nil {
			opt.Progress(i, HopConnecting, -1)
		}
		if opt.Pool != nil && i < len(chain)-1 {
			// A jump hop: reuse the pooled client of this prefix or create it
			// (only then the handshake, and its prompts, happen).
			h, err := opt.Pool.acquire(ctx, hopKey(chain[:i+1]), func() (*ssh.Client, net.Conn, error) {
				return d.connect(i, hop, parent)
			})
			if err != nil {
				return nil, err
			}
			c.clients = append(c.clients, h.client)
			c.hops = append(c.hops, h)
			c.progress(opt.Progress, i, h.client)
			continue
		}
		cl, raw, err := d.connect(i, hop, parent)
		if err != nil {
			return nil, err
		}
		c.clients = append(c.clients, cl)
		c.hops = append(c.hops, nil)
		c.closers = append(c.closers, raw)
		c.progress(opt.Progress, i, cl)
	}
	ok = true
	c.start(opt)
	return c, nil
}

// validateHops rejects hops with an invalid address, login or port and hops whose
// per-hop auth settings are unusable.
func validateHops(chain []Hop) error {
	for _, hop := range chain {
		for _, err := range []error{config.ValidateHost(hop.Host), config.ValidateUser(hop.User), config.ValidatePort(hop.Port)} {
			if err != nil {
				return fmt.Errorf("%s: %w", hop.label(), err)
			}
		}
		mode, err := parseAuthMode(hop.Auth)
		if err != nil {
			return fmt.Errorf("%s: %w", hop.label(), err)
		}
		if mode != authPassword && hop.KeyPath != "" {
			if _, err := expandKeyPath(hop.KeyPath); err != nil {
				return fmt.Errorf("%s: %w", hop.label(), err)
			}
		}
	}
	return nil
}

// connect opens the transport of hop i (through parent, the client of hop
// i-1, unless i is 0) and performs its SSH handshake. The caller owns the
// returned client and transport; on error nothing is left open.
func (d *dialer) connect(i int, hop Hop, parent *ssh.Client) (*ssh.Client, net.Conn, error) {
	var raw net.Conn
	var err error
	if i == 0 {
		nd := net.Dialer{Timeout: d.opt.DialTimeout}
		raw, err = nd.DialContext(d.ctx, "tcp", hop.addr())
	} else {
		raw, err = dialVia(d.ctx, parent, hop.addr(), d.opt.DialTimeout)
	}
	if err != nil {
		if errors.Is(err, ErrCancelled) || d.ctx.Err() != nil {
			return nil, nil, ErrCancelled
		}
		return nil, nil, hopErr(hop, KindNetwork, err)
	}

	cfg := d.clientConfig(hop)
	// The watchdog is a timer that closes raw: a tunnelled channel conn has
	// no deadlines. It is paused while the user answers a prompt.
	wd := newWatchdog(d.opt.HandshakeTimeout, func() { raw.Close() })
	d.tp.setWatchdog(wd)
	d.auth.clearErr()
	stopCtx := closeOnDone(d.ctx, raw)
	sc, chans, reqs, err := ssh.NewClientConn(raw, hop.addr(), cfg)
	stopCtx()
	wd.stop()
	d.tp.setWatchdog(nil)
	if err != nil {
		raw.Close()
		return nil, nil, d.classify(hop, wd, err)
	}
	return ssh.NewClient(sc, chans, reqs), raw, nil
}

// clientConfig builds the ssh configuration of one hop.
func (d *dialer) clientConfig(hop Hop) *ssh.ClientConfig {
	cfg := &ssh.ClientConfig{
		User:            hop.User,
		Auth:            d.auth.methods(d.ctx, hop),
		HostKeyCallback: d.hk.callback(d.ctx),
		Timeout:         d.opt.DialTimeout,
	}
	if algs := d.hk.algorithms(hop.addr()); len(algs) > 0 {
		cfg.HostKeyAlgorithms = algs
	}
	if banner := d.opt.Banner; banner != nil {
		label := hop.label()
		cfg.BannerCallback = func(msg string) error {
			banner(label, msg)
			return nil
		}
	}
	return cfg
}

// classify turns a failed handshake into the error Dial reports.
func (d *dialer) classify(hop Hop, wd *watchdog, err error) error {
	if d.ctx.Err() != nil || d.tp.wasCancelled() || errors.Is(err, ErrCancelled) {
		return ErrCancelled
	}
	if d.tp.wasInteractive() {
		return hopErr(hop, KindInteractive, ErrInteractionNeeded)
	}
	if wd.timedOut() {
		return hopErr(hop, KindTimeout, ErrHandshakeTimeout)
	}
	if aerr := d.auth.takeErr(); aerr != nil {
		if errors.Is(aerr, ErrCancelled) {
			return ErrCancelled
		}
		return hopErr(hop, KindAuth, aerr)
	}
	return handshakeErr(hop, err)
}

// ErrHandshakeTimeout is returned (wrapped with the hop label) when a server
// accepts the connection but does not finish the SSH handshake in time.
var ErrHandshakeTimeout error = handshakeTimeoutError{}

// handshakeTimeoutError is comparable; its text follows the UI language.
type handshakeTimeoutError struct{}

func (handshakeTimeoutError) Error() string { return i18n.T("ssh.handshake_timeout") }

// closeOnDone closes raw when ctx ends, which unblocks a handshake waiting on
// the network. The returned function stops the helper.
func closeOnDone(ctx context.Context, raw net.Conn) (stop func()) {
	done := make(chan struct{})
	go func() {
		select {
		case <-ctx.Done():
			raw.Close()
		case <-done:
		}
	}()
	return func() { close(done) }
}

// dialVia opens a TCP connection to addr through client, honouring ctx and the
// timeout (the same limit the first hop gets for its TCP connect; <= 0 disables it).
func dialVia(ctx context.Context, client *ssh.Client, addr string, timeout time.Duration) (net.Conn, error) {
	type result struct {
		conn net.Conn
		err  error
	}
	ch := make(chan result, 1)
	go func() {
		conn, err := client.Dial("tcp", addr)
		ch <- result{conn, err}
	}()
	var expired <-chan time.Time
	if timeout > 0 {
		t := time.NewTimer(timeout)
		defer t.Stop()
		expired = t.C
	}
	abandon := func() {
		go func() {
			if r := <-ch; r.conn != nil {
				r.conn.Close()
			}
		}()
	}
	select {
	case r := <-ch:
		return r.conn, r.err
	case <-ctx.Done():
		abandon()
		return nil, ErrCancelled
	case <-expired:
		abandon()
		return nil, errors.New(i18n.T("ssh.dial_timeout"))
	}
}

// start launches the background watchers of an established chain.
func (c *Conn) start(opt Options) {
	// Any hop that dies takes the whole chain down. A pooled hop is watched
	// through its dead channel: waiting on its client here would outlive this
	// Conn for as long as other Conns keep the hop open.
	for i, cl := range c.clients {
		if h := c.hops[i]; h != nil {
			go func() {
				select {
				case <-h.dead:
					c.Close()
				case <-c.done:
				}
			}()
			continue
		}
		go func(cl *ssh.Client) {
			_ = cl.Wait()
			c.Close()
		}(cl)
	}
	go c.keepAlive(keepAliveConfig{opt.KeepAliveInterval, opt.KeepAliveTimeout, opt.KeepAliveMaxMissed})
}

// Close tears down the whole chain and closes Done. It is safe to call more than once.
// Only what the Conn owns is closed; pooled hops are released and close
// themselves when their last user is gone.
func (c *Conn) Close() error {
	c.once.Do(func() {
		close(c.done)
		for i := len(c.clients) - 1; i >= 0; i-- {
			if c.hops[i] == nil {
				c.clients[i].Close()
			}
		}
		for i := len(c.closers) - 1; i >= 0; i-- {
			c.closers[i].Close()
		}
		for i := len(c.hops) - 1; i >= 0; i-- {
			if h := c.hops[i]; h != nil {
				h.release()
			}
		}
	})
	return nil
}

// Target returns the client of the final server.
func (c *Conn) Target() *ssh.Client { return c.clients[len(c.clients)-1] }

// Wait blocks until the connection to the target is lost.
func (c *Conn) Wait() error { return c.Target().Wait() }

// Terminal is an interactive shell with a PTY on the target.
type Terminal struct {
	sess  *ssh.Session
	stdin io.WriteCloser

	closing  sync.Once
	closeErr error
}

// OpenShell starts a login shell with a PTY. Output (stdout and stderr merged by
// the PTY) is copied to out; the returned channel receives the exit result once
// the shell ends and all output has been written.
func (c *Conn) OpenShell(rows, cols int, out io.Writer) (*Terminal, <-chan error, error) {
	sess, err := c.Target().NewSession()
	if err != nil {
		return nil, nil, err
	}
	modes := ssh.TerminalModes{ssh.ECHO: 1, ssh.TTY_OP_ISPEED: 38400, ssh.TTY_OP_OSPEED: 38400}
	if err := sess.RequestPty("xterm-256color", clamp(rows, 24), clamp(cols, 80), modes); err != nil {
		sess.Close()
		return nil, nil, fmt.Errorf("pty: %w", err)
	}
	stdin, err := sess.StdinPipe()
	if err != nil {
		sess.Close()
		return nil, nil, err
	}
	stdout, err := sess.StdoutPipe()
	if err != nil {
		sess.Close()
		return nil, nil, err
	}
	if err := sess.Shell(); err != nil {
		sess.Close()
		return nil, nil, err
	}

	copied := make(chan struct{})
	go func() {
		defer close(copied)
		_, _ = io.Copy(out, stdout)
	}()
	res := make(chan error, 1)
	go func() {
		err := sess.Wait()
		<-copied
		res <- err
	}()
	return &Terminal{sess: sess, stdin: stdin}, res, nil
}

func clamp(v, def int) int {
	if v < 1 || v > 10000 {
		return def
	}
	return v
}

// Write sends keyboard input to the remote shell.
func (t *Terminal) Write(b []byte) (int, error) { return t.stdin.Write(b) }

// Resize informs the remote PTY about a new window size.
func (t *Terminal) Resize(rows, cols int) error {
	return t.sess.WindowChange(clamp(rows, 24), clamp(cols, 80))
}

// Close ends the session. It may be called more than once and from several goroutines: a session is
// closed by the user and by its own end, often at the same moment.
func (t *Terminal) Close() error {
	t.closing.Do(func() {
		t.stdin.Close()
		t.closeErr = t.sess.Close()
	})
	return t.closeErr
}

// ExitCode extracts the remote exit status from the error given by the Terminal's
// result channel; ok is false when the shell ended without a status.
func ExitCode(err error) (code int, ok bool) {
	if err == nil {
		return 0, true
	}
	var ee *ssh.ExitError
	if errors.As(err, &ee) {
		return ee.ExitStatus(), true
	}
	return 0, false
}
