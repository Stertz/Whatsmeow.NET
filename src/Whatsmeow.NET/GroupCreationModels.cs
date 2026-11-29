namespace Whatsmeow.NET;

public sealed record WhatsAppGroupCreateOptions(string Name, string[] Participants)
{
    public bool IsLocked { get; init; }
    public bool IsAnnounce { get; init; }
    public bool IsEphemeral { get; init; }
    public uint DisappearingTimer { get; init; }
    public bool IsJoinApprovalRequired { get; init; }
    public GroupMemberAddMode MemberAddMode { get; init; } = GroupMemberAddMode.AllMembers;
    public bool IsParent { get; init; }
    public string DefaultMembershipApprovalMode { get; init; } = "";
    public string LinkedParentJid { get; init; } = "";
}

public sealed record WhatsAppGroupInvitation(string GroupJid, string InviterJid, string Code, long ExpirationUnixSeconds)
{
    public override string ToString() => nameof(WhatsAppGroupInvitation);
}

public sealed record WhatsAppGroupDetails
{
    public string OwnerJid { get; init; } = "";
    public string OwnerPhoneNumber { get; init; } = "";
    public DateTimeOffset NameSetAt { get; init; }
    public string NameSetBy { get; init; } = "";
    public string NameSetByPhoneNumber { get; init; } = "";
    public string TopicId { get; init; } = "";
    public DateTimeOffset TopicSetAt { get; init; }
    public string TopicSetBy { get; init; } = "";
    public string TopicSetByPhoneNumber { get; init; } = "";
    public bool TopicDeleted { get; init; }
    public string AnnounceVersionId { get; init; } = "";
    public bool IsEphemeral { get; init; }
    public uint DisappearingTimer { get; init; }
    public bool IsIncognito { get; init; }
    public bool IsParent { get; init; }
    public string DefaultMembershipApprovalMode { get; init; } = "";
    public string LinkedParentJid { get; init; } = "";
    public bool IsDefaultSubGroup { get; init; }
    public bool IsJoinApprovalRequired { get; init; }
    public string AddressingMode { get; init; } = "";
    public DateTimeOffset GroupCreated { get; init; }
    public string CreatorCountryCode { get; init; } = "";
    public string ParticipantVersionId { get; init; } = "";
    public int ParticipantCount { get; init; }
    public string MemberAddMode { get; init; } = "";
    public bool Suspended { get; init; }
}
