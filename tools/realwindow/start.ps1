# Starts the sandboxed real app (own settings, WebView profile, known_hosts, lock; debug port 9333).
# Run it as a background job: it blocks while the app runs. Usage: powershell -File tools/realwindow/start.ps1
Get-Process JumpoSSH -ErrorAction SilentlyContinue | Stop-Process -Force
$root = Resolve-Path (Join-Path $PSScriptRoot '..\..')
$sb = Join-Path $root 'dist-dev\sandbox'
Remove-Item -Recurse -Force $sb -ErrorAction SilentlyContinue
New-Item -ItemType Directory $sb -Force | Out-Null
$env:JUMPOSSH_SANDBOX = $sb; $env:JUMPOSSH_DIR = Join-Path $sb 'cfg'; $env:JUMPOSSH_NO_KEYRING = '1'; $env:JUMPOSSH_DEBUG_PORT = '9333'
& (Join-Path $root 'dist-dev\JumpoSSH.exe')
