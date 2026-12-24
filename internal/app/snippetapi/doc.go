// Package snippetapi is the part of the application's API that serves the saved commands (snippets).
//
// The commands live in the settings file with the servers (package catalog). They are typed into terminals
// by the frontend, which also fills in their variables; nothing is run here. App in internal/app embeds
// Service, so its exported methods are callable from the frontend under the name of App.
package snippetapi
