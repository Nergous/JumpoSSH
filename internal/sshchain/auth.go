package sshchain

import (
	"context"
	"errors"
	"io/fs"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"

	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/agent"

	"jumpossh/internal/i18n"
)

// maxPassphraseTries is how many times a key passphrase is asked before the
// key is skipped.
const maxPassphraseTries = 3

// manyAgentKeys is the number of agent identities above which they are offered
// after the key files (see orderSigners).
const manyAgentKeys = 5

// authMode is the parsed Hop.Auth.
type authMode int

const (
	authAuto     authMode = iota // agent, key files, password, keyboard-interactive
	authPassword                 // password and keyboard-interactive only
	authKey                      // public key only
)

// parseAuthMode converts Hop.Auth ("", "auto", "password", "key"; case-insensitive).
func parseAuthMode(s string) (authMode, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "", "auto":
		return authAuto, nil
	case "password":
		return authPassword, nil
	case "key":
		return authKey, nil
	}
	return authAuto, errors.New(i18n.T("auth.unknown_mode", s))
}

// authenticator builds the auth methods of every hop of one Dial in the order
// OpenSSH uses: public key (agent, then key files), password,
// keyboard-interactive. What is offered depends on Hop.Auth / Hop.KeyPath.
// Agent identities and key files are loaded lazily and cached, so a key file
// asks for its passphrase at most once per Dial however many hops use it.
type authenticator struct {
	p   Prompter
	opt Options

	// keyMu serialises keySigners, so that a key passphrase is asked once even when
	// several handshakes want the keys. It is held across the passphrase prompt; mu is
	// not, so close, clearErr and takeErr never wait for the user.
	keyMu sync.Mutex

	mu          sync.Mutex
	agentC      net.Conn
	agentKeys   []ssh.Signer
	agentLoaded bool
	files       map[string]*keyFile // by cleaned path
	lastErr     error               // explanation for the current hop's failure
}

// keyFile is the cached result of loading one private key file.
type keyFile struct {
	signer ssh.Signer
	// fail explains why there is no signer (reported when the file was
	// requested explicitly via Hop.KeyPath with Auth "key"); nil for a signer.
	fail      error
	cancelled bool // the user cancelled the passphrase prompt
}

func newAuthenticator(p Prompter, opt Options) *authenticator {
	return &authenticator{p: p, opt: opt, files: map[string]*keyFile{}}
}

func (a *authenticator) close() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.agentC != nil {
		a.agentC.Close()
		a.agentC = nil
	}
}

// clearErr forgets the explanation of the previous hop.
func (a *authenticator) clearErr() {
	a.mu.Lock()
	a.lastErr = nil
	a.mu.Unlock()
}

// takeErr returns (and clears) the reason why public key authentication of
// the current hop could not even be attempted, if any.
func (a *authenticator) takeErr() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	err := a.lastErr
	a.lastErr = nil
	return err
}

// methods returns the ssh auth methods of hop according to its Auth setting.
func (a *authenticator) methods(ctx context.Context, hop Hop) []ssh.AuthMethod {
	mode, _ := parseAuthMode(hop.Auth) // validated by Dial
	var out []ssh.AuthMethod
	if mode != authPassword {
		out = append(out, ssh.PublicKeysCallback(func() ([]ssh.Signer, error) {
			return a.keySigners(ctx, hop, mode)
		}))
	}
	if mode != authKey {
		out = append(out, a.passwordMethods(ctx, hop)...)
	}
	return out
}

// passwordMethods returns the password and keyboard-interactive methods.
func (a *authenticator) passwordMethods(ctx context.Context, hop Hop) []ssh.AuthMethod {
	// The saved password is tried once per hop, a retry is manual.
	saved := &savedSecret{value: hop.Password}
	label := hop.label()
	return []ssh.AuthMethod{
		ssh.RetryableAuthMethod(ssh.PasswordCallback(func() (string, error) {
			if s, ok := saved.take(); ok {
				return s, nil
			}
			return a.p.Password(ctx, label+"'s password:")
		}), 3),
		ssh.RetryableAuthMethod(ssh.KeyboardInteractive(func(name, instruction string, questions []string, echos []bool) ([]string, error) {
			return a.interactive(ctx, label, saved, name, instruction, questions, echos)
		}), 3),
	}
}

// interactive answers a keyboard-interactive challenge, using the saved
// password for the first masked question that looks like a password prompt.
func (a *authenticator) interactive(ctx context.Context, label string, saved *savedSecret, name, instruction string, questions []string, echos []bool) ([]string, error) {
	if len(questions) == 0 {
		return nil, nil
	}
	answers := make([]string, len(questions))
	var ask []Question
	var askIdx []int
	for i, q := range questions {
		echo := i < len(echos) && echos[i]
		if !echo && looksLikePasswordPrompt(q) && !isPasswordChangePrompt(q) {
			if s, ok := saved.take(); ok {
				answers[i] = s
				continue
			}
		}
		ask = append(ask, Question{Text: q, Echo: echo})
		askIdx = append(askIdx, i)
	}
	if len(ask) > 0 {
		got, err := a.p.Questions(ctx, label+" "+name, instruction, ask)
		if err != nil {
			return nil, err
		}
		if len(got) != len(ask) {
			return nil, errors.New(i18n.T("auth.answers_count"))
		}
		for j, i := range askIdx {
			answers[i] = got[j]
		}
	}
	return answers, nil
}

func looksLikePasswordPrompt(q string) bool {
	return strings.Contains(strings.ToLower(q), "password")
}

var changeWordRe = regexp.MustCompile(`\b(new|old|current|retype|re-enter|reenter|confirm|again|repeat)\b`)

// isPasswordChangePrompt reports whether a password question belongs to a password change
// flow (new, old, current, retyped or confirmed password). The saved password must never be
// submitted there: it would become the "new" password or burn the old one.
func isPasswordChangePrompt(q string) bool {
	l := strings.ToLower(q)
	if changeWordRe.MatchString(l) {
		return true
	}
	// Russian word stems (new, old, confirm, repeat) for servers that localize their prompts.
	for _, w := range []string{"нов", "стар", "подтвержд", "подтверд", "повтор"} {
		if strings.Contains(l, w) {
			return true
		}
	}
	return false
}

type savedSecret struct {
	mu    sync.Mutex
	value string
	used  bool
}

func (s *savedSecret) take() (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.used || s.value == "" {
		return "", false
	}
	s.used = true
	return s.value, true
}

// keySigners collects the identities offered to hop: with Hop.KeyPath only
// that key file; otherwise ssh-agent and the key files (Options.KeyPaths or
// the default ~/.ssh keys). A problem that makes key authentication
// impossible is stored for Dial (see takeErr); only a cancelled connection is
// returned as an error.
func (a *authenticator) keySigners(ctx context.Context, hop Hop, mode authMode) ([]ssh.Signer, error) {
	a.keyMu.Lock()
	defer a.keyMu.Unlock()

	var agentKeys []ssh.Signer
	var paths []string
	explicit := hop.KeyPath != ""
	if explicit {
		path, err := expandKeyPath(hop.KeyPath)
		if err != nil {
			a.setErr(err)
			return nil, nil
		}
		paths = []string{path}
	} else {
		agentKeys = a.agentSigners()
		paths = a.keyPaths()
	}

	var files []ssh.Signer
	var firstFail error
	cancelled := false
	for _, path := range paths {
		kf, err := a.loadKeyFile(ctx, path)
		if err != nil {
			return nil, err
		}
		if kf.signer != nil {
			files = append(files, kf.signer)
			continue
		}
		cancelled = cancelled || kf.cancelled
		// An unreadable explicit key is an error only in "key" mode; elsewhere
		// it is skipped and the other methods are tried.
		if explicit && firstFail == nil {
			firstFail = kf.fail
		}
	}

	signers := orderSigners(agentKeys, files)
	if len(signers) == 0 && mode == authKey {
		a.setErr(noKeyReason(firstFail, cancelled))
	}
	return signers, nil
}

func (a *authenticator) setErr(err error) {
	a.mu.Lock()
	a.lastErr = err
	a.mu.Unlock()
}

// noKeyReason explains why "key" mode has nothing to offer.
func noKeyReason(fail error, cancelled bool) error {
	switch {
	case fail != nil:
		return fail
	case cancelled:
		return ErrCancelled
	}
	return errors.New(i18n.T("auth.no_keys"))
}

// orderSigners puts the agent identities before the key files, except when
// the agent holds many keys: x/crypto offers identities one by one and every
// refused one counts as a failed attempt, so servers with a low
// MaxAuthTries answer "Too many authentication failures" before the right
// key file is reached. The heuristic: more than manyAgentKeys agent keys are
// tried after the key files (all of them are still kept).
func orderSigners(agentKeys, files []ssh.Signer) []ssh.Signer {
	out := make([]ssh.Signer, 0, len(agentKeys)+len(files))
	if len(agentKeys) > manyAgentKeys {
		out = append(out, files...)
		return append(out, agentKeys...)
	}
	out = append(out, agentKeys...)
	return append(out, files...)
}

// agentSigners returns the ssh-agent identities (loaded once; the agent
// connection stays open until close, the signatures need it).
func (a *authenticator) agentSigners() []ssh.Signer {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.agentLoaded || a.opt.DisableAgent {
		return a.agentKeys
	}
	a.agentLoaded = true
	conn := dialAgent()
	if conn == nil {
		return nil
	}
	if s, err := agent.NewClient(conn).Signers(); err == nil && len(s) > 0 {
		a.agentC = conn
		a.agentKeys = s
	} else {
		conn.Close()
	}
	return a.agentKeys
}

// loadKeyFile loads one private key file (cached per path). The error result
// is only for a cancelled connection. Callers hold keyMu; mu is not held while
// the passphrase is asked.
func (a *authenticator) loadKeyFile(ctx context.Context, path string) (*keyFile, error) {
	a.mu.Lock()
	kf, ok := a.files[path]
	a.mu.Unlock()
	if ok {
		return kf, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		var pe *fs.PathError
		if errors.As(err, &pe) {
			err = pe.Err
		}
		return a.remember(path, &keyFile{fail: errors.New(i18n.T("auth.key_unreadable", path, err))}), nil
	}
	signer, err := ssh.ParsePrivateKey(data)
	var pm *ssh.PassphraseMissingError
	if errors.As(err, &pm) {
		kf, perr := a.unlockKey(ctx, path, data)
		if perr != nil {
			return nil, perr
		}
		return a.remember(path, kf), nil
	}
	if err != nil {
		return a.remember(path, &keyFile{fail: errors.New(i18n.T("auth.key_unreadable", path, err))}), nil
	}
	return a.remember(path, &keyFile{signer: signer}), nil
}

func (a *authenticator) remember(path string, kf *keyFile) *keyFile {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.files[path] = kf
	return kf
}

// unlockKey asks for the passphrase of an encrypted key, up to
// maxPassphraseTries times (the prompt says when the previous one was wrong).
// Cancelling skips the key and clears the "cancelled" mark of the prompter so
// that a later genuine failure is not reported as a cancellation. Only a
// cancelled connection (ctx) is returned as an error.
func (a *authenticator) unlockKey(ctx context.Context, path string, data []byte) (*keyFile, error) {
	prompt := i18n.T("auth.passphrase", path)
	for try := 0; try < maxPassphraseTries; try++ {
		pass, err := a.p.Password(ctx, prompt)
		if err != nil {
			if errors.Is(err, ErrCancelled) && ctx.Err() == nil {
				a.resetCancelled()
				return &keyFile{fail: ErrCancelled, cancelled: true}, nil // skip this key, try other methods
			}
			return nil, err
		}
		if signer, perr := ssh.ParsePrivateKeyWithPassphrase(data, []byte(pass)); perr == nil {
			return &keyFile{signer: signer}, nil
		}
		prompt = i18n.T("auth.passphrase_retry", path)
	}
	return &keyFile{fail: errors.New(i18n.T("auth.key_bad_passphrase", path))}, nil
}

// resetCancelled clears the prompter's cancellation mark after a skipped key.
func (a *authenticator) resetCancelled() {
	if r, ok := a.p.(interface{ resetCancelled() }); ok {
		r.resetCancelled()
	}
}

// keyPaths lists the key files tried when the hop has no KeyPath of its own.
func (a *authenticator) keyPaths() []string {
	if len(a.opt.KeyPaths) > 0 {
		return a.opt.KeyPaths
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return nil
	}
	var paths []string
	for _, n := range []string{"id_ed25519", "id_ecdsa", "id_rsa"} {
		paths = append(paths, filepath.Join(home, ".ssh", n))
	}
	return paths
}

// expandKeyPath expands "~" and "~/..." to the home directory and rejects
// every other relative path.
func expandKeyPath(p string) (string, error) {
	if p == "~" || strings.HasPrefix(p, "~/") || strings.HasPrefix(p, `~\`) {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", errors.New(i18n.T("auth.key_unreadable", p, err))
		}
		// A list written on Windows ("~\.ssh\id") must work on Linux too, where "\" is not a separator.
		rest := strings.ReplaceAll(p[1:], `\`, "/")
		return filepath.Join(home, strings.TrimLeft(rest, "/")), nil
	}
	if !filepath.IsAbs(p) {
		return "", errors.New(i18n.T("auth.key_path_relative", p))
	}
	return filepath.Clean(p), nil
}
