# Changelog

## Unreleased

## [0.1.0-preview.2] - 2026-12-22

- Add the `-emit-app-state-on-full-sync` bridge flag, which emits app state events (such as pinned, archived and muted chats) from the full sync after pairing instead of only storing them.
- Add `SetProfilePhotoAsync` to set or remove the profile photo of the linked account.
- Update the bridge dependencies (golang.org/x/net 0.65.0, go.mau.fi/util 0.12.0, modernc.org/sqlite 1.64.0) and the xunit.v3 test runner.

## [0.1.0-preview.1] - 2026-11-30

First preview. The client has been tested against the bridge with synthetic data, but not yet with a live WhatsApp account.

- License the original source and managed NuGet package under Zero-Clause BSD (0BSD).
- Add the .NET 11 client and Go bridge for session status, QR pairing, connection management, and sending text messages.
- Stream live text events and expose cached contacts, joined groups, and group details.
- Add JPEG and PNG sending with optional captions.
- Add group settings, community links, invite links, and group exit.
- Add group participant updates, join requests, topic changes, and community queries.
- Add group and community creation, group photos, invite messages, and full group metadata.
- Add presence updates, read receipts, message ID generation, socket reset, and call rejection.
- Add account and status privacy, blocklist management, and user device lookups.
- Track method parity against the pinned Whatsmeow client.
- Complete `Connect`, `ConnectContext`, `GetQRChannel`, `AddEventHandler`, `SendMessage`, `Upload`, and `SetGroupPhoto` with `ConnectDeviceAsync`, `ConnectContextAsync`, `GetQrChannelAsync`, `AddEventHandlerAsync`, `SendMessageAsync`, and `UploadAsync`.
- Remove the 4 MiB client limit from `SetGroupPhotoAsync`. Photos are sent as a binary body.
- Add QR channel errors, timeouts, and passkey details to `PairingUpdate`.
- Check the pinned Whatsmeow client daily for new, removed, deprecated, and changed methods.
- Bridge every exported Whatsmeow `Client` method except `DangerousInternals`, including user and business lookups, session and push settings, newsletters, message builders and encryption, receipts, media downloads, app state, proxies, and HTTP clients.
- Publish releases with the NuGet package, bridge archives for Linux, macOS, and Windows on x64 and Arm64, the vendored source archive, and checksums. Add a `-version` flag to the bridge.
- Return HTTP 422 when a message has no downloadable media.
- Add upstream event handlers with IDs, handlers that report success to Whatsmeow, and handler removal. `AddEventHandlerAsync` now returns a registration with the upstream handler ID.
- Add verification for a NuGet consumer in framework-dependent and Native AOT modes.
