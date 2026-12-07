# Builds gofm.exe on this PC, with the Windows metadata (version information,
# manifest, icon), into dist\gofm-<version>\gofm.exe. The version is read from
# main.go.
#
#   powershell -ExecutionPolicy Bypass -File scripts\build-local.ps1 [-Test]
#
# -Test runs the tests first and stops if one fails.
# Needs Go (https://go.dev/dl/), version 1.24 or later: with the default
# GOTOOLCHAIN=auto it downloads by itself the version pinned in go.mod, the one
# used for the releases. Built from a clean copy of a release tag, the executable
# has the same SHA-256 as the one of the GitHub release (the build is reproducible).
# The script prints the SHA-256 at the end.

param([switch]$Test)
$ErrorActionPreference = 'Stop'

$root = Split-Path -Parent (Split-Path -Parent $MyInvocation.MyCommand.Path)
Set-Location $root

if (-not (Get-Command go -ErrorAction SilentlyContinue)) {
    throw 'Go is not installed: get it from https://go.dev/dl/ and open a new window.'
}
$m = Select-String -Path (Join-Path $root 'main.go') -Pattern '^const version = "(.+)"$'
if (-not $m) { throw 'Version not found in main.go.' }
$version = $m.Matches[0].Groups[1].Value

# Uncommitted changes are recorded in the executable ("modified"): it works, but its
# SHA-256 is not the one of the release.
if (Get-Command git -ErrorAction SilentlyContinue) {
    $dirty = git status --porcelain 2>$null
    if ($dirty) {
        Write-Host 'Note: the copy has uncommitted changes, so the SHA-256 will differ from the release.' -ForegroundColor Yellow
    }
}

if ($Test) {
    Write-Host 'Running the tests...'
    go test ./...
    if ($LASTEXITCODE -ne 0) { throw 'The tests failed: nothing was built.' }
}

$out = Join-Path (Join-Path $root 'dist') "gofm-$version"
New-Item -ItemType Directory -Force -Path $out | Out-Null
$exe = Join-Path $out 'gofm.exe'

$oldOS, $oldArch = $env:GOOS, $env:GOARCH
try {
    Write-Host "Building gofm $version..."
    # go-winres runs on this PC: it is built for it, so GOOS/GOARCH are set after it.
    go tool go-winres make --arch amd64 --product-version $version --file-version $version
    if ($LASTEXITCODE -ne 0) { throw 'go-winres failed (Windows metadata).' }
    $env:GOOS, $env:GOARCH = 'windows', 'amd64'
    go build -trimpath '-ldflags=-s -w' -o $exe .
    if ($LASTEXITCODE -ne 0) { throw 'The build failed.' }
}
finally {
    $env:GOOS, $env:GOARCH = $oldOS, $oldArch
    # The resource file is generated for this build only (ignored by git).
    Remove-Item (Join-Path $root 'rsrc_windows_*.syso') -ErrorAction SilentlyContinue
}

$hash = (Get-FileHash -Algorithm SHA256 $exe).Hash.ToLower()
Write-Host ''
Write-Host "Built: $exe" -ForegroundColor Green
Write-Host "SHA-256: $hash"
