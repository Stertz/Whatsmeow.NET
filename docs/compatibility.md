# Whatsmeow API coverage

The Go bridge pins [Whatsmeow commit c88388f983b4](https://github.com/tulir/whatsmeow/tree/c88388f983b4) in [go.mod](../sidecar/go.mod). The bridge serves one stored device on a versioned loopback HTTP interface. Use a dedicated state directory and port for each device.

| .NET operation | Upstream operation | Current behavior |
| --- | --- | --- |
| `GetStatusAsync` | `IsConnected`, `IsLoggedIn` | Returns the bridge's view of the current connection and pairing state. |
| `PairWithQrAsync` | `GetQRChannel`, `ConnectContext` | Streams QR values and a final result. Render codes in a trusted local interface. |
| `ConnectAsync` | `ConnectContext` | Starts a connection for a stored device. Check `IsLoggedIn` before sending. |
| `DisconnectAsync` | `Disconnect` | Disconnects while retaining the stored device. |
| `SendTextAsync` | `SendMessage` | Sends a text payload to a JID and returns the confirmed message ID and timestamp. |
| `SendImageAsync` | `Upload`, `SendMessage` | Uploads and sends a JPEG or PNG with an optional caption. The bridge accepts up to 4 MiB per image. |
| `WatchTextMessagesAsync` | `AddEventHandler`, `events.Message` | Streams live conversation and extended text messages. Events identified as replayed or historical are omitted. |
| `GetContactsAsync` | `ContactStore.GetAllContacts` | Returns cached names for the paired device, even while disconnected. |
| `GetJoinedGroupsAsync` | `GetJoinedGroups` | Lists groups for an authenticated device, with participants and basic settings. |
| `GetGroupInfoAsync` | `GetGroupInfo` | Reads the metadata and participants of a group by JID. |

Connection and send operations can return HTTP 409 while another bridge operation is in progress. A timeout, cancellation, or upstream error can leave a send outcome uncertain. Reconcile the outcome before submitting that message again.

Text streams deliver events while the subscription is active. Reopen the stream after an unexpected end or a slow-consumer overrun. The bridge keeps no replay history for a subscriber. Use the chat JID and message ID to deduplicate events in your application.

Media downloads, additional attachment types, group mutations, and additional WhatsApp events are future API slices.
