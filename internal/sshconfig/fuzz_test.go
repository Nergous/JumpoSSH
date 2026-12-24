package sshconfig

import (
	"bytes"
	"regexp"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"

	"jumpossh/internal/catalog"
	"jumpossh/internal/config"
)

// An OpenSSH configuration is a file somebody else wrote: whatever is in it, the import must end, must
// not crash and must hand over only what the saved list accepts.
//
//	go test ./internal/sshconfig -run '^$' -fuzz FuzzParse -fuzztime 30s

var fuzzSeeds = []string{
	"",
	"Host web\n  HostName web.example.com\n  User deploy\n  Port 2222\n",
	"Host *\n  User ops\n  ProxyJump bastion\nHost bastion\n  HostName b.example.com\n  ProxyJump none\nHost db\n  HostName 10.0.0.5\n",
	"Host a b c\nHostName=%h.internal\nUser = \"quoted user\"\nIdentityFile ~/.ssh/id_ed25519\n",
	"Host inner\n  ProxyJump u1@j1:2201,u2@[::1]:2202,j3\nHost j3\n  ProxyJump inner\n",
	"Match host *.example.com\n  User m\nMatch all\n  Port 2200\nHost x\n  ProxyCommand ssh -W %h:%p gw\n",
	"Host !bad* good? *\n  Port notanumber\nHost \"with space\" tab\there\n# comment\n   \t\r\n",
	"host UPPER\n\tHOSTNAME UPPER.example.com\n\tport 70000\nHost \xff\xfe\n HostName \x1b[31m\n",
	"Host loop\n  ProxyJump loop\nHost a\n  ProxyJump b\nHost b\n  ProxyJump a\n",
	"Host deep\n  ProxyJump h1,h2,h3,h4,h5,h6,h7,h8,h9,h10\n",
	"Host far\n  ProxyJump a,b,c,d,e,f,g,h,i,j,k,l,m,n,o,p,q,r\n",
}

func FuzzParse(f *testing.F) {
	for _, s := range fuzzSeeds {
		f.Add([]byte(s))
	}
	home := f.TempDir()
	f.Fuzz(func(t *testing.T, data []byte) {
		// Include reads other files, also by absolute path and by glob: the fuzzer must not walk the
		// disk of the machine it runs on. Include has tests of its own.
		if bytes.Contains(bytes.ToLower(data), []byte("include")) {
			t.Skip()
		}
		res, err := Parse(data, Options{Home: home, SSHDir: home, User: "fuzz"})
		if err != nil {
			t.Fatalf("Parse reports problems as counters, not as an error: %v", err)
		}

		if res.Servers != len(res.Bundle.Servers) || res.Routes != len(res.Bundle.Routes) {
			t.Fatalf("the counters disagree with the bundle: %d/%d servers, %d/%d routes",
				res.Servers, len(res.Bundle.Servers), res.Routes, len(res.Bundle.Routes))
		}
		if res.Servers+res.Skipped != res.Hosts {
			t.Fatalf("%d hosts, but %d imported and %d skipped", res.Hosts, res.Servers, res.Skipped)
		}
		if res.Warnings != res.Skipped+res.ProxyCommands+res.IgnoredMatch+res.BadIdentities {
			t.Fatalf("the warnings are not the sum of the counters: %+v", res)
		}
		if res.Servers > maxHosts {
			t.Fatalf("%d servers, the limit is %d", res.Servers, maxHosts)
		}

		routes := map[string]bool{}
		for _, r := range res.Bundle.Routes {
			if !validName(r.Name) {
				t.Fatalf("route name %q", r.Name)
			}
			if routes[strings.ToLower(r.Name)] {
				t.Fatalf("two routes are named %q", r.Name)
			}
			routes[strings.ToLower(r.Name)] = true
			if len(r.Hops) == 0 || len(r.Hops) > maxHops {
				t.Fatalf("route %q has %d hops", r.Name, len(r.Hops))
			}
			for _, h := range r.Hops {
				checkEndpoint(t, h.Host, h.User, h.Port, h.KeyPath, h.Password)
			}
		}
		for _, s := range res.Bundle.Servers {
			if !validName(s.Name) {
				t.Fatalf("server name %q", s.Name)
			}
			checkEndpoint(t, s.Host, s.User, s.Port, s.KeyPath, s.Password)
			if s.Route != routeDirect && !routes[strings.ToLower(s.Route)] {
				t.Fatalf("server %q uses the route %q, which is not in the bundle", s.Name, s.Route)
			}
		}

		// What the import produces is what the saved list takes: the same steps as Catalog.Import.
		var cfg catalog.Config
		cfg.Merge(res.Bundle)
		cfg.Normalize()
		if err := cfg.Validate(); err != nil {
			t.Fatalf("the saved list refuses the result of the import: %v", err)
		}
		if len(cfg.Servers) > len(res.Bundle.Servers) || len(cfg.Routes) != len(res.Bundle.Routes) {
			t.Fatalf("the list has %d servers and %d routes for a bundle of %d and %d",
				len(cfg.Servers), len(cfg.Routes), len(res.Bundle.Servers), len(res.Bundle.Routes))
		}
	})
}

func checkEndpoint(t *testing.T, host, user string, port int, keyPath, password string) {
	t.Helper()
	if err := config.ValidateHost(host); err != nil {
		t.Fatalf("host %q: %v", host, err)
	}
	if err := config.ValidateUser(user); err != nil {
		t.Fatalf("user %q: %v", user, err)
	}
	if err := config.ValidatePort(port); err != nil {
		t.Fatalf("port %d: %v", port, err)
	}
	if strings.IndexFunc(keyPath, unicode.IsControl) >= 0 {
		t.Fatalf("key path %q has control characters", keyPath)
	}
	if password != "" {
		t.Fatal("an OpenSSH configuration has no passwords, the import must not invent one")
	}
}

// FuzzSplitLine: a line is a keyword and its arguments, whatever the quoting.
func FuzzSplitLine(f *testing.F) {
	for _, s := range []string{"Host a b", "Key=value", `User "a b" c`, `x "unclosed`, "# c", "a#b c # d", `p "q\"r" s`, "\t k \t= v\r"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, line string) {
		if strings.Contains(line, "\n") {
			t.Skip() // parseText splits the lines first
		}
		key, args := splitLine(line)
		if strings.ContainsAny(key, " \t=") {
			t.Fatalf("keyword %q", key)
		}
		if strings.HasPrefix(strings.TrimSpace(line), "#") && key != "" {
			t.Fatalf("a comment line gave the keyword %q", key)
		}
		// Without quotes and comments the arguments are simply the words of the line.
		if utf8.ValidString(line) && !strings.ContainsAny(line, "\"#=\r") && key != "" {
			want := strings.FieldsFunc(strings.TrimPrefix(strings.TrimSpace(line), key), func(r rune) bool { return r == ' ' || r == '\t' })
			if strings.Join(args, "\x00") != strings.Join(want, "\x00") {
				t.Fatalf("%q: arguments %q, want %q", line, args, want)
			}
		}
	})
}

// FuzzWildMatch compares the pattern matcher with a regular expression that means the same.
func FuzzWildMatch(f *testing.F) {
	for _, p := range [][2]string{{"*", "x"}, {"web?", "web1"}, {"*.example.com", "a.example.com"}, {"a*b*c", "aXbYc"}, {"??", "a"}, {"", ""}, {"**a", "a"}, {"A*", "abc"}} {
		f.Add(p[0], p[1])
	}
	f.Fuzz(func(t *testing.T, pat, name string) {
		got := wildMatch(pat, name) // must end and must not crash on any input
		if !ascii(pat) || !ascii(name) || len(pat) > 64 || len(name) > 256 {
			t.Skip() // the comparison is exact for ASCII only: case folding differs elsewhere
		}
		var re strings.Builder
		re.WriteString("(?is)^")
		for _, r := range pat {
			switch r {
			case '*':
				re.WriteString(".*")
			case '?':
				re.WriteString(".")
			default:
				re.WriteString(regexp.QuoteMeta(string(r)))
			}
		}
		re.WriteString("$")
		if want := regexp.MustCompile(re.String()).MatchString(name); got != want {
			t.Fatalf("wildMatch(%q, %q) = %v, the pattern means %v", pat, name, got, want)
		}
	})
}

func ascii(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= 0x80 {
			return false
		}
	}
	return true
}
