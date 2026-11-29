$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $true
$root = Split-Path -Parent $PSScriptRoot
$outputDirectory = Join-Path $root 'artifacts/coverage'
$report = Join-Path $outputDirectory 'library.cobertura.xml'
New-Item -ItemType Directory -Force $outputDirectory | Out-Null
if (Test-Path -LiteralPath $report) { Remove-Item -LiteralPath $report }
$project = Join-Path $root 'tests/Whatsmeow.NET.Tests/Whatsmeow.NET.Tests.csproj'
$settings = Join-Path $root 'tests/coverage.config.xml'

dotnet test --project $project -c Release --no-build -- `
    --coverage --coverage-output-format cobertura --coverage-output $report --coverage-settings $settings

if (!(Test-Path -LiteralPath $report)) { throw 'The .NET coverage report is missing.' }
[xml]$xml = Get-Content -LiteralPath $report -Raw
$summary = $xml.coverage
$lines = [long]$summary.'lines-valid'
$branches = [long]$summary.'branches-valid'
if ($lines -le 0 -or $branches -le 0) { throw 'The report must contain measured lines and branches.' }

$lineRate = [decimal]$summary.'lines-covered' / $lines
$branchRate = [decimal]$summary.'branches-covered' / $branches
Write-Host ('Library coverage: {0:P2} lines, {1:P2} branches.' -f $lineRate, $branchRate)
if ($lineRate -lt 0.90 -or $branchRate -lt 0.80) {
    throw 'Coverage must reach 90% of lines and 80% of branches.'
}
