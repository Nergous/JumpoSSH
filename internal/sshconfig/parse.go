package sshconfig

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
)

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

	resolved  map[string]effective // effective by lower-case name
	work      int                  // pattern comparisons made so far
	exhausted bool                 // maxMatchWork was reached: nothing more is resolved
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

// effective merges the blocks that apply to name: the first value of every keyword wins. Once the
// work limit is reached it returns nothing and sets exhausted; the caller must then drop the host.
func (p *parser) effective(name string) effective {
	key := strings.ToLower(name) // matching ignores case, so the result depends on this only
	if e, ok := p.resolved[key]; ok {
		return e
	}
	var e effective
	for _, b := range p.blocks {
		if p.work += len(b.patterns) + 1; p.work > maxMatchWork {
			p.exhausted = true
		}
		if p.exhausted {
			return effective{}
		}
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
	p.resolved[key] = e
	return e
}
