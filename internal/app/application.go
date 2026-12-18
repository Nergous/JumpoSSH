package app

import (
	"errors"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"

	"github.com/wailsapp/wails/v3/pkg/application"

	"jumpossh/internal/catalog"
	"jumpossh/internal/i18n"
	"jumpossh/internal/secrets"
	"jumpossh/internal/session"
	"jumpossh/internal/sftpx"
	"jumpossh/internal/sshchain"
)

// version is set at build time: -ldflags "-X jumpossh/internal/app.version=1.2.0".
var version = "dev"

// defaultUpdateURL is the official update manifest, used while the user has not entered an address of their own
// (Settings -> General). GitHub redirects "latest" to the newest published release, which carries latest.json and
// latest.json.sig (installer/publish-update.ps1). A fork can replace it at build time:
// -ldflags "-X jumpossh/internal/app.defaultUpdateURL=https://...".
var defaultUpdateURL = "https://github.com/Nergous/JumpoSSH/releases/latest/download/latest.json"

// App is bound to the frontend. It is a thin layer: the work is done by catalog (settings),
// session (SSH sessions), sftpx (file transfers) and updater.
type App struct {
	// host is the window system (nil in tests and before Run); read from many goroutines (use ui()).
	hostMu sync.RWMutex
	host   host

	dir string
	cat *catalog.Catalog
	mgr *session.Manager
	sf  sftpx.Hub
	upd updateState

	// storageErr is why the system credential store could not be opened ("" when it was, or
	// was not tried because of JUMPOSSH_NO_KEYRING).
	storageErr string

	// emitHook, when set, receives the events instead of the window (tests).
	emitHook func(name string, payload any)

	mu         sync.Mutex
	importData []byte                    // file chosen by ImportPick
	quick      map[string]catalog.Server // quick-connect servers of this run (not saved)
	uiReady    bool                      // the frontend listens to events (set by SetLanguage)
	openQueue  []string                  // servers to open once it does

	forceQuit atomic.Bool

	win windowState
}

// NewApp builds the application with the real settings folder and credential store.
func NewApp() *App {
	store, err := openSecrets()
	a := newApp(resolveConfigDir(), store)
	if err != nil {
		a.storageErr = err.Error()
	}
	return a
}

func newApp(dir string, store secrets.Store) *App {
	a := &App{dir: dir, cat: &catalog.Catalog{Dir: dir, Secrets: store}}
	a.mgr = session.New(wailsEmitter{a}, nil)
	a.mgr.OnEnd = a.sf.Drop
	a.sf.SSH = a.mgr.Client
	a.sf.Emit = a.emit
	a.sf.Editor = func() string {
		if cfg, err := a.cat.Load(); err == nil {
			return cfg.Settings.Editor
		}
		return ""
	}
	return a
}

// wailsEmitter sends session events to the window.
type wailsEmitter struct{ a *App }

func (e wailsEmitter) Emit(name string, payload any) { e.a.emit(name, payload) }

func (a *App) emit(name string, payload any) {
	if a.emitHook != nil { // tests
		a.emitHook(name, payload)
		return
	}
	if h := a.ui(); h != nil {
		h.emit(name, payload)
	}
}

// openSecrets returns the system credential store, or nil when there is none (a Linux
// session without a Secret Service, or JUMPOSSH_NO_KEYRING=1): passwords then stay in the file.
// The error says why a store that was tried could not be used.
func openSecrets() (secrets.Store, error) {
	if os.Getenv("JUMPOSSH_NO_KEYRING") != "" {
		return nil, nil
	}
	store, err := secrets.Open()
	if err != nil {
		return nil, err
	}
	return store, nil
}

// resolveConfigDir picks the settings folder: JUMPOSSH_DIR; the program folder
// when servers.json (or the servers.txt of version 1.x) lies next to the exe (portable mode);
// otherwise %APPDATA%\jumpossh, which stays writable after an installation to Program Files.
func resolveConfigDir() string {
	if d := os.Getenv("JUMPOSSH_DIR"); d != "" {
		return d
	}
	return pickConfigDir(os.Executable, os.UserConfigDir)
}

// pickConfigDir is resolveConfigDir without the environment. A servers.json next to the program
// always makes it portable. A servers.txt of version 1.x only does when the user has no
// servers.json of their own yet: a forgotten old file must not silently switch the settings folder.
func pickConfigDir(executable func() (string, error), userConfigDir func() (string, error)) string {
	user := ""
	if base, err := userConfigDir(); err == nil {
		user = filepath.Join(base, "jumpossh")
	}
	if exe, err := executable(); err == nil {
		dir := filepath.Dir(exe)
		if fileExists(filepath.Join(dir, catalog.ConfigFile)) {
			return dir
		}
		if fileExists(filepath.Join(dir, catalog.ServersFile)) && (user == "" || !fileExists(filepath.Join(user, catalog.ConfigFile))) {
			return dir
		}
	}
	if user != "" {
		return user
	}
	return "."
}

func fileExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}

func (a *App) startup() {
	a.mgr.KnownHosts = os.Getenv("JUMPOSSH_KNOWN_HOSTS")
	if a.mgr.KnownHosts == "" && sandboxDir() != "" {
		a.mgr.KnownHosts = filepath.Join(sandboxDir(), "known_hosts") // a sandboxed run never touches ~/.ssh
	}
	a.startUpdateCheck()
	if len(os.Args) > 1 {
		a.queueOpen(a.openRequests(os.Args[1:]))
	}
}

// SetLanguage tells Go which language to use for the texts it produces (errors, prompts).
// The frontend calls it at startup and whenever the user changes the language.
func (a *App) SetLanguage(lang string) {
	i18n.Set(lang)
	if h := a.ui(); h != nil {
		h.setTitle(i18n.T("app.title"))
	}
	// The frontend calls this once its event listeners are in place: links given at the start
	// can be delivered now.
	a.flushOpen()
}

// filesDropped passes files dropped on an element with data-file-drop-target to the frontend (event "files:dropped").
// Every window receives it, so it says which window the drop happened in.
func (a *App) filesDropped(window string, paths []string, target *application.DropTargetDetails) {
	if len(paths) == 0 {
		return
	}
	id := ""
	if target != nil {
		id = target.ElementID
	}
	a.emit("files:dropped", map[string]any{"paths": paths, "target": id, "window": window})
}
func (a *App) shutdown() {
	a.mgr.CloseAll()
	a.sf.CloseAll()
}

// beforeClose asks the user first when sessions are open. The window is not closed here: the
// frontend shows its own dialog and answers with ConfirmQuit.
func (a *App) beforeClose() (prevent bool) {
	if a.forceQuit.Load() {
		return false
	}
	if n := a.mgr.Active(); n > 0 {
		a.emit("app:close-request", n)
		return true
	}
	return false
}

// RequestQuit is the close button of the custom title bar.
func (a *App) RequestQuit() {
	if n := a.mgr.Active(); n > 0 && !a.forceQuit.Load() {
		a.emit("app:close-request", n)
		return
	}
	a.ConfirmQuit()
}

// ConfirmQuit closes the application without asking again.
func (a *App) ConfirmQuit() {
	a.forceQuit.Store(true)
	if h := a.ui(); h != nil {
		h.quit()
	}
}

// OpenConfigDir shows the settings folder in the system file manager.
func (a *App) OpenConfigDir() error {
	_ = os.MkdirAll(a.dir, 0o700)
	h := a.ui()
	if h == nil {
		return errNoWindow
	}
	return h.openPath(a.dir)
}

// PurgeSecrets removes the saved passwords from the credential store (used by the uninstaller).
func PurgeSecrets() error {
	return NewApp().cat.Purge()
}

// --- sessions ------------------------------------------------------------------

// Connect starts a connection to the server with the given ID. The caller chooses the session
// ID so it can listen for events before the call returns.
func (a *App) Connect(sid, serverID string, rows, cols int, auto bool) error {
	cfg, err := a.cat.Load()
	if err != nil {
		return err
	}
	srv, ok := a.serverByID(cfg, serverID)
	if !ok {
		return errors.New(i18n.T("app.server_not_found"))
	}
	hops, _ := cfg.RouteOf(srv)
	jumps := make([]sshchain.Hop, 0, len(hops))
	for _, h := range hops {
		jumps = append(jumps, hopOf(h))
	}
	return a.mgr.Connect(session.ConnectRequest{ID: sid, Jumps: jumps, Target: hopOf(srv.Endpoint), Rows: rows, Cols: cols, Auto: auto})
}

func hopOf(e catalog.Endpoint) sshchain.Hop {
	return sshchain.Hop{Host: e.Host, User: e.User, Port: e.Port, Password: e.Password, Auth: e.Auth, KeyPath: e.KeyPath}
}

// Write sends keyboard input of a pane to its remote shell.
func (a *App) Write(sid, data string) { a.mgr.Write(sid, data) }

// Resize changes the remote PTY size.
func (a *App) Resize(sid string, rows, cols int) { a.mgr.Resize(sid, rows, cols) }

// Ack tells that the frontend has drawn n bytes of terminal output.
func (a *App) Ack(sid string, n int) { a.mgr.Ack(sid, n) }

// Close ends a session (also while it is still connecting).
func (a *App) Close(sid string) { a.mgr.Close(sid) }

// AnswerPrompt delivers the user's answer to a pending prompt.
func (a *App) AnswerPrompt(id string, answers []string, ok bool) { a.mgr.AnswerPrompt(id, answers, ok) }
