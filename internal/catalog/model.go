package catalog

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net/url"
	"strings"
	"unicode"
	"unicode/utf8"

	"jumpossh/internal/config"
	"jumpossh/internal/i18n"
)

// Route references that are not a route ID.
const (
	// RouteInherit (empty) takes the route of the group, then the default route.
	RouteInherit = ""
	// RouteDirect connects without any jump host, whatever the group or the default say.
	RouteDirect = "direct"
)

// Authentication modes of an endpoint (see sshchain.Hop).
const (
	AuthAuto     = "auto"
	AuthPassword = "password"
	AuthKey      = "key"
)

const (
	currentVersion = 1
	maxNameRunes   = 100
	maxTags        = 20
	maxTagRunes    = 32
)

// Endpoint is one SSH login: a target server or a hop of a route.
type Endpoint struct {
	ID      string `json:"id"`
	Host    string `json:"host"`
	User    string `json:"user"`
	Port    int    `json:"port"`
	Auth    string `json:"auth,omitempty"`    // "", auto, password, key
	KeyPath string `json:"keyPath,omitempty"` // private key file; empty: agent and default keys

	// Password is always filled in memory. In the file it is present only when the system
	// credential store is unavailable.
	Password string `json:"password,omitempty"`
}

// Server is a saved target.
type Server struct {
	Endpoint
	Name     string   `json:"name"`
	Group    string   `json:"group,omitempty"` // Group.ID
	Tags     []string `json:"tags,omitempty"`
	Favorite bool     `json:"favorite,omitempty"`
	// Route is RouteInherit, RouteDirect or a Route.ID.
	Route string `json:"route,omitempty"`
}

// Route is a named chain of jump hosts, shared by any number of servers and groups.
type Route struct {
	ID   string     `json:"id"`
	Name string     `json:"name"`
	Hops []Endpoint `json:"hops"`
}

// Group collects servers in the sidebar and may carry a route for all of them.
type Group struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Route string `json:"route,omitempty"` // RouteInherit, RouteDirect or a Route.ID
}

// Settings are the user preferences that travel with the server list.
type Settings struct {
	// DefaultRoute applies to servers whose own route and group route are both inherited.
	DefaultRoute  string `json:"defaultRoute,omitempty"`
	AutoReconnect bool   `json:"autoReconnect"`
	// UpdateURL is the address of the update manifest ("" disables update checks).
	UpdateURL    string `json:"updateUrl,omitempty"`
	CheckUpdates bool   `json:"checkUpdates"`
	// Editor is the program that opens remote files for editing ("" = the one the system
	// associates with the file type). It belongs to this computer and is never exported.
	Editor string `json:"editor,omitempty"`
}

// Config is the whole content of servers.json.
type Config struct {
	Version  int      `json:"version"`
	Settings Settings `json:"settings"`
	Routes   []Route  `json:"routes"`
	Groups   []Group  `json:"groups"`
	Servers  []Server `json:"servers"`

	// unreadable holds the endpoints whose saved password could not be read from the credential
	// store when the config was loaded. Their (empty) Password says nothing, so Save must leave
	// their secrets alone.
	unreadable map[string]bool
	// cleared holds the endpoints whose password the user removed on purpose (ClearPassword).
	cleared map[string]bool
}

// ClearPassword removes the saved password of the endpoint with the given ID when the config
// is saved. An empty Password alone never deletes a stored secret.
func (c *Config) ClearPassword(id string) {
	if c.cleared == nil {
		c.cleared = map[string]bool{}
	}
	c.cleared[id] = true
}

// PasswordUnreadable reports whether the saved password of the endpoint could not be read
// from the credential store (it is kept as it is).
func (c *Config) PasswordUnreadable(id string) bool { return c.unreadable[id] }

func copySet(in map[string]bool) map[string]bool {
	if in == nil {
		return nil
	}
	out := make(map[string]bool, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

// NewID returns a random identifier.
func NewID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// Clone returns a deep copy.
func (c *Config) Clone() *Config {
	out := *c
	out.unreadable, out.cleared = copySet(c.unreadable), copySet(c.cleared)
	out.Routes = make([]Route, len(c.Routes))
	for i, r := range c.Routes {
		r.Hops = append([]Endpoint(nil), r.Hops...)
		out.Routes[i] = r
	}
	out.Groups = append([]Group(nil), c.Groups...)
	out.Servers = make([]Server, len(c.Servers))
	for i, s := range c.Servers {
		s.Tags = append([]string(nil), s.Tags...)
		out.Servers[i] = s
	}
	return &out
}

// Endpoints calls fn for every endpoint (servers first, then route hops) so that password
// handling treats them alike.
func (c *Config) Endpoints(fn func(e *Endpoint)) {
	for i := range c.Servers {
		fn(&c.Servers[i].Endpoint)
	}
	for i := range c.Routes {
		for j := range c.Routes[i].Hops {
			fn(&c.Routes[i].Hops[j])
		}
	}
}

// Route returns the route with the given ID.
func (c *Config) Route(id string) (Route, bool) {
	for _, r := range c.Routes {
		if r.ID == id {
			return r, true
		}
	}
	return Route{}, false
}

// Group returns the group with the given ID.
func (c *Config) Group(id string) (Group, bool) {
	for _, g := range c.Groups {
		if g.ID == id {
			return g, true
		}
	}
	return Group{}, false
}

// ServerByID finds a server.
func (c *Config) ServerByID(id string) (Server, bool) {
	for _, s := range c.Servers {
		if s.ID == id {
			return s, true
		}
	}
	return Server{}, false
}

// RouteOf resolves the chain of jump hosts for s: its own route, else its group's, else the
// default one. The second result is the route that was chosen (zero value for a direct connection).
func (c *Config) RouteOf(s Server) ([]Endpoint, Route) {
	id := s.Route
	if id == RouteInherit {
		if g, ok := c.Group(s.Group); ok {
			id = g.Route
		}
	}
	if id == RouteInherit {
		id = c.Settings.DefaultRoute
	}
	if id == RouteInherit || id == RouteDirect {
		return nil, Route{}
	}
	r, ok := c.Route(id)
	if !ok {
		return nil, Route{}
	}
	return r.Hops, r
}

// Normalize trims text, assigns missing IDs and cleans the tag lists. It never fails; Validate reports problems.
func (c *Config) Normalize() {
	c.Version = currentVersion
	c.Settings.UpdateURL = strings.TrimSpace(c.Settings.UpdateURL)
	c.Settings.Editor = strings.TrimSpace(c.Settings.Editor)
	fix := func(e *Endpoint) {
		e.Host = strings.TrimSpace(e.Host)
		e.User = strings.TrimSpace(e.User)
		e.KeyPath = strings.TrimSpace(e.KeyPath)
		if e.Auth == AuthAuto {
			e.Auth = ""
		}
		if e.ID == "" {
			e.ID = NewID()
		}
	}
	for i := range c.Servers {
		s := &c.Servers[i]
		fix(&s.Endpoint)
		s.Name = strings.TrimSpace(s.Name)
		s.Tags = cleanTags(s.Tags)
	}
	for i := range c.Routes {
		r := &c.Routes[i]
		if r.ID == "" {
			r.ID = NewID()
		}
		r.Name = strings.TrimSpace(r.Name)
		if r.Hops == nil {
			r.Hops = []Endpoint{}
		}
		for j := range r.Hops {
			fix(&r.Hops[j])
		}
	}
	for i := range c.Groups {
		g := &c.Groups[i]
		if g.ID == "" {
			g.ID = NewID()
		}
		g.Name = strings.TrimSpace(g.Name)
	}
	if c.Routes == nil {
		c.Routes = []Route{}
	}
	if c.Groups == nil {
		c.Groups = []Group{}
	}
	if c.Servers == nil {
		c.Servers = []Server{}
	}
}

// cleanTags trims, drops empty and duplicate (case-insensitive) tags, keeping the first spelling.
func cleanTags(in []string) []string {
	var out []string
	seen := map[string]bool{}
	for _, t := range in {
		t = strings.TrimSpace(t)
		k := strings.ToLower(t)
		if t == "" || seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, t)
	}
	return out
}

func hasControl(s string) bool {
	return strings.IndexFunc(s, unicode.IsControl) >= 0
}

func validName(name string) error {
	switch {
	case strings.TrimSpace(name) == "":
		return errors.New(i18n.T("cfg.name_required"))
	case hasControl(name):
		return errors.New(i18n.T("model.name_control"))
	case utf8.RuneCountInString(name) > maxNameRunes:
		return errors.New(i18n.T("model.name_long", maxNameRunes))
	}
	return nil
}

func (e Endpoint) validate() error {
	if err := config.ValidateHost(e.Host); err != nil {
		return err
	}
	if err := config.ValidateUser(e.User); err != nil {
		return err
	}
	if err := config.ValidatePort(e.Port); err != nil {
		return err
	}
	switch e.Auth {
	case "", AuthAuto, AuthPassword, AuthKey:
	default:
		return errors.New(i18n.T("model.auth_mode"))
	}
	if hasControl(e.KeyPath) || len(e.KeyPath) > 1024 {
		return errors.New(i18n.T("model.key_path"))
	}
	if strings.ContainsAny(e.Password, "\r\n") {
		return errors.New(i18n.T("cfg.password_newline"))
	}
	return nil
}

// Validate checks the whole config; the error names the failing row.
func (c *Config) Validate() error {
	ids := map[string]bool{}
	claim := func(id string) error {
		if id == "" || ids[id] {
			return errors.New(i18n.T("model.bad_id"))
		}
		ids[id] = true
		return nil
	}

	groupNames := map[string]bool{}
	for i, g := range c.Groups {
		if err := claim(g.ID); err != nil {
			return errors.New(i18n.T("model.group_row", i+1, err))
		}
		if err := validName(g.Name); err != nil {
			return errors.New(i18n.T("model.group_row", i+1, err))
		}
		k := strings.ToLower(g.Name)
		if groupNames[k] {
			return errors.New(i18n.T("model.group_row", i+1, errors.New(i18n.T("model.name_dup"))))
		}
		groupNames[k] = true
	}

	routeNames := map[string]bool{}
	for i, r := range c.Routes {
		if err := claim(r.ID); err != nil {
			return errors.New(i18n.T("model.route_row", i+1, err))
		}
		if err := validName(r.Name); err != nil {
			return errors.New(i18n.T("model.route_row", i+1, err))
		}
		k := strings.ToLower(r.Name)
		if routeNames[k] {
			return errors.New(i18n.T("model.route_row", i+1, errors.New(i18n.T("model.name_dup"))))
		}
		routeNames[k] = true
		for j, h := range r.Hops {
			if err := claim(h.ID); err != nil {
				return errors.New(i18n.T("model.hop_row", r.Name, j+1, err))
			}
			if err := h.validate(); err != nil {
				return errors.New(i18n.T("model.hop_row", r.Name, j+1, err))
			}
		}
	}

	routeOK := func(id string) bool {
		if id == RouteInherit || id == RouteDirect {
			return true
		}
		_, ok := c.Route(id)
		return ok
	}
	for i, g := range c.Groups {
		if !routeOK(g.Route) {
			return errors.New(i18n.T("model.group_row", i+1, errors.New(i18n.T("model.route_missing"))))
		}
	}
	if c.Settings.DefaultRoute != RouteInherit {
		if _, ok := c.Route(c.Settings.DefaultRoute); !ok {
			return errors.New(i18n.T("model.default_missing"))
		}
	}
	if u := c.Settings.UpdateURL; u != "" {
		p, err := url.Parse(u)
		if err != nil || p.Scheme != "https" || p.Host == "" {
			return errors.New(i18n.T("model.update_url"))
		}
	}
	if e := c.Settings.Editor; hasControl(e) || len(e) > 1024 {
		return errors.New(i18n.T("model.editor_path"))
	}

	for i, s := range c.Servers {
		fail := func(err error) error { return errors.New(i18n.T("app.servers_row", i+1, err)) }
		if err := claim(s.ID); err != nil {
			return fail(err)
		}
		if err := validName(s.Name); err != nil {
			return fail(err)
		}
		if err := s.validate(); err != nil {
			return fail(err)
		}
		if s.Group != "" {
			if _, ok := c.Group(s.Group); !ok {
				return fail(errors.New(i18n.T("model.group_missing")))
			}
		}
		if !routeOK(s.Route) {
			return fail(errors.New(i18n.T("model.route_missing")))
		}
		if len(s.Tags) > maxTags {
			return fail(errors.New(i18n.T("model.tags_many", maxTags)))
		}
		for _, t := range s.Tags {
			if hasControl(t) || strings.ContainsRune(t, ',') || utf8.RuneCountInString(t) > maxTagRunes {
				return fail(errors.New(i18n.T("model.tag_bad", maxTagRunes)))
			}
		}
	}
	return nil
}
