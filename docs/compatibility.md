# Whatsmeow API coverage

The Go bridge pins [Whatsmeow commit c88388f983b4](https://github.com/tulir/whatsmeow/tree/c88388f983b4) in [go.mod](../sidecar/go.mod). The bridge serves one stored device on a versioned loopback HTTP interface. Use a dedicated state directory and port for each device.

[The method inventory](upstream-methods.tsv) tracks all 136 exported methods of the pinned Go client: 135 are complete and 1 is excluded. Complete entries expose the operation through a public .NET method. Excluded entries are intentionally not bridged; [Known differences](#known-differences) explains why. Go tests compare the inventory to the pinned method set, and .NET tests verify the listed public bindings.

## Connection, pairing, and events

| .NET operation | Upstream operation | Current behavior |
| --- | --- | --- |
| `GetStatusAsync` | `IsConnected`, `IsLoggedIn` | Returns the bridge's view of the current connection and pairing state. |
| `PairWithQrAsync` | `GetQRChannel`, `ConnectContext` | Streams QR values and a final result. Render codes in a trusted local interface. |
| `ConnectAsync` | `ConnectContext` | Starts a connection for a stored device. Check `IsLoggedIn` before sending. |
| `DisconnectAsync` | `Disconnect` | Disconnects while retaining the stored device. |
| `ConnectDeviceAsync` | `Connect` | Opens the socket with the bridge lifetime, including for an unpaired device. |
| `ConnectContextAsync` | `ConnectContext` | Returns a `WhatsAppConnection` lease. Disposing the lease or cancelling its token cancels the upstream context and disconnects. |
| `GetQrChannelAsync` | `GetQRChannel` | Streams every QR channel item, including errors, timeouts, and passkey requests and confirmations. Open the channel, then call `ConnectDeviceAsync`. |
| `LogoutAsync`, `WaitForConnectionAsync`, `PairPhoneAsync` | `Logout`, `WaitForConnection`, `PairPhone` | Unlinks the device and loads a fresh one, waits for login, and requests a phone-number pairing code. |
| `SendPasskeyConfirmationAsync`, `SendPasskeyResponseAsync` | `SendPasskeyConfirmation`, `SendPasskeyResponse` | Completes passkey pairing with the WebAuthn credential JSON. |
| `ResetConnectionAsync`, `SetPassiveAsync` | `ResetConnection`, `SetPassive` | Requests socket reconnection and marks the connection as passive or active. |
| `AddEventHandlerAsync`, `RemoveEventHandlerAsync`, `RemoveEventHandlersAsync` | `AddEventHandler`, `RemoveEventHandler`, `RemoveEventHandlers` | Adds an upstream handler for every event and returns a registration with its handler ID. Each `WhatsAppEvent` has the Go type name and exported fields. Dispose the registration or remove it by ID. |
| `AddEventHandlerWithSuccessStatusAsync` | `AddEventHandlerWithSuccessStatus` | Whatsmeow waits for the .NET handler. Returning false, throwing, or taking longer than two minutes marks the event as unhandled, so Whatsmeow does not acknowledge it. |
| `WatchTextMessagesAsync` | `AddEventHandler`, `events.Message` | Streams live conversation and extended text messages. Events identified as replayed or historical are omitted. |
| `GetServerPushNotificationConfigAsync`, `RegisterForPushNotificationsAsync` | `GetServerPushNotificationConfig`, `RegisterForPushNotifications` | Reads the server push configuration and registers FCM, APNs, or web push. |
| `AcceptTosNoticeAsync`, `MarkNotDirtyAsync` | `AcceptTOSNotice`, `MarkNotDirty` | Accepts terms notices and clears dirty state types. |
| `FetchAppStateAsync`, `SendAppStateAsync` | `FetchAppState`, `SendAppState` | Fetches app state patches and sends mutations with encoded `SyncActionValue` payloads. |
| `SetProxyAsync`, `SetProxyFromEnvironmentAsync`, `SetProxyAddressAsync`, `SetSocksProxyAsync` | `SetProxy`, `SetProxyAddress`, `SetSOCKSProxy` | Sets an http, https, or SOCKS5 proxy, the environment proxy, or a direct connection. |
| `SetMediaHttpClientAsync`, `SetWebsocketHttpClientAsync`, `SetPreLoginHttpClientAsync` | `SetMediaHTTPClient`, `SetWebsocketHTTPClient`, `SetPreLoginHTTPClient` | Replaces an HTTP client with one built from `WhatsAppHttpClientOptions`. |
| `SetForceActiveDeliveryReceiptsAsync`, `SetMaxParallelRetryReceiptHandlingAsync` | `SetForceActiveDeliveryReceipts`, `SetMaxParallelRetryReceiptHandling` | Changes delivery and retry receipt behavior. |

## Messages and receipts

| .NET operation | Upstream operation | Current behavior |
| --- | --- | --- |
| `SendTextAsync` | `SendMessage` | Sends a text payload to a JID and returns the confirmed message ID and timestamp. |
| `SendImageAsync` | `Upload`, `SendMessage` | Uploads and sends a JPEG or PNG with an optional caption. The bridge accepts up to 4 MiB per image. |
| `SendMessageAsync` | `SendMessage` | Sends any serialized `waE2E.Message` with all `SendRequestExtra` options and returns the full `SendResponse`, including debug timings in nanoseconds. |
| `SendFbMessageAsync` | `SendFBMessage` | Sends a Messenger or Instagram message application payload with optional metadata and send options. |
| `GenerateMessageIdAsync`, `MarkReadAsync` | `GenerateMessageID`, `MarkRead` | Generates a message ID and sends read receipts with an optional override. |
| `BuildEditAsync`, `BuildRevokeAsync`, `BuildReactionAsync`, `BuildMessageKeyAsync` | `BuildEdit`, `BuildRevoke`, `BuildReaction`, `BuildMessageKey` | Builds edits, revocations, reactions, and message keys. Send the result with `SendMessageAsync`. |
| `BuildPollCreationAsync`, `BuildPollVoteAsync` | `BuildPollCreation`, `BuildPollVote` | Builds polls and encrypted votes. |
| `BuildHistorySyncRequestAsync`, `BuildUnavailableMessageRequestAsync`, `SendPeerMessageAsync` | `BuildHistorySyncRequest`, `BuildUnavailableMessageRequest`, `SendPeerMessage` | Builds and sends requests to this account's primary device. |
| `EncryptCommentAsync`, `EncryptPollVoteAsync`, `EncryptReactionAsync` | `EncryptComment`, `EncryptPollVote`, `EncryptReaction` | Encrypts comments, votes, and reactions for a root message. |
| `DecryptCommentAsync`, `DecryptPollVoteAsync`, `DecryptReactionAsync`, `DecryptSecretEncryptedMessageAsync` | `DecryptComment`, `DecryptPollVote`, `DecryptReaction`, `DecryptSecretEncryptedMessage` | Decrypts a received message. Read the input from a Message event with `WhatsAppIncomingMessage.FromEvent`. |
| `ParseWebMessageAsync`, `RevokeMessageAsync` | `ParseWebMessage`, `RevokeMessage` | Parses a history web message as a Message event and deletes a message for everyone. Upstream deprecates `RevokeMessage` in favor of `BuildRevoke`. |
| `SendProtocolMessageReceiptAsync`, `SendMediaRetryReceiptAsync`, `SendHistorySyncServerErrorReceiptAsync` | `SendProtocolMessageReceipt`, `SendMediaRetryReceipt`, `SendHistorySyncServerErrorReceipt` | Sends protocol, media retry, and history sync error receipts. |
| `SendPresenceAsync`, `SendChatPresenceAsync`, `SubscribePresenceAsync` | `SendPresence`, `SendChatPresence`, `SubscribePresence` | Sends availability and typing indications and subscribes to a user's presence events. |
| `RejectCallAsync` | `RejectCall` | Rejects an incoming call. |
| `SetDisappearingTimerAsync`, `SetDefaultDisappearingTimerAsync` | `SetDisappearingTimer`, `SetDefaultDisappearingTimer` | Sets the disappearing message timer for one chat or for new chats. |

## Media

| .NET operation | Upstream operation | Current behavior |
| --- | --- | --- |
| `UploadAsync`, `UploadReaderAsync` | `Upload`, `UploadReader` | Uploads media of any `WhatsAppMediaType` from bytes or a stream and returns the URL, handles, media key, hashes, length, and streaming sidecar. |
| `DownloadAsync`, `DownloadAnyAsync`, `DownloadThumbnailAsync` | `Download`, `DownloadAny`, `DownloadThumbnail` | Downloads and decrypts media from a media message, a full message, or a thumbnail. |
| `DownloadMediaWithPathAsync`, `DownloadMediaWithOnlyPathAsync`, `DownloadFbAsync` | `DownloadMediaWithPath`, `DownloadMediaWithOnlyPath`, `DownloadFB` | Downloads media from a direct path and keys, from an unencrypted path, or from a Messenger transport. |
| `DownloadToFileAsync`, `DownloadMediaWithPathToFileAsync`, `DownloadMediaWithOnlyPathToFileAsync`, `DownloadFbToFileAsync` | `DownloadToFile`, `DownloadMediaWithPathToFile`, `DownloadMediaWithOnlyPathToFile`, `DownloadFBToFile` | Streams a download into a .NET `Stream`. The bridge downloads into a private temporary file first. |
| `DownloadHistorySyncAsync`, `DeleteMediaAsync` | `DownloadHistorySync`, `DeleteMedia` | Downloads a history sync blob as `WAWebProtobufsHistorySync.HistorySync` and deletes processed media. |
| `FetchStickerPackAsync` | `FetchStickerPack` | Reads a sticker pack and the download details of its stickers. |

## Users, account, and business

| .NET operation | Upstream operation | Current behavior |
| --- | --- | --- |
| `GetContactsAsync` | `ContactStore.GetAllContacts` | Returns cached names for the paired device, even while disconnected. |
| `IsOnWhatsAppAsync`, `GetUserInfoAsync`, `GetUserDevicesAsync` | `IsOnWhatsApp`, `GetUserInfo`, `GetUserDevices`, `GetUserDevicesContext` | Checks phone numbers and reads status, picture ID, devices, LID, and verified business names. |
| `GetProfilePictureInfoAsync`, `GetBusinessProfileAsync` | `GetProfilePictureInfo`, `GetBusinessProfile` | Reads user, group, community, or bot photos and business profiles. A missing or unchanged photo returns null. |
| `GetContactQrLinkAsync`, `ResolveContactQrLinkAsync`, `ResolveBusinessMessageLinkAsync` | `GetContactQRLink`, `ResolveContactQRLink`, `ResolveBusinessMessageLink` | Reads, revokes, and resolves contact and business message links. |
| `SetStatusMessageAsync`, `StoreLidPnMappingAsync` | `SetStatusMessage`, `StoreLIDPNMapping` | Sets the about text or status emoji and stores a LID to phone-number mapping. |
| `GetPrivacySettingsAsync`, `TryFetchPrivacySettingsAsync`, `SetPrivacySettingAsync`, `GetStatusPrivacyAsync` | `GetPrivacySettings`, `TryFetchPrivacySettings`, `SetPrivacySetting`, `GetStatusPrivacy` | Reads and updates account privacy and lists status audience settings. |
| `GetBlocklistAsync`, `UpdateBlocklistAsync` | `GetBlocklist`, `UpdateBlocklist` | Reads or changes the blocklist. A matching hash may return no updated list. |
| `GetBotListV2Async`, `GetBotProfilesAsync` | `GetBotListV2`, `GetBotProfiles` | Lists AI bots and reads their profiles. |
| `GetOrderDetailsAsync` | `GetOrderDetails` | Reads an order from the order ID and token of an order message. |

## Groups, communities, and channels

| .NET operation | Upstream operation | Current behavior |
| --- | --- | --- |
| `GetJoinedGroupsAsync`, `GetGroupInfoAsync` | `GetJoinedGroups`, `GetGroupInfo` | Lists joined groups and reads the metadata and participants of a group. |
| `CreateGroupAsync` | `CreateGroup` | Creates a group, a community, or a linked subgroup and reads the resulting metadata. |
| `SetGroupNameAsync`, `SetGroupDescriptionAsync`, `SetGroupTopicAsync` | `SetGroupName`, `SetGroupDescription`, `SetGroupTopic` | Updates the group's name, description, or topic. |
| `SetGroupLockedAsync`, `SetGroupAnnounceAsync`, `SetGroupJoinApprovalModeAsync`, `SetGroupMemberAddModeAsync` | `SetGroupLocked`, `SetGroupAnnounce`, `SetGroupJoinApprovalMode`, `SetGroupMemberAddMode` | Updates metadata permissions, announcement mode, join approval, and who may add members. |
| `SetGroupPhotoAsync` | `SetGroupPhoto` | Uploads the photo as a binary body of any size, or removes it with null. |
| `SetProfilePhotoAsync` | `SetGroupPhoto` | Sets or removes the photo of the linked account, which Whatsmeow updates when the photo has no target. |
| `LinkGroupAsync`, `UnlinkGroupAsync`, `GetSubGroupsAsync`, `GetLinkedGroupsParticipantsAsync` | `LinkGroup`, `UnlinkGroup`, `GetSubGroups`, `GetLinkedGroupsParticipants` | Links subgroups to communities and lists subgroups and linked participants. |
| `GetGroupInviteLinkAsync`, `JoinGroupWithLinkAsync`, `JoinGroupWithInviteAsync`, `LeaveGroupAsync` | `GetGroupInviteLink`, `JoinGroupWithLink`, `JoinGroupWithInvite`, `LeaveGroup` | Reads or resets an invite link, joins by link, code, or invite message, and leaves a group. |
| `GetGroupInfoFromLinkAsync`, `GetGroupInfoFromInviteAsync` | `GetGroupInfoFromLink`, `GetGroupInfoFromInvite` | Resolves a link or an invite message into group metadata. |
| `UpdateGroupParticipantsAsync`, `GetGroupRequestParticipantsAsync`, `UpdateGroupRequestParticipantsAsync` | `UpdateGroupParticipants`, `GetGroupRequestParticipants`, `UpdateGroupRequestParticipants` | Manages participants and join requests and returns per-member outcomes. |
| `CreateNewsletterAsync`, `FollowNewsletterAsync`, `UnfollowNewsletterAsync`, `NewsletterToggleMuteAsync` | `CreateNewsletter`, `FollowNewsletter`, `UnfollowNewsletter`, `NewsletterToggleMute` | Creates, follows, unfollows, and mutes channels. |
| `GetNewsletterInfoAsync`, `GetNewsletterInfoWithInviteAsync`, `GetSubscribedNewslettersAsync` | `GetNewsletterInfo`, `GetNewsletterInfoWithInvite`, `GetSubscribedNewsletters` | Reads channel metadata by JID, invite key, or subscription. |
| `GetNewsletterMessagesAsync`, `GetNewsletterMessageUpdatesAsync` | `GetNewsletterMessages`, `GetNewsletterMessageUpdates` | Pages channel posts and reads view and reaction updates. |
| `NewsletterMarkViewedAsync`, `NewsletterSendReactionAsync`, `NewsletterSubscribeLiveUpdatesAsync` | `NewsletterMarkViewed`, `NewsletterSendReaction`, `NewsletterSubscribeLiveUpdates` | Marks posts viewed, reacts, and subscribes to live updates. |
| `UploadNewsletterAsync`, `UploadNewsletterReaderAsync` | `UploadNewsletter`, `UploadNewsletterReader` | Uploads unencrypted channel media from bytes or a stream. |

## Data formats

Most results use the upstream Go field names, which .NET reads without regard to case. JIDs are strings, durations are nanoseconds or `TimeSpan` values, and protobuf messages are `WhatsAppProtobuf` values with the full message type and encoded bytes. Decode the bytes with the [Whatsmeow protobuf definitions](https://github.com/tulir/whatsmeow/tree/c88388f983b4/proto) and a protobuf library such as Google.Protobuf.

Downloads return binary bodies without the client's response buffer limit. HTTP 403, 404, or 410 from a download means that the media server no longer has the file. Request it again with `SendMediaRetryReceiptAsync`. HTTP 422 means that the message has no downloadable media.

## Known differences

- `DangerousInternals` is excluded. It exposes unstable internal methods that upstream marks as dangerous, and those methods have no stable form to call over HTTP.
- The HTTP client setters cannot accept an arbitrary Go `*http.Client`. The bridge builds one from Go's default transport with the timeout, proxy, keep-alive, and idle connection settings in `WhatsAppHttpClientOptions`.
- `SetProxyAsync` accepts a proxy URL or the environment proxy instead of a Go function. `SetSocksProxyAsync` accepts an address and credentials instead of a Go dialer.
- `RemoveEventHandlersAsync` removes every handler added through the bridge. The bridge keeps its own internal handler, which upstream `RemoveEventHandlers` would also remove.
- Event handlers receive events only while their subscription is open. Reloading the device after logout or failed pairing ends all subscriptions.
- `File`, `io.Reader`, and `io.ReadSeeker` arguments are .NET streams. The bridge copies them through private temporary files when upstream needs to seek.

Upstream marks `SetGroupDescription` as deprecated because it duplicates `SetGroupTopic`. `SetGroupDescriptionAsync` stays available for compatibility. New code should use `SetGroupTopicAsync`.

Connection and send operations can return HTTP 409 while another bridge operation is in progress. A timeout, cancellation, or upstream error can leave a send outcome uncertain. Reconcile the outcome before submitting that message again.

Text streams deliver events while the subscription is active. Reopen the stream after an unexpected end or a slow-consumer overrun. The bridge keeps no replay history for a subscriber. Use the chat JID and message ID to deduplicate events in your application.

## Check for upstream API changes

The [Upstream API watch](../.github/workflows/upstream-api.yml) workflow compares the pinned client with the latest Whatsmeow revision every day. It fails when Whatsmeow adds, removes, deprecates, or changes the signature of a `Client` method. The job summary and the `upstream-api` artifact list each change with its inventory status, so changes to implemented methods are easy to find. To compare a specific version, run the workflow manually with a version or revision.

Run the same comparison locally with Go and PowerShell 7.

```powershell
./scripts/Compare-UpstreamApi.ps1                      # compare with the latest revision
./scripts/Compare-UpstreamApi.ps1 -Version <revision> -FailOnChange
```

After you update the pin in `sidecar/go.mod`, the Go parity test fails until the inventory lists the pinned method set. Update `upstream-methods.tsv` and the affected bindings in the same change.
