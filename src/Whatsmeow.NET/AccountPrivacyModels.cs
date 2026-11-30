using System.Text.Json.Serialization;

namespace Whatsmeow.NET;

public enum BlocklistAction
{
    Block,
    Unblock
}

public sealed record WhatsAppPrivacySettings(
    [property: JsonRequired] string GroupAdd,
    [property: JsonRequired] string LastSeen,
    [property: JsonRequired] string Status,
    [property: JsonRequired] string Profile,
    [property: JsonRequired] string ReadReceipts,
    [property: JsonRequired] string CallAdd,
    [property: JsonRequired] string Online,
    [property: JsonRequired] string Messages,
    [property: JsonRequired] string Defense,
    [property: JsonRequired] string Stickers);

public sealed record WhatsAppStatusPrivacy(
    [property: JsonRequired] string Type,
    [property: JsonRequired] string[] List,
    [property: JsonRequired] bool IsDefault);

public sealed record WhatsAppBlocklist(
    [property: JsonRequired] string AddressingMode,
    [property: JsonRequired] string Dhash,
    [property: JsonRequired] WhatsAppBlocklistItem[] Items);

public sealed record WhatsAppBlocklistItem(
    [property: JsonRequired] string Lid,
    [property: JsonRequired] string PhoneNumber,
    [property: JsonRequired] bool Active);
