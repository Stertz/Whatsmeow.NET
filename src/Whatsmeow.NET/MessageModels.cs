using System.Text.Json;

namespace Whatsmeow.NET;

/// <summary>
/// Identifies an existing message for Whatsmeow operations. Read it from a Message event with
/// <see cref="WhatsAppIncomingMessage.FromEvent"/> or fill in the fields that identify the message.
/// </summary>
public sealed record WhatsAppMessageInfo
{
    public required string Chat { get; init; }
    public string? Sender { get; init; }
    public bool IsFromMe { get; init; }
    public bool IsGroup { get; init; }
    public string? AddressingMode { get; init; }
    public string? SenderAlt { get; init; }
    public string? RecipientAlt { get; init; }
    public string? BroadcastListOwner { get; init; }
    public WhatsAppBroadcastRecipient[]? BroadcastRecipients { get; init; }
    public required string Id { get; init; }
    public int ServerId { get; init; }
    public string? Type { get; init; }
    public string? PushName { get; init; }
    public DateTimeOffset Timestamp { get; init; }
    public string? Category { get; init; }
    public bool Multicast { get; init; }
    public string? MediaType { get; init; }
    public string? Edit { get; init; }
    public WhatsAppBotMessageInfo? MsgBotInfo { get; init; }
    public MessageSendMetadata? MsgMetaInfo { get; init; }
    public bool IsNewsletterStatus { get; init; }
    public WhatsAppDeviceSentMeta? DeviceSentMeta { get; init; }
}

public sealed record WhatsAppBroadcastRecipient(string? Lid, string? Pn);

public sealed record WhatsAppBotMessageInfo(string? EditType, string? EditTargetId, DateTimeOffset? EditSenderTimestampMs,
    string? ClientThreadId);

public sealed record WhatsAppDeviceSentMeta(string? DestinationJid, string? Phash);

/// <summary>A received message: its information and the encoded WAWebProtobufsE2E.Message.</summary>
public sealed record WhatsAppIncomingMessage(WhatsAppMessageInfo Info, byte[] Message)
{
    /// <summary>Reads the message information and protobuf from a Message event.</summary>
    /// <exception cref="ArgumentException">The event is not a Message event with message content.</exception>
    public static WhatsAppIncomingMessage FromEvent(WhatsAppEvent message)
    {
        ArgumentNullException.ThrowIfNull(message);
        if (message.Type != "Message" || message.Data is not { ValueKind: JsonValueKind.Object } data
            || !data.TryGetProperty("Info", out var info)
            || !data.TryGetProperty("Message", out var content) || content.ValueKind != JsonValueKind.Object)
        {
            throw new ArgumentException("Use a Message event with message content.", nameof(message));
        }

        var protobuf = content.Deserialize(WireJson.Default.WhatsAppProtobuf)!;
        return new(info.Deserialize(WireJson.Default.WhatsAppMessageInfo)!, protobuf.Protobuf);
    }
}
