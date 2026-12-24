// The in-app help (English), shown by HelpDialog.vue. Plain data, not vue-i18n messages, so it may contain any
// character. Inline markup: **bold**, `code` and %action.id% (the current hotkey of an action, so the text never
// goes stale when the user remaps it). Every language has the same structure (checked by help.test.ts).
import type { HelpSection } from '../../models/helpModel'

export const enHelpDoc: HelpSection[] = [
  {
    id: 'start',
    title: 'Getting started',
    blocks: [
      {
        type: 'p',
        text: 'JumpoSSH is a desktop SSH client for Windows and Linux built around **jump hosts**. You pick a server from a list and it opens as a terminal tab. When the server sits behind one or more intermediate servers, the connection goes through them automatically, with saved passwords filled in for you. The SSH client is built in, so no `ssh.exe` is needed.',
      },
      { type: 'h', text: 'Your first server' },
      {
        type: 'ol',
        items: [
          'Click the **pencil** button at the top of the sidebar to open the server editor.',
          'On the **Servers** tab press **Add server** and fill in the name, the host (an address or a DNS name), the user and the port (22 by default). Choose how to log in: automatically (SSH agent, keys, then password), with a password only, or with a key file only.',
          'Press **Save**. The server appears in the sidebar.',
          'Click the server, or move to it with the arrow keys and press Enter. A new tab opens and asks for whatever it needs: a password, a key passphrase or a confirmation of the host key.',
        ],
      },
      { type: 'h', text: 'The sidebar' },
      {
        type: 'ul',
        items: [
          'At the top: the **server editor** (pencil), **reload the server list** from disk, **open the settings folder**, **Settings** and **Help** (this window, also %help.open%).',
          'Below them: the search box, the tag filter and the list of servers, grouped. The **star** next to a server puts it under **Favorites**. **Right click** on a server opens a menu with the common actions (connect, new pane, favorite, group, tags, color, copy address, edit, delete).',
          'The **+** button at the top adds a new server or a new route. **Reload** tells you what it found: nothing changed, or what was added, removed or changed.',
          'When a new program version is found, a card **Version X is available** appears in the top right corner (**View and install** opens the update dialog, **Later** hides it until the next version), and a button with the number stays under the title. The program checks at startup and then every 6 hours, so a window left open for days learns about updates too.',
        ],
      },
      {
        type: 'note',
        text: 'You do not have to save a server to use it: type `user@host` or `user@host:port` into the search box and press Enter (see "Connecting").',
      },
    ],
  },
  {
    id: 'servers',
    title: 'Servers, groups, tags and favorites',
    blocks: [
      {
        type: 'p',
        text: 'The server editor has three tabs: **Servers**, **Routes** and **Groups**. Nothing is written until you press **Save** or **Enter**; the whole list is checked first, and when something is wrong the file stays untouched and the fields that need attention are marked. Editing never affects connections that are already open.',
      },
      { type: 'h', text: 'A server' },
      {
        type: 'ul',
        items: [
          '**Name**, **Host**, **User** and **Port** identify the server. The name is what the sidebar and the tabs show.',
          '**Authentication**: automatic (SSH agent, then the default keys, then the saved or typed password), password only, or key only with a **key file** (a path such as `~/.ssh/id_ed25519`; if it is empty the SSH agent and the default keys are used).',
          '**Password**: stored in the system credential store (see "Passwords and security"). The editor never receives the saved password, it only knows that one exists. The eye button shows it on demand; a separate button marks it for removal, which happens when you save.',
          '**Group**, **Route** and **Tags** (separated by commas) organise the server; **Favorite** pins it to the top.',
        ],
      },
      { type: 'h', text: 'Groups, tags and favorites' },
      {
        type: 'ul',
        items: [
          'A **group** is a folder in the sidebar. Click its header to collapse or expand it. A group can also carry a route that all its servers inherit (see "Routes and jump hosts"). Servers without a group appear under **Ungrouped**.',
          '**Tags** are shown as chips under the search box. Click a tag to show only the servers with it, click it again (or **All tags**) to clear the filter.',
          '**Favorites** are listed first. Toggle the star next to a server, or tick **Favorite** in the editor.',
          '**Right click** a server in the sidebar and choose **Edit in the editor** to open the editor at that server. **Delete server** in its form, the trash can above the list or the **Delete** key in the list remove it; it is gone once you save.',
          'The **search box** above the list of servers finds them by name, address, tag or group; above the routes, by name or jump host. Several words narrow the search, **Escape** clears it, and **Down** goes to the list.',
          'The arrow buttons next to the editor lists change the order of servers, routes and groups (not during a search).',
        ],
      },
      { type: 'h', text: 'Colors and production servers' },
      {
        type: 'p',
        text: 'A color makes a server easy to tell from the others, and the **production** mark makes it hard to forget where you are typing.',
      },
      {
        type: 'ul',
        items: [
          'A **color** can be given to a server, to a group or to a tag. A server shows its own color; without one, the color of its group; without that, the color of its first tag that has one. So coloring the group `Prod` or the tag `prod` red is enough to mark every server in it.',
          'The color is a bar on the server in the sidebar, a stripe on its tab and a line above its terminal. A tab whose panes belong to servers with different colors shows all of them. **Settings, Terminal** can also tint the terminal background with the color.',
          'Choose the color in the editor (the server, the group, and **Tag colors** on the **Groups** tab), or faster: **right click** a server and pick **Color**, or right click a tag in the tag filter.',
          'Each theme draws the colors in its own shades so that they stay visible on its background; the list of colors is the same everywhere.',
          '**Production server** (a tick in the editor, on a server or on a whole group) adds the word **PROD** to the server in the sidebar and on its tab, and a banner with the name of the server above its terminal that never scrolls away. Closing a tab or a pane with an open connection to such a server always asks first, even if you turned that question off.',
          'Colors and production marks are saved with the list and are included in export and import.',
        ],
      },
      { type: 'h', text: 'Load of the servers' },
      {
        type: 'ul',
        items: [
          'While a Linux server is connected, its row shows a line for the **CPU** and two bars: **memory** and the **fullest disk**. A click on them opens the details: charts, load average, swap, all disks and the uptime.',
          'The figures are read by a short command over the open connection; the terminal is not touched. Nothing is measured while the window is hidden.',
          'How often, or never, is chosen in Settings, General, **Monitoring**. To leave out one server, turn off **Show the load** in its menu.',
          'Servers with another system, or with a restricted shell, show nothing.',
        ],
      },
      { type: 'h', text: 'Search and keyboard' },
      {
        type: 'ul',
        items: [
          'The search box matches the name, the address, the user, the tags and the group while you type. Press %search.focus% from anywhere to jump to it.',
          'Enter in the search box connects when exactly one saved server matches; otherwise it uses the "Connect to" row (quick connect).',
          'In the list, **Up**, **Down**, **Home** and **End** move between servers (across groups). **Enter** or **Space** connects.',
          'Hold **Shift** while clicking a server (or pressing Enter) to open it as a new pane of the current tab instead of a new tab.',
        ],
      },
      {
        type: 'note',
        text: 'If the list was changed on disk while the editor was open (for example by another copy of the program or by hand), saving is refused instead of overwriting it. Use **Reload the list** and apply your edits again. The **Reload** button in the sidebar re-reads the list after an outside change.',
      },
    ],
  },
  {
    id: 'routes',
    title: 'Routes and jump hosts',
    blocks: [
      {
        type: 'p',
        text: 'A **route** is a named chain of intermediate servers (jump hosts, bastions). The connection logs in to the first hop, goes through it to the next, and finally reaches the target server. Routes are defined on the **Routes** tab of the editor.',
      },
      { type: 'h', text: 'Which route is used' },
      {
        type: 'ol',
        items: [
          'the route chosen for the server itself;',
          'otherwise the route of its group;',
          'otherwise the **default route** (the selector at the top of the Routes tab).',
        ],
      },
      {
        type: 'p',
        text: 'A server or a group can also be set to **Direct**, which disables jump hosts for it even when a default route exists. "Inherit" means "take the next one in the list above". The sidebar shows "via <route>" under a server that uses a route.',
      },
      { type: 'h', text: 'Hops' },
      {
        type: 'ul',
        items: [
          'Every hop has a host, a user and a port, and its own way to log in: **automatic** (agent, keys, then password), **password only** or **key only** with a key file (`~` and absolute paths work).',
          'Every hop and every server has its own saved password, so renaming something never loses it.',
          'When a key is encrypted, a dialog asks for its passphrase during the connection. The passphrase is used for that attempt and is not saved.',
          'The route list shows how many servers and groups use each route. Deleting a route that is in use asks for a confirmation; those servers and groups fall back to inheriting.',
        ],
      },
      {
        type: 'note',
        text: 'Panes (also in different tabs) that go through the same jump hosts with the same logins share one connection to them, so a password is typed once. Every pane still has its own connection to the target. If a shared jump connection drops, all the panes that used it end together.',
      },
      {
        type: 'p',
        text: 'Routes can also be created from your OpenSSH configuration: see "Passwords and security", the section about import from `~/.ssh/config` (`ProxyJump` becomes a route).',
      },
    ],
  },
  {
    id: 'connecting',
    title: 'Connecting',
    blocks: [
      { type: 'h', text: 'Quick connect and recent connections' },
      {
        type: 'p',
        text: 'Type `user@host` or `user@host:port` into the sidebar search box (an IPv6 address goes in brackets: `user@[::1]:22`). A row "Connect to ..." appears; press Enter or click it. The server is not saved and the default route applies. Without a user, your operating system user name is used. While the search box is empty, the last eight quick addresses are listed under **Recent**; the cross button clears that list.',
      },
      { type: 'h', text: 'Questions during a connection' },
      {
        type: 'ul',
        items: [
          '**Password** and **key passphrase** prompts: type the value and press OK. Cancel stops the attempt.',
          '**Keyboard-interactive** questions (a one-time code, MFA): the dialog shows the server\'s own questions. Text that comes from the remote server is labelled as such.',
          '**Host key confirmation**: the first time you reach a server, a dialog shows the key fingerprint. Answer Yes only if you recognise it; the key is then added to `~/.ssh/known_hosts`, the same file the `ssh` command uses. An answer that does not arrive in time rejects the key.',
          'The SSH banner of the server, if any, is printed into the terminal.',
        ],
      },
      { type: 'h', text: 'When a connection fails' },
      {
        type: 'p',
        text: 'A strip at the bottom of the pane names the failing hop (for example `deploy@jump.example.com:22`) and the kind of failure: network, timeout, wrong credentials, host key, or "needs your answer". It offers **Reconnect**, **Copy diagnostics** and, for a changed host key, **Replace host key...**. The pane in the tab list also shows a countdown when a reconnect is scheduled.',
      },
      {
        type: 'ul',
        items: [
          'The picture in the strip shows how far the attempt came: the hops that answered, the one that **failed** and those that were not reached.',
          'The **route button** in the tab bar shows the same picture for a working connection, with the time each leg adds to a round trip. It uses the open connections and logs in to nothing.',
          '**Copy diagnostics** puts a plain-text report on the clipboard: program version, operating system, route, failing hop, kind of failure and the message. It never contains passwords or key material, so it is safe to paste into a bug report.',
          '**Host key changed**: the connection is always refused. This happens after a server was reinstalled, but it can also mean that someone is intercepting the connection. Compare the new fingerprint with one you get from the server administrator by another channel. **Replace host key...** shows the stored and the new fingerprints; after you confirm, the old entry is removed from `known_hosts` (a copy is kept as `known_hosts.bak`) and the pane reconnects and asks about the new key.',
        ],
      },
      { type: 'h', text: 'Automatic reconnect' },
      {
        type: 'p',
        text: 'When an established connection is lost, the program tries again with growing pauses, up to 8 attempts, and shows a countdown with **Reconnect now** and **Stop**. Pressing Enter in the ended terminal reconnects at once. Automatic attempts only cover network problems and timeouts. They never open dialogs and never retry a wrong password, a changed or rejected host key, or anything that needs your answer: they stop and wait for you. You can switch the feature off in **Settings, General**.',
      },
      { type: 'h', text: 'Restoring tabs' },
      {
        type: 'p',
        text: 'The layout of your tabs and panes is remembered. On the next start the program asks whether to restore it (servers that are no longer in the list are skipped and counted). Tick **Restore tabs automatically on start** in **Settings, General** to skip the question.',
      },
    ],
  },
  {
    id: 'tabs',
    title: 'Tabs and panes',
    blocks: [
      {
        type: 'p',
        text: 'Every connection opens in its own tab. A tab can be split into up to **4 panes**: use the split buttons at the right of the tab bar, or %split.right% (split right) and %split.down% (split down). A new pane connects to the same server as the focused one.',
      },
      { type: 'h', text: 'Different servers side by side' },
      {
        type: 'p',
        text: 'The panes of one tab do not have to be the same server. There are several ways to open another one next to what you see:',
      },
      {
        type: 'ul',
        items: [
          '**The third split button** (or %split.pick%) opens a list of your servers with a search box. The server of the focused pane comes first, so Enter alone repeats it; type a few letters, move with **Up** and **Down**, and press **Enter**. There you also choose the side of the focused pane on which the new one opens: left, right, above or below.',
          '**Right click** a split button to choose between **Same server** and **Another server…** for that direction.',
          '**Drag a server** from the sidebar onto a pane. The half of the pane where the new one would open is highlighted: left, right, top or bottom, in a tab that is already split as well. **Escape** cancels the drag.',
          '**Drag a tab** from the tab bar onto a pane of another tab: its panes join that tab on the highlighted side, and the connections go on. If you drag the visible tab, the one shown before it appears so that you can drop it there. Hold anything you drag over a tab for a moment to show that tab.',
          '**Drag a pane by its header** to put it on another side of any pane, onto the tab bar to give it a tab of its own, or out of the window to give it a window.',
          'Drag the **line between panes** to change their size (or focus it and press the arrow keys); a double click makes all panes even. The **Arrange the panes** button puts them side by side, one below the other or in a grid.',
          'Hold **Shift** while clicking a server in the sidebar, or use **Open in a new pane** in its menu.',
          'With several panes, each has a header with the server name and, when the server has a color, a square of that color.',
        ],
      },
      {
        type: 'ul',
        items: [
          'Switch tabs by clicking, with %tab.goto% (the digit is the tab number, 9 is the last tab), or with %tab.next% and %tab.prev% (also %tab.next.alt% and %tab.prev.alt%). With a tab focused, Left, Right, Home and End move between tabs.',
          'Move the focus between panes with %pane.left%, %pane.right%, %pane.up% and %pane.down%. The arrow leads to the pane that lies in that direction.',
          'Close a tab with its cross, with a middle click or with %tab.close%. Close a single pane with the cross in its header.',
          'A tab with several panes shows their number next to its name; a clock-like counter appears while a reconnect is pending.',
          'Drag a tab out of the window and let go to open it in a **new window** there (with no other tab to join, anywhere below the tab bar will do); let go over another JumpoSSH window to move it into that window. The first button on the right of the tab bar does the same for the current tab. The connections keep running and the terminal keeps its text. The window has its own tab; its first button sends the tab back to the main window. Closing a window that still has connections asks whether to send them back or close them. Tabs in other windows are not restored after a restart.',
        ],
      },
      { type: 'h', text: 'Tunnels: port forwarding' },
      {
        type: 'p',
        text: 'A tunnel carries network traffic through the SSH connection, along the same route as the terminal. Tunnels are kept with a server: add them in the server editor, on the **Tunnels** part of the server.',
      },
      {
        type: 'ul',
        items: [
          '**Local (-L)**: a port on this computer leads to a service the server can reach, for example port 5433 here to a database at db.internal:5432.',
          '**Remote (-R)**: a port on the server leads to a service this computer can reach.',
          '**SOCKS proxy (-D)**: a proxy on this computer. A browser that uses it goes out from the server, and names are looked up there.',
          'A tunnel with **Start when the server is connected** starts by itself. The tunnels button in the tab bar shows the tunnels of the focused server, their state and a switch for each.',
          'Several panes of one server share its tunnels. They stop when the last pane is closed and come back after an automatic reconnect.',
          'Without an address a tunnel listens on 127.0.0.1, so only this computer can use it. With 0.0.0.0 others in the network can use it too.',
          'If a tunnel does not start, the port is usually taken by another program, or the server forbids forwarding (AllowTcpForwarding).',
        ],
      },
      { type: 'h', text: 'Snippets: saved commands' },
      {
        type: 'p',
        text: 'The snippets button in the tab bar (or %snippets.open%) lists your saved commands. Type to search, then press Enter to send one to the focused pane, or Ctrl+Enter to choose the panes first. In a split tab a right click on the header of a pane offers them too. **Manage** opens the library, where you add, change and delete them.',
      },
      {
        type: 'ul',
        items: [
          'A snippet either **runs** (Enter is pressed after the text) or is only **pasted** so that you can check it.',
          'A name in double braces is a **variable**: its value is asked for before sending. The host, the user and the date are filled in by the program; the form of a snippet shows how they are written.',
          'Offer a snippet everywhere or only for some **servers and groups**, and give it **tags** to find it by.',
          'You are asked first, with the exact text shown, when a value is missing, the command looks destructive, the server is a **production server**, several panes would get it, or the snippet is set to always ask. Recognizing destructive commands is a hint, not a protection.',
          'In that question you can send to all connected panes of the window or to those of one group.',
          'Do not write **passwords** into a snippet: the library is not encrypted. Use a variable with a name such as password or token: it is typed hidden, asked for every time and never saved.',
          'A **macro** is a snippet made of steps: type a text, wait until a text appears in the output, or pause. If the text does not appear in time, the macro stops. It also stops on Ctrl+C, with its **Stop** button and when the connection ends. Steps do not check whether a command succeeded.',
          '**Record a macro** in the list turns the lines you type in the terminal into steps, for you to check and save. A line that is not shown on the screen while you type it is taken for a password: a variable is recorded instead. Prompts differ between servers, so look over the texts to wait for.',
          'Snippets are part of export and import.',
        ],
      },
      { type: 'h', text: 'Broadcast input' },
      {
        type: 'p',
        text: '**Broadcast input** sends what you type in one pane to the other panes of the tab at the same time, to run the same commands on several servers. Turn it on and off with the broadcast button at the right of the tab bar or with %broadcast.toggle%; the tab needs at least two panes.',
      },
      {
        type: 'ul',
        items: [
          'While it is on, a line above the panes says how many of them get the input, every receiving pane has an orange frame and a **BROADCAST** badge in its header, and the tab shows a broadcast sign.',
          'Press the badge of a pane to leave that pane out, and press it again to include it. A pane opened after the broadcast started is not included until you do so.',
          'A pane without a connection is skipped (its frame is dashed) and takes part again once it is reconnected.',
          'Pasting text with **line breaks** asks first: every line would run as a command in each pane. You can paste into all of them, only into the pane you are in, or cancel.',
          'Turning the broadcast on for a tab with a **production server**, or including such a pane, asks for a confirmation.',
          'The broadcast turns itself off when you switch to another tab or when a pane closes. **Settings, Terminal** can keep it on instead.',
        ],
      },
      {
        type: 'p',
        text: 'Closing a tab (or the whole window) while connections are open asks for confirmation, and mentions running file transfers because closing stops them. Tick **Do not ask again** in that dialog, or use **Settings, General**, to turn the question off for tabs. A tab with an open connection to a **production server** asks in any case. Closing the window always asks when connections are open.',
      },
    ],
  },
  {
    id: 'terminal',
    title: 'Terminal',
    blocks: [
      {
        type: 'p',
        text: 'The terminal is based on xterm.js and keeps 10000 lines of scrollback. Characters are measured with Unicode 11 widths, so emoji and CJK text line up.',
      },
      {
        type: 'ul',
        items: [
          '**Search** (%terminal.search%): opens a bar in the focused pane with a match counter, previous and next buttons, and toggles for case sensitivity and regular expressions. Enter goes to the next match, Shift+Enter to the previous one, Escape closes the bar.',
          '**Copy and paste**: %clipboard.copy% copies the selection and %clipboard.paste% pastes. Right click copies the selection, or pastes when nothing is selected. Plain Ctrl+C and Ctrl+V always go to the remote program.',
          '**Links**: `http://` and `https://` addresses in the output open in your browser on **Ctrl+click** (Cmd+click works too). Other schemes are ignored.',
          '**Sounds and small extras** (Settings, General): a sound when a server connects or a connection fails (both off at first), confetti when a connection succeeds after several failures, and a small game that the reconnect notice offers. The game pauses when the connection is back and keeps the keyboard until you go back to the terminal. A packet has one more trick; type what it does best right here.',
          '**Background and cursor** (Settings, Terminal): a picture behind the terminal, blurred and covered by as much of the theme color as you like, and a cursor that glides, glows or leaves a trail. Every color theme keeps its own choice. On Windows 11 the window can be see-through as well, after a restart; a slider sets how much.',
          '**Font size** from 10 to 24 and **Hardware rendering** are in **Settings, Terminal**. Hardware rendering draws with the graphics card (WebGL) for faster scrolling; if it fails the standard renderer is used silently. Turn it off if text looks broken.',
          '**Colors**: the theme (Light, Dark, Nord, Sand or Terminal) is chosen in Settings and also recolors the terminal.',
          'Output is batched with flow control, so a flood of output does not freeze the window.',
        ],
      },
      {
        type: 'note',
        text: 'Hotkeys of the program are never sent to the shell. Combinations that the shell needs (Ctrl+C, Ctrl+D, Ctrl+Z, Alt+B and so on) cannot be assigned to an action, which is why they always reach the remote program.',
      },
    ],
  },
  {
    id: 'sftp',
    title: 'SFTP file manager',
    blocks: [
      {
        type: 'p',
        text: 'The file manager button at the right of the tab bar (or %files.toggle%) opens a panel for the focused pane. It uses the **same connection** as the terminal, so it needs no extra login, and it works only while that pane is connected.',
      },
      { type: 'h', text: 'Browsing and managing files' },
      {
        type: 'ul',
        items: [
          'Folders are listed first; symbolic links are marked. The path bar shows breadcrumbs; click it, or press Ctrl+L, to type a path. Back, Up, Home and Refresh buttons sit next to it; Alt+Left and Alt+Right go back and forward in the history.',
          'Click selects, Ctrl+click and Shift+click extend the selection, Ctrl+A selects all. Double click or Enter opens a folder. Space toggles the row under the cursor.',
          '**New folder**, **Rename** (F2), **Delete** (the Delete key; asks first and removes folders with their contents), **Copy path**, **Refresh** (F5), and **Show hidden files** are available from the toolbar or the context menu (right click, the menu key or Shift+F10). Backspace goes up one level.',
          'Symbolic links are never followed during transfers or deletion.',
        ],
      },
      { type: 'h', text: 'Together with the terminal' },
      {
        type: 'ul',
        items: [
          '**Follow the terminal directory** (the target button next to the path, or %files.follow%): after each `cd` in the terminal the panel shows the same folder. A folder you open in the panel yourself stays until the shell moves again. A folder that cannot be opened over SFTP leaves the panel where it is.',
          'The shell has to report its directory (the escape sequence **OSC 7**). If it does not, the panel says so and offers a small addition for the start file of **bash** or **zsh**: copy it, add it to `~/.bashrc` or `~/.zshrc` on the server and log in again. JumpoSSH does not change files on the server itself. Inside **tmux** the line `set -g allow-passthrough on` is needed in `~/.tmux.conf` as well.',
          'The terminal button next to the path copies the directory of the terminal.',
          '**Open in terminal** in the context menu types a `cd` command for the folder into the terminal; press Enter to run it. While a full-screen program such as an editor is running, the command is copied to the clipboard instead.',
          'After `ssh` to another machine inside the terminal the directory counts as unknown: the panel shows the files of the server you are connected to.',
        ],
      },
      { type: 'h', text: 'Uploading and downloading' },
      {
        type: 'ul',
        items: [
          '**Download** a file or a folder to a place you choose. **Upload** files or a folder with the toolbar or the menu, or **drag them** from your file manager onto the panel.',
          'When names already exist in the target folder, you are asked before they are replaced.',
          'A transfer is written to a temporary `.part` file and renamed when complete, so a failed transfer never leaves a truncated file. Names that collide on case-insensitive systems are refused.',
          'The **transfers** indicator appears in the tab bar as soon as something was transferred. Its list shows progress and the time left, and lets you **cancel**, **retry**, remove an entry or clear the finished ones. At most **3 transfers** run at the same time; the others wait their turn.',
        ],
      },
      { type: 'h', text: 'Edit in an external editor' },
      {
        type: 'p',
        text: 'Select one file and choose **Edit in external editor** from the context menu. The file (up to 20 MB) is downloaded to a private temporary folder and opened with the program your system associates with its type. Every time you save, it is uploaded back automatically. If the file changed on the server after you opened it, it is **not** overwritten: you get a notice and your local copy is kept. Types that the system would run (such as `.exe`, `.bat`, `.ps1`, `.lnk` on Windows and `.desktop` on Linux) are never opened from a server by the system. To use a particular editor (for example Notepad++ or VS Code) for every file, choose it in **Settings → General → Files**; then even those types open in it, because the program only receives the file.',
      },
    ],
  },
  {
    id: 'hotkeys',
    title: 'Hotkeys',
    blocks: [
      {
        type: 'p',
        text: 'Hotkeys work everywhere except while a dialog is open. They are matched by the **physical key**, so they do not depend on the keyboard layout, and they are never sent to the remote program. The table shows your current bindings; it follows any change you make.',
      },
      { type: 'hotkeys' },
      { type: 'h', text: 'Changing a hotkey' },
      {
        type: 'ol',
        items: [
          'Open **Settings** (%settings.open%) and find the **Hotkeys** section.',
          'Press **Change** next to an action and then press the new combination. **Escape** cancels; **Backspace** or **Delete** removes the hotkey of that action.',
          'The new combination is checked at once. It must contain **Ctrl** or **Alt** (function keys F1 to F12 may be used alone). Combinations the terminal or the system needs are refused with a reason: for example Ctrl+C, Ctrl+D, Ctrl+Z, Alt+letter, F5, F11, F12 and Alt+F4.',
          'When another action already uses the combination, you are told which one and can **swap** the two or cancel; two actions never share a combination.',
          '**Reset** puts one action back to its default, **Reset all to defaults** restores everything.',
        ],
      },
      {
        type: 'note',
        text: 'The "go to tab" row covers all nine tabs: press a digit with the modifiers you want and the other digits follow. Your choices are stored in the web view of the program, on this computer only. Ctrl+click on a link and the keys inside the file manager list are fixed.',
      },
    ],
  },
  {
    id: 'security',
    title: 'Passwords and security',
    blocks: [
      { type: 'h', text: 'Where passwords are kept' },
      {
        type: 'ul',
        items: [
          'Passwords live in the **system credential store** (Windows Credential Manager, or a Secret Service provider such as GNOME Keyring or KWallet on Linux). The settings file `servers.json` holds names, addresses and references to the passwords by row ID, never the passwords themselves.',
          'Without a credential store (a Linux session with no Secret Service, or the variable `JUMPOSSH_NO_KEYRING=1`), passwords are stored **in plain text** in `servers.json`. The program shows a warning banner when that is the case. Installing and unlocking a keyring and restarting the program moves them there.',
          'If the store cannot be read (for example a locked keyring), a password is treated as unreadable, not as empty: saving the list never deletes it. A password is removed only when you clear it or delete its row.',
          'The interface never receives saved passwords; they are read from the store when needed and cached in memory for the run.',
        ],
      },
      { type: 'h', text: 'Host keys' },
      {
        type: 'p',
        text: 'Server keys are checked against `~/.ssh/known_hosts`, the same file OpenSSH uses. A new key needs your confirmation, a changed key is refused until you replace it explicitly (see "Connecting").',
      },
      { type: 'h', text: 'Export, import and backups' },
      {
        type: 'ul',
        items: [
          '**Settings, Backup, Export** writes servers, groups and routes to a JSON file. Tick **Include passwords** and enter a passphrase (at least 8 characters) to put passwords in as well: such a file is fully encrypted (scrypt and AES-256-GCM). Without a passphrase the file contains no passwords.',
          '**Import** can **add to the current list** (duplicates are skipped, identical routes and groups are merged, the default route is taken only if you have none) or **replace the current list**. Every row is validated like in the editor. Before a replace, a copy `servers.json.bak-YYYYMMDD-HHMMSS` is saved in the settings folder (the 5 latest are kept) and is shown in the result; passwords are never put in that copy.',
          '**Import from ~/.ssh/config** reads `Host` blocks without wildcards (each alias becomes a server) with `HostName`, `User`, `Port`, `IdentityFile` and `ProxyJump` (identical chains become one route) and follows `Include`. `ProxyCommand` and `Match` are not supported: such hosts are imported without them and the skipped items are reported as warnings.',
        ],
      },
      {
        type: 'note',
        text: 'Updates are verified with SHA-256 sums and, in release builds, an ed25519 signature of the update manifest, so a forged manifest is rejected.',
      },
    ],
  },
  {
    id: 'updates',
    title: 'Updates',
    blocks: [
      {
        type: 'p',
        text: '**Settings, General** holds the option to check for updates at startup and a **Check now** button. Updates work out of the box: the program asks the official GitHub address, which you can replace with your own (an https link to the manifest file) only for a mirror or a fork. When a newer version exists, a button appears in the sidebar and the update dialog shows what is new.',
      },
      {
        type: 'ul',
        items: [
          'The manifest lists the version and, for each platform, the files with their SHA-256 sums. In release builds the manifest must also carry a valid ed25519 signature, otherwise it is rejected. The download goes to a private per-user cache folder, is verified, and then replaces the program.',
          'Installing **restarts** the program. When connections are open, the dialog tells you how many will be closed and asks for a second confirmation ("Install and restart anyway").',
          'If the program folder cannot be written to, on Windows the installer is started instead.',
          'Installations that cannot update themselves (for example a `.deb` or `.rpm` package) say so; update them with your package manager or download the new version from the project page.',
        ],
      },
    ],
  },
  {
    id: 'links',
    title: 'Single instance and links',
    blocks: [
      {
        type: 'p',
        text: 'Only one JumpoSSH runs per user. Starting it again brings the running window to the front instead of opening a second window, so two copies never write the same settings file.',
      },
      {
        type: 'p',
        text: 'The address `jumpossh://connect/<name-or-id>` opens a **saved** server by its name or ID: use it in a bookmark, a script or a launcher. The program connects to it in a new tab. An unknown or ambiguous name is ignored: the program never guesses which server you meant. The link scheme is registered by the Windows installer and by the `.desktop` file of the Linux packages.',
      },
    ],
  },
  {
    id: 'settings',
    title: 'Settings, command line and troubleshooting',
    blocks: [
      { type: 'h', text: 'Where settings live' },
      {
        type: 'p',
        text: 'The folder with `servers.json` is chosen in this order: the folder in the `JUMPOSSH_DIR` environment variable; the folder of the program itself, if `servers.json` is there (**portable mode**: copy the program and the file to a USB stick); otherwise `%APPDATA%\\jumpossh` on Windows or `~/.config/jumpossh` on Linux. The **folder** button in the sidebar opens it. The file is written atomically, and a file written by a newer version of the program is never modified.',
      },
      {
        type: 'p',
        text: 'Interface preferences (theme, language, hotkeys, font size, recent quick connections, the tab layout) are kept by the web view of the program, not in `servers.json`.',
      },
      { type: 'h', text: 'Environment variables and the command line' },
      {
        type: 'table',
        head: ['Name', 'Purpose'],
        rows: [
          ['`JUMPOSSH_DIR`', 'Use this folder for the settings instead of the default one.'],
          ['`JUMPOSSH_KNOWN_HOSTS`', 'Use this `known_hosts` file instead of `~/.ssh/known_hosts`.'],
          ['`JUMPOSSH_NO_KEYRING=1`', 'Do not use the system credential store; passwords stay in `servers.json`.'],
          ['`--purge-secrets`', 'Command-line flag used by the uninstaller: deletes the passwords saved by the program from the credential store and exits without opening a window.'],
        ],
      },
      { type: 'h', text: 'Troubleshooting' },
      {
        type: 'ul',
        items: [
          '**The connection hangs or times out.** Check every hop: the failure strip names the failing one. A server that accepts the TCP connection but never answers the SSH handshake is reported as a timeout. Check the address, the port and the firewall.',
          '**"Login not accepted" / wrong key.** Check the user, the password or the key file in the server editor. Automatic login tries the SSH agent, then the default keys, then the password. With **Key only**, make sure the key file path is right and enter its passphrase when asked.',
          '**Host key changed.** Either the server was reinstalled or someone is impersonating it. Verify the new fingerprint through another channel, then use **Replace host key...**.',
          '**A wrong password keeps being tried?** It does not: automatic reconnect only retries network errors and timeouts.',
          '**The terminal is garbled, empty or flickers.** Turn off **Hardware rendering** in Settings, Terminal.',
          '**"Passwords are stored unprotected" on Linux.** Install and unlock GNOME Keyring or KWallet, then restart the program.',
          '**A hotkey does nothing.** Dialogs block hotkeys while they are open; also check **Settings, Hotkeys** in case it was changed or removed.',
          '**The window does not open on Windows.** Install the Microsoft Edge WebView2 Runtime.',
        ],
      },
    ],
  },
]
