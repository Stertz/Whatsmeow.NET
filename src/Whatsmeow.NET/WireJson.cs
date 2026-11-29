using System.Text.Json;
using System.Text.Json.Serialization;

namespace Whatsmeow.NET;

public sealed record ConnectionStatus(
    [property: JsonRequired] bool IsPaired,
    [property: JsonRequired] bool IsConnected,
    [property: JsonRequired] bool IsLoggedIn);

public sealed record PairingUpdate(
    [property: JsonRequired] string Event,
    string? Code,
    int? ExpiresInSeconds,
    [property: JsonRequired] bool IsTerminal)
{
    public override string ToString() => Event;
}

public sealed record SentMessage([property: JsonRequired] string Id, [property: JsonRequired] DateTimeOffset Timestamp);

internal sealed record SendTextRequest(string Recipient, string Text);
internal sealed record SendImageRequest(string Recipient, byte[] Image, string? Caption);

[JsonSourceGenerationOptions(JsonSerializerDefaults.Web)]
[JsonSerializable(typeof(ConnectionStatus))]
[JsonSerializable(typeof(PairingUpdate))]
[JsonSerializable(typeof(SentMessage))]
[JsonSerializable(typeof(SendTextRequest))]
[JsonSerializable(typeof(SendImageRequest))]
[JsonSerializable(typeof(WhatsAppContact[]))]
[JsonSerializable(typeof(WhatsAppGroup[]))]
[JsonSerializable(typeof(ReceivedTextMessage))]
internal sealed partial class WireJson : JsonSerializerContext;
