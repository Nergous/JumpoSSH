# Publishes the signed update manifest of a GitHub release: downloads the release files (the very files
# users will download), writes latest.json with their SHA-256 sums, signs it with the private key on this
# computer and uploads latest.json and latest.json.sig to the same release.
# The app's update address is then
#   https://github.com/<owner>/<repo>/releases/latest/download/latest.json
# (GitHub redirects "latest" to the release marked as latest; the signature is fetched from <address>.sig).
# Requires: gh (logged in), go, installer\update-private.key.
# Usage: powershell -ExecutionPolicy Bypass -File installer\publish-update.ps1 [-Tag v1.0.1] [-Repo Nergous/JumpoSSH]
param(
    [string]$Tag = '',
    [string]$Repo = 'Nergous/JumpoSSH',
    [string]$KeyFile = '',
    [string]$Notes = ''
)
$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
if (-not $Tag) { $Tag = 'v' + (Get-Content (Join-Path $root 'VERSION') -Raw).Trim() }
$Version = $Tag.TrimStart('v')
if (-not $KeyFile) { $KeyFile = Join-Path $PSScriptRoot 'update-private.key' }
if (-not (Test-Path -LiteralPath $KeyFile)) { throw "private key not found: $KeyFile (go run ./tools/signmanifest keygen -out installer)" }

$work = Join-Path $root "dist\update-$Version"   # dist\ is git-ignored
Remove-Item -Recurse -Force $work -ErrorAction SilentlyContinue
New-Item -ItemType Directory -Force $work | Out-Null

$setupName = "jumpossh-setup-$Version.exe"
gh release download $Tag -R $Repo -D $work -p 'JumpoSSH.exe' -p $setupName -p 'jumpossh'
if ($LASTEXITCODE -ne 0) { throw 'downloading the release files failed' }

if (-not $Notes) {
    $body = (gh release view $Tag -R $Repo --json body -q .body) -join "`n"
    $Notes = (($body -split '### Downloads')[0]).Trim()
}

function Sum($name) { (Get-FileHash -Algorithm SHA256 -LiteralPath (Join-Path $work $name)).Hash.ToLower() }
$base = "https://github.com/$Repo/releases/download/$Tag"
$manifest = [ordered]@{
    version = $Version
    notes   = $Notes
    assets  = [ordered]@{
        'windows-amd64' = [ordered]@{
            url = "$base/JumpoSSH.exe"; sha256 = Sum 'JumpoSSH.exe'
            installerUrl = "$base/$setupName"; installerSha256 = Sum $setupName
        }
        'linux-amd64' = [ordered]@{ url = "$base/jumpossh"; sha256 = Sum 'jumpossh' }
    }
}
$out = Join-Path $work 'latest.json'
[IO.File]::WriteAllText($out, ($manifest | ConvertTo-Json -Depth 5), (New-Object Text.UTF8Encoding($false)))

Push-Location $root
try {
    go run ./tools/signmanifest sign -key $KeyFile -in $out
    if ($LASTEXITCODE -ne 0) { throw 'signing the manifest failed' }
} finally { Pop-Location }

gh release upload $Tag $out "$out.sig" -R $Repo --clobber
if ($LASTEXITCODE -ne 0) { throw 'uploading the manifest failed' }
Write-Host "published. Update address: https://github.com/$Repo/releases/latest/download/latest.json"
