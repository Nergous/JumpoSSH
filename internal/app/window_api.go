package app

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"

	"jumpossh/internal/i18n"
)

// Windows. The first window ("main") is the whole program; a tab can be taken out of it into a window of its
// own and put back. The SSH sessions never move: they live here in Go, and what moves is the terminal that
// shows them. The frontends do the work (each one owns the tabs it shows); Go opens and closes the windows,
// keeps the output of a moving session back for the moment of the switch, and hands the tab over.

type pendingTab struct {
	payload string
	sids    []string
}

// windowState is the bookkeeping of the extra windows.
type windowState struct {
	seq atomic.Int64

	mu      sync.Mutex
	pending map[string]pendingTab // window name -> the tab it is going to show (until the window takes it)
	forced  map[string]bool       // windows that may close without asking
}

// windowNameOK says whether name is the name of an extra window (w-1, w-2, ...).
func windowNameOK(name string) bool {
	rest, ok := strings.CutPrefix(name, "w-")
	if !ok || rest == "" || len(rest) > 9 {
		return false
	}
	for _, c := range rest {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

// HoldSessions stops the output of the sessions from reaching any window (it is kept in Go) and
// waits until what was already sent has been drawn. The frontend then reads the screens of the
// terminals it is about to move. ReleaseSessions ends the hold.
func (a *App) HoldSessions(sids []string) error {
	for i, sid := range sids {
		if err := a.mgr.Hold(sid); err != nil {
			for _, done := range sids[:i] {
				a.mgr.Release(done)
			}
			return err
		}
	}
	return nil
}

// ReleaseSessions lets the output of the sessions flow again, to the window that listens to them.
func (a *App) ReleaseSessions(sids []string) {
	for _, sid := range sids {
		a.mgr.Release(sid)
	}
}

// DetachTab opens a new window that will show the given tab (payload is the frontend's description of
// it, opaque here) and returns its name. The sessions must be held (HoldSessions); the new window takes the tab
// with TakeDetached and releases them. When the window cannot be opened the sessions stay with the caller.
func (a *App) DetachTab(payload string, sids []string, title string) (string, error) {
	h := a.ui()
	if h == nil {
		return "", errNoWindow
	}
	name := fmt.Sprintf("w-%d", a.win.seq.Add(1))
	a.win.mu.Lock()
	if a.win.pending == nil {
		a.win.pending = map[string]pendingTab{}
		a.win.forced = map[string]bool{}
	}
	a.win.pending[name] = pendingTab{payload: payload, sids: sids}
	a.win.mu.Unlock()

	spec := windowSpec{Name: name, Title: windowTitle(title), Width: 960, Height: 620}
	if err := h.openWindow(spec, func() bool { return a.mayCloseWindow(name) }); err != nil {
		a.win.mu.Lock()
		delete(a.win.pending, name)
		a.win.mu.Unlock()
		return "", err
	}
	return name, nil
}

func windowTitle(title string) string {
	base := i18n.T("app.title")
	if title == "" {
		return base
	}
	return base + " - " + title
}

// TakeDetached gives a new window the tab it was opened for ("" when there is none: a window that was
// opened by hand, or a second call).
func (a *App) TakeDetached(window string) string {
	a.win.mu.Lock()
	defer a.win.mu.Unlock()
	p, ok := a.win.pending[window]
	if !ok {
		return ""
	}
	delete(a.win.pending, window)
	return p.payload
}

// AdoptTab hands a tab back to the main window: it receives the payload as the "tab:adopt" event, and
// is brought to the front.
func (a *App) AdoptTab(payload string) error {
	h := a.ui()
	if h == nil {
		return errNoWindow
	}
	a.emit("tab:adopt", payload)
	h.focusWindow(mainWindow)
	return nil
}

// CloseWindow closes an extra window without asking (the frontend asked the user already).
func (a *App) CloseWindow(window string) error {
	if !windowNameOK(window) {
		return errors.New("not a closable window: " + window)
	}
	h := a.ui()
	if h == nil {
		return errNoWindow
	}
	a.win.mu.Lock()
	if a.win.forced == nil {
		a.win.forced = map[string]bool{}
	}
	a.win.forced[window] = true
	a.win.mu.Unlock()
	h.closeWindow(window)
	return nil
}

// mayCloseWindow is asked when the user (or the system) closes an extra window. It may close at once only when
// the frontend has agreed (CloseWindow), the program is quitting, or the window never got its tab; otherwise the
// window is kept and its frontend asks what to do with its connections.
func (a *App) mayCloseWindow(name string) bool {
	if a.forceQuit.Load() {
		return true
	}
	a.win.mu.Lock()
	if a.win.forced[name] {
		delete(a.win.forced, name)
		a.win.mu.Unlock()
		return true
	}
	p, waiting := a.win.pending[name]
	if waiting {
		delete(a.win.pending, name)
	}
	a.win.mu.Unlock()
	if waiting {
		// The window is closed before it took its tab: nobody can reach those sessions any more.
		for _, sid := range p.sids {
			a.mgr.Close(sid)
		}
		return true
	}
	a.emit("window:close-request", map[string]any{"window": name})
	return false
}
