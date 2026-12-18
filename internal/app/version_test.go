package app

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// repoFile returns the path of a file in the repository root (these tests run in internal/app).
func repoFile(p string) string { return filepath.Join("..", "..", filepath.FromSlash(p)) }

// VERSION is the single source of the version. The files that cannot read it at build time
// (exe resources, package.json) are synchronised by installer/sync-version.ps1; this test fails
// when somebody edits one of them by hand or forgets to run the script.
func TestVersionFilesAgree(t *testing.T) {
	raw, err := os.ReadFile(repoFile("VERSION"))
	if err != nil {
		t.Fatal(err)
	}
	want := strings.TrimSpace(string(raw))
	if !regexp.MustCompile(`^\d+\.\d+\.\d+$`).MatchString(want) {
		t.Fatalf("VERSION %q is not major.minor.patch", want)
	}

	check := func(path, pattern string, min int) {
		t.Helper()
		data, err := os.ReadFile(repoFile(path))
		if err != nil {
			t.Fatal(err)
		}
		m := regexp.MustCompile(pattern).FindAllStringSubmatch(string(data), -1)
		if len(m) < min {
			t.Fatalf("%s: found %d version fields, want at least %d", path, len(m), min)
		}
		for _, g := range m {
			if g[1] != want {
				t.Errorf("%s says %s, VERSION says %s (run installer/sync-version.ps1)", path, g[1], want)
			}
		}
	}
	check("frontend/package.json", `"version":\s*"([^"]*)"`, 1)
	check("build/windows/versioninfo.json", `"(?:File|Product)Version":\s*"([^"]*)"`, 2)

	// The numeric block of the exe resources.
	data, _ := os.ReadFile(repoFile("build/windows/versioninfo.json"))
	m := regexp.MustCompile(`"Major":\s*(\d+), "Minor":\s*(\d+), "Patch":\s*(\d+)`).FindAllStringSubmatch(string(data), -1)
	if len(m) != 2 {
		t.Fatalf("versioninfo.json: %d numeric version blocks, want 2", len(m))
	}
	for _, g := range m {
		if got := g[1] + "." + g[2] + "." + g[3]; got != want {
			t.Errorf("versioninfo.json numeric version %s, VERSION says %s", got, want)
		}
	}
}
