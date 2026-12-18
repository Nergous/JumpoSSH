package sshchain

import (
	"errors"
	"strings"

	"jumpossh/internal/i18n"
)

// Kind says what went wrong when a connection failed. The UI decides from it whether trying
// again can help (a wrong password never gets better by itself) and which help to offer.
type Kind string

const (
	// KindOther is anything not listed below.
	KindOther Kind = "other"
	// KindNetwork: the TCP connection or the tunnel to the hop could not be opened.
	KindNetwork Kind = "network"
	// KindTimeout: the server accepted the connection but never finished the handshake.
	KindTimeout Kind = "timeout"
	// KindAuth: the server refused every login method (or a key could not be used).
	KindAuth Kind = "auth"
	// KindHostKeyChanged: the server key differs from the one in known_hosts.
	KindHostKeyChanged Kind = "hostkey_changed"
	// KindHostKeyRejected: the user (or the timeout) declined an unknown host key.
	KindHostKeyRejected Kind = "hostkey_rejected"
	// KindInteractive: the attempt needed the user (a password, a code, a host key) but was
	// started automatically, so nobody was asked.
	KindInteractive Kind = "interactive"
)

// HopError is a failure of one hop of the chain. Its text is "<user@host:port>: <cause>".
type HopError struct {
	// Hop is the "user@host:port" label of the hop that failed.
	Hop  string
	Kind Kind
	Err  error
}

func (e *HopError) Error() string { return e.Hop + ": " + e.Err.Error() }
func (e *HopError) Unwrap() error { return e.Err }

func hopErr(h Hop, kind Kind, err error) error {
	return &HopError{Hop: h.label(), Kind: kind, Err: err}
}

// HostKeyChangedError says that a server presented another key than the one in known_hosts.
type HostKeyChangedError struct {
	// Host is the known_hosts name of the server ("host" or "[host]:port").
	Host string
	// Fingerprint is the SHA256 fingerprint of the key the server presented now.
	Fingerprint string
	// OldFingerprints are the fingerprints of the keys known_hosts has for the host.
	OldFingerprints []string
	// Path is the known_hosts file.
	Path string
}

func (e *HostKeyChangedError) Error() string {
	return i18n.T("hostkey.changed", e.Host, e.Fingerprint, e.Path)
}

// ErrInteractionNeeded is returned by a prompter that must not ask anybody.
var ErrInteractionNeeded error = interactionError{}

type interactionError struct{}

func (interactionError) Error() string { return i18n.T("err.interaction_needed") }

// ErrHostKeyRejected is returned when an unknown host key was not trusted.
var ErrHostKeyRejected error = hostKeyRejectedError{}

type hostKeyRejectedError struct{}

func (hostKeyRejectedError) Error() string { return i18n.T("hostkey.rejected") }

// Describe reports what kind of failure err is and which hop it happened on ("" when unknown).
func Describe(err error) (kind Kind, hop string) {
	if err == nil {
		return "", ""
	}
	var he *HopError
	if errors.As(err, &he) {
		return he.Kind, he.Hop
	}
	return classifyKind(err), ""
}

// classifyKind guesses the kind from the cause alone.
func classifyKind(err error) Kind {
	var hk *HostKeyChangedError
	switch {
	case errors.Is(err, ErrInteractionNeeded):
		return KindInteractive
	case errors.As(err, &hk):
		return KindHostKeyChanged
	case errors.Is(err, ErrHostKeyRejected):
		return KindHostKeyRejected
	case errors.Is(err, ErrHandshakeTimeout):
		return KindTimeout
	}
	// x/crypto reports a refused login only as text.
	msg := err.Error()
	if strings.Contains(msg, "unable to authenticate") || strings.Contains(msg, "no supported methods remain") {
		return KindAuth
	}
	return KindOther
}

// handshakeErr wraps the error of a failed handshake of hop with the kind it belongs to.
func handshakeErr(h Hop, err error) error {
	return hopErr(h, classifyKind(err), err)
}
