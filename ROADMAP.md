# 🗺️ JumpoSSH Roadmap

Ideas and planned work for JumpoSSH. Items are proposals, not commitments: order and scope may change.

**Status legend:** 📝 idea · 🚧 in progress · ✅ done

## Contents

| # | Item | Area | Status |
| --- | --- | --- | --- |
| 1 | [Port forwarding](#1-port-forwarding-ssh-tunnels) | Connections | 📝 |
| 2 | [SFTP follows the terminal directory](#2-sftp-follows-the-terminals-current-directory) | SFTP / Terminal | 📝 |
| 3 | [Snippets and macros](#3-snippets-and-macros) | Terminal | 📝 |
| 4 | [Broadcast input](#4-broadcast-input) | Terminal | 📝 |
| 5 | [Server monitoring](#5-server-monitoring-in-the-sidebar) | Servers | 📝 |
| 6 | [Route tracing and latency](#6-route-tracing-and-latency) | Connections | 📝 |
| 7 | [Host color identity](#7-host-color-identity) | UX / Safety | 📝 |
| 8 | [Live connections map](#8-live-connections-map) | UX | 📝 |
| 9 | [Terminal appearance](#9-terminal-appearance-background-transparency-cursor) | Visual | 📝 |
| 10 | [Easter eggs and mini-game](#10-easter-eggs-sounds-and-a-reconnect-mini-game) | Fun | 📝 |
| 11 | [Tests and CI](#11-tests-and-ci) | Quality | 📝 |
| 12 | [Accessibility and i18n](#12-accessibility-and-i18n) | Quality | 📝 |
| 13 | [Refactoring](#13-refactoring-frontend-and-backend) | Architecture | 📝 |

---

## Features

### 1. Port forwarding (SSH tunnels)

Forward network traffic through an SSH connection, reusing the existing jump-host routes.

| Mode | Meaning | Example |
| --- | --- | --- |
| Local (`-L`) | A local port forwards to a remote service | `localhost:5433` → `db.internal:5432` |
| Remote (`-R`) | A port on the server forwards to the local machine | `server:8080` → `localhost:3000` |
| Dynamic (`-D`) | A local SOCKS5 proxy that exits from the server | `localhost:1080` |

- A "Tunnels" tab in the server editor: type, local port, target host and port.
- Per-rule "start when connected" toggle and a status indicator for active tunnels.
- Tunnels use the same route (jump chain) as the terminal; `ssh.Client.Dial` + `net.Listen` for `-L`.
- Rules are saved per server and included in import / export.

### 2. SFTP follows the terminal's current directory

Keep the SFTP panel in sync with the working directory of the terminal in the same session.

- The shell reports its directory with the **OSC 7** escape sequence; an xterm.js handler
  (`parser.registerOscHandler(7, ...)`) passes the path to the SFTP panel.
- A "Follow terminal" toggle on the SFTP panel, a hotkey and a "Copy terminal path" button.
- "Open in terminal" in the folder context menu sends `cd '<path>'` (properly quoted) to the session.
- Optional shell integration helper: a snippet for bash (`PROMPT_COMMAND`) and zsh (`precmd`) to copy or install;
  without it the feature stays inactive.
- The path from OSC 7 is untrusted input: parse as a URL, percent-decode, strip control characters.
- Needs `allow-passthrough` inside tmux. Mostly frontend work: SFTP already uses the same connection.

### 3. Snippets and macros

Saved commands that can be sent to a terminal in one action. Two stages.

**Stage 1: snippets**

- A library of named commands with tags; optionally bound to a server or group.
- Variables: `{{service}}` asks for a value before sending; built-in `{{host}}`, `{{user}}`, `{{date}}`.
- Send immediately (with Enter) or only paste into the prompt for review.
- Run from a list, a hotkey or the context menu; included in import / export.
- Optional: send to several panes or servers of a group, always with a confirmation.

**Stage 2: macros**

- A sequence of steps: send text, wait N seconds, wait for a text in the output (`expect`), stop on error.
- A "Record" button that captures what the user types.

> **Risks:** destructive commands need confirmation and preview; never store passwords in snippets (secrets come
> from the system credential store); `expect` macros are fragile because prompts differ between servers.

### 4. Broadcast input

Type once and send the input to several panes of a tab at the same time (like tmux `synchronize-panes`).

- A toggle on the tab and a hotkey; optionally choose which panes take part.
- Clear indication: a colored border and a badge on every receiving pane, plus a banner on the tab.
- Works with the existing split panes (up to 4 per tab); disconnected panes are skipped.
- Safety: broadcast turns off when the tab loses focus or a pane closes (configurable); confirmation for
  multi-line pastes.
- Pairs well with snippets: send a snippet to all selected panes.

### 5. Server monitoring in the sidebar

Light resource monitoring of connected servers.

- Poll CPU load, RAM, disk usage and uptime over the existing connection every N seconds (a separate exec
  channel, e.g. reading `/proc` on Linux).
- Sparklines and usage bars next to the server in the list; a detailed popup on click.
- Only for servers with an open connection; configurable interval and an off switch per server.
- Must not disturb the terminal session; stop polling when the window is hidden.
- Linux first; unsupported systems show nothing instead of errors.

### 6. Route tracing and latency

A visual view of the jump chain with the state of each hop.

- A graph of the route (client → hop 1 → hop 2 → target) with latency per hop and connection state.
- Shown in the failure help strip: the failing hop is highlighted together with the reason.
- Latency is measured over existing connections (a lightweight keepalive round-trip), not with extra logins.
- Included in "Copy diagnostics" as text, without secrets.

---

## UX and visuals

### 7. Host color identity

Tell servers apart at a glance and avoid running commands on the wrong one.

- A color per server, group or tag (e.g. red for prod), applied to the tab, a pane border and optionally a terminal
  theme tint.
- Optional "production" flag: a permanent colored banner and extra confirmation for risky actions (closing a tab,
  broadcast input).
- Colors are included in import / export and checked for contrast in all themes.

### 8. Live connections map

An animated overview of all active connections.

- Nodes for the client, jump hosts and target servers; lines between hops with a moving "traffic" effect on
  active links.
- Shared jump connections appear as one node used by several panes.
- Click a node to focus its tab or pane; broken links are highlighted.
- Can reuse the data of route tracing; respects reduced motion (static view).

### 9. Terminal appearance: background, transparency, cursor

- Background image with adjustable dim and blur so the text stays readable.
- Window transparency (acrylic / mica on Windows where available, a safe fallback elsewhere).
- Cursor effects: smooth movement between cells, optional glow or trail; each effect can be turned off.
- Settings per terminal theme; must not slow rendering (check with WebGL on and off) and must respect reduced
  motion.

### 10. Easter eggs, sounds and a reconnect mini-game

Small fun touches; all optional and switchable in Settings.

- A short mini-game on the reconnect / waiting screen, paused when the connection returns.
- Connection sound (optionally a different one for errors); volume control and mute, off by default.
- Confetti or a small animation on the first successful connection after a series of failures.
- Hidden easter eggs (a secret hotkey or command) in the help or about dialog.
- None of this may block the UI or hide real error messages.

---

## Quality

### 11. Tests and CI

Raise confidence in the connection and security logic.

- End-to-end tests against a mock SSH server built on `golang.org/x/crypto/ssh` (jump chains, reconnect, host key
  flows).
- Fuzz tests for the `~/.ssh/config` parser (`internal/sshconfig`).
- Security regression tests: a changed host key is never accepted silently, wrong passwords are never retried,
  diagnostics contain no secrets.
- Tests must use temporary data folders and a fake credential store, never real user data.

### 12. Accessibility and i18n

Make the interface usable with a keyboard and a screen reader, and easier to translate.

- Audit dialogs, menus, lists and the tab bar: roles, labels, focus order, focus trapping, visible focus.
- Check contrast in all color themes; keep respecting reduced motion.
- Move translations into separate files with a short contributor guide and a check that every key exists in every
  language.
- Add more UI languages beyond English and Russian.

### 13. Refactoring (frontend and backend)

Clean up the project structure before the new features land. Behavior must not change; every step is verified by the
existing tests, and changes go in small, separately reviewable steps.

**Documentation**

- `docs/ARCHITECTURE.md`: package graph, data flow (UI → Wails API → `catalog` / `sshchain` / `sftpx`), where new
  features belong.
- A short `doc.go` per Go package; clarify the boundary between `internal/transfer` and `internal/sftpx`.

**Backend (Go)**

- Split `internal/app` (`config_api.go`, `sftp_api.go`, `window_api.go` …) into smaller services or subfolders so
  that tunnels, snippets and monitoring do not grow it into one large package.
- Split the largest files: `sftpx/transfer.go` (queue and workers), `sshconfig/sshconfig.go` (parser and
  converter), `session/session.go`.
- Review the `messages.go` files in the packages against `internal/i18n`: a single source for translated texts.
- Prepare places for new packages in the same style (`internal/tunnel`, `internal/snippets`, `internal/monitor`).

**Frontend (Vue / TypeScript)**

- Group `components/` (47 files) by feature: `sftp/`, `editor/`, `dialogs/`, `sidebar/` …, or move to
  `features/<name>/{components,composables,model}`.
- Tidy the flat `src/` root (~50 files): `models/`, `lib/` (utils, platform, storage, shell, clipboard),
  `terminal/`.
- Split large components (`SftpPanel.vue`, `AppSidebar.vue`) and keep `useSessions.ts` from becoming a catch-all:
  new features get their own composables.
- Make translations easier to extend: a shared key schema instead of copying `en.*` / `ru.*` file pairs.

**Rules for the work**

- Moves and renames first (no logic changes), then splits, then cleanups, each in its own commit.
- Run tests only against temporary data and a fake credential store (see "Tests and CI").
- Do the structural refactoring before large new features to avoid merge conflicts.
