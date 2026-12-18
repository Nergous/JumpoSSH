package session

import (
	"context"
	"strings"
	"time"

	"jumpossh/internal/i18n"
	"jumpossh/internal/sshchain"
)

// afterFunc is time.AfterFunc; the indirection keeps outWriter free of a concrete timer type.
func afterFunc(d int, f func()) timerHandle { return time.AfterFunc(time.Duration(d), f) }

// PromptEvent is what the frontend shows in its dialog.
type PromptEvent struct {
	ID        string           `json:"id"`
	SessionID string           `json:"sessionId"`
	Kind      string           `json:"kind"` // password | confirm | questions
	Title     string           `json:"title"`
	Text      string           `json:"text"`
	Questions []PromptQuestion `json:"questions,omitempty"`
	// FromServer is true when the title, text or questions were written by the SSH server (a
	// keyboard-interactive challenge), not by this program: the dialog should say so, since a
	// hostile server can word a challenge like a message of the application.
	FromServer bool `json:"fromServer,omitempty"`
}

// PromptQuestion is one line of a keyboard-interactive challenge.
type PromptQuestion struct {
	Text string `json:"text"`
	Echo bool   `json:"echo"`
}

type promptAnswer struct {
	answers []string
	ok      bool
}

// AnswerPrompt delivers the user's answer to a pending prompt.
func (m *Manager) AnswerPrompt(id string, answers []string, ok bool) {
	m.mu.Lock()
	ch := m.prompts[id]
	m.mu.Unlock()
	if ch != nil {
		select {
		case ch <- promptAnswer{answers: answers, ok: ok}:
		default:
		}
	}
}

// uiPrompter implements sshchain.Prompter on top of frontend dialogs.
type uiPrompter struct {
	m   *Manager
	sid string
	// auto: the attempt was not started by the user, so nobody is asked.
	auto bool
}

func (u *uiPrompter) ask(ctx context.Context, ev PromptEvent) (promptAnswer, error) {
	if u.auto {
		return promptAnswer{}, sshchain.ErrInteractionNeeded
	}
	m := u.m
	ev.ID = NewID()
	ev.SessionID = u.sid
	ch := make(chan promptAnswer, 1)
	m.mu.Lock()
	m.prompts[ev.ID] = ch
	m.mu.Unlock()
	defer func() {
		m.mu.Lock()
		delete(m.prompts, ev.ID)
		m.mu.Unlock()
	}()

	m.em.Emit("prompt", ev)
	select {
	case ans := <-ch:
		if !ans.ok {
			return ans, sshchain.ErrCancelled
		}
		return ans, nil
	case <-ctx.Done():
		m.em.Emit("prompt:close", ev.ID)
		return promptAnswer{}, sshchain.ErrCancelled
	}
}

func (u *uiPrompter) Password(ctx context.Context, prompt string) (string, error) {
	ans, err := u.ask(ctx, PromptEvent{Kind: "password", Title: i18n.T("app.password_title"), Text: prompt})
	if err != nil {
		return "", err
	}
	if len(ans.answers) == 0 {
		return "", sshchain.ErrCancelled
	}
	return ans.answers[0], nil
}

func (u *uiPrompter) Confirm(ctx context.Context, title, text string) (bool, error) {
	ans, err := u.ask(ctx, PromptEvent{Kind: "confirm", Title: title, Text: text})
	if err != nil {
		return false, err
	}
	return ans.ok, nil
}

func (u *uiPrompter) Questions(ctx context.Context, name, instruction string, qs []sshchain.Question) ([]string, error) {
	ev := PromptEvent{Kind: "questions", Title: "SSH: " + strings.TrimSpace(cleanText(name)), Text: strings.TrimSpace(cleanText(instruction)), FromServer: true}
	for _, q := range qs {
		ev.Questions = append(ev.Questions, PromptQuestion{Text: cleanText(q.Text), Echo: q.Echo})
	}
	ans, err := u.ask(ctx, ev)
	if err != nil {
		return nil, err
	}
	return ans.answers, nil
}
