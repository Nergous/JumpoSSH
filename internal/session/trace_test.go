package session

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"jumpossh/internal/sshchain"
)

type traceLog struct {
	mu     sync.Mutex
	traces []Trace
}

func (l *traceLog) Emit(name string, p any) {
	if t, ok := p.(Trace); ok && name == "route:state" {
		l.mu.Lock()
		l.traces = append(l.traces, t)
		l.mu.Unlock()
	}
}

func (l *traceLog) states() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	var out []string
	for _, t := range l.traces {
		var hops []string
		for _, h := range t.Hops {
			hops = append(hops, h.State)
		}
		out = append(out, strings.Join(hops, ","))
	}
	return strings.Join(out, " | ")
}

// slowLink answers a latency question when it is told to.
type slowLink struct {
	Link
	asked  chan struct{}
	answer chan []time.Duration
}

func (l *slowLink) Latency(time.Duration) []time.Duration {
	l.asked <- struct{}{}
	return <-l.answer
}

var traceReq = ConnectRequest{
	ID: "s", Server: "web", Rows: 1, Cols: 1,
	Jumps:  []sshchain.Hop{{Host: "jump", User: "j", Port: 22, Password: "secret"}},
	Target: sshchain.Hop{Host: "web", User: "w", Port: 2222, Password: "secret"},
}

func TestTraceShowsWhereAConnectionFailed(t *testing.T) {
	log := &traceLog{}
	m := New(log, func(_ context.Context, _ []sshchain.Hop, _ sshchain.Hop, _ sshchain.Prompter, opt sshchain.Options) (Link, error) {
		opt.Progress(0, sshchain.HopConnecting, -1)
		opt.Progress(0, sshchain.HopConnected, -1)
		opt.Progress(0, sshchain.HopConnected, 12340*time.Microsecond)
		opt.Progress(1, sshchain.HopConnecting, -1)
		return nil, errors.New("refused")
	})
	ended := make(chan struct{})
	m.OnEnd = func(string, bool) { close(ended) }
	if err := m.Connect(traceReq); err != nil {
		t.Fatal(err)
	}
	<-ended
	want := "connecting,waiting | connected,waiting | connected,waiting | connected,connecting | connected,failed"
	if got := log.states(); got != want {
		t.Errorf("states\n%s, want\n%s", got, want)
	}
	last := log.traces[len(log.traces)-1]
	if last.ID != "s" || last.Server != "web" || last.Hops[1].Host != "web" || last.Hops[1].Port != 2222 {
		t.Errorf("trace %+v", last)
	}
	if l := last.Hops[0].Latency; l == nil || *l != 12.3 {
		t.Errorf("latency %v", l)
	}
	if last.Hops[1].Latency != nil {
		t.Error("the failed hop has a latency")
	}
}

func TestMeasureAsksOnceAtATime(t *testing.T) {
	log := &traceLog{}
	tr := newTracer(log, traceReq)
	link := &slowLink{asked: make(chan struct{}, 5), answer: make(chan []time.Duration)}
	done := make(chan struct{})
	go func() { tr.measure(link); close(done) }()
	<-link.asked
	tr.measure(link) // returns at once
	if len(link.asked) != 0 {
		t.Error("asked again before the answer")
	}
	link.answer <- []time.Duration{5 * time.Millisecond, -1}
	<-done
	s := tr.snapshot()
	if s.Hops[0].Latency == nil || *s.Hops[0].Latency != 5 || s.Hops[1].Latency != nil {
		t.Errorf("trace %+v", s)
	}
	go func() { <-link.asked; link.answer <- []time.Duration{0, 0} }()
	tr.measure(link)
	if s := tr.snapshot(); s.Hops[1].Latency == nil {
		t.Error("a later question was not asked")
	}

	n := len(log.traces)
	tr.end()
	tr.progress(0, sshchain.HopConnected, time.Millisecond)
	if len(log.traces) != n {
		t.Error("reported after the end of the session")
	}
}
