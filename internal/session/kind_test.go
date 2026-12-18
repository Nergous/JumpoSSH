package session

import (
	"context"
	"errors"
	"testing"
	"time"

	"jumpossh/internal/sshchain"
)

// lastState returns the last term:state event of a session.
func (r *recorder) lastState(id string) map[string]string {
	r.mu.Lock()
	defer r.mu.Unlock()
	var last map[string]string
	for _, e := range r.events {
		if m, ok := e.payload.(map[string]string); ok && e.name == "term:state" && m["id"] == id {
			last = m
		}
	}
	return last
}

func TestFailureEventCarriesKindAndHop(t *testing.T) {
	err := &sshchain.HopError{Hop: "u@h:22", Kind: sshchain.KindAuth, Err: errors.New("denied")}
	m, rec := newManager(nil, err)
	_ = m.Connect(ConnectRequest{ID: "k"})
	rec.waitState(t, "k", StateFailed)
	ev := rec.lastState("k")
	if ev["kind"] != "auth" || ev["hop"] != "u@h:22" || ev["message"] != "u@h:22: denied" {
		t.Errorf("%v", ev)
	}
}

func TestChangedHostKeyEventCarriesTheKeys(t *testing.T) {
	err := &sshchain.HostKeyChangedError{Host: "[h]:2200", Fingerprint: "SHA256:new", OldFingerprints: []string{"SHA256:a", "SHA256:b"}, Path: "/kh"}
	m, rec := newManager(nil, err)
	_ = m.Connect(ConnectRequest{ID: "c"})
	rec.waitState(t, "c", StateFailed)
	ev := rec.lastState("c")
	if ev["kind"] != "hostkey_changed" || ev["hostname"] != "[h]:2200" || ev["fingerprint"] != "SHA256:new" ||
		ev["oldFingerprints"] != "SHA256:a,SHA256:b" || ev["knownHosts"] != "/kh" {
		t.Errorf("%v", ev)
	}
}

func TestAutomaticAttemptsAskNobody(t *testing.T) {
	got := make(chan error, 1)
	rec := &recorder{}
	m := New(rec, func(ctx context.Context, _ []sshchain.Hop, _ sshchain.Hop, p sshchain.Prompter, _ sshchain.Options) (Link, error) {
		_, err := p.Password(ctx, "Password:")
		got <- err
		return nil, err
	})
	_ = m.Connect(ConnectRequest{ID: "a", Auto: true})
	select {
	case err := <-got:
		if !errors.Is(err, sshchain.ErrInteractionNeeded) {
			t.Fatalf("%v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("the dialer was not called")
	}
	for _, e := range rec.snapshot() {
		if e.name == "prompt" {
			t.Fatal("an automatic attempt must not open a dialog")
		}
	}
}

func (r *recorder) snapshot() []event {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]event(nil), r.events...)
}
