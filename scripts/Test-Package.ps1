param(
    [Parameter(Mandatory)][string]$PackageDirectory,
    [Parameter(Mandatory)][string]$PackageVersion,
    [Parameter(Mandatory)][string]$Bridge
)

$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $true
$root = Split-Path -Parent $PSScriptRoot
$feed = [Security.SecurityElement]::Escape((Resolve-Path -LiteralPath $PackageDirectory).Path)
$bridgeExecutable = (Resolve-Path -LiteralPath $Bridge).Path
$smoke = Join-Path $root ('artifacts/package-smoke-' + [Guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Path $smoke | Out-Null
$project = Join-Path $smoke 'Smoke.csproj'
$config = Join-Path $smoke 'NuGet.Config'
$packages = Join-Path $smoke '.packages'
Copy-Item -LiteralPath (Join-Path $root 'tests/PackageSmoke/Program.cs') -Destination $smoke
@"
<Project Sdk="Microsoft.NET.Sdk">
  <PropertyGroup>
    <TargetFramework>net11.0</TargetFramework>
    <OutputType>Exe</OutputType>
    <ImplicitUsings>enable</ImplicitUsings>
    <Nullable>enable</Nullable>
    <TreatWarningsAsErrors>true</TreatWarningsAsErrors>
    <ManagePackageVersionsCentrally>false</ManagePackageVersionsCentrally>
    <RestorePackagesWithLockFile>false</RestorePackagesWithLockFile>
    <JsonSerializerIsReflectionEnabledByDefault>false</JsonSerializerIsReflectionEnabledByDefault>
  </PropertyGroup>
  <ItemGroup>
    <PackageReference Include="Whatsmeow.NET" Version="[$PackageVersion]" />
  </ItemGroup>
</Project>
"@ | Set-Content -LiteralPath $project
@"
<configuration>
  <packageSources>
    <clear />
    <add key="local" value="$feed" />
    <add key="nuget.org" value="https://api.nuget.org/v3/index.json" />
  </packageSources>
  <packageSourceMapping>
    <packageSource key="local"><package pattern="Whatsmeow.NET" /></packageSource>
    <packageSource key="nuget.org"><package pattern="*" /></packageSource>
  </packageSourceMapping>
</configuration>
"@ | Set-Content -LiteralPath $config

dotnet publish $project -c Release --self-contained false -o (Join-Path $smoke 'jit') `
    "-p:RestoreConfigFile=$config" "-p:RestorePackagesPath=$packages"
$rid = [Runtime.InteropServices.RuntimeInformation]::RuntimeIdentifier
dotnet publish $project -c Release -r $rid -p:PublishAot=true -o (Join-Path $smoke 'aot') `
    "-p:RestoreConfigFile=$config" "-p:RestorePackagesPath=$packages"

$token = [Convert]::ToHexString([Security.Cryptography.RandomNumberGenerator]::GetBytes(32))
$start = [Diagnostics.ProcessStartInfo]::new($bridgeExecutable)
$start.UseShellExecute = $false
$start.CreateNoWindow = $true
$start.RedirectStandardError = $true
$start.Environment['WHATSMEOW_BRIDGE_TOKEN'] = $token
foreach ($argument in @('-port', '0', '-state-dir', (Join-Path $smoke 'device'))) {
    $start.ArgumentList.Add($argument)
}

$previousToken = $env:WHATSMEOW_BRIDGE_TOKEN
$previousUrl = $env:WHATSMEOW_BRIDGE_URL
$process = [Diagnostics.Process]::Start($start)
try {
    $ready = $process.StandardError.ReadLineAsync().WaitAsync([TimeSpan]::FromSeconds(15)).GetAwaiter().GetResult()
    if ($ready -notmatch 'Whatsmeow bridge listening on (http://127\.0\.0\.1:\d+)$') {
        throw "The Go bridge did not start. $ready"
    }

    $env:WHATSMEOW_BRIDGE_TOKEN = $token
    $env:WHATSMEOW_BRIDGE_URL = $Matches[1]
    dotnet (Join-Path $smoke 'jit/Smoke.dll')
    $nativeName = if ($IsWindows) { 'aot/Smoke.exe' } else { 'aot/Smoke' }
    & (Join-Path $smoke $nativeName)
    Write-Host 'JIT and AOT package consumers reached the Go bridge.'
} finally {
    $env:WHATSMEOW_BRIDGE_TOKEN = $previousToken
    $env:WHATSMEOW_BRIDGE_URL = $previousUrl
    if (!$process.HasExited) {
        $process.Kill()
        $process.WaitForExit()
    }
    $process.Dispose()
}
