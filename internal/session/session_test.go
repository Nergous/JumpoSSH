package session

import (
	"context"
	"encoding/base64"
	"errors"
	"io"
	"strings"
	"sync"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"

	"jumpossh/internal/sshchain"
)

// --- fakes: no network, no SSH ---------------------------------------------------

type recorder struct {
	mu     sync.Mutex
	events []event
}

type event struct {
	name    string
	payload any
}

func (r *recorder) Emit(name string, payload any) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.events = append(r.events, event{name, payload})
}

func (r *recorder) states(id string) []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []string
	for _, e := range r.events {
		if m, ok := e.payload.(map[string]string); ok && e.name == "term:state" && m["id"] == id {
			out = append(out, m["state"])
		}
	}
	return out
}

func (r *recorder) output(id string) string {
	r.mu.Lock()
	defer r.mu.Unlock()
	var sb strings.Builder
	for _, e := range r.events {
		if m, ok := e.payload.(map[string]any); ok && e.name == "term:data" && m["id"] == id {
			b, _ := base64.StdEncoding.DecodeString(m["data"].(string))
			sb.Write(b)
		}
	}
	return sb.String()
}

func (r *recorder) waitState(t *testing.T, id, state string) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		for _, s := range r.states(id) {
			if s == state {
				return
			}
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("state %q not reached, got %v", state, r.states(id))
}

type fakeShell struct {
	mu     sync.Mutex
	input  strings.Builder
	rows   int
	closed bool
}

func (s *fakeShell) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.input.Write(p)
	return len(p), nil
}
func (s *fakeShell) Resize(rows, cols int) error {
	s.mu.Lock()
	s.rows = rows
	s.mu.Unlock()
	return nil
}
func (s *fakeShell) Close() error { s.mu.Lock(); s.closed = true; s.mu.Unlock(); return nil }

type fakeLink struct {
	shell *fakeShell
	done  chan struct{}
	exit  chan error
	out   io.Writer
	once  sync.Once
}

func newLink() *fakeLink {
	return &fakeLink{shell: &fakeShell{}, done: make(chan struct{}), exit: make(chan error, 1)}
}

func (l *fakeLink) OpenShell(rows, cols int, out io.Writer) (Shell, <-chan error, error) {
	l.out = out
	return l.shell, l.exit, nil
}
func (l *fakeLink) Done() <-chan struct{} { return l.done }
func (l *fakeLink) Close() error          { l.once.Do(func() { close(l.done) }); return nil }
func (l *fakeLink) Client() *ssh.Client   { return nil }

func (l *fakeLink) Latency(time.Duration) []time.Duration { return nil }

func dialer(l *fakeLink, err error) Dialer {
	return func(ctx context.Context, _ []sshchain.Hop, _ sshchain.Hop, _ sshchain.Prompter, opt sshchain.Options) (Link, error) {
		if err != nil {
			return nil, err
		}
		return l, nil
	}
}

func newManager(l *fakeLink, err error) (*Manager, *recorder) {
	rec := &recorder{}
	return New(rec, dialer(l, err)), rec
}

// --- tests --------------------------------------------------------------------

func TestConnectInputOutputAndExit(t *testing.T) {
	l := newLink()
	m, rec := newManager(l, nil)
	if err := m.Connect(ConnectRequest{ID: "s1", Rows: 24, Cols: 80}); err != nil {
		t.Fatal(err)
	}
	rec.waitState(t, "s1", StateConnected)

	m.Write("s1", "ls\r")
	m.Resize("s1", 30, 100)
	if l.shell.input.String() != "ls\r" || l.shell.rows != 30 {
		t.Errorf("input %q rows %d", l.shell.input.String(), l.shell.rows)
	}

	_, _ = l.out.Write([]byte("hello"))
	l.exit <- nil
	rec.waitState(t, "s1", StateClosed)
	if got := rec.output("s1"); got != "hello" {
		t.Errorf("output %q (must be flushed before the closed state)", got)
	}
	if m.Active() != 0 {
		t.Error("session not removed")
	}
}

func TestDuplicateAndEmptyIDsAreRejected(t *testing.T) {
	l := newLink()
	m, rec := newManager(l, nil)
	if err := m.Connect(ConnectRequest{}); err == nil {
		t.Error("empty id accepted")
	}
	if err := m.Connect(ConnectRequest{ID: "a"}); err != nil {
		t.Fatal(err)
	}
	rec.waitState(t, "a", StateConnected)
	if err := m.Connect(ConnectRequest{ID: "a"}); err == nil {
		t.Error("duplicate id accepted")
	}
	m.Close("a")
	rec.waitState(t, "a", StateClosed)
}

func TestDialFailureAndCancel(t *testing.T) {
	m, rec := newManager(nil, errors.New("boom"))
	_ = m.Connect(ConnectRequest{ID: "f"})
	rec.waitState(t, "f", StateFailed)

	m2, rec2 := newManager(nil, sshchain.ErrCancelled)
	_ = m2.Connect(ConnectRequest{ID: "c"})
	rec2.waitState(t, "c", StateClosed)
}

func TestLostConnectionHasItsOwnState(t *testing.T) {
	l := newLink()
	m, rec := newManager(l, nil)
	_ = m.Connect(ConnectRequest{ID: "x"})
	rec.waitState(t, "x", StateConnected)
	_ = l.Close() // the link dies by itself
	rec.waitState(t, "x", StateLost)
}

func TestOnEndIsCalled(t *testing.T) {
	l := newLink()
	m, rec := newManager(l, nil)
	ended := make(chan string, 1)
	m.OnEnd = func(id string, _ bool) { ended <- id }
	_ = m.Connect(ConnectRequest{ID: "e"})
	rec.waitState(t, "e", StateConnected)
	m.Close("e")
	select {
	case id := <-ended:
		if id != "e" {
			t.Errorf("id %q", id)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("OnEnd not called")
	}
}

func TestOutputIsBatchedAndFlowControlled(t *testing.T) {
	rec := &recorder{}
	w := newOutWriter(rec, "o")
	for i := 0; i < 100; i++ {
		_, _ = w.Write([]byte("0123456789"))
	}
	w.flush()
	rec.mu.Lock()
	n := len(rec.events)
	rec.mu.Unlock()
	if n != 1 {
		t.Errorf("100 tiny writes must go out as one event, got %d", n)
	}

	// Beyond the watermark Write blocks until the frontend acknowledges.
	w = newOutWriter(rec, "o2")
	done := make(chan struct{})
	go func() {
		chunk := make([]byte, 64*1024)
		for i := 0; i < highWatermark/len(chunk)+2; i++ {
			_, _ = w.Write(chunk)
		}
		close(done)
	}()
	select {
	case <-done:
		t.Fatal("writer was not paused")
	case <-time.After(200 * time.Millisecond):
	}
	w.ack(highWatermark)
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("writer not released by ack")
	}
	w.close()
}

func TestClosedWriterUnblocksAndFails(t *testing.T) {
	w := newOutWriter(&recorder{}, "z")
	w.unacked = highWatermark
	errc := make(chan error, 1)
	go func() { _, err := w.Write([]byte("x")); errc <- err }()
	time.Sleep(50 * time.Millisecond)
	w.close()
	select {
	case err := <-errc:
		if err == nil {
			t.Error("write after close must fail")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("blocked writer not released by close")
	}
}

func TestPromptRoundTrip(t *testing.T) {
	rec := &recorder{}
	m := New(rec, nil)
	u := &uiPrompter{m: m, sid: "p"}

	got := make(chan string, 1)
	go func() {
		pw, err := u.Password(context.Background(), "pass:")
		if err != nil {
			got <- "err:" + err.Error()
			return
		}
		got <- pw
	}()
	var id string
	for deadline := time.Now().Add(2 * time.Second); id == "" && time.Now().Before(deadline); time.Sleep(5 * time.Millisecond) {
		rec.mu.Lock()
		for _, e := range rec.events {
			if ev, ok := e.payload.(PromptEvent); ok {
				id = ev.ID
			}
		}
		rec.mu.Unlock()
	}
	if id == "" {
		t.Fatal("no prompt emitted")
	}
	m.AnswerPrompt(id, []string{"secret"}, true)
	if v := <-got; v != "secret" {
		t.Errorf("answer %q", v)
	}

	// Cancelling the context closes the prompt in the UI.
	ctx, cancel := context.WithCancel(context.Background())
	res := make(chan error, 1)
	go func() { _, err := u.Confirm(ctx, "t", "x"); res <- err }()
	time.Sleep(50 * time.Millisecond)
	cancel()
	if err := <-res; !errors.Is(err, sshchain.ErrCancelled) {
		t.Errorf("err %v", err)
	}
}
