package app

import (
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"testing"

	"jumpossh/internal/catalog"
)

// The Go side and the TypeScript side describe the same bridge by hand (AppBinding and AppEvents in
// frontend/src/api.ts). These tests fail when one of them gets a method or an event the other lacks.

func readAPI(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile(repoFile("frontend/src/api.ts"))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// block returns the text between the braces that follow marker.
func block(t *testing.T, src, marker string) string {
	t.Helper()
	i := strings.Index(src, marker)
	if i < 0 {
		t.Fatalf("%q not found in api.ts", marker)
	}
	start := strings.Index(src[i:], "{")
	depth := 0
	for j := i + start; j < len(src); j++ {
		switch src[j] {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return src[i+start+1 : j]
			}
		}
	}
	t.Fatalf("unterminated block %q", marker)
	return ""
}

func sorted(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func TestBoundMethodsMatchTheFrontend(t *testing.T) {
	ts := map[string]bool{}
	for _, m := range regexp.MustCompile(`(?m)^\s+([A-Z]\w*)\(`).FindAllStringSubmatch(block(t, readAPI(t), "interface AppBinding"), -1) {
		ts[m[1]] = true
	}
	goMethods := map[string]bool{}
	typ := reflect.TypeOf(&App{})
	for i := 0; i < typ.NumMethod(); i++ {
		goMethods[typ.Method(i).Name] = true
	}
	var missingTS, missingGo []string
	for _, m := range sorted(goMethods) {
		if !ts[m] {
			missingTS = append(missingTS, m)
		}
	}
	for _, m := range sorted(ts) {
		if !goMethods[m] {
			missingGo = append(missingGo, m)
		}
	}
	if len(missingTS) > 0 {
		t.Errorf("App methods missing from AppBinding in api.ts (a bound method nobody can call, or a forgotten declaration): %v", missingTS)
	}
	if len(missingGo) > 0 {
		t.Errorf("AppBinding methods that App does not have: %v", missingGo)
	}
}

func TestEventNamesMatchTheFrontend(t *testing.T) {
	ts := map[string]bool{}
	for _, m := range regexp.MustCompile(`(?m)^\s+'?([a-z][\w:-]*)'?\s*:`).FindAllStringSubmatch(block(t, readAPI(t), "interface AppEvents"), -1) {
		ts[m[1]] = true
	}
	goEvents := map[string]bool{}
	re := regexp.MustCompile(`(?:emit|Emit)\("([a-z][\w:-]*)"`)
	err := filepath.WalkDir(repoFile("."), func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch d.Name() {
			case "frontend", "node_modules", ".git", ".gocache", "dist", "dsh":
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		for _, m := range re.FindAllStringSubmatch(string(b), -1) {
			goEvents[m[1]] = true
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(goEvents) < 5 {
		t.Fatalf("found only %v: the scan is broken", sorted(goEvents))
	}
	for _, e := range sorted(goEvents) {
		if !ts[e] {
			t.Errorf("Go emits %q but AppEvents in api.ts does not declare it", e)
		}
	}
	for _, e := range sorted(ts) {
		if !goEvents[e] {
			t.Errorf("AppEvents declares %q but Go never emits it", e)
		}
	}
}

// term:state failures carry these extra fields; the frontend type must name them all.
func TestTermStateFailureFieldsAreDeclared(t *testing.T) {
	b, err := os.ReadFile(repoFile("frontend/src/types.ts"))
	if err != nil {
		t.Fatal(err)
	}
	src := string(b)
	for _, f := range []string{"kind", "hop", "hostname", "fingerprint", "oldFingerprints", "knownHosts"} {
		if !regexp.MustCompile(`(?m)^\s+` + f + `\??:`).MatchString(src) {
			t.Errorf("types.ts lacks the field %q of the term:state failure event", f)
		}
	}
}

// The framework binds the methods of the *App value it is given, the promoted ones included. A service
// that newApp forgot to build would make its methods crash on the first call from the frontend.
func TestEveryEmbeddedServiceIsBuilt(t *testing.T) {
	a, _ := testApp(t)
	v := reflect.ValueOf(a).Elem()
	embedded := 0
	for i := 0; i < v.NumField(); i++ {
		if !v.Type().Field(i).Anonymous {
			continue
		}
		embedded++
		if v.Field(i).IsNil() {
			t.Errorf("newApp does not build the embedded %s", v.Type().Field(i).Type)
		}
	}
	if embedded == 0 {
		t.Fatal("App embeds no API services: this test checks nothing")
	}
	// One call through each service: none of them needs a window or a session for these arguments.
	if got := a.TakeDetached("w-999"); got != "" {
		t.Errorf("TakeDetached: %q", got)
	}
	a.SftpCancel("no-such-transfer")
	if err := a.InstallUpdate(false); err == nil {
		t.Error("InstallUpdate without a found update must fail")
	}
}

// The colors a server can be marked with are listed twice: Go validates them, the frontend draws them.
func TestColorListMatchesTheFrontend(t *testing.T) {
	read := func(p string) string {
		data, err := os.ReadFile(repoFile(p))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	src := read("frontend/src/models/hostColors.ts")
	m := regexp.MustCompile(`HOST_COLORS = \[([^\]]*)\]`).FindStringSubmatch(src)
	if m == nil {
		t.Fatal("HOST_COLORS not found in hostColors.ts")
	}
	var names []string
	for _, q := range regexp.MustCompile(`'([a-z]+)'`).FindAllStringSubmatch(m[1], -1) {
		names = append(names, q[1])
	}
	if strings.Join(names, ",") != strings.Join(catalog.Colors, ",") {
		t.Errorf("hostColors.ts has %v, catalog.Colors has %v", names, catalog.Colors)
	}
	css := read("frontend/src/styles/themes.css")
	for _, c := range catalog.Colors {
		if n := strings.Count(css, "--host-"+c+":"); n != strings.Count(css, "--bg:") {
			t.Errorf("themes.css defines --host-%s in %d themes of %d", c, n, strings.Count(css, "--bg:"))
		}
	}
}
