# JumpoSSH

[English](README.md) · [Русский](README.ru.md)

[![CI](https://github.com/Nergous/JumpoSSH/actions/workflows/ci.yml/badge.svg)](https://github.com/Nergous/JumpoSSH/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/Nergous/JumpoSSH?include_prereleases&sort=semver)](https://github.com/Nergous/JumpoSSH/releases)
[![License: MIT](https://img.shields.io/github/license/Nergous/JumpoSSH)](LICENSE)
![Platforms: Windows, Linux](https://img.shields.io/badge/platforms-Windows%20%7C%20Linux-blue)

A desktop SSH client for Windows and Linux built around **jump hosts**. Pick a server from a list and get a terminal
tab; the connection goes through a named chain of intermediate servers with saved passwords filled in for you. The SSH
client is built in (`golang.org/x/crypto/ssh`, no `ssh.exe` needed), the terminal is [xterm.js](https://xtermjs.org/),
and the application is a [Wails v3](https://v3.wails.io/) app (Go backend, Vue 3 + TypeScript frontend).

![JumpoSSH: the server list and a connected terminal](docs/screenshots/main.png)

## Contents

- [Features](#features)
- [Screenshots](#screenshots)
- [Installation](#installation)
- [Using JumpoSSH](#using-jumpossh)
  - [Servers, groups, tags and favorites](#servers-groups-tags-and-favorites)
  - [Routes (jump hosts)](#routes-jump-hosts)
  - [Connecting](#connecting)
  - [Tabs and panes](#tabs-and-panes)
  - [Terminal](#terminal)
  - [SFTP file manager](#sftp-file-manager)
  - [Hotkeys](#hotkeys)
  - [Built-in help](#built-in-help)
- [Authentication and host keys](#authentication-and-host-keys)
- [Passwords and security](#passwords-and-security)
- [Backup, import and export](#backup-import-and-export)
- [Updates](#updates)
- [Single instance and links](#single-instance-and-links)
- [Where settings live](#where-settings-live)
- [Environment variables](#environment-variables)
- [Troubleshooting](#troubleshooting)
- [Building from source](#building-from-source)
- [Development](#development)
- [Languages](#languages)

## Features

- **Jump-host routes**: named chains of intermediate servers, assigned per server, per group or as the default;
  per-hop authentication (automatic, password only, key only) and key file.
- **Servers list** with groups, tags, favorites, instant search and full keyboard navigation.
- **Host colors and a production mark**: a color per server, group or tag on the tab and above the terminal, a permanent
  banner and a confirmation before closing for production servers.
- **Quick connect**: type `user@host:port` into the search box; recently used addresses are remembered.
- **Tabs and split panes** (up to 4 panes per tab); tabs and panes can be restored after a restart.
- **Your own look**: a picture behind the terminal, a gliding or glowing cursor and, on Windows 11, a see-through window, per color theme.
- **Small extras**, all optional: sounds (off by default), confetti after a hard-won connection, a mini-game while reconnecting.
- **Connections map**: every connection of all windows in one picture, with shared jump hosts and live traffic.
- **Route view**: the jump hosts on the way to a server, the latency of each leg, and the hop where a connection failed.
- **Server load** in the sidebar: CPU, memory, disks and uptime of connected Linux servers, read over the open connection.
- **Port forwarding**: local, remote and SOCKS5 tunnels through the same jump hosts, started with the connection or by a switch.
- **Snippets**: saved commands with variables, sent to one or several panes with a preview where it matters.
- **Broadcast input**: type once into several panes of a tab, with clear marks and safety questions.
- **Shared jump connections**: panes going through the same jump host log in to it once and share the connection.
- **Terminal** based on xterm.js: scrollback search, clickable links (Ctrl+click), Unicode 11 widths, optional
  WebGL rendering, adjustable font size, themes.
- **SFTP file manager** on the same connection: browse, upload and download files and folders (drag & drop too),
  rename, delete, create folders, a transfers manager with progress, cancel and retry, and **open a remote file in
  your editor** with automatic upload on every save.
- **Authentication**: ssh-agent (Windows OpenSSH agent, `SSH_AUTH_SOCK` on Linux), key files with a passphrase prompt,
  passwords, keyboard-interactive (OTP/MFA).
- **Host key verification** against the standard `~/.ssh/known_hosts` file with a confirmation dialog for new keys, and
  a guarded "replace the key" flow when a key changes.
- **Automatic reconnect** for dropped connections (never retries wrong passwords or changed host keys).
- **Failure help**: a strip under a failed pane names the failing hop and the reason, and "Copy diagnostics" produces
  a report without secrets.
- **Passwords** are kept in the system credential store (Windows Credential Manager, Secret Service on Linux).
- **Import / export** (optionally encrypted) and **import from `~/.ssh/config`** (`ProxyJump` becomes routes).
- **Signed automatic updates** (SHA-256 plus an ed25519-signed manifest).
- **Customizable hotkeys**, **built-in help**, four color themes plus a terminal theme, English and Russian UI.
- **Single instance** per user and `jumpossh://connect/<server>` links.

## Screenshots

| | |
| --- | --- |
| ![Two servers side by side in split panes (Nord theme)](docs/screenshots/split-panes.png) | ![The SFTP file manager next to the terminal, with a running download](docs/screenshots/file-manager.png) |
| **Split panes**: up to four connections in one tab. | **SFTP file manager**: drag and drop, queued transfers, edit in your own editor. |
| ![The route editor with a jump host](docs/screenshots/routes.png) | ![The server editor](docs/screenshots/editor.png) |
| **Routes**: named chains of jump hosts, assigned per server, group or globally. | **Server editor**: groups, tags, favorites, per-server login. |
| ![Settings: themes, language, terminal font](docs/screenshots/settings.png) | ![Hotkey settings](docs/screenshots/hotkeys.png) |
| **Settings**: five themes, English and Russian, terminal font and rendering. | **Hotkeys**: every action can be rebound, conflicts are detected. |
| ![The built-in help](docs/screenshots/help.png) | ![A changed host key is reported with a way to replace it](docs/screenshots/host-key-changed.png) |
| **Built-in help** (F1) describes every feature. | **Host keys**: a changed key is never accepted silently. |

The screenshots are produced by the real interface running against made-up demo data (hosts, files and terminal
output are invented); see [`tools/screenshots`](tools/screenshots).

## Installation

**Windows**: run `jumpossh-setup-<version>.exe`. It is a standard wizard (welcome page, folder, Start menu folder,
desktop shortcut, launch after install); the wizard is available in English and Russian. It installs for the current
user without administrator rights; the first page lets an administrator install for all users. Uninstall from
"Apps & features"; it asks whether to delete your servers and saved passwords as well. The Microsoft Edge **WebView2
Runtime** is required (it ships with Windows 11 and current Windows 10).

**Linux** (x86_64; one binary, needs GTK 3, WebKitGTK 4.1 and glibc 2.34+):

- Debian / Ubuntu: `sudo apt install ./jumpossh_<version>_amd64.deb`
- Fedora / openSUSE: `sudo dnf install ./jumpossh-<version>-1.x86_64.rpm`
- Arch / Manjaro: build with the `PKGBUILD` and archive from `dist/arch/`, then `makepkg -si`
- Any other distribution: unpack `jumpossh-<version>-linux-amd64.tar.gz` (binary, `.desktop` file, icon) and install
  `gtk3` and `webkit2gtk-4.1`

Saving passwords in the system store needs a Secret Service provider (GNOME Keyring, KWallet). Without one, passwords
stay in the settings file and the program shows a warning.

## Using JumpoSSH

### Servers, groups, tags and favorites

The sidebar lists your servers. Use the **pencil** button to open the **server editor** with three tabs: servers
(name, address, login, authentication, group, route, tags, favorite), routes, and groups. Everything is validated
before it is written; if anything is wrong the file is not touched, and open sessions are never affected by edits.

- **Groups** collapse in the sidebar; **tags** are filtered with one click; the **star** puts a server under
  *Favorites*.
- **Colors**: give a server, a group or a tag one of nine colors (the editor, the **Color** entry of the server menu, or a
  right click on a tag in the tag filter). A server shows its own color, else its group's, else that of its first
  colored tag: as a bar in the sidebar, a stripe on the tab and a line above the terminal. Each theme has its own
  shades of the colors. **Settings, Terminal** can also tint the terminal background.
- **Production server** (a tick on a server or on a group in the editor): **PROD** in the sidebar and on the tab, a
  banner with the server name above the terminal, and a question before a tab or pane with an open connection to it
  is closed, even when "ask before closing" is off.
- **Right click on a server** opens a menu: connect in a new tab, open in a new pane, favorite, move to a group, tags
  (toggle existing ones or create a new one), color, copy the address, edit, delete (asks first; the saved password goes with it).
  The menu key and Shift+F10 work too.
- The **+** button at the top adds a new server or a new route (jump hosts) in the editor. The **reload** button says what
  it found: nothing changed, or which servers were added, removed or changed.
- **Search** matches the name, address, user, tags and group.
- **Keyboard**: arrow keys move through the list, Enter or Space connects, Shift+click opens the server in a new pane of
  the current tab.
- The saved password is never sent to the UI: the editor only knows that one exists; the eye button reveals it on
  demand.
- The editor checks a *revision* of the list when saving; if the file was changed elsewhere in the meantime, the save
  is refused and you are asked to reload instead of silently overwriting.

### Routes (jump hosts)

A **route** is a named chain of intermediate servers. A route is chosen in this order: the server's own route, then its
group's route, then the default route (all set in the editor); the value **Direct** disables jump hosts. For every hop
you choose how to log in: **Auto** (agent, default keys, then password), **Password only** or **Key only** with a key
file (`~/...` and absolute paths are accepted; a passphrase is asked for in a dialog when needed).

Panes (also in different tabs) that go through the same jump hosts with the same logins share one connection to them,
so the password is typed once. Every pane still has its own connection to the target server. If a shared jump
connection drops, all panes using it end together.

### Connecting

- **Quick connect.** Type `user@host` or `user@host:port` (IPv6 as `user@[::1]:22`) in the search box and press Enter
  or click *Connect to …*. The server is not saved to the list; the default route applies. Without a user the OS user
  name is used. Recent quick addresses are listed under *Recent* while the search box is empty.
- **Prompts.** Passwords, passphrases, keyboard-interactive questions (OTP/MFA) and host key confirmations appear in
  dialogs. Text that comes from the remote server is labeled as such.
- **Banners.** The server's SSH banner is printed into the terminal.
- **Failure strip.** When a connection fails, a strip at the bottom of the pane shows the failing hop (for example
  `deploy@jump.example.com:22`), the reason class (network, timeout, authentication, host key, needs your input) and
  buttons: **Reconnect**, **Copy diagnostics** and, for a changed host key, **Replace host key…**.
- **Changed host key.** A changed key is always rejected. *Replace host key…* shows the old and the new fingerprints with
  a warning (a changed key can also mean an attack: compare the new fingerprint through a trusted channel). On
  confirmation the old entry is removed from `known_hosts` (a copy is kept as `known_hosts.bak`) and the pane
  reconnects, asking again about the new key.
- **Diagnostics.** *Copy diagnostics* copies a plain-text report: program version, OS, route, failing hop, failure
  class and message. It never contains passwords or key material.
- **Automatic reconnect** (Settings → General). A dropped connection is retried with growing pauses (up to 8
  attempts, countdown shown in the pane; Enter reconnects immediately, *Stop* cancels). Automatic attempts never open
  dialogs: they stop on wrong passwords, host key problems and anything that needs your input, and wait for Enter,
  which starts a normal attempt that may ask you.
- **Restore.** Open tabs and panes can be restored on the next start (a dialog asks, or it happens automatically,
  Settings → General).

### Tabs and panes

Every connection opens in its own tab. A tab can be split into up to **4 panes** (right / down). Alt+arrow keys move the
focus between panes. Closing a tab or the window with open connections asks for confirmation (the question for tabs
can be switched off in Settings → General); running file transfers are mentioned in the question.

The panes of a tab can be **different servers**. The third split button (Ctrl+Shift+P) opens a searchable list of
servers, the current one first; a right click on a split button offers *Same server* or *Another server…*; and a
server dragged from the sidebar onto a pane opens on the highlighted side of it (Escape cancels). The header of a pane
shows the color of its server.

**Route and latency** (the route button of the tab bar) draws the way of the focused pane: this computer, the jump hosts, the
server. Latency is a round trip of the keepalive request over the connections that are already open, so nobody is logged in to;
it is measured while the view is open. After a failed attempt the same picture shows which hop failed, and *Copy diagnostics*
includes it as text. The **map** button (`Ctrl+Shift+M`) shows all connections together; a click on a server goes to its pane.

**Terminal appearance** (**Settings → Terminal**). A picture behind the terminal with a blur and as much of the theme color over
it as you want, and a cursor that glides, glows or leaves a trail; each color theme keeps its own. On Windows 11 (22H2 or later)
the window itself can be see-through (Mica or Acrylic) after a restart. Should a graphics driver not cope with that, delete
`window.json` in the settings folder to get the ordinary window back.

**Server load.** While a Linux server is connected, its row in the sidebar shows a CPU line and bars for memory and the fullest
disk; a click opens the details. The figures come from one short command (`/proc` and `df`) in a separate channel of the open
connection, every 10 seconds by default. The interval, or off, is in **Settings → General**; a single server is left out in its
menu. Nothing is measured while the window is hidden, and other systems simply show nothing.

**Tunnels** (the tunnels button of the tab bar; edited with their server) forward ports over the connection: local (`-L`),
remote (`-R`) and a SOCKS5 proxy (`-D`). They belong to the server, so several panes share them; they stop with the last
pane and come back after an automatic reconnect. An empty address listens on `127.0.0.1` only. Tunnels are part of export
and import; an import says how many of them start by themselves.

**Snippets** (the snippets button of the tab bar, Ctrl+Shift+X) are saved commands: Enter sends one to the focused pane,
Ctrl+Enter lets you choose the panes. `{{service}}` in the text asks for a value, `{{host}}`, `{{user}}` and `{{date}}` are
filled in, `\{{name}}` stays as it is. Commands that look destructive, production servers and several panes are always
confirmed with the exact text on screen. The library is stored unencrypted in `servers.json`: use a variable such as
`{{password}}` instead of writing a password down (it is typed hidden and never saved). A snippet can also be a **macro**:
steps that type a text, wait for a text in the output (and stop when it does not come) or pause. **Record a macro** makes
one from the lines you type; lines not shown on the screen are recorded as a variable, not as text.

**Broadcast input** (the broadcast button of the tab bar, Ctrl+Shift+B) sends what you type in one pane to the other
panes of the tab. Receiving panes get an orange frame and a badge, and a line above the panes says how many there
are; press a badge to leave a pane out. Disconnected panes are skipped. A paste with line breaks asks before it goes
to several panes, and so does turning the broadcast on with a production server. It turns itself off when you switch
tabs or a pane closes (this can be changed in Settings → Terminal).

Drag a tab away from the tab bar and let go to open it in a **separate window** there (over another JumpoSSH window it\njoins that window); the first button on the right of the tab bar does the same for the current tab; the connections keep running and the\nterminal keeps its text. The window's own button returns the tab to the main window. There is always only one main\nwindow, and closing it ends the program. Tabs in other windows are not restored after a restart.

### Terminal

- **Search** (default Ctrl+Shift+S): a bar with the match counter, previous/next, case-sensitive and regular
  expression toggles; Enter / Shift+Enter move, Esc closes.
- **Links**: `http://` and `https://` URLs in the output open in your browser on Ctrl+click (Cmd+click also works). Other
  schemes are ignored.
- **Copy / paste**: Ctrl+Shift+C and Ctrl+Shift+V (plain Ctrl+C always goes to the remote program).
- **Font size** 10–24 and **Hardware rendering** (WebGL, falls back silently to the standard renderer if it
  fails) in Settings → Terminal.
- Unicode 11 character widths are used (emoji, CJK).
- **Color themes**: Light, Dark, Nord, Sand and Terminal (Settings → Appearance).
- Output is batched with flow control, so a flood of output does not freeze the window.

### SFTP file manager

The *File manager* button of a connected pane opens an SFTP panel on the **same** connection.

**Follow the terminal directory** (the target button next to the path, Ctrl+Shift+D) keeps the panel in the folder the
shell is in. The shell has to report it (OSC 7); if it does not, the panel offers an addition for `~/.bashrc` or
`~/.zshrc` to copy (inside tmux also `set -g allow-passthrough on`). *Open in terminal* in the menu of a folder types
the `cd` command and leaves Enter to you.

- Browse folders (directories first, symlinks marked), path bar, create folders, rename, delete (folders recursively;
  symlinks are never followed).
- **Download** a file or folder to a chosen location; **upload** files or a folder, with the file dialog or by
  **dragging** them onto the panel. Existing names ask before being overwritten.
- Uploads and downloads are written to a temporary `.part` file and renamed when complete, so a failed transfer never
  leaves a truncated file; permissions are applied before data is written (no window where a private file is
  world-readable); names that collide on case-insensitive file systems or paths through symlinks are refused.
- The **transfers manager** (indicator in the tab bar) lists running and finished transfers with progress and
  time left, **cancel** and **retry**. At most **3 transfers** run at once; the rest wait their turn.
- **Edit in an external editor**: the context menu entry for a single file downloads it (up to 20 MB) to a private
  temporary folder, opens it with the program your system associates with that type and uploads it back
  **after every save**. If the file changed on the server after you opened it, it is **not** overwritten: you get a
  notice and your local copy is kept. Types the system would execute (such as `.exe`, `.bat`, `.ps1`, `.lnk` on
  Windows, `.desktop` on Linux) are not opened from a server. In **Settings → General → Files** you can choose the
  program yourself (for example Notepad++ or VS Code): then every file opens in it, including those types, because
  the program only receives the file as an argument.

### Hotkeys

Hotkeys work everywhere except while a dialog is open. They are matched by **physical key**, so they do not depend on
the keyboard layout, and they are never sent to the remote program. All of them can be **changed in Settings → Hotkeys**
(click *Change*, press the new combination; conflicts and reserved combinations are rejected, each action can be
reset, and all can be reset to the defaults). Defaults:

| Shortcut | Action |
| --- | --- |
| Alt+1 … Alt+8, Alt+9 | Go to tab by number, 9 is the last tab |
| Ctrl+Tab, Ctrl+PageDown / Ctrl+Shift+Tab, Ctrl+PageUp | Next / previous tab |
| Ctrl+Shift+T | New connection (focus the server search) |
| Ctrl+Shift+W | Close the tab (asks for confirmation) |
| Alt+arrow keys | Move between panes of the tab |
| Ctrl+Shift+E / Ctrl+Shift+O | Split right / down |
| Ctrl+Shift+P | Split with another server (a list with search) |
| Ctrl+Shift+B | Broadcast input to the panes of the tab on / off |
| Ctrl+Shift+F | Show or hide the file manager |
| Ctrl+Shift+D | File manager: follow the terminal directory |
| Ctrl+Shift+X | Snippets: saved commands |
| Ctrl+Shift+M | Map of the connections |
| Ctrl+Shift+S | Search in the terminal |
| Ctrl+, | Open settings |
| Ctrl+Shift+C / Ctrl+Shift+V | Copy / paste in the terminal |
| F1 | Open the help |
| Ctrl+click on a link | Open an http(s) address from the terminal output |

### Built-in help

Press **F1** or use the **?** button in the title bar: the help describes every feature in the application, in the
interface language, and its hotkey table always shows your current bindings.

## Authentication and host keys

- Methods, in order for **Auto**: ssh-agent (Windows OpenSSH agent pipe, `SSH_AUTH_SOCK` on Linux), the default keys
  `~/.ssh/id_ed25519`, `id_ecdsa`, `id_rsa` (or the key file set for the hop; an encrypted key asks for its
  passphrase), then the saved or typed password and keyboard-interactive.
- Host keys are checked against `~/.ssh/known_hosts`, the same file `ssh` uses. An unknown key is confirmed in a dialog
  and then appended; an answer that does not arrive in time rejects the key. Parallel connections never write
  duplicate lines.
- A handshake timeout and SSH keepalives detect dead connections (the session is marked lost and may reconnect).

## Passwords and security

- Passwords live in the **system credential store** (Windows Credential Manager, Secret Service on Linux). The settings
  file `servers.json` holds names, addresses and references to passwords by row ID: every server and every jump host
  has its own password, and renaming never loses it.
- If there is no credential store (for example a Linux session without Secret Service) or `JUMPOSSH_NO_KEYRING=1` is
  set, passwords are stored **in plain text** in `servers.json`; the app shows a banner saying so.
- If the store cannot be read (for example a locked keyring), a password is treated as *unreadable*, not as empty:
  saving the list never deletes it. A password is deleted only by an explicit clear or by deleting the row.
- The interface never receives saved passwords; they are read from the store once per run and cached in memory.
- Updates are verified with SHA-256 and, in release builds, an ed25519-signed manifest (see [Updates](#updates)).

## Backup, import and export

Settings → **Backup**.

- **Export** writes JSON with servers, groups and routes. With a passphrase (at least 8 characters) the file can
  include passwords and is fully encrypted (scrypt N=2^17 + AES-256-GCM; the header is authenticated). Without a
  passphrase it contains no passwords.
- **Import**: *add to the list* (duplicates are skipped, identical groups and routes are merged, the default route is
  taken only if you have none) or *replace the list*. Every row is validated like in the editor. Before a replace, a copy
  `servers.json.bak-YYYYMMDD-HHMMSS` is saved in the settings folder (the 5 latest are kept); passwords are never put
  in the copy.
- **Import from `~/.ssh/config`**: reads `Host` blocks without wildcards (each alias becomes a server), `HostName`,
  `User`, `Port`, `IdentityFile` (becomes key authentication with that file), `ProxyJump` (comma separated chains,
  `user@host:port`, `none`; identical chains become one *via …* route) and `Include` (globs, depth up to 5). Wildcard
  blocks such as `Host *` provide defaults by the OpenSSH rule (the first value found wins). `ProxyCommand` and `Match`
  are not supported: such hosts are imported without them and the number of skipped items is reported as warnings.
  Entries that fail validation are skipped. Servers without `ProxyJump` get the route *Direct*.

## Updates

By default the program asks the official address
`https://github.com/Nergous/JumpoSSH/releases/latest/download/latest.json` (GitHub redirects *latest* to the newest
published release), so updates work without any setup. This is the only address the program contacts on its own: at
startup and then every 6 hours (switch it off in Settings → **General**), and when you press **Check now**. A found
update shows a card in the corner of the window (*View and install* / *Later*; *Later* hides it until the next version)
and a button under the title. A mirror or a fork can enter its
own address in the same place; leaving the field empty brings the official one back. A fork can also change the default
at build time (`-ldflags "-X jumpossh/internal/app.defaultUpdateURL=https://…"`).

The manifest is a JSON file with the version and, per platform, the file URLs and SHA-256 sums (see
`internal/updater`). An update is downloaded into a private per-user cache folder (not the shared temp folder),
verified, and then replaces the executable; when the program folder is not writable the installer is started instead
(Windows). Installations that cannot replace themselves (for example a `.deb` or `.rpm` package) say so and ask you to
update with the package manager. Because installing restarts the program, the update dialog warns when connections are
open and asks for a second confirmation.

### Signing the manifest

Checksums protect a downloaded file, not the manifest itself. To prevent a forged manifest, sign it with ed25519 (the
signature is the base64 of the signature over the exact bytes of `latest.json`, published next to it as
`latest.json.sig`):

```
go run ./tools/signmanifest keygen -out installer          # once: installer/update-private.key (secret, git-ignored) and installer/update-public.key
installer\build-installer.ps1                              # embeds installer/update-public.key into the build (-X jumpossh/internal/app.updatePublicKey=...)
installer\make-manifest.ps1 -BaseUrl https://… -KeyFile installer\update-private.key    # dist\latest.json + dist\latest.json.sig
```

Publish `latest.json` and `latest.json.sig` together. A build with an embedded public key accepts only correctly signed
manifests. **Release builds refuse to build without `installer/update-public.key`** (use `-AllowUnsigned` for a test
build). Keep the private key separate and never publish it: losing it means shipping a new build with a new public key
by hand.

### Publishing a release

1. Push a tag (`git tag -a v1.2.3 -m … && git push origin v1.2.3`): the release workflow builds the installer and the
   packages and creates a **draft** release.
2. Publish the draft on GitHub (it must not stay a draft: *latest* skips drafts).
3. Run `installer\publish-update.ps1 -Tag v1.2.3`: it downloads the files of that release, writes `latest.json` with
   their SHA-256 sums, signs it with `installer\update-private.key` on your computer and uploads both files to the
   release. From then on every installation finds the update by itself.
## Single instance and links

Only one JumpoSSH runs per user: starting it again brings the running window to the front. The address
`jumpossh://connect/<name-or-id>` (for a bookmark or a script) opens a **saved** server; an unknown or ambiguous name
is ignored (the program never guesses which server to log in to). The scheme is registered by the Windows installer
and by the `.desktop` file of the Linux packages.

## Where settings live

The folder with `servers.json` is chosen in this order:

1. the `JUMPOSSH_DIR` environment variable;
2. the folder of the executable, if `servers.json` is there (portable mode);
3. `%APPDATA%\jumpossh` on Windows, `~/.config/jumpossh` on Linux (default).

The *folder* button in the sidebar opens it. The file is written
atomically; a file written by a newer version of the program is never modified. Interface preferences (theme, hotkeys,
font size, recent quick addresses) are kept by the web view of the application.

Lists written by the very early prototype (`servers.txt` and `jumps.txt`) are converted to `servers.json` on the first
start (the jump hosts become the default route); the old files are renamed to `*.migrated` without passwords.

## Environment variables

| Variable | Purpose |
| --- | --- |
| `JUMPOSSH_DIR` | Use this folder for settings instead of the default one |
| `JUMPOSSH_KNOWN_HOSTS` | Use this `known_hosts` file instead of `~/.ssh/known_hosts` (handy for manual tests) |
| `JUMPOSSH_NO_KEYRING=1` | Do not use the system credential store; passwords stay in `servers.json` (tests use this) |

The uninstaller calls the executable with `--purge-secrets` to delete the saved passwords from the credential store.

## Troubleshooting

- **The connection hangs or times out**: check each hop; the failure strip names the hop. A server that accepts TCP
  but never answers the SSH handshake is reported as a timeout.
- **"Host key changed"**: either the server was reinstalled or someone is impersonating it. Verify the new
  fingerprint out of band, then use *Replace host key…*.
- **Wrong password is retried?** It is not: automatic reconnect only retries network errors and timeouts.
- **Garbled or empty terminal / graphics glitches**: switch off *Hardware rendering* in Settings → Terminal.
- **Passwords are in plain text warning on Linux**: install and unlock GNOME Keyring or KWallet (a Secret Service
  provider), then restart the program; the passwords move to the keyring automatically.
- **The window does not open on Windows**: install the WebView2 Runtime.

## Building from source

The frontend (Vue 3 + TypeScript + Vite, `frontend/`) is built into `frontend/dist`, which is embedded into the
executable with `go:embed` and is not stored in git, so it is built first. Requirements: Go (see `go.mod`),
Node.js 20.19+ or 22.12+.

**Windows** (Inno Setup 6 is needed: `winget install JRSoftware.InnoSetup`):

```
powershell -ExecutionPolicy Bypass -File installer\build-installer.ps1 [-Version 1.2.3] [-AllowUnsigned] [-CodeSignThumbprint <thumbprint>]
```

The script builds the frontend, runs the tests, generates the executable resources (`go generate`), builds
`JumpoSSH.exe` and the installer `dist\jumpossh-setup-<version>.exe`. Without `installer\update-public.key` it stops
(a release must only trust signed manifests); `-AllowUnsigned` allows such a build for testing.
`-CodeSignThumbprint` signs the executable and the installer with a certificate from your store (needs `signtool`).

**Linux** (Debian/Ubuntu; needs go, node + npm, gcc, pkg-config, `libgtk-3-dev`, `libwebkit2gtk-4.1-dev`):

```
installer/linux/build.sh [1.2.3]     # dist/*.deb, *.rpm (if rpmbuild is installed), arch/PKGBUILD, *.tar.gz
```

(`ALLOW_UNSIGNED=1` allows a build without `installer/update-public.key`.)

**By hand**:

```
cd frontend && npm ci && npm run build && cd ..
go build -tags production -ldflags "-H windowsgui" -o JumpoSSH.exe ./cmd/jumpossh             # Windows
go build -tags production,gtk3 -ldflags "-s -w" -o jumpossh ./cmd/jumpossh              # Linux
```

**Versioning.** The `VERSION` file is the single source: the build scripts put it into the executable
(`-X jumpossh/internal/app.version`), the installer and the packages. To release: edit `VERSION`, run `installer\sync-version.ps1` (it
updates `frontend/package.json` and the executable resources; `version_test.go` catches drift) and update
`CHANGELOG.md`. After a build, `installer\make-manifest.ps1 -BaseUrl https://…` creates `dist\latest.json`; users enter
its address in Settings → General.

**Releases from CI.** Pushing a tag `v*` runs `.github/workflows/release.yml`, which builds the Windows installer and
the Linux packages and creates a draft release. It needs the repository secret `UPDATE_PUBLIC_KEY` (the content of
`installer/update-public.key`); the private signing key never goes to CI.

The icon (`build/windows/icon.ico`, `build/appicon.png`, `frontend/src/assets/icon.png`), the manifest and the version
resources (`build/windows/`) are sources. `rsrc_windows_amd64.syso` is their compiled form for the Go linker; it is
produced by `go generate` in `cmd/jumpossh` and not stored in git (without it the executable still builds, only without the icon and
manifest).

## Development

```
go vet ./...
go test -race ./...                  # set JUMPOSSH_NO_KEYRING=1; tests use temp folders and an in-memory secret store
cd frontend && npm run typecheck && npm test
go run ./tools/testsshd              # local test SSH server: jump on :2201 (ju/jpass), target on :2200 (tu/tpass)
```

Tests never touch real settings or the real credential store. For manual tests that must not modify your real
`known_hosts`, set `JUMPOSSH_KNOWN_HOSTS`.

How the parts fit together and where a new feature goes is described in [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md).

Layout:

| Path | Content |
| --- | --- |
| `cmd/jumpossh` | The program entry point (`main`) |
| `internal/app` | The `App` service bound to the frontend (the saved list, sessions, quick connect, open requests) and the window setup |
| `internal/app/monitorapi`, `sftpapi`, `snippetapi`, `tunnelapi`, `updateapi`, `windowapi` | Parts of the frontend API with a package of their own; `App` embeds them, so their methods are called under its name |
| `internal/app/desktop` | The window system as an interface (windows, dialogs, events), so the API packages do not depend on the GUI framework |
| `internal/sshchain` | SSH over a chain of hops: authentication, host keys, keepalive, shared jump connections |
| `internal/session` | Terminal sessions, prompts, output batching and flow control |
| `internal/sftpx` | SFTP client, transfers hub, external edit |
| `internal/catalog` | The saved list (`servers.json`), import/export bundles, legacy migration |
| `internal/secrets` | Credential store adapters |
| `internal/updater` | Manifest check, download, signature, replace the executable |
| `internal/sshconfig`, `internal/config`, `internal/transfer`, `internal/i18n` | `ssh_config` import, validation, encrypted bundles, Go-side texts |
| `internal/sshtest` | An SSH server for tests and for `tools/testsshd` (not part of the program) |
| `frontend/src` | `App.vue`, `api.ts` (the typed bridge to Go) and `types.ts`; `components/` grouped by feature (`ui/`, `dialogs/`, `editor/`, `sftp/`, `sidebar/`, `tabs/`, `terminal/`, `settings/`, `help/`, `window/`); `composables/` (state); `models/` (pure logic); `terminal/` (xterm setup); `lib/` (framework bridge, storage, clipboard, helpers); `i18n/`; `styles/` |
| `frontend` (Go package) / `build` | Embed the built web interface and the window icon into the executable |
| `installer/`, `build/` | Installers, packaging, signing, icons and version resources |

End-to-end tests (`internal/app/e2e_test.go`) drive the API the frontend uses against SSH servers started on local
ports (`internal/sshtest`): jump chains, reconnect, host key and password flows. The `ssh_config` import has fuzz
tests (`go test ./internal/sshconfig -run '^$' -fuzz FuzzParse -fuzztime 1m`).

`internal/app/contract_test.go` fails when the Go methods or events and their declarations in `frontend/src/api.ts`
drift apart. A new theme is a block in `styles/themes.css`, an xterm palette and an entry in `models/themes.ts`.

The README screenshots in `docs/screenshots` are regenerated with `tools/screenshots` (it renders the built frontend in
a headless Chrome or Edge against a demo bridge, so no server or real settings are involved).

Contributions are welcome: see [CONTRIBUTING.md](CONTRIBUTING.md). Report vulnerabilities as described in
[SECURITY.md](SECURITY.md).

### Window

On Windows the program draws its own title bar (`Frameless` in Wails, `components/window/TitleBar.vue`): dragging, double click
to maximize, minimize / maximize / close. On Linux the window manager draws the frame (a frameless window loses resizing
and edge snapping there).

## Languages

The interface is available in English and Russian (Settings → Appearance; the system language by default). Frontend
texts live in `frontend/src/i18n/messages`, one file per part of the interface with all languages side by side (English
is the schema: a key that another language lacks or adds does not compile, and one test checks every file); the in-app
help is in `frontend/src/i18n/help`. Texts produced by Go (errors, SSH prompts, banners) live in the `messages.go` of the
package that uses them (`internal/i18n` is the lookup); the frontend tells Go the language with `App.SetLanguage`. To add a language: add its
code to `LANGS` in `frontend/src/i18n/schema.ts` (the compiler then lists every file that needs its texts) and an entry in
`LANGUAGES`; in Go add it to `internal/i18n` and to every `messages.go`.

## License

JumpoSSH is released under the [MIT License](LICENSE). Copyright (c) 2026 nergous.
