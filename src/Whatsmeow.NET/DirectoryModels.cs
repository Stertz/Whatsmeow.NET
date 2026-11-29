using System.Text.Json.Serialization;

namespace Whatsmeow.NET;

public sealed record WhatsAppContact(
    [property: JsonRequired] string Jid,
    [property: JsonRequired] string FirstName,
    [property: JsonRequired] string FullName,
    [property: JsonRequired] string PushName,
    [property: JsonRequired] string BusinessName);

public sealed record WhatsAppGroup(
    [property: JsonRequired] string Jid,
    [property: JsonRequired] string Name,
    [property: JsonRequired] string Topic,
    [property: JsonRequired] bool IsLocked,
    [property: JsonRequired] bool IsAnnounce,
    [property: JsonRequired] WhatsAppGroupParticipant[] Participants)
{
    public WhatsAppGroupDetails? Details { get; init; }
}

public sealed record WhatsAppGroupParticipant(
    [property: JsonRequired] string Jid,
    [property: JsonRequired] bool IsAdmin,
    [property: JsonRequired] bool IsSuperAdmin)
{
    public string PhoneNumber { get; init; } = "";
    public string Lid { get; init; } = "";
    public string DisplayName { get; init; } = "";
    public int Error { get; init; }
    public WhatsAppParticipantInvite? AddRequest { get; init; }
}
