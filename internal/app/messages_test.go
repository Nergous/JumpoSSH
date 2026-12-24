package app

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"jumpossh/internal/i18n"
)

// The texts made in Go are registered by the packages that use them (their messages.go files). This
// package links all of them, so the whole set is checked here: one place per key, the same keys and
// format verbs in every language, and no drift between the texts and the code.

func TestNoMessageKeyIsRegisteredTwice(t *testing.T) {
	if d := i18n.Duplicates(); len(d) > 0 {
		sort.Strings(d)
		t.Errorf("keys registered by more than one messages.go (a text must live in one place): %v", d)
	}
}

func TestEveryLanguageHasTheSameMessages(t *testing.T) {
	en := i18n.Messages(i18n.EN)
	if len(en) < 50 {
		t.Fatalf("only %d texts are registered: the packages with messages are not linked", len(en))
	}
	// Both languages must take the same arguments, otherwise one of them would print %!d(MISSING).
	// An explicit index (%[2]s) lets a translation reorder them.
	verbs := func(s string) string {
		var out []string
		for _, m := range regexp.MustCompile(`%(?:\[\d+\])?[a-zA-Z%]`).FindAllString(s, -1) {
			if m != "%%" {
				out = append(out, m[len(m)-1:])
			}
		}
		sort.Strings(out)
		return strings.Join(out, "")
	}
	for _, lang := range i18n.Languages() {
		if lang == i18n.EN {
			continue
		}
		other := i18n.Messages(lang)
		for key, text := range en {
			tr, ok := other[key]
			if !ok {
				t.Errorf("%s: %q is missing", lang, key)
				continue
			}
			if got, want := verbs(tr), verbs(text); got != want {
				t.Errorf("%s: %q takes the verbs %q, the English text %q", lang, key, got, want)
			}
		}
		for key := range other {
			if _, ok := en[key]; !ok {
				t.Errorf("%s: %q has no English text", lang, key)
			}
		}
	}
}

func TestMessagesMatchTheCode(t *testing.T) {
	registered := i18n.Messages(i18n.EN)
	inFiles := map[string]bool{} // keys written in a messages.go
	inCode := map[string]bool{}  // string literals of the other files
	asked := map[string]string{} // keys given to i18n.T directly -> a file that does
	key := regexp.MustCompile(`"([a-z]+\.[a-z0-9_]+)"`)
	call := regexp.MustCompile(`i18n\.T\("([^"]+)"`)
	entry := regexp.MustCompile(`(?m)^\s+"([a-z]+\.[a-z0-9_]+)":`)
	err := filepath.WalkDir(repoFile("internal"), func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		src := string(b)
		if filepath.Base(p) == "messages.go" {
			for _, m := range entry.FindAllStringSubmatch(src, -1) {
				inFiles[m[1]] = true
			}
			return nil
		}
		for _, m := range key.FindAllStringSubmatch(src, -1) {
			inCode[m[1]] = true
		}
		for _, m := range call.FindAllStringSubmatch(src, -1) {
			asked[m[1]] = filepath.Base(p)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for k, file := range asked {
		if _, ok := registered[k]; !ok {
			t.Errorf("%s asks for %q, which no messages.go registers", file, k)
		}
	}
	for k := range inFiles {
		if _, ok := registered[k]; !ok {
			t.Errorf("%q is written in a messages.go of a package this program does not link", k)
		}
	}
	for k := range registered {
		if !inCode[k] {
			t.Errorf("%q has a text but no code uses it", k)
		}
	}
}
