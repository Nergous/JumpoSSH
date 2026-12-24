package session

import (
	"math"
	"sort"
	"sync"
	"time"

	"jumpossh/internal/sshchain"
)

const measureTimeout = 5 * time.Second

// States of a hop besides those of sshchain.
const (
	hopWaiting = "waiting" // its turn has not come
	hopFailed  = "failed"
)

// HopTrace is one server on the way of a session. It holds nothing secret.
type HopTrace struct {
	User string `json:"user"`
	Host string `json:"host"`
	Port int    `json:"port"`
	// State is waiting, connecting, connected or failed.
	State string `json:"state"`
	// Latency is a round trip from this computer to the hop in milliseconds; nil while unknown.
	Latency *float64 `json:"latency"`
}

// Trace ("route:state") is the way of a session: its jump hosts and, last, its server.
type Trace struct {
	ID string `json:"id"`
	// Server is the ID of the server the session is for.
	Server string     `json:"server"`
	Hops   []HopTrace `json:"hops"`
}

// tracer keeps the trace of a session and reports every change.
type tracer struct {
	em Emitter

	mu        sync.Mutex
	trace     Trace
	measuring bool
	over      bool // the session has ended: nothing is reported any more
}

func newTracer(em Emitter, req ConnectRequest) *tracer {
	t := &tracer{em: em, trace: Trace{ID: req.ID, Server: req.Server}}
	for _, h := range append(append([]sshchain.Hop{}, req.Jumps...), req.Target) {
		t.trace.Hops = append(t.trace.Hops, HopTrace{User: h.User, Host: h.Host, Port: h.Port, State: hopWaiting})
	}
	return t
}

func (t *tracer) snapshot() Trace {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.copyLocked()
}

func (t *tracer) copyLocked() Trace {
	c := t.trace
	c.Hops = append([]HopTrace{}, c.Hops...)
	return c
}

// change applies fn and emits the result. The lock is held meanwhile, so events leave in order.
func (t *tracer) change(fn func(hops []HopTrace)) {
	t.mu.Lock()
	defer t.mu.Unlock()
	fn(t.trace.Hops)
	if !t.over {
		t.em.Emit("route:state", t.copyLocked())
	}
}

// end silences the tracer. Called before the end of the session is reported: an answer that is still on its
// way must not bring the session back to a page that has forgotten it.
func (t *tracer) end() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.over = true
}

func (t *tracer) progress(i int, state sshchain.HopState, latency time.Duration) {
	t.change(func(hops []HopTrace) {
		hops[i].State = string(state)
		if latency >= 0 {
			hops[i].Latency = millis(latency)
		}
	})
}

// failed marks the hop that was being connected.
func (t *tracer) failed() {
	t.change(func(hops []HopTrace) {
		for i := range hops {
			if hops[i].State == string(sshchain.HopConnecting) {
				hops[i].State = hopFailed
			}
		}
	})
}

// measure asks every hop once; a question that is still open is not repeated.
func (t *tracer) measure(link Link) {
	t.mu.Lock()
	if t.measuring {
		t.mu.Unlock()
		return
	}
	t.measuring = true
	t.mu.Unlock()
	got := link.Latency(measureTimeout)
	t.change(func(hops []HopTrace) {
		t.measuring = false
		for i, d := range got {
			if i < len(hops) {
				hops[i].Latency = millis(d)
			}
		}
	})
}

// millis rounds to a tenth of a millisecond; nil for a round trip that did not come back.
func millis(d time.Duration) *float64 {
	if d < 0 {
		return nil
	}
	ms := math.Round(float64(d)/float64(time.Millisecond)*10) / 10
	return &ms
}

// Traces returns the way of every running session, for a window that has just been opened.
func (m *Manager) Traces() []Trace {
	m.mu.Lock()
	all := make([]*Session, 0, len(m.sessions))
	for _, s := range m.sessions {
		all = append(all, s)
	}
	m.mu.Unlock()
	out := make([]Trace, 0, len(all))
	for _, s := range all {
		out = append(out, s.trace.snapshot())
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// Measure asks every hop of these sessions for a round trip in the background. Nobody is logged in to: the
// request is the one that keeps the connection alive. The results come as "route:state" events; sessions
// that are not connected are skipped.
func (m *Manager) Measure(ids []string) {
	for _, id := range ids {
		s := m.get(id)
		if s == nil {
			continue
		}
		s.mu.Lock()
		link := s.link
		s.mu.Unlock()
		if link != nil {
			go s.trace.measure(link)
		}
	}
}
