package windowapi

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"

	"jumpossh/internal/app/desktop"
)

// noSessions stands in for the session manager: these tests move tabs that have no sessions.
type noSessions struct{}

func (noSessions) Hold(string) error { return nil }
func (noSessions) Release(string)    {}
func (noSessions) Close(string)      {}

// testService is the service without a window system.
func testService() *Service {
	return New(&desktop.Link{}, noSessions{}, new(atomic.Bool), Effects{})
}

// fakeHost records what the application asks of the window system.
type fakeHost struct {
	mu       sync.Mutex
	opened   []desktop.WindowSpec
	closed   []string
	focused  []string
	canClose map[string]func() bool
	openErr  error
	list     []desktop.WindowInfo
}

func newFakeHost() *fakeHost { return &fakeHost{canClose: map[string]func() bool{}} }

func (f *fakeHost) Emit(string, any)      {}
func (f *fakeHost) SetTitle(string)       {}
func (f *fakeHost) SetDark(string, bool)  {}
func (f *fakeHost) Raise()                {}
func (f *fakeHost) Quit()                 {}
func (f *fakeHost) OpenPath(string) error { return nil }
func (f *fakeHost) OpenWindow(s desktop.WindowSpec, can func() bool) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.openErr != nil {
		return f.openErr
	}
	f.opened = append(f.opened, s)
	f.canClose[s.Name] = can
	return nil
}
func (f *fakeHost) CloseWindow(n string) {
	f.mu.Lock()
	f.closed = append(f.closed, n)
	can := f.canClose[n]
	f.mu.Unlock()
	if can != nil {
		can()
	}
}
func (f *fakeHost) Windows() []desktop.WindowInfo { return f.list }
func (f *fakeHost) FocusWindow(n string) {
	f.mu.Lock()
	f.focused = append(f.focused, n)
	f.mu.Unlock()
}
func (f *fakeHost) OpenFile(desktop.DialogOptions) (string, error)    { return "", nil }
func (f *fakeHost) OpenFiles(desktop.DialogOptions) ([]string, error) { return nil, nil }
func (f *fakeHost) OpenDir(desktop.DialogOptions) (string, error)     { return "", nil }
func (f *fakeHost) SaveFile(desktop.DialogOptions) (string, error)    { return "", nil }

func windowTestApp(t *testing.T) (*Service, *fakeHost, *[]string) {
	t.Helper()
	a := testService()
	h := newFakeHost()
	a.ui.Set(h)
	var events []string
	a.ui.EmitHook = func(name string, payload any) {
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
	name, err := a.DetachTab(`{"tab":1}`, nil, "web-01", nil)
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
	n1, _ := a.DetachTab("a", nil, "", nil)
	n2, _ := a.DetachTab("b", nil, "", nil)
	if n1 == n2 {
		t.Fatalf("both windows are called %q", n1)
	}
}

func TestDetachFailureLeavesNothingPending(t *testing.T) {
	a, h, _ := windowTestApp(t)
	h.openErr = errors.New("no memory")
	if _, err := a.DetachTab("x", nil, "", nil); err == nil {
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
	a := testService()
	if _, err := a.DetachTab("x", nil, "", nil); !errors.Is(err, desktop.ErrNoWindow) {
		t.Fatalf("got %v", err)
	}
}

func TestClosingAnExtraWindowAsksTheFrontendFirst(t *testing.T) {
	a, h, events := windowTestApp(t)
	name, _ := a.DetachTab("x", nil, "", nil)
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
	name, _ := a.DetachTab("x", nil, "", nil)
	if !h.canClose[name]() {
		t.Fatal("a window without a tab has nobody to ask")
	}
	if got := a.TakeDetached(name); got != "" {
		t.Fatalf("the tab was still offered: %q", got)
	}
}

func TestQuitClosesEveryWindowWithoutAsking(t *testing.T) {
	a, h, _ := windowTestApp(t)
	name, _ := a.DetachTab("x", nil, "", nil)
	a.TakeDetached(name)
	a.quitting.Store(true)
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

func TestAdoptSendsTheTabToTheNamedWindow(t *testing.T) {
	a, h, events := windowTestApp(t)
	h.list = []desktop.WindowInfo{{Name: "main"}, {Name: "w-1"}}
	if err := a.AdoptTab("w-1", "{}"); err != nil {
		t.Fatal(err)
	}
	if len(*events) != 1 || (*events)[0] != "tab:adopt:w-1" {
		t.Fatalf("events %v", *events)
	}
	if len(h.focused) != 1 || h.focused[0] != "w-1" {
		t.Fatalf("focused %v", h.focused)
	}
	if err := a.AdoptTab("w-9", "{}"); err == nil {
		t.Fatal("a window that is not open cannot take a tab")
	}
}

func TestDetachCanPlaceTheNewWindowAtThePointer(t *testing.T) {
	a, h, _ := windowTestApp(t)
	if _, err := a.DetachTab("x", nil, "", &DropPoint{X: 500, Y: 300}); err != nil {
		t.Fatal(err)
	}
	s := h.opened[0]
	if !s.Placed || s.X != 440 || s.Y != 252 {
		t.Fatalf("spec %+v", s)
	}
	if _, err := a.DetachTab("y", nil, "", &DropPoint{X: 10, Y: 5}); err != nil {
		t.Fatal(err)
	}
	if s := h.opened[1]; s.Y != 0 {
		t.Fatalf("the window must not start above the screen: %+v", s)
	}
	if _, err := a.DetachTab("z", nil, "", nil); err != nil {
		t.Fatal(err)
	}
	if h.opened[2].Placed {
		t.Fatal("without a point the system chooses the place")
	}
}

func TestDropTargetFindsTheWindowUnderThePointer(t *testing.T) {
	a, h, _ := windowTestApp(t)
	h.list = []desktop.WindowInfo{
		{Name: "main", X: 100, Y: 100, Width: 1000, Height: 700, Order: 1},
		{Name: "w-1", X: 1200, Y: 100, Width: 500, Height: 400, Order: 2},
	}
	p, err := a.DropTarget("w-1", -400, 50) // screen (800, 150): over main
	if err != nil || p.Window != "main" || p.X != 800 || p.Y != 150 {
		t.Fatalf("got %+v %v", p, err)
	}
	p, _ = a.DropTarget("main", 1300, 100) // screen (1400, 200): over w-1
	if p.Window != "w-1" {
		t.Fatalf("got %+v", p)
	}
	p, _ = a.DropTarget("main", 1700, 100) // screen (1800, 200): nothing
	if p.Window != "" || p.X != 1800 {
		t.Fatalf("got %+v", p)
	}
	if _, err := a.DropTarget("w-7", 0, 0); err == nil {
		t.Fatal("an unknown source window must be refused")
	}
}

func TestPickWindowSkipsTheSourceMinimisedAndPrefersTheLatestFocus(t *testing.T) {
	list := []desktop.WindowInfo{
		{Name: "a", X: 0, Y: 0, Width: 100, Height: 100, Order: 5},
		{Name: "b", X: 50, Y: 50, Width: 100, Height: 100, Order: 9},
		{Name: "c", X: 50, Y: 50, Width: 100, Height: 100, Order: 20, Minimised: true},
	}
	if got := pickWindow(list, "", 60, 60); got != "b" {
		t.Fatalf("overlap: got %q", got)
	}
	if got := pickWindow(list, "b", 60, 60); got != "a" {
		t.Fatalf("source excluded: got %q", got)
	}
	if got := pickWindow(list, "", 150, 150); got != "" {
		t.Fatalf("the right and bottom edges are outside: got %q", got)
	}
	if got := pickWindow(list, "", 10, 10); got != "a" {
		t.Fatalf("got %q", got)
	}
}
