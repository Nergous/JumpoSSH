package monitor

import (
	"bytes"
	"errors"
	"sync"
	"time"

	"golang.org/x/crypto/ssh"
)

const (
	maxOutput   = 256 << 10
	maxFailures = 3 // in a row; then the session is left alone
)

// timeout is how long one measurement may take. A variable only so that tests can change it.
var timeout = 8 * time.Second

// Event ("monitor:sample") carries a measurement of a server.
type Event struct {
	Server string `json:"server"`
	Sample Sample `json:"sample"`
}

// Hub measures servers on request.
type Hub struct {
	// Sessions returns the connected sessions: server -> one session of it.
	Sessions func() map[string]string
	// SSH returns the SSH client of a connected session.
	SSH func(sid string) (*ssh.Client, error)
	// Emit delivers "monitor:sample" to the frontend.
	Emit func(name string, payload any)

	mu      sync.Mutex
	servers map[string]*server
}

// server is what is remembered between two measurements.
type server struct {
	sid      string
	busy     bool
	failures int
	cpu      cpuTime
}

// Poll starts a measurement of each of these servers that is connected and returns those that are. The
// results come as events. A server that has not answered yet is not asked again.
func (h *Hub) Poll(servers []string) []string {
	sessions := h.Sessions()
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.servers == nil {
		h.servers = map[string]*server{}
	}
	for id := range h.servers {
		if sessions[id] == "" {
			delete(h.servers, id)
		}
	}
	connected := []string{}
	for _, id := range servers {
		sid := sessions[id]
		if sid == "" {
			continue
		}
		connected = append(connected, id)
		s := h.servers[id]
		if s == nil || s.sid != sid {
			s = &server{sid: sid}
			h.servers[id] = s
		}
		if s.busy || s.failures >= maxFailures {
			continue
		}
		s.busy = true
		go h.measure(id, s)
	}
	return connected
}

func (h *Hub) measure(id string, s *server) {
	out, err := h.run(s.sid)
	var sample Sample
	var cpu cpuTime
	if err == nil {
		sample, cpu, err = parse(out)
	}

	h.mu.Lock()
	s.busy = false
	switch {
	case errors.Is(err, errUnsupported):
		s.failures = maxFailures // it will not turn into Linux
	case err != nil:
		s.failures++
	default:
		s.failures = 0
		if s.cpu.total > 0 {
			sample.CPU = cpu.since(s.cpu)
		}
		s.cpu = cpu
	}
	current := h.servers[id] == s
	h.mu.Unlock()
	if err == nil && current && h.Emit != nil {
		h.Emit("monitor:sample", Event{Server: id, Sample: sample})
	}
}

// run executes the command. It returns only when the channel is done with, even after a timeout: until
// then the server counts as busy, so a stuck one never collects channels.
func (h *Hub) run(sid string) (string, error) {
	client, err := h.SSH(sid)
	if err != nil {
		return "", err
	}
	sess, err := client.NewSession()
	if err != nil {
		var refused *ssh.OpenChannelError
		if errors.As(err, &refused) && refused.Reason != ssh.ResourceShortage {
			return "", errUnsupported // MaxSessions 1, or a server without exec
		}
		return "", err
	}
	defer sess.Close()
	stop := time.AfterFunc(timeout, func() { sess.Close() })
	defer stop.Stop()
	out := &limited{}
	sess.Stdout = out
	err = sess.Run(command)
	var status *ssh.ExitError
	if errors.As(err, &status) {
		err = nil // a part of the command may fail (no df); parse decides whether the rest is enough
	}
	if out.full {
		return "", errUnsupported
	}
	return out.String(), err
}

var errTooMuch = errors.New("too much output")

// limited collects output up to maxOutput; more than that did not come from the command.
type limited struct {
	bytes.Buffer
	full bool
}

func (l *limited) Write(p []byte) (int, error) {
	if l.Len()+len(p) > maxOutput {
		l.full = true
		return 0, errTooMuch
	}
	return l.Buffer.Write(p)
}
