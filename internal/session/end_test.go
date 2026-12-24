package session

import (
	"testing"
	"time"

	"golang.org/x/crypto/ssh"
)

// A connection that dies ends the shell too, and a server may drop the connection right after the shell
// has exited. Both pieces of news arrive almost together and in any order; the state of the session must
// not depend on which came first.

// finalState waits until the session is over and returns its last state.
func finalState(t *testing.T, m *Manager, rec *recorder, id string) string {
	t.Helper()
	for end := time.Now().Add(5 * time.Second); m.Active() > 0; time.Sleep(2 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatalf("the session did not end, states: %v", rec.states(id))
		}
	}
	states := rec.states(id)
	return states[len(states)-1]
}

func connected(t *testing.T) (*fakeLink, *Manager, *recorder) {
	t.Helper()
	l := newLink()
	m, rec := newManager(l, nil)
	if err := m.Connect(ConnectRequest{ID: "s"}); err != nil {
		t.Fatal(err)
	}
	rec.waitState(t, "s", StateConnected)
	return l, m, rec
}

func shortGrace(t *testing.T, d time.Duration) {
	t.Helper()
	old := endGrace
	endGrace = d
	t.Cleanup(func() { endGrace = old })
}

func TestShellEndedByALostConnectionIsLost(t *testing.T) {
	l, m, rec := connected(t)
	// The network dies: the shell ends without an exit status, then the link reports the loss.
	l.exit <- &ssh.ExitMissingError{}
	time.Sleep(20 * time.Millisecond)
	_ = l.Close()
	if got := finalState(t, m, rec, "s"); got != StateLost {
		t.Errorf("state %q, want %q: the page reconnects only after a lost connection", got, StateLost)
	}
}

func TestExitStatusWinsOverTheConnectionClosedAfterIt(t *testing.T) {
	l, m, rec := connected(t)
	// The user typed "exit" and the server hung up: the news of the closed connection comes first.
	_ = l.Close()
	time.Sleep(20 * time.Millisecond)
	l.exit <- nil
	if got := finalState(t, m, rec, "s"); got != StateClosed {
		t.Errorf("state %q, want %q: a shell that exited was not lost", got, StateClosed)
	}
}

func TestShellEndedWithoutStatusOnALiveConnectionIsClosed(t *testing.T) {
	shortGrace(t, 50*time.Millisecond)
	l, m, rec := connected(t)
	l.exit <- &ssh.ExitMissingError{}
	if got := finalState(t, m, rec, "s"); got != StateClosed {
		t.Errorf("state %q, want %q", got, StateClosed)
	}
}

func TestLostConnectionWithoutNewsFromTheShellIsLost(t *testing.T) {
	shortGrace(t, 50*time.Millisecond)
	l, m, rec := connected(t)
	_ = l.Close()
	if got := finalState(t, m, rec, "s"); got != StateLost {
		t.Errorf("state %q, want %q", got, StateLost)
	}
}

func TestCloseWhileTheEndIsBeingSortedOutIsClosed(t *testing.T) {
	shortGrace(t, time.Minute)
	l, m, rec := connected(t)
	l.exit <- &ssh.ExitMissingError{}
	time.Sleep(20 * time.Millisecond)
	start := time.Now()
	m.Close("s")
	if got := finalState(t, m, rec, "s"); got != StateClosed {
		t.Errorf("state %q, want %q", got, StateClosed)
	}
	if time.Since(start) > 2*time.Second {
		t.Errorf("closing waited %v for the grace period", time.Since(start))
	}
}
