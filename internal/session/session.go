package session

import (
	"context"
	"crypto/rand"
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

// endGrace is how long the end of a connected session waits for the other half of the news (see awaitEnd).
// A variable only so that tests can change it.
var endGrace = time.Second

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
	// Latency measures a round trip to every hop, the target last; -1 where no answer came in time.
	Latency(timeout time.Duration) []time.Duration
}

// Dialer connects a chain. The default one wraps sshchain.Dial.
type Dialer func(ctx context.Context, jumps []sshchain.Hop, target sshchain.Hop, p sshchain.Prompter, opt sshchain.Options) (Link, error)

// ConnectRequest describes one connection. The caller chooses the session ID so that it can
// listen for events before Connect returns.
type ConnectRequest struct {
	ID string
	// Server is the ID of the saved server, for Connected.
	Server     string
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
	// OnConnected is called (without locks held) when the shell of a session is open.
	OnConnected func(id string)
	// OnEnd is called (without locks held) when a session has finished; lost tells that its connection
	// broke, in contrast to one that was closed or never made.
	OnEnd func(id string, lost bool)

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
	server string
	cancel context.CancelFunc
	out    *outWriter
	trace  *tracer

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
	s := &Session{id: req.ID, server: req.Server, cancel: cancel}
	s.out = newOutWriter(m.em, req.ID)
	s.trace = newTracer(m.em, req)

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
	lost := false
	defer func() {
		s.close()
		m.mu.Lock()
		delete(m.sessions, s.id)
		m.mu.Unlock()
		if m.OnEnd != nil {
			m.OnEnd(s.id, lost)
		}
	}()

	m.state(s.id, StateConnecting, "")
	opt := sshchain.Options{
		KnownHostsPath: m.KnownHosts,
		Pool:           m.pool,
		Banner: func(_ string, msg string) {
			_, _ = s.out.Write([]byte(bannerText(msg)))
		},
		Progress: s.trace.progress,
	}
	link, err := m.dial(ctx, req.Jumps, req.Target, &uiPrompter{m: m, sid: s.id, auto: req.Auto}, opt)
	if err != nil {
		s.out.flush()
		if errors.Is(err, sshchain.ErrCancelled) {
			s.trace.end()
			m.state(s.id, StateClosed, i18n.T("app.cancelled"))
		} else {
			s.trace.failed()
			s.trace.end()
			m.failed(s.id, err)
		}
		return
	}
	s.mu.Lock()
	s.link = link
	s.mu.Unlock()

	shell, done, err := link.OpenShell(req.Rows, req.Cols, s.out)
	if err != nil {
		s.trace.end()
		m.state(s.id, StateFailed, err.Error())
		return
	}
	s.mu.Lock()
	s.shell = shell
	s.mu.Unlock()
	m.state(s.id, StateConnected, "")
	if m.OnConnected != nil {
		m.OnConnected(s.id)
	}

	// Closing a session cancels ctx and closes the link, so several of these channels fire at
	// once and select would pick one at random. What the user did decides: after a close
	// request the session is closed, never lost.
	var state, msg string
	if ctx.Err() == nil {
		state, msg = awaitEnd(ctx, link, done)
	}
	s.out.flush()
	if ctx.Err() != nil {
		state, msg = StateClosed, i18n.T("app.closed")
	}
	lost = state == StateLost
	s.trace.end()
	m.state(s.id, state, msg)
}

// awaitEnd waits until a connected session ends by itself and says how. It returns nothing when ctx
// ended first (the user closed the session).
//
// Two things end a session: the shell exits (done) or the connection is gone (link.Done). They often
// come together and in any order: a dead connection ends the shell too, and a server may hang up right
// after the shell has exited. So the first one alone does not tell what happened, and the other is
// waited for, for endGrace at most:
//   - a shell that exited with a status was ended by the user or by the server: closed, whatever
//     happens to the connection around it;
//   - a shell that ended without a status on a connection that is gone was cut off: lost, which is
//     the state the page reconnects from.
func awaitEnd(ctx context.Context, link Link, done <-chan error) (state, msg string) {
	var shellErr error
	exited, lost := false, false
	select {
	case shellErr = <-done:
		exited = true
	case <-link.Done():
		lost = true
	case <-ctx.Done():
		return "", ""
	}

	grace := time.NewTimer(endGrace)
	defer grace.Stop()
	if _, status := sshchain.ExitCode(shellErr); exited && !status {
		select {
		case <-link.Done():
			lost = true
		case <-grace.C:
		case <-ctx.Done():
			return "", ""
		}
	} else if lost {
		select {
		case shellErr = <-done:
			exited = true
		case <-grace.C:
		case <-ctx.Done():
			return "", ""
		}
	}

	if exited {
		if code, ok := sshchain.ExitCode(shellErr); ok {
			return StateClosed, i18n.T("app.exit_code", code)
		}
	}
	if lost {
		return StateLost, i18n.T("app.lost")
	}
	return StateClosed, i18n.T("app.ended")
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

// Connected returns the servers that have an open terminal, each with one of its sessions: the same one as
// long as it lasts.
func (m *Manager) Connected() map[string]string {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := map[string]string{}
	for id, s := range m.sessions {
		s.mu.Lock()
		open := s.shell != nil
		s.mu.Unlock()
		if best, ok := out[s.server]; open && (!ok || id < best) {
			out[s.server] = id
		}
	}
	return out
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
