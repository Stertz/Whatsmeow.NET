using System.Net;
using System.Text.Json;

namespace Whatsmeow.NET.Tests;

public sealed partial class WhatsmeowClientTests
{
    private const string FullGroupJson = """
        {"jid":"12001@g.us","name":"Example","topic":"Testing","isLocked":true,"isAnnounce":false,"participants":[],
         "details":{"ownerJid":"100@lid","topicId":"topic-id","isParent":true,"defaultMembershipApprovalMode":"request_required",
                    "isJoinApprovalRequired":true,"memberAddMode":"admin_add","participantCount":7,"suspended":true}}
        """;

    [Fact]
    public async Task CreateGroup_EncodesUpstreamOptionsAndReadsMetadata()
    {
        using var client = CreateClient(async (request, ct) =>
        {
            Assert.Equal(HttpMethod.Post, request.Method);
            Assert.Equal("/v1/groups/create", request.RequestUri!.AbsolutePath);
            using var payload = JsonDocument.Parse(await request.Content!.ReadAsStringAsync(ct));
            Assert.Equal("Example", payload.RootElement.GetProperty("name").GetString());
            Assert.Equal("15550100@s.whatsapp.net", Assert.Single(payload.RootElement.GetProperty("participants").EnumerateArray()).GetString());
            Assert.True(payload.RootElement.GetProperty("isLocked").GetBoolean());
            Assert.True(payload.RootElement.GetProperty("isAnnounce").GetBoolean());
            Assert.True(payload.RootElement.GetProperty("isEphemeral").GetBoolean());
            Assert.Equal(86400U, payload.RootElement.GetProperty("disappearingTimer").GetUInt32());
            Assert.True(payload.RootElement.GetProperty("isJoinApprovalRequired").GetBoolean());
            Assert.True(payload.RootElement.GetProperty("isParent").GetBoolean());
            Assert.Equal("admin_add", payload.RootElement.GetProperty("memberAddMode").GetString());
            Assert.Equal("request_required", payload.RootElement.GetProperty("defaultMembershipApprovalMode").GetString());
            return Json(FullGroupJson);
        });

        var options = new WhatsAppGroupCreateOptions("Example", ["15550100@s.whatsapp.net"])
        {
            IsLocked = true,
            IsAnnounce = true,
            IsEphemeral = true,
            DisappearingTimer = 86400,
            IsJoinApprovalRequired = true,
            MemberAddMode = GroupMemberAddMode.Administrators,
            IsParent = true,
            DefaultMembershipApprovalMode = "request_required"
        };
        var group = await client.CreateGroupAsync(options, TestContext.Current.CancellationToken);

        Assert.NotNull(group.Details);
        Assert.Equal("100@lid", group.Details.OwnerJid);
        Assert.Equal("topic-id", group.Details.TopicId);
        Assert.Equal(7, group.Details.ParticipantCount);
        Assert.True(group.Details.Suspended);
    }

    [Theory]
    [InlineData(false, "picture-id")]
    [InlineData(true, "remove")]
    public async Task SetGroupPhoto_PutsBinaryImageOrDeletesPhoto(bool remove, string expected)
    {
        using var client = CreateClient(async (request, ct) =>
        {
            Assert.Equal("/v1/groups/photo?jid=12001%40g.us", request.RequestUri!.PathAndQuery);
            if (remove)
            {
                Assert.Equal(HttpMethod.Delete, request.Method);
                Assert.Null(request.Content);
            }
            else
            {
                Assert.Equal(HttpMethod.Put, request.Method);
                Assert.Equal(new byte[] { 1, 2, 3 }, await request.Content!.ReadAsByteArrayAsync(ct));
            }

            return Json(JsonSerializer.Serialize(expected));
        });

        var id = await client.SetGroupPhotoAsync("12001@g.us", remove ? null : [1, 2, 3], TestContext.Current.CancellationToken);

        Assert.Equal(expected, id);
    }

    [Theory]
    [InlineData(false, "profile-id")]
    [InlineData(true, "remove")]
    public async Task SetProfilePhoto_PutsBinaryImageOrDeletesPhoto(bool remove, string expected)
    {
        using var client = CreateClient(async (request, ct) =>
        {
            Assert.Equal("/v1/profile/photo", request.RequestUri!.PathAndQuery);
            Assert.Equal(remove ? HttpMethod.Delete : HttpMethod.Put, request.Method);
            Assert.Equal(remove ? null : new byte[] { 1, 2, 3 },
                request.Content is null ? null : await request.Content.ReadAsByteArrayAsync(ct));
            return Json(JsonSerializer.Serialize(expected));
        });

        var id = await client.SetProfilePhotoAsync(remove ? null : [1, 2, 3], TestContext.Current.CancellationToken);

        Assert.Equal(expected, id);
    }

    [Fact]
    public async Task SetGroupPhoto_LargeImage_IsSentWithoutClientLimit()
    {
        var image = new byte[5 * 1024 * 1024];
        using var client = CreateClient(async (request, ct) =>
        {
            Assert.Equal(image.Length, (await request.Content!.ReadAsByteArrayAsync(ct)).Length);
            return Json("\"picture-id\"");
        });

        Assert.Equal("picture-id", await client.SetGroupPhotoAsync("12001@g.us", image, TestContext.Current.CancellationToken));
    }

    [Fact]
    public async Task GroupInvitations_ResolveLinksAndForwardInvitationDetails()
    {
        using var client = CreateClient(async (request, ct) =>
        {
            using var payload = JsonDocument.Parse(await request.Content!.ReadAsStringAsync(ct));
            var fields = payload.RootElement;
            if (request.RequestUri!.AbsolutePath == "/v1/groups/info-from-link")
            {
                Assert.Equal("invite-code", fields.GetProperty("invite").GetString());
                return Json(FullGroupJson);
            }

            Assert.Equal("?jid=12001%40g.us", request.RequestUri.Query);
            Assert.Equal("100@lid", fields.GetProperty("inviterJid").GetString());
            Assert.Equal("message-code", fields.GetProperty("code").GetString());
            Assert.Equal(1796083200, fields.GetProperty("expiration").GetInt64());
            return request.RequestUri.AbsolutePath switch
            {
                "/v1/groups/info-from-invite" => Json(FullGroupJson),
                "/v1/groups/join-by-invite" => new HttpResponseMessage(HttpStatusCode.NoContent),
                _ => throw new InvalidOperationException("Unexpected route.")
            };
        });

        var ct = TestContext.Current.CancellationToken;
        var invite = new WhatsAppGroupInvitation("12001@g.us", "100@lid", "message-code", 1796083200);

        Assert.Equal("12001@g.us", (await client.GetGroupInfoFromLinkAsync("invite-code", ct)).Jid);
        Assert.Equal("12001@g.us", (await client.GetGroupInfoFromInviteAsync(invite, ct)).Jid);
        await client.JoinGroupWithInviteAsync(invite, ct);
        Assert.Equal(nameof(WhatsAppGroupInvitation), invite.ToString());
    }
}
