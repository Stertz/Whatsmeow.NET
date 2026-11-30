<#
.SYNOPSIS
Builds the Go bridge archives and the corresponding source archive for a release.

.DESCRIPTION
Exports the committed source with git archive, vendors every Go module into it, and builds the bridge from that
vendored copy for each supported platform. Each bridge archive contains the executable, the project license, the
licensing notice, and the license files of every linked Go module. The source archive is the corresponding source
for the GPL-3.0 and MPL-2.0 components.

.EXAMPLE
./scripts/New-ReleaseAssets.ps1 -Version 0.1.0
#>
param(
    [Parameter(Mandatory)][string]$Version,
    [string]$OutputDirectory = 'artifacts/release',
    [string[]]$Platforms = @('linux/amd64', 'linux/arm64', 'darwin/amd64', 'darwin/arm64', 'windows/amd64', 'windows/arm64')
)

$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $true
if ($Version -notmatch '^\d+\.\d+\.\d+(-[0-9A-Za-z.-]+)?$') { throw 'Use a SemVer version without the v prefix.' }

$root = Split-Path -Parent $PSScriptRoot
$output = [IO.Path]::GetFullPath($OutputDirectory, $root)
$work = Join-Path $root 'artifacts/release-work'
foreach ($directory in $output, $work) {
    if (Test-Path -LiteralPath $directory) { Remove-Item -LiteralPath $directory -Recurse -Force }
    New-Item -ItemType Directory -Path $directory | Out-Null
}

# Export the committed tree so that the archives match the tagged source exactly.
$sourceName = "whatsmeow-net-$Version-source"
$source = Join-Path $work $sourceName
New-Item -ItemType Directory -Path $source | Out-Null
$tree = Join-Path $work 'source.tar'
git -C $root archive --format=tar --output $tree HEAD
tar -xf $tree -C $source
Remove-Item -LiteralPath $tree
$sidecar = Join-Path $source 'sidecar'
go -C $sidecar mod vendor
tar -czf (Join-Path $output "$sourceName.tar.gz") -C $work $sourceName

$vendor = Join-Path $sidecar 'vendor'
$licenses = Join-Path $work 'licenses'
$licenseFiles = Get-ChildItem -LiteralPath $vendor -Recurse -File |
    Where-Object Name -Match '^(LICEN[CS]E|COPYING|NOTICE|PATENTS)([.-].*)?$'
foreach ($file in $licenseFiles) {
    $target = Join-Path $licenses ([IO.Path]::GetRelativePath($vendor, $file.FullName))
    New-Item -ItemType Directory -Force -Path (Split-Path -Parent $target) | Out-Null
    Copy-Item -LiteralPath $file.FullName -Destination $target
}
if (!$licenseFiles) { throw 'No license files were found in the vendored modules.' }

foreach ($platform in $Platforms) {
    $os, $arch = $platform -split '/'
    $name = "whatsmeow-bridge-$Version-$os-$arch"
    $stage = Join-Path $work $name
    New-Item -ItemType Directory -Path $stage | Out-Null
    $executable = if ($os -eq 'windows') { 'whatsmeow-bridge.exe' } else { 'whatsmeow-bridge' }

    $env:GOOS, $env:GOARCH, $env:CGO_ENABLED = $os, $arch, '0'
    try {
        go -C $sidecar build -mod=vendor -trimpath -buildvcs=false -ldflags "-s -w -X main.version=$Version" `
            -o (Join-Path $stage $executable) .
    } finally {
        Remove-Item Env:GOOS, Env:GOARCH, Env:CGO_ENABLED
    }

    Copy-Item -LiteralPath (Join-Path $source 'LICENSE') -Destination $stage
    Copy-Item -LiteralPath (Join-Path $sidecar 'NOTICE.md') -Destination $stage
    Copy-Item -LiteralPath $licenses -Destination (Join-Path $stage 'licenses') -Recurse
    if ($os -eq 'windows') {
        [IO.Compression.ZipFile]::CreateFromDirectory($stage, (Join-Path $output "$name.zip"))
    } else {
        tar -czf (Join-Path $output "$name.tar.gz") -C $stage .
    }
}

Get-ChildItem -LiteralPath $output | Select-Object -ExpandProperty Name
