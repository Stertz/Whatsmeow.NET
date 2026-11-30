namespace Whatsmeow.NET;

public sealed partial class WhatsmeowClient
{
    private const string HistorySyncType = "WAWebProtobufsHistorySync.HistorySync";

    /// <summary>
    /// Downloads and decrypts the media of a message such as WAWebProtobufsE2E.ImageMessage. A 404, 410, or 403 status means
    /// that the media server no longer has the file; request it again with SendMediaRetryReceiptAsync.
    /// </summary>
    public Task<byte[]> DownloadAsync(WhatsAppProtobuf message, CancellationToken cancellationToken = default) =>
        ReadBytesAsync("v1/media/download", ProtobufBody(message), cancellationToken);

    /// <summary>Downloads the media of a message into a stream without buffering it in memory.</summary>
    public Task DownloadToFileAsync(WhatsAppProtobuf message, Stream destination, CancellationToken cancellationToken = default) =>
        CopyResponseToAsync("v1/media/download-to-file", ProtobufBody(message), Destination(destination), cancellationToken);

    /// <summary>
    /// Downloads the first media found in an encoded WAWebProtobufsE2E.Message. HTTP 422 means that the message has no
    /// downloadable media.
    /// </summary>
    public Task<byte[]> DownloadAnyAsync(byte[] message, CancellationToken cancellationToken = default)
    {
        ArgumentNullException.ThrowIfNull(message);
        return ReadBytesAsync("v1/media/download-any", Body(new PeerMessageRequest(message), WireJson.Default.PeerMessageRequest),
            cancellationToken);
    }

    /// <summary>Downloads the thumbnail of a message type with thumbnail fields, such as WAWebProtobufsE2E.ImageMessage.</summary>
    public Task<byte[]> DownloadThumbnailAsync(WhatsAppProtobuf message, CancellationToken cancellationToken = default) =>
        ReadBytesAsync("v1/media/download-thumbnail", ProtobufBody(message), cancellationToken);

    /// <summary>Downloads media described by an encoded WAMediaTransport.WAMediaTransport.Integral from Messenger.</summary>
    public Task<byte[]> DownloadFbAsync(byte[] transport, string mediaType, CancellationToken cancellationToken = default) =>
        ReadBytesAsync("v1/media/download-fb", TransportBody(transport, mediaType), cancellationToken);

    public Task DownloadFbToFileAsync(byte[] transport, string mediaType, Stream destination,
        CancellationToken cancellationToken = default) =>
        CopyResponseToAsync("v1/media/download-fb-to-file", TransportBody(transport, mediaType), Destination(destination),
            cancellationToken);

    /// <summary>Downloads media from its direct path, hashes, and key. Set allowNoHash when the hashes are unknown.</summary>
    public Task<byte[]> DownloadMediaWithPathAsync(string directPath, byte[]? encFileHash, byte[]? fileHash, byte[] mediaKey,
        string mediaType, string mmsType, bool allowNoHash = false, CancellationToken cancellationToken = default) =>
        ReadBytesAsync("v1/media/download-path",
            MediaPathBody(directPath, encFileHash, fileHash, mediaKey, mediaType, mmsType, allowNoHash), cancellationToken);

    public Task DownloadMediaWithPathToFileAsync(string directPath, byte[]? encFileHash, byte[]? fileHash, byte[] mediaKey,
        string mediaType, string mmsType, Stream destination, bool allowNoHash = false,
        CancellationToken cancellationToken = default) =>
        CopyResponseToAsync("v1/media/download-path-to-file",
            MediaPathBody(directPath, encFileHash, fileHash, mediaKey, mediaType, mmsType, allowNoHash), Destination(destination),
            cancellationToken);

    /// <summary>Downloads unencrypted media, such as newsletter media, by direct path.</summary>
    public Task<byte[]> DownloadMediaWithOnlyPathAsync(string directPath, CancellationToken cancellationToken = default) =>
        ReadBytesAsync("v1/media/download-only-path", OnlyPathBody(directPath), cancellationToken);

    public Task DownloadMediaWithOnlyPathToFileAsync(string directPath, Stream destination,
        CancellationToken cancellationToken = default) =>
        CopyResponseToAsync("v1/media/download-only-path-to-file", OnlyPathBody(directPath), Destination(destination),
            cancellationToken);

    /// <summary>Downloads and decodes a history sync blob from an encoded WAWebProtobufsE2E.HistorySyncNotification.</summary>
    public async Task<WhatsAppProtobuf> DownloadHistorySyncAsync(byte[] notification, bool synchronousStorage = false,
        CancellationToken cancellationToken = default)
    {
        ArgumentNullException.ThrowIfNull(notification);
        var data = await ReadBytesAsync("v1/media/history-sync",
            Body(new HistorySyncDownloadRequest(notification, synchronousStorage), WireJson.Default.HistorySyncDownloadRequest),
            cancellationToken).ConfigureAwait(false);
        return new(HistorySyncType, data);
    }

    /// <summary>Deletes uploaded media, such as a history sync blob that has been processed.</summary>
    public Task DeleteMediaAsync(string mediaType, string directPath, byte[]? encFileHash, string? encHandle,
        CancellationToken cancellationToken = default) =>
        ExecuteAsync(HttpMethod.Post, "v1/media/delete",
            Body(new DeleteMediaRequest(Required(mediaType), Required(directPath), encFileHash, encHandle ?? ""),
                WireJson.Default.DeleteMediaRequest), cancellationToken);

    /// <summary>Streams media to the bridge, which encrypts it through a temporary file before uploading it.</summary>
    public Task<UploadedMedia> UploadReaderAsync(Stream plaintext, string mediaType, CancellationToken cancellationToken = default)
    {
        ArgumentNullException.ThrowIfNull(plaintext);
        return UploadContentAsync("v1/media/upload-stream", new StreamContent(plaintext), mediaType, cancellationToken);
    }

    private static System.Net.Http.Json.JsonContent ProtobufBody(WhatsAppProtobuf message)
    {
        ArgumentNullException.ThrowIfNull(message);
        return Body(message, WireJson.Default.WhatsAppProtobuf);
    }

    private static System.Net.Http.Json.JsonContent TransportBody(byte[] transport, string mediaType)
    {
        ArgumentNullException.ThrowIfNull(transport);
        return Body(new TransportRequest(transport, Required(mediaType)), WireJson.Default.TransportRequest);
    }

    private static System.Net.Http.Json.JsonContent MediaPathBody(string directPath, byte[]? encFileHash, byte[]? fileHash,
        byte[] mediaKey, string mediaType, string mmsType, bool allowNoHash)
    {
        ArgumentNullException.ThrowIfNull(mediaKey);
        ArgumentNullException.ThrowIfNull(mmsType);
        return Body(new MediaPathRequest(Required(directPath), encFileHash, fileHash, mediaKey, Required(mediaType), mmsType,
            allowNoHash), WireJson.Default.MediaPathRequest);
    }

    private static System.Net.Http.Json.JsonContent OnlyPathBody(string directPath) =>
        Body(new OnlyPathRequest(Required(directPath)), WireJson.Default.OnlyPathRequest);

    private static Stream Destination(Stream destination)
    {
        ArgumentNullException.ThrowIfNull(destination);
        return destination;
    }
}
