// Package desktop is what the application needs from the window system: windows, file dialogs and the
// events sent to the frontend. The real implementation (Wails) lives in internal/app; everything else
// talks to the Host interface through a Link, so the API packages stay free of the GUI framework and
// tests run without a window.
package desktop

import (
	"errors"
	"sync"
)

// Host is the window system.
type Host interface {
	// Emit sends an event to the frontend.
	Emit(name string, payload any)
	// SetTitle changes the window title.
	SetTitle(title string)
	// Raise brings the main window to the front (restores it when minimised).
	Raise()
	// OpenWindow opens one more window (a tab taken out of the main one). canClose is asked whenever the user
	// tries to close it: false keeps it open (the frontend then asks first).
	OpenWindow(spec WindowSpec, canClose func() bool) error
	// CloseWindow closes a window without asking.
	CloseWindow(name string)
	// FocusWindow brings a window to the front.
	FocusWindow(name string)
	// Windows lists the open windows with their place on the screen.
	Windows() []WindowInfo
	// Quit ends the program.
	Quit()
	// OpenFile asks for one file ("" when cancelled).
	OpenFile(o DialogOptions) (string, error)
	// OpenFiles asks for several files (empty when cancelled).
	OpenFiles(o DialogOptions) ([]string, error)
	// OpenDir asks for a folder ("" when cancelled).
	OpenDir(o DialogOptions) (string, error)
	// OpenPath opens a file or folder with the system's default program (the file manager for a folder).
	OpenPath(path string) error
	// SaveFile asks where to save ("" when cancelled).
	SaveFile(o DialogOptions) (string, error)
}

// WindowSpec describes a window opened by OpenWindow.
type WindowSpec struct {
	Name   string // unique; "main" is the first window
	Title  string
	Width  int
	Height int
	// Placed puts the window at X, Y (device-independent pixels of the whole screen); otherwise the system chooses.
	Placed bool
	X, Y   int
}

// WindowInfo is an open window and where it is. Order grows with every time the window got the focus.
type WindowInfo struct {
	Name          string
	X, Y          int
	Width, Height int
	Minimised     bool
	Order         int64
}

// MainWindow is the name of the window the program starts with.
const MainWindow = "main"

// DialogOptions describes a file dialog.
type DialogOptions struct {
	Title     string
	Directory string // where the dialog starts
	Filename  string // suggested name of a save dialog
	Filters   []FileFilter
}

// FileFilter is one "Name (pattern)" entry of a file dialog.
type FileFilter struct {
	Name    string
	Pattern string // e.g. "*.json"
}

// ErrNoWindow is returned by the dialogs when there is no window (tests, or before startup).
var ErrNoWindow = errors.New("no window")

// Link is the application's connection to the window system. The zero value has no window yet: events
// are dropped and dialogs fail with ErrNoWindow. It is shared by the application and its API services
// and safe for use from many goroutines.
type Link struct {
	mu   sync.RWMutex
	host Host

	// EmitHook, when set, receives the events instead of the window (tests). Set it before use.
	EmitHook func(name string, payload any)
}

// Host returns the window system, or nil when none is attached yet.
func (l *Link) Host() Host {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return l.host
}

// Set attaches the window system.
func (l *Link) Set(h Host) {
	l.mu.Lock()
	l.host = h
	l.mu.Unlock()
}

// Emit sends an event to the frontend (to EmitHook when it is set; nowhere without a window).
func (l *Link) Emit(name string, payload any) {
	if l.EmitHook != nil { // tests
		l.EmitHook(name, payload)
		return
	}
	if h := l.Host(); h != nil {
		h.Emit(name, payload)
	}
}

// Pick runs a dialog on the window system; without one it fails instead of crashing.
func Pick[T any](l *Link, run func(Host) (T, error)) (T, error) {
	h := l.Host()
	if h == nil {
		var zero T
		return zero, ErrNoWindow
	}
	return run(h)
}
