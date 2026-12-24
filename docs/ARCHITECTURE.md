# Architecture

JumpoSSH is one process: a Go backend and a web interface shown in the system webview
([Wails v3](https://v3.wails.io/)). The backend owns everything that touches the network, the disk and the credential
store. The interface (Vue 3, TypeScript, xterm.js) draws and asks; it never sees a saved password.

This document says how the parts fit together and where a new feature goes. The user-facing behaviour is described in
the [README](../README.md); the rules for changes are in [CONTRIBUTING.md](../CONTRIBUTING.md).

## The two halves and the bridge

```mermaid
flowchart LR
  subgraph Frontend [frontend/src]
    C[components] --> S[composables]
    S --> M[models, lib]
    S --> A[api.ts]
  end
  subgraph Backend [internal]
    APP[app.App and the embedded API services]
    APP --> CAT[catalog]
    APP --> SES[session]
    APP --> SFT[sftpx]
    APP --> UPD[updater]
    SES --> CHN[sshchain]
    CAT --> SEC[secrets]
  end
  A -- "call: App.<Method>" --> APP
  APP -- "events: term:data, prompt, ..." --> A
```

There are two directions and nothing else:

- **Calls.** The frontend calls a method of the Go type `App` by name (`jumpossh/internal/app.App.<Method>`). Every
  exported method of `*App` is callable, including the methods of the services `App` embeds. On the TypeScript side
  `frontend/src/api.ts` is the only module that makes these calls: the interface `AppBinding` lists the Go methods and
  `api` wraps them with types from `types.ts`.
- **Events.** Go sends named events with a payload (`desktop.Link.Emit`); `api.ts` declares them in `AppEvents` and
  hands them out with `onEvent`. Terminal output, session state, questions to the user and transfer progress travel
  this way.

`internal/app/contract_test.go` compares both lists with the Go code, so a method or an event cannot exist on one side
only.

## Go packages

All application code is under `internal/`. Each package has a `doc.go` that says what it is for.

| Package | What it does |
| --- | --- |
| `app` | The application: builds the window, wires the packages together, is the API the frontend calls |
| `app/desktop` | The window system as an interface (`Host`): windows, dialogs, events |
| `app/monitorapi`, `app/sftpapi`, `app/snippetapi`, `app/tunnelapi`, `app/updateapi`, `app/windowapi` | Parts of the API in packages of their own, embedded into `App` |
| `catalog` | The saved list (`servers.json`): servers, groups, routes, settings; passwords go to `secrets` |
| `secrets` | The credential store of the operating system |
| `session` | Terminal sessions: connect, shell, output with flow control, questions to the user |
| `sshchain` | SSH through a chain of jump hosts: host keys, authentication, keepalive, shared jump connections |
| `sftpx` | SFTP over the connection of a session: listing, transfers, editing a remote file locally |
| `monitor` | The load of connected servers (CPU, memory, disks): one short command per measurement, asked for by the page |
| `tunnel` | Port forwarding over the connections of sessions: local, remote, SOCKS5; one tunnel per server and rule |
| `transfer` | The export file of the server list (optionally encrypted). Not file transfers: those are `sftpx` |
| `sshconfig` | Import of `~/.ssh/config` |
| `config` | The text list files of the first versions, and the validation of a host, login and port |
| `updater` | Self-update: manifest, signature, download, replacing the executable |
| `i18n` | Lookup of the texts made in Go. English and Russian are in the `messages.go` of each package, the other languages in `lang_<language>.go` here |
| `sshtest` | An SSH server for tests (and for `tools/testsshd`); the program does not link it |

The dependencies between them (a test keeps this list equal to the imports in the code):

<!-- packages:start -->
```text
app            -> app/desktop, app/monitorapi, app/sftpapi, app/snippetapi, app/tunnelapi, app/updateapi, app/windowapi, catalog, config, i18n, monitor, secrets, session, sftpx, sshchain, sshconfig, transfer, tunnel
app/desktop    -> -
app/monitorapi -> monitor
app/sftpapi    -> app/desktop, i18n, sftpx
app/snippetapi -> catalog
app/tunnelapi  -> catalog, tunnel
app/updateapi  -> app/desktop, i18n, updater
app/windowapi  -> app/desktop, catalog, i18n
catalog        -> config, i18n, secrets, transfer
config         -> i18n
i18n           -> -
monitor        -> -
secrets        -> -
session        -> i18n, sshchain
sftpx          -> i18n
sshchain       -> config, i18n
sshconfig      -> config, transfer
sshtest        -> -
transfer       -> config
tunnel         -> i18n
updater        -> i18n
```
<!-- packages:end -->

What follows from it and must stay so:

- Dependencies point down. `sshchain`, `sftpx`, `updater`, `secrets` know nothing about the saved list, the window or
  each other; `session` knows `sshchain` only. They can be tested and reused alone.
- Only `app` knows all of them, and only `app` knows the GUI framework (`run.go`, plus the handler of dropped files).
  Everything else that needs a window, a dialog or an event uses `desktop.Host` through a `desktop.Link`, which is why
  the tests run without a window.
- A package never imports `app` or one of its API packages.

## The frontend API (`internal/app`)

`App` is one type because the framework binds one service and the frontend addresses it by one name. To keep it from
growing into one large package, an area with few ties to the rest is a `Service` in a package of its own:

```go
type App struct {
    *sftpAPI   // internal/app/sftpapi.Service
    *snippetAPI // internal/app/snippetapi.Service
    *monitorAPI // internal/app/monitorapi.Service
    *tunnelAPI // internal/app/tunnelapi.Service
    *updateAPI // internal/app/updateapi.Service
    *windowAPI // internal/app/windowapi.Service
    // the saved list, sessions, quick connect, open requests: methods of App itself
}
```

The methods of an embedded service are promoted, so the frontend calls `App.SftpList` as before. A service gets what
it needs in its constructor (`desktop.Link`, the package that does the work, small functions or interfaces instead of
`*App`). Every exported method of a service is part of the API; helpers are functions or unexported methods.

## Data flow

**Connecting.** A click on a server ends in `api.connect(sid, serverId, rows, cols, auto)`. `App.Connect` loads the
list from `catalog`, finds the server and its route, turns them into `sshchain.Hop` values (the passwords come from the
credential store here and go no further than `sshchain`) and gives them to `session.Manager`. The manager dials the
chain with `sshchain.Dial` and opens the shell. From then on the session talks through events: `term:state`
(connecting, connected, failed, lost, closed), `term:data` (output in batches; the frontend acknowledges what it has
drawn with `App.Ack`, and Go stops reading when the page falls behind) and `prompt` (a password, a code or a host key
question, answered with `App.AnswerPrompt`). Keys typed in the terminal go back with `App.Write`, a new size with
`App.Resize`.

**Files.** The file panel calls `App.SftpList`, `App.SftpDownload` and so on (`sftpapi.Service`). The service asks
`sftpx.Hub` for the SFTP client of the session; the hub opens it on the SSH connection the terminal already has (it gets
the `ssh.Client` from `session.Manager`), so there is no second login. Transfers run in the hub and report with
`sftp:progress`.

**The saved list.** `App.Servers` returns an overview without passwords (a server only says `hasPassword`). The editor
reads and saves the whole configuration through `catalog`, which writes `servers.json` and moves passwords to
`secrets`. Import and export pass through `transfer.Bundle`: `transfer` reads and writes the export file, `sshconfig`
builds a bundle from `~/.ssh/config`.

## Frontend (`frontend/src`)

| Folder | Content | May import |
| --- | --- | --- |
| `components/<feature>/` | Vue components grouped by feature (`sidebar`, `tabs`, `terminal`, `sftp`, `editor`, `dialogs`, `settings`, `help`, `window`; shared pieces in `ui`) | everything below |
| `composables/` | State and behaviour. Most are singletons: `useSessions()` returns the same tabs to every caller. Parts of a large one live in a subfolder (`composables/sessions/`, `composables/sftp/`) | `models`, `lib`, `terminal`, `api.ts`, `i18n` |
| `models/` | Pure logic and data shapes: no shared state, no bridge to Go. This is where most unit tests are | `types.ts`, `lib`, other models (from anywhere else: types only) |
| `terminal/` | The xterm.js setup, links, the input queue | `models`, `lib`, the settings and hotkey composables |
| `lib/` | The bridge to the framework (`shell.ts`), storage, clipboard, small helpers | nothing of the above |
| `i18n/` | The texts: `locales/` (one file per language, English is the schema) and `help/` | `models` (the shape of the help) |
| `api.ts`, `types.ts` | The typed bridge to Go and the shapes that cross it | `lib/shell.ts` |

A component draws and routes input; when it starts to hold logic, the logic moves to a composable or a model. A large
component is split along what the user sees (`SftpPanel` is a toolbar, a file list and a status bar), and its parts
share the state of the panel with `provide` / `inject` instead of long chains of props.

Tests sit next to the code (`*.test.ts`) and mock `api.ts`; nothing in the tests talks to Go.

## Where a new feature goes

1. **The work** goes into a package under `internal/` that knows nothing about the window: `internal/tunnel` for port
   forwarding is an example. If it needs the
   SSH connection of a session, it asks for an `ssh.Client` the way `sftpx.Hub` does, not for the session itself.
2. **The API** is a `Service` in `internal/app/<name>api`, embedded into `App` and built in `newApp`. A feature that
   only adds one or two methods to an existing area extends that area instead.
3. **The bridge**: add the methods to `AppBinding` and `api` in `api.ts`, the events to `AppEvents`, the shapes to
   `types.ts`. The contract test tells what is missing.
4. **The interface**: a folder in `components/`, a composable of its own (not more code in `useSessions.ts` or
   `useServers.ts`), pure parts in `models/`.
5. **Texts**: Go texts in the `messages.go` of the package and the `internal/i18n/lang_*.go`, interface texts in every file of `i18n/locales/` (see [TRANSLATING.md](TRANSLATING.md)).
6. **Saved data** belongs to `catalog` (it is included in import and export there) unless it has nothing to do with
   the server list. Secrets go to `secrets`, never into a file next to the list.
7. **Docs**: README (both languages), the built-in help, the changelog.

A feature that lives entirely in the window (broadcast input, colours of a host, the appearance of the terminal) needs
only steps 4, 5 and 7, plus step 6 if something is saved.

## Checks

| What | Where |
| --- | --- |
| Go methods and events match `api.ts` | `internal/app/contract_test.go` |
| Every embedded API service is built | `internal/app/contract_test.go` |
| The package list above matches the imports | `internal/app/architecture_test.go` |
| Go texts: one place per key, the same keys and verbs in every language, none unused | `internal/app/messages_test.go` |
| Interface texts: the same keys in every language | the compiler (`i18n/schema.ts`) and `i18n/messages.test.ts` |
| Names, labels and keyboard access in every component, contrast in every theme | `styles/a11y.test.ts` |
| The whole path from the API to an SSH server: chains, reconnect, host keys, passwords | `internal/app/e2e_test.go` with `internal/sshtest` |
| The `ssh_config` import ends and produces only what the list accepts | `internal/sshconfig/fuzz_test.go` |
| Tests use temporary folders and an in-memory credential store | `JUMPOSSH_DIR`, `JUMPOSSH_NO_KEYRING=1`, `JUMPOSSH_KNOWN_HOSTS` |
