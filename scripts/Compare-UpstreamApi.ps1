<#
.SYNOPSIS
Compares the pinned Whatsmeow Client API with another upstream version.

.DESCRIPTION
Lists new, removed, newly deprecated, and changed Client methods, annotated with their status in
docs/upstream-methods.tsv. Use -FailOnChange to make the command fail when the API changed.

.EXAMPLE
./scripts/Compare-UpstreamApi.ps1
./scripts/Compare-UpstreamApi.ps1 -Version v0.0.0-20261127144454-3fe87b230cba -FailOnChange
#>
param(
    [string]$Version = 'latest',
    [string]$OutputPath = 'artifacts/upstream-api.md',
    [switch]$FailOnChange
)

$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $true
$root = Split-Path -Parent $PSScriptRoot
$module = 'go.mau.fi/whatsmeow'
$pinned = (go -C (Join-Path $root 'sidecar') list -mod=readonly -m -f '{{.Version}}' $module).Trim()
$work = New-Item -ItemType Directory -Force (Join-Path $root 'artifacts/upstream-api-work')
$report = [IO.Path]::GetFullPath($OutputPath, $root)
$inventory = Join-Path $root 'docs/upstream-methods.tsv'
New-Item -ItemType Directory -Force (Split-Path -Parent $report) | Out-Null

Push-Location -LiteralPath $work.FullName
try {
    $before = go mod download -json "$module@$pinned" | ConvertFrom-Json
    $after = go mod download -json "$module@$Version" | ConvertFrom-Json
    # Build the tool because go run replaces the program's exit code with 1.
    $tool = Join-Path $work.FullName ($IsWindows ? 'upstream-api.exe' : 'upstream-api')
    go build -o $tool (Join-Path $PSScriptRoot 'upstream-api.go')
    $PSNativeCommandUseErrorActionPreference = $false
    & $tool -pinned-dir $before.Dir -target-dir $after.Dir `
        -pinned-version $before.Version -target-version $after.Version -inventory $inventory -fail-on-change |
        Set-Content -LiteralPath $report -Encoding utf8
    $exitCode = $LASTEXITCODE
} finally {
    Pop-Location
}

# Exit code 3 means that the comparison succeeded and found API changes.
if ($exitCode -notin 0, 3) { throw "The upstream API comparison failed with exit code $exitCode." }
Get-Content -LiteralPath $report
if ($exitCode -eq 3 -and $FailOnChange) {
    throw "The Whatsmeow Client API changed between $($before.Version) and $($after.Version). See $report."
}
