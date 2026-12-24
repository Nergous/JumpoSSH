// Package transfer reads and writes the export file of the server list.
//
// The file is JSON. Without a passphrase it holds no passwords. With a passphrase the whole
// payload (entries and passwords) is encrypted with AES-256-GCM, the key derived with scrypt,
// so a password never lands in a file in clear text.
//
// Version 2 carries groups, routes, tags and favourites; version 1 files (servers and one list
// of jump hosts) are still readable.
//
// The name means moving the list between installations. Moving files to and from a server is
// internal/sftpx; nothing here touches a network.
package transfer
