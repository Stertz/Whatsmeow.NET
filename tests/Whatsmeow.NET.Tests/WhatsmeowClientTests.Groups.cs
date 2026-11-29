using System.Net;
using System.Text.Json;

namespace Whatsmeow.NET.Tests;

public sealed partial class WhatsmeowClientTests
{
    [Theory]
    [InlineData("name", "Updated group")]
    [InlineData("description", "")]
    [InlineData("locked", "false")]
    [InlineData("announce", "true")]
    [InlineData("join-approval", "false")]
    [InlineData("link", "12002@g.us")]
    [InlineData("unlink", "12002@g.us")]
    [InlineData("leave", null)]
    public async Task GroupCommand_PostsExpectedPayload(string operation, string? value)
    {
        const string group = "12001@g.us";
        using var client = CreateClient(async (request, ct) =>
        {
            Assert.Equal(HttpMethod.Post, request.Method);
            Assert.Equal($"/v1/groups/{operation}?jid=12001%40g.us", request.RequestUri!.PathAndQuery);
            if (value is null)
            {
                Assert.Null(request.Content);
            }
            else
            {
                using var payload = JsonDocument.Parse(await request.Content!.ReadAsStringAsync(ct));
                var field = Assert.Single(payload.RootElement.EnumerateObject());
                switch (operation)
                {
                    case "name" or "description":
                        Assert.Equal("value", field.Name);
                        Assert.Equal(value, field.Value.GetString());
                        break;
                    case "link" or "unlink":
                        Assert.Equal("childJid", field.Name);
                        Assert.Equal(value, field.Value.GetString());
                        break;
                    default:
                        Assert.Equal("enabled", field.Name);
                        Assert.Equal(bool.Parse(value), field.Value.GetBoolean());
                        break;
                }
            }

            return new HttpResponseMessage(HttpStatusCode.NoContent);
        });

        var cancellationToken = TestContext.Current.CancellationToken;
        await (operation switch
        {
            "name" => client.SetGroupNameAsync(group, value!, cancellationToken),
            "description" => client.SetGroupDescriptionAsync(group, value!, cancellationToken),
            "locked" => client.SetGroupLockedAsync(group, false, cancellationToken),
            "announce" => client.SetGroupAnnounceAsync(group, true, cancellationToken),
            "join-approval" => client.SetGroupJoinApprovalModeAsync(group, false, cancellationToken),
            "link" => client.LinkGroupAsync(group, value!, cancellationToken),
            "unlink" => client.UnlinkGroupAsync(group, value!, cancellationToken),
            _ => client.LeaveGroupAsync(group, cancellationToken)
        });
    }

    [Theory]
    [InlineData(false)]
    [InlineData(true)]
    public async Task GetGroupInviteLink_UsesResetOptionAndReturnsLink(bool reset)
    {
        using var client = CreateClient(async (request, ct) =>
        {
            Assert.Equal(HttpMethod.Post, request.Method);
            Assert.Equal("/v1/groups/invite-link?jid=12001%40g.us", request.RequestUri!.PathAndQuery);
            using var payload = JsonDocument.Parse(await request.Content!.ReadAsStringAsync(ct));
            Assert.Equal(reset, payload.RootElement.GetProperty("reset").GetBoolean());
            return Json(""" "https://chat.whatsapp.com/example" """);
        });

        var link = await client.GetGroupInviteLinkAsync("12001@g.us", reset, TestContext.Current.CancellationToken);

        Assert.Equal("https://chat.whatsapp.com/example", link);
    }

    [Fact]
    public async Task JoinGroupWithLink_ReturnsGroupJid()
    {
        using var client = CreateClient(async (request, ct) =>
        {
            Assert.Equal(HttpMethod.Post, request.Method);
            Assert.Equal("/v1/groups/join-by-link", request.RequestUri!.AbsolutePath);
            using var payload = JsonDocument.Parse(await request.Content!.ReadAsStringAsync(ct));
            Assert.Equal("invite-code", payload.RootElement.GetProperty("invite").GetString());
            return Json(""" "12001@g.us" """);
        });

        var group = await client.JoinGroupWithLinkAsync("invite-code", TestContext.Current.CancellationToken);

        Assert.Equal("12001@g.us", group);
    }

    [Fact]
    public async Task LeaveGroup_BridgeRejection_PreservesStatusCode()
    {
        using var client = CreateClient((_, _) => Task.FromResult(new HttpResponseMessage(HttpStatusCode.Conflict)));

        var exception = await Assert.ThrowsAsync<HttpRequestException>(() =>
            client.LeaveGroupAsync("12001@g.us", TestContext.Current.CancellationToken));

        Assert.Equal(HttpStatusCode.Conflict, exception.StatusCode);
    }
}
