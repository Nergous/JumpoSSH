// Package sshconfig reads an OpenSSH client configuration (~/.ssh/config) and turns it into
// an import bundle: every concrete Host alias becomes a server, every distinct ProxyJump
// chain a route.
//
// Supported: Host blocks (patterns with * ? and !negation; the wildcard blocks supply defaults
// the way OpenSSH does: the first value found for a keyword wins), HostName, User, Port,
// IdentityFile, ProxyJump (comma chains, user@host:port, "none", aliases defined in the file),
// Include with glob patterns (depth limit 5), keywords in any case, key=value, quoted values.
// ProxyCommand and Match blocks cannot be expressed and are only counted as warnings.
package sshconfig

import (
	"errors"
	"os"
	"os/user"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"jumpossh/internal/config"
	"jumpossh/internal/transfer"
)

const (
	maxIncludeDepth = 5
	maxFiles        = 64
	maxFileSize     = 1 << 20
	maxHosts        = 1000
	maxNameRunes    = 100 // the limit of server and route names in the catalog
	maxChain        = 8

	routeDirect = "direct" // the route reference of a server that must not use any jump host
)

// Options override the environment (tests); the zero value uses the real one.
type Options struct {
	Home   string // default: the user's home folder
	SSHDir string // base of relative Include paths; default Home/.ssh
	User   string // login for hosts without User; default: the current OS user
}

// Result is the outcome of a parse.
type Result struct {
	Bundle transfer.Bundle
	// Hosts is the number of concrete aliases found; Servers how many of them became servers.
	Hosts   int
	Servers int
	Routes  int
	// Skipped aliases failed validation (bad host name, user, port, name or jump hop).
	Skipped int
	// ProxyCommands counts aliases that use ProxyCommand (the server is imported without it).
	ProxyCommands int
	// IgnoredMatch counts Match blocks other than "Match all" (not evaluated).
	IgnoredMatch int
	// BadIdentities counts IdentityFile values that were dropped (relative path, unknown token).
	BadIdentities int
	// Warnings is the sum of the counters above: what the user should look at.
	Warnings int
}

// DefaultPath is ~/.ssh/config.
func DefaultPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".ssh", "config")
}

// ParseFile reads the configuration file at path (with its Includes).
func ParseFile(path string, opt Options) (Result, error) {
	st, err := os.Stat(path)
	if err != nil {
		return Result{}, err
	}
	if st.Size() > maxFileSize {
		return Result{}, errors.New("file is too large")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return Result{}, err
	}
	return Parse(data, opt)
}

// Parse converts the text of a configuration file.
func Parse(data []byte, opt Options) (Result, error) {
	opt = opt.withDefaults()
	p := &parser{opt: opt, seen: map[string]bool{}}
	p.cur = &block{patterns: []string{"*"}, opts: map[string]string{}}
	p.blocks = []*block{p.cur}
	p.files = 1
	p.parseText(string(data), 0)
	return p.build(), nil
}

func (o Options) withDefaults() Options {
	if o.Home == "" {
		o.Home, _ = os.UserHomeDir()
	}
	if o.SSHDir == "" {
		o.SSHDir = filepath.Join(o.Home, ".ssh")
	}
	if o.User == "" {
		o.User = currentUser()
	}
	return o
}

// currentUser is the OS login without a domain prefix ("DOMAIN\name" on Windows).
func currentUser() string {
	name := ""
	if u, err := user.Current(); err == nil {
		name = u.Username
	}
	if name == "" {
		name = os.Getenv("USER")
	}
	if name == "" {
		name = os.Getenv("USERNAME")
	}
	if i := strings.LastIndexAny(name, `\`); i >= 0 {
		name = name[i+1:]
	}
	return name
}

// --- reading ------------------------------------------------------------------

type block struct {
	patterns []string
	ignore   bool              // a Match block: never applies
	opts     map[string]string // lower-case keyword -> first value
}

type parser struct {
	opt          Options
	blocks       []*block
	cur          *block
	files        int
	matchIgnored int
	aliases      []string
	seen         map[string]bool // lower-case aliases
}

func hasWildcard(s string) bool { return strings.ContainsAny(s, "*?") }

func (p *parser) parseText(text string, depth int) {
	for _, line := range strings.Split(text, "\n") {
		key, args := splitLine(line)
		if key == "" {
			continue
		}
		switch k := strings.ToLower(key); k {
		case "host":
			p.cur = &block{patterns: args, opts: map[string]string{}}
			p.blocks = append(p.blocks, p.cur)
			for _, pat := range args {
				if strings.HasPrefix(pat, "!") || hasWildcard(pat) {
					continue
				}
				if lk := strings.ToLower(pat); !p.seen[lk] {
					p.seen[lk] = true
					p.aliases = append(p.aliases, pat)
				}
			}
		case "match":
			if len(args) == 1 && strings.EqualFold(args[0], "all") {
				p.cur = &block{patterns: []string{"*"}, opts: map[string]string{}}
			} else {
				p.cur = &block{ignore: true, opts: map[string]string{}}
				p.matchIgnored++
			}
			p.blocks = append(p.blocks, p.cur)
		case "include":
			if depth+1 > maxIncludeDepth {
				continue
			}
			for _, pat := range args {
				p.include(pat, depth+1)
			}
		case "hostname", "user", "port", "identityfile", "proxyjump", "proxycommand":
			if len(args) == 0 {
				continue
			}
			if _, set := p.cur.opts[k]; set {
				continue // the first value of a block wins
			}
			sep := " "
			if k == "proxyjump" {
				sep = ","
			}
			if k != "proxyjump" && k != "proxycommand" {
				args = args[:1]
			}
			p.cur.opts[k] = strings.Join(args, sep)
		}
	}
}

func (p *parser) include(pattern string, depth int) {
	pattern = expandHome(pattern, p.opt.Home)
	if !filepath.IsAbs(pattern) {
		pattern = filepath.Join(p.opt.SSHDir, filepath.FromSlash(pattern))
	}
	files, err := filepath.Glob(pattern)
	if err != nil {
		return
	}
	sort.Strings(files)
	for _, f := range files {
		if p.files >= maxFiles {
			return
		}
		st, err := os.Stat(f)
		if err != nil || !st.Mode().IsRegular() || st.Size() > maxFileSize {
			continue
		}
		data, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		p.files++
		p.parseText(string(data), depth)
	}
}

func expandHome(s, home string) string {
	if s == "~" {
		return home
	}
	if strings.HasPrefix(s, "~/") || strings.HasPrefix(s, `~\`) {
		return filepath.Join(home, s[2:])
	}
	return s
}

// splitLine returns the keyword and the arguments of one line: "Key value", "Key=value",
// "Key = value", values may be "quoted"; an unquoted # starts a comment.
func splitLine(line string) (string, []string) {
	line = strings.TrimSpace(line)
	if line == "" || line[0] == '#' {
		return "", nil
	}
	i := 0
	for i < len(line) && line[i] != ' ' && line[i] != '\t' && line[i] != '=' {
		i++
	}
	key := line[:i]
	rest := strings.TrimLeft(line[i:], " \t")
	rest = strings.TrimPrefix(rest, "=")
	return key, tokens(rest)
}

func tokens(s string) []string {
	var out []string
	var cur strings.Builder
	inTok, quoted := false, false
	flush := func() {
		if inTok {
			out = append(out, cur.String())
		}
		cur.Reset()
		inTok = false
	}
	rs := []rune(s)
	for i := 0; i < len(rs); i++ {
		r := rs[i]
		switch {
		case quoted && r == '\\' && i+1 < len(rs) && rs[i+1] == '"':
			cur.WriteRune('"')
			i++
		case r == '"':
			quoted = !quoted
			inTok = true
		case quoted:
			cur.WriteRune(r)
		case r == ' ' || r == '\t' || r == '\r':
			flush()
		case r == '#' && !inTok:
			flush()
			return out
		default:
			cur.WriteRune(r)
			inTok = true
		}
	}
	flush()
	return out
}

// --- matching -----------------------------------------------------------------

// wildMatch matches name against a pattern with * and ? (case-insensitive).
func wildMatch(pat, name string) bool {
	p, n := []rune(strings.ToLower(pat)), []rune(strings.ToLower(name))
	pi, ni, star, mark := 0, 0, -1, 0
	for ni < len(n) {
		switch {
		case pi < len(p) && (p[pi] == '?' || p[pi] == n[ni]) && p[pi] != '*':
			pi++
			ni++
		case pi < len(p) && p[pi] == '*':
			star, mark = pi, ni
			pi++
		case star >= 0:
			pi = star + 1
			mark++
			ni = mark
		default:
			return false
		}
	}
	for pi < len(p) && p[pi] == '*' {
		pi++
	}
	return pi == len(p)
}

func (b *block) applies(name string) bool {
	if b.ignore {
		return false
	}
	matched := false
	for _, pat := range b.patterns {
		if strings.HasPrefix(pat, "!") {
			if wildMatch(pat[1:], name) {
				return false
			}
			continue
		}
		if wildMatch(pat, name) {
			matched = true
		}
	}
	return matched
}

type effective struct {
	hostName, user, port, identity, proxyJump, proxyCommand string
}

// effective merges the blocks that apply to name: the first value of every keyword wins.
func (p *parser) effective(name string) effective {
	var e effective
	for _, b := range p.blocks {
		if !b.applies(name) {
			continue
		}
		set := func(dst *string, key string) {
			if *dst == "" {
				*dst = b.opts[key]
			}
		}
		set(&e.hostName, "hostname")
		set(&e.user, "user")
		set(&e.port, "port")
		set(&e.identity, "identityfile")
		set(&e.proxyJump, "proxyjump")
		set(&e.proxyCommand, "proxycommand")
	}
	return e
}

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
		if res.Servers >= maxHosts {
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
		if !ok {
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
// is invalid (then the server cannot be imported with a correct route).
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
		out = append(out, hop{item: it, label: host})
	}
	return out, true
}
