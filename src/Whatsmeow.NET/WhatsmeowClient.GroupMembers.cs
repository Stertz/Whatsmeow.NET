using System.Net.Http.Json;

namespace Whatsmeow.NET;

public sealed partial class WhatsmeowClient
{
    /// <summary>Sets a group's topic. Empty topic text clears the topic.</summary>
    public Task SetGroupTopicAsync(string groupJid, string topic, string previousId = "", string newId = "",
        CancellationToken cancellationToken = default)
    {
        ArgumentNullException.ThrowIfNull(topic);
        return SendGroupCommandAsync(GroupPath("topic", groupJid),
            JsonContent.Create(new GroupTopicRequest(topic, previousId, newId), WireJson.Default.GroupTopicRequest),
            cancellationToken);
    }

    /// <summary>Chooses who can add members to the group.</summary>
    public Task SetGroupMemberAddModeAsync(string groupJid, GroupMemberAddMode mode, CancellationToken cancellationToken = default)
    {
        return SendGroupCommandAsync(GroupPath("member-add-mode", groupJid),
            JsonContent.Create(new GroupMemberAddModeRequest(GroupMemberAddModeValue(mode)), WireJson.Default.GroupMemberAddModeRequest),
            cancellationToken);
    }

    private static string GroupMemberAddModeValue(GroupMemberAddMode mode) => mode switch
    {
        GroupMemberAddMode.Administrators => "admin_add",
        GroupMemberAddMode.AllMembers => "all_member_add",
        _ => throw new ArgumentOutOfRangeException(nameof(mode))
    };

    /// <summary>Lists pending requests to join the group.</summary>
    public Task<WhatsAppGroupJoinRequest[]> GetGroupRequestParticipantsAsync(string groupJid,
        CancellationToken cancellationToken = default) =>
        ReadAsync(HttpMethod.Get, GroupPath("join-requests", groupJid), null, WireJson.Default.WhatsAppGroupJoinRequestArray,
            cancellationToken);

    /// <summary>Adds, removes, promotes, or demotes group members.</summary>
    public Task<WhatsAppGroupParticipant[]> UpdateGroupParticipantsAsync(string groupJid, string[] participantJids,
        GroupParticipantAction action, CancellationToken cancellationToken = default)
    {
        var value = action switch
        {
            GroupParticipantAction.Add => "add",
            GroupParticipantAction.Remove => "remove",
            GroupParticipantAction.Promote => "promote",
            GroupParticipantAction.Demote => "demote",
            _ => throw new ArgumentOutOfRangeException(nameof(action))
        };
        return ChangeParticipantsAsync("participants", groupJid, participantJids, value, cancellationToken);
    }

    /// <summary>Approves or rejects pending group join requests.</summary>
    public Task<WhatsAppGroupParticipant[]> UpdateGroupRequestParticipantsAsync(string groupJid, string[] participantJids,
        GroupJoinRequestAction action, CancellationToken cancellationToken = default)
    {
        var value = action switch
        {
            GroupJoinRequestAction.Approve => "approve",
            GroupJoinRequestAction.Reject => "reject",
            _ => throw new ArgumentOutOfRangeException(nameof(action))
        };
        return ChangeParticipantsAsync("join-requests", groupJid, participantJids, value, cancellationToken);
    }

    /// <summary>Lists the subgroups linked to a community.</summary>
    public Task<WhatsAppSubgroup[]> GetSubGroupsAsync(string communityJid, CancellationToken cancellationToken = default) =>
        ReadAsync(HttpMethod.Get, GroupPath("subgroups", communityJid), null, WireJson.Default.WhatsAppSubgroupArray,
            cancellationToken);

    /// <summary>Lists the participant JIDs across a community's linked groups.</summary>
    public Task<string[]> GetLinkedGroupsParticipantsAsync(string communityJid, CancellationToken cancellationToken = default) =>
        ReadAsync(HttpMethod.Get, GroupPath("linked-participants", communityJid), null, WireJson.Default.StringArray,
            cancellationToken);

    private Task<WhatsAppGroupParticipant[]> ChangeParticipantsAsync(string operation, string groupJid, string[] participantJids,
        string action, CancellationToken cancellationToken)
    {
        ArgumentNullException.ThrowIfNull(participantJids);
        return ReadAsync(HttpMethod.Post, GroupPath(operation, groupJid),
            JsonContent.Create(new GroupParticipantsRequest(participantJids, action), WireJson.Default.GroupParticipantsRequest),
            WireJson.Default.WhatsAppGroupParticipantArray, cancellationToken);
    }
}
