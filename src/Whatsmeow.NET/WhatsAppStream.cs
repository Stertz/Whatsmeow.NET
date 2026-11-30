using System.Runtime.CompilerServices;
using System.Text.Json;
using System.Text.Json.Serialization.Metadata;

namespace Whatsmeow.NET;

/// <summary>An open event or QR stream. Dispose it to close the subscription.</summary>
public sealed class WhatsAppStream<T> : IDisposable where T : class
{
    private readonly HttpResponseMessage _response;
    private readonly JsonTypeInfo<T> _type;
    private int _reading;

    internal WhatsAppStream(HttpResponseMessage response, JsonTypeInfo<T> type)
    {
        _response = response;
        _type = type;
    }

    /// <summary>Reads this subscription once.</summary>
    public async IAsyncEnumerable<T> ReadAllAsync([EnumeratorCancellation] CancellationToken cancellationToken = default)
    {
        if (Interlocked.Exchange(ref _reading, 1) != 0)
        {
            throw new InvalidOperationException("The subscription can only be read once.");
        }

        using var stream = await _response.Content.ReadAsStreamAsync(cancellationToken).ConfigureAwait(false);
        using var reader = new StreamReader(stream);
        while (await reader.ReadLineAsync(cancellationToken).ConfigureAwait(false) is { } line)
        {
            yield return JsonSerializer.Deserialize(line, _type)
                ?? throw new JsonException("The bridge sent an empty stream item.");
        }

        cancellationToken.ThrowIfCancellationRequested();
    }

    public void Dispose() => _response.Dispose();
}
