# Contributing to JumpoSSH

Thanks for taking the time to help. Bug reports, ideas, translations and pull requests are all welcome.

## Reporting bugs and asking for features

- Search the [existing issues](https://github.com/Nergous/JumpoSSH/issues) first.
- Use the issue forms: they ask for the version, the operating system and the steps to reproduce.
- **Never paste passwords, private keys or real host names** into an issue. The *Copy diagnostics* button of a failed
  connection produces a report without secrets, but read it before you post it.
- Security problems go through [SECURITY.md](SECURITY.md), not through public issues.

## Setting up

You need Go (the version in `go.mod`) and Node.js 20.19+ or 22.12+. On Linux also `gcc`, `pkg-config`,
`libgtk-3-dev` and `libwebkit2gtk-4.1-dev`; on Windows the WebView2 Runtime.

```
git clone https://github.com/Nergous/JumpoSSH.git
cd JumpoSSH
cd frontend && npm ci && npm run build && cd ..     # the Go build embeds frontend/dist
go build -tags production ./cmd/jumpossh
```

The README ([Building from source](README.md#building-from-source) and [Development](README.md#development)) has the
details, the project layout and the installers. [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) explains how the packages and
the frontend fit together and where a new feature goes: read it before adding one.

## Checks that must pass

```
gofmt -l .                                   # prints nothing
go vet -tags production ./...
go test -race ./...
cd frontend && npm run typecheck && npm test
```

CI runs the same checks plus `golangci-lint`, `govulncheck` and a short fuzzing run.

What the tests cover, besides the unit tests of each package:

- **End to end** (`internal/app/e2e_test.go`): the API the frontend calls, the real SSH code and SSH servers on
  local ports (`internal/sshtest`). Jump chains, shared jump connections, reconnect, host key questions, password
  and key logins. A change in how connections are made, asked about or reported gets a test here.
- **Security regressions** live in the same file and in the `hardening_test.go` / `safety_test.go` files: a changed
  host key is never accepted without the user, a saved password is sent once per attempt, no password reaches the
  frontend, an event or the diagnostics. Do not weaken these tests to make a change pass.
- **Fuzzing** (`internal/sshconfig/fuzz_test.go`): the `ssh_config` import must end, must not crash and must produce
  only what the saved list accepts. Run a target with
  `go test ./internal/sshconfig -run '^$' -fuzz FuzzParse -fuzztime 1m`; commit the input of a failure
  (`testdata/fuzz/...`) together with the fix.

### Tests must not touch your data

Tests never use the real settings, the real credential store or your real `known_hosts`. Keep it that way: use
`t.TempDir()`, an in-memory secret store and the environment variables `JUMPOSSH_NO_KEYRING=1`, `JUMPOSSH_DIR` and
`JUMPOSSH_KNOWN_HOSTS` (see the README). A test that needs an SSH server starts one with `internal/sshtest`
(a manual test: `go run ./tools/testsshd`), never a real machine. A saved login of such a test names its
authentication mode (`password` or `key` with a key file of the test): `auto` would offer your agent and `~/.ssh` keys
to the test server.

## Code guidelines

- **English only** in code, comments, commit messages, documentation and user-facing keys. Interface texts exist in
  English and Russian; see below.
- Keep changes focused. Fix one thing per pull request, and add a test that fails without the fix.
- Go: standard `gofmt` formatting, errors wrapped with context, no `panic` for expected failures, contexts passed
  down. Every method exposed to the frontend is declared in `frontend/src/api.ts`; `internal/app/contract_test.go`
  fails when the two drift apart.
- Frontend: Vue 3 `<script setup>` with TypeScript, logic in `composables/` and plain modules in `models/` so it can
  be unit-tested without mounting components. Components are grouped by feature under `components/`; shared helpers
  live in `lib/`.
- Do not add a dependency for something small. New dependencies need a reason in the pull request.
- Secrets never go to logs, error messages, the clipboard or the diagnostics report.

## Translations

Frontend texts live in `frontend/src/i18n/messages`: one file per part of the interface, with every language side by
side (`defineMessages`). English is the schema: a key that another language lacks or adds does not compile, and
`messages.test.ts` checks every file, so a new file needs no test of its own, only a line in `messages/index.ts`. Texts produced by Go live in the `messages.go`
file of the package that uses them, each key in one place (`internal/i18n` is only the lookup; a test in
`internal/app` checks the whole set). To add a language, follow the "Languages" section of the README.

## Commits and pull requests

- Write the subject in the imperative mood, up to about 70 characters (`Fix host key prompt on a second hop`), and
  explain the *why* in the body when it is not obvious.
- Describe how you tested the change. For interface changes attach a screenshot.
- Update `README.md`, `README.ru.md`, the built-in help (`frontend/src/i18n/help/`) and `CHANGELOG.md` when
  behaviour visible to users changes.
- By contributing you agree that your work is released under the [MIT License](LICENSE).

## Releases (maintainers)

1. Edit `VERSION`, run `installer\sync-version.ps1`, update `CHANGELOG.md`.
2. Commit, then push a tag `vX.Y.Z`. The `release` workflow builds the installers and packages and creates a draft
   GitHub release for review.
3. Publish `latest.json` (see *Updates* in the README) after signing it with the private update key, which never
   leaves the maintainer's machine.
