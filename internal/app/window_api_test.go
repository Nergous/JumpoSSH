package app

import (
	"errors"
	"sync"
	"testing"
)

// fakeHost records what the application asks of the window system.
type fakeHost struct {
	mu       sync.Mutex
	opened   []windowSpec
	closed   []string
	focused  []string
	canClose map[string]func() bool
	openErr  error
}

func newFakeHost() *fakeHost { return &fakeHost{canClose: map[string]func() bool{}} }

func (f *fakeHost) emit(string, any)      {}
func (f *fakeHost) setTitle(string)       {}
func (f *fakeHost) raise()                {}
func (f *fakeHost) quit()                 {}
func (f *fakeHost) openPath(string) error { return nil }
func (f *fakeHost) openWindow(s windowSpec, can func() bool) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.openErr != nil {
		return f.openErr
	}
	f.opened = append(f.opened, s)
	f.canClose[s.Name] = can
	return nil
}
func (f *fakeHost) closeWindow(n string) {
	f.mu.Lock()
	f.closed = append(f.closed, n)
	can := f.canClose[n]
	f.mu.Unlock()
	if can != nil {
		can()
	}
}
func (f *fakeHost) focusWindow(n string) {
	f.mu.Lock()
	f.focused = append(f.focused, n)
	f.mu.Unlock()
}
func (f *fakeHost) openFile(dialogOptions) (string, error)    { return "", nil }
func (f *fakeHost) openFiles(dialogOptions) ([]string, error) { return nil, nil }
func (f *fakeHost) openDir(dialogOptions) (string, error)     { return "", nil }
func (f *fakeHost) saveFile(dialogOptions) (string, error)    { return "", nil }

func windowTestApp(t *testing.T) (*App, *fakeHost, *[]string) {
	t.Helper()
	a, _ := testApp(t)
	h := newFakeHost()
	a.setHost(h)
	var events []string
	a.emitHook = func(name string, payload any) {
		if m, ok := payload.(map[string]any); ok {
			if w, ok := m["window"].(string); ok {
				name += ":" + w
			}
		}
		events = append(events, name)
	}
	return a, h, &events
}

func TestDetachOpensAWindowThatTakesItsTabOnce(t *testing.T) {
	a, h, _ := windowTestApp(t)
	name, err := a.DetachTab(`{"tab":1}`, nil, "web-01")
	if err != nil {
		t.Fatal(err)
	}
	if !windowNameOK(name) || len(h.opened) != 1 || h.opened[0].Name != name {
		t.Fatalf("name %q opened %+v", name, h.opened)
	}
	if got := a.TakeDetached(name); got != `{"tab":1}` {
		t.Fatalf("payload %q", got)
	}
	if got := a.TakeDetached(name); got != "" {
		t.Fatalf("a second take must find nothing, got %q", got)
	}
	if got := a.TakeDetached("w-999"); got != "" {
		t.Fatalf("unknown window got %q", got)
	}
}

func TestEachDetachedWindowHasItsOwnName(t *testing.T) {
	a, _, _ := windowTestApp(t)
	n1, _ := a.DetachTab("a", nil, "")
	n2, _ := a.DetachTab("b", nil, "")
	if n1 == n2 {
		t.Fatalf("both windows are called %q", n1)
	}
}

func TestDetachFailureLeavesNothingPending(t *testing.T) {
	a, h, _ := windowTestApp(t)
	h.openErr = errors.New("no memory")
	if _, err := a.DetachTab("x", nil, ""); err == nil {
		t.Fatal("expected the error of the window system")
	}
	a.win.mu.Lock()
	n := len(a.win.pending)
	a.win.mu.Unlock()
	if n != 0 {
		t.Fatalf("%d tabs stay pending", n)
	}
}

func TestDetachWithoutWindowSystemFails(t *testing.T) {
	a, _ := testApp(t)
	if _, err := a.DetachTab("x", nil, ""); !errors.Is(err, errNoWindow) {
		t.Fatalf("got %v", err)
	}
}

func TestClosingAnExtraWindowAsksTheFrontendFirst(t *testing.T) {
	a, h, events := windowTestApp(t)
	name, _ := a.DetachTab("x", nil, "")
	a.TakeDetached(name)
	if h.canClose[name]() {
		t.Fatal("the window closed although its connections were never asked about")
	}
	if len(*events) != 1 || (*events)[0] != "window:close-request:"+name {
		t.Fatalf("events %v", *events)
	}
	// The frontend agreed.
	if err := a.CloseWindow(name); err != nil {
		t.Fatal(err)
	}
	if len(h.closed) != 1 || h.closed[0] != name {
		t.Fatalf("closed %v", h.closed)
	}
	// The permission is single use.
	if h.canClose[name]() {
		t.Fatal("a second close must ask again")
	}
}

func TestAWindowClosedBeforeItTookItsTabIsClosedWithoutAsking(t *testing.T) {
	a, h, _ := windowTestApp(t)
	name, _ := a.DetachTab("x", nil, "")
	if !h.canClose[name]() {
		t.Fatal("a window without a tab has nobody to ask")
	}
	if got := a.TakeDetached(name); got != "" {
		t.Fatalf("the tab was still offered: %q", got)
	}
}

func TestQuitClosesEveryWindowWithoutAsking(t *testing.T) {
	a, h, _ := windowTestApp(t)
	name, _ := a.DetachTab("x", nil, "")
	a.TakeDetached(name)
	a.forceQuit.Store(true)
	if !h.canClose[name]() {
		t.Fatal("quitting must not be held up by an extra window")
	}
}

func TestOnlyExtraWindowsCanBeClosedFromTheFrontend(t *testing.T) {
	a, h, _ := windowTestApp(t)
	for _, name := range []string{"main", "", "w-", "w-x", "../w-1", "w-1234567890"} {
		if err := a.CloseWindow(name); err == nil {
			t.Errorf("%q must be refused", name)
		}
	}
	if len(h.closed) != 0 {
		t.Fatalf("closed %v", h.closed)
	}
}

func TestAdoptSendsTheTabToTheMainWindow(t *testing.T) {
	a, h, events := windowTestApp(t)
	if err := a.AdoptTab("{}"); err != nil {
		t.Fatal(err)
	}
	if len(*events) != 1 || (*events)[0] != "tab:adopt" {
		t.Fatalf("events %v", *events)
	}
	if len(h.focused) != 1 || h.focused[0] != mainWindow {
		t.Fatalf("focused %v", h.focused)
	}
}

func TestDroppedFilesSayWhichWindowTheyCameFrom(t *testing.T) {
	a, _, events := windowTestApp(t)
	a.filesDropped("w-2", []string{`C:\a.txt`}, nil)
	a.filesDropped("w-2", nil, nil)
	if len(*events) != 1 || (*events)[0] != "files:dropped:w-2" {
		t.Fatalf("events %v", *events)
	}
}
