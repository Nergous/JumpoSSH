package app

import (
	"net/url"
	"strings"

	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/runtime"

	"jumpossh/internal/catalog"
)

// singleInstanceID names the lock of the running program (a UUID, as Wails wants it).
const singleInstanceID = "6f1c2a52-8b0e-4c36-9a4d-3f5b7d1e9c20"

// linkScheme is the address scheme the system hands to the program: jumpossh://connect/<server>,
// where <server> is the name or the ID of a saved server (URL-escaped).
const linkScheme = "jumpossh"

// parseConnectLink extracts the server reference from a jumpossh://connect/<server> address.
func parseConnectLink(arg string) (string, bool) {
	u, err := url.Parse(strings.TrimSpace(arg))
	if err != nil || !strings.EqualFold(u.Scheme, linkScheme) || !strings.EqualFold(u.Host, "connect") {
		return "", false
	}
	ref := strings.Trim(u.Path, "/")
	if ref == "" || strings.Contains(ref, "/") {
		return "", false
	}
	if un, err := url.PathUnescape(ref); err == nil {
		ref = un
	}
	return ref, ref != ""
}

// resolveServerRef finds the saved server a link names: by ID first, then by name (ignoring case).
func resolveServerRef(cfg *catalog.Config, ref string) (string, bool) {
	if s, ok := cfg.ServerByID(ref); ok {
		return s.ID, true
	}
	found := ""
	for _, s := range cfg.Servers {
		if strings.EqualFold(s.Name, ref) {
			if found != "" {
				return "", false // ambiguous: better to do nothing than to log in to a guess
			}
			found = s.ID
		}
	}
	return found, found != ""
}

// openRequests turns the command line of a start (or of a second start) into server IDs.
func (a *App) openRequests(args []string) []string {
	var refs []string
	for _, arg := range args {
		if ref, ok := parseConnectLink(arg); ok {
			refs = append(refs, ref)
		}
	}
	if len(refs) == 0 {
		return nil
	}
	cfg, err := a.cat.Load()
	if err != nil {
		return nil
	}
	var ids []string
	for _, ref := range refs {
		if id, ok := resolveServerRef(cfg, ref); ok {
			ids = append(ids, id)
		}
	}
	return ids
}

// queueOpen remembers servers to open. Before the frontend is ready (a cold start from a link)
// they wait; flushOpen sends them as soon as it is listening.
func (a *App) queueOpen(ids []string) {
	if len(ids) == 0 {
		return
	}
	a.mu.Lock()
	ready := a.uiReady
	if !ready {
		a.openQueue = append(a.openQueue, ids...)
	}
	a.mu.Unlock()
	if ready {
		for _, id := range ids {
			a.emit("app:connect", map[string]string{"id": id})
		}
	}
}

// flushOpen marks the frontend as listening and sends what was queued.
func (a *App) flushOpen() {
	a.mu.Lock()
	a.uiReady = true
	ids := a.openQueue
	a.openQueue = nil
	a.mu.Unlock()
	for _, id := range ids {
		a.emit("app:connect", map[string]string{"id": id})
	}
}

// onSecondLaunch runs in the first program when the user starts it again (or opens a link):
// the window comes to the front and a link is opened.
func (a *App) onSecondLaunch(data options.SecondInstanceData) {
	if ctx := a.context(); ctx != nil {
		runtime.WindowUnminimise(ctx)
		runtime.Show(ctx)
	}
	a.queueOpen(a.openRequests(data.Args))
}
