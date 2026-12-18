# Checks against the real window

Scripts that drive the **real** application window (not the demo bridge of `tools/screenshots`) through the
WebView2 debugging port. They use only the debugging protocol: they never move the mouse or press keys on the desktop.

1. Build: `go build -trimpath -tags production -ldflags "-H windowsgui" -o dist-dev/JumpoSSH.exe ./cmd/jumpossh`
   (after `npm run build` in `frontend/`), and `go build -o dist-dev/testsshd.exe ./tools/testsshd`; start `testsshd.exe`.
2. Start the sandboxed app as a background job: `powershell -File tools/realwindow/start.ps1`.
   `JUMPOSSH_SANDBOX` gives it its own settings, WebView profile, known_hosts and single-instance lock, so it never
   touches the installed program; `JUMPOSSH_DEBUG_PORT` opens the debugging port (honoured only in a sandboxed run).
3. `node e2e.mjs`: saves servers, opens a direct session and one through a jump host, checks the clipboard and
   the window controls. Run it once per fresh start of the app.

Note: a program built inside a folder that carries a Low integrity label (some sandboxed environments) runs with low rights and cannot open Explorer or ordinary folders. Build outside it (for example into %USERPROFILE%\jumpossh-dev) to try file dialogs, the folder button and the like by hand.
