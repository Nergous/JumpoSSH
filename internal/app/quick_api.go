package app

import (
	"errors"
	"fmt"
	"net"
	"os"
	"os/user"
	goruntime "runtime"
	"strconv"
	"strings"
	"time"

	"jumpossh/internal/catalog"
	"jumpossh/internal/config"
	"jumpossh/internal/i18n"
	"jumpossh/internal/session"
	"jumpossh/internal/sshchain"
)

// quickPrefix starts the ID of a quick-connect server: one that is not saved in the list.
const quickPrefix = "quick:"

// maxQuick bounds how many quick-connect servers the program remembers in one run.
const maxQuick = 200

// parseQuickSpec reads "[user@]host[:port]" (also "[v6::addr]:port"). Without a user the name of
// the current system user is taken, without a port 22.
func parseQuickSpec(spec string) (userName, host string, port int, err error) {
	spec = strings.TrimSpace(spec)
	port = 22
	if i := strings.LastIndex(spec, "@"); i >= 0 {
		userName, spec = spec[:i], spec[i+1:]
	}
	switch {
	case strings.HasPrefix(spec, "["):
		h, p, serr := net.SplitHostPort(spec)
		if serr != nil {
			h = strings.Trim(spec, "[]")
			p = ""
		}
		host = h
		if p != "" {
			if port, err = strconv.Atoi(p); err != nil {
				return "", "", 0, errors.New(i18n.T("cfg.port_range"))
			}
		}
	case strings.Count(spec, ":") == 1:
		h, p, _ := strings.Cut(spec, ":")
		host = h
		if port, err = strconv.Atoi(p); err != nil {
			return "", "", 0, errors.New(i18n.T("cfg.port_range"))
		}
	default:
		host = spec
	}
	if userName == "" {
		if u, uerr := user.Current(); uerr == nil {
			userName = u.Username
			if i := strings.LastIndex(userName, `\`); i >= 0 { // DOMAIN\user on Windows
				userName = userName[i+1:]
			}
		}
	}
	if err = config.ValidateHost(host); err != nil {
		return "", "", 0, err
	}
	if err = config.ValidateUser(userName); err != nil {
		return "", "", 0, err
	}
	if err = config.ValidatePort(port); err != nil {
		return "", "", 0, err
	}
	return userName, host, port, nil
}

// QuickConnect makes a temporary server (not saved in the list) from "[user@]host[:port]" and
// returns it like a list entry; connect to it with the usual Connect. The default route applies.
func (a *App) QuickConnect(spec string) (ServerView, error) {
	userName, host, port, err := parseQuickSpec(spec)
	if err != nil {
		return ServerView{}, err
	}
	cfg, err := a.cat.Load()
	if err != nil {
		return ServerView{}, err
	}
	srv := catalog.Server{
		Endpoint: catalog.Endpoint{ID: quickPrefix + catalog.NewID(), Host: host, User: userName, Port: port},
		Name:     fmt.Sprintf("%s@%s", userName, host),
	}
	if port != 22 {
		srv.Name = fmt.Sprintf("%s:%d", srv.Name, port)
	}
	a.mu.Lock()
	if a.quick == nil {
		a.quick = map[string]catalog.Server{}
	}
	if len(a.quick) >= maxQuick {
		a.quick = map[string]catalog.Server{} // sessions keep working: they hold their own copy of the route
	}
	a.quick[srv.ID] = srv
	a.mu.Unlock()
	_, route := cfg.RouteOf(srv)
	return ServerView{
		ID: srv.ID, Name: srv.Name, Host: host, User: userName, Port: port, Tags: []string{}, RouteName: route.Name,
	}, nil
}

// serverByID finds a saved server or a quick-connect one.
func (a *App) serverByID(cfg *catalog.Config, id string) (catalog.Server, bool) {
	if strings.HasPrefix(id, quickPrefix) {
		a.mu.Lock()
		defer a.mu.Unlock()
		s, ok := a.quick[id]
		return s, ok
	}
	return cfg.ServerByID(id)
}

// Diagnostics builds a report about a failed connection that can be pasted into a message: the
// program and system, the route, what failed and where, and how far the connection came (hops: the last
// trace of the session). It never contains passwords or key data.
func (a *App) Diagnostics(serverID, kind, hop, message string, hops []session.HopTrace) string {
	var b strings.Builder
	line := func(format string, args ...any) { fmt.Fprintf(&b, format+"\n", args...) }
	line("JumpoSSH %s (%s/%s)", version, goruntime.GOOS, goruntime.GOARCH)
	line("time: %s", time.Now().Format(time.RFC3339))
	line("storage: %s", a.storage())
	if cfg, err := a.cat.Load(); err == nil {
		if srv, ok := a.serverByID(cfg, serverID); ok {
			hops, route := cfg.RouteOf(srv)
			line("server: %s (%s@%s:%d, auth %s)", srv.Name, srv.User, srv.Host, srv.Port, authName(srv.Auth))
			if len(hops) == 0 {
				line("route: direct")
			} else {
				line("route: %s", route.Name)
				for i, h := range hops {
					line("  hop %d: %s@%s:%d (auth %s)", i+1, h.User, h.Host, h.Port, authName(h.Auth))
				}
			}
		}
	}
	kh := a.mgr.KnownHosts
	if kh == "" {
		kh = os.Getenv("JUMPOSSH_KNOWN_HOSTS")
	}
	if kh == "" {
		kh = "~/.ssh/known_hosts"
	}
	line("known_hosts: %s", kh)
	if kind == "" {
		kind = string(sshchain.KindOther)
	}
	line("failure: %s", kind)
	if hop != "" {
		line("failed hop: %s", hop)
	}
	if len(hops) > 0 {
		line("trace:")
	}
	for i, h := range hops {
		latency := ""
		if h.Latency != nil {
			latency = fmt.Sprintf(", round trip %.1f ms", *h.Latency)
		}
		line("  %d. %s@%s:%d %s%s", i+1, h.User, h.Host, h.Port, h.State, latency)
	}
	line("message: %s", strings.TrimSpace(message))
	return b.String()
}

func authName(a string) string {
	if a == "" {
		return catalog.AuthAuto
	}
	return a
}

// ReplaceHostKey forgets the saved key of a host whose key changed (host as reported with the
// failure), so that the next connection asks about the new key.
func (a *App) ReplaceHostKey(host string) error {
	if strings.TrimSpace(host) == "" {
		return errors.New(i18n.T("app.server_not_found"))
	}
	return a.mgr.ReplaceHostKey(host)
}
