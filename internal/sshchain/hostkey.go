package sshchain

import (
	"bufio"
	"context"
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"

	"jumpossh/internal/i18n"
)

// defaultConfirmTimeout bounds how long the user may take to answer the "trust this host key"
// question; after that the key is rejected so that nothing waits for it forever.
const defaultConfirmTimeout = 5 * time.Minute

// confirmTimeout is the active limit (a variable only so that tests can shorten it).
var confirmTimeout = defaultConfirmTimeout

// knownHostsLocks holds one semaphore (channel of capacity 1) per known_hosts
// file. It is held only while the file is read or appended to.
var knownHostsLocks sync.Map // cleaned absolute path -> chan struct{}

// promptLocks holds one semaphore per known_hosts file that serialises the
// "trust this key" questions, so that parallel Dials to the same new host ask once.
// Connections to hosts that are already known never touch it.
var promptLocks sync.Map // cleaned absolute path -> chan struct{}

func semaphoreKey(path string) string {
	key := path
	if abs, aerr := filepath.Abs(path); aerr == nil {
		key = abs
	}
	key = filepath.Clean(key)
	if runtime.GOOS == "windows" {
		key = strings.ToLower(key)
	}
	return key
}

// lockIn acquires the semaphore of path in registry, giving up with
// ErrCancelled when ctx ends while waiting.
func lockIn(ctx context.Context, registry *sync.Map, path string) (unlock func(), err error) {
	v, _ := registry.LoadOrStore(semaphoreKey(path), make(chan struct{}, 1))
	sem := v.(chan struct{})
	select {
	case sem <- struct{}{}:
		return func() { <-sem }, nil
	case <-ctx.Done():
		return nil, ErrCancelled
	}
}

// lockKnownHosts acquires the lock of the known_hosts file at path. It gives
// up with ErrCancelled when ctx ends while waiting. The caller must call the
// returned function to release the lock.
func lockKnownHosts(ctx context.Context, path string) (unlock func(), err error) {
	return lockIn(ctx, &knownHostsLocks, path)
}

// hostKeyChecker verifies server keys against an OpenSSH known_hosts file and
// asks the user about unknown hosts (trust on first use). A changed key is
// always rejected.
type hostKeyChecker struct {
	p    Prompter
	path string
}

func newHostKeyChecker(p Prompter, path string) *hostKeyChecker {
	if path == "" {
		if home, err := os.UserHomeDir(); err == nil {
			path = filepath.Join(home, ".ssh", "known_hosts")
		}
	}
	return &hostKeyChecker{p: p, path: path}
}

func (h *hostKeyChecker) ensureFile() error {
	if h.path == "" {
		return errors.New(i18n.T("hostkey.no_path"))
	}
	if err := os.MkdirAll(filepath.Dir(h.path), 0o700); err != nil {
		return err
	}
	f, err := os.OpenFile(h.path, os.O_CREATE|os.O_RDONLY, 0o600)
	if err != nil {
		return err
	}
	return f.Close()
}

// lookup checks key against the file. known is true when the key is listed;
// known=false with a nil error means the host is not in the file at all; a
// changed key or an unreadable file is an error.
func (h *hostKeyChecker) lookup(hostname string, remote net.Addr, key ssh.PublicKey) (known bool, err error) {
	check, err := loadKnownHosts(h.path)
	if err != nil {
		return false, fmt.Errorf("known_hosts: %w", err)
	}
	err = check(hostname, remote, key)
	if err == nil {
		return true, nil
	}
	var ke *knownhosts.KeyError
	if !errors.As(err, &ke) {
		return false, err
	}
	if len(ke.Want) > 0 {
		changed := &HostKeyChangedError{
			Host:        knownhosts.Normalize(hostname),
			Fingerprint: ssh.FingerprintSHA256(key),
			Path:        h.path,
		}
		for _, w := range ke.Want {
			changed.OldFingerprints = append(changed.OldFingerprints, ssh.FingerprintSHA256(w.Key))
		}
		return false, changed
	}
	return false, nil
}

// knownHostsCache holds the parsed known_hosts files, so that parallel connections do not parse
// a big file again and again. An entry is valid while the size and modification time of the
// file are the same as when it was read.
var knownHostsCache sync.Map // cleaned absolute path -> *knownHostsEntry

type knownHostsEntry struct {
	size  int64
	mtime time.Time
	check ssh.HostKeyCallback
}

// loadKnownHosts returns the checker of the known_hosts file at path, parsing it only when it changed.
func loadKnownHosts(path string) (ssh.HostKeyCallback, error) {
	key := semaphoreKey(path)
	st, statErr := os.Stat(path)
	if statErr == nil {
		if v, ok := knownHostsCache.Load(key); ok {
			e := v.(*knownHostsEntry)
			if e.size == st.Size() && e.mtime.Equal(st.ModTime()) {
				return e.check, nil
			}
		}
	}
	check, err := knownhosts.New(path)
	if err != nil {
		return nil, err
	}
	if statErr == nil {
		// Stat again: a write between the stat and the read must not be cached under the old stamp.
		if st2, err := os.Stat(path); err == nil && st2.Size() == st.Size() && st2.ModTime().Equal(st.ModTime()) {
			knownHostsCache.Store(key, &knownHostsEntry{size: st.Size(), mtime: st.ModTime(), check: check})
		}
	}
	return check, nil
}

// ReplaceHostKey forgets the keys known_hosts has for host (a name as in HostKeyChangedError.Host),
// so that the next connection asks about the key again. The old file is kept as <path>.bak.
// path "" is ~/.ssh/known_hosts.
func ReplaceHostKey(ctx context.Context, path, host string) error {
	if path == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return errors.New(i18n.T("hostkey.no_path"))
		}
		path = filepath.Join(home, ".ssh", "known_hosts")
	}
	unlock, err := lockKnownHosts(ctx, path)
	if err != nil {
		return err
	}
	defer unlock()
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	out, removed := dropHost(string(data), host)
	if !removed {
		return errors.New(i18n.T("hostkey.replace_none", host, path))
	}
	if err := os.WriteFile(path+".bak", data, 0o600); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".new-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	_, werr := tmp.WriteString(out)
	if cerr := tmp.Close(); werr == nil {
		werr = cerr
	}
	if werr != nil {
		_ = os.Remove(name)
		return werr
	}
	if err := os.Rename(name, path); err != nil {
		_ = os.Remove(name)
		return err
	}
	knownHostsCache.Delete(semaphoreKey(path))
	return nil
}

// dropHost removes host from the lines of a known_hosts text: from a plain host list, or the
// whole line of a hashed entry. Comments and other hosts stay as they are.
func dropHost(text, host string) (string, bool) {
	var b strings.Builder
	removed := false
	for _, line := range strings.SplitAfter(text, "\n") {
		if line == "" {
			continue
		}
		body := strings.TrimRight(line, "\r\n")
		fields := strings.Fields(body)
		if len(fields) < 3 || strings.HasPrefix(fields[0], "#") {
			b.WriteString(line)
			continue
		}
		hostField := fields[0]
		if strings.HasPrefix(hostField, "@") { // @cert-authority / @revoked
			if len(fields) < 4 {
				b.WriteString(line)
				continue
			}
			hostField = fields[1]
		}
		if !hostsMatch(hostField, host) {
			b.WriteString(line)
			continue
		}
		removed = true
		if strings.HasPrefix(hostField, "|1|") {
			continue // a hashed entry names exactly one host: drop the line
		}
		var rest []string
		for _, h := range strings.Split(hostField, ",") {
			if h != host {
				rest = append(rest, h)
			}
		}
		if len(rest) == 0 {
			continue
		}
		b.WriteString(strings.Replace(line, hostField, strings.Join(rest, ","), 1))
	}
	return b.String(), removed
}

// check looks key up under the file lock (creating the file when missing).
func (h *hostKeyChecker) check(ctx context.Context, hostname string, remote net.Addr, key ssh.PublicKey) (known bool, err error) {
	unlock, err := h.acquire(ctx, &knownHostsLocks)
	if err != nil {
		return false, err
	}
	defer unlock()
	if err := h.ensureFile(); err != nil {
		return false, err
	}
	return h.lookup(hostname, remote, key)
}

// callback verifies a server key. The known_hosts lock is held only while the file is
// read or appended to, never while the user is asked: a known host is accepted at once even
// when another connection waits for an answer.
func (h *hostKeyChecker) callback(ctx context.Context) ssh.HostKeyCallback {
	return func(hostname string, remote net.Addr, key ssh.PublicKey) error {
		if known, err := h.check(ctx, hostname, remote, key); known || err != nil {
			return err
		}
		// One question at a time per file; whoever waited re-checks, as the key may
		// have been trusted meanwhile.
		release, err := h.acquire(ctx, &promptLocks)
		if err != nil {
			return err
		}
		defer release()
		if known, err := h.check(ctx, hostname, remote, key); known || err != nil {
			return err
		}
		if err := h.confirm(ctx, hostname, key); err != nil {
			return err
		}
		// The file may have changed while the prompt was open (another
		// program, a manual edit): never append a duplicate.
		unlock, err := h.acquire(ctx, &knownHostsLocks)
		if err != nil {
			return err
		}
		defer unlock()
		if known, err := h.lookup(hostname, remote, key); known || err != nil {
			return err
		}
		return h.appendKey(hostname, key)
	}
}

// acquire takes a lock of the known_hosts file; the handshake watchdog is paused while
// waiting because that wait may depend on another connection's user prompt.
func (h *hostKeyChecker) acquire(ctx context.Context, registry *sync.Map) (func(), error) {
	if tp, ok := h.p.(*trackedPrompter); ok {
		defer tp.pause()()
	}
	return lockIn(ctx, registry, h.path)
}

// confirm asks the user whether to trust the unknown key. The answer is awaited for
// confirmTimeout at most; then the key is rejected.
func (h *hostKeyChecker) confirm(ctx context.Context, hostname string, key ssh.PublicKey) error {
	text := i18n.T("hostkey.confirm_text",
		knownhosts.Normalize(hostname), key.Type(), ssh.FingerprintSHA256(key))
	title := i18n.T("hostkey.confirm_title")

	// Ask the underlying prompter directly: a timeout is not a cancellation by the user
	// and must not set the "cancelled" mark of the tracked prompter.
	base := h.p
	tp, tracked := h.p.(*trackedPrompter)
	if tracked {
		defer tp.pause()()
		base = tp.Prompter
	}
	cctx, cancel := context.WithTimeout(ctx, confirmTimeout)
	defer cancel()
	type answer struct {
		ok  bool
		err error
	}
	ch := make(chan answer, 1)
	go func() {
		ok, err := base.Confirm(cctx, title, text)
		ch <- answer{ok, err}
	}()
	var ok bool
	var err error
	select {
	case a := <-ch:
		ok, err = a.ok, a.err
		if tracked {
			err = tp.note(err)
		}
		if err != nil && ctx.Err() == nil && cctx.Err() != nil {
			err = errors.New(i18n.T("hostkey.confirm_timeout"))
		}
	case <-cctx.Done():
		if ctx.Err() != nil {
			return ErrCancelled
		}
		return errors.New(i18n.T("hostkey.confirm_timeout"))
	}
	if err != nil {
		return err
	}
	if !ok {
		return ErrHostKeyRejected
	}
	return nil
}

// appendKey adds the key line in one write; a missing trailing newline of the
// file is repaired first so that the new entry never glues to the last line.
func (h *hostKeyChecker) appendKey(hostname string, key ssh.PublicKey) error {
	f, err := os.OpenFile(h.path, os.O_RDWR|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()
	line := knownhosts.Line([]string{knownhosts.Normalize(hostname)}, key) + "\n"
	if needsNewline(f) {
		line = "\n" + line
	}
	_, err = f.WriteString(line)
	return err
}

// needsNewline reports whether the file is not empty and does not end with "\n".
func needsNewline(f *os.File) bool {
	st, err := f.Stat()
	if err != nil || st.Size() == 0 {
		return false
	}
	last := make([]byte, 1)
	if _, err := f.ReadAt(last, st.Size()-1); err != nil {
		return false
	}
	return last[0] != '\n'
}

// algorithms returns the host key algorithms for addr that known_hosts already
// has keys for, so that the server presents a key we can verify instead of
// the first algorithm both sides support (otherwise a stored ed25519 key is
// reported as "changed" when the server prefers RSA).
func (h *hostKeyChecker) algorithms(addr string) []string {
	f, err := os.Open(h.path)
	if err != nil {
		return nil
	}
	defer f.Close()

	target := knownhosts.Normalize(addr)
	var out []string
	seen := map[string]bool{}
	add := func(a string) {
		if !seen[a] {
			seen[a] = true
			out = append(out, a)
		}
	}
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		if len(fields) < 3 || strings.HasPrefix(fields[0], "#") || strings.HasPrefix(fields[0], "@") {
			continue
		}
		if !hostsMatch(fields[0], target) {
			continue
		}
		switch t := fields[1]; t {
		case ssh.KeyAlgoRSA:
			add(ssh.KeyAlgoRSASHA512)
			add(ssh.KeyAlgoRSASHA256)
			add(ssh.KeyAlgoRSA)
		default:
			add(t)
		}
	}
	return out
}

// hostsMatch reports whether the known_hosts host field names target
// (plain comma list or an HMAC-SHA1 hashed entry; wildcard patterns are ignored).
func hostsMatch(field, target string) bool {
	if strings.HasPrefix(field, "|1|") {
		parts := strings.Split(field, "|") // "", "1", salt, hash
		if len(parts) != 4 {
			return false
		}
		salt, err1 := base64.StdEncoding.DecodeString(parts[2])
		want, err2 := base64.StdEncoding.DecodeString(parts[3])
		if err1 != nil || err2 != nil {
			return false
		}
		m := hmac.New(sha1.New, salt)
		m.Write([]byte(target))
		return hmac.Equal(m.Sum(nil), want)
	}
	for _, h := range strings.Split(field, ",") {
		if h == target {
			return true
		}
	}
	return false
}
