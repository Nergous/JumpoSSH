package secrets

import (
	"errors"
	"testing"

	"github.com/zalando/go-keyring"
)

func TestAccount(t *testing.T) {
	if got := Account("admin", "web.example.com", 22); got != "admin@web.example.com:22" {
		t.Error(got)
	}
}

// System is exercised against go-keyring's in-memory mock, never the real credential store.
func TestSystemStoreSemantics(t *testing.T) {
	keyring.MockInit()
	s, err := Open()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Get("a@h:22"); !errors.Is(err, ErrNotFound) {
		t.Errorf("missing item: %v", err)
	}
	if err := s.Set("a@h:22", "pw"); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.Get("a@h:22"); got != "pw" {
		t.Errorf("got %q", got)
	}
	if err := s.Delete("a@h:22"); err != nil {
		t.Fatal(err)
	}
	if err := s.Delete("a@h:22"); err != nil {
		t.Errorf("deleting a missing item must not fail: %v", err)
	}
}

func TestOpenReportsUnavailable(t *testing.T) {
	keyring.MockInitWithError(errors.New("no dbus"))
	if _, err := Open(); !errors.Is(err, ErrUnavailable) {
		t.Errorf("got %v", err)
	}
}
