package windowapi

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"

	"jumpossh/internal/app/desktop"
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

// Sessions is what the windows need from the terminal sessions (session.Manager).
type Sessions interface {
	// Hold keeps the output of a session back until Release.
	Hold(sid string) error
	Release(sid string)
	Close(sid string)
}

// Service is the windows part of the API bound to the frontend: its exported methods are callable from there.
type Service struct {
	ui  *desktop.Link
	mgr Sessions
	// quitting is set once the program is closing: windows then close without asking.
	quitting *atomic.Bool
	win      windowState
	effects  Effects
}

// Effects is how the windows of this run were created (effect.go).
type Effects struct {
	Dir       string // where the choice is kept
	Supported bool
	Active    string
}

// New makes the service. quitting is the application's "closing now" flag.
func New(ui *desktop.Link, mgr Sessions, quitting *atomic.Bool, effects Effects) *Service {
	return &Service{ui: ui, mgr: mgr, quitting: quitting, effects: effects}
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
func (a *Service) HoldSessions(sids []string) error {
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
func (a *Service) ReleaseSessions(sids []string) {
	for _, sid := range sids {
		a.mgr.Release(sid)
	}
}

// DetachTab opens a new window that will show the given tab (payload is the frontend's description of
// it, opaque here) and returns its name. The sessions must be held (HoldSessions); the new window takes the tab
// with TakeDetached and releases them. When the window cannot be opened the sessions stay with the caller.
func (a *Service) DetachTab(payload string, sids []string, title string, at *DropPoint) (string, error) {
	h := a.ui.Host()
	if h == nil {
		return "", desktop.ErrNoWindow
	}
	name := fmt.Sprintf("w-%d", a.win.seq.Add(1))
	a.win.mu.Lock()
	if a.win.pending == nil {
		a.win.pending = map[string]pendingTab{}
		a.win.forced = map[string]bool{}
	}
	a.win.pending[name] = pendingTab{payload: payload, sids: sids}
	a.win.mu.Unlock()

	spec := desktop.WindowSpec{Name: name, Title: windowTitle(title), Width: 960, Height: 620}
	if at != nil {
		// The pointer lands on the tab of the new window, as if the tab had been pulled out of the old one.
		spec.Placed, spec.X, spec.Y = true, at.X-60, max(at.Y-48, 0)
	}
	if err := h.OpenWindow(spec, func() bool { return a.mayCloseWindow(name) }); err != nil {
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
func (a *Service) TakeDetached(window string) string {
	a.win.mu.Lock()
	defer a.win.mu.Unlock()
	p, ok := a.win.pending[window]
	if !ok {
		return ""
	}
	delete(a.win.pending, window)
	return p.payload
}

// DropPoint is a place on the screen, and the window that is there.
type DropPoint struct {
	// Window is the open window (other than the one asking) the point is over; "" over the desktop.
	Window string `json:"window"`
	X      int    `json:"x"`
	Y      int    `json:"y"`
}

// DropTarget turns the place where a tab was let go into a screen point and says which other window is there. dx, dy
// are the pointer relative to the top-left corner of window `from` (they may lie outside it: the pointer is captured
// while the button is held).
func (a *Service) DropTarget(from string, dx, dy int) (DropPoint, error) {
	h := a.ui.Host()
	if h == nil {
		return DropPoint{}, desktop.ErrNoWindow
	}
	list := h.Windows()
	for _, w := range list {
		if w.Name == from {
			x, y := w.X+dx, w.Y+dy
			return DropPoint{Window: pickWindow(list, from, x, y), X: x, Y: y}, nil
		}
	}
	return DropPoint{}, errors.New("unknown window: " + from)
}

// pickWindow is the window other than `exclude` that is under the point. Of several overlapping ones the window that
// had the focus last wins: it is the likeliest to be on top.
func pickWindow(list []desktop.WindowInfo, exclude string, x, y int) string {
	best, found := desktop.WindowInfo{}, false
	for _, w := range list {
		if w.Name == exclude || w.Minimised || x < w.X || y < w.Y || x >= w.X+w.Width || y >= w.Y+w.Height {
			continue
		}
		if !found || w.Order > best.Order {
			best, found = w, true
		}
	}
	return best.Name
}

// AdoptTab hands a tab to an open window: it receives the payload as the "tab:adopt" event and is brought to the front.
func (a *Service) AdoptTab(window, payload string) error {
	h := a.ui.Host()
	if h == nil {
		return desktop.ErrNoWindow
	}
	known := false
	for _, w := range h.Windows() {
		known = known || w.Name == window
	}
	if !known {
		return errors.New("unknown window: " + window)
	}
	a.ui.Emit("tab:adopt", map[string]any{"window": window, "payload": payload})
	h.FocusWindow(window)
	return nil
}

// CloseWindow closes an extra window without asking (the frontend asked the user already).
func (a *Service) CloseWindow(window string) error {
	if !windowNameOK(window) {
		return errors.New("not a closable window: " + window)
	}
	h := a.ui.Host()
	if h == nil {
		return desktop.ErrNoWindow
	}
	a.win.mu.Lock()
	if a.win.forced == nil {
		a.win.forced = map[string]bool{}
	}
	a.win.forced[window] = true
	a.win.mu.Unlock()
	h.CloseWindow(window)
	return nil
}

// mayCloseWindow is asked when the user (or the system) closes an extra window. It may close at once only when
// the frontend has agreed (CloseWindow), the program is quitting, or the window never got its tab; otherwise the
// window is kept and its frontend asks what to do with its connections.
func (a *Service) mayCloseWindow(name string) bool {
	if a.quitting.Load() {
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
	a.ui.Emit("window:close-request", map[string]any{"window": name})
	return false
}
