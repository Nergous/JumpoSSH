// Package app is the desktop application: it builds the window, wires the packages below it together
// and is the API the frontend calls.
//
// The frontend sees one service, App. Every exported method of *App is callable from TypeScript as
// "jumpossh/internal/app.App.<Method>" and has to be listed in frontend/src/api.ts (contract_test.go
// compares the two). App itself holds the saved list, the sessions, quick connect and the open
// requests. Areas with few ties to the rest are services in packages of their own (sftpapi, updateapi,
// windowapi) that App embeds, so their methods are promoted and bound under the same name.
//
// A new area of the API (tunnels, snippets, monitoring) is added the same way: the work in a package
// under internal/, a thin Service in internal/app/<name>api, one embedded field in App.
//
// The GUI framework is used in run.go and by the handler of dropped files only. Everything else reaches
// windows, dialogs and events through desktop.Host, which is why the tests of this package run without
// a window.
//
// The build sets three variables of this package with -ldflags: version, defaultUpdateURL and
// updatePublicKey.
package app
