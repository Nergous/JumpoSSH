package i18n

import (
	"strings"
	"testing"
)

func TestCataloguesHaveSameKeys(t *testing.T) {
	for key := range catalogues[EN] {
		if _, ok := catalogues[RU][key]; !ok {
			t.Errorf("key %q is missing in ru", key)
		}
	}
	for key := range catalogues[RU] {
		if _, ok := catalogues[EN][key]; !ok {
			t.Errorf("key %q is missing in en", key)
		}
	}
}

// Both languages must take the same format verbs, otherwise one of them would print %!d(MISSING).
func TestFormatVerbsMatch(t *testing.T) {
	verbs := func(s string) string {
		var out []byte
		for i := 0; i+1 < len(s); i++ {
			if s[i] == '%' {
				out = append(out, s[i+1])
				i++
			}
		}
		return string(out)
	}
	for key, en := range catalogues[EN] {
		if got, want := verbs(catalogues[RU][key]), verbs(en); got != want {
			t.Errorf("%s: ru verbs %q, en verbs %q", key, got, want)
		}
	}
}

func TestSetAndFallback(t *testing.T) {
	defer Set(EN)
	Set(RU)
	if got := T("app.ended"); got != "Сеанс завершён" {
		t.Errorf("ru: %q", got)
	}
	Set("xx") // unsupported: ignored
	if Current() != RU {
		t.Errorf("unsupported language changed the selection to %q", Current())
	}
	Set(EN)
	if got := T("app.exit_code", 3); !strings.Contains(got, "3") {
		t.Errorf("args not applied: %q", got)
	}
	if got := T("no.such.key"); got != "no.such.key" {
		t.Errorf("missing key: %q", got)
	}
}
