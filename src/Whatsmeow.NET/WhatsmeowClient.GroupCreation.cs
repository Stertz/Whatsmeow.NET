using System.Net.Http.Json;

namespace Whatsmeow.NET;

public sealed partial class WhatsmeowClient
{
    /// <summary>Creates a group or community and returns the resulting group information.</summary>
    public Task<WhatsAppGroup> CreateGroupAsync(WhatsAppGroupCreateOptions options, CancellationToken cancellationToken = default)
    {
        ArgumentNullException.ThrowIfNull(options);
        ArgumentException.ThrowIfNullOrWhiteSpace(options.Name);
        ArgumentNullException.ThrowIfNull(options.Participants);
        var payload = new GroupCreateRequest(options.Name, options.Participants, options.IsLocked, options.IsAnnounce,
            options.IsEphemeral, options.DisappearingTimer, options.IsJoinApprovalRequired,
            GroupMemberAddModeValue(options.MemberAddMode), options.IsParent, options.DefaultMembershipApprovalMode,
            options.LinkedParentJid);
        return ReadAsync(HttpMethod.Post, "v1/groups/create", JsonContent.Create(payload, WireJson.Default.GroupCreateRequest),
            WireJson.Default.WhatsAppGroup, cancellationToken);
    }

    /// <summary>Updates the group photo and returns its ID. Pass null to remove the photo.</summary>
    public Task<string> SetGroupPhotoAsync(string groupJid, byte[]? avatar, CancellationToken cancellationToken = default)
    {
        var path = GroupPath("photo", groupJid);
        return avatar is null
            ? ReadAsync(HttpMethod.Delete, path, null, WireJson.Default.String, cancellationToken, useDefaultTimeout: false)
            : ReadAsync(HttpMethod.Put, path, new ByteArrayContent(avatar), WireJson.Default.String, cancellationToken,
                useDefaultTimeout: false);
    }

    /// <summary>Updates the profile photo of the linked account and returns its ID. Pass null to remove the photo.</summary>
    public Task<string> SetProfilePhotoAsync(byte[]? avatar, CancellationToken cancellationToken = default) =>
        avatar is null
            ? ReadAsync(HttpMethod.Delete, "v1/profile/photo", null, WireJson.Default.String, cancellationToken, useDefaultTimeout: false)
            : ReadAsync(HttpMethod.Put, "v1/profile/photo", new ByteArrayContent(avatar), WireJson.Default.String, cancellationToken,
                useDefaultTimeout: false);

    /// <summary>Resolves a group invite link or code and returns the group information.</summary>
    public Task<WhatsAppGroup> GetGroupInfoFromLinkAsync(string invite, CancellationToken cancellationToken = default)
    {
        ArgumentException.ThrowIfNullOrWhiteSpace(invite);
        return ReadAsync(HttpMethod.Post, "v1/groups/info-from-link",
            JsonContent.Create(new GroupJoinLinkRequest(invite), WireJson.Default.GroupJoinLinkRequest),
            WireJson.Default.WhatsAppGroup, cancellationToken);
    }

    /// <summary>Retrieves group information from a WhatsApp invite message.</summary>
    public Task<WhatsAppGroup> GetGroupInfoFromInviteAsync(WhatsAppGroupInvitation invitation,
        CancellationToken cancellationToken = default)
    {
        var content = CreateGroupInvitationContent(invitation);
        return ReadAsync(HttpMethod.Post, GroupPath("info-from-invite", invitation.GroupJid), content,
            WireJson.Default.WhatsAppGroup, cancellationToken);
    }

    /// <summary>Accepts a WhatsApp invite message for a group.</summary>
    public Task JoinGroupWithInviteAsync(WhatsAppGroupInvitation invitation, CancellationToken cancellationToken = default)
    {
        var content = CreateGroupInvitationContent(invitation);
        return SendCommandAsync(GroupPath("join-by-invite", invitation.GroupJid), content, cancellationToken);
    }

    private static JsonContent CreateGroupInvitationContent(WhatsAppGroupInvitation invitation)
    {
        ArgumentNullException.ThrowIfNull(invitation);
        ArgumentException.ThrowIfNullOrWhiteSpace(invitation.GroupJid);
        ArgumentException.ThrowIfNullOrWhiteSpace(invitation.InviterJid);
        ArgumentException.ThrowIfNullOrWhiteSpace(invitation.Code);
        var request = new GroupInvitationRequest(invitation.InviterJid, invitation.Code, invitation.ExpirationUnixSeconds);
        return JsonContent.Create(request, WireJson.Default.GroupInvitationRequest);
    }
}
