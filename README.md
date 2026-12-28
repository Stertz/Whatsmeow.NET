# Whatsmeow.NET

[![Release](https://github.com/Stertz/Whatsmeow.NET/actions/workflows/release.yml/badge.svg?branch=main)](https://github.com/Stertz/Whatsmeow.NET/actions/workflows/release.yml)
[![Upstream API watch](https://github.com/Stertz/Whatsmeow.NET/actions/workflows/upstream-api.yml/badge.svg?branch=main)](https://github.com/Stertz/Whatsmeow.NET/actions/workflows/upstream-api.yml)
[![NuGet](https://img.shields.io/nuget/v/Whatsmeow.NET?logo=nuget&label=NuGet)](https://www.nuget.org/packages/Whatsmeow.NET)
[![GitHub Release](https://img.shields.io/github/v/release/Stertz/Whatsmeow.NET?label=release&logo=github)](https://github.com/Stertz/Whatsmeow.NET/releases)
[![Coverage](https://img.shields.io/badge/coverage-99.7%25-brightgreen?logo=dotnet)](https://github.com/Stertz/Whatsmeow.NET/actions/workflows/release.yml)
[![Whatsmeow API](https://img.shields.io/badge/Whatsmeow_API-135%2F136-brightgreen)](https://github.com/Stertz/Whatsmeow.NET/blob/main/docs/compatibility.md)
[![.NET 11](https://img.shields.io/badge/.NET-11.0-512BD4?logo=dotnet&logoColor=white)](https://dotnet.microsoft.com/)
[![Go 1.27](https://img.shields.io/badge/Go-1.27-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Native AOT](https://img.shields.io/badge/Native_AOT-compatible-512BD4?logo=dotnet&logoColor=white)](https://learn.microsoft.com/dotnet/core/deploying/native-aot/)
[![License: 0BSD](https://img.shields.io/badge/license-0BSD-blue)](https://github.com/Stertz/Whatsmeow.NET/blob/main/LICENSE)

Use [Whatsmeow](https://github.com/tulir/whatsmeow), the Go library for the WhatsApp multidevice API, from .NET applications and APIs. Whatsmeow.NET runs Whatsmeow in a small local bridge process and gives .NET a typed, asynchronous client for it.

> [!IMPORTANT]
> This is an independent project, not affiliated with WhatsApp or Meta. Unofficial clients can break WhatsApp's terms of service, and accounts that use them can be restricted. Test with an account that you can afford to lose.

## Features

- **Near-complete parity.** 135 of the 136 methods of the Whatsmeow `Client` are available, tracked against a [pinned upstream commit](https://github.com/Stertz/Whatsmeow.NET/blob/main/docs/compatibility.md).
- **Messaging.** Send text, images, and any WhatsApp message; build edits, reactions, polls, and revocations; and encrypt or decrypt votes, reactions, and comments.
- **Media.** Upload and download media of any size, including streaming to a `Stream`.
- **Groups, communities, and channels.** Create and administer groups, manage participants and join requests, and follow and post to newsletters.
- **Events.** Receive every Whatsmeow event, or report success so that Whatsmeow only acknowledges the events you handled.
- **Account and session.** Pair with a QR code, a phone code, or a passkey, and manage privacy, the blocklist, presence, push notifications, proxies, and app state.
- **Native AOT.** The client uses source-generated JSON and no runtime reflection.
- **Local by design.** The bridge listens only on `127.0.0.1` and requires a 256-bit token.
- **Upstream watch.** A daily workflow fails when Whatsmeow adds, removes, deprecates, or changes a client method.

## How it works

```text
┌──────────────────────┐   HTTP on 127.0.0.1    ┌──────────────────────────┐            ┌──────────┐
│ Your .NET app        │   with a bearer token  │ whatsmeow-bridge (Go)    │  websocket │          │
│ Whatsmeow.NET client ├───────────────────────►│ Whatsmeow + SQLite store ├───────────►│ WhatsApp │
└──────────────────────┘   JSON and NDJSON      └──────────────────────────┘            └──────────┘
```

The bridge owns the WhatsApp connection and keeps one paired device in a SQLite database. Run one bridge, with its own port and state directory, for each WhatsApp account.

## Install

Install the managed client from [NuGet.org](https://www.nuget.org/packages/Whatsmeow.NET):

```sh
dotnet add package Whatsmeow.NET
```

Each [GitHub release](https://github.com/Stertz/Whatsmeow.NET/releases) also attaches `Whatsmeow.NET.<version>.nupkg` along with the bridge for your platform (`whatsmeow-bridge-<version>-<os>-<arch>` for Linux, macOS, and Windows on x64 and Arm64). Check the download against `SHA256SUMS.txt`. To build the bridge yourself, install the Go toolchain pinned in [sidecar/go.mod](https://github.com/Stertz/Whatsmeow.NET/blob/main/sidecar/go.mod) and run `go -C sidecar build -o whatsmeow-bridge .`.

## Quick start

1. Generate a private token and keep it in your secret store. This example sets it for the current PowerShell session.

   ```powershell
   $env:WHATSMEOW_BRIDGE_TOKEN = [Convert]::ToHexString([Security.Cryptography.RandomNumberGenerator]::GetBytes(32))
   ```

2. Start the bridge with a private state directory.

   ```powershell
   ./whatsmeow-bridge -port 8765 -state-dir ./.local/whatsmeow
   ```

   Add `-emit-app-state-on-full-sync` when your application needs the chat settings that already existed on the phone (pinned, archived and muted chats, among others) as events after pairing. Without it, Whatsmeow stores them and emits only later changes.

3. Pair the device once. The sample prints QR values to your terminal; render each value as a QR code locally and scan it from **Linked devices** on the phone.

   ```powershell
   dotnet run --project samples/Whatsmeow.NET.Sample -- pair
   ```

4. Connect and send a message.

   ```csharp
   using Whatsmeow.NET;

   var token = Environment.GetEnvironmentVariable("WHATSMEOW_BRIDGE_TOKEN")!;
   using var client = new WhatsmeowClient(new Uri("http://127.0.0.1:8765"), token);

   await client.ConnectAsync();
   if (!await client.WaitForConnectionAsync(TimeSpan.FromSeconds(30)))
   {
       throw new InvalidOperationException("The device did not log in.");
   }

   var sent = await client.SendTextAsync("15550100@s.whatsapp.net", "Hello from .NET");
   Console.WriteLine($"Sent {sent.Id} at {sent.Timestamp}");
   ```

Reuse one `WhatsmeowClient` for all calls. Treat QR values, pairing codes, the token, and the state directory as credentials.

## Examples

Read incoming text messages as an async stream:

```csharp
await foreach (var message in client.WatchTextMessagesAsync(cancellationToken))
{
    Console.WriteLine($"{message.SenderJid}: {message.Text}");
}
```

Handle every event, and download the media of incoming messages:

```csharp
using var registration = await client.AddEventHandlerAsync(async (evt, ct) =>
{
    if (evt.Type != "Message")
    {
        return;
    }

    var incoming = WhatsAppIncomingMessage.FromEvent(evt);
    try
    {
        var media = await client.DownloadAnyAsync(incoming.Message, ct);
        Console.WriteLine($"Downloaded {media.Length} bytes from {incoming.Info.Chat}");
    }
    catch (HttpRequestException error) when (error.StatusCode == System.Net.HttpStatusCode.UnprocessableEntity)
    {
        // The message has no downloadable media.
    }
});

await registration.Completion;
```

Send an image with a caption:

```csharp
var image = await File.ReadAllBytesAsync("photo.jpg");
await client.SendImageAsync("15550100@s.whatsapp.net", image, "A caption");
```

Operations that take or return protobuf messages use `WhatsAppProtobuf` values with the message type and encoded bytes. Decode them with the [Whatsmeow protobuf definitions](https://github.com/tulir/whatsmeow/tree/main/proto) and a library such as Google.Protobuf. [The compatibility guide](https://github.com/Stertz/Whatsmeow.NET/blob/main/docs/compatibility.md) lists every operation, its upstream method, data formats, and known differences.

## Deployment

The package supports framework-dependent .NET 11 applications and Native AOT. Native AOT needs the platform toolchain and produces a platform-specific executable.

```sh
dotnet publish samples/Whatsmeow.NET.Sample -c Release -r linux-x64 -p:PublishAot=true -p:NuGetLockFilePath=packages.aot.lock.json
```

Run the bridge as a separate process in either mode, under a dedicated user. Keep the endpoint on loopback, and keep the state directory readable only by the bridge user.

## Development

Read [the repository guidelines](https://github.com/Stertz/Whatsmeow.NET/blob/main/AGENTS.md) before contributing. Run these commands from the repository root:

```sh
dotnet restore Whatsmeow.NET.slnx
dotnet build Whatsmeow.NET.slnx -c Release --no-restore --warnaserror
pwsh -File scripts/Test-Coverage.ps1
dotnet format Whatsmeow.NET.slnx --no-restore --verify-no-changes
go -C sidecar test -mod=readonly ./...
```

`Test-Coverage.ps1` runs the .NET tests and fails below 90% line or 80% branch coverage. GitHub Actions runs the same checks on Linux and Windows and verifies the NuGet package against the bridge in JIT and Native AOT consumers. Public CI needs no WhatsApp account. Changes to shared routes or payloads need tests in both the .NET and Go suites.

Run `pwsh -File scripts/Compare-UpstreamApi.ps1` to list the client methods that Whatsmeow has added, removed, deprecated, or changed since the pin. See [Check for upstream API changes](https://github.com/Stertz/Whatsmeow.NET/blob/main/docs/compatibility.md#check-for-upstream-api-changes).

## Releases

Every push to `main` runs the verification suite. When commits since the last stable release include a `feat`, `fix`, `perf`, or breaking change (`!`), the release workflow computes the next SemVer version (`fix`/`perf` raises the patch, `feat` raises the minor, and `!` raises the major, or minor before `1.0`), builds the package, the bridge for six platforms, and the vendored source archive, publishes a GitHub release with checksums, and pushes the package to [NuGet.org](https://www.nuget.org/packages/Whatsmeow.NET).

NuGet publishing uses [NuGet Trusted Publishing](https://learn.microsoft.com/nuget/nuget-org/trusted-publishing) for `release.yml` and the `nuget` environment when the `NUGET_USERNAME` repository variable is set.

## License

The project source and the NuGet package are licensed under [Zero-Clause BSD (0BSD)](https://github.com/Stertz/Whatsmeow.NET/blob/main/LICENSE). The managed client talks to the bridge over local HTTP and links no Go code.

The bridge executable links Whatsmeow, licensed under [MPL-2.0](https://github.com/tulir/whatsmeow/blob/main/LICENSE), and libsignal, licensed under [GPL-3.0](https://github.com/tulir/libsignal-protocol-go/blob/main/LICENSE). Distribution of the executable must comply with the GPL-3.0. Each release publishes the corresponding source with every Go module vendored, and each bridge archive includes a licensing notice and the licenses of the linked modules.
