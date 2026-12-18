package session

import (
	"context"
	"strings"
	"testing"
	"time"

	"jumpossh/internal/sshchain"
)

// A user-requested close must never be reported as a lost connection, although closing the
// session closes the link at the same moment.
func TestUserCloseIsNeverLost(t *testing.T) {
	for i := 0; i < 100; i++ {
		l := newLink()
		m, rec := newManager(l, nil)
		id := "c" + string(rune('a'+i%26)) + string(rune('0'+i/26))
		if err := m.Connect(ConnectRequest{ID: id}); err != nil {
			t.Fatal(err)
		}
		rec.waitState(t, id, StateConnected)
		m.Close(id)
		rec.waitState(t, id, StateClosed)
		time.Sleep(time.Millisecond)
		for _, s := range rec.states(id) {
			if s == StateLost {
				t.Fatalf("iteration %d: states %v", i, rec.states(id))
			}
		}
	}
}

func TestAckIgnoresNonPositive(t *testing.T) {
	w := newOutWriter(&recorder{}, "a")
	w.unacked = 100
	w.ack(-50)
	w.ack(0)
	if w.unacked != 100 {
		t.Errorf("unacked = %d", w.unacked)
	}
	w.ack(30)
	if w.unacked != 70 {
		t.Errorf("unacked = %d", w.unacked)
	}

	l := newLink()
	m, rec := newManager(l, nil)
	_ = m.Connect(ConnectRequest{ID: "k"})
	rec.waitState(t, "k", StateConnected)
	m.Ack("k", -1<<20) // must not panic or change anything
	m.Close("k")
}

func TestBannerIsSanitized(t *testing.T) {
	got := bannerText("hi\x1b[2J\x1b]0;evil\x07 there\r\nline2\rfake\x9b31m\u202e\x00\n")
	// "\x9b" (the single-byte CSI) is not valid UTF-8, so it is searched for as a substring.
	if strings.ContainsAny(got, "\x1b\x07\x00\u202e") || strings.Contains(got, "\x9b") || strings.Contains(got, "\r\r") {
		t.Errorf("control characters survived: %q", got)
	}
	if got != "hi[2J]0;evil there\r\nline2fake31m\r\n" {
		t.Errorf("got %q", got)
	}

	// End to end: what the dialer's banner callback writes reaches the terminal cleaned.
	l := newLink()
	rec := &recorder{}
	m := New(rec, func(ctx context.Context, _ []sshchain.Hop, _ sshchain.Hop, _ sshchain.Prompter, opt sshchain.Options) (Link, error) {
		opt.Banner("", "welcome\x1b[31m\n")
		return l, nil
	})
	_ = m.Connect(ConnectRequest{ID: "b"})
	rec.waitState(t, "b", StateConnected)
	m.Close("b")
	rec.waitState(t, "b", StateClosed)
	if out := rec.output("b"); strings.Contains(out, "\x1b") || !strings.Contains(out, "welcome") {
		t.Errorf("terminal output %q", out)
	}
}

func TestServerQuestionsAreMarkedAndCleaned(t *testing.T) {
	rec := &recorder{}
	m := New(rec, nil)
	u := &uiPrompter{m: m, sid: "q"}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		_, _ = u.Questions(ctx, "Auth\x1b[31m", "Enter the code\x07\n", []sshchain.Question{{Text: "Code\x1b[0m: ", Echo: true}})
	}()
	var ev PromptEvent
	for deadline := time.Now().Add(2 * time.Second); ev.ID == "" && time.Now().Before(deadline); time.Sleep(5 * time.Millisecond) {
		rec.mu.Lock()
		for _, e := range rec.events {
			if p, ok := e.payload.(PromptEvent); ok {
				ev = p
			}
		}
		rec.mu.Unlock()
	}
	if ev.ID == "" {
		t.Fatal("no prompt")
	}
	if !ev.FromServer {
		t.Error("a server challenge must be marked")
	}
	all := ev.Title + ev.Text + ev.Questions[0].Text
	if strings.ContainsAny(all, "\x1b\x07") {
		t.Errorf("control characters in the prompt: %q", all)
	}
	if ev.Text != "Enter the code" {
		t.Errorf("text %q", ev.Text)
	}

	// Prompts of the program itself are not marked.
	go func() { _, _ = u.Password(ctx, "pass:") }()
	var pw PromptEvent
	for deadline := time.Now().Add(2 * time.Second); pw.ID == "" && time.Now().Before(deadline); time.Sleep(5 * time.Millisecond) {
		rec.mu.Lock()
		for _, e := range rec.events {
			if p, ok := e.payload.(PromptEvent); ok && p.Kind == "password" {
				pw = p
			}
		}
		rec.mu.Unlock()
	}
	if pw.ID == "" || pw.FromServer {
		t.Errorf("password prompt: %+v", pw)
	}
}
