package sshtest

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"io"
	"net"
	"strconv"
	"sync"

	"golang.org/x/crypto/ssh"
)

// TB is the part of *testing.T that Start needs.
type TB interface {
	Helper()
	Fatal(args ...any)
	Cleanup(func())
}

// Options describe one server. The zero value accepts nobody.
type Options struct {
	// User and Password are the login that is accepted; an empty Password turns password logins off.
	User, Password string
	// Keys are the public keys User may log in with.
	Keys []ssh.PublicKey
	// Port to listen on; 0 takes a free one. A fixed port is for a server that comes back after Close.
	Port int
	// HostKey is the key of the server; nil makes a fresh one.
	HostKey ssh.Signer
	// Banner is sent before authentication.
	Banner string
	// Shell serves an interactive session of the server; nil is EchoShell.
	Shell func(s *Server, ch ssh.Channel)
	// Exec answers a command that is run without a terminal; nil refuses commands.
	Exec func(command string) string
	// NoForwarding refuses to connect or to listen for the client, as AllowTcpForwarding no does.
	NoForwarding bool
	// Tweak may change the server configuration after everything above was applied.
	Tweak func(*ssh.ServerConfig)
}

// Server is a running test server.
type Server struct {
	// Port is the local port the server listens on.
	Port int

	signer ssh.Signer
	shell  func(s *Server, ch ssh.Channel)
	ln     net.Listener
	noFwd  bool
	exec   func(command string) string

	mu        sync.Mutex
	conns     map[net.Conn]struct{}
	passwords []string
	logins    int
}

// NewSigner makes a host or user key.
func NewSigner() (ssh.Signer, error) {
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	return ssh.NewSignerFromKey(priv)
}

// Start runs a server for the duration of a test.
func Start(t TB, opt Options) *Server {
	t.Helper()
	s, err := Listen(opt)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)
	return s
}

// Listen runs a server until Close.
func Listen(opt Options) (*Server, error) {
	s := &Server{signer: opt.HostKey, shell: opt.Shell, noFwd: opt.NoForwarding, exec: opt.Exec, conns: map[net.Conn]struct{}{}}
	if s.signer == nil {
		key, err := NewSigner()
		if err != nil {
			return nil, err
		}
		s.signer = key
	}
	if s.shell == nil {
		s.shell = EchoShell
	}

	cfg := &ssh.ServerConfig{
		PasswordCallback: func(c ssh.ConnMetadata, p []byte) (*ssh.Permissions, error) {
			s.mu.Lock()
			s.passwords = append(s.passwords, string(p))
			s.mu.Unlock()
			if opt.Password != "" && c.User() == opt.User && string(p) == opt.Password {
				return nil, nil
			}
			return nil, errors.New("denied")
		},
	}
	if len(opt.Keys) > 0 {
		cfg.PublicKeyCallback = func(c ssh.ConnMetadata, key ssh.PublicKey) (*ssh.Permissions, error) {
			for _, k := range opt.Keys {
				if c.User() == opt.User && bytes.Equal(k.Marshal(), key.Marshal()) {
					return nil, nil
				}
			}
			return nil, errors.New("denied")
		}
	}
	if opt.Banner != "" {
		cfg.BannerCallback = func(ssh.ConnMetadata) string { return opt.Banner }
	}
	if opt.Tweak != nil {
		opt.Tweak(cfg)
	}
	cfg.AddHostKey(s.signer)

	ln, err := net.Listen("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(opt.Port)))
	if err != nil {
		return nil, err
	}
	s.ln = ln
	s.Port = ln.Addr().(*net.TCPAddr).Port
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go s.serve(c, cfg)
		}
	}()
	return s, nil
}

// Addr is the address of the server ("127.0.0.1:port").
func (s *Server) Addr() string { return net.JoinHostPort("127.0.0.1", strconv.Itoa(s.Port)) }

// HostKey is the public key the server presents.
func (s *Server) HostKey() ssh.PublicKey { return s.signer.PublicKey() }

// Close stops the server and drops its connections. It may be called more than once.
func (s *Server) Close() {
	s.ln.Close()
	s.Drop()
}

// Drop closes every established connection, as a network failure would; the server keeps listening.
func (s *Server) Drop() {
	s.mu.Lock()
	defer s.mu.Unlock()
	for c := range s.conns {
		c.Close()
	}
}

// Passwords returns every password that was tried on the server, in order.
func (s *Server) Passwords() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.passwords...)
}

// Logins is the number of connections that passed authentication.
func (s *Server) Logins() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.logins
}

func (s *Server) serve(c net.Conn, cfg *ssh.ServerConfig) {
	s.mu.Lock()
	s.conns[c] = struct{}{}
	s.mu.Unlock()
	defer func() {
		c.Close()
		s.mu.Lock()
		delete(s.conns, c)
		s.mu.Unlock()
	}()

	sc, chans, reqs, err := ssh.NewServerConn(c, cfg)
	if err != nil {
		return
	}
	defer sc.Close()
	s.mu.Lock()
	s.logins++
	s.mu.Unlock()
	go s.requests(sc, reqs)
	for nc := range chans {
		switch nc.ChannelType() {
		case "direct-tcpip":
			if s.noFwd {
				_ = nc.Reject(ssh.Prohibited, "no")
				continue
			}
			forward(nc)
		case "session":
			ch, creqs, err := nc.Accept()
			if err != nil {
				continue
			}
			go s.session(ch, creqs)
		default:
			_ = nc.Reject(ssh.UnknownChannelType, "no")
		}
	}
}

// forward connects a direct-tcpip channel to its destination: what makes the server a jump host.
func forward(nc ssh.NewChannel) {
	var p struct {
		Host     string
		Port     uint32
		OrigHost string
		OrigPort uint32
	}
	if err := ssh.Unmarshal(nc.ExtraData(), &p); err != nil {
		_ = nc.Reject(ssh.ConnectionFailed, "bad payload")
		return
	}
	dst, err := net.Dial("tcp", net.JoinHostPort(p.Host, strconv.Itoa(int(p.Port))))
	if err != nil {
		_ = nc.Reject(ssh.ConnectionFailed, err.Error())
		return
	}
	ch, creqs, err := nc.Accept()
	if err != nil {
		dst.Close()
		return
	}
	go ssh.DiscardRequests(creqs)
	splice(ch, dst)
}

// splice copies both ways in the background; the end of one direction is passed on alone, as sshd does.
func splice(ch ssh.Channel, c net.Conn) {
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		_, _ = io.Copy(c, ch)
		_ = c.(*net.TCPConn).CloseWrite()
	}()
	go func() {
		defer wg.Done()
		_, _ = io.Copy(ch, c)
		_ = ch.CloseWrite()
	}()
	go func() {
		wg.Wait()
		ch.Close()
		c.Close()
	}()
}

// requests serves tcpip-forward: the server listens for the client (ssh -R).
func (s *Server) requests(sc *ssh.ServerConn, reqs <-chan *ssh.Request) {
	listeners := map[string]net.Listener{}
	defer func() {
		for _, ln := range listeners {
			ln.Close()
		}
	}()
	for r := range reqs {
		var p struct {
			Host string
			Port uint32
		}
		ok := false
		addr := ""
		if ssh.Unmarshal(r.Payload, &p) == nil {
			addr = net.JoinHostPort(p.Host, strconv.Itoa(int(p.Port)))
		}
		switch r.Type {
		case "tcpip-forward":
			if s.noFwd {
				break
			}
			if ln, err := net.Listen("tcp", addr); err == nil {
				listeners[addr], ok = ln, true
				go offer(sc, ln, p.Host, p.Port)
			}
		case "cancel-tcpip-forward":
			if ln := listeners[addr]; ln != nil {
				ln.Close()
				delete(listeners, addr)
				ok = true
			}
		}
		if r.WantReply {
			_ = r.Reply(ok, nil)
		}
	}
}

// offer hands every connection to ln to the client.
func offer(sc *ssh.ServerConn, ln net.Listener, host string, port uint32) {
	for {
		c, err := ln.Accept()
		if err != nil {
			return
		}
		from := c.RemoteAddr().(*net.TCPAddr)
		ch, creqs, err := sc.OpenChannel("forwarded-tcpip", ssh.Marshal(struct {
			Host     string
			Port     uint32
			OrigHost string
			OrigPort uint32
		}{host, port, from.IP.String(), uint32(from.Port)}))
		if err != nil {
			c.Close()
			continue
		}
		go ssh.DiscardRequests(creqs)
		splice(ch, c)
	}
}

func (s *Server) session(ch ssh.Channel, reqs <-chan *ssh.Request) {
	for r := range reqs {
		ok := r.Type == "pty-req" || r.Type == "shell" || r.Type == "window-change"
		var cmd struct{ Line string }
		if r.Type == "exec" && s.exec != nil {
			ok = ssh.Unmarshal(r.Payload, &cmd) == nil
		}
		if r.WantReply {
			_ = r.Reply(ok, nil)
		}
		if r.Type == "shell" {
			go s.shell(s, ch)
		}
		if r.Type == "exec" && ok {
			go func() {
				_, _ = io.WriteString(ch, s.exec(cmd.Line))
				_, _ = ch.SendRequest("exit-status", false, ssh.Marshal(struct{ S uint32 }{0}))
				ch.Close()
			}()
		}
	}
}

// EchoShell answers every piece of input with "got:" and the input. Input that contains "exit" ends
// the session with exit status 3.
func EchoShell(_ *Server, ch ssh.Channel) {
	buf := make([]byte, 256)
	for {
		n, err := ch.Read(buf)
		if err != nil {
			return
		}
		if bytes.Contains(buf[:n], []byte("exit")) {
			_, _ = ch.SendRequest("exit-status", false, ssh.Marshal(struct{ S uint32 }{3}))
			ch.Close()
			return
		}
		_, _ = ch.Write(append([]byte("got:"), buf[:n]...))
	}
}
