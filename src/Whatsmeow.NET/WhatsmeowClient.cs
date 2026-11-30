using System.Net.Http.Headers;
using System.Net.Http.Json;
using System.Runtime.CompilerServices;
using System.Text.Json;
using System.Text.Json.Serialization.Metadata;

namespace Whatsmeow.NET;

/// <summary>Calls a local, authenticated Whatsmeow bridge. Reuse the client across operations.</summary>
public sealed partial class WhatsmeowClient : IDisposable
{
    private readonly HttpClient _http;
    private readonly AuthenticationHeaderValue _authorization;

    public WhatsmeowClient(Uri endpoint, string token)
        : this(new SocketsHttpHandler { AllowAutoRedirect = false, UseProxy = false, UseCookies = false }, endpoint, token)
    {
    }

    internal WhatsmeowClient(HttpMessageHandler handler, Uri endpoint, string token)
    {
        ArgumentNullException.ThrowIfNull(endpoint);
        ArgumentException.ThrowIfNullOrWhiteSpace(token);
        if (!endpoint.IsAbsoluteUri || endpoint.Scheme != Uri.UriSchemeHttp
            || endpoint.Host != "127.0.0.1" || endpoint.AbsolutePath != "/"
            || endpoint.Query.Length != 0 || endpoint.Fragment.Length != 0 || endpoint.UserInfo.Length != 0)
        {
            throw new ArgumentException("Use the bridge's HTTP loopback origin.", nameof(endpoint));
        }

        if (token.Length != 64 || token.AsSpan().ContainsAnyExcept("0123456789abcdefABCDEF"))
        {
            throw new ArgumentException("Use a 32-byte token encoded as hexadecimal.", nameof(token));
        }

        _authorization = new AuthenticationHeaderValue("Bearer", token);
        _http = new HttpClient(handler)
        {
            BaseAddress = endpoint,
            MaxResponseContentBufferSize = 16 * 1024 * 1024,
            Timeout = Timeout.InfiniteTimeSpan
        };
    }

    public Task<ConnectionStatus> GetStatusAsync(CancellationToken cancellationToken = default) =>
        ReadAsync(HttpMethod.Get, "v1/status", null, WireJson.Default.ConnectionStatus, cancellationToken);

    /// <summary>Opens the connection for a previously paired device.</summary>
    public Task<ConnectionStatus> ConnectAsync(CancellationToken cancellationToken = default) =>
        ReadAsync(HttpMethod.Post, "v1/connect", null, WireJson.Default.ConnectionStatus, cancellationToken);

    /// <summary>Closes the current connection while preserving the paired device.</summary>
    public Task<ConnectionStatus> DisconnectAsync(CancellationToken cancellationToken = default) =>
        ReadAsync(HttpMethod.Post, "v1/disconnect", null, WireJson.Default.ConnectionStatus, cancellationToken);

    /// <summary>Reads the paired device's cached contacts, including when the device is disconnected.</summary>
    public Task<WhatsAppContact[]> GetContactsAsync(CancellationToken cancellationToken = default) =>
        ReadAsync(HttpMethod.Get, "v1/contacts", null, WireJson.Default.WhatsAppContactArray, cancellationToken);

    /// <summary>Lists the authenticated device's joined groups.</summary>
    public Task<WhatsAppGroup[]> GetJoinedGroupsAsync(CancellationToken cancellationToken = default) =>
        ReadAsync(HttpMethod.Get, "v1/groups", null, WireJson.Default.WhatsAppGroupArray, cancellationToken);

    /// <summary>Reads metadata and participants for a group JID.</summary>
    public Task<WhatsAppGroup> GetGroupInfoAsync(string groupJid, CancellationToken cancellationToken = default) =>
        ReadAsync(HttpMethod.Get, GroupPath("info", groupJid),
            null, WireJson.Default.WhatsAppGroup, cancellationToken);

    /// <summary>Streams QR values to render locally and a final pairing outcome.</summary>
    public async IAsyncEnumerable<PairingUpdate> PairWithQrAsync(
        [EnumeratorCancellation] CancellationToken cancellationToken = default)
    {
        await foreach (var update in ReadStreamAsync(HttpMethod.Post, "v1/pair", WireJson.Default.PairingUpdate, cancellationToken)
            .ConfigureAwait(false))
        {
            yield return update;
            if (update.IsTerminal)
            {
                yield break;
            }
        }

        throw new EndOfStreamException("The bridge ended pairing without a final outcome.");
    }

    /// <summary>Streams live text events. A disconnected or overrun stream ends with an exception.</summary>
    public async IAsyncEnumerable<ReceivedTextMessage> WatchTextMessagesAsync(
        [EnumeratorCancellation] CancellationToken cancellationToken = default)
    {
        await foreach (var message in ReadStreamAsync(HttpMethod.Get, "v1/events/messages/text",
                WireJson.Default.ReceivedTextMessage, cancellationToken).ConfigureAwait(false))
        {
            yield return message;
        }

        throw new EndOfStreamException("The bridge ended the text message stream.");
    }

    /// <summary>Sends a text message to a WhatsApp JID. Check the outcome before repeating a failed send.</summary>
    public Task<SentMessage> SendTextAsync(string recipient, string text, CancellationToken cancellationToken = default)
    {
        ArgumentException.ThrowIfNullOrWhiteSpace(recipient);
        ArgumentException.ThrowIfNullOrWhiteSpace(text);
        var body = JsonContent.Create(new SendTextRequest(recipient, text), WireJson.Default.SendTextRequest);
        return ReadAsync(HttpMethod.Post, "v1/messages/text", body, WireJson.Default.SentMessage, cancellationToken);
    }

    /// <summary>Uploads and sends a JPEG or PNG image of up to 4 MiB to a WhatsApp JID.</summary>
    public Task<SentMessage> SendImageAsync(
        string recipient, byte[] image, string? caption = null, CancellationToken cancellationToken = default)
    {
        ArgumentException.ThrowIfNullOrWhiteSpace(recipient);
        ArgumentNullException.ThrowIfNull(image);
        ArgumentOutOfRangeException.ThrowIfLessThan(image.Length, 1, nameof(image));
        ArgumentOutOfRangeException.ThrowIfGreaterThan(image.Length, 4 * 1024 * 1024, nameof(image));
        var body = JsonContent.Create(new SendImageRequest(recipient, image, caption), WireJson.Default.SendImageRequest);
        return ReadAsync(HttpMethod.Post, "v1/messages/image", body, WireJson.Default.SentMessage, cancellationToken);
    }

    public void Dispose() => _http.Dispose();

    private async Task<T> ReadAsync<T>(
        HttpMethod method, string path, HttpContent? body, JsonTypeInfo<T> type, CancellationToken cancellationToken,
        bool useDefaultTimeout = true)
        where T : class
    {
        using var request = CreateRequest(method, path, body);
        using var timeout = useDefaultTimeout ? CreateRequestTimeout(cancellationToken) : null;
        var token = timeout?.Token ?? cancellationToken;
        using var response = await _http.SendAsync(request, token).ConfigureAwait(false);
        _ = response.EnsureSuccessStatusCode();
        return await response.Content.ReadFromJsonAsync(type, token).ConfigureAwait(false)
            ?? throw new JsonException("The bridge sent an empty result.");
    }

    private async IAsyncEnumerable<T> ReadStreamAsync<T>(
        HttpMethod method, string path, JsonTypeInfo<T> type, [EnumeratorCancellation] CancellationToken cancellationToken)
        where T : class
    {
        var response = await OpenStreamResponseAsync(method, path, cancellationToken).ConfigureAwait(false);
        using var stream = new WhatsAppStream<T>(response, type);
        await foreach (var item in stream.ReadAllAsync(cancellationToken).ConfigureAwait(false))
        {
            yield return item;
        }
    }

    private async Task<HttpResponseMessage> OpenStreamResponseAsync(HttpMethod method, string path, CancellationToken cancellationToken,
        bool useDefaultTimeout = true)
    {
        using var request = CreateRequest(method, path, null);
        using var timeout = useDefaultTimeout ? CreateRequestTimeout(cancellationToken) : null;
        var token = timeout?.Token ?? cancellationToken;
        var response = await _http.SendAsync(request, HttpCompletionOption.ResponseHeadersRead, token).ConfigureAwait(false);
        if (!response.IsSuccessStatusCode)
        {
            using (response)
            {
                _ = response.EnsureSuccessStatusCode();
            }
        }

        return response;
    }

    private static CancellationTokenSource CreateRequestTimeout(CancellationToken cancellationToken)
    {
        var timeout = CancellationTokenSource.CreateLinkedTokenSource(cancellationToken);
        timeout.CancelAfter(TimeSpan.FromSeconds(100));
        return timeout;
    }

    private HttpRequestMessage CreateRequest(HttpMethod method, string path, HttpContent? body)
    {
        var request = new HttpRequestMessage(method, path) { Content = body };
        request.Headers.Authorization = _authorization;
        return request;
    }
}
