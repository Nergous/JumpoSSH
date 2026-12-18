package app

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"

	"jumpossh/internal/catalog"
	"jumpossh/internal/i18n"
	"jumpossh/internal/sshconfig"
	"jumpossh/internal/transfer"
)

// --- what the sidebar sees (no passwords) -------------------------------------------

// ServerView is a server as the sidebar shows it. Passwords never leave Go here.
type ServerView struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Host        string   `json:"host"`
	User        string   `json:"user"`
	Port        int      `json:"port"`
	HasPassword bool     `json:"hasPassword"`
	Group       string   `json:"group"`
	Tags        []string `json:"tags"`
	Favorite    bool     `json:"favorite"`
	// RouteName is the name of the route that will be used ("" for a direct connection).
	RouteName string `json:"routeName"`
}

// GroupView is a sidebar group.
type GroupView struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Route string `json:"route"`
}

// HopView is one jump host of a route.
type HopView struct {
	Host string `json:"host"`
	User string `json:"user"`
	Port int    `json:"port"`
}

// RouteView is a named chain of jump hosts.
type RouteView struct {
	ID   string    `json:"id"`
	Name string    `json:"name"`
	Hops []HopView `json:"hops"`
}

// SettingsView are the preferences kept next to the server list.
type SettingsView struct {
	DefaultRoute  string `json:"defaultRoute"`
	AutoReconnect bool   `json:"autoReconnect"`
	UpdateURL     string `json:"updateUrl"`
	CheckUpdates  bool   `json:"checkUpdates"`
	// Editor is the program that edits remote files ("" = the system's choice for the file type).
	Editor string `json:"editor"`
	// DefaultUpdateURL is the built-in address used while UpdateURL is empty (read-only).
	DefaultUpdateURL string `json:"defaultUpdateUrl"`
}

// Overview is the result of Servers().
type Overview struct {
	Dir     string `json:"dir"`
	Error   string `json:"error"`
	Version string `json:"version"`
	// Storage is where passwords live: "system" (credential store) or "file" (no store available).
	Storage string `json:"storage"`
	// StorageReason is "" for the system store; otherwise "env" (JUMPOSSH_NO_KEYRING is set) or
	// "unavailable" (the credential store could not be opened; StorageError has its message).
	StorageReason string       `json:"storageReason"`
	StorageError  string       `json:"storageError"`
	Servers       []ServerView `json:"servers"`
	Groups        []GroupView  `json:"groups"`
	Routes        []RouteView  `json:"routes"`
	Settings      SettingsView `json:"settings"`
}

func settingsView(s catalog.Settings) SettingsView {
	return SettingsView{DefaultRoute: s.DefaultRoute, AutoReconnect: s.AutoReconnect, UpdateURL: s.UpdateURL, CheckUpdates: s.CheckUpdates, Editor: s.Editor, DefaultUpdateURL: defaultUpdateURL}
}

// Servers (re)reads the configuration.
func (a *App) Servers() Overview {
	ov := Overview{
		Dir: a.dir, Version: version, Storage: a.storage(),
		Servers: []ServerView{}, Groups: []GroupView{}, Routes: []RouteView{},
	}
	ov.StorageReason, ov.StorageError = a.storageReason()
	cfg, err := a.cat.Load()
	if err != nil {
		ov.Error = err.Error()
		return ov
	}
	ov.Settings = settingsView(cfg.Settings)
	for _, r := range cfg.Routes {
		rv := RouteView{ID: r.ID, Name: r.Name, Hops: []HopView{}}
		for _, h := range r.Hops {
			rv.Hops = append(rv.Hops, HopView{Host: h.Host, User: h.User, Port: h.Port})
		}
		ov.Routes = append(ov.Routes, rv)
	}
	for _, g := range cfg.Groups {
		ov.Groups = append(ov.Groups, GroupView{ID: g.ID, Name: g.Name, Route: g.Route})
	}
	for _, s := range cfg.Servers {
		_, route := cfg.RouteOf(s)
		tags := s.Tags
		if tags == nil {
			tags = []string{}
		}
		ov.Servers = append(ov.Servers, ServerView{
			ID: s.ID, Name: s.Name, Host: s.Host, User: s.User, Port: s.Port, HasPassword: s.Password != "",
			Group: s.Group, Tags: tags, Favorite: s.Favorite, RouteName: route.Name,
		})
	}
	return ov
}

func (a *App) storage() string {
	if a.cat.InSecureStore() {
		return "system"
	}
	return "file"
}

// storageReason explains why passwords are not in the system store ("" when they are).
func (a *App) storageReason() (reason, detail string) {
	if a.cat.InSecureStore() {
		return "", ""
	}
	if os.Getenv("JUMPOSSH_NO_KEYRING") != "" {
		return "env", ""
	}
	return "unavailable", a.storageErr
}

// SetFavorite stars or unstars a server.
func (a *App) SetFavorite(id string, favorite bool) error {
	return a.cat.Update(func(cfg *catalog.Config) error {
		for i := range cfg.Servers {
			if cfg.Servers[i].ID == id {
				cfg.Servers[i].Favorite = favorite
				return nil
			}
		}
		return errors.New(i18n.T("app.server_not_found"))
	})
}

// updateServer changes one server under the catalog lock (so concurrent edits cannot overwrite each other).
func (a *App) updateServer(id string, change func(*catalog.Server)) error {
	return a.cat.Update(func(cfg *catalog.Config) error {
		for i := range cfg.Servers {
			if cfg.Servers[i].ID == id {
				change(&cfg.Servers[i])
				return nil
			}
		}
		return errors.New(i18n.T("app.server_not_found"))
	})
}

// SetServerGroup moves a server into a group ("" takes it out of any group). An unknown group is refused.
func (a *App) SetServerGroup(id, group string) error {
	return a.updateServer(id, func(s *catalog.Server) { s.Group = group })
}

// SetServerTags replaces the tags of a server (blank and duplicate tags are dropped).
func (a *App) SetServerTags(id string, tags []string) error {
	return a.updateServer(id, func(s *catalog.Server) { s.Tags = tags })
}

// DeleteServer removes a server together with its saved password. Open sessions are not affected.
func (a *App) DeleteServer(id string) error {
	return a.cat.Update(func(cfg *catalog.Config) error {
		for i := range cfg.Servers {
			if cfg.Servers[i].ID == id {
				cfg.Servers = append(cfg.Servers[:i:i], cfg.Servers[i+1:]...)
				return nil
			}
		}
		return errors.New(i18n.T("app.server_not_found"))
	})
}

// SaveSettings stores the preferences (the default route is edited together with the routes).
func (a *App) SaveSettings(s SettingsView) error {
	return a.cat.Update(func(cfg *catalog.Config) error {
		cfg.Settings.AutoReconnect = s.AutoReconnect
		cfg.Settings.UpdateURL = s.UpdateURL
		cfg.Settings.CheckUpdates = s.CheckUpdates
		cfg.Settings.Editor = s.Editor
		return nil
	})
}

// PickEditor lets the user choose the program that edits remote files ("" when cancelled).
func (a *App) PickEditor() (string, error) {
	opts := dialogOptions{Title: i18n.T("app.editor_title")}
	if runtime.GOOS == "windows" {
		opts.Filters = []fileFilter{{Name: i18n.T("app.filter_programs"), Pattern: "*.exe;*.cmd;*.bat"}}
	}
	return pick(a, func(h host) (string, error) { return h.openFile(opts) })
}

// --- the editor ----------------------------------------------------------------------

// Password actions of an editor row.
const (
	pwKeep  = "keep"  // leave the saved password as it is
	pwSet   = "set"   // use Password
	pwClear = "clear" // remove the saved password
)

// EndpointDTO is a login of the editor. The saved password is not sent: HasPassword tells that
// there is one, RevealPassword fetches it on demand.
type EndpointDTO struct {
	ID             string `json:"id"`
	Host           string `json:"host"`
	User           string `json:"user"`
	Port           int    `json:"port"`
	Auth           string `json:"auth"`
	KeyPath        string `json:"keyPath"`
	HasPassword    bool   `json:"hasPassword"`
	Password       string `json:"password"`
	PasswordAction string `json:"passwordAction"`
}

// ServerDTO is a server row of the editor.
type ServerDTO struct {
	EndpointDTO
	Name     string   `json:"name"`
	Group    string   `json:"group"`
	Tags     []string `json:"tags"`
	Favorite bool     `json:"favorite"`
	Route    string   `json:"route"`
}

// RouteDTO is a route of the editor.
type RouteDTO struct {
	ID   string        `json:"id"`
	Name string        `json:"name"`
	Hops []EndpointDTO `json:"hops"`
}

// GroupDTO is a group of the editor.
type GroupDTO struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Route string `json:"route"`
}

// EditableConfig is the whole list for the editor.
type EditableConfig struct {
	Servers      []ServerDTO `json:"servers"`
	Groups       []GroupDTO  `json:"groups"`
	Routes       []RouteDTO  `json:"routes"`
	DefaultRoute string      `json:"defaultRoute"`
	// Revision identifies the saved list the editor content was made from. Pass it back
	// unchanged to SaveConfig: a changed list is then refused instead of overwritten.
	Revision string `json:"revision"`
}

func endpointDTO(e catalog.Endpoint) EndpointDTO {
	return EndpointDTO{
		ID: e.ID, Host: e.Host, User: e.User, Port: e.Port, Auth: e.Auth, KeyPath: e.KeyPath,
		HasPassword: e.Password != "", PasswordAction: pwKeep,
	}
}

// EditableConfig loads the lists for the editor.
func (a *App) EditableConfig() (EditableConfig, error) {
	cfg, rev, err := a.cat.LoadWithRevision()
	if err != nil {
		return EditableConfig{}, err
	}
	out := EditableConfig{Servers: []ServerDTO{}, Groups: []GroupDTO{}, Routes: []RouteDTO{}, DefaultRoute: cfg.Settings.DefaultRoute, Revision: rev}
	for _, s := range cfg.Servers {
		tags := s.Tags
		if tags == nil {
			tags = []string{}
		}
		out.Servers = append(out.Servers, ServerDTO{
			EndpointDTO: endpointDTO(s.Endpoint), Name: s.Name, Group: s.Group, Tags: tags, Favorite: s.Favorite, Route: s.Route,
		})
	}
	for _, g := range cfg.Groups {
		out.Groups = append(out.Groups, GroupDTO{ID: g.ID, Name: g.Name, Route: g.Route})
	}
	for _, r := range cfg.Routes {
		rd := RouteDTO{ID: r.ID, Name: r.Name, Hops: []EndpointDTO{}}
		for _, h := range r.Hops {
			rd.Hops = append(rd.Hops, endpointDTO(h))
		}
		out.Routes = append(out.Routes, rd)
	}
	return out, nil
}

// RevealPassword returns the saved password of a server or hop (the eye button of the editor).
func (a *App) RevealPassword(id string) (string, error) {
	cfg, err := a.cat.Load()
	if err != nil {
		return "", err
	}
	found := ""
	cfg.Endpoints(func(e *catalog.Endpoint) {
		if e.ID == id {
			found = e.Password
		}
	})
	return found, nil
}

// SaveConfig validates and stores the editor content. Nothing is written when any row is
// invalid. Open sessions are not affected.
//
// in.Revision is the revision EditableConfig returned: when the list was changed meanwhile
// (another window, an import) the save is refused with a "reload the editor" error. An empty
// revision skips the check.
func (a *App) SaveConfig(in EditableConfig) error {
	return a.cat.UpdateIf(in.Revision, func(cur *catalog.Config) error {
		return applyEditor(cur, in)
	})
}

// applyEditor puts the editor content into cur (a freshly loaded config).
func applyEditor(cur *catalog.Config, in EditableConfig) error {
	saved := map[string]string{} // endpoint ID -> saved password
	cur.Endpoints(func(e *catalog.Endpoint) { saved[e.ID] = e.Password })

	endpoint := func(d EndpointDTO) catalog.Endpoint {
		e := catalog.Endpoint{ID: d.ID, Host: d.Host, User: d.User, Port: d.Port, Auth: d.Auth, KeyPath: d.KeyPath}
		switch d.PasswordAction {
		case pwSet:
			e.Password = d.Password
		case pwClear:
			cur.ClearPassword(d.ID) // the only way a stored password is removed
		default:
			e.Password = saved[d.ID] // "" for a new row
		}
		return e
	}

	next := cur
	next.Servers, next.Groups, next.Routes = []catalog.Server{}, []catalog.Group{}, []catalog.Route{}
	next.Settings.DefaultRoute = in.DefaultRoute
	for _, g := range in.Groups {
		next.Groups = append(next.Groups, catalog.Group{ID: g.ID, Name: g.Name, Route: g.Route})
	}
	for _, r := range in.Routes {
		route := catalog.Route{ID: r.ID, Name: r.Name, Hops: []catalog.Endpoint{}}
		for _, h := range r.Hops {
			route.Hops = append(route.Hops, endpoint(h))
		}
		next.Routes = append(next.Routes, route)
	}
	for _, s := range in.Servers {
		next.Servers = append(next.Servers, catalog.Server{
			Endpoint: endpoint(s.EndpointDTO), Name: s.Name, Group: s.Group, Tags: s.Tags, Favorite: s.Favorite, Route: s.Route,
		})
	}
	return nil
}

// --- export / import -----------------------------------------------------------------

// Export writes the lists to a file chosen in a save dialog and returns its path
// ("" when the user cancelled). Passwords are exported only encrypted with passphrase.
func (a *App) Export(includePasswords bool, passphrase string) (string, error) {
	if includePasswords && passphrase == "" {
		return "", errors.New(i18n.T("app.export_need_pass"))
	}
	if includePasswords && len([]rune(passphrase)) < minPassphrase {
		return "", errors.New(i18n.T("app.export_short_pass", minPassphrase))
	}
	cfg, err := a.cat.Load()
	if err != nil {
		return "", err
	}
	if !includePasswords {
		passphrase = "" // a file without passwords is not encrypted
	}
	data, err := transfer.Export(cfg.ToBundle(includePasswords), passphrase)
	if err != nil {
		return "", err
	}
	path, err := pick(a, func(h host) (string, error) {
		return h.saveFile(dialogOptions{Title: i18n.T("app.export_title"), Filename: "jumpossh-export.json", Filters: jsonFilters()})
	})
	if err != nil || path == "" {
		return "", err
	}
	if err := catalog.WriteFileAtomic(path, data); err != nil {
		return "", err
	}
	return path, nil
}

// minPassphrase is enforced here and not only in the dialog: the file protects every saved password.
const minPassphrase = 8

// ImportInfo describes the file chosen for import.
type ImportInfo struct {
	Cancelled bool   `json:"cancelled"`
	Path      string `json:"path"`
	Encrypted bool   `json:"encrypted"`
	Servers   int    `json:"servers"` // known only for files that are not encrypted
	Routes    int    `json:"routes"`
	// Warnings counts what ImportSshConfig left out (entries that were invalid or use features
	// that cannot be imported, such as ProxyCommand).
	Warnings int `json:"warnings"`
}

func importError(err error) error {
	switch {
	case errors.Is(err, transfer.ErrPassphrase):
		return errors.New(i18n.T("app.import_bad_pass"))
	case errors.Is(err, transfer.ErrTooBig):
		return errors.New(i18n.T("app.import_too_big"))
	case errors.Is(err, transfer.ErrFormat):
		return errors.New(i18n.T("app.import_bad_format"))
	}
	return err
}

// ImportPick opens a file dialog and remembers the chosen file for ImportApply.
func (a *App) ImportPick() (ImportInfo, error) {
	path, err := pick(a, func(h host) (string, error) {
		return h.openFile(dialogOptions{Title: i18n.T("app.import_title"), Filters: jsonFilters()})
	})
	if err != nil {
		return ImportInfo{}, err
	}
	if path == "" {
		return ImportInfo{Cancelled: true}, nil
	}
	if st, err := os.Stat(path); err == nil && st.Size() > transfer.MaxFileSize {
		return ImportInfo{}, importError(transfer.ErrTooBig)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return ImportInfo{}, err
	}
	info, err := a.setImport(data)
	if err != nil {
		return ImportInfo{}, err
	}
	info.Path = path
	return info, nil
}

// setImport validates data as an export file and keeps it for ImportApply.
func (a *App) setImport(data []byte) (ImportInfo, error) {
	info, err := transfer.Inspect(data)
	if err != nil {
		return ImportInfo{}, importError(err)
	}
	a.mu.Lock()
	a.importData = data
	a.mu.Unlock()
	return ImportInfo{Encrypted: info.Encrypted, Servers: info.Servers, Routes: info.Routes}, nil
}

// ImportApply merges (mode "merge") or replaces (mode "replace") the saved lists with
// the file chosen by ImportPick.
func (a *App) ImportApply(passphrase, mode string) (catalog.ImportResult, error) {
	a.mu.Lock()
	data := a.importData
	a.mu.Unlock()
	if data == nil {
		return catalog.ImportResult{}, errors.New(i18n.T("app.import_bad_format"))
	}
	b, err := transfer.Import(data, passphrase)
	if err != nil {
		return catalog.ImportResult{}, importError(err)
	}
	// "replace" first keeps a copy of servers.json (res.Backup); the whole step is atomic.
	res, err := a.cat.Import(b, mode == "replace")
	if err != nil {
		return catalog.ImportResult{}, err
	}
	a.mu.Lock()
	a.importData = nil
	a.mu.Unlock()
	return res, nil
}

// ImportSshConfig lets the user pick an OpenSSH client config (default folder ~/.ssh), converts
// its hosts and ProxyJump chains into an import and remembers it for ImportApply (call
// ImportApply with an empty passphrase and the mode). The result has Path, the counts of
// servers and routes found and Warnings (entries left out or only partly imported).
func (a *App) ImportSshConfig() (ImportInfo, error) {
	opts := dialogOptions{Title: i18n.T("app.sshconfig_title")}
	if home, err := os.UserHomeDir(); err == nil {
		dir := filepath.Join(home, ".ssh")
		if st, err := os.Stat(dir); err == nil && st.IsDir() {
			opts.Directory = dir
		}
	}
	path, err := pick(a, func(h host) (string, error) { return h.openFile(opts) })
	if err != nil {
		return ImportInfo{}, err
	}
	if path == "" {
		return ImportInfo{Cancelled: true}, nil
	}
	return a.importSshConfigFile(path, sshconfig.Options{})
}

func (a *App) importSshConfigFile(path string, opt sshconfig.Options) (ImportInfo, error) {
	res, err := sshconfig.ParseFile(path, opt)
	if err != nil {
		return ImportInfo{}, errors.New(i18n.T("app.sshconfig_read", path, err))
	}
	if len(res.Bundle.Servers) == 0 {
		return ImportInfo{}, errors.New(i18n.T("app.sshconfig_none", path))
	}
	data, err := transfer.Export(res.Bundle, "")
	if err != nil {
		return ImportInfo{}, err
	}
	info, err := a.setImport(data)
	if err != nil {
		return ImportInfo{}, err
	}
	info.Path = path
	info.Warnings = res.Warnings
	return info, nil
}
