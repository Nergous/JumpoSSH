package updater

import (
	"regexp"
	"strings"
)

// CompareVersions compares two semver-ish versions and returns -1, 0 or 1.
// An optional leading "v" and build metadata ("+x") are ignored; the numeric dotted core may
// have any number of parts (missing parts are 0, non-numeric parts count as 0); a pre-release
// suffix ("-rc1") sorts lower than the release and pre-releases follow semver precedence.
func CompareVersions(a, b string) int {
	ca, pa := splitVersion(a)
	cb, pb := splitVersion(b)
	n := len(ca)
	if len(cb) > n {
		n = len(cb)
	}
	for i := 0; i < n; i++ {
		x, y := "0", "0"
		if i < len(ca) {
			x = ca[i]
		}
		if i < len(cb) {
			y = cb[i]
		}
		if c := compareNumeric(x, y); c != 0 {
			return c
		}
	}
	switch {
	case pa == nil && pb == nil:
		return 0
	case pa == nil:
		return 1
	case pb == nil:
		return -1
	}
	return comparePre(pa, pb)
}

// splitVersion returns the numeric core parts (digits only, "0" for garbage) and the
// pre-release identifiers (nil for a release).
func splitVersion(v string) (core []string, pre []string) {
	v = strings.TrimSpace(v)
	v = strings.TrimPrefix(strings.TrimPrefix(v, "v"), "V")
	if i := strings.IndexByte(v, '+'); i >= 0 {
		v = v[:i]
	}
	if i := strings.IndexByte(v, '-'); i >= 0 {
		if rest := v[i+1:]; rest != "" {
			pre = strings.Split(rest, ".")
		}
		v = v[:i]
	}
	if v == "" {
		return nil, pre
	}
	for _, p := range strings.Split(v, ".") {
		if !isDigits(p) {
			p = "0"
		}
		core = append(core, p)
	}
	return core, pre
}

func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// compareNumeric compares two digit strings without risk of overflow.
func compareNumeric(x, y string) int {
	x = strings.TrimLeft(x, "0")
	y = strings.TrimLeft(y, "0")
	if len(x) != len(y) {
		if len(x) < len(y) {
			return -1
		}
		return 1
	}
	return strings.Compare(x, y)
}

func comparePre(a, b []string) int {
	for i := 0; i < len(a) && i < len(b); i++ {
		x, y := a[i], b[i]
		dx, dy := isDigits(x), isDigits(y)
		var c int
		switch {
		case dx && dy:
			c = compareNumeric(x, y)
		case dx:
			c = -1 // numeric identifiers sort below alphanumeric ones
		case dy:
			c = 1
		default:
			c = strings.Compare(x, y)
		}
		if c != 0 {
			return c
		}
	}
	switch {
	case len(a) < len(b):
		return -1
	case len(a) > len(b):
		return 1
	}
	return 0
}

var versionRe = regexp.MustCompile(`^[vV]?[0-9]+(\.[0-9]+)*([-+][0-9A-Za-z][0-9A-Za-z.+-]*)?$`)

// validVersion accepts only strings that are safe to embed in a file name: no path
// separators, spaces or control characters, bounded length.
func validVersion(v string) bool {
	return len(v) > 0 && len(v) <= 64 && versionRe.MatchString(v)
}

// fileSafe maps a validated version to characters allowed in a file name on every platform.
func fileSafe(v string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r >= '0' && r <= '9', r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r == '.', r == '-':
			return r
		}
		return '_'
	}, v)
}
