package app

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io/fs"
	"jumpossh/internal/app/desktop"
	"jumpossh/internal/app/windowapi"
	"os"
	"path/filepath"
	goruntime "runtime"
	"sync"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

// sandboxDir is JUMPOSSH_SANDBOX: a folder that isolates a run from the real installation, for tests and
// development. Settings, the WebView profile and the single-instance lock all live under/with it, so a
// second copy started that way never talks to (or damages) the program the user is working in.
func sandboxDir() string { return os.Getenv("JUMPOSSH_SANDBOX") }

// webviewDataDir keeps WebView2 profile data out of the program folder.
func webviewDataDir() string {
	if d := sandboxDir(); d != "" {
		return filepath.Join(d, "webview")
	}
	base, err := os.UserCacheDir()
	if err != nil {
		return ""
	}
	return filepath.Join(base, "jumpossh", "webview")
}

// debugBrowserArgs lets a sandboxed run (JUMPOSSH_SANDBOX) open the WebView2 debugging port named by
// JUMPOSSH_DEBUG_PORT, so that automated checks can drive the real window. A normal run never opens it.
func debugBrowserArgs() []string {
	port := os.Getenv("JUMPOSSH_DEBUG_PORT")
	if sandboxDir() == "" || port == "" {
		return nil
	}
	return []string{"--remote-debugging-port=" + port}
}

// instanceID is the name of the single-instance lock. On Linux it becomes a D-Bus name, so it must be
// dot-separated elements that do not start with a digit.
func instanceID() string {
	if d := sandboxDir(); d != "" {
		sum := sha256.Sum256([]byte(d))
		return singleInstanceID + ".sandbox.s" + hex.EncodeToString(sum[:6])
	}
	return singleInstanceID
}

// Run opens the application window and blocks until it is closed. assets is the built
// frontend (it must contain index.html) and icon the window icon used on Linux.
func Run(assets fs.FS, icon []byte) error {
	a := NewApp()

	app := application.New(application.Options{
		Name:        "JumpoSSH",
		Description: "SSH client with jump-host routes",
		Icon:        icon,
		// Every exported method of App is callable from the frontend (see frontend/src/lib/shell.ts).
		Services: []application.Service{application.NewService(a)},
		Assets:   application.AssetOptions{Handler: application.AssetFileServerFS(assets)},
		// One program per user: a second start (or a jumpossh:// link) goes to the running one,
		// so two windows never write the same settings file.
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID: instanceID(),
			OnSecondInstanceLaunch: func(d application.SecondInstanceData) {
				args := d.Args
				if len(args) > 0 {
					args = args[1:] // the first element is the program itself
				}
				a.onSecondLaunch(args)
			},
		},
		Windows:    application.WindowsOptions{WebviewUserDataPath: webviewDataDir(), AdditionalBrowserArgs: debugBrowserArgs()},
		Linux:      application.LinuxOptions{ProgramName: "jumpossh"},
		OnShutdown: a.shutdown,
	})

	h := &wailsHost{app: app, icon: icon, effect: a.effects.Active, onDrop: a.filesDropped, wins: map[string]*application.WebviewWindow{}, focus: map[string]int64{}}
	a.ui.Set(h)
	main := h.newWindow(desktop.WindowSpec{Name: desktop.MainWindow, Title: "JumpoSSH", Width: 1180, Height: 740})
	// With open sessions the window is not closed here: the frontend shows its own dialog and
	// answers with ConfirmQuit.
	main.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		if a.beforeClose() {
			e.Cancel()
			return
		}
		a.forceQuit.Store(true) // the other windows must not hold the program up
		go app.Quit()           // closing the main window ends the program, also while other windows are open
	})

	a.startup()
	return app.Run()
}

// wailsHost is the real window system: the Wails application and its windows.
type wailsHost struct {
	app    *application.App
	icon   []byte
	effect string // behind the windows: windowapi.EffectMica, EffectAcrylic or ""
	onDrop func(window string, paths []string, target *application.DropTargetDetails)

	mu    sync.Mutex
	wins  map[string]*application.WebviewWindow
	focus map[string]int64 // window -> when it last got the focus
	seq   int64
}

// newWindow creates a window and makes it show up once its page is running.
func (h *wailsHost) newWindow(spec desktop.WindowSpec) *application.WebviewWindow {
	// Only Windows gets the custom title bar: on Linux window managers (Wayland, tiling) a
	// frameless window would lose resizing and native behaviour.
	frameless := goruntime.GOOS == "windows"
	url := "/"
	if spec.Name != desktop.MainWindow {
		url = "/?w=" + spec.Name
	}
	opt := application.WebviewWindowOptions{
		Name:      spec.Name,
		Title:     spec.Title,
		Width:     spec.Width,
		Height:    spec.Height,
		MinWidth:  min(760, spec.Width),
		MinHeight: min(480, spec.Height),
		// On Windows the frontend draws its own title bar (components/window/TitleBar.vue).
		Frameless: frameless,
		// Shown once the page is up and has painted its colour theme (no flash).
		Hidden:           true,
		BackgroundColour: application.NewRGBA(241, 243, 247, 255),
		URL:              url,
		// Files dropped on an element with data-file-drop-target arrive as the "files:dropped" event.
		EnableFileDrop: true,
		Linux:          application.LinuxWindow{Icon: h.icon},
	}
	if backdrop, ok := map[string]application.BackdropType{windowapi.EffectMica: application.Mica, windowapi.EffectAcrylic: application.Acrylic}[h.effect]; ok {
		opt.BackgroundType = application.BackgroundTypeTranslucent
		opt.Windows.BackdropType = backdrop
		opt.Windows.Theme = application.Light // not that of the system: the page chooses with SetDark
	}
	win := h.app.Window.NewWithOptions(opt)
	if spec.Placed {
		win.SetPosition(spec.X, spec.Y)
	}
	h.mu.Lock()
	h.wins[spec.Name] = win
	h.mu.Unlock()
	win.OnWindowEvent(events.Common.WindowFocus, func(*application.WindowEvent) {
		h.mu.Lock()
		h.seq++
		h.focus[spec.Name] = h.seq
		h.mu.Unlock()
	})
	win.OnWindowEvent(events.Common.WindowRuntimeReady, func(*application.WindowEvent) { win.Show() })
	win.OnWindowEvent(events.Common.WindowFilesDropped, func(e *application.WindowEvent) {
		h.onDrop(spec.Name, e.Context().DroppedFiles(), e.Context().DropTargetDetails())
	})
	return win
}

func (h *wailsHost) window(name string) *application.WebviewWindow {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.wins[name]
}

// current is the window the user is working in (the main one when that is not known).
func (h *wailsHost) current() application.Window {
	if w := h.app.Window.Current(); w != nil {
		return w
	}
	return h.window(desktop.MainWindow)
}

func (h *wailsHost) OpenWindow(spec desktop.WindowSpec, canClose func() bool) error {
	if h.window(spec.Name) != nil {
		return errors.New("window exists: " + spec.Name)
	}
	win := h.newWindow(spec)
	win.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		if !canClose() {
			e.Cancel()
		}
	})
	win.OnWindowEvent(events.Common.WindowClosing, func(*application.WindowEvent) {
		h.mu.Lock()
		delete(h.wins, spec.Name)
		h.mu.Unlock()
	})
	return nil
}

func (h *wailsHost) Windows() []desktop.WindowInfo {
	h.mu.Lock()
	wins := make(map[string]*application.WebviewWindow, len(h.wins))
	order := make(map[string]int64, len(h.wins))
	for name, w := range h.wins {
		wins[name] = w
		order[name] = h.focus[name]
	}
	h.mu.Unlock()
	list := make([]desktop.WindowInfo, 0, len(wins))
	for name, w := range wins {
		b := w.Bounds()
		list = append(list, desktop.WindowInfo{Name: name, X: b.X, Y: b.Y, Width: b.Width, Height: b.Height, Minimised: w.IsMinimised(), Order: order[name]})
	}
	return list
}

func (h *wailsHost) CloseWindow(name string) {
	if w := h.window(name); w != nil {
		w.Close()
	}
}

func (h *wailsHost) FocusWindow(name string) {
	if w := h.window(name); w != nil {
		w.UnMinimise()
		w.Show()
		w.Focus()
	}
}

// SetDark matters only where there is an effect: everything else in the window is drawn by the page.
func (h *wailsHost) SetDark(name string, dark bool) {
	if w := h.window(name); w != nil && h.effect != "" {
		application.InvokeAsync(func() { setDark(w, dark) })
	}
}

func (h *wailsHost) Emit(name string, payload any) { h.app.Event.Emit(name, payload) }

func (h *wailsHost) SetTitle(title string) {
	if w := h.window(desktop.MainWindow); w != nil {
		w.SetTitle(title)
	}
}

func (h *wailsHost) Raise() { h.FocusWindow(desktop.MainWindow) }

func (h *wailsHost) Quit() { h.app.Quit() }

func (h *wailsHost) OpenPath(path string) error { return h.app.Browser.OpenFile(path) }

func (h *wailsHost) OpenFile(o desktop.DialogOptions) (string, error) {
	d := h.app.Dialog.OpenFile().SetTitle(o.Title).CanChooseFiles(true).CanChooseDirectories(false)
	if o.Directory != "" {
		d.SetDirectory(o.Directory)
	}
	for _, f := range o.Filters {
		d.AddFilter(f.Name, f.Pattern)
	}
	return d.AttachToWindow(h.current()).PromptForSingleSelection()
}

func (h *wailsHost) OpenFiles(o desktop.DialogOptions) ([]string, error) {
	d := h.app.Dialog.OpenFile().SetTitle(o.Title).CanChooseFiles(true).CanChooseDirectories(false)
	if o.Directory != "" {
		d.SetDirectory(o.Directory)
	}
	for _, f := range o.Filters {
		d.AddFilter(f.Name, f.Pattern)
	}
	return d.AttachToWindow(h.current()).PromptForMultipleSelection()
}

func (h *wailsHost) OpenDir(o desktop.DialogOptions) (string, error) {
	d := h.app.Dialog.OpenFile().SetTitle(o.Title).CanChooseFiles(false).CanChooseDirectories(true).CanCreateDirectories(true)
	if o.Directory != "" {
		d.SetDirectory(o.Directory)
	}
	return d.AttachToWindow(h.current()).PromptForSingleSelection()
}

func (h *wailsHost) SaveFile(o desktop.DialogOptions) (string, error) {
	d := h.app.Dialog.SaveFile().CanCreateDirectories(true)
	if o.Title != "" {
		d.SetMessage(o.Title)
	}
	if o.Directory != "" {
		d.SetDirectory(o.Directory)
	}
	if o.Filename != "" {
		d.SetFilename(o.Filename)
	}
	for _, f := range o.Filters {
		d.AddFilter(f.Name, f.Pattern)
	}
	return d.AttachToWindow(h.current()).PromptForSingleSelection()
}
