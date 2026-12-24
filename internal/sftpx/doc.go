// Package sftpx is a small SFTP service over an already established ssh.Client:
// directory listing, basic file operations and recursive upload/download with
// progress reporting and cancellation.
//
// A Hub keeps one Client per terminal session and runs its transfers; edit.go opens a remote
// file in a local editor and uploads it back when it is saved.
//
// This is the package for files that go to and from a server. internal/transfer, despite its
// name, is something else: the export file of the server list.
//
// Remote paths are always slash separated and handled with package "path";
// local paths use "path/filepath". A Client is safe for concurrent use.
package sftpx
