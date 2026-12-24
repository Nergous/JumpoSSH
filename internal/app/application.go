package app

import (
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"

	"github.com/wailsapp/wails/v3/pkg/application"

	"jumpossh/internal/app/desktop"
	"jumpossh/internal/app/monitorapi"
	"jumpossh/internal/app/sftpapi"
	"jumpossh/internal/app/snippetapi"
	"jumpossh/internal/app/tunnelapi"
	"jumpossh/internal/app/updateapi"
	"jumpossh/internal/app/windowapi"
	"jumpossh/internal/catalog"
	"jumpossh/internal/i18n"
	"jumpossh/internal/monitor"
	"jumpossh/internal/secrets"
	"jumpossh/internal/session"
	"jumpossh/internal/sftpx"
	"jumpossh/internal/tunnel"
)

// version is set at build time: -ldflags "-X jumpossh/internal/app.version=1.2.0".
var version = "dev"

// defaultUpdateURL is the official update manifest, used while the user has not entered an address of their own
// (Settings -> General). GitHub redirects "latest" to the newest published release, which carries latest.json and
// latest.json.sig (installer/publish-update.ps1). A fork can replace it at build time:
// -ldflags "-X jumpossh/internal/app.defaultUpdateURL=https://...".
var defaultUpdateURL = "https://github.com/Nergous/JumpoSSH/releases/latest/download/latest.json"

// updatePublicKey is the base64 ed25519 public key that update manifests must be signed with
// (build time: -ldflags "-X jumpossh/internal/app.updatePublicKey=..."). Empty: unsigned manifests are accepted.
var updatePublicKey = ""

// The API services whose exported methods App gets by embedding. The aliases give the embedded fields
// distinct (and unexported) names.
type (
	monitorAPI = monitorapi.Service
	sftpAPI    = sftpapi.Service
	snippetAPI = snippetapi.Service
	tunnelAPI  = tunnelapi.Service
	updateAPI  = updateapi.Service
	windowAPI  = windowapi.Service
)

// App is bound to the frontend: every exported method, its own and those of the embedded API services,
// is callable from there under the name of App (frontend/src/api.ts lists them all, contract_test.go
// compares). It is a thin layer: the work is done by catalog (settings), session (SSH sessions), sftpx
// (file transfers) and updater.
//
// The saved list, the sessions and the program's life cycle are served by this package. An area with few
// ties to them is a package of its own under internal/app (monitorapi, sftpapi, snippetapi, tunnelapi,
// updateapi, windowapi): a Service whose exported methods are exactly its part of the API, built in newApp and embedded here. New areas are
// added the same way instead of growing this package.
type App struct {
	*monitorAPI
	*sftpAPI
	*snippetAPI
	*tunnelAPI
	*updateAPI
	*windowAPI

	// ui is the window system (no window in tests and before Run).
	ui *desktop.Link

	dir string
	cat *catalog.Catalog
	mgr *session.Manager
	sf  sftpx.Hub
	tn  tunnel.Hub
	mon monitor.Hub
	// effects is how the windows are created: read once, all windows of a run are alike.
	effects windowapi.Effects

	// storageErr is why the system credential store could not be opened ("" when it was, or
	// was not tried because of JUMPOSSH_NO_KEYRING).
	storageErr string

	mu         sync.Mutex
	importData []byte                    // file chosen by ImportPick
	quick      map[string]catalog.Server // quick-connect servers of this run (not saved)
	uiReady    bool                      // the frontend listens to events (set by SetLanguage)
	openQueue  []string                  // servers to open once it does

	forceQuit atomic.Bool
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
	a := &App{ui: &desktop.Link{}, dir: dir, cat: &catalog.Catalog{Dir: dir, Secrets: store}}
	a.mgr = session.New(a.ui, nil)
	a.tn.SSH = a.mgr.Client
	a.tn.Rules = tunnelapi.Rules(a.cat)
	a.tn.Emit = a.ui.Emit
	a.mgr.OnConnected = a.tn.Connected
	a.mgr.OnEnd = func(sid string, lost bool) {
		a.sf.Drop(sid)
		a.tn.Drop(sid, lost)
	}
	a.sf.SSH = a.mgr.Client
	a.sf.Emit = a.ui.Emit
	a.sf.Editor = func() string {
		if cfg, err := a.cat.Load(); err == nil {
			return cfg.Settings.Editor
		}
		return ""
	}
	a.mon.Sessions = a.mgr.Connected
	a.mon.SSH = a.mgr.Client
	a.mon.Emit = a.ui.Emit
	a.monitorAPI = monitorapi.New(&a.mon)
	a.sftpAPI = sftpapi.New(a.ui, &a.sf)
	a.snippetAPI = snippetapi.New(a.cat)
	a.tunnelAPI = tunnelapi.New(&a.tn)
	a.effects = windowapi.Effects{Dir: dir, Supported: effectsSupported()}
	if a.effects.Supported {
		a.effects.Active = windowapi.LoadEffect(dir)
	}
	a.windowAPI = windowapi.New(a.ui, a.mgr, &a.forceQuit, a.effects)
	a.updateAPI = updateapi.New(a.ui, updateapi.Options{
		Version:   version,
		PublicKey: updatePublicKey,
		URL:       a.updateURL,
		AutoCheck: func() bool {
			cfg, err := a.cat.Load()
			return err == nil && cfg.Settings.CheckUpdates
		},
		Sessions: a.mgr.Active,
		Quit:     a.ConfirmQuit,
	})
	return a
}

// updateURL is where updates are looked for: the user's address, the built-in one without it.
func (a *App) updateURL() string {
	cfg, err := a.cat.Load()
	if err == nil && cfg.Settings.UpdateURL != "" {
		return cfg.Settings.UpdateURL
	}
	return defaultUpdateURL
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
	updateapi.StartBackgroundCheck(a.updateAPI)
	if len(os.Args) > 1 {
		a.queueOpen(a.openRequests(os.Args[1:]))
	}
}

// SetLanguage tells Go which language to use for the texts it produces (errors, prompts).
// The frontend calls it at startup and whenever the user changes the language.
func (a *App) SetLanguage(lang string) {
	i18n.Set(lang)
	if h := a.ui.Host(); h != nil {
		h.SetTitle(i18n.T("app.title"))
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
	a.ui.Emit("files:dropped", map[string]any{"paths": paths, "target": id, "window": window})
}
func (a *App) shutdown() {
	a.tn.CloseAll()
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
		a.ui.Emit("app:close-request", n)
		return true
	}
	return false
}

// RequestQuit is the close button of the custom title bar.
func (a *App) RequestQuit() {
	if n := a.mgr.Active(); n > 0 && !a.forceQuit.Load() {
		a.ui.Emit("app:close-request", n)
		return
	}
	a.ConfirmQuit()
}

// ConfirmQuit closes the application without asking again.
func (a *App) ConfirmQuit() {
	a.forceQuit.Store(true)
	if h := a.ui.Host(); h != nil {
		h.Quit()
	}
}

// OpenConfigDir shows the settings folder in the system file manager.
func (a *App) OpenConfigDir() error {
	_ = os.MkdirAll(a.dir, 0o700)
	h := a.ui.Host()
	if h == nil {
		return desktop.ErrNoWindow
	}
	return h.OpenPath(a.dir)
}

// PurgeSecrets removes the saved passwords from the credential store (used by the uninstaller).
func PurgeSecrets() error {
	return NewApp().cat.Purge()
}
