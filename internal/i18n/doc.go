// Package i18n looks up the texts produced on the Go side (errors, SSH prompts, dialog titles) in the
// language of the UI. The frontend picks the language and passes it with App.SetLanguage; a text is
// looked up at the moment a message is made.
//
// The texts themselves are not here: every package registers its own in a messages.go file (Register),
// English and Russian side by side, each key in exactly one package. internal/app/messages_test.go
// checks the whole program: no key twice, the same keys and format verbs in every language, no key
// used without a text and no text without a use.
package i18n
