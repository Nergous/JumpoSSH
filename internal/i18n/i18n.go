// Package i18n looks up the texts produced on the Go side (errors, SSH prompts, dialog titles) in the
// language of the UI. The frontend picks the language and passes it with App.SetLanguage; a text is
// looked up at the moment a message is made.
//
// The texts themselves are not here: every package registers its own in a messages.go file (Register),
// English and Russian side by side, each key in exactly one package. internal/app/messages_test.go
// checks the whole program: no key twice, the same keys and format verbs in every language, no key
// used without a text and no text without a use.
package i18n

import (
	"fmt"
	"sync/atomic"
)

const (
	EN = "en"
	RU = "ru"
)

var current atomic.Value // string

func init() { current.Store(EN) }

// Supported reports whether lang has a catalogue.
func Supported(lang string) bool {
	_, ok := catalogues[lang]
	return ok
}

// Set selects the language of messages created from now on; unknown values are ignored.
func Set(lang string) {
	if Supported(lang) {
		current.Store(lang)
	}
}

// Current returns the selected language code.
func Current() string { return current.Load().(string) }

// T returns the message for key in the current language (English when missing there,
// the key itself when missing everywhere), formatted with fmt.Sprintf when args are given.
func T(key string, args ...any) string {
	msg, ok := catalogues[Current()][key]
	if !ok {
		if msg, ok = catalogues[EN][key]; !ok {
			return key
		}
	}
	if len(args) == 0 {
		return msg
	}
	return fmt.Sprintf(msg, args...)
}

// Register adds messages to the catalogue of lang. A package calls it from init() in its messages.go,
// so that every text lives next to the code that uses it and in one place only. A key that is
// registered twice keeps its first text and is reported by Duplicates (a test fails on it).
func Register(lang string, msgs map[string]string) {
	cat, ok := catalogues[lang]
	if !ok {
		return
	}
	for k, v := range msgs {
		if _, exists := cat[k]; exists {
			duplicates = append(duplicates, lang+":"+k)
			continue
		}
		cat[k] = v
	}
}

// Languages lists the language codes that have a catalogue.
func Languages() []string { return []string{EN, RU} }

// Messages returns a copy of the catalogue of lang as it is now (what the linked packages registered).
func Messages(lang string) map[string]string {
	out := make(map[string]string, len(catalogues[lang]))
	for k, v := range catalogues[lang] {
		out[k] = v
	}
	return out
}

// Duplicates lists the keys ("lang:key") that were registered more than once.
func Duplicates() []string { return append([]string(nil), duplicates...) }

// The catalogues are filled by Register during package initialisation and only read afterwards.
var (
	catalogues = map[string]map[string]string{EN: {}, RU: {}}
	duplicates []string
)

// The one text that several packages share: the program's name in window titles.
func init() {
	Register(EN, map[string]string{"app.title": "JumpoSSH"})
	Register(RU, map[string]string{"app.title": "JumpoSSH"})
}
