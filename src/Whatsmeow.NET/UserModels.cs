using System.Text.Json;
using System.Text.Json.Serialization;

namespace Whatsmeow.NET;

/// <summary>A protobuf message from Whatsmeow with its full type name and encoded bytes.</summary>
public sealed record WhatsAppProtobuf(
    [property: JsonPropertyName("protobufType")] string ProtobufType,
    [property: JsonPropertyName("protobuf")] byte[] Protobuf)
{
    public override string ToString() => ProtobufType;
}

public sealed record WhatsAppVerifiedName(WhatsAppProtobuf? Certificate, WhatsAppProtobuf? Details, string? VerifiedLevel,
    int Version, int HostStorage, int ActualActors, DateTimeOffset PrivacyModeTs);

public sealed record WhatsAppNumberStatus(string Query, string Jid, bool IsIn, string? PhoneNumber,
    WhatsAppVerifiedName? VerifiedName);

public sealed record WhatsAppUserInfo(WhatsAppVerifiedName? VerifiedName, string Status, string PictureId, string[]? Devices,
    string Lid);

public sealed record WhatsAppProfilePictureOptions
{
    public bool Preview { get; init; }
    public string? ExistingId { get; init; }
    public bool IsCommunity { get; init; }
    public string? CommonGroupJid { get; init; }
    public string? InviteCode { get; init; }
    public string? PersonaId { get; init; }
}

public sealed record WhatsAppProfilePicture(string Url, string Id, string Type, string DirectPath, byte[]? Hash);

public sealed record WhatsAppBusinessCategory(string Id, string Name);

public sealed record WhatsAppBusinessHours(string DayOfWeek, string Mode, string OpenTime, string CloseTime);

public sealed record WhatsAppBusinessProfile(string Jid, string Address, string Email, WhatsAppBusinessCategory[]? Categories,
    Dictionary<string, string>? ProfileOptions, string BusinessHoursTimeZone, WhatsAppBusinessHours[]? BusinessHours);

public sealed record WhatsAppContactLinkTarget(string Jid, string Type, string PushName);

public sealed record WhatsAppBusinessLinkTarget(string Jid, string PushName, string VerifiedName, bool IsSigned,
    string VerifiedLevel, string Message);

public sealed record WhatsAppBot(string BotJid, string PersonaId);

public sealed record WhatsAppBotCommand(string Name, string Description);

public sealed record WhatsAppBotProfile(string Jid, string Name, string Attributes, string Description, string Category,
    bool IsDefault, string[]? Prompts, string PersonaId, WhatsAppBotCommand[]? Commands, string CommandsDescription);

public sealed record WhatsAppOrderPrice(long Subtotal, long Total, string Currency, string PriceStatus);

public sealed record WhatsAppOrderVariant(string Properties);

public sealed record WhatsAppOrderProduct(string Id, string ImageId, string ImageUrl, long Price, string Currency, string Name,
    int Quantity, WhatsAppOrderVariant VariantInfo);

public sealed record WhatsAppOrder(string Id, DateTimeOffset CreatedAt, string CatalogId, WhatsAppOrderPrice Price,
    WhatsAppOrderProduct[]? Products);

public sealed record WhatsAppSticker(byte[]? MediaKey, byte[]? EncFileHash, byte[]? FileHash, string DirectPath, string Url,
    long FileSize, string MimeType, int Height, int Width, string[]? Emojis, string AccessibilityText, string Handle,
    byte[]? StickerHashWithoutMeta, string PreviewWebpId);

public sealed record WhatsAppStickerPack(string StickerPackId, string Name, string Publisher, string Description,
    string FileSize, string ImageDataHash, WhatsAppSticker[]? Stickers, int Animated, int Lottie, string[]? PreviewImageIds,
    string TrayImageId, string TrayImagePreview);

/// <summary>A WhatsApp binary XML node. Attribute values and content keep their JSON form.</summary>
public sealed record WhatsAppBinaryNode(string Tag, Dictionary<string, JsonElement>? Attrs, JsonElement? Content)
{
    public override string ToString() => Tag;
}

/// <summary>The client type shown on the phone during phone-number pairing.</summary>
public enum PairClientType
{
    Unknown,
    Chrome,
    Edge,
    Firefox,
    InternetExplorer,
    Opera,
    Safari,
    Electron,
    Uwp,
    OtherWebClient,
    MacOS,
    Android
}

/// <summary>A push notification registration. Use one of the derived records.</summary>
public abstract record WhatsAppPushConfig
{
    private protected WhatsAppPushConfig()
    {
    }
}

public sealed record WhatsAppFcmPushConfig(string Token) : WhatsAppPushConfig;

public sealed record WhatsAppApnsPushConfig(string Token, string? VoipToken = null, byte[]? MessageIdEncryptionKey = null)
    : WhatsAppPushConfig;

public sealed record WhatsAppWebPushConfig(string Endpoint, byte[] Auth, byte[] P256dh) : WhatsAppPushConfig;
