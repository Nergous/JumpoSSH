package catalog

// Files of version 1.x (servers.txt, jumps.txt) are converted into servers.json on the first start.
// This is the only code that knows their format; delete the file when version 1 is no longer supported.

import (
	"os"
	"strings"
	"unicode"
	"unicode/utf8"

	"jumpossh/internal/config"
	"jumpossh/internal/i18n"
	"jumpossh/internal/secrets"
)

func (c *Catalog) readLegacy() (servers, jumps []config.Entry, err error) {
	read := func(name string, hasName bool) ([]config.Entry, error) {
		p := c.path(name)
		if !exists(p) {
			return nil, nil
		}
		return config.ParseFile(p, hasName)
	}
	if servers, err = read(ServersFile, true); err != nil {
		return nil, nil, err
	}
	if jumps, err = read(JumpsFile, false); err != nil {
		return nil, nil, err
	}
	return servers, jumps, nil
}

func cleanName(s string) string {
	s = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, s)
	s = strings.TrimSpace(s)
	if utf8.RuneCountInString(s) > maxNameRunes {
		s = string([]rune(s)[:maxNameRunes])
	}
	return s
}

// migrateLegacy converts servers.txt / jumps.txt into servers.json: the jump hosts become one
// route used by default, every old file is kept as <name>.migrated without passwords.
func (c *Catalog) migrateLegacy() error {
	servers, jumps, err := c.readLegacy()
	if err != nil {
		return err
	}

	cfg := emptyConfig()
	var legacyAccounts []string
	password := func(e config.Entry) string {
		if c.Secrets != nil {
			acc := secrets.Account(e.User, e.Host, e.Port)
			legacyAccounts = append(legacyAccounts, acc)
			if e.Password == "" {
				if v, gerr := c.Secrets.Get(acc); gerr == nil {
					return v
				}
			}
		}
		return e.Password
	}
	endpoint := func(e config.Entry) Endpoint {
		return Endpoint{ID: NewID(), Host: e.Host, User: e.User, Port: e.Port, Password: password(e)}
	}
	if len(jumps) > 0 {
		route := Route{ID: NewID(), Name: i18n.T("model.default_route")}
		for _, j := range jumps {
			route.Hops = append(route.Hops, endpoint(j))
		}
		cfg.Routes = append(cfg.Routes, route)
		cfg.Settings.DefaultRoute = route.ID
	}
	for _, s := range servers {
		cfg.Servers = append(cfg.Servers, Server{Endpoint: endpoint(s), Name: cleanName(s.Name)})
	}

	viaStore := c.Secrets != nil
	if err := c.saveLocked(cfg); err != nil {
		if c.Secrets == nil || cfg.Validate() != nil {
			return err
		}
		// The credential store misbehaves: keep working from the file, as before; the next
		// start tries to move the passwords again.
		viaStore = false
		if werr := c.writeConfig(cfg); werr != nil {
			return werr
		}
	}

	c.retireLegacy(servers, jumps)
	if viaStore {
		for _, acc := range legacyAccounts {
			_ = c.Secrets.Delete(acc)
		}
	}
	return nil
}

// retireLegacy renames the old list files to <name>.migrated, without their passwords.
func (c *Catalog) retireLegacy(servers, jumps []config.Entry) {
	const header = "# Converted to servers.json. Passwords are not kept in this copy.\n"
	for _, f := range []struct {
		name    string
		entries []config.Entry
		hasName bool
	}{{ServersFile, servers, true}, {JumpsFile, jumps, false}} {
		p := c.path(f.name)
		if !exists(p) {
			continue
		}
		clean := make([]config.Entry, len(f.entries))
		for i, e := range f.entries {
			e.Password = ""
			clean[i] = e
		}
		if err := config.WriteFile(p+".migrated", clean, f.hasName, header); err == nil {
			_ = os.Remove(p)
		}
	}
}
