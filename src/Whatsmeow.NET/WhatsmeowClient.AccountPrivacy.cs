using System.Net.Http.Json;

namespace Whatsmeow.NET;

public sealed partial class WhatsmeowClient
{
    /// <summary>Reads account privacy settings. Whatsmeow returns empty values when retrieval fails.</summary>
    public Task<WhatsAppPrivacySettings> GetPrivacySettingsAsync(CancellationToken cancellationToken = default) =>
        ReadAsync(HttpMethod.Get, "v1/account/privacy", null, WireJson.Default.WhatsAppPrivacySettings, cancellationToken);

    /// <summary>Reads privacy settings and reports retrieval errors. Set ignoreCache to query the server.</summary>
    public Task<WhatsAppPrivacySettings> TryFetchPrivacySettingsAsync(bool ignoreCache = false,
        CancellationToken cancellationToken = default) =>
        ReadAsync(HttpMethod.Post, "v1/account/privacy/fetch",
            JsonContent.Create(new PrivacyFetchRequest(ignoreCache), WireJson.Default.PrivacyFetchRequest),
            WireJson.Default.WhatsAppPrivacySettings, cancellationToken);

    /// <summary>Updates one privacy value and returns the resulting settings.</summary>
    public Task<WhatsAppPrivacySettings> SetPrivacySettingAsync(string name, string value,
        CancellationToken cancellationToken = default)
    {
        ArgumentException.ThrowIfNullOrWhiteSpace(name);
        ArgumentNullException.ThrowIfNull(value);
        return ReadAsync(HttpMethod.Post, "v1/account/privacy",
            JsonContent.Create(new PrivacyChangeRequest(name, value), WireJson.Default.PrivacyChangeRequest),
            WireJson.Default.WhatsAppPrivacySettings, cancellationToken);
    }

    /// <summary>Lists the account's status audience settings.</summary>
    public Task<WhatsAppStatusPrivacy[]> GetStatusPrivacyAsync(CancellationToken cancellationToken = default) =>
        ReadAsync(HttpMethod.Get, "v1/account/status-privacy", null, WireJson.Default.WhatsAppStatusPrivacyArray, cancellationToken);

    /// <summary>Reads the blocklist. Returns null when the supplied hash still matches the server.</summary>
    public async Task<WhatsAppBlocklist?> GetBlocklistAsync(string? dhash = null, CancellationToken cancellationToken = default)
    {
        var result = await ReadAsync(HttpMethod.Get, "v1/account/blocklist?dhash=" + Uri.EscapeDataString(dhash ?? ""),
            null, WireJson.Default.BlocklistResponse, cancellationToken).ConfigureAwait(false);
        return result.Blocklist;
    }

    /// <summary>Blocks or unblocks the specified user and returns the updated list when available.</summary>
    public async Task<WhatsAppBlocklist?> UpdateBlocklistAsync(string jid, BlocklistAction action, string? dhash = null,
        CancellationToken cancellationToken = default)
    {
        ArgumentException.ThrowIfNullOrWhiteSpace(jid);
        var value = action switch
        {
            BlocklistAction.Block => "block",
            BlocklistAction.Unblock => "unblock",
            _ => throw new ArgumentOutOfRangeException(nameof(action))
        };
        var content = JsonContent.Create(new BlocklistChangeRequest(jid, value, dhash), WireJson.Default.BlocklistChangeRequest);
        var result = await ReadAsync(HttpMethod.Post, "v1/account/blocklist", content,
            WireJson.Default.BlocklistResponse, cancellationToken).ConfigureAwait(false);
        return result.Blocklist;
    }

    /// <summary>Lists the devices associated with user JIDs.</summary>
    public Task<string[]> GetUserDevicesAsync(string[] jids, CancellationToken cancellationToken = default)
    {
        ArgumentNullException.ThrowIfNull(jids);
        return ReadAsync(HttpMethod.Post, "v1/users/devices",
            JsonContent.Create(new UserDevicesRequest(jids), WireJson.Default.UserDevicesRequest),
            WireJson.Default.StringArray, cancellationToken);
    }
}
