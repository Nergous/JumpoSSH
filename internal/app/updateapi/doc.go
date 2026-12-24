// Package updateapi is the part of the frontend API that looks for a new version and installs it.
// The work itself (manifest, download, signature, replacing the executable) is done by internal/updater.
//
// Every exported method of Service is callable from the frontend (internal/app embeds the Service), so
// a helper that is not part of the API must be a function or an unexported method.
package updateapi
