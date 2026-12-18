package app

import (
	"errors"

	"jumpossh/internal/i18n"
)

// host is everything the application needs from the window system. The real one (wailsHost) is made
// in run.go; tests leave it nil and use emitHook. Keeping the window behind this small interface keeps
// the rest of the package free of the GUI framework.
type host interface {
	// emit sends an event to the frontend.
	emit(name string, payload any)
	// setTitle changes the window title.
	setTitle(title string)
	// raise brings the main window to the front (restores it when minimised).
	raise()
	// openWindow opens one more window (a tab taken out of the main one). canClose is asked whenever the user
	// tries to close it: false keeps it open (the frontend then asks first).
	openWindow(spec windowSpec, canClose func() bool) error
	// closeWindow closes a window without asking.
	closeWindow(name string)
	// focusWindow brings a window to the front.
	focusWindow(name string)
	// windows lists the open windows with their place on the screen.
	windows() []windowInfo
	// quit ends the program.
	quit()
	// openFile asks for one file ("" when cancelled).
	openFile(o dialogOptions) (string, error)
	// openFiles asks for several files (empty when cancelled).
	openFiles(o dialogOptions) ([]string, error)
	// openDir asks for a folder ("" when cancelled).
	openDir(o dialogOptions) (string, error)
	// openPath opens a file or folder with the system's default program (the file manager for a folder).
	openPath(path string) error
	// saveFile asks where to save ("" when cancelled).
	saveFile(o dialogOptions) (string, error)
}

// windowSpec describes a window opened by openWindow.
type windowSpec struct {
	Name   string // unique; "main" is the first window
	Title  string
	Width  int
	Height int
	// Placed puts the window at X, Y (device-independent pixels of the whole screen); otherwise the system chooses.
	Placed bool
	X, Y   int
}

// windowInfo is an open window and where it is. Order grows with every time the window got the focus.
type windowInfo struct {
	Name          string
	X, Y          int
	Width, Height int
	Minimised     bool
	Order         int64
}

// mainWindow is the name of the window the program starts with.
const mainWindow = "main"

// dialogOptions describes a file dialog.
type dialogOptions struct {
	Title     string
	Directory string // where the dialog starts
	Filename  string // suggested name of a save dialog
	Filters   []fileFilter
}

// fileFilter is one "Name (pattern)" entry of a file dialog.
type fileFilter struct {
	Name    string
	Pattern string // e.g. "*.json"
}

// errNoWindow is returned by the dialogs when there is no window (tests, or before startup).
var errNoWindow = errors.New("no window")

// ui returns the window system, or nil when none is attached yet.
func (a *App) ui() host {
	a.hostMu.RLock()
	defer a.hostMu.RUnlock()
	return a.host
}

func (a *App) setHost(h host) {
	a.hostMu.Lock()
	a.host = h
	a.hostMu.Unlock()
}

// pick runs a dialog on the window system; without one it fails instead of crashing.
func pick[T any](a *App, run func(host) (T, error)) (T, error) {
	h := a.ui()
	if h == nil {
		var zero T
		return zero, errNoWindow
	}
	return run(h)
}

func jsonFilters() []fileFilter {
	return []fileFilter{{Name: i18n.T("app.filter_json"), Pattern: "*.json"}}
}
