// Package secrets keeps SSH passwords in the operating system's credential store
// (Windows Credential Manager, the Secret Service on Linux: GNOME Keyring, KWallet)
// instead of plain text files.
package secrets

import (
	"errors"
	"fmt"
	"sync"

	"github.com/zalando/go-keyring"
)

// Service is the application name under which the items are stored.
const Service = "jumpossh"

// ErrNotFound is returned by Get when no password is stored for the account.
var ErrNotFound = errors.New("secret not found")

// ErrUnavailable means the system has no usable credential store (for example
// a Linux session without a running Secret Service).
var ErrUnavailable = errors.New("no credential store available")

// Store is a place for passwords, addressed by account ("user@host:port").
type Store interface {
	Get(account string) (string, error) // ErrNotFound when absent
	Set(account, password string) error
	Delete(account string) error // deleting a missing item is not an error
}

// Account is the identity of a password: the same login on the same host and
// port shares it between servers and jump hosts.
func Account(user, host string, port int) string {
	return fmt.Sprintf("%s@%s:%d", user, host, port)
}

// System is the OS credential store.
type System struct{}

// Open returns the OS credential store after checking that it answers.
func Open() (Store, error) {
	s := System{}
	if _, err := s.Get("probe@jumpossh.invalid:0"); err != nil && !errors.Is(err, ErrNotFound) {
		return nil, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	return s, nil
}

func (System) Get(account string) (string, error) {
	v, err := keyring.Get(Service, account)
	if errors.Is(err, keyring.ErrNotFound) {
		return "", ErrNotFound
	}
	return v, err
}

func (System) Set(account, password string) error {
	return keyring.Set(Service, account, password)
}

func (System) Delete(account string) error {
	err := keyring.Delete(Service, account)
	if errors.Is(err, keyring.ErrNotFound) {
		return nil
	}
	return err
}

// Memory is an in-process store, used by tests so they never touch a real credential store.
type Memory struct {
	mu sync.Mutex
	m  map[string]string
	// Fail, when set, makes every call return it (to test unavailable stores).
	Fail error
	// FailGet, when set, makes only Get fail (a store that can be written but not read).
	FailGet error
}

func NewMemory() *Memory { return &Memory{m: map[string]string{}} }

func (s *Memory) Get(account string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.Fail != nil {
		return "", s.Fail
	}
	if s.FailGet != nil {
		return "", s.FailGet
	}
	v, ok := s.m[account]
	if !ok {
		return "", ErrNotFound
	}
	return v, nil
}

func (s *Memory) Set(account, password string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.Fail != nil {
		return s.Fail
	}
	s.m[account] = password
	return nil
}

func (s *Memory) Delete(account string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.Fail != nil {
		return s.Fail
	}
	delete(s.m, account)
	return nil
}

// Accounts lists the stored accounts (for assertions in tests).
func (s *Memory) Accounts() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]string, 0, len(s.m))
	for k := range s.m {
		out = append(out, k)
	}
	return out
}
