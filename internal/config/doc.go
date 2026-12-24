// Package config reads and writes the plain-text list files servers.txt and jumps.txt
// (the format of the original prototype, kept for migration): fields are separated by ';',
// everything after the last required field is the literal password.
//
// Its Entry (name, address, login, port, password) and the Validate functions are also what the
// other packages use for one server or one hop of a route.
package config
