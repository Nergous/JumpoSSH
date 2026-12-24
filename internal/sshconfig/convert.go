package sshconfig

import (
	"path/filepath"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"jumpossh/internal/config"
	"jumpossh/internal/transfer"
)

// --- building the bundle --------------------------------------------------------

type hop struct {
	item  transfer.Item
	label string
}

func validName(s string) bool {
	return strings.TrimSpace(s) != "" && utf8.RuneCountInString(s) <= maxNameRunes &&
		strings.IndexFunc(s, unicode.IsControl) < 0
}

func (p *parser) build() Result {
	var res Result
	res.IgnoredMatch = p.matchIgnored
	res.Bundle.Servers = []transfer.Item{}

	routeByKey := map[string]string{} // chain key -> route name
	routeNames := map[string]bool{}
	for _, alias := range p.aliases {
		res.Hosts++
		if res.Servers >= maxHosts || p.exhausted {
			res.Skipped++
			continue
		}
		eff := p.effective(alias)
		if eff.proxyCommand != "" && !strings.EqualFold(eff.proxyCommand, "none") {
			res.ProxyCommands++
		}
		if !validName(alias) {
			res.Skipped++
			continue
		}
		item, ok := p.endpoint(alias, "", 0, &res)
		if !ok {
			res.Skipped++
			continue
		}
		item.Name = alias

		chain, ok := p.chain(alias, eff.proxyJump, map[string]bool{strings.ToLower(alias): true}, 0, &res)
		if !ok || p.exhausted { // a host resolved in part would be imported with wrong settings
			res.Skipped++
			continue
		}
		if len(chain) == 0 {
			item.Route = routeDirect
		} else {
			key := chainKey(chain)
			name, known := routeByKey[key]
			if !known {
				name = uniqueRouteName(chain, routeNames)
				routeByKey[key] = name
				routeNames[strings.ToLower(name)] = true
				ri := transfer.RouteItem{Name: name, Hops: []transfer.Item{}}
				for _, h := range chain {
					ri.Hops = append(ri.Hops, h.item)
				}
				res.Bundle.Routes = append(res.Bundle.Routes, ri)
			}
			item.Route = name
		}
		res.Bundle.Servers = append(res.Bundle.Servers, item)
		res.Servers++
	}
	res.Routes = len(res.Bundle.Routes)
	res.Warnings = res.Skipped + res.ProxyCommands + res.IgnoredMatch + res.BadIdentities
	return res
}

func chainKey(chain []hop) string {
	var sb strings.Builder
	for _, h := range chain {
		sb.WriteString(strings.ToLower(h.item.User) + "@" + strings.ToLower(h.item.Host) + ":" + strconv.Itoa(h.item.Port) + "|" + h.item.KeyPath + ";")
	}
	return sb.String()
}

func uniqueRouteName(chain []hop, taken map[string]bool) string {
	labels := make([]string, len(chain))
	for i, h := range chain {
		labels[i] = h.label
	}
	base := "via " + strings.Join(labels, ", ")
	if r := []rune(base); len(r) > maxNameRunes-6 { // room for " (99)"
		base = string(r[:maxNameRunes-7]) + "…"
	}
	name := base
	for i := 2; taken[strings.ToLower(name)]; i++ {
		name = base + " (" + strconv.Itoa(i) + ")"
	}
	return name
}

// endpoint resolves the connection settings of name (an alias or a plain host name). The
// explicit values come from a ProxyJump hop (user@host:port) and beat the configuration.
func (p *parser) endpoint(name, explicitUser string, explicitPort int, res *Result) (transfer.Item, bool) {
	eff := p.effective(name)

	host := name
	if eff.hostName != "" {
		host = strings.ReplaceAll(strings.ReplaceAll(eff.hostName, "%h", name), "%%", "%")
	}
	userName := firstNonEmpty(explicitUser, eff.user, p.opt.User)
	port := 22
	switch {
	case explicitPort != 0:
		port = explicitPort
	case eff.port != "":
		n, err := strconv.Atoi(eff.port)
		if err != nil {
			return transfer.Item{}, false
		}
		port = n
	}
	if config.ValidateHost(host) != nil || config.ValidateUser(userName) != nil || config.ValidatePort(port) != nil {
		return transfer.Item{}, false
	}

	it := transfer.Item{Host: host, User: userName, Port: port}
	if eff.identity != "" && !strings.EqualFold(eff.identity, "none") {
		if kp, ok := p.keyPath(eff.identity, name, host, userName); ok {
			it.Auth, it.KeyPath = "key", kp
		} else {
			res.BadIdentities++
		}
	}
	return it, true
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}

// keyPath expands the tokens and ~ of an IdentityFile value; the result must be an absolute path.
func (p *parser) keyPath(raw, alias, host, remoteUser string) (string, bool) {
	var sb strings.Builder
	for i := 0; i < len(raw); i++ {
		if raw[i] != '%' {
			sb.WriteByte(raw[i])
			continue
		}
		i++
		if i >= len(raw) {
			return "", false
		}
		switch raw[i] {
		case '%':
			sb.WriteByte('%')
		case 'd':
			sb.WriteString(p.opt.Home)
		case 'h':
			sb.WriteString(host)
		case 'n':
			sb.WriteString(alias)
		case 'r':
			sb.WriteString(remoteUser)
		case 'u':
			sb.WriteString(p.opt.User)
		default:
			return "", false
		}
	}
	path := expandHome(sb.String(), p.opt.Home)
	if !filepath.IsAbs(path) || strings.IndexFunc(path, unicode.IsControl) >= 0 || len(path) > 1024 {
		return "", false
	}
	return filepath.Clean(path), true
}

// splitHop parses "[ssh://][user@]host[:port]" (IPv6 as [::1]:22).
func splitHop(s string) (user, host string, port int, ok bool) {
	s = strings.TrimSpace(strings.TrimPrefix(s, "ssh://"))
	if i := strings.LastIndex(s, "@"); i >= 0 {
		user, s = s[:i], s[i+1:]
		if user == "" {
			return "", "", 0, false
		}
	}
	portText := ""
	switch {
	case strings.HasPrefix(s, "["):
		end := strings.Index(s, "]")
		if end < 0 {
			return "", "", 0, false
		}
		host, s = s[1:end], s[end+1:]
		if s != "" {
			if !strings.HasPrefix(s, ":") {
				return "", "", 0, false
			}
			portText = s[1:]
		}
	case strings.Count(s, ":") == 1:
		i := strings.Index(s, ":")
		host, portText = s[:i], s[i+1:]
	default:
		host = s // a name, or a bare IPv6 address
	}
	if host == "" {
		return "", "", 0, false
	}
	if portText != "" {
		n, err := strconv.Atoi(portText)
		if err != nil || n < 1 || n > 65535 {
			return "", "", 0, false
		}
		port = n
	}
	return user, host, port, true
}

// chain resolves a ProxyJump value into the hops in connection order. ok is false when a hop
// is invalid or the chain is longer than maxHops (then the server cannot be imported with a
// correct route).
func (p *parser) chain(owner, jump string, visiting map[string]bool, depth int, res *Result) ([]hop, bool) {
	if jump == "" || strings.EqualFold(jump, "none") || depth > maxChain {
		return nil, true
	}
	var out []hop
	first := true
	for _, spec := range strings.Split(jump, ",") {
		spec = strings.TrimSpace(spec)
		if spec == "" {
			continue
		}
		u, host, port, ok := splitHop(spec)
		if !ok {
			return nil, false
		}
		// A jump host may have jump hosts of its own; a loop (typically "Host *" with a
		// ProxyJump that also applies to the jump host itself) ends the expansion.
		key := strings.ToLower(host)
		expand := first && !visiting[key] // later hops are reached through the earlier ones
		first = false
		visiting[key] = true
		if expand {
			nested, ok := p.chain(host, p.effective(host).proxyJump, visiting, depth+1, res)
			if !ok {
				return nil, false
			}
			out = append(out, nested...)
		}
		it, ok := p.endpoint(host, u, port, res)
		if !ok {
			return nil, false
		}
		// The route is named after its hops as the file calls them. A name the list would refuse
		// (control characters) gives way to the address, which was validated.
		label := host
		if strings.IndexFunc(label, unicode.IsControl) >= 0 {
			label = it.Host
		}
		out = append(out, hop{item: it, label: label})
		if len(out) > maxHops {
			return nil, false
		}
	}
	return out, true
}
