# Whatsmeow API coverage

The Go bridge pins [Whatsmeow commit c88388f983b4](https://github.com/tulir/whatsmeow/tree/c88388f983b4) in [go.mod](../sidecar/go.mod). The bridge serves one stored device on a versioned loopback HTTP interface. Use a dedicated state directory and port for each device.

[The method inventory](upstream-methods.tsv) tracks all 136 exported methods of the pinned Go client. Complete entries expose the operation through a public .NET method. Partial entries expose a subset of input, output, or event behavior. Go tests compare the inventory to the pinned method set, and .NET tests verify the listed public bindings.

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
| `SetGroupNameAsync`, `SetGroupDescriptionAsync` | `SetGroupName`, `SetGroupDescription` | Updates the group's name or description. |
| `SetGroupLockedAsync`, `SetGroupAnnounceAsync`, `SetGroupJoinApprovalModeAsync` | `SetGroupLocked`, `SetGroupAnnounce`, `SetGroupJoinApprovalMode` | Updates metadata permissions, announcement mode, and join approval. |
| `LinkGroupAsync`, `UnlinkGroupAsync` | `LinkGroup`, `UnlinkGroup` | Links or unlinks a subgroup and its parent community. |
| `GetGroupInviteLinkAsync`, `JoinGroupWithLinkAsync`, `LeaveGroupAsync` | `GetGroupInviteLink`, `JoinGroupWithLink`, `LeaveGroup` | Reads or resets an invite link, joins by link or code, and leaves a group. |
| `SetGroupTopicAsync`, `SetGroupMemberAddModeAsync` | `SetGroupTopic`, `SetGroupMemberAddMode` | Updates the topic and chooses who may add group members. |
| `GetGroupRequestParticipantsAsync`, `UpdateGroupRequestParticipantsAsync` | `GetGroupRequestParticipants`, `UpdateGroupRequestParticipants` | Lists, approves, and rejects group join requests. |
| `UpdateGroupParticipantsAsync` | `UpdateGroupParticipants` | Adds, removes, promotes, or demotes participants and returns per-member outcomes. |
| `GetSubGroupsAsync`, `GetLinkedGroupsParticipantsAsync` | `GetSubGroups`, `GetLinkedGroupsParticipants` | Lists a community's subgroups and linked participant JIDs. |
| `CreateGroupAsync` | `CreateGroup` | Creates a group, a community, or a linked subgroup and reads the resulting metadata. |
| `SetGroupPhotoAsync` | `SetGroupPhoto` | Updates the photo with up to 4 MiB or removes it with null. |
| `GetGroupInfoFromLinkAsync`, `GetGroupInfoFromInviteAsync` | `GetGroupInfoFromLink`, `GetGroupInfoFromInvite` | Resolves a link or an invite message into group metadata. |
| `JoinGroupWithInviteAsync` | `JoinGroupWithInvite` | Accepts a WhatsApp group invitation message. |
| `GenerateMessageIdAsync`, `MarkReadAsync` | `GenerateMessageID`, `MarkRead` | Generates a message ID and sends read receipts with an optional override. |
| `SendPresenceAsync`, `SendChatPresenceAsync` | `SendPresence`, `SendChatPresence` | Sends availability and composing or paused indications. |
| `ResetConnectionAsync`, `RejectCallAsync` | `ResetConnection`, `RejectCall` | Requests socket reconnection and rejects an incoming call. |
| `GetPrivacySettingsAsync`, `TryFetchPrivacySettingsAsync`, `SetPrivacySettingAsync` | `GetPrivacySettings`, `TryFetchPrivacySettings`, `SetPrivacySetting` | Reads account privacy settings, refreshes them, or updates an individual value. |
| `GetStatusPrivacyAsync` | `GetStatusPrivacy` | Lists status audience settings. |
| `GetBlocklistAsync`, `UpdateBlocklistAsync` | `GetBlocklist`, `UpdateBlocklist` | Reads or changes the blocklist. A matching hash may return no updated list. |
| `GetUserDevicesAsync` | `GetUserDevices`, `GetUserDevicesContext` | Lists devices for the requested user JIDs and supports cancellation. |

Connection and send operations can return HTTP 409 while another bridge operation is in progress. A timeout, cancellation, or upstream error can leave a send outcome uncertain. Reconcile the outcome before submitting that message again.

Text streams deliver events while the subscription is active. Reopen the stream after an unexpected end or a slow-consumer overrun. The bridge keeps no replay history for a subscriber. Use the chat JID and message ID to deduplicate events in your application.

Media downloads, additional attachment types, and additional WhatsApp events are future API slices.
