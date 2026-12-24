package i18n

import (
	"strings"
	"testing"
)

// The texts of the program are checked as a whole in internal/app/messages_test.go; here only the
// mechanism, with keys of its own.
func TestSetAndFallback(t *testing.T) {
	Register(EN, map[string]string{"test.hello": "hello %d", "test.only_en": "english"})
	Register(RU, map[string]string{"test.hello": "привет %d"})
	defer Set(EN)
	Set(RU)
	if got := T("test.hello", 3); got != "привет 3" {
		t.Errorf("ru: %q", got)
	}
	if got := T("test.only_en"); got != "english" {
		t.Errorf("a text missing in the language must fall back to English: %q", got)
	}
	Set("xx") // unsupported: ignored
	if Current() != RU {
		t.Errorf("unsupported language changed the selection to %q", Current())
	}
	Set(EN)
	if got := T("test.hello", 3); !strings.Contains(got, "3") {
		t.Errorf("args not applied: %q", got)
	}
	if got := T("no.such.key"); got != "no.such.key" {
		t.Errorf("missing key: %q", got)
	}
}

func TestRegisterKeepsTheFirstTextAndReportsTheSecond(t *testing.T) {
	Register(EN, map[string]string{"test.twice": "first"})
	Register(EN, map[string]string{"test.twice": "second"})
	if got := Messages(EN)["test.twice"]; got != "first" {
		t.Errorf("got %q", got)
	}
	found := false
	for _, d := range Duplicates() {
		found = found || d == "en:test.twice"
	}
	if !found {
		t.Errorf("the second registration is not reported: %v", Duplicates())
	}
	Register("xx", map[string]string{"test.nowhere": "x"}) // an unknown language is ignored
	if len(Messages("xx")) != 0 {
		t.Error("a catalogue appeared for an unknown language")
	}
}
