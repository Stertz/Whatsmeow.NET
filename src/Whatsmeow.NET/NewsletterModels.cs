namespace Whatsmeow.NET;

public sealed record WhatsAppNewsletter(string Id, WhatsAppNewsletterState State, WhatsAppNewsletterThread ThreadMeta,
    WhatsAppNewsletterViewer? ViewerMeta);

public sealed record WhatsAppNewsletterState(string Type);

public sealed record WhatsAppNewsletterThread(DateTimeOffset CreationTime, string InviteCode, WhatsAppNewsletterText Name,
    WhatsAppNewsletterText Description, int SubscriberCount, string VerificationState, WhatsAppProfilePicture? Picture,
    WhatsAppProfilePicture Preview, WhatsAppNewsletterSettings Settings);

public sealed record WhatsAppNewsletterText(string Text, string Id, DateTimeOffset UpdateTime);

public sealed record WhatsAppNewsletterViewer(string Mute, string Role);

public sealed record WhatsAppNewsletterSettings(WhatsAppNewsletterReactionSettings ReactionCodes);

public sealed record WhatsAppNewsletterReactionSettings(string Value);

/// <summary>A newsletter post. Message is only present when fetching messages, not in live updates.</summary>
public sealed record WhatsAppNewsletterMessage(int MessageServerId, string MessageId, string Type, DateTimeOffset Timestamp,
    int ViewsCount, int ForwardsCount, Dictionary<string, int>? ReactionCounts, WhatsAppProtobuf? Message);
