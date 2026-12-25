# Changelog

Format: [Keep a Changelog](https://keepachangelog.com/en/1.1.0/). The version comes from the `VERSION` file.

## [Unreleased]

### Fixed
- The window can be resized by its right edge and its lower right corner next to a terminal; the scrollbar of the terminal took the mouse there.

## [1.3.1] - 2026-12-24

### Added
- A search box in the server editor, above the servers (name, address, tag, group) and above the routes (name, jump host).
- A **Delete server** button in the form of the server editor, a trash can instead of the small cross above the lists, and the `Delete` key in the lists. As before, nothing is deleted until you save.

### Changed
- **Edit in the editor** in the menu of a server opens the editor at that server.
- `Enter` in the server editor saves everything, as **Save** does (not in the search box).

## [1.3.0] - 2026-12-24

### Added
- A slider for how see-through the window is (**Settings, Terminal**), for each color theme. The effect behind the window is light under a light theme and dark under a dark one.
- **Panes in any arrangement**, as in text editors. A pane can be split on any side, also in a tab that is already split the other way. Drag a tab onto a pane of another tab to join the two, or a pane by its header to another place, to the tab bar (a tab of its own) or out of the window (a new window); the connections go on. The lines between panes can be dragged or moved with the arrow keys, and a button arranges the panes side by side, one below the other or in a grid. The arrangement is restored after a restart.

### Changed
- A new pane opens next to the focused one, not at the end of the tab. `Alt`+arrow goes to the pane that lies in that direction.
- A tab dropped below the tab bar joins the tab shown before it; drag it out of the window, or use the first button, to open a new window.

### Fixed
- The update dialog can no longer be closed while the update is downloaded and installed, neither with the cross, Escape nor a click outside; its buttons are switched off until the program restarts or the update fails. A download that receives nothing for a minute ends with an error instead of waiting for up to half an hour.
- Buttons that are switched off look so in every dialog.
- The card with the load of a server eases in and out instead of snapping, and the popovers of the tab bar (route, tunnels, snippets, transfers, split) ease out as they ease in.
- The transparency of the window and the picture behind the terminal show in a tab with a terminal; before, only an empty window showed them.
- A second click on a button that opened a menu, such as **+** in the sidebar, closes the menu instead of opening it again. Menus ease out too.

### Removed
- The map of the connections and its hotkey (`Ctrl+Shift+M`). It repeated what the route view of a pane shows.

## [1.2.0] - 2026-12-24

### Added
- **German and Spanish.** The interface and the messages of the program are translated; the first language of the system that the program speaks is chosen at the first start. The built-in help is still in English and Russian only. [docs/TRANSLATING.md](docs/TRANSLATING.md) explains how to correct a translation or add a language.
- **Accessibility.** Text, links, states and buttons have a contrast of at least 4.5 to 1 in every color theme, so some shades changed a little. The server list is one stop of the Tab key: the arrow keys move inside it. Tab no longer leaves a dialog that has a list of sections, and icons and lists that had no name for screen readers got one.
- **Host colors.** A server, a group or a tag can be given one of nine colors: a server shows its own color, else the color of its group, else that of its first colored tag. The color is a bar in the sidebar, a stripe on the tab and a line above the terminal; a tab with panes of differently colored servers shows all the colors. Choose it in the editor, in the menu of a server or with a right click on a tag in the tag filter. Every theme has its own shades, checked for contrast. An option in Settings, Terminal also tints the terminal background.
- **Production servers.** A server or a whole group can be marked as production: the sidebar and the tab show **PROD**, a banner with the name of the server stays above its terminal, and closing a tab or pane with an open connection to it always asks first, whatever the "ask before closing" setting says.
- **Split with another server.** A third split button (Ctrl+Shift+P, can be changed in Settings) opens a searchable list of servers for the new pane, the current server first; a right click on a split button offers *Same server* or *Another server…*. A server dragged from the sidebar onto a pane opens on the highlighted side of it. With several panes, the header of each shows the color of its server.
- **Broadcast input.** The broadcast button of the tab bar (Ctrl+Shift+B, can be changed) sends what is typed in one pane to the other panes of the tab. Every receiving pane has an orange frame and a badge, a line above the panes says how many receive, and the tab shows a sign. A pane can be left out with its badge; a pane opened later joins only when included; panes without a connection are skipped. Only the keys and pastes of the focused pane are repeated, never the answers a terminal sends by itself. A paste with line breaks asks before it goes to several panes (all, only this pane, cancel), and a production server asks before the broadcast reaches it. The broadcast turns off when the tab is left or a pane closes; Settings, Terminal can keep it on.
- **The file manager follows the terminal.** With *Follow the terminal directory* (Ctrl+Shift+D) the panel shows the folder the shell is in, when the shell reports it (OSC 7); for bash and zsh the panel offers the addition to copy when it does not. A button copies the directory of the terminal, and *Open in terminal* in the menu of a folder types the `cd` command without running it.
- **Sounds and small extras** (Settings, General). Optional sounds for a connection and for a failure (off by default, with a volume), confetti when a connection succeeds after several failures, and a mini-game while a pane waits to reconnect.
- **Terminal appearance.** A picture behind the terminal with adjustable cover and blur, a cursor that glides, glows or leaves a trail (all off by default, per color theme), and a see-through window on Windows 11 (Mica or Acrylic, after a restart).
- **Map of the connections** (`Ctrl+Shift+M`). Every connection of all windows: this computer, the jump hosts (one that is shared is shown once) and the servers, with latency, moving dots on lines that receive data, and broken lines marked. A click on a server goes to its pane.
- **Route and latency.** A picture of the way to the server with the state of each jump host and the time each leg adds, measured over the open connections. After a failure it shows the hop that failed, and *Copy diagnostics* includes it.
- **Server load in the sidebar.** CPU, memory, disks and uptime of connected Linux servers, with a card of details on a click. Measured over the open connection in a channel of its own; the interval is in the settings, each server can be left out, and nothing is measured while the window is hidden.
- **Port forwarding.** Local (`-L`), remote (`-R`) and SOCKS5 (`-D`) tunnels over the connection of a saved server, through its jump hosts. They are edited with the server, start with the connection or by a switch in the tab bar, show their state and the reason of a failure, are shared by the panes of a server, and come back after an automatic reconnect. They are part of export and import.
- **Macros.** A snippet can have steps: type a text, wait for a text in the output, pause. A macro stops when the text does not appear in time, on Ctrl+C and when the connection ends. **Record a macro** makes one from the lines you type; a line that is not shown on the screen (a password) is recorded as a variable.
- **Snippets.** A library of saved commands (Ctrl+Shift+X) with tags, variables, and an optional list of servers and groups they are offered for. A command runs or is only pasted for review. The exact text is shown for confirmation when values are missing, the command looks destructive, the server is a production one or several panes get it. Snippets are part of export and import; replacing the list from a file without snippets keeps yours.
- Colors and production marks are part of export and import. A file from a newer version with a color this version does not know is imported without that color.

### Fixed
- A connection that broke was sometimes reported as "Session ended" instead of "Connection lost", and the tab then did not reconnect by itself. The opposite also happened: after `exit` on a server that hangs up at once, the tab could show a lost connection and reconnect. What ended first no longer decides: a shell that exited with a status is a closed session, a shell cut off by a dead connection is a lost one.
- Importing an OpenSSH configuration with a very long `ProxyJump` list that applies to every host (`Host *`) could run for many minutes. The work of an import is now bounded; a host behind more than 16 jump hosts is skipped and counted in the warnings.
- An OpenSSH configuration whose jump host name contains control characters no longer makes the whole import fail: the route is named after the address of that host.

## [1.1.0] - 2026-12-19

### Added
- A tab can be opened in a **separate window**: drag it away from the tab bar (or use the first button on the right of the tab bar). Letting go over another JumpoSSH window moves the tab into it; the button of an extra window returns the tab to the main one. The SSH session keeps running while the tab moves, and the terminal keeps its text, colours and scrollback. There is one main window; closing it ends the program. Closing another window with live connections asks whether to send them back or close them.

- **Program for editing remote files** (Settings → General → Files). By default the system opens a file with the program it associates with the type (Notepad for `.txt`, the browser for `.html`). Choose a text editor there and every file opens in it, including types the system would run (`.ps1`, `.bat`, `.js`), which it only receives as an argument.
- Dialogs can be resized: drag an edge or a corner (a double click on an edge restores the original size). The size of the settings, help, editor and similar dialogs is remembered.
- Every dialog has a close cross at the top right; the Cancel buttons stay.
- A click outside a dialog closes it (for a question that means the safe answer; the question about restoring the previous session ignores it).
- Animations: dialogs, menus, lists, notifications, the search bar and new tabs ease in, dialogs fade out, buttons and tabs change colour smoothly. Nothing moves when the system asks for reduced motion.

### Changed
- The application now runs on Wails v3 (was v2). This is the base for windows with detachable tabs. The window, dialogs, events and file drop were moved to the new API; settings and saved data are unchanged.
- The right and bottom edges of the window show the resize cursor again (the terminal and the buttons used to hide it).
- The folder button reports an error when the folder cannot be opened.
- Linux builds use the GTK 3 / WebKitGTK 4.1 tags (`-tags production,gtk3`), as before for the packages.

## [1.0.3] - 2026-12-18

### Added
- Context menu of a server (right click, menu key or Shift+F10): connect, new pane, favorite, group, tags, copy address, edit, delete.
- The **+** button adds a new server or a new route.
- The reload button reports the result: nothing changed, or what was added, removed or changed.
- A notification card appears when an update is found (*View and install* / *Later*); *Later* hides it until the next version.
- A running program re-checks for updates every 6 hours instead of only at startup.

### Fixed
- Server rows in the sidebar no longer change width when the list starts or stops scrolling.

## [1.0.2] - 2026-12-18

### Changed
- Updates work out of the box: the official GitHub address is built in, the address field in Settings is only for a mirror or a fork.

### Added
- `installer/publish-update.ps1` signs and uploads the update manifest of a published release.

## [1.0.1] - 2026-12-18

### Changed
- Settings are split into sections shown as tabs: Appearance, Terminal, General, Backup, Hotkeys.
- Export and import keep Settings open and report the result in the Backup section.
- Selection lists in the server editor use the program's own list instead of the system one (keyboard: arrows, Home/End, type-ahead, Esc).

### Fixed
- The focus ring of input fields in the server editor was clipped at the edges of the scrolling area.

## [1.0.0]

First public release.

### Connections
- Named **routes** of jump hosts, assigned per server, per group or as the default; per-hop authentication (auto,
  password only, key only) and key file.
- Built-in SSH client: ssh-agent, key files with passphrase prompt, passwords, keyboard-interactive (OTP/MFA); handshake
  timeout and keepalive detect dead connections.
- Host keys verified against `~/.ssh/known_hosts`; a new key is confirmed in a dialog, a changed key is always rejected
  and can be replaced from the failure strip after comparing old and new fingerprints (the old file is kept as
  `known_hosts.bak`).
- Panes that go through the same jump host share one connection to it (one login, one password prompt); it closes with
  the last pane.
- **Quick connect** `user@host:port` from the search box with a list of recent addresses.
- Automatic reconnect with a visible countdown; it retries network errors and timeouts only, never wrong passwords,
  host key problems or anything that needs the user's input.
- Failure strip with the failing hop, the failure class, **Reconnect**, **Copy diagnostics** (no secrets) and
  **Replace host key…**.
- Tabs and panes (up to 4 per tab) can be restored after a restart.

### Servers
- Server list with groups, tags, favorites, search and keyboard navigation; a server editor with servers, routes and
  groups, validated before saving, with conflict detection when the file was changed elsewhere.
- Passwords in the system credential store (Windows Credential Manager, Secret Service); a plain-file fallback with a
  visible warning.
- Export / import (optionally encrypted with scrypt + AES-256-GCM), automatic backup before a replacing import,
  import from `~/.ssh/config` including `ProxyJump` and `Include`.

### Terminal
- xterm.js terminal with output flow control, scrollback search (Ctrl+Shift+S) with match counter, case and regular
  expression toggles, Ctrl+click on http(s) links, Unicode 11 widths, optional WebGL rendering with a silent fallback,
  font size 10–24, five color themes.

### SFTP
- File manager on the same connection: browsing, upload and download of files and folders (drag & drop too), rename,
  delete, new folder.
- Transfers manager with progress, cancel, retry and at most 3 concurrent transfers; atomic writes through `.part`
  files, permissions set before data is written, protection against name collisions and symlink tricks.
- **Edit in an external editor**: the file is opened with the system's program and uploaded back after every save; a
  file that changed on the server is never overwritten.

### Application
- Remappable hotkeys (Settings → Hotkeys) with conflict detection; matching by physical key, independent of the
  keyboard layout.
- Built-in help (F1) describing every feature, in English and Russian.
- Signed automatic updates (SHA-256 and an ed25519-signed manifest); a warning before installing while connections are
  open; package installs are pointed to the package manager.
- Single instance per user and `jumpossh://connect/<name-or-id>` links (registered by the Windows installer and the
  Linux packages).
- Windows installer (Inno Setup, English and Russian wizard), Linux `.deb`, `.rpm`, Arch `PKGBUILD` and `tar.gz`.
- Release builds refuse to build without `installer/update-public.key` (`-AllowUnsigned` for test builds); optional
  code signing; CI with tests, linting, `govulncheck` and `npm audit`, and a tag-triggered release workflow.
- English and Russian interface.
