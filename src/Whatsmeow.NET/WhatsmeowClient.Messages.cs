namespace Whatsmeow.NET;

public sealed partial class WhatsmeowClient
{
    /// <summary>Builds an edit of a message sent by this account. Send the result with SendMessageAsync.</summary>
    public Task<WhatsAppProtobuf> BuildEditAsync(string chatJid, string messageId, byte[] newContent,
        CancellationToken cancellationToken = default)
    {
        ArgumentNullException.ThrowIfNull(newContent);
        return BuildAsync("edit", new MessageEditRequest(Required(chatJid), null, Required(messageId), newContent),
            WireJson.Default.MessageEditRequest, cancellationToken);
    }

    /// <summary>Builds a peer request for older messages before the given one. Send it with SendPeerMessageAsync.</summary>
    public Task<WhatsAppProtobuf> BuildHistorySyncRequestAsync(WhatsAppMessageInfo lastKnownMessage, int count,
        CancellationToken cancellationToken = default)
    {
        ArgumentNullException.ThrowIfNull(lastKnownMessage);
        ArgumentOutOfRangeException.ThrowIfLessThan(count, 1);
        return BuildAsync("history-sync-request", new HistorySyncRequest(lastKnownMessage, count),
            WireJson.Default.HistorySyncRequest, cancellationToken);
    }

    /// <summary>Builds a WACommon.MessageKey for a message.</summary>
    public Task<WhatsAppProtobuf> BuildMessageKeyAsync(string chatJid, string? senderJid, string messageId,
        CancellationToken cancellationToken = default) =>
        BuildAsync("key", Target(chatJid, senderJid, messageId), WireJson.Default.MessageTargetRequest, cancellationToken);

    /// <summary>Builds a revocation that deletes a message for everyone. Admins pass the original sender.</summary>
    public Task<WhatsAppProtobuf> BuildRevokeAsync(string chatJid, string? senderJid, string messageId,
        CancellationToken cancellationToken = default) =>
        BuildAsync("revoke", Target(chatJid, senderJid, messageId), WireJson.Default.MessageTargetRequest, cancellationToken);

    /// <summary>Builds a peer request asking the phone to resend a message that could not be decrypted.</summary>
    public Task<WhatsAppProtobuf> BuildUnavailableMessageRequestAsync(string chatJid, string senderJid, string messageId,
        CancellationToken cancellationToken = default)
    {
        ArgumentException.ThrowIfNullOrWhiteSpace(senderJid);
        return BuildAsync("unavailable-request", Target(chatJid, senderJid, messageId), WireJson.Default.MessageTargetRequest,
            cancellationToken);
    }

    /// <summary>Builds a reaction to a message. Use an empty reaction to remove it.</summary>
    public Task<WhatsAppProtobuf> BuildReactionAsync(string chatJid, string senderJid, string messageId, string reaction,
        CancellationToken cancellationToken = default)
    {
        ArgumentException.ThrowIfNullOrWhiteSpace(senderJid);
        ArgumentNullException.ThrowIfNull(reaction);
        return BuildAsync("reaction", new MessageReactionRequest(Required(chatJid), senderJid, Required(messageId), reaction),
            WireJson.Default.MessageReactionRequest, cancellationToken);
    }

    /// <summary>Builds a poll. A selectable option count of zero allows any number of choices.</summary>
    public Task<WhatsAppProtobuf> BuildPollCreationAsync(string name, string[] options, int selectableOptionCount = 1,
        CancellationToken cancellationToken = default)
    {
        ArgumentException.ThrowIfNullOrWhiteSpace(name);
        ArgumentNullException.ThrowIfNull(options);
        ArgumentOutOfRangeException.ThrowIfLessThan(options.Length, 2, nameof(options));
        ArgumentOutOfRangeException.ThrowIfNegative(selectableOptionCount);
        ArgumentOutOfRangeException.ThrowIfGreaterThan(selectableOptionCount, options.Length);
        return BuildAsync("poll", new PollRequest(name, options, selectableOptionCount), WireJson.Default.PollRequest,
            cancellationToken);
    }

    /// <summary>Builds an encrypted vote for poll options by name.</summary>
    public Task<WhatsAppProtobuf> BuildPollVoteAsync(WhatsAppMessageInfo pollInfo, string[] options,
        CancellationToken cancellationToken = default)
    {
        ArgumentNullException.ThrowIfNull(pollInfo);
        ArgumentNullException.ThrowIfNull(options);
        return BuildAsync("poll-vote", new PollVoteRequest(pollInfo, options), WireJson.Default.PollVoteRequest, cancellationToken);
    }

    /// <summary>Decrypts an encrypted comment message and returns the WAWebProtobufsE2E.Message.</summary>
    public Task<WhatsAppProtobuf> DecryptCommentAsync(WhatsAppIncomingMessage comment,
        CancellationToken cancellationToken = default) => DecryptAsync("comment", comment, cancellationToken);

    /// <summary>Decrypts a poll update message and returns the WAWebProtobufsE2E.PollVoteMessage.</summary>
    public Task<WhatsAppProtobuf> DecryptPollVoteAsync(WhatsAppIncomingMessage vote,
        CancellationToken cancellationToken = default) => DecryptAsync("poll-vote", vote, cancellationToken);

    /// <summary>Decrypts an encrypted reaction and returns the WAWebProtobufsE2E.ReactionMessage.</summary>
    public Task<WhatsAppProtobuf> DecryptReactionAsync(WhatsAppIncomingMessage reaction,
        CancellationToken cancellationToken = default) => DecryptAsync("reaction", reaction, cancellationToken);

    /// <summary>Decrypts a secret encrypted message, such as an event edit, and returns the inner message.</summary>
    public Task<WhatsAppProtobuf> DecryptSecretEncryptedMessageAsync(WhatsAppIncomingMessage message,
        CancellationToken cancellationToken = default) => DecryptAsync("secret", message, cancellationToken);

    /// <summary>Encrypts a comment on a message and returns the message to send.</summary>
    public Task<WhatsAppProtobuf> EncryptCommentAsync(WhatsAppMessageInfo rootMessage, byte[] comment,
        CancellationToken cancellationToken = default) => EncryptAsync("comment", rootMessage, comment, cancellationToken);

    /// <summary>Encrypts a WAWebProtobufsE2E.PollVoteMessage and returns the PollUpdateMessage.</summary>
    public Task<WhatsAppProtobuf> EncryptPollVoteAsync(WhatsAppMessageInfo pollInfo, byte[] vote,
        CancellationToken cancellationToken = default) => EncryptAsync("poll-vote", pollInfo, vote, cancellationToken);

    /// <summary>Encrypts a WAWebProtobufsE2E.ReactionMessage and returns the EncReactionMessage.</summary>
    public Task<WhatsAppProtobuf> EncryptReactionAsync(WhatsAppMessageInfo rootMessage, byte[] reaction,
        CancellationToken cancellationToken = default) => EncryptAsync("reaction", rootMessage, reaction, cancellationToken);

    /// <summary>Parses an encoded WAWebProtobufsWeb.WebMessageInfo, such as one from history sync, as a Message event.</summary>
    public Task<WhatsAppEvent> ParseWebMessageAsync(string chatJid, byte[] webMessageInfo,
        CancellationToken cancellationToken = default)
    {
        ArgumentException.ThrowIfNullOrWhiteSpace(chatJid);
        ArgumentNullException.ThrowIfNull(webMessageInfo);
        return ReadAsync(HttpMethod.Post, "v1/messages/parse-web",
            Body(new ParseWebMessageRequest(chatJid, webMessageInfo), WireJson.Default.ParseWebMessageRequest),
            WireJson.Default.WhatsAppEvent, cancellationToken);
    }

    /// <summary>Deletes a message for everyone. Upstream deprecates this in favor of BuildRevokeAsync.</summary>
    public Task<MessageSendResult> RevokeMessageAsync(string chatJid, string messageId, CancellationToken cancellationToken = default) =>
        ReadAsync(HttpMethod.Post, "v1/messages/revoke",
            Body(new RevokeMessageRequest(Required(chatJid), Required(messageId)), WireJson.Default.RevokeMessageRequest),
            WireJson.Default.MessageSendResult, cancellationToken);

    /// <summary>Sends a protocol message to this account's primary device, such as a history sync request.</summary>
    public Task<MessageSendResult> SendPeerMessageAsync(byte[] message, CancellationToken cancellationToken = default)
    {
        ArgumentNullException.ThrowIfNull(message);
        return ReadAsync(HttpMethod.Post, "v1/messages/peer",
            Body(new PeerMessageRequest(message), WireJson.Default.PeerMessageRequest), WireJson.Default.MessageSendResult,
            cancellationToken);
    }

    /// <summary>Acknowledges a protocol message, such as a history sync notification with receipt type "hist_sync".</summary>
    public Task SendProtocolMessageReceiptAsync(string messageId, string receiptType, CancellationToken cancellationToken = default)
    {
        ArgumentNullException.ThrowIfNull(receiptType);
        return ExecuteAsync(HttpMethod.Post, "v1/receipts/protocol",
            Body(new ProtocolReceiptRequest(Required(messageId), receiptType), WireJson.Default.ProtocolReceiptRequest),
            cancellationToken);
    }

    /// <summary>Asks the sender to upload media again when a download returns 404 or 410.</summary>
    public Task SendMediaRetryReceiptAsync(WhatsAppMessageInfo message, byte[] mediaKey,
        CancellationToken cancellationToken = default)
    {
        ArgumentNullException.ThrowIfNull(message);
        ArgumentNullException.ThrowIfNull(mediaKey);
        ArgumentOutOfRangeException.ThrowIfZero(mediaKey.Length, nameof(mediaKey));
        return ExecuteAsync(HttpMethod.Post, "v1/receipts/media-retry",
            Body(new MediaRetryReceiptRequest(message, mediaKey), WireJson.Default.MediaRetryReceiptRequest), cancellationToken);
    }

    /// <summary>Reports that a history sync blob could not be downloaded.</summary>
    public Task SendHistorySyncServerErrorReceiptAsync(string messageId, byte[] mediaKey,
        CancellationToken cancellationToken = default)
    {
        ArgumentNullException.ThrowIfNull(mediaKey);
        return ExecuteAsync(HttpMethod.Post, "v1/receipts/history-sync-error",
            Body(new HistorySyncErrorReceiptRequest(Required(messageId), mediaKey), WireJson.Default.HistorySyncErrorReceiptRequest),
            cancellationToken);
    }

    private Task<WhatsAppProtobuf> BuildAsync<T>(string operation, T request, System.Text.Json.Serialization.Metadata.JsonTypeInfo<T> type,
        CancellationToken cancellationToken) =>
        ReadAsync(HttpMethod.Post, "v1/messages/build/" + operation, Body(request, type), WireJson.Default.WhatsAppProtobuf,
            cancellationToken);

    private Task<WhatsAppProtobuf> DecryptAsync(string operation, WhatsAppIncomingMessage message,
        CancellationToken cancellationToken)
    {
        ArgumentNullException.ThrowIfNull(message);
        return ReadAsync(HttpMethod.Post, "v1/messages/decrypt/" + operation,
            Body(new IncomingMessageRequest(message.Info, message.Message), WireJson.Default.IncomingMessageRequest),
            WireJson.Default.WhatsAppProtobuf, cancellationToken);
    }

    private Task<WhatsAppProtobuf> EncryptAsync(string operation, WhatsAppMessageInfo info, byte[] message,
        CancellationToken cancellationToken)
    {
        ArgumentNullException.ThrowIfNull(info);
        ArgumentNullException.ThrowIfNull(message);
        return ReadAsync(HttpMethod.Post, "v1/messages/encrypt/" + operation,
            Body(new IncomingMessageRequest(info, message), WireJson.Default.IncomingMessageRequest),
            WireJson.Default.WhatsAppProtobuf, cancellationToken);
    }

    private static MessageTargetRequest Target(string chatJid, string? senderJid, string messageId) =>
        new(Required(chatJid), senderJid ?? "", Required(messageId));

    private static string Required(string value, [System.Runtime.CompilerServices.CallerArgumentExpression(nameof(value))] string? name = null)
    {
        ArgumentException.ThrowIfNullOrWhiteSpace(value, name);
        return value;
    }
}
