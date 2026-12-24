package tunnel

import (
	"errors"
	"sync"

	"golang.org/x/crypto/ssh"

	"jumpossh/internal/i18n"
)

// States of a tunnel.
const (
	StateOff      = "off"
	StateStarting = "starting"
	StateOn       = "on"
	StateFailed   = "failed" // it could not listen; Error says why
)

// Status is a tunnel as the frontend sees it.
type Status struct {
	ID    string `json:"id"`
	State string `json:"state"`
	// Error says why a tunnel failed or, for one that is on, why its last connection found no target.
	Error string `json:"error"`
}

// Event ("tunnel:state") carries the tunnels of a server that are not off.
type Event struct {
	Server  string   `json:"server"`
	Tunnels []Status `json:"tunnels"`
}

// Hub runs the tunnels of all servers.
type Hub struct {
	// SSH returns the SSH client of a connected session.
	SSH func(sid string) (*ssh.Client, error)
	// Rules returns the saved tunnels of a server (none for one that is not saved).
	Rules func(server string) ([]Rule, error)
	// Emit delivers "tunnel:state" to the frontend. It is called with a lock held, so that events leave in
	// the order of what they tell: it must not block or call the Hub.
	Emit func(name string, payload any)

	mu      sync.Mutex
	servers map[string]*server
	owner   map[string]string // session -> server
}

// server holds the facts reconcile works with.
type server struct {
	id       string
	sessions []string // the connected ones, oldest first
	// want is what the user asked for with the switch; it goes before Rule.Auto and outlives a lost
	// connection, so that a reconnect brings back what was there.
	want map[string]bool
	runs map[string]*run
}

// run is a tunnel that is wanted: starting, on, or failed (it is then not tried again by itself).
type run struct {
	t      *tunnel
	sid    string
	status Status
}

func (h *Hub) server(id string) *server {
	s := h.servers[id]
	if s == nil {
		if h.servers == nil {
			h.servers = map[string]*server{}
		}
		s = &server{id: id, want: map[string]bool{}, runs: map[string]*run{}}
		h.servers[id] = s
	}
	return s
}

// Open tells which server a session is for, before it connects.
func (h *Hub) Open(sid, serverID string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.owner == nil {
		h.owner = map[string]string{}
	}
	h.owner[sid] = serverID
}

// Connected starts the tunnels of the session's server that are not running yet.
func (h *Hub) Connected(sid string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	id, ok := h.owner[sid]
	if !ok {
		return
	}
	s := h.server(id)
	s.sessions = append(s.sessions, sid)
	for rule, r := range s.runs { // a new connection is a new chance
		if r.status.State == StateFailed {
			delete(s.runs, rule)
		}
	}
	h.reconcile(s, h.rules(id))
}

// Drop forgets an ended session. Its tunnels move to another session of the server. When there is none,
// lost tells whether to remember what the user had switched on or off: the page reconnects after a lost
// connection, while a closed one starts afresh.
func (h *Hub) Drop(sid string, lost bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	id, ok := h.owner[sid]
	if !ok {
		return
	}
	delete(h.owner, sid)
	s := h.servers[id]
	if s == nil {
		return
	}
	was := len(s.sessions)
	for i, x := range s.sessions {
		if x == sid {
			s.sessions = append(s.sessions[:i:i], s.sessions[i+1:]...)
			break
		}
	}
	if len(s.sessions) == was {
		return // it never connected: nothing ran over it
	}
	if len(s.sessions) == 0 && !lost {
		s.want = map[string]bool{}
	}
	h.reconcile(s, h.rules(id))
}

// Switch turns a tunnel on or off until the last session of the server is closed.
func (h *Hub) Switch(serverID, ruleID string, on bool) error {
	rules, err := h.Rules(serverID)
	if err != nil {
		return err
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	s := h.servers[serverID]
	if s == nil || len(s.sessions) == 0 {
		return errors.New(i18n.T("tunnel.not_connected"))
	}
	found := false
	for _, r := range rules {
		found = found || r.ID == ruleID
	}
	if !found {
		return errors.New(i18n.T("tunnel.unknown"))
	}
	s.want[ruleID] = on
	if r := s.runs[ruleID]; r != nil && r.status.State == StateFailed {
		delete(s.runs, ruleID) // try again
	}
	h.reconcile(s, rules)
	return nil
}

// Refresh applies edited rules to the running tunnels: a removed one stops, a changed one restarts, a new
// one that starts by itself does.
func (h *Hub) Refresh() {
	h.mu.Lock()
	defer h.mu.Unlock()
	for id, s := range h.servers {
		if rules, err := h.Rules(id); err == nil { // an unreadable list is no reason to cut connections
			h.reconcile(s, rules)
		}
	}
}

// List returns the tunnels of a server that are not off.
func (h *Hub) List(serverID string) []Status {
	h.mu.Lock()
	defer h.mu.Unlock()
	if s := h.servers[serverID]; s != nil {
		return s.statuses()
	}
	return []Status{}
}

// CloseAll stops everything (application shutdown).
func (h *Hub) CloseAll() {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, s := range h.servers {
		for _, r := range s.runs {
			r.stop()
		}
	}
	h.servers, h.owner = nil, nil
}

func (h *Hub) rules(id string) []Rule {
	rules, err := h.Rules(id)
	if err != nil {
		return nil
	}
	return rules
}

func (r *run) stop() {
	if r.t != nil {
		r.t.cancel()
	}
}

func (s *server) statuses() []Status {
	out := []Status{}
	for _, r := range s.runs {
		out = append(out, r.status)
	}
	return out
}

func (s *server) has(sid string) bool {
	for _, x := range s.sessions {
		if x == sid {
			return true
		}
	}
	return false
}

// reconcile makes the running tunnels of s what they should be: those of rules that are switched on (or
// start by themselves), over a session that is connected. Callers hold h.mu.
func (h *Hub) reconcile(s *server, rules []Rule) {
	changed := false
	wanted := map[string]Rule{}
	if len(s.sessions) > 0 {
		for _, r := range rules {
			on, asked := s.want[r.ID]
			if on || (!asked && r.Auto) {
				wanted[r.ID] = r
			}
		}
	}
	replaced := map[string]<-chan struct{}{}
	for id, r := range s.runs {
		rule, ok := wanted[id]
		if ok && r.t != nil && r.t.rule.sameTunnel(rule) && s.has(r.sid) {
			continue
		}
		r.stop()
		if r.t != nil {
			replaced[id] = r.t.done
		}
		delete(s.runs, id)
		changed = true
	}
	for id, rule := range wanted {
		if s.runs[id] != nil {
			continue
		}
		s.runs[id] = h.start(s, rule, replaced[id])
		changed = true
	}
	if changed {
		h.emit(s)
	}
	if len(s.sessions) == 0 && len(s.want) == 0 {
		delete(h.servers, s.id)
	}
}

func (h *Hub) emit(s *server) {
	if h.Emit != nil {
		h.Emit("tunnel:state", Event{Server: s.id, Tunnels: s.statuses()})
	}
}

func (h *Hub) start(s *server, rule Rule, after <-chan struct{}) *run {
	r := &run{status: Status{ID: rule.ID, State: StateStarting}}
	var client *ssh.Client
	var err error
	for _, sid := range s.sessions {
		if client, err = h.SSH(sid); err == nil {
			r.sid = sid
			break
		}
	}
	// update changes the status of this run as long as it is the current one.
	update := func(state, msg string) {
		h.mu.Lock()
		defer h.mu.Unlock()
		if s.runs[rule.ID] != r || h.servers[s.id] != s || (r.status.State == state && r.status.Error == msg) {
			return
		}
		r.status.State, r.status.Error = state, msg
		h.emit(s)
	}
	r.t = newTunnel(rule, client, func(err error) { update(StateOn, text(err)) })
	if client == nil {
		r.status.State, r.status.Error = StateFailed, text(err)
		close(r.t.done)
		r.t.cancel()
		return r
	}
	go r.t.run(after, func(err error) {
		if err != nil {
			update(StateFailed, text(err))
			return
		}
		update(StateOn, "")
	})
	return r
}

func text(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}
