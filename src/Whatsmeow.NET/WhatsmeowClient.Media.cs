using System.Net.Http.Json;

namespace Whatsmeow.NET;

public static class WhatsAppMediaType
{
    public const string Image = "WhatsApp Image Keys";
    public const string Video = "WhatsApp Video Keys";
    public const string Audio = "WhatsApp Audio Keys";
    public const string Document = "WhatsApp Document Keys";
    public const string History = "WhatsApp History Keys";
    public const string AppState = "WhatsApp App State Keys";
    public const string StickerPack = "WhatsApp Sticker Pack Keys";
    public const string LinkThumbnail = "WhatsApp Link Thumbnail Keys";
}

public sealed record MessageSendOptions
{
    public string? Id { get; init; }
    public string? InlineBotJid { get; init; }
    public bool Peer { get; init; }
    public long TimeoutNanoseconds { get; init; }
    public string? MediaHandle { get; init; }
    public MessageSendMetadata? Meta { get; init; }
    public byte[][]? AdditionalNodes { get; init; }
    public bool CheckPermissions { get; init; }
}

public sealed record MessageSendMetadata
{
    public string? TargetId { get; init; }
    public string? TargetSender { get; init; }
    public string? TargetChat { get; init; }
    public bool? DeprecatedLidSession { get; init; }
    public string? ThreadMessageId { get; init; }
    public string? ThreadMessageSenderJid { get; init; }
}

public sealed record MessageSendResult(string Id, DateTimeOffset Timestamp, long ServerId, string Sender, string Chat,
    MessageSendTimings Timings);

/// <summary>Debug timings in nanoseconds.</summary>
public sealed record MessageSendTimings(long LidFetch, long Queue, long Marshal, long GetParticipants, long GetDevices,
    long GroupEncrypt, long PeerEncrypt, long Send, long Resp, long Retry);

public sealed record UploadedMedia(string Url, string DirectPath, string Handle, string ObjectId, byte[]? MediaKey,
    byte[]? FileEncSha256, byte[]? FileSha256, ulong FileLength, byte[]? StreamingSidecar)
{
    public override string ToString() => nameof(UploadedMedia);
}

public sealed partial class WhatsmeowClient
{
    /// <summary>Sends a serialized WhatsApp protobuf Message and returns the complete send result.</summary>
    public Task<MessageSendResult> SendMessageAsync(string recipient, byte[] protobufMessage,
        MessageSendOptions? options = null, CancellationToken cancellationToken = default)
    {
        ArgumentException.ThrowIfNullOrWhiteSpace(recipient);
        ArgumentNullException.ThrowIfNull(protobufMessage);
        var payload = new RawSendRequest(recipient, protobufMessage, options);
        return ReadAsync(HttpMethod.Post, "v1/messages/raw",
            JsonContent.Create(payload, WireJson.Default.RawSendRequest), WireJson.Default.MessageSendResult,
            cancellationToken, useDefaultTimeout: false);
    }

    /// <summary>Uploads media and returns the handles, encryption data, hashes, and size from Whatsmeow.</summary>
    public Task<UploadedMedia> UploadAsync(byte[] plaintext, string mediaType, CancellationToken cancellationToken = default)
    {
        ArgumentNullException.ThrowIfNull(plaintext);
        ArgumentException.ThrowIfNullOrWhiteSpace(mediaType);
        return ReadAsync(HttpMethod.Post, "v1/media/upload?type=" + Uri.EscapeDataString(mediaType),
            new ByteArrayContent(plaintext), WireJson.Default.UploadedMedia, cancellationToken, useDefaultTimeout: false);
    }
}
