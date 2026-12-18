// Package session runs the interactive SSH sessions of the UI: it dials a chain, opens the
// shell, forwards output to the frontend with batching and flow control, and turns SSH
// questions (passwords, host keys, MFA) into prompts the user answers in a dialog.
//
// It knows nothing about Wails: events leave through the Emitter interface.
package session

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/ssh"

	"jumpossh/internal/i18n"
	"jumpossh/internal/sshchain"
)

// Emitter delivers an event to the frontend.
type Emitter interface {
	Emit(name string, payload any)
}

// Session states reported with the "term:state" event.
const (
	StateConnecting = "connecting"
	StateConnected  = "connected"
	StateFailed     = "failed"
	StateClosed     = "closed"
	// StateLost means an established connection died (network, server restart): the UI may reconnect on its own.
	StateLost = "lost"
)

// Shell is the interactive part of a link.
type Shell interface {
	Write(p []byte) (int, error)
	Resize(rows, cols int) error
	Close() error
}

// Link is an established SSH chain.
type Link interface {
	OpenShell(rows, cols int, out io.Writer) (Shell, <-chan error, error)
	// Done is closed when the connection is lost or closed.
	Done() <-chan struct{}
	Close() error
	// Client is the SSH client of the final server (used for SFTP).
	Client() *ssh.Client
}

// Dialer connects a chain. The default one wraps sshchain.Dial.
type Dialer func(ctx context.Context, jumps []sshchain.Hop, target sshchain.Hop, p sshchain.Prompter, opt sshchain.Options) (Link, error)

// ConnectRequest describes one connection. The caller chooses the session ID so that it can
// listen for events before Connect returns.
type ConnectRequest struct {
	ID         string
	Jumps      []sshchain.Hop
	Target     sshchain.Hop
	Rows, Cols int
	// Auto marks an attempt the program started by itself (an automatic reconnect): nobody is
	// asked anything then, and a connection that needs an answer fails with kind "interactive".
	Auto bool
}

// Manager owns the running sessions.
type Manager struct {
	em   Emitter
	dial Dialer
	// KnownHosts overrides the known_hosts file (tests, JUMPOSSH_KNOWN_HOSTS).
	KnownHosts string
	// OnEnd is called (without locks held) when a session has finished.
	OnEnd func(id string)

	// pool shares the jump hosts between the sessions: panes of one tab that go through the same
	// jump host log in to it once.
	pool *sshchain.Pool

	mu       sync.Mutex
	sessions map[string]*Session
	prompts  map[string]chan promptAnswer
}

// New creates a manager. A nil dial uses the real SSH implementation.
func New(em Emitter, dial Dialer) *Manager {
	if dial == nil {
		dial = realDial
	}
	return &Manager{em: em, dial: dial, pool: sshchain.NewPool(), sessions: map[string]*Session{}, prompts: map[string]chan promptAnswer{}}
}

// ReplaceHostKey forgets the known_hosts keys of host (as reported with a "hostkey_changed"
// failure), so that the next connection asks whether to trust the new key.
func (m *Manager) ReplaceHostKey(host string) error {
	path := m.KnownHosts
	if path == "" {
		path = os.Getenv("JUMPOSSH_KNOWN_HOSTS")
	}
	return sshchain.ReplaceHostKey(context.Background(), path, host)
}

// Session is one running connection.
type Session struct {
	id     string
	cancel context.CancelFunc
	out    *outWriter

	mu    sync.Mutex
	link  Link
	shell Shell
}

func (s *Session) close() {
	s.cancel()
	s.out.close()
	s.mu.Lock()
	shell, link := s.shell, s.link
	s.mu.Unlock()
	if shell != nil {
		shell.Close()
	}
	if link != nil {
		link.Close()
	}
}

// NewID returns a random session ID (tests and the frontend-less callers).
func NewID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// Connect starts a connection in the background. Progress is reported with "term:state" events.
func (m *Manager) Connect(req ConnectRequest) error {
	if req.ID == "" {
		return errors.New(i18n.T("app.bad_session"))
	}
	ctx, cancel := context.WithCancel(context.Background())
	s := &Session{id: req.ID, cancel: cancel}
	s.out = newOutWriter(m.em, req.ID)

	m.mu.Lock()
	if _, exists := m.sessions[req.ID]; exists {
		m.mu.Unlock()
		cancel()
		return errors.New(i18n.T("app.bad_session"))
	}
	m.sessions[req.ID] = s
	m.mu.Unlock()

	go m.run(ctx, s, req)
	return nil
}

func (m *Manager) state(id, state, msg string) {
	m.em.Emit("term:state", map[string]string{"id": id, "state": state, "message": msg})
}

// failed reports a connection that could not be made, with what the UI needs to react: the
// kind of failure, the hop and, for a changed host key, the data of the key.
func (m *Manager) failed(id string, err error) {
	ev := map[string]string{"id": id, "state": StateFailed, "message": err.Error()}
	kind, hop := sshchain.Describe(err)
	ev["kind"], ev["hop"] = string(kind), hop
	var hk *sshchain.HostKeyChangedError
	if errors.As(err, &hk) {
		ev["hostname"] = hk.Host
		ev["fingerprint"] = hk.Fingerprint
		ev["oldFingerprints"] = strings.Join(hk.OldFingerprints, ",")
		ev["knownHosts"] = hk.Path
	}
	m.em.Emit("term:state", ev)
}

func (m *Manager) run(ctx context.Context, s *Session, req ConnectRequest) {
	defer func() {
		s.close()
		m.mu.Lock()
		delete(m.sessions, s.id)
		m.mu.Unlock()
		if m.OnEnd != nil {
			m.OnEnd(s.id)
		}
	}()

	m.state(s.id, StateConnecting, "")
	opt := sshchain.Options{
		KnownHostsPath: m.KnownHosts,
		Pool:           m.pool,
		Banner: func(_ string, msg string) {
			_, _ = s.out.Write([]byte(bannerText(msg)))
		},
	}
	link, err := m.dial(ctx, req.Jumps, req.Target, &uiPrompter{m: m, sid: s.id, auto: req.Auto}, opt)
	if err != nil {
		s.out.flush()
		if errors.Is(err, sshchain.ErrCancelled) {
			m.state(s.id, StateClosed, i18n.T("app.cancelled"))
		} else {
			m.failed(s.id, err)
		}
		return
	}
	s.mu.Lock()
	s.link = link
	s.mu.Unlock()

	shell, done, err := link.OpenShell(req.Rows, req.Cols, s.out)
	if err != nil {
		m.state(s.id, StateFailed, err.Error())
		return
	}
	s.mu.Lock()
	s.shell = shell
	s.mu.Unlock()
	m.state(s.id, StateConnected, "")

	// Closing a session cancels ctx and closes the link, so several of these channels fire at
	// once and select would pick one at random. What the user did decides: after a close
	// request the session is closed, never lost.
	var state, msg string
	if ctx.Err() == nil {
		select {
		case err := <-done:
			if code, ok := sshchain.ExitCode(err); ok {
				state, msg = StateClosed, i18n.T("app.exit_code", code)
			} else {
				state, msg = StateClosed, i18n.T("app.ended")
			}
		case <-ctx.Done():
		case <-link.Done():
			state, msg = StateLost, i18n.T("app.lost")
		}
	}
	s.out.flush()
	if ctx.Err() != nil {
		state, msg = StateClosed, i18n.T("app.closed")
	}
	m.state(s.id, state, msg)
}

func (m *Manager) get(id string) *Session {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.sessions[id]
}

func (m *Manager) shellOf(id string) Shell {
	s := m.get(id)
	if s == nil {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.shell
}

// Write sends keyboard input to the remote shell.
func (m *Manager) Write(id, data string) {
	if sh := m.shellOf(id); sh != nil {
		_, _ = sh.Write([]byte(data))
	}
}

// Resize changes the remote PTY size.
func (m *Manager) Resize(id string, rows, cols int) {
	if sh := m.shellOf(id); sh != nil {
		_ = sh.Resize(rows, cols)
	}
}

// Ack tells that the frontend has drawn n bytes of output; without it a flood of output
// would pile up in the bridge.
func (m *Manager) Ack(id string, n int) {
	if n <= 0 {
		return // a negative number would raise the unacknowledged count and stall the output
	}
	if s := m.get(id); s != nil {
		s.out.ack(n)
	}
}

// Hold stops the output of a session from reaching the frontend and waits until everything sent so
// far has been drawn (acknowledged). What the terminal shows is then exactly what the session has
// produced, so a tab can be moved to another window without losing or repeating a byte: output that
// arrives meanwhile waits in Go until Release. A hold that is never released ends by itself.
func (m *Manager) Hold(id string) error {
	s := m.get(id)
	if s == nil {
		return errors.New(i18n.T("app.bad_session"))
	}
	s.out.hold()
	return nil
}

// Release lets the output of a held session flow again (to whichever window listens).
func (m *Manager) Release(id string) {
	if s := m.get(id); s != nil {
		s.out.release()
	}
}

// Close ends a session (also while it is still connecting).
func (m *Manager) Close(id string) {
	if s := m.get(id); s != nil {
		s.close()
	}
}

// CloseAll ends every session (application shutdown).
func (m *Manager) CloseAll() {
	m.mu.Lock()
	all := make([]*Session, 0, len(m.sessions))
	for _, s := range m.sessions {
		all = append(all, s)
	}
	m.mu.Unlock()
	for _, s := range all {
		s.close()
	}
}

// Active returns how many sessions are running (connecting or connected).
func (m *Manager) Active() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.sessions)
}

// Client returns the SSH client of a connected session.
func (m *Manager) Client(id string) (*ssh.Client, error) {
	s := m.get(id)
	if s == nil {
		return nil, errors.New(i18n.T("app.bad_session"))
	}
	s.mu.Lock()
	link := s.link
	s.mu.Unlock()
	if link == nil || link.Client() == nil {
		return nil, errors.New(i18n.T("session.not_connected"))
	}
	return link.Client(), nil
}

// --- the real SSH dialer ---------------------------------------------------------

type realLink struct{ c *sshchain.Conn }

func (l realLink) OpenShell(rows, cols int, out io.Writer) (Shell, <-chan error, error) {
	t, done, err := l.c.OpenShell(rows, cols, out)
	if err != nil {
		return nil, nil, err
	}
	return realShell{t}, done, nil
}
func (l realLink) Done() <-chan struct{} { return l.c.Done() }
func (l realLink) Close() error          { return l.c.Close() }
func (l realLink) Client() *ssh.Client   { return l.c.Target() }

type realShell struct{ t *sshchain.Terminal }

func (s realShell) Write(p []byte) (int, error) { return s.t.Write(p) }
func (s realShell) Resize(r, c int) error       { return s.t.Resize(r, c) }
func (s realShell) Close() error                { return s.t.Close() }

func realDial(ctx context.Context, jumps []sshchain.Hop, target sshchain.Hop, p sshchain.Prompter, opt sshchain.Options) (Link, error) {
	if opt.KnownHostsPath == "" {
		opt.KnownHostsPath = os.Getenv("JUMPOSSH_KNOWN_HOSTS")
	}
	c, err := sshchain.Dial(ctx, jumps, target, p, opt)
	if err != nil {
		return nil, err
	}
	return realLink{c}, nil
}

// --- output with batching and flow control -----------------------------------------

const (
	flushDelay    = 8 * 1000 * 1000 // 8 ms
	flushSize     = 32 * 1024
	highWatermark = 512 * 1024 // unacknowledged bytes after which the SSH reader is paused
)

type outWriter struct {
	em Emitter
	id string

	emitMu sync.Mutex // keeps the order of emitted chunks

	mu      sync.Mutex
	cond    *sync.Cond
	buf     []byte
	timer   timerHandle
	unacked int
	closed  bool
	held    bool // output is kept back (Hold)
	holdEnd timerHandle
}

type timerHandle interface{ Stop() bool }

func newOutWriter(em Emitter, id string) *outWriter {
	w := &outWriter{em: em, id: id}
	w.cond = sync.NewCond(&w.mu)
	return w
}

// Write queues output; it blocks while the frontend is far behind.
func (w *outWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	for w.unacked >= highWatermark && !w.closed {
		w.cond.Wait()
	}
	if w.closed {
		w.mu.Unlock()
		return 0, io.ErrClosedPipe
	}
	w.buf = append(w.buf, p...)
	w.unacked += len(p)
	big := len(w.buf) >= flushSize
	if !big && w.timer == nil {
		w.timer = afterFunc(flushDelay, w.flush)
	}
	w.mu.Unlock()
	if big {
		w.flush()
	}
	return len(p), nil
}

// flush sends what is queued (nothing while the output is held).
func (w *outWriter) flush() {
	w.emitMu.Lock()
	defer w.emitMu.Unlock()
	w.mu.Lock()
	if w.timer != nil {
		w.timer.Stop()
		w.timer = nil
	}
	if w.held {
		w.mu.Unlock()
		return
	}
	data := w.buf
	w.buf = nil
	w.mu.Unlock()
	if len(data) == 0 {
		return
	}
	w.em.Emit("term:data", map[string]any{
		"id": w.id, "data": base64.StdEncoding.EncodeToString(data), "size": len(data),
	})
}

func (w *outWriter) ack(n int) {
	if n <= 0 {
		return
	}
	w.mu.Lock()
	w.unacked -= n
	if w.unacked < 0 {
		w.unacked = 0
	}
	w.mu.Unlock()
	w.cond.Broadcast()
}

const (
	holdWait    = 3 * time.Second  // how long hold waits for the frontend to draw what it was sent
	holdMaximum = 60 * time.Second // a hold nobody releases ends after this
)

// hold keeps further output back and waits until all output already sent has been acknowledged.
func (w *outWriter) hold() {
	w.mu.Lock()
	w.held = true
	if w.holdEnd != nil {
		w.holdEnd.Stop()
	}
	w.holdEnd = afterFunc(int(holdMaximum), w.release)
	w.mu.Unlock()
	// A flush that was already running has finished once it lets go of emitMu.
	w.emitMu.Lock()
	w.emitMu.Unlock() //nolint:staticcheck // the empty section is the point: wait for a running flush
	deadline := time.Now().Add(holdWait)
	for time.Now().Before(deadline) {
		w.mu.Lock()
		settled := w.closed || w.unacked <= len(w.buf) // everything not acknowledged is still queued here
		w.mu.Unlock()
		if settled {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// release ends a hold and sends what was kept back.
func (w *outWriter) release() {
	w.mu.Lock()
	w.held = false
	if w.holdEnd != nil {
		w.holdEnd.Stop()
		w.holdEnd = nil
	}
	w.mu.Unlock()
	w.flush()
}

func (w *outWriter) close() {
	w.mu.Lock()
	w.closed = true
	if w.holdEnd != nil {
		w.holdEnd.Stop()
		w.holdEnd = nil
	}
	w.mu.Unlock()
	w.cond.Broadcast()
}
