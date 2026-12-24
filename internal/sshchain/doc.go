// Package sshchain connects to a target through a chain of SSH jump hosts
// using golang.org/x/crypto/ssh and gives out an interactive PTY shell.
//
// Dial walks the hops one by one, each connection tunnelled through the previous one. For every
// hop it checks the host key against known_hosts (an unknown or changed key is a question for
// the user, never accepted silently) and authenticates with the ssh-agent, key files, a password
// or keyboard-interactive answers. Everything it has to ask goes through the Prompter interface;
// a watchdog bounds each handshake and is paused while the user answers.
//
// A Pool shares the authenticated jump hops between connections, so that several servers behind
// the same jump host cost one login. Keepalive requests notice a dead connection.
//
// The package has no user interface and keeps nothing but known_hosts: callers pass the hops and
// the options.
package sshchain
