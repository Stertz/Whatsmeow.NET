namespace Whatsmeow.NET;

public sealed partial class WhatsmeowClient
{
    /// <summary>Checks which phone numbers are registered on WhatsApp. Include the country code, optionally with a leading +.</summary>
    public Task<WhatsAppNumberStatus[]> IsOnWhatsAppAsync(string[] phones, CancellationToken cancellationToken = default)
    {
        ArgumentNullException.ThrowIfNull(phones);
        return ReadAsync(HttpMethod.Post, "v1/users/on-whatsapp", Body(new PhonesRequest(phones), WireJson.Default.PhonesRequest),
            WireJson.Default.WhatsAppNumberStatusArray, cancellationToken);
    }

    /// <summary>Reads status, picture ID, devices, LID, and verified business name by user JID.</summary>
    public Task<Dictionary<string, WhatsAppUserInfo>> GetUserInfoAsync(string[] jids, CancellationToken cancellationToken = default)
    {
        ArgumentNullException.ThrowIfNull(jids);
        return ReadAsync(HttpMethod.Post, "v1/users/info", Body(new JidListRequest(jids), WireJson.Default.JidListRequest),
            WireJson.Default.DictionaryStringWhatsAppUserInfo, cancellationToken);
    }

    /// <summary>Reads a user or group photo. Returns null when there is no photo or the existing ID is current.</summary>
    public Task<WhatsAppProfilePicture?> GetProfilePictureInfoAsync(string jid, WhatsAppProfilePictureOptions? options = null,
        CancellationToken cancellationToken = default)
    {
        ArgumentException.ThrowIfNullOrWhiteSpace(jid);
        options ??= new();
        var request = new ProfilePictureRequest(jid, options.Preview, options.ExistingId, options.IsCommunity,
            options.CommonGroupJid, options.InviteCode, options.PersonaId);
        return ReadOptionalAsync(HttpMethod.Post, "v1/users/profile-picture",
            Body(request, WireJson.Default.ProfilePictureRequest), WireJson.Default.WhatsAppProfilePicture, cancellationToken);
    }

    /// <summary>Reads the business profile of a WhatsApp Business account.</summary>
    public Task<WhatsAppBusinessProfile> GetBusinessProfileAsync(string jid, CancellationToken cancellationToken = default) =>
        ReadAsync(HttpMethod.Post, "v1/users/business-profile", JidBody(jid), WireJson.Default.WhatsAppBusinessProfile,
            cancellationToken);

    /// <summary>Returns the account's contact QR link code. Set revoke to replace the existing code.</summary>
    public Task<string> GetContactQrLinkAsync(bool revoke = false, CancellationToken cancellationToken = default) =>
        ReadAsync(HttpMethod.Post, "v1/users/contact-link", Body(new RevokeRequest(revoke), WireJson.Default.RevokeRequest),
            WireJson.Default.String, cancellationToken);

    /// <summary>Resolves a contact QR link code to the user that created it.</summary>
    public Task<WhatsAppContactLinkTarget> ResolveContactQrLinkAsync(string code, CancellationToken cancellationToken = default) =>
        ReadAsync(HttpMethod.Post, "v1/users/contact-link/resolve", CodeBody(code), WireJson.Default.WhatsAppContactLinkTarget,
            cancellationToken);

    /// <summary>Resolves a business message link code to the business and its prefilled message.</summary>
    public Task<WhatsAppBusinessLinkTarget> ResolveBusinessMessageLinkAsync(string code,
        CancellationToken cancellationToken = default) =>
        ReadAsync(HttpMethod.Post, "v1/users/business-link/resolve", CodeBody(code),
            WireJson.Default.WhatsAppBusinessLinkTarget, cancellationToken);

    /// <summary>Sets the account's about text, status emoji, or both. A duration makes the status temporary.</summary>
    public Task SetStatusMessageAsync(string? text, string? emoji = null, TimeSpan? duration = null,
        CancellationToken cancellationToken = default)
    {
        if (text is null && emoji is null)
        {
            throw new ArgumentException("Provide status text, an emoji, or both.", nameof(text));
        }

        var seconds = (long)(duration ?? TimeSpan.Zero).TotalSeconds;
        ArgumentOutOfRangeException.ThrowIfNegative(seconds, nameof(duration));
        return ExecuteAsync(HttpMethod.Post, "v1/account/status-message",
            Body(new StatusMessageRequest(text, emoji, seconds), WireJson.Default.StatusMessageRequest), cancellationToken);
    }

    /// <summary>Asks WhatsApp to send presence updates for a user. Updates arrive as Presence events.</summary>
    public Task SubscribePresenceAsync(string jid, CancellationToken cancellationToken = default) =>
        ExecuteAsync(HttpMethod.Post, "v1/users/presence/subscribe", JidBody(jid), cancellationToken);

    /// <summary>Sets a chat's disappearing message timer. Use TimeSpan.Zero to turn it off.</summary>
    public Task SetDisappearingTimerAsync(string chatJid, TimeSpan timer, DateTimeOffset? settingTimestamp = null,
        CancellationToken cancellationToken = default)
    {
        ArgumentException.ThrowIfNullOrWhiteSpace(chatJid);
        var request = new DisappearingTimerRequest(chatJid, ToNanoseconds(timer), settingTimestamp);
        return ExecuteAsync(HttpMethod.Post, "v1/chats/disappearing-timer",
            Body(request, WireJson.Default.DisappearingTimerRequest), cancellationToken);
    }

    /// <summary>Sets the disappearing message timer for new chats. Use TimeSpan.Zero to turn it off.</summary>
    public Task SetDefaultDisappearingTimerAsync(TimeSpan timer, CancellationToken cancellationToken = default) =>
        ExecuteAsync(HttpMethod.Post, "v1/account/default-disappearing-timer",
            Body(new TimerRequest(ToNanoseconds(timer)), WireJson.Default.TimerRequest), cancellationToken);

    /// <summary>Lists the AI bots available to the account.</summary>
    public Task<WhatsAppBot[]> GetBotListV2Async(CancellationToken cancellationToken = default) =>
        ReadAsync(HttpMethod.Get, "v1/bots", null, WireJson.Default.WhatsAppBotArray, cancellationToken);

    /// <summary>Reads the profiles of AI bots returned by GetBotListV2Async.</summary>
    public Task<WhatsAppBotProfile[]> GetBotProfilesAsync(WhatsAppBot[] bots, CancellationToken cancellationToken = default)
    {
        ArgumentNullException.ThrowIfNull(bots);
        return ReadAsync(HttpMethod.Post, "v1/bots/profiles",
            Body(new BotProfilesRequest(bots), WireJson.Default.BotProfilesRequest), WireJson.Default.WhatsAppBotProfileArray,
            cancellationToken);
    }

    /// <summary>Stores a mapping between a LID and a phone-number JID, in either order.</summary>
    public Task StoreLidPnMappingAsync(string first, string second, CancellationToken cancellationToken = default)
    {
        ArgumentException.ThrowIfNullOrWhiteSpace(first);
        ArgumentException.ThrowIfNullOrWhiteSpace(second);
        return ExecuteAsync(HttpMethod.Post, "v1/users/lid-mapping",
            Body(new LidMappingRequest(first, second), WireJson.Default.LidMappingRequest), cancellationToken);
    }

    /// <summary>Reads an order from an order message, using the order ID and its base64 token.</summary>
    public Task<WhatsAppOrder> GetOrderDetailsAsync(string orderId, string token, CancellationToken cancellationToken = default)
    {
        ArgumentException.ThrowIfNullOrWhiteSpace(orderId);
        ArgumentException.ThrowIfNullOrWhiteSpace(token);
        return ReadAsync(HttpMethod.Post, "v1/business/orders",
            Body(new OrderRequest(orderId, token), WireJson.Default.OrderRequest), WireJson.Default.WhatsAppOrder,
            cancellationToken);
    }

    /// <summary>Reads a sticker pack and the download details of its stickers.</summary>
    public Task<WhatsAppStickerPack> FetchStickerPackAsync(string packId, CancellationToken cancellationToken = default)
    {
        ArgumentException.ThrowIfNullOrWhiteSpace(packId);
        return ReadAsync(HttpMethod.Post, "v1/stickers/packs",
            Body(new StickerPackRequest(packId), WireJson.Default.StickerPackRequest), WireJson.Default.WhatsAppStickerPack,
            cancellationToken);
    }

    private static System.Net.Http.Json.JsonContent JidBody(string jid)
    {
        ArgumentException.ThrowIfNullOrWhiteSpace(jid);
        return Body(new JidRequest(jid), WireJson.Default.JidRequest);
    }

    private static System.Net.Http.Json.JsonContent CodeBody(string code)
    {
        ArgumentException.ThrowIfNullOrWhiteSpace(code);
        return Body(new CodeRequest(code), WireJson.Default.CodeRequest);
    }
}
