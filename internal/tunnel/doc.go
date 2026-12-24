// Package tunnel forwards ports through the SSH connections of open sessions: a local port to an
// address the server can reach (ssh -L), a port of the server to an address this computer can reach
// (-R), and a local SOCKS5 proxy that exits from the server (-D).
//
// A tunnel belongs to a server, not to a session: a port can be listened on once, however many panes
// show the same server. The Hub runs each tunnel over one of the sessions of its server and moves it to
// another one when that session ends. It decides in one place, reconcile, which tunnels should run:
// everything that happens (a session connects or ends, the user presses a switch, the rules are edited)
// only changes the facts and calls it.
//
// The package knows nothing about the window or the saved list: rules come in through Hub.Rules,
// connections through Hub.SSH, and events leave through Hub.Emit.
package tunnel
