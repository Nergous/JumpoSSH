// Package catalog is the saved server list: servers.json for servers, groups, routes and
// settings, the system credential store for the passwords.
//
// When no credential store is available (Secrets == nil) passwords stay in the file. Files of
// older versions (servers.txt, jumps.txt) are converted on the first start.
//
// The list leaves and enters the program as a transfer.Bundle: internal/transfer writes and reads
// the export file, internal/sshconfig makes a bundle out of ~/.ssh/config.
//
// All methods are safe for concurrent use.
package catalog
