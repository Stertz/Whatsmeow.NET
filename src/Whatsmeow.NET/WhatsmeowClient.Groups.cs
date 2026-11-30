using System.Net.Http.Json;

namespace Whatsmeow.NET;

public sealed partial class WhatsmeowClient
{
    /// <summary>Sets a group's display name.</summary>
    public Task SetGroupNameAsync(string groupJid, string name, CancellationToken cancellationToken = default)
    {
        ArgumentException.ThrowIfNullOrWhiteSpace(name);
        return ChangeGroupTextAsync("name", groupJid, name, cancellationToken);
    }

    /// <summary>Sets the group description. Pass an empty string to clear it.</summary>
    public Task SetGroupDescriptionAsync(string groupJid, string description, CancellationToken cancellationToken = default)
    {
        ArgumentNullException.ThrowIfNull(description);
        return ChangeGroupTextAsync("description", groupJid, description, cancellationToken);
    }

    /// <summary>Controls whether group metadata changes are restricted to administrators.</summary>
    public Task SetGroupLockedAsync(string groupJid, bool locked, CancellationToken cancellationToken = default) =>
        ChangeGroupFlagAsync("locked", groupJid, locked, cancellationToken);

    /// <summary>Controls whether only administrators can send messages to the group.</summary>
    public Task SetGroupAnnounceAsync(string groupJid, bool announce, CancellationToken cancellationToken = default) =>
        ChangeGroupFlagAsync("announce", groupJid, announce, cancellationToken);

    /// <summary>Controls whether incoming join requests require approval.</summary>
    public Task SetGroupJoinApprovalModeAsync(string groupJid, bool requiresApproval, CancellationToken cancellationToken = default) =>
        ChangeGroupFlagAsync("join-approval", groupJid, requiresApproval, cancellationToken);

    /// <summary>Links a subgroup to its parent community.</summary>
    public Task LinkGroupAsync(string parentJid, string childJid, CancellationToken cancellationToken = default) =>
        ChangeGroupLinkAsync("link", parentJid, childJid, cancellationToken);

    /// <summary>Unlinks a subgroup from its parent community.</summary>
    public Task UnlinkGroupAsync(string parentJid, string childJid, CancellationToken cancellationToken = default) =>
        ChangeGroupLinkAsync("unlink", parentJid, childJid, cancellationToken);

    /// <summary>Reads the current invite link or invalidates it and generates a replacement.</summary>
    public Task<string> GetGroupInviteLinkAsync(string groupJid, bool reset = false, CancellationToken cancellationToken = default) =>
        ReadAsync(HttpMethod.Post, GroupPath("invite-link", groupJid),
            JsonContent.Create(new GroupInviteLinkRequest(reset), WireJson.Default.GroupInviteLinkRequest),
            WireJson.Default.String, cancellationToken);

    /// <summary>Joins a group by invite link or invite code and returns the group JID.</summary>
    public Task<string> JoinGroupWithLinkAsync(string invite, CancellationToken cancellationToken = default)
    {
        ArgumentException.ThrowIfNullOrWhiteSpace(invite);
        return ReadAsync(HttpMethod.Post, "v1/groups/join-by-link",
            JsonContent.Create(new GroupJoinLinkRequest(invite), WireJson.Default.GroupJoinLinkRequest),
            WireJson.Default.String, cancellationToken);
    }

    /// <summary>Leaves the specified group.</summary>
    public Task LeaveGroupAsync(string groupJid, CancellationToken cancellationToken = default) =>
        SendCommandAsync(GroupPath("leave", groupJid), null, cancellationToken);

    private Task ChangeGroupTextAsync(string operation, string jid, string value, CancellationToken cancellationToken) =>
        SendCommandAsync(GroupPath(operation, jid),
            JsonContent.Create(new GroupTextRequest(value), WireJson.Default.GroupTextRequest), cancellationToken);

    private Task ChangeGroupFlagAsync(string operation, string jid, bool enabled, CancellationToken cancellationToken) =>
        SendCommandAsync(GroupPath(operation, jid),
            JsonContent.Create(new GroupFlagRequest(enabled), WireJson.Default.GroupFlagRequest), cancellationToken);

    private Task ChangeGroupLinkAsync(string operation, string parentJid, string childJid, CancellationToken cancellationToken)
    {
        ArgumentException.ThrowIfNullOrWhiteSpace(childJid);
        return SendCommandAsync(GroupPath(operation, parentJid),
            JsonContent.Create(new GroupLinkRequest(childJid), WireJson.Default.GroupLinkRequest), cancellationToken);
    }

    private async Task SendCommandAsync(string path, JsonContent? content, CancellationToken cancellationToken)
    {
        using var request = CreateRequest(HttpMethod.Post, path, content);
        using var timeout = CreateRequestTimeout(cancellationToken);
        using var response = await _http.SendAsync(request, timeout.Token).ConfigureAwait(false);
        _ = response.EnsureSuccessStatusCode();
    }

    private static string GroupPath(string operation, string groupJid)
    {
        ArgumentException.ThrowIfNullOrWhiteSpace(groupJid);
        return "v1/groups/" + operation + "?jid=" + Uri.EscapeDataString(groupJid);
    }
}
