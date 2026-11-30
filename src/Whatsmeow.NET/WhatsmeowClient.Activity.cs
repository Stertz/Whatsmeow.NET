using System.Net.Http.Json;

namespace Whatsmeow.NET;

public enum PresenceState
{
    Available,
    Unavailable
}

public enum ChatPresenceState
{
    Composing,
    Paused
}

public enum ChatPresenceMedia
{
    Text,
    Audio
}

public sealed partial class WhatsmeowClient
{
    /// <summary>Generates a message identifier using Whatsmeow.</summary>
    public Task<string> GenerateMessageIdAsync(CancellationToken cancellationToken = default) =>
        ReadAsync(HttpMethod.Post, "v1/messages/generate-id", null, WireJson.Default.String, cancellationToken);

    /// <summary>Resets the socket and requests automatic reconnection.</summary>
    public Task ResetConnectionAsync(CancellationToken cancellationToken = default) =>
        SendCommandAsync("v1/connection/reset", null, cancellationToken);

    /// <summary>Updates the connected device's global availability.</summary>
    public Task SendPresenceAsync(PresenceState state, CancellationToken cancellationToken = default)
    {
        var value = state switch
        {
            PresenceState.Available => "available",
            PresenceState.Unavailable => "unavailable",
            _ => throw new ArgumentOutOfRangeException(nameof(state))
        };
        return SendCommandAsync("v1/presence",
            JsonContent.Create(new PresenceRequest(value), WireJson.Default.PresenceRequest), cancellationToken);
    }

    /// <summary>Updates the composing or paused state in the specified chat.</summary>
    public Task SendChatPresenceAsync(string chatJid, ChatPresenceState state, ChatPresenceMedia media = ChatPresenceMedia.Text,
        CancellationToken cancellationToken = default)
    {
        ArgumentException.ThrowIfNullOrWhiteSpace(chatJid);
        var presence = state switch
        {
            ChatPresenceState.Composing => "composing",
            ChatPresenceState.Paused => "paused",
            _ => throw new ArgumentOutOfRangeException(nameof(state))
        };
        var medium = media switch
        {
            ChatPresenceMedia.Text => "",
            ChatPresenceMedia.Audio => "audio",
            _ => throw new ArgumentOutOfRangeException(nameof(media))
        };
        return SendCommandAsync("v1/chats/presence",
            JsonContent.Create(new ChatPresenceRequest(chatJid, presence, medium), WireJson.Default.ChatPresenceRequest),
            cancellationToken);
    }

    /// <summary>Marks messages as read. Pass the sender JID for group receipts when it is available.</summary>
    public Task MarkReadAsync(string chatJid, string[] messageIds, DateTimeOffset timestamp, string? senderJid = null,
        string? receiptType = null, CancellationToken cancellationToken = default)
    {
        ArgumentException.ThrowIfNullOrWhiteSpace(chatJid);
        ArgumentNullException.ThrowIfNull(messageIds);
        ArgumentOutOfRangeException.ThrowIfZero(messageIds.Length, nameof(messageIds));
        var payload = new ReadReceiptRequest(chatJid, senderJid, messageIds, timestamp, receiptType);
        return SendCommandAsync("v1/messages/read", JsonContent.Create(payload, WireJson.Default.ReadReceiptRequest),
            cancellationToken);
    }

    /// <summary>Rejects an incoming call using its caller JID and call ID.</summary>
    public Task RejectCallAsync(string callerJid, string callId, CancellationToken cancellationToken = default)
    {
        ArgumentException.ThrowIfNullOrWhiteSpace(callerJid);
        ArgumentException.ThrowIfNullOrWhiteSpace(callId);
        return SendCommandAsync("v1/calls/reject",
            JsonContent.Create(new RejectCallRequest(callerJid, callId), WireJson.Default.RejectCallRequest), cancellationToken);
    }
}
