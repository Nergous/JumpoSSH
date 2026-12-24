package app

import (
	"jumpossh/internal/catalog"
)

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
	// Color is the server's own color ("" = that of the group or of a tag).
	Color      string      `json:"color"`
	Production bool        `json:"production"`
	NoMonitor  bool        `json:"noMonitor"`
	Tunnels    []TunnelDTO `json:"tunnels"`
}

// TunnelDTO is a forwarded port of a server (see catalog.Tunnel).
type TunnelDTO struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Type     string `json:"type"`
	BindHost string `json:"bindHost"`
	BindPort int    `json:"bindPort"`
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Auto     bool   `json:"auto"`
}

func tunnelDTOs(list []catalog.Tunnel) []TunnelDTO {
	out := []TunnelDTO{}
	for _, t := range list {
		out = append(out, TunnelDTO(t))
	}
	return out
}

// RouteDTO is a route of the editor.
type RouteDTO struct {
	ID   string        `json:"id"`
	Name string        `json:"name"`
	Hops []EndpointDTO `json:"hops"`
}

// GroupDTO is a group of the editor.
type GroupDTO struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Route      string `json:"route"`
	Color      string `json:"color"`
	Production bool   `json:"production"`
}

// EditableConfig is the whole list for the editor.
type EditableConfig struct {
	Servers      []ServerDTO `json:"servers"`
	Groups       []GroupDTO  `json:"groups"`
	Routes       []RouteDTO  `json:"routes"`
	DefaultRoute string      `json:"defaultRoute"`
	// TagColors are the colors of tags (tag -> color name). SaveConfig takes the whole set: a tag
	// that is not in it has no color afterwards. A missing set (null) leaves the colors as they are.
	TagColors map[string]string `json:"tagColors"`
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
	out := EditableConfig{
		Servers: []ServerDTO{}, Groups: []GroupDTO{}, Routes: []RouteDTO{}, TagColors: map[string]string{},
		DefaultRoute: cfg.Settings.DefaultRoute, Revision: rev,
	}
	for tag, color := range cfg.Settings.TagColors {
		out.TagColors[tag] = color
	}
	for _, s := range cfg.Servers {
		tags := s.Tags
		if tags == nil {
			tags = []string{}
		}
		out.Servers = append(out.Servers, ServerDTO{
			EndpointDTO: endpointDTO(s.Endpoint), Name: s.Name, Group: s.Group, Tags: tags, Favorite: s.Favorite, Route: s.Route,
			Color: s.Color, Production: s.Production, NoMonitor: s.NoMonitor, Tunnels: tunnelDTOs(s.Tunnels),
		})
	}
	for _, g := range cfg.Groups {
		out.Groups = append(out.Groups, GroupDTO{ID: g.ID, Name: g.Name, Route: g.Route, Color: g.Color, Production: g.Production})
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
	err := a.cat.UpdateIf(in.Revision, func(cur *catalog.Config) error {
		return applyEditor(cur, in)
	})
	if err == nil {
		a.tn.Refresh()
	}
	return err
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
	if in.TagColors != nil {
		next.Settings.TagColors = map[string]string{}
		for tag, color := range in.TagColors {
			next.Settings.TagColors[tag] = color
		}
	}
	for _, g := range in.Groups {
		next.Groups = append(next.Groups, catalog.Group{ID: g.ID, Name: g.Name, Route: g.Route, Color: g.Color, Production: g.Production})
	}
	for _, r := range in.Routes {
		route := catalog.Route{ID: r.ID, Name: r.Name, Hops: []catalog.Endpoint{}}
		for _, h := range r.Hops {
			route.Hops = append(route.Hops, endpoint(h))
		}
		next.Routes = append(next.Routes, route)
	}
	for _, s := range in.Servers {
		var tunnels []catalog.Tunnel
		for _, t := range s.Tunnels {
			tunnels = append(tunnels, catalog.Tunnel(t))
		}
		next.Servers = append(next.Servers, catalog.Server{
			Endpoint: endpoint(s.EndpointDTO), Name: s.Name, Group: s.Group, Tags: s.Tags, Favorite: s.Favorite, Route: s.Route,
			Color: s.Color, Production: s.Production, NoMonitor: s.NoMonitor, Tunnels: tunnels,
		})
	}
	return nil
}
