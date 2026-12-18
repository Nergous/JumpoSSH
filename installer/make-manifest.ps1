# Builds the update manifest (latest.json) for a release: asset URLs plus SHA-256 sums.
# Publish latest.json and the files it points to over https; the app's update address is the URL of latest.json.
# Usage: powershell -ExecutionPolicy Bypass -File installer\make-manifest.ps1 -BaseUrl https://example.com/jumpossh/1.1.0 [-Notes "text"] [-KeyFile installer\update-private.key]
param(
    [Parameter(Mandatory)][string]$BaseUrl,
    [string]$Notes = '',
    [string]$Version,
    # Private key made by `go run ./tools/signmanifest keygen -out installer`: also writes dist\latest.json.sig.
    [string]$KeyFile = ''
)
$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
if (-not $Version) { $Version = (Get-Content (Join-Path $root 'VERSION') -Raw).Trim() }
$BaseUrl = $BaseUrl.TrimEnd('/')
if ($BaseUrl -notmatch '^https://') { throw 'BaseUrl must be https' }

function Sum($path) { (Get-FileHash -Algorithm SHA256 -LiteralPath $path).Hash.ToLower() }

$assets = [ordered]@{}
$exe = Join-Path $root 'JumpoSSH.exe'
$setup = Join-Path $root "dist\jumpossh-setup-$Version.exe"
if ((Test-Path $exe) -and (Test-Path $setup)) {
    # The program is replaced in place from a copy of the exe published next to the installer.
    $assets['windows-amd64'] = [ordered]@{
        url = "$BaseUrl/JumpoSSH-$Version.exe"; sha256 = Sum $exe
        installerUrl = "$BaseUrl/jumpossh-setup-$Version.exe"; installerSha256 = Sum $setup
    }
}
$bin = Join-Path $root 'dist\jumpossh'
if (Test-Path $bin) {
    $assets['linux-amd64'] = [ordered]@{ url = "$BaseUrl/jumpossh-$Version-linux-amd64"; sha256 = Sum $bin }
}
if ($assets.Count -eq 0) { throw 'no build artifacts found: run installer\build-installer.ps1 first' }

$manifest = [ordered]@{ version = $Version; notes = $Notes; assets = $assets }
$out = Join-Path $root 'dist\latest.json'
New-Item -ItemType Directory -Force (Split-Path $out) | Out-Null
[IO.File]::WriteAllText($out, ($manifest | ConvertTo-Json -Depth 5), (New-Object System.Text.UTF8Encoding($false)))
if (Test-Path $exe) { Copy-Item $exe (Join-Path $root "dist\JumpoSSH-$Version.exe") -Force }
Write-Host "wrote $out"
if ($KeyFile) {
    if (-not (Test-Path -LiteralPath $KeyFile)) { throw "key file not found: $KeyFile" }
    Push-Location $root
    try {
        go run ./tools/signmanifest sign -key $KeyFile -in $out
        if ($LASTEXITCODE -ne 0) { throw 'signing the manifest failed' }
    } finally { Pop-Location }
    Write-Host "publish $out.sig next to latest.json"
} elseif (Test-Path (Join-Path $PSScriptRoot 'update-public.key')) {
    Write-Warning 'installer\update-public.key exists, so builds only trust signed manifests: pass -KeyFile to sign this one.'
}