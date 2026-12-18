# Builds JumpoSSH.exe and dist\jumpossh-setup-<version>.exe.
# The version comes from the VERSION file (override with -Version for a test build).
# Usage: powershell -ExecutionPolicy Bypass -File installer\build-installer.ps1 [-Version 1.2.3]
param(
    [string]$Version = '',
    # A build without installer\update-public.key accepts unsigned update manifests (anyone who
    # controls the manifest address can then push code to every client): allowed only for test builds.
    [switch]$AllowUnsigned,
    # Thumbprint of a code signing certificate in the user's store: JumpoSSH.exe and the setup
    # program are signed with signtool (SmartScreen trusts signed files). Optional.
    [string]$CodeSignThumbprint = ''
)

$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
Set-Location $root
if (-not $Version) { $Version = (Get-Content (Join-Path $root 'VERSION') -Raw).Trim() }
& (Join-Path $PSScriptRoot 'sync-version.ps1')

Write-Host '== frontend (npm ci, typecheck, tests, vite build)'
Push-Location frontend
try {
    if (-not (Test-Path node_modules)) { npm.cmd ci; if ($LASTEXITCODE -ne 0) { throw 'npm ci failed' } }
    npm.cmd test; if ($LASTEXITCODE -ne 0) { throw 'frontend tests failed' }
    npm.cmd run build; if ($LASTEXITCODE -ne 0) { throw 'frontend build failed' }
} finally { Pop-Location }

Write-Host '== tests'
go test ./...
if ($LASTEXITCODE -ne 0) { throw 'tests failed' }

Write-Host '== exe resources (icon, manifest, version -> rsrc_windows_amd64.syso)'
go generate ./...
if ($LASTEXITCODE -ne 0) { throw 'go generate failed' }

Write-Host '== JumpoSSH.exe'
# installer\update-public.key (see tools\signmanifest) makes the build accept only signed update manifests.
$ldflags = "-s -w -H windowsgui -X jumpossh/internal/app.version=$Version"
$pubKeyFile = Join-Path $PSScriptRoot 'update-public.key'
if (Test-Path $pubKeyFile) {
    $ldflags += " -X jumpossh/internal/app.updatePublicKey=" + (Get-Content $pubKeyFile -Raw).Trim()
    Write-Host 'update manifests must be signed (installer\update-public.key)'
} elseif ($AllowUnsigned) {
    Write-Warning 'TEST BUILD: no installer\update-public.key, this build accepts unsigned update manifests.'
} else {
    throw 'installer\update-public.key is missing: a release must only trust signed update manifests (make one with `go run ./tools/signmanifest keygen -out installer`). Pass -AllowUnsigned for a test build.'
}

function Sign-File($path) {
    if (-not $CodeSignThumbprint) { return }
    $signtool = (Get-Command signtool -ErrorAction SilentlyContinue).Source
    if (-not $signtool) { throw 'signtool not found (Windows SDK) but -CodeSignThumbprint was given' }
    & $signtool sign /sha1 $CodeSignThumbprint /fd SHA256 /tr http://timestamp.digicert.com /td SHA256 $path
    if ($LASTEXITCODE -ne 0) { throw "signing $path failed" }
}
go build -trimpath -tags desktop,production -ldflags $ldflags -o JumpoSSH.exe ./cmd/jumpossh
if ($LASTEXITCODE -ne 0) { throw 'go build failed' }

# Files built from a restricted (sandboxed) shell can inherit a Low integrity label; such an exe
# runs at Low integrity and WebView2 then fails ("resource in use"). Reset the label to Medium.
function Reset-Integrity($path) { icacls $path /setintegritylevel M 2>&1 | Out-Null }
Reset-Integrity (Join-Path $root 'JumpoSSH.exe')
Sign-File (Join-Path $root 'JumpoSSH.exe')

$iscc = (Get-Command iscc -ErrorAction SilentlyContinue).Source
if (-not $iscc) {
    foreach ($p in @("$env:LOCALAPPDATA\Programs\Inno Setup 6\ISCC.exe", "${env:ProgramFiles(x86)}\Inno Setup 6\ISCC.exe", "$env:ProgramFiles\Inno Setup 6\ISCC.exe")) {
        if (Test-Path $p) { $iscc = $p; break }
    }
}
if (-not $iscc) { throw 'Inno Setup 6 not found: winget install JRSoftware.InnoSetup' }

Write-Host '== installer'
& $iscc "/DAppVersion=$Version" installer\jumpossh.iss
if ($LASTEXITCODE -ne 0) { throw 'ISCC failed' }
Reset-Integrity (Join-Path $root "dist\jumpossh-setup-$Version.exe")
Sign-File (Join-Path $root "dist\jumpossh-setup-$Version.exe")
Get-Item "dist\jumpossh-setup-$Version.exe" | Select-Object Name, Length
