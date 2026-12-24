package app

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// docs/ARCHITECTURE.md lists the packages under internal/ with what each of them imports. The list is
// what the document reasons from ("dependencies point down"), so it must be the truth: this test reads the
// imports from the code and compares.
func TestArchitectureDocListsTheRealImports(t *testing.T) {
	const prefix = "jumpossh/internal/"
	root := repoFile("internal")
	real := map[string]map[string]bool{}
	err := filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
			return err
		}
		rel, err := filepath.Rel(root, filepath.Dir(p))
		if err != nil {
			return err
		}
		pkg := filepath.ToSlash(rel)
		if real[pkg] == nil {
			real[pkg] = map[string]bool{}
		}
		f, err := parser.ParseFile(token.NewFileSet(), p, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, imp := range f.Imports {
			path, err := strconv.Unquote(imp.Path.Value)
			if err != nil {
				return err
			}
			if strings.HasPrefix(path, prefix) {
				real[pkg][strings.TrimPrefix(path, prefix)] = true
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	doc, err := os.ReadFile(repoFile("docs/ARCHITECTURE.md"))
	if err != nil {
		t.Fatal(err)
	}
	_, block, ok := strings.Cut(string(doc), "<!-- packages:start -->")
	if ok {
		block, _, ok = strings.Cut(block, "<!-- packages:end -->")
	}
	if !ok {
		t.Fatal("docs/ARCHITECTURE.md has no packages:start / packages:end block")
	}
	listed := map[string]string{}
	for _, line := range strings.Split(block, "\n") {
		name, deps, found := strings.Cut(line, "->")
		if !found {
			continue
		}
		var list []string
		for _, d := range strings.Split(deps, ",") {
			if d = strings.TrimSpace(d); d != "" && d != "-" {
				list = append(list, d)
			}
		}
		sort.Strings(list)
		listed[strings.TrimSpace(name)] = strings.Join(list, ", ")
	}

	for pkg, imports := range real {
		var list []string
		for imp := range imports {
			list = append(list, imp)
		}
		sort.Strings(list)
		want := strings.Join(list, ", ")
		got, ok := listed[pkg]
		switch {
		case !ok:
			t.Errorf("package %s is not in docs/ARCHITECTURE.md (it imports: %s)", pkg, want)
		case got != want:
			t.Errorf("package %s: the document says it imports [%s], the code imports [%s]", pkg, got, want)
		}
	}
	for pkg := range listed {
		if _, ok := real[pkg]; !ok {
			t.Errorf("docs/ARCHITECTURE.md lists the package %s, which does not exist", pkg)
		}
	}
}
