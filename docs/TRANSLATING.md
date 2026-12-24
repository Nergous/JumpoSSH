# Translating JumpoSSH

The interface speaks English, Russian, German and Spanish. English is the source: every other language has the same keys.

## Where the texts are

| What | Where |
| --- | --- |
| The interface | `frontend/src/i18n/locales/<language>.ts`, one file per language |
| Errors, SSH questions, file dialogs (made in Go) | English and Russian: `messages.go` of the package that uses them. Other languages: `internal/i18n/lang_<language>.go`, one file per language |
| The built-in help | `frontend/src/i18n/help/<language>.ts`. Optional: a language without it shows the English help and says so |

## Improving a translation

Change the text and run the checks below. Keep the key and everything in braces.

- `{name}` in the interface is replaced by a value. A translation has the same placeholders as the English text, in any order.
- `{ } @ | $` are special characters in the interface texts. Outside of a placeholder they are not allowed.
- `%s`, `%d`, `%v`, `%q` in the Go texts are values too: the same ones in the same order. When the grammar needs another
  order, number them: `%[2]s ... %[1]s`.
- Numbers are written so that no plural form is needed: `Sessions: {n}`, not `{n} sessions`.
- Buttons are short. The narrow places are the tab bar, the server list (300 pixels) and the reconnect notice.
- Names of keys follow the keyboards of the country (`Strg` in German); combinations shown by the program itself stay in English.

## Adding a language

1. `frontend/src/i18n/schema.ts`: add the code to `LANGS`.
2. Copy `locales/en.ts` to `locales/<language>.ts`, declare it as `Messages` like the others, translate it, and add it to
   `locales/index.ts`. The compiler lists every key that is missing or misspelled.
3. `frontend/src/i18n/index.ts`: add the language to `LANGUAGES` under its own name.
4. `internal/i18n/i18n.go`: add the constant, the entry in `Languages` and in `catalogues`; then `lang_<language>.go` with
   all Go texts.
5. If you like, `help/<language>.ts` with the same sections as the English help, listed in `help/index.ts`.
6. Add the language to the lists in both READMEs and to `CHANGELOG.md`.

## Checks

```
cd frontend && npm run typecheck && npm test
go test ./internal/app/ ./internal/i18n/
```

They fail when a language lacks a key or has one too many, when placeholders or verbs differ from the English text, when a
special character is outside of a placeholder, and when a Go text is not used by any code.
