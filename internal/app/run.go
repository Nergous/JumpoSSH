package app

import (
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"os"
	"path/filepath"
	goruntime "runtime"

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
		// Every exported method of App is callable from the frontend (see frontend/src/shell.ts).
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

	// Only Windows gets the custom title bar: on Linux window managers (Wayland, tiling) a
	// frameless window would lose resizing and native behaviour.
	frameless := goruntime.GOOS == "windows"
	win := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:      "main",
		Title:     "JumpoSSH",
		Width:     1180,
		Height:    740,
		MinWidth:  760,
		MinHeight: 480,
		// On Windows the frontend draws its own title bar (components/TitleBar.vue).
		Frameless: frameless,
		// Shown once the page is up and has painted its colour theme (no flash).
		Hidden:           true,
		BackgroundColour: application.NewRGBA(241, 243, 247, 255),
		URL:              "/",
		// Files dropped on an element with data-file-drop-target arrive as the "files:dropped" event.
		EnableFileDrop: true,
		Linux:          application.LinuxWindow{Icon: icon},
	})

	h := &wailsHost{app: app, win: win}
	a.setHost(h)

	win.OnWindowEvent(events.Common.WindowRuntimeReady, func(*application.WindowEvent) { win.Show() })
	// With open sessions the window is not closed here: the frontend shows its own dialog and
	// answers with ConfirmQuit.
	win.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		if a.beforeClose() {
			e.Cancel()
		}
	})
	win.OnWindowEvent(events.Common.WindowFilesDropped, func(e *application.WindowEvent) {
		a.filesDropped(e.Context().DroppedFiles(), e.Context().DropTargetDetails())
	})

	a.startup()
	return app.Run()
}

// wailsHost is the real window system: the Wails application and its main window.
type wailsHost struct {
	app *application.App
	win *application.WebviewWindow
}

func (h *wailsHost) emit(name string, payload any) { h.app.Event.Emit(name, payload) }

func (h *wailsHost) setTitle(title string) { h.win.SetTitle(title) }

func (h *wailsHost) raise() {
	h.win.UnMinimise()
	h.win.Show()
	h.win.Focus()
}

func (h *wailsHost) quit() { h.app.Quit() }

func (h *wailsHost) openPath(path string) error { return h.app.Browser.OpenFile(path) }

func (h *wailsHost) openFile(o dialogOptions) (string, error) {
	d := h.app.Dialog.OpenFile().SetTitle(o.Title).CanChooseFiles(true).CanChooseDirectories(false)
	if o.Directory != "" {
		d.SetDirectory(o.Directory)
	}
	for _, f := range o.Filters {
		d.AddFilter(f.Name, f.Pattern)
	}
	return d.AttachToWindow(h.win).PromptForSingleSelection()
}

func (h *wailsHost) openFiles(o dialogOptions) ([]string, error) {
	d := h.app.Dialog.OpenFile().SetTitle(o.Title).CanChooseFiles(true).CanChooseDirectories(false)
	if o.Directory != "" {
		d.SetDirectory(o.Directory)
	}
	for _, f := range o.Filters {
		d.AddFilter(f.Name, f.Pattern)
	}
	return d.AttachToWindow(h.win).PromptForMultipleSelection()
}

func (h *wailsHost) openDir(o dialogOptions) (string, error) {
	d := h.app.Dialog.OpenFile().SetTitle(o.Title).CanChooseFiles(false).CanChooseDirectories(true).CanCreateDirectories(true)
	if o.Directory != "" {
		d.SetDirectory(o.Directory)
	}
	return d.AttachToWindow(h.win).PromptForSingleSelection()
}

func (h *wailsHost) saveFile(o dialogOptions) (string, error) {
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
	return d.AttachToWindow(h.win).PromptForSingleSelection()
}
