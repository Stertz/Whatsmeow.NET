namespace Whatsmeow.NET;

/// <summary>Chooses which connections use a proxy. By default, the proxy applies to the websocket and to media.</summary>
public sealed record WhatsAppProxyOptions
{
    public bool NoWebsocket { get; init; }
    public bool OnlyLogin { get; init; }
    public bool NoMedia { get; init; }
}

/// <summary>
/// Settings for an HTTP client that the bridge builds from Go's default transport. Without a proxy URL, the client uses
/// the bridge's environment proxy unless DisableProxy is set. Avoid a timeout on the websocket client, because it limits
/// the lifetime of the connection.
/// </summary>
public sealed record WhatsAppHttpClientOptions
{
    public TimeSpan Timeout { get; init; }
    public string? ProxyUrl { get; init; }
    public bool DisableProxy { get; init; }
    public bool DisableKeepAlives { get; init; }
    public int MaxIdleConnectionsPerHost { get; init; }
    public TimeSpan IdleConnectionTimeout { get; init; }
}

/// <summary>One change in an app state patch, with an encoded WASyncAction.SyncActionValue.</summary>
public sealed record WhatsAppAppStateMutation(string[] Index, int Version, byte[] Value);

public sealed partial class WhatsmeowClient
{
    /// <summary>Fetches app state updates of a patch type, such as "regular_high". Set fullSync to discard the cache.</summary>
    public Task FetchAppStateAsync(string name, bool fullSync = false, bool onlyIfNotSynced = false,
        CancellationToken cancellationToken = default) =>
        ExecuteAsync(HttpMethod.Post, "v1/app-state/fetch",
            Body(new AppStateFetchRequest(Required(name), fullSync, onlyIfNotSynced), WireJson.Default.AppStateFetchRequest),
            cancellationToken);

    /// <summary>Sends an app state patch, such as a mute, pin, or archive change.</summary>
    public Task SendAppStateAsync(string type, WhatsAppAppStateMutation[] mutations, DateTimeOffset? timestamp = null,
        CancellationToken cancellationToken = default)
    {
        ArgumentNullException.ThrowIfNull(mutations);
        ArgumentOutOfRangeException.ThrowIfZero(mutations.Length, nameof(mutations));
        return ExecuteAsync(HttpMethod.Post, "v1/app-state/send",
            Body(new AppStateSendRequest(timestamp, Required(type), mutations), WireJson.Default.AppStateSendRequest),
            cancellationToken);
    }

    /// <summary>
    /// Sends a Messenger or Instagram message application payload, such as WAConsumerApplication.ConsumerApplication,
    /// with an optional encoded WAMsgApplication.MessageApplication.Metadata.
    /// </summary>
    public Task<MessageSendResult> SendFbMessageAsync(string recipient, WhatsAppProtobuf message, byte[]? metadata = null,
        MessageSendOptions? options = null, CancellationToken cancellationToken = default)
    {
        ArgumentNullException.ThrowIfNull(message);
        return ReadAsync(HttpMethod.Post, "v1/messages/fb",
            Body(new FbMessageRequest(Required(recipient), message, metadata, options), WireJson.Default.FbMessageRequest),
            WireJson.Default.MessageSendResult, cancellationToken, useDefaultTimeout: false);
    }

    /// <summary>Sets an http, https, or socks5 proxy URL. Pass null to connect directly.</summary>
    public Task SetProxyAsync(string? proxyUrl, WhatsAppProxyOptions? options = null, CancellationToken cancellationToken = default) =>
        SendProxyAsync(new ProxyRequest(proxyUrl ?? "", false, Options(options)), cancellationToken);

    /// <summary>Uses the proxy from the bridge process's HTTP_PROXY, HTTPS_PROXY, and NO_PROXY variables.</summary>
    public Task SetProxyFromEnvironmentAsync(WhatsAppProxyOptions? options = null, CancellationToken cancellationToken = default) =>
        SendProxyAsync(new ProxyRequest("", true, Options(options)), cancellationToken);

    /// <summary>Sets a proxy from an address that Whatsmeow parses, such as "socks5://user:pass@host:1080".</summary>
    public Task SetProxyAddressAsync(string address, WhatsAppProxyOptions? options = null,
        CancellationToken cancellationToken = default) =>
        ExecuteAsync(HttpMethod.Post, "v1/client/proxy-address",
            Body(new ProxyAddressRequest(Required(address), Options(options)), WireJson.Default.ProxyAddressRequest),
            cancellationToken);

    /// <summary>Sets a SOCKS5 proxy by host and port, with optional credentials.</summary>
    public Task SetSocksProxyAsync(string address, string? username = null, string? password = null,
        WhatsAppProxyOptions? options = null, CancellationToken cancellationToken = default) =>
        ExecuteAsync(HttpMethod.Post, "v1/client/socks-proxy",
            Body(new SocksProxyRequest(Required(address), username ?? "", password ?? "", Options(options)),
                WireJson.Default.SocksProxyRequest), cancellationToken);

    /// <summary>Replaces the HTTP client used for media uploads and downloads.</summary>
    public Task SetMediaHttpClientAsync(WhatsAppHttpClientOptions options, CancellationToken cancellationToken = default) =>
        SetHttpClientAsync("media", options, cancellationToken);

    /// <summary>Replaces the HTTP client used for the websocket after login.</summary>
    public Task SetWebsocketHttpClientAsync(WhatsAppHttpClientOptions options, CancellationToken cancellationToken = default) =>
        SetHttpClientAsync("websocket", options, cancellationToken);

    /// <summary>Replaces the HTTP client used for the websocket before login.</summary>
    public Task SetPreLoginHttpClientAsync(WhatsAppHttpClientOptions options, CancellationToken cancellationToken = default) =>
        SetHttpClientAsync("pre-login", options, cancellationToken);

    private Task SendProxyAsync(ProxyRequest request, CancellationToken cancellationToken) =>
        ExecuteAsync(HttpMethod.Post, "v1/client/proxy", Body(request, WireJson.Default.ProxyRequest), cancellationToken);

    private static ProxyOptionsRequest Options(WhatsAppProxyOptions? options) =>
        new(options?.NoWebsocket ?? false, options?.OnlyLogin ?? false, options?.NoMedia ?? false);

    private Task SetHttpClientAsync(string kind, WhatsAppHttpClientOptions options, CancellationToken cancellationToken)
    {
        ArgumentNullException.ThrowIfNull(options);
        ArgumentOutOfRangeException.ThrowIfLessThan(options.Timeout, TimeSpan.Zero, nameof(options));
        ArgumentOutOfRangeException.ThrowIfLessThan(options.IdleConnectionTimeout, TimeSpan.Zero, nameof(options));
        ArgumentOutOfRangeException.ThrowIfNegative(options.MaxIdleConnectionsPerHost, nameof(options));
        var request = new HttpClientRequest(ToNanoseconds(options.Timeout), options.ProxyUrl ?? "", options.DisableProxy,
            options.DisableKeepAlives, options.MaxIdleConnectionsPerHost, ToNanoseconds(options.IdleConnectionTimeout));
        return ExecuteAsync(HttpMethod.Post, "v1/client/http/" + kind, Body(request, WireJson.Default.HttpClientRequest),
            cancellationToken);
    }
}
