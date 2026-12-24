// Package sshconfig reads an OpenSSH client configuration (~/.ssh/config) and turns it into
// an import bundle: every concrete Host alias becomes a server, every distinct ProxyJump
// chain a route.
//
// Supported: Host blocks (patterns with * ? and !negation; the wildcard blocks supply defaults
// the way OpenSSH does: the first value found for a keyword wins), HostName, User, Port,
// IdentityFile, ProxyJump (comma chains, user@host:port, "none", aliases defined in the file),
// Include with glob patterns (depth limit 5), keywords in any case, key=value, quoted values.
// ProxyCommand and Match blocks cannot be expressed and are only counted as warnings.
package sshconfig

import (
	"errors"
	"os"
	"os/user"
	"path/filepath"
	"strings"

	"jumpossh/internal/transfer"
)

const (
	maxIncludeDepth = 5
	maxFiles        = 64
	maxFileSize     = 1 << 20
	maxHosts        = 1000
	maxNameRunes    = 100 // the limit of server and route names in the catalog
	maxChain        = 8

	routeDirect = "direct" // the route reference of a server that must not use any jump host
)

// Options override the environment (tests); the zero value uses the real one.
type Options struct {
	Home   string // default: the user's home folder
	SSHDir string // base of relative Include paths; default Home/.ssh
	User   string // login for hosts without User; default: the current OS user
}

// Result is the outcome of a parse.
type Result struct {
	Bundle transfer.Bundle
	// Hosts is the number of concrete aliases found; Servers how many of them became servers.
	Hosts   int
	Servers int
	Routes  int
	// Skipped aliases failed validation (bad host name, user, port, name or jump hop).
	Skipped int
	// ProxyCommands counts aliases that use ProxyCommand (the server is imported without it).
	ProxyCommands int
	// IgnoredMatch counts Match blocks other than "Match all" (not evaluated).
	IgnoredMatch int
	// BadIdentities counts IdentityFile values that were dropped (relative path, unknown token).
	BadIdentities int
	// Warnings is the sum of the counters above: what the user should look at.
	Warnings int
}

// DefaultPath is ~/.ssh/config.
func DefaultPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".ssh", "config")
}

// ParseFile reads the configuration file at path (with its Includes).
func ParseFile(path string, opt Options) (Result, error) {
	st, err := os.Stat(path)
	if err != nil {
		return Result{}, err
	}
	if st.Size() > maxFileSize {
		return Result{}, errors.New("file is too large")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return Result{}, err
	}
	return Parse(data, opt)
}

// Parse converts the text of a configuration file.
func Parse(data []byte, opt Options) (Result, error) {
	opt = opt.withDefaults()
	p := &parser{opt: opt, seen: map[string]bool{}}
	p.cur = &block{patterns: []string{"*"}, opts: map[string]string{}}
	p.blocks = []*block{p.cur}
	p.files = 1
	p.parseText(string(data), 0)
	return p.build(), nil
}

func (o Options) withDefaults() Options {
	if o.Home == "" {
		o.Home, _ = os.UserHomeDir()
	}
	if o.SSHDir == "" {
		o.SSHDir = filepath.Join(o.Home, ".ssh")
	}
	if o.User == "" {
		o.User = currentUser()
	}
	return o
}

// currentUser is the OS login without a domain prefix ("DOMAIN\name" on Windows).
func currentUser() string {
	name := ""
	if u, err := user.Current(); err == nil {
		name = u.Username
	}
	if name == "" {
		name = os.Getenv("USER")
	}
	if name == "" {
		name = os.Getenv("USERNAME")
	}
	if i := strings.LastIndexAny(name, `\`); i >= 0 {
		name = name[i+1:]
	}
	return name
}
