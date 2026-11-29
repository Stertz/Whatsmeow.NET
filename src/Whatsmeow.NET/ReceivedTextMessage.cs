using System.Text.Json.Serialization;

namespace Whatsmeow.NET;

public sealed record ReceivedTextMessage(
    [property: JsonRequired] string Id,
    [property: JsonRequired] string ChatJid,
    [property: JsonRequired] string SenderJid,
    [property: JsonRequired] string Text,
    [property: JsonRequired] bool IsFromMe,
    [property: JsonRequired] DateTimeOffset Timestamp)
{
    public override string ToString() => nameof(ReceivedTextMessage);
}
