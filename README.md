# Whatsmeow.NET

An independent .NET 11 library for using [Whatsmeow](https://github.com/tulir/whatsmeow) from .NET applications and APIs. The library calls a local Go bridge that owns the WhatsApp connection and persists its device in SQLite. See the [supported methods](docs/compatibility.md). This project is unaffiliated with WhatsApp or Meta.

## Run the bridge

Install the Go toolchain pinned in [sidecar/go.mod](sidecar/go.mod). Generate a private token and save it in your secret store. The sample below generates one for the current PowerShell session.

```powershell
$env:WHATSMEOW_BRIDGE_TOKEN = [Convert]::ToHexString([Security.Cryptography.RandomNumberGenerator]::GetBytes(32))
go -C sidecar run -mod=readonly . -port 8765 -state-dir (Join-Path $PWD '.local/whatsmeow')
```

Set the same token in the consumer environment. Keep the endpoint on loopback and the state directory readable only by the bridge user. In a second shell, run the status sample with `dotnet run --project samples/Whatsmeow.NET.Sample`. Append `-- pair` to print QR values to your private terminal, render the value locally as a QR code, and scan it from **Linked devices**. Treat QR values, tokens, and the device store as credentials.

```csharp
using Whatsmeow.NET;

using var client = new WhatsmeowClient(new Uri("http://127.0.0.1:8765"), bridgeToken);
var status = await client.GetStatusAsync(cancellationToken);
```

Reuse the client across calls. For a stored device, call `ConnectAsync` and wait for `IsLoggedIn` before calling `SendTextAsync`.

Use `WatchTextMessagesAsync` to consume live text as an async stream. Use `GetContactsAsync` for cached contacts and `GetJoinedGroupsAsync` or `GetGroupInfoAsync` for group metadata.

## Deployment modes

The same managed package supports a framework-dependent .NET 11 consumer and is designed for Native AOT. Set `PublishAot` on the executable project or pass it at publish time. Native AOT requires a platform toolchain and produces a platform-specific executable that can run without a separate .NET installation. Run the Go bridge as a separate process in either mode.

```sh
dotnet publish samples/Whatsmeow.NET.Sample -c Release -r linux-x64 -p:PublishAot=true -p:NuGetLockFilePath=packages.aot.lock.json
```

## Contributing

See [the repository guidelines](AGENTS.md). Run a Release build before executing `pwsh -File scripts/Test-Coverage.ps1`. GitHub Actions uses the same coverage check and verifies the .NET package against the bridge using a fresh device store. Public CI needs no WhatsApp account.

Run the matching Go contract tests with `go -C sidecar test -mod=readonly ./...`. Changes to shared routes or payloads need corresponding tests in both suites.

Run `pwsh -File scripts/Compare-UpstreamApi.ps1` to list the `Client` methods that Whatsmeow has added, removed, deprecated, or changed since the pin. The **Upstream API watch** workflow runs the same check every day and fails when the API changes. See [Check for upstream API changes](docs/compatibility.md#check-for-upstream-api-changes).

For release automation, configure NuGet Trusted Publishing for the `release.yml` workflow and the `nuget` GitHub environment. Set the `NUGET_USERNAME` environment variable in GitHub Actions settings. A version tag triggers verification before publishing the tested managed package.

## License

The original project source and the managed NuGet package are licensed under [Zero-Clause BSD (0BSD)](LICENSE). The managed client communicates with the Go bridge over local HTTP.

The Go bridge links upstream components under their respective licenses. Whatsmeow uses [MPL-2.0](https://github.com/tulir/whatsmeow/blob/c88388f983b4/LICENSE) and libsignal uses [GPL-3.0](https://github.com/tulir/libsignal-protocol-go/blob/v0.2.2/LICENSE). Distribution of the linked Go executable must comply with GPLv3 and applicable third-party terms, including the corresponding source requirements.
