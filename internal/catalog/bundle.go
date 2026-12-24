package catalog

import (
	"errors"
	"fmt"
	"os"
	"sort"
	"strings"
	"time"

	"jumpossh/internal/i18n"
	"jumpossh/internal/secrets"
	"jumpossh/internal/transfer"
)

// ImportResult is the outcome of merging or replacing from an export file.
type ImportResult struct {
	Added       int `json:"added"`
	Skipped     int `json:"skipped"`
	RoutesAdded int `json:"routesAdded"`
	GroupsAdded int `json:"groupsAdded"`
	// SnippetsAdded counts the new snippets.
	SnippetsAdded int `json:"snippetsAdded"`
	// AutoTunnels counts the tunnels of the new servers that start by themselves: the user should know
	// that connecting will open ports.
	AutoTunnels  int  `json:"autoTunnels"`
	DefaultTaken bool `json:"defaultTaken"`
	TotalServers int  `json:"servers"`
	TotalRoutes  int  `json:"routes"`
	// Backup is the file name (in the settings folder) of the copy of servers.json made before
	// a replace; "" when nothing was backed up.
	Backup string `json:"backup"`
}

const (
	backupPrefix = ConfigFile + ".bak-"
	keepBackups  = 5
)

// backupLocked copies servers.json to servers.json.bak-YYYYMMDD-HHMMSS and keeps the newest
// keepBackups copies. It returns the name of the new file ("" when there was nothing to copy).
func (c *Catalog) backupLocked() (string, error) {
	data, err := os.ReadFile(c.path(ConfigFile))
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	name := backupPrefix + time.Now().Format("20060102-150405")
	if err := writeAtomic(c.path(name), data); err != nil {
		return "", err
	}
	ents, err := os.ReadDir(c.Dir)
	if err != nil {
		return name, nil
	}
	var all []string
	for _, e := range ents {
		if !e.IsDir() && strings.HasPrefix(e.Name(), backupPrefix) && !strings.HasSuffix(e.Name(), ".tmp") {
			all = append(all, e.Name())
		}
	}
	sort.Strings(all) // the timestamp sorts chronologically
	for len(all) > keepBackups {
		_ = os.Remove(c.path(all[0]))
		all = all[1:]
	}
	return name, nil
}

// Import merges b into the saved list, or replaces the list with it. A replace first keeps a
// copy of servers.json (see ImportResult.Backup). Everything happens under one lock.
func (c *Catalog) Import(b transfer.Bundle, replace bool) (ImportResult, error) {
	var res ImportResult
	err := c.Update(func(cfg *Config) error {
		backup := ""
		if replace {
			var err error
			if backup, err = c.backupLocked(); err != nil {
				return errors.New(i18n.T("model.backup_error", err))
			}
			res = cfg.Replace(b)
		} else {
			res = cfg.Merge(b)
		}
		res.Backup = backup
		return nil
	})
	if err != nil {
		return ImportResult{}, err
	}
	return res, nil
}

// ToBundle describes cfg for export. Passwords are included only when withPasswords is set.
func (c *Config) ToBundle(withPasswords bool) transfer.Bundle {
	item := func(e Endpoint) transfer.Item {
		it := transfer.Item{Host: e.Host, User: e.User, Port: e.Port, Auth: e.Auth, KeyPath: e.KeyPath}
		if withPasswords {
			it.Password = e.Password
		}
		return it
	}
	routeName := func(id string) string {
		if id == RouteInherit || id == RouteDirect {
			return id
		}
		if r, ok := c.Route(id); ok {
			return r.Name
		}
		return ""
	}

	b := transfer.Bundle{Servers: []transfer.Item{}}
	for _, r := range c.Routes {
		ri := transfer.RouteItem{Name: r.Name, Hops: []transfer.Item{}}
		for _, h := range r.Hops {
			ri.Hops = append(ri.Hops, item(h))
		}
		b.Routes = append(b.Routes, ri)
	}
	for _, g := range c.Groups {
		b.Groups = append(b.Groups, transfer.GroupItem{Name: g.Name, Route: routeName(g.Route), Color: g.Color, Production: g.Production})
	}
	b.DefaultRoute = routeName(c.Settings.DefaultRoute)
	for _, s := range c.Servers {
		it := item(s.Endpoint)
		it.Name, it.Tags, it.Favorite, it.Route = s.Name, s.Tags, s.Favorite, routeName(s.Route)
		it.Color, it.Production, it.NoMonitor = s.Color, s.Production, s.NoMonitor
		it.Tunnels = tunnelItems(s.Tunnels)
		if g, ok := c.Group(s.Group); ok {
			it.Group = g.Name
		}
		b.Servers = append(b.Servers, it)
	}
	for tag, color := range c.Settings.TagColors {
		if b.TagColors == nil {
			b.TagColors = map[string]string{}
		}
		b.TagColors[tag] = color
	}
	b.Snippets = c.snippetItems()
	return b
}

// importColor is the color of an imported row: a name this version does not know (a file of a newer
// version, an edited file) is dropped rather than failing the import over a decoration.
func importColor(name string) string {
	if name = cleanColor(name); ValidColor(name) {
		return name
	}
	return ""
}

func fromItem(it transfer.Item) Endpoint {
	return Endpoint{ID: NewID(), Host: it.Host, User: it.User, Port: it.Port, Auth: it.Auth, KeyPath: it.KeyPath, Password: it.Password}
}

func sameHops(a []Endpoint, b []transfer.Item) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].Host != b[i].Host || a[i].User != b[i].User || a[i].Port != b[i].Port {
			return false
		}
	}
	return true
}

// legacyRoutes turns the single jump list of a version 1 file into a route.
func legacyRoutes(b transfer.Bundle) transfer.Bundle {
	if len(b.Routes) == 0 && len(b.Jumps) > 0 {
		name := i18n.T("model.import_route")
		b.Routes = []transfer.RouteItem{{Name: name, Hops: b.Jumps}}
		b.DefaultRoute = name
	}
	b.Jumps = nil
	return b
}

// uniqueName returns name, or "name (2)", "name (3)"... when taken (case-insensitive).
func uniqueName(name string, taken func(string) bool) string {
	if !taken(name) {
		return name
	}
	for i := 2; ; i++ {
		n := fmt.Sprintf("%s (%d)", name, i)
		if !taken(n) {
			return n
		}
	}
}

// Merge adds the content of b to cfg. Servers with the same name and login are skipped; groups
// and identical routes are shared by name; the default route is taken only when none is set,
// since changing it would silently reroute every connection.
func (c *Config) Merge(b transfer.Bundle) ImportResult {
	b = legacyRoutes(b)
	var res ImportResult

	routeIDs := map[string]string{} // export name -> ID in cfg
	for _, r := range b.Routes {
		existing := ""
		for _, cr := range c.Routes {
			if strings.EqualFold(cr.Name, r.Name) && sameHops(cr.Hops, r.Hops) {
				existing = cr.ID
				break
			}
		}
		if existing == "" {
			name := uniqueName(r.Name, func(n string) bool {
				for _, cr := range c.Routes {
					if strings.EqualFold(cr.Name, n) {
						return true
					}
				}
				return false
			})
			nr := Route{ID: NewID(), Name: name, Hops: []Endpoint{}}
			for _, h := range r.Hops {
				nr.Hops = append(nr.Hops, fromItem(h))
			}
			c.Routes = append(c.Routes, nr)
			existing = nr.ID
			res.RoutesAdded++
		}
		routeIDs[r.Name] = existing
	}
	routeRef := func(name string) string {
		if name == RouteDirect {
			return RouteDirect
		}
		return routeIDs[name] // "" (inherit) when unknown
	}

	groupIDs := map[string]string{}
	findGroup := func(name string) (string, bool) {
		for _, g := range c.Groups {
			if strings.EqualFold(g.Name, name) {
				return g.ID, true
			}
		}
		return "", false
	}
	for _, g := range b.Groups {
		id, ok := findGroup(g.Name)
		if !ok {
			id = NewID()
			c.Groups = append(c.Groups, Group{ID: id, Name: g.Name, Route: routeRef(g.Route), Color: importColor(g.Color), Production: g.Production})
			res.GroupsAdded++
		}
		groupIDs[g.Name] = id
	}

	seen := map[string]bool{}
	key := func(name string, e Endpoint) string {
		return strings.ToLower(name) + "|" + strings.ToLower(secrets.Account(e.User, e.Host, e.Port))
	}
	for _, s := range c.Servers {
		seen[key(s.Name, s.Endpoint)] = true
	}
	for _, it := range b.Servers {
		s := Server{
			Endpoint: fromItem(it), Name: it.Name, Tags: it.Tags, Favorite: it.Favorite, Route: routeRef(it.Route),
			Color: importColor(it.Color), Production: it.Production, NoMonitor: it.NoMonitor, Tunnels: fromTunnelItems(it.Tunnels),
		}
		if seen[key(s.Name, s.Endpoint)] {
			res.Skipped++
			continue
		}
		seen[key(s.Name, s.Endpoint)] = true
		if it.Group != "" {
			id, ok := groupIDs[it.Group]
			if !ok {
				if id, ok = findGroup(it.Group); !ok {
					id = NewID()
					c.Groups = append(c.Groups, Group{ID: id, Name: it.Group})
					res.GroupsAdded++
				}
				groupIDs[it.Group] = id
			}
			s.Group = id
		}
		for _, t := range s.Tunnels {
			if t.Auto {
				res.AutoTunnels++
			}
		}
		c.Servers = append(c.Servers, s)
		res.Added++
	}

	// A tag keeps the color it has here; the file colors only the tags that have none.
	for _, tag := range sortedKeys(b.TagColors) {
		key, color := strings.ToLower(strings.TrimSpace(tag)), importColor(b.TagColors[tag])
		if key == "" || color == "" || c.Settings.TagColors[key] != "" {
			continue
		}
		if c.Settings.TagColors == nil {
			c.Settings.TagColors = map[string]string{}
		}
		c.Settings.TagColors[key] = color
	}

	if c.Settings.DefaultRoute == RouteInherit && b.DefaultRoute != "" {
		if id := routeIDs[b.DefaultRoute]; id != "" {
			c.Settings.DefaultRoute = id
			res.DefaultTaken = true
		}
	}
	res.SnippetsAdded = c.mergeSnippets(b.Snippets) // last: they refer to servers and groups by name
	res.TotalServers, res.TotalRoutes = len(c.Servers), len(c.Routes)
	return res
}

func sortedKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// Replace discards servers, groups, routes and tag colors of cfg and takes those of b. Other settings stay.
// Snippets are replaced only by a file that has some: an SSH config or a file of an older version says
// nothing about them. The ones that stay find their servers and groups in the new list by name.
func (c *Config) Replace(b transfer.Bundle) ImportResult {
	keep := len(b.Snippets) == 0
	if keep {
		b.Snippets = c.snippetItems()
	}
	c.Snippets = nil
	c.Routes, c.Groups, c.Servers = []Route{}, []Group{}, []Server{}
	c.Settings.DefaultRoute = RouteInherit
	c.Settings.TagColors = nil
	res := c.Merge(b)
	if keep {
		res.SnippetsAdded = 0
	}
	return res
}
