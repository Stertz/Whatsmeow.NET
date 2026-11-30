using System.Net;
using System.Net.Http.Json;
using System.Text.Json;
using System.Text.Json.Serialization.Metadata;

namespace Whatsmeow.NET;

public sealed partial class WhatsmeowClient
{
    private static JsonContent Body<T>(T value, JsonTypeInfo<T> type) => JsonContent.Create(value, type);

    /// <summary>Sends a request whose successful response has no content.</summary>
    private async Task ExecuteAsync(HttpMethod method, string path, HttpContent? body, CancellationToken cancellationToken,
        bool useDefaultTimeout = true)
    {
        using var request = CreateRequest(method, path, body);
        using var timeout = useDefaultTimeout ? CreateRequestTimeout(cancellationToken) : null;
        using var response = await _http.SendAsync(request, timeout?.Token ?? cancellationToken).ConfigureAwait(false);
        _ = response.EnsureSuccessStatusCode();
    }

    /// <summary>Reads a result that the bridge reports as JSON null or an empty response when it is absent.</summary>
    private async Task<T?> ReadOptionalAsync<T>(HttpMethod method, string path, HttpContent? body, JsonTypeInfo<T> type,
        CancellationToken cancellationToken)
        where T : class
    {
        using var request = CreateRequest(method, path, body);
        using var timeout = CreateRequestTimeout(cancellationToken);
        using var response = await _http.SendAsync(request, timeout.Token).ConfigureAwait(false);
        _ = response.EnsureSuccessStatusCode();
        return response.StatusCode == HttpStatusCode.NoContent
            ? null
            : await response.Content.ReadFromJsonAsync(type, timeout.Token).ConfigureAwait(false);
    }

    private async Task<T> ReadValueAsync<T>(HttpMethod method, string path, HttpContent? body, JsonTypeInfo<T> type,
        CancellationToken cancellationToken, bool useDefaultTimeout = true)
        where T : struct
    {
        using var request = CreateRequest(method, path, body);
        using var timeout = useDefaultTimeout ? CreateRequestTimeout(cancellationToken) : null;
        var token = timeout?.Token ?? cancellationToken;
        using var response = await _http.SendAsync(request, token).ConfigureAwait(false);
        _ = response.EnsureSuccessStatusCode();
        await using var stream = await response.Content.ReadAsStreamAsync(token).ConfigureAwait(false);
        return await JsonSerializer.DeserializeAsync(stream, type, token).ConfigureAwait(false);
    }

    private static long ToNanoseconds(TimeSpan value) => checked(value.Ticks * 100);

    /// <summary>Reads a binary response without the response buffer limit, for media of any size.</summary>
    private async Task<byte[]> ReadBytesAsync(string path, HttpContent body, CancellationToken cancellationToken)
    {
        using var buffer = new MemoryStream();
        await CopyResponseToAsync(path, body, buffer, cancellationToken).ConfigureAwait(false);
        return buffer.ToArray();
    }

    /// <summary>Streams a binary response into the destination without buffering it in memory.</summary>
    private async Task CopyResponseToAsync(string path, HttpContent body, Stream destination, CancellationToken cancellationToken)
    {
        using var request = CreateRequest(HttpMethod.Post, path, body);
        using var response = await _http.SendAsync(request, HttpCompletionOption.ResponseHeadersRead, cancellationToken)
            .ConfigureAwait(false);
        _ = response.EnsureSuccessStatusCode();
        await using var stream = await response.Content.ReadAsStreamAsync(cancellationToken).ConfigureAwait(false);
        await stream.CopyToAsync(destination, cancellationToken).ConfigureAwait(false);
    }
}
