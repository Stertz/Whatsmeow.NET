using System.Text.Json.Serialization;

namespace Whatsmeow.NET;

public enum GroupMemberAddMode
{
    Administrators,
    AllMembers
}

public enum GroupParticipantAction
{
    Add,
    Remove,
    Promote,
    Demote
}

public enum GroupJoinRequestAction
{
    Approve,
    Reject
}

public sealed record WhatsAppGroupJoinRequest(
    [property: JsonRequired] string Jid,
    [property: JsonRequired] DateTimeOffset RequestedAt);

public sealed record WhatsAppSubgroup(
    [property: JsonRequired] string Jid,
    [property: JsonRequired] string Name,
    [property: JsonRequired] DateTimeOffset NameSetAt,
    [property: JsonRequired] string NameSetBy,
    [property: JsonRequired] string NameSetByPhoneNumber,
    [property: JsonRequired] bool IsDefaultSubGroup);

public sealed record WhatsAppParticipantInvite(
    [property: JsonRequired] string Code,
    [property: JsonRequired] DateTimeOffset Expiration)
{
    public override string ToString() => nameof(WhatsAppParticipantInvite);
}
