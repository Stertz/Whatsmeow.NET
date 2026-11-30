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
    public long TimeoutNanoseconds { get; init; }
    public string? Error { get; init; }
    public JsonElement? PasskeyRequest { get; init; }
    public JsonElement? PasskeyConfirmation { get; init; }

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
internal sealed record RawSendRequest(string Recipient, byte[] Message, MessageSendOptions? Options);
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
internal sealed record PhonesRequest(string[] Phones);
internal sealed record JidListRequest(string[] Jids);
internal sealed record JidRequest(string Jid);
internal sealed record CodeRequest(string Code);
internal sealed record RevokeRequest(bool Revoke);
internal sealed record ProfilePictureRequest(string Jid, bool Preview, string? ExistingId, bool IsCommunity, string? CommonGid,
    string? InviteCode, string? PersonaId);
internal sealed record StatusMessageRequest(string? Text, string? Emoji, long DurationSeconds);
internal sealed record DisappearingTimerRequest(string ChatJid, long TimerNanoseconds, DateTimeOffset? SettingTimestamp);
internal sealed record TimerRequest(long TimerNanoseconds);
internal sealed record BotProfilesRequest(WhatsAppBot[] Bots);
internal sealed record LidMappingRequest(string First, string Second);
internal sealed record OrderRequest(string OrderId, string Token);
internal sealed record StickerPackRequest(string PackId);
internal sealed record WaitRequest(long TimeoutNanoseconds);
internal sealed record PairPhoneRequest(string Phone, bool ShowPushNotification, string ClientType, string ClientDisplayName);
internal sealed record PassiveRequest(bool Passive);
internal sealed record ActiveRequest(bool Active);
internal sealed record LimitRequest(long Limit);
internal sealed record TosNoticeRequest(string NoticeId, string Stage);
internal sealed record NotDirtyRequest(string CleanType, DateTimeOffset Timestamp);
internal sealed record PushConfigRequest(string Type, string? Token, string? VoipToken, byte[]? MessageIdEncryptionKey,
    string? Endpoint, byte[]? Auth, byte[]? P256dh);
internal sealed record PasskeyResponseRequest(JsonElement Credential);
internal sealed record NewsletterCreateRequest(string Name, string Description, byte[]? Picture);
internal sealed record NewsletterInviteRequest(string Key);
internal sealed record NewsletterQueryRequest(string Jid, int Count, int Before, DateTimeOffset? Since, int After);
internal sealed record NewsletterViewedRequest(string Jid, int[] ServerIds);
internal sealed record NewsletterReactionRequest(string Jid, int ServerId, string Reaction, string MessageId);
internal sealed record NewsletterMuteRequest(string Jid, bool Mute);
internal sealed record MessageTargetRequest(string Chat, string Sender, string Id);
internal sealed record MessageEditRequest(string Chat, string? Sender, string Id, byte[] Content);
internal sealed record MessageReactionRequest(string Chat, string Sender, string Id, string Reaction);
internal sealed record HistorySyncRequest(WhatsAppMessageInfo Info, int Count);
internal sealed record PollRequest(string Name, string[] Options, int SelectableOptionCount);
internal sealed record PollVoteRequest(WhatsAppMessageInfo Info, string[] Options);
internal sealed record IncomingMessageRequest(WhatsAppMessageInfo Info, byte[] Message);
internal sealed record ParseWebMessageRequest(string Chat, byte[] WebMessage);
internal sealed record RevokeMessageRequest(string Chat, string Id);
internal sealed record PeerMessageRequest(byte[] Message);
internal sealed record ProtocolReceiptRequest(string Id, string Type);
internal sealed record MediaRetryReceiptRequest(WhatsAppMessageInfo Info, byte[] MediaKey);
internal sealed record HistorySyncErrorReceiptRequest(string Id, byte[] MediaKey);
internal sealed record TransportRequest(byte[] Transport, string MediaType);
internal sealed record MediaPathRequest(string DirectPath, byte[]? EncFileHash, byte[]? FileHash, byte[] MediaKey, string MediaType,
    string MmsType, bool AllowNoHash);
internal sealed record OnlyPathRequest(string DirectPath);
internal sealed record HistorySyncDownloadRequest(byte[] Notification, bool SynchronousStorage);
internal sealed record DeleteMediaRequest(string MediaType, string DirectPath, byte[]? EncFileHash, string EncHandle);
internal sealed record EventHandlerRemoveRequest(uint HandlerId);
internal sealed record EventResultRequest(uint HandlerId, ulong Sequence, bool Success);
internal sealed record AppStateFetchRequest(string Name, bool FullSync, bool OnlyIfNotSynced);
internal sealed record AppStateSendRequest(DateTimeOffset? Timestamp, string Type, WhatsAppAppStateMutation[] Mutations);
internal sealed record FbMessageRequest(string Recipient, WhatsAppProtobuf Message, byte[]? Metadata, MessageSendOptions? Options);
internal sealed record ProxyOptionsRequest(bool NoWebsocket, bool OnlyLogin, bool NoMedia);
internal sealed record ProxyRequest(string Url, bool FromEnvironment, ProxyOptionsRequest Options);
internal sealed record ProxyAddressRequest(string Address, ProxyOptionsRequest Options);
internal sealed record SocksProxyRequest(string Address, string Username, string Password, ProxyOptionsRequest Options);
internal sealed record HttpClientRequest(long TimeoutNanoseconds, string ProxyUrl, bool DisableProxy, bool DisableKeepAlives,
    int MaxIdleConnsPerHost, long IdleConnTimeoutNanoseconds);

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
[JsonSerializable(typeof(RawSendRequest))]
[JsonSerializable(typeof(MessageSendResult))]
[JsonSerializable(typeof(UploadedMedia))]
[JsonSerializable(typeof(WhatsAppEvent))]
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
[JsonSerializable(typeof(PhonesRequest))]
[JsonSerializable(typeof(JidListRequest))]
[JsonSerializable(typeof(JidRequest))]
[JsonSerializable(typeof(CodeRequest))]
[JsonSerializable(typeof(RevokeRequest))]
[JsonSerializable(typeof(ProfilePictureRequest))]
[JsonSerializable(typeof(StatusMessageRequest))]
[JsonSerializable(typeof(DisappearingTimerRequest))]
[JsonSerializable(typeof(TimerRequest))]
[JsonSerializable(typeof(BotProfilesRequest))]
[JsonSerializable(typeof(LidMappingRequest))]
[JsonSerializable(typeof(OrderRequest))]
[JsonSerializable(typeof(StickerPackRequest))]
[JsonSerializable(typeof(WaitRequest))]
[JsonSerializable(typeof(PairPhoneRequest))]
[JsonSerializable(typeof(PassiveRequest))]
[JsonSerializable(typeof(ActiveRequest))]
[JsonSerializable(typeof(LimitRequest))]
[JsonSerializable(typeof(TosNoticeRequest))]
[JsonSerializable(typeof(NotDirtyRequest))]
[JsonSerializable(typeof(PushConfigRequest))]
[JsonSerializable(typeof(PasskeyResponseRequest))]
[JsonSerializable(typeof(bool))]
[JsonSerializable(typeof(WhatsAppNumberStatus[]))]
[JsonSerializable(typeof(Dictionary<string, WhatsAppUserInfo>))]
[JsonSerializable(typeof(WhatsAppProfilePicture))]
[JsonSerializable(typeof(WhatsAppBusinessProfile))]
[JsonSerializable(typeof(WhatsAppContactLinkTarget))]
[JsonSerializable(typeof(WhatsAppBusinessLinkTarget))]
[JsonSerializable(typeof(WhatsAppBot[]))]
[JsonSerializable(typeof(WhatsAppBotProfile[]))]
[JsonSerializable(typeof(WhatsAppOrder))]
[JsonSerializable(typeof(WhatsAppStickerPack))]
[JsonSerializable(typeof(WhatsAppBinaryNode))]
[JsonSerializable(typeof(NewsletterCreateRequest))]
[JsonSerializable(typeof(NewsletterInviteRequest))]
[JsonSerializable(typeof(NewsletterQueryRequest))]
[JsonSerializable(typeof(NewsletterViewedRequest))]
[JsonSerializable(typeof(NewsletterReactionRequest))]
[JsonSerializable(typeof(NewsletterMuteRequest))]
[JsonSerializable(typeof(long))]
[JsonSerializable(typeof(WhatsAppNewsletter))]
[JsonSerializable(typeof(WhatsAppNewsletter[]))]
[JsonSerializable(typeof(WhatsAppNewsletterMessage[]))]
[JsonSerializable(typeof(MessageTargetRequest))]
[JsonSerializable(typeof(MessageEditRequest))]
[JsonSerializable(typeof(MessageReactionRequest))]
[JsonSerializable(typeof(HistorySyncRequest))]
[JsonSerializable(typeof(PollRequest))]
[JsonSerializable(typeof(PollVoteRequest))]
[JsonSerializable(typeof(IncomingMessageRequest))]
[JsonSerializable(typeof(ParseWebMessageRequest))]
[JsonSerializable(typeof(RevokeMessageRequest))]
[JsonSerializable(typeof(PeerMessageRequest))]
[JsonSerializable(typeof(ProtocolReceiptRequest))]
[JsonSerializable(typeof(MediaRetryReceiptRequest))]
[JsonSerializable(typeof(HistorySyncErrorReceiptRequest))]
[JsonSerializable(typeof(WhatsAppProtobuf))]
[JsonSerializable(typeof(WhatsAppMessageInfo))]
[JsonSerializable(typeof(TransportRequest))]
[JsonSerializable(typeof(MediaPathRequest))]
[JsonSerializable(typeof(OnlyPathRequest))]
[JsonSerializable(typeof(HistorySyncDownloadRequest))]
[JsonSerializable(typeof(DeleteMediaRequest))]
[JsonSerializable(typeof(EventHandlerFrame))]
[JsonSerializable(typeof(EventHandlerRemoveRequest))]
[JsonSerializable(typeof(EventResultRequest))]
[JsonSerializable(typeof(AppStateFetchRequest))]
[JsonSerializable(typeof(AppStateSendRequest))]
[JsonSerializable(typeof(FbMessageRequest))]
[JsonSerializable(typeof(ProxyRequest))]
[JsonSerializable(typeof(ProxyAddressRequest))]
[JsonSerializable(typeof(SocksProxyRequest))]
[JsonSerializable(typeof(HttpClientRequest))]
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
