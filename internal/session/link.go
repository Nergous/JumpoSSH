package session

import (
	"context"
	"io"
	"os"
	"time"

	"golang.org/x/crypto/ssh"

	"jumpossh/internal/sshchain"
)

// --- the real SSH dialer ---------------------------------------------------------

type realLink struct{ c *sshchain.Conn }

func (l realLink) OpenShell(rows, cols int, out io.Writer) (Shell, <-chan error, error) {
	t, done, err := l.c.OpenShell(rows, cols, out)
	if err != nil {
		return nil, nil, err
	}
	return realShell{t}, done, nil
}
func (l realLink) Done() <-chan struct{} { return l.c.Done() }
func (l realLink) Close() error          { return l.c.Close() }
func (l realLink) Client() *ssh.Client   { return l.c.Target() }
func (l realLink) Latency(timeout time.Duration) []time.Duration {
	return l.c.Latency(timeout)
}

type realShell struct{ t *sshchain.Terminal }

func (s realShell) Write(p []byte) (int, error) { return s.t.Write(p) }
func (s realShell) Resize(r, c int) error       { return s.t.Resize(r, c) }
func (s realShell) Close() error                { return s.t.Close() }

func realDial(ctx context.Context, jumps []sshchain.Hop, target sshchain.Hop, p sshchain.Prompter, opt sshchain.Options) (Link, error) {
	if opt.KnownHostsPath == "" {
		opt.KnownHostsPath = os.Getenv("JUMPOSSH_KNOWN_HOSTS")
	}
	c, err := sshchain.Dial(ctx, jumps, target, p, opt)
	if err != nil {
		return nil, err
	}
	return realLink{c}, nil
}
