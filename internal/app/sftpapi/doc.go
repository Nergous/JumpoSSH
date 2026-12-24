// Package sftpapi is the file panel's part of the frontend API: listing and changing remote folders,
// transfers and editing remote files. The work is done by internal/sftpx over the connection of a
// terminal session.
//
// Every exported method of Service is callable from the frontend (internal/app embeds the Service), so
// a helper that is not part of the API must be a function or an unexported method.
package sftpapi
