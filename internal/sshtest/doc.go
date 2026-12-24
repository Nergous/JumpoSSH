// Package sshtest is an SSH server for tests, built on golang.org/x/crypto/ssh. It listens on a local
// port, checks a password or public keys, forwards direct-tcpip channels (so it can be a jump host) and
// answers a shell with a predictable echo.
//
// A test starts one server per hop of the chain it needs and connects to them the way the program
// does. The server can drop its connections (a lost network), stop, start again on the same port with
// another host key (a changed key) and tell what passwords were tried on it.
//
// Nothing here touches the user's data: the host keys are made in memory and the port is local. The
// package is used by tests and by tools/testsshd only; the program itself does not link it.
package sshtest
