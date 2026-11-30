using System.Text.Json;
using System.Text.Json.Serialization;

namespace Whatsmeow.NET;

public sealed record ConnectionStatus(
    [property: JsonRequired] bool IsPaired,
    [property: JsonRequired] bool IsConnected,
    [property: JsonRequired] bool IsLoggedIn);

public sealed record PairingUpdate(
    [property: JsonRequired] string Event,
    string? Code,
    int? ExpiresInSeconds,
    [property: JsonRequired] bool IsTerminal)
{
    public override string ToString() => Event;
}

public sealed record SentMessage([property: JsonRequired] string Id, [property: JsonRequired] DateTimeOffset Timestamp);

internal sealed record SendTextRequest(string Recipient, string Text);
internal sealed record SendImageRequest(string Recipient, byte[] Image, string? Caption);
internal sealed record GroupTextRequest(string Value);
internal sealed record GroupFlagRequest(bool Enabled);
internal sealed record GroupLinkRequest(string ChildJid);
internal sealed record GroupInviteLinkRequest(bool Reset);
internal sealed record GroupJoinLinkRequest(string Invite);
internal sealed record GroupTopicRequest(string Topic, string PreviousId, string NewId);
internal sealed record GroupMemberAddModeRequest(string Mode);
internal sealed record GroupParticipantsRequest(string[] Participants, string Action);
internal sealed record GroupCreateRequest(string Name, string[] Participants, bool IsLocked, bool IsAnnounce,
    bool IsEphemeral, uint DisappearingTimer, bool IsJoinApprovalRequired, string MemberAddMode, bool IsParent,
    string DefaultMembershipApprovalMode, string LinkedParentJid);
internal sealed record GroupPhotoRequest(byte[]? Avatar);
internal sealed record GroupInvitationRequest(string InviterJid, string Code, long Expiration);
internal sealed record PresenceRequest(string State);
internal sealed record ChatPresenceRequest(string ChatJid, string State, string Media);
internal sealed record ReadReceiptRequest(string ChatJid, string? SenderJid, string[] Ids, DateTimeOffset Timestamp, string? ReceiptType);
internal sealed record RejectCallRequest(string CallerJid, string CallId);
internal sealed record PrivacyFetchRequest(bool IgnoreCache);
internal sealed record PrivacyChangeRequest(string Name, string Value);
internal sealed record BlocklistChangeRequest(string Jid, string Action, string? Dhash);
internal sealed record BlocklistResponse(WhatsAppBlocklist? Blocklist);
internal sealed record UserDevicesRequest(string[] Jids);

[JsonSourceGenerationOptions(JsonSerializerDefaults.Web)]
[JsonSerializable(typeof(ConnectionStatus))]
[JsonSerializable(typeof(PairingUpdate))]
[JsonSerializable(typeof(SentMessage))]
[JsonSerializable(typeof(SendTextRequest))]
[JsonSerializable(typeof(SendImageRequest))]
[JsonSerializable(typeof(GroupTextRequest))]
[JsonSerializable(typeof(GroupFlagRequest))]
[JsonSerializable(typeof(GroupLinkRequest))]
[JsonSerializable(typeof(GroupInviteLinkRequest))]
[JsonSerializable(typeof(GroupJoinLinkRequest))]
[JsonSerializable(typeof(GroupTopicRequest))]
[JsonSerializable(typeof(GroupMemberAddModeRequest))]
[JsonSerializable(typeof(GroupParticipantsRequest))]
[JsonSerializable(typeof(GroupCreateRequest))]
[JsonSerializable(typeof(GroupPhotoRequest))]
[JsonSerializable(typeof(GroupInvitationRequest))]
[JsonSerializable(typeof(PresenceRequest))]
[JsonSerializable(typeof(ChatPresenceRequest))]
[JsonSerializable(typeof(ReadReceiptRequest))]
[JsonSerializable(typeof(RejectCallRequest))]
[JsonSerializable(typeof(PrivacyFetchRequest))]
[JsonSerializable(typeof(PrivacyChangeRequest))]
[JsonSerializable(typeof(BlocklistChangeRequest))]
[JsonSerializable(typeof(BlocklistResponse))]
[JsonSerializable(typeof(UserDevicesRequest))]
[JsonSerializable(typeof(WhatsAppPrivacySettings))]
[JsonSerializable(typeof(WhatsAppStatusPrivacy[]))]
[JsonSerializable(typeof(WhatsAppGroupJoinRequest[]))]
[JsonSerializable(typeof(WhatsAppGroupParticipant[]))]
[JsonSerializable(typeof(WhatsAppSubgroup[]))]
[JsonSerializable(typeof(string[]))]
[JsonSerializable(typeof(string))]
[JsonSerializable(typeof(WhatsAppContact[]))]
[JsonSerializable(typeof(WhatsAppGroup[]))]
[JsonSerializable(typeof(ReceivedTextMessage))]
internal sealed partial class WireJson : JsonSerializerContext;
