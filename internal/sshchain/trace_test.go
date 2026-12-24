package sshchain

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

type progressLog struct {
	mu      sync.Mutex
	events  []string
	latency map[int]time.Duration
}

func (l *progressLog) report(i int, state HopState, d time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if d >= 0 {
		l.latency[i] = d
		return // comes when it comes
	}
	l.events = append(l.events, fmt.Sprint(i, " ", state))
}

func (l *progressLog) measured() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.latency)
}

func TestProgressAndLatency(t *testing.T) {
	jump, target := startServer(t, "ju", "jp"), startServer(t, "tu", "tp")
	log := &progressLog{latency: map[int]time.Duration{}}
	opt := testOptions(t)
	opt.Progress = log.report
	opt.Pool = NewPool()
	dial := func(pass string) (*Conn, error) {
		j, tg := hopOf(jump, "ju"), hopOf(target, "tu")
		j.Password, tg.Password = "jp", pass
		j.Auth, tg.Auth = "password", "password"
		return Dial(ctxT(t), []Hop{j}, tg, &fakePrompter{confirmOK: true}, opt)
	}
	conn, err := dial("tp")
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if got, want := fmt.Sprint(log.events), "[0 connecting 0 connected 1 connecting 1 connected]"; got != want {
		t.Errorf("progress %s, want %s", got, want)
	}
	waitFor(t, func() bool { return log.measured() == 2 })

	got := conn.Latency(5 * time.Second)
	if len(got) != 2 || got[0] < 0 || got[1] < 0 {
		t.Errorf("latency %v", got)
	}
	// A second chain shares the jump host: it is reported all the same.
	log.mu.Lock()
	log.events = nil
	log.mu.Unlock()
	second, err := dial("tp")
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	if got, want := fmt.Sprint(log.events), "[0 connecting 0 connected 1 connecting 1 connected]"; got != want {
		t.Errorf("progress over a shared hop %s, want %s", got, want)
	}

	conn.Close()
	if got := conn.Latency(5 * time.Second); got[0] >= 0 || got[1] >= 0 {
		t.Errorf("a closed chain answered: %v", got)
	}
}
