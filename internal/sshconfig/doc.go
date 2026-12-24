// Package sshconfig reads an OpenSSH client configuration (~/.ssh/config) and turns it into
// an import bundle: every concrete Host alias becomes a server, every distinct ProxyJump
// chain a route.
//
// Supported: Host blocks (patterns with * ? and !negation; the wildcard blocks supply defaults
// the way OpenSSH does: the first value found for a keyword wins), HostName, User, Port,
// IdentityFile, ProxyJump (comma chains, user@host:port, "none", aliases defined in the file),
// Include with glob patterns (depth limit 5), keywords in any case, key=value, quoted values.
// ProxyCommand and Match blocks cannot be expressed and are only counted as warnings.
//
// The file is somebody else's text, so the work is bounded: file size, number of files and hosts,
// the depth of Include and of jump hosts of jump hosts, the length of a route (16 hops) and the number
// of pattern comparisons of one import. A host that cannot be resolved within them is skipped and counted,
// never imported in part.
package sshconfig
