package sshchain

import (
	"context"
	"errors"
	"sync"

	"jumpossh/internal/i18n"
)

// ErrCancelled is returned when the user dismisses a prompt or cancels the connection.
var ErrCancelled error = cancelledError{}

// cancelledError is a comparable value so that errors.Is works, while its text follows the UI language.
type cancelledError struct{}

func (cancelledError) Error() string { return i18n.T("err.cancelled") }

// Question is one line of a keyboard-interactive challenge.
type Question struct {
	Text string
	Echo bool // true: the answer may be shown while typing
}

// Prompter asks the user. Every method must return ErrCancelled when the user
// declines, and should return promptly when ctx is done.
type Prompter interface {
	// Password asks for a secret (password or key passphrase); the input is masked.
	Password(ctx context.Context, prompt string) (string, error)
	// Confirm asks a yes/no question (host key confirmation).
	Confirm(ctx context.Context, title, text string) (bool, error)
	// Questions answers a keyboard-interactive challenge (OTP, MFA...).
	Questions(ctx context.Context, name, instruction string, qs []Question) ([]string, error)
}

// trackedPrompter remembers that the user declined a prompt: x/crypto/ssh does
// not always preserve the callback's error chain, so Dial checks this flag.
// It also pauses the handshake watchdog of the current hop while a prompt is open.
type trackedPrompter struct {
	Prompter
	mu          sync.Mutex
	cancelled   bool
	interactive bool // a prompter refused to ask (ErrInteractionNeeded)
	wd          *watchdog
}

func (t *trackedPrompter) note(err error) error {
	switch {
	case errors.Is(err, ErrCancelled):
		t.mu.Lock()
		t.cancelled = true
		t.mu.Unlock()
	case errors.Is(err, ErrInteractionNeeded):
		t.mu.Lock()
		t.interactive = true
		t.mu.Unlock()
	}
	return err
}

func (t *trackedPrompter) wasInteractive() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.interactive
}

func (t *trackedPrompter) wasCancelled() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.cancelled
}

// resetCancelled forgets a cancellation that was handled locally (a skipped
// key passphrase), so that a later genuine failure is not reported as cancelled.
func (t *trackedPrompter) resetCancelled() {
	t.mu.Lock()
	t.cancelled = false
	t.mu.Unlock()
}

// setWatchdog installs the watchdog of the hop being connected (nil when none).
func (t *trackedPrompter) setWatchdog(w *watchdog) {
	t.mu.Lock()
	t.wd = w
	t.mu.Unlock()
}

func (t *trackedPrompter) watchdog() *watchdog {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.wd
}

// pause stops the handshake countdown; it returns the function that re-arms it.
func (t *trackedPrompter) pause() (resume func()) {
	w := t.watchdog()
	w.pause()
	return w.resume
}

func (t *trackedPrompter) Password(ctx context.Context, prompt string) (string, error) {
	defer t.pause()()
	s, err := t.Prompter.Password(ctx, prompt)
	return s, t.note(err)
}

func (t *trackedPrompter) Confirm(ctx context.Context, title, text string) (bool, error) {
	defer t.pause()()
	ok, err := t.Prompter.Confirm(ctx, title, text)
	return ok, t.note(err)
}

func (t *trackedPrompter) Questions(ctx context.Context, name, instruction string, qs []Question) ([]string, error) {
	defer t.pause()()
	a, err := t.Prompter.Questions(ctx, name, instruction, qs)
	return a, t.note(err)
}
