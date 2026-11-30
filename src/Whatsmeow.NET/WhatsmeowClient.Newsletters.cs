namespace Whatsmeow.NET;

public sealed partial class WhatsmeowClient
{
    /// <summary>Creates a newsletter channel with an optional description and JPEG picture.</summary>
    public Task<WhatsAppNewsletter> CreateNewsletterAsync(string name, string? description = null, byte[]? picture = null,
        CancellationToken cancellationToken = default)
    {
        ArgumentException.ThrowIfNullOrWhiteSpace(name);
        return ReadAsync(HttpMethod.Post, "v1/newsletters",
            Body(new NewsletterCreateRequest(name, description ?? "", picture), WireJson.Default.NewsletterCreateRequest),
            WireJson.Default.WhatsAppNewsletter, cancellationToken);
    }

    public Task FollowNewsletterAsync(string jid, CancellationToken cancellationToken = default) =>
        ExecuteAsync(HttpMethod.Post, "v1/newsletters/follow", JidBody(jid), cancellationToken);

    public Task UnfollowNewsletterAsync(string jid, CancellationToken cancellationToken = default) =>
        ExecuteAsync(HttpMethod.Post, "v1/newsletters/unfollow", JidBody(jid), cancellationToken);

    /// <summary>Reads newsletter metadata by JID. Returns null when Whatsmeow finds no newsletter.</summary>
    public Task<WhatsAppNewsletter?> GetNewsletterInfoAsync(string jid, CancellationToken cancellationToken = default) =>
        ReadOptionalAsync(HttpMethod.Post, "v1/newsletters/info", JidBody(jid), WireJson.Default.WhatsAppNewsletter,
            cancellationToken);

    /// <summary>Reads newsletter metadata from an invite key or a https://whatsapp.com/channel/ link.</summary>
    public Task<WhatsAppNewsletter?> GetNewsletterInfoWithInviteAsync(string key, CancellationToken cancellationToken = default)
    {
        ArgumentException.ThrowIfNullOrWhiteSpace(key);
        return ReadOptionalAsync(HttpMethod.Post, "v1/newsletters/info-from-invite",
            Body(new NewsletterInviteRequest(key), WireJson.Default.NewsletterInviteRequest), WireJson.Default.WhatsAppNewsletter,
            cancellationToken);
    }

    /// <summary>Reads newsletter posts. Count zero uses the upstream default; before pages back from a server ID.</summary>
    public Task<WhatsAppNewsletterMessage[]> GetNewsletterMessagesAsync(string jid, int count = 0, int before = 0,
        CancellationToken cancellationToken = default)
    {
        ArgumentException.ThrowIfNullOrWhiteSpace(jid);
        return ReadAsync(HttpMethod.Post, "v1/newsletters/messages",
            Body(new NewsletterQueryRequest(jid, count, before, null, 0), WireJson.Default.NewsletterQueryRequest),
            WireJson.Default.WhatsAppNewsletterMessageArray, cancellationToken);
    }

    /// <summary>Reads view and reaction updates for newsletter posts since a time or after a server ID.</summary>
    public Task<WhatsAppNewsletterMessage[]> GetNewsletterMessageUpdatesAsync(string jid, int count = 0,
        DateTimeOffset? since = null, int after = 0, CancellationToken cancellationToken = default)
    {
        ArgumentException.ThrowIfNullOrWhiteSpace(jid);
        return ReadAsync(HttpMethod.Post, "v1/newsletters/message-updates",
            Body(new NewsletterQueryRequest(jid, count, 0, since, after), WireJson.Default.NewsletterQueryRequest),
            WireJson.Default.WhatsAppNewsletterMessageArray, cancellationToken);
    }

    public Task<WhatsAppNewsletter[]> GetSubscribedNewslettersAsync(CancellationToken cancellationToken = default) =>
        ReadAsync(HttpMethod.Get, "v1/newsletters", null, WireJson.Default.WhatsAppNewsletterArray, cancellationToken);

    /// <summary>Marks newsletter posts as viewed by server message ID.</summary>
    public Task NewsletterMarkViewedAsync(string jid, int[] serverIds, CancellationToken cancellationToken = default)
    {
        ArgumentException.ThrowIfNullOrWhiteSpace(jid);
        ArgumentNullException.ThrowIfNull(serverIds);
        ArgumentOutOfRangeException.ThrowIfZero(serverIds.Length, nameof(serverIds));
        return ExecuteAsync(HttpMethod.Post, "v1/newsletters/viewed",
            Body(new NewsletterViewedRequest(jid, serverIds), WireJson.Default.NewsletterViewedRequest), cancellationToken);
    }

    /// <summary>Reacts to a newsletter post. Use an empty reaction to remove it and pass messageId to reuse an ID.</summary>
    public Task NewsletterSendReactionAsync(string jid, int serverId, string reaction, string? messageId = null,
        CancellationToken cancellationToken = default)
    {
        ArgumentException.ThrowIfNullOrWhiteSpace(jid);
        ArgumentNullException.ThrowIfNull(reaction);
        return ExecuteAsync(HttpMethod.Post, "v1/newsletters/reaction",
            Body(new NewsletterReactionRequest(jid, serverId, reaction, messageId ?? ""), WireJson.Default.NewsletterReactionRequest),
            cancellationToken);
    }

    /// <summary>Subscribes to live newsletter updates and returns how long the subscription lasts.</summary>
    public async Task<TimeSpan> NewsletterSubscribeLiveUpdatesAsync(string jid, CancellationToken cancellationToken = default)
    {
        var nanoseconds = await ReadValueAsync(HttpMethod.Post, "v1/newsletters/live-updates", JidBody(jid),
            WireJson.Default.Int64, cancellationToken).ConfigureAwait(false);
        return TimeSpan.FromTicks(nanoseconds / 100);
    }

    public Task NewsletterToggleMuteAsync(string jid, bool mute, CancellationToken cancellationToken = default)
    {
        ArgumentException.ThrowIfNullOrWhiteSpace(jid);
        return ExecuteAsync(HttpMethod.Post, "v1/newsletters/mute",
            Body(new NewsletterMuteRequest(jid, mute), WireJson.Default.NewsletterMuteRequest), cancellationToken);
    }

    /// <summary>Uploads unencrypted newsletter media and returns its handle.</summary>
    public Task<UploadedMedia> UploadNewsletterAsync(byte[] data, string mediaType, CancellationToken cancellationToken = default)
    {
        ArgumentNullException.ThrowIfNull(data);
        return UploadContentAsync("v1/newsletters/media/upload", new ByteArrayContent(data), mediaType, cancellationToken);
    }

    /// <summary>Streams newsletter media to the bridge without buffering it in client memory.</summary>
    public Task<UploadedMedia> UploadNewsletterReaderAsync(Stream data, string mediaType,
        CancellationToken cancellationToken = default)
    {
        ArgumentNullException.ThrowIfNull(data);
        return UploadContentAsync("v1/newsletters/media/upload-stream", new StreamContent(data), mediaType, cancellationToken);
    }

    private Task<UploadedMedia> UploadContentAsync(string path, HttpContent content, string mediaType,
        CancellationToken cancellationToken)
    {
        ArgumentException.ThrowIfNullOrWhiteSpace(mediaType);
        return ReadAsync(HttpMethod.Post, path + "?type=" + Uri.EscapeDataString(mediaType), content,
            WireJson.Default.UploadedMedia, cancellationToken, useDefaultTimeout: false);
    }
}
