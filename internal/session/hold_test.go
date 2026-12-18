package session

import (
	"strings"
	"testing"
	"time"
)

func TestHoldKeepsOutputBackUntilRelease(t *testing.T) {
	rec := &recorder{}
	w := newOutWriter(rec, "h")
	_, _ = w.Write([]byte("before "))
	w.flush()
	w.ack(len("before ")) // the frontend drew it

	w.hold()
	_, _ = w.Write([]byte("during "))
	w.flush()
	time.Sleep(30 * time.Millisecond) // the flush timer must not send it either
	if got := rec.output("h"); got != "before " {
		t.Fatalf("output leaked while held: %q", got)
	}

	w.release()
	if got := rec.output("h"); got != "before during " {
		t.Fatalf("output after release: %q", got)
	}
	w.close()
}

func TestHoldWaitsForTheFrontendToDrawWhatWasSent(t *testing.T) {
	rec := &recorder{}
	w := newOutWriter(rec, "w")
	_, _ = w.Write([]byte("sent"))
	w.flush() // emitted, not yet acknowledged

	done := make(chan struct{})
	go func() { w.hold(); close(done) }()
	select {
	case <-done:
		t.Fatal("hold returned before the output was acknowledged")
	case <-time.After(60 * time.Millisecond):
	}
	w.ack(len("sent"))
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("hold did not return after the acknowledgement")
	}
	w.close()
}

func TestHoldIsNotStalledByQueuedOutput(t *testing.T) {
	// Bytes still queued in Go count as unacknowledged but were never sent: hold must not wait for them.
	rec := &recorder{}
	w := newOutWriter(rec, "q")
	w.hold()
	_, _ = w.Write([]byte(strings.Repeat("x", 100)))
	start := time.Now()
	w.hold()
	if time.Since(start) > time.Second {
		t.Fatal("hold waited for output that is queued, not sent")
	}
	w.release()
	if got := len(rec.output("q")); got != 100 {
		t.Fatalf("released %d bytes, want 100", got)
	}
	w.close()
}

func TestManagerHoldAndRelease(t *testing.T) {
	m, _ := newManager(nil, nil)
	if err := m.Hold("nope"); err == nil {
		t.Error("holding an unknown session must fail")
	}
	m.Release("nope") // no panic
}
