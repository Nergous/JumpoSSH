package app

import (
	"errors"
	"os"
	"runtime"
	"strings"

	"jumpossh/internal/app/desktop"
	"jumpossh/internal/catalog"
	"jumpossh/internal/i18n"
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
	// Color is the color the server is marked with: its own, else its group's, else that of a tag
	// ("" for none). Production tells that the server or its group is marked as production.
	Color      string `json:"color"`
	Production bool   `json:"production"`
	// NoMonitor tells that the user does not want its load measured.
	NoMonitor bool `json:"noMonitor,omitempty"`
	// Tunnels are the saved forwarded ports.
	Tunnels []TunnelDTO `json:"tunnels,omitempty"`
}

// GroupView is a sidebar group.
type GroupView struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Route      string `json:"route"`
	Color      string `json:"color"`
	Production bool   `json:"production"`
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
	// TagColors are the colors of tags: lower-case tag -> color name.
	TagColors map[string]string `json:"tagColors"`
}

func settingsView(s catalog.Settings) SettingsView {
	return SettingsView{DefaultRoute: s.DefaultRoute, AutoReconnect: s.AutoReconnect, UpdateURL: s.UpdateURL, CheckUpdates: s.CheckUpdates, Editor: s.Editor, DefaultUpdateURL: defaultUpdateURL}
}

// Servers (re)reads the configuration.
func (a *App) Servers() Overview {
	ov := Overview{
		Dir: a.dir, Version: version, Storage: a.storage(),
		Servers: []ServerView{}, Groups: []GroupView{}, Routes: []RouteView{}, TagColors: map[string]string{},
	}
	ov.StorageReason, ov.StorageError = a.storageReason()
	cfg, err := a.cat.Load()
	if err != nil {
		ov.Error = err.Error()
		return ov
	}
	ov.Settings = settingsView(cfg.Settings)
	for tag, color := range cfg.Settings.TagColors {
		ov.TagColors[tag] = color
	}
	for _, r := range cfg.Routes {
		rv := RouteView{ID: r.ID, Name: r.Name, Hops: []HopView{}}
		for _, h := range r.Hops {
			rv.Hops = append(rv.Hops, HopView{Host: h.Host, User: h.User, Port: h.Port})
		}
		ov.Routes = append(ov.Routes, rv)
	}
	for _, g := range cfg.Groups {
		ov.Groups = append(ov.Groups, GroupView{ID: g.ID, Name: g.Name, Route: g.Route, Color: g.Color, Production: g.Production})
	}
	for _, s := range cfg.Servers {
		_, route := cfg.RouteOf(s)
		tags := s.Tags
		if tags == nil {
			tags = []string{}
		}
		view := ServerView{
			ID: s.ID, Name: s.Name, Host: s.Host, User: s.User, Port: s.Port, HasPassword: s.Password != "",
			Group: s.Group, Tags: tags, Favorite: s.Favorite, RouteName: route.Name,
			NoMonitor: s.NoMonitor, Tunnels: tunnelDTOs(s.Tunnels),
		}
		view.Color, view.Production = cfg.Identity(s)
		ov.Servers = append(ov.Servers, view)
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

// SetServerColor marks a server with a color ("" removes its own color; the color of its group or of a
// tag then shows again). An unknown color is refused.
func (a *App) SetServerColor(id, color string) error {
	return a.updateServer(id, func(s *catalog.Server) { s.Color = color })
}

// SetServerMonitor turns the measurement of the server's load on or off.
func (a *App) SetServerMonitor(id string, on bool) error {
	return a.updateServer(id, func(s *catalog.Server) { s.NoMonitor = !on })
}

// SetTagColor gives a tag a color; every server that has the tag and no color of its own or of its
// group is then marked with it. "" removes the color of the tag.
func (a *App) SetTagColor(tag, color string) error {
	return a.cat.Update(func(cfg *catalog.Config) error {
		next := map[string]string{}
		for k, v := range cfg.Settings.TagColors {
			next[k] = v
		}
		key := strings.ToLower(strings.TrimSpace(tag))
		if color == "" {
			delete(next, key)
		} else {
			next[key] = color
		}
		cfg.Settings.TagColors = next
		return nil
	})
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
	opts := desktop.DialogOptions{Title: i18n.T("app.editor_title")}
	if runtime.GOOS == "windows" {
		opts.Filters = []desktop.FileFilter{{Name: i18n.T("app.filter_programs"), Pattern: "*.exe;*.cmd;*.bat"}}
	}
	return desktop.Pick(a.ui, func(h desktop.Host) (string, error) { return h.OpenFile(opts) })
}
