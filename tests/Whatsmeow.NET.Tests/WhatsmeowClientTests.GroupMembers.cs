using System.Net;
using System.Text.Json;

namespace Whatsmeow.NET.Tests;

public sealed partial class WhatsmeowClientTests
{
    [Fact]
    public async Task SetGroupTopic_PreservesBothVersionIdsAndEmptyTopic()
    {
        using var client = CreateClient(async (request, ct) =>
        {
            Assert.Equal("/v1/groups/topic?jid=12001%40g.us", request.RequestUri!.PathAndQuery);
            using var payload = JsonDocument.Parse(await request.Content!.ReadAsStringAsync(ct));
            Assert.Equal("", payload.RootElement.GetProperty("topic").GetString());
            Assert.Equal("previous", payload.RootElement.GetProperty("previousId").GetString());
            Assert.Equal("next", payload.RootElement.GetProperty("newId").GetString());
            return new HttpResponseMessage(HttpStatusCode.NoContent);
        });

        await client.SetGroupTopicAsync("12001@g.us", "", "previous", "next", TestContext.Current.CancellationToken);
    }

    [Theory]
    [InlineData(GroupMemberAddMode.Administrators, "admin_add")]
    [InlineData(GroupMemberAddMode.AllMembers, "all_member_add")]
    public async Task SetMemberAddMode_UsesUpstreamValue(GroupMemberAddMode mode, string expected)
    {
        using var client = CreateClient(async (request, ct) =>
        {
            Assert.Equal("/v1/groups/member-add-mode?jid=12001%40g.us", request.RequestUri!.PathAndQuery);
            using var payload = JsonDocument.Parse(await request.Content!.ReadAsStringAsync(ct));
            Assert.Equal(expected, payload.RootElement.GetProperty("mode").GetString());
            return new HttpResponseMessage(HttpStatusCode.NoContent);
        });

        await client.SetGroupMemberAddModeAsync("12001@g.us", mode, TestContext.Current.CancellationToken);
    }

    [Theory]
    [InlineData("add", false, 0)]
    [InlineData("remove", false, 1)]
    [InlineData("promote", false, 2)]
    [InlineData("demote", false, 3)]
    [InlineData("approve", true, 0)]
    [InlineData("reject", true, 1)]
    public async Task UpdateParticipants_EncodesActionAndPreservesPerMemberResult(string action, bool joinRequests, int value)
    {
        using var client = CreateClient(async (request, ct) =>
        {
            var route = joinRequests ? "join-requests" : "participants";
            Assert.Equal(HttpMethod.Post, request.Method);
            Assert.Equal($"/v1/groups/{route}?jid=12001%40g.us", request.RequestUri!.PathAndQuery);
            using var payload = JsonDocument.Parse(await request.Content!.ReadAsStringAsync(ct));
            Assert.Equal(action, payload.RootElement.GetProperty("action").GetString());
            Assert.Equal("15550100@s.whatsapp.net", Assert.Single(payload.RootElement.GetProperty("participants").EnumerateArray()).GetString());
            return Json("""
                [{"jid":"15550100@s.whatsapp.net","isAdmin":false,"isSuperAdmin":false,
                  "phoneNumber":"15550100@s.whatsapp.net","lid":"100@lid","displayName":"Member",
                  "error":403,"addRequest":{"code":"invite","expiration":"2026-12-01T00:00:00Z"}}]
                """);
        });

        var ct = TestContext.Current.CancellationToken;
        string[] participants = ["15550100@s.whatsapp.net"];
        var result = joinRequests
            ? await client.UpdateGroupRequestParticipantsAsync("12001@g.us", participants, (GroupJoinRequestAction)value, ct)
            : await client.UpdateGroupParticipantsAsync("12001@g.us", participants, (GroupParticipantAction)value, ct);

        var item = Assert.Single(result);
        Assert.Equal(403, item.Error);
        Assert.Equal("100@lid", item.Lid);
        Assert.Equal("15550100@s.whatsapp.net", item.PhoneNumber);
        Assert.Equal("Member", item.DisplayName);
        Assert.NotNull(item.AddRequest);
        Assert.Equal("invite", item.AddRequest.Code);
        Assert.Equal(nameof(WhatsAppParticipantInvite), item.AddRequest.ToString());
    }

    [Fact]
    public async Task GroupQueries_ReturnJoinRequestsAndCommunityData()
    {
        using var client = CreateClient((request, _) =>
        {
            Assert.Equal(HttpMethod.Get, request.Method);
            Assert.Equal("?jid=12001%40g.us", request.RequestUri!.Query);
            var body = request.RequestUri.AbsolutePath switch
            {
                "/v1/groups/join-requests" => """[{"jid":"15550100@s.whatsapp.net","requestedAt":"2026-12-01T00:00:00Z"}]""",
                "/v1/groups/subgroups" => """
                    [{"jid":"12002@g.us","name":"Announcements","nameSetAt":"2026-12-01T00:00:00Z",
                      "nameSetBy":"100@lid","nameSetByPhoneNumber":"15550100@s.whatsapp.net","isDefaultSubGroup":true}]
                    """,
                "/v1/groups/linked-participants" => """["15550100@s.whatsapp.net"]""",
                _ => throw new InvalidOperationException("Unexpected route.")
            };
            return Task.FromResult(Json(body));
        });

        var ct = TestContext.Current.CancellationToken;
        var request = Assert.Single(await client.GetGroupRequestParticipantsAsync("12001@g.us", ct));
        Assert.Equal(new DateTimeOffset(2026, 12, 1, 0, 0, 0, TimeSpan.Zero), request.RequestedAt);
        var group = Assert.Single(await client.GetSubGroupsAsync("12001@g.us", ct));
        Assert.Equal("12002@g.us", group.Jid);
        Assert.True(group.IsDefaultSubGroup);
        Assert.Equal("15550100@s.whatsapp.net", Assert.Single(await client.GetLinkedGroupsParticipantsAsync("12001@g.us", ct)));
    }

    [Fact]
    public void GroupCommands_RejectUndefinedActions()
    {
        using var client = CreateClient((_, _) => throw new InvalidOperationException());
        var ct = TestContext.Current.CancellationToken;
        Assert.Throws<ArgumentOutOfRangeException>("mode",
            () => { _ = client.SetGroupMemberAddModeAsync("12001@g.us", (GroupMemberAddMode)99, ct); });
        Assert.Throws<ArgumentOutOfRangeException>("action",
            () => { _ = client.UpdateGroupParticipantsAsync("12001@g.us", [], (GroupParticipantAction)99, ct); });
        Assert.Throws<ArgumentOutOfRangeException>("action",
            () => { _ = client.UpdateGroupRequestParticipantsAsync("12001@g.us", [], (GroupJoinRequestAction)99, ct); });
    }
}
