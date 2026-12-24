// Package windowapi is the part of the frontend API that moves a tab into a window of its own and back.
// The sessions of a moved tab keep running: while the tab moves, their output is held in Go until the
// window that takes the tab shows it.
//
// Every exported method of Service is callable from the frontend (internal/app embeds the Service), so
// a helper that is not part of the API must be a function or an unexported method.
package windowapi
