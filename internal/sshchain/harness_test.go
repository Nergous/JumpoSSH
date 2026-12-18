package sshchain

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"io"
	"net"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"
)

// --- scripted prompter ---------------------------------------------------------

// scriptPrompter answers password prompts through a callback and records them.
type scriptPrompter struct {
	mu           sync.Mutex
	onPassword   func(prompt string, n int) (string, error) // n = number of earlier password prompts
	asked        []string
	confirms     int
	confirmOK    bool
	confirmDelay time.Duration
}

func (s *scriptPrompter) Password(_ context.Context, prompt string) (string, error) {
	s.mu.Lock()
	n := len(s.asked)
	s.asked = append(s.asked, prompt)
	fn := s.onPassword
	s.mu.Unlock()
	if fn == nil {
		return "", ErrCancelled
	}
	return fn(prompt, n)
}

func (s *scriptPrompter) Confirm(context.Context, string, string) (bool, error) {
	time.Sleep(s.confirmDelay)
	s.mu.Lock()
	defer s.mu.Unlock()
	s.confirms++
	return s.confirmOK, nil
}

func (s *scriptPrompter) Questions(context.Context, string, string, []Question) ([]string, error) {
	return nil, ErrCancelled
}

func (s *scriptPrompter) askedList() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.asked...)
}

func (s *scriptPrompter) confirmCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.confirms
}

// --- keys ----------------------------------------------------------------------

// writeKey writes a fresh ed25519 key in OpenSSH format (encrypted when pass != "").
func writeKey(t *testing.T, dir, name, pass string) (string, ssh.PublicKey) {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	var block *pem.Block
	if pass == "" {
		block, err = ssh.MarshalPrivateKey(priv, "")
	} else {
		block, err = ssh.MarshalPrivateKeyWithPassphrase(priv, "", []byte(pass))
	}
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, pem.EncodeToMemory(block), 0o600); err != nil {
		t.Fatal(err)
	}
	sp, err := ssh.NewPublicKey(pub)
	if err != nil {
		t.Fatal(err)
	}
	return path, sp
}

// authLog counts the auth attempts a test server sees.
type authLog struct {
	keys      atomic.Int32
	passwords atomic.Int32
}

// recordAuth returns a server tweak that counts password attempts and accepts
// public keys listed in accepted (counting every attempt).
func recordAuth(log *authLog, accepted ...ssh.PublicKey) func(*ssh.ServerConfig) {
	return func(cfg *ssh.ServerConfig) {
		pw := cfg.PasswordCallback
		cfg.PasswordCallback = func(c ssh.ConnMetadata, p []byte) (*ssh.Permissions, error) {
			log.passwords.Add(1)
			return pw(c, p)
		}
		cfg.PublicKeyCallback = func(_ ssh.ConnMetadata, key ssh.PublicKey) (*ssh.Permissions, error) {
			log.keys.Add(1)
			for _, a := range accepted {
				if string(a.Marshal()) == string(key.Marshal()) {
					return nil, nil
				}
			}
			return nil, io.ErrUnexpectedEOF
		}
	}
}

// --- pausable proxy -------------------------------------------------------------

// proxy forwards TCP to a server and can blackhole the traffic (a half-open
// connection) or drop all connections.
type proxy struct {
	port  int
	black atomic.Bool
	mu    sync.Mutex
	conns []net.Conn
}

func startProxy(t *testing.T, target string) *proxy {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	p := &proxy{port: ln.Addr().(*net.TCPAddr).Port}
	t.Cleanup(func() { ln.Close(); p.kill() })
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			up, err := net.Dial("tcp", target)
			if err != nil {
				c.Close()
				continue
			}
			p.mu.Lock()
			p.conns = append(p.conns, c, up)
			p.mu.Unlock()
			go p.pipe(up, c)
			go p.pipe(c, up)
		}
	}()
	return p
}

func (p *proxy) pipe(dst, src net.Conn) {
	buf := make([]byte, 4096)
	for {
		n, err := src.Read(buf)
		if n > 0 && !p.black.Load() {
			if _, werr := dst.Write(buf[:n]); werr != nil {
				return
			}
		}
		if err != nil {
			dst.Close()
			return
		}
	}
}

// kill closes every proxied connection (the peer sees a reset/EOF).
func (p *proxy) kill() {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, c := range p.conns {
		c.Close()
	}
	p.conns = nil
}
