// Package desktop is what the application needs from the window system: windows, file dialogs and the
// events sent to the frontend. The real implementation (Wails) lives in internal/app; everything else
// talks to the Host interface through a Link, so the API packages stay free of the GUI framework and
// tests run without a window.
package desktop
