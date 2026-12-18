# Writes the version from the VERSION file (the single source) into the files that must carry it
# as plain text: build/windows/versioninfo.json and frontend/package.json.
# Everything else reads VERSION at build time. A Go test (version_test.go) fails when they drift.
# Usage: powershell -ExecutionPolicy Bypass -File installer\sync-version.ps1
$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
$ver = (Get-Content (Join-Path $root 'VERSION') -Raw).Trim()
if ($ver -notmatch '^(\d+)\.(\d+)\.(\d+)$') { throw "VERSION must look like 1.2.3, got '$ver'" }
$maj, $min, $pat = [int]$Matches[1], [int]$Matches[2], [int]$Matches[3]

$utf8 = New-Object System.Text.UTF8Encoding($false)
function Update-File($path, [scriptblock]$edit) {
    $old = [IO.File]::ReadAllText($path)
    $new = & $edit $old
    if ($new -ne $old) { [IO.File]::WriteAllText($path, $new, $utf8); Write-Host "updated $path" }
}

Update-File (Join-Path $root 'build\windows\versioninfo.json') {
    param($t)
    $t = [regex]::Replace($t, '"Major":\s*\d+, "Minor":\s*\d+, "Patch":\s*\d+', "`"Major`": $maj, `"Minor`": $min, `"Patch`": $pat")
    $t = [regex]::Replace($t, '("(?:File|Product)Version": ")[^"]*(")', "`${1}$ver`${2}")
    $t
}
Update-File (Join-Path $root 'frontend\package.json') {
    param($t)
    [regex]::Replace($t, '("version":\s*")[^"]*(")', "`${1}$ver`${2}", 1)
}
Write-Host "version $ver"