using System.Text.Json;

namespace Whatsmeow.NET.Tests;

public sealed partial class WhatsmeowClientTests
{
    [Fact]
    public async Task PrivacySettings_ExposesLocalFetchAndUpdate()
    {
        using var client = CreateClient(async (request, ct) =>
        {
            if (request.Content is null)
            {
                Assert.Equal(HttpMethod.Get, request.Method);
                Assert.Equal("/v1/account/privacy", request.RequestUri!.AbsolutePath);
            }
            else
            {
                using var body = JsonDocument.Parse(await request.Content.ReadAsStringAsync(ct));
                var fields = body.RootElement;
                if (request.RequestUri!.AbsolutePath == "/v1/account/privacy/fetch")
                {
                    Assert.True(fields.GetProperty("ignoreCache").GetBoolean());
                }
                else
                {
                    Assert.Equal("/v1/account/privacy", request.RequestUri.AbsolutePath);
                    Assert.Equal("last", fields.GetProperty("name").GetString());
                    Assert.Equal("none", fields.GetProperty("value").GetString());
                }
            }

            return Json("""
                {"groupAdd":"contacts","lastSeen":"none","status":"contacts","profile":"all","readReceipts":"none",
                 "callAdd":"known","online":"match_last_seen","messages":"contacts","defense":"off","stickers":"contact_allowlist"}
                """);
        });

        var ct = TestContext.Current.CancellationToken;
        Assert.Equal("none", (await client.GetPrivacySettingsAsync(ct)).LastSeen);
        Assert.Equal("contact_allowlist", (await client.TryFetchPrivacySettingsAsync(true, ct)).Stickers);
        Assert.Equal("off", (await client.SetPrivacySettingAsync("last", "none", ct)).Defense);
    }

    [Theory]
    [InlineData(BlocklistAction.Block, "block")]
    [InlineData(BlocklistAction.Unblock, "unblock")]
    public async Task Blocklist_ForwardsHashAndRepresentsUnchangedResult(BlocklistAction action, string value)
    {
        using var client = CreateClient(async (request, ct) =>
        {
            Assert.Equal("/v1/account/blocklist", request.RequestUri!.AbsolutePath);
            if (request.Method == HttpMethod.Get)
            {
                if (request.RequestUri.Query == "?dhash=hash%2Bprevious")
                {
                    return Json("""{"blocklist":null}""");
                }

                Assert.Equal("?dhash=", request.RequestUri.Query);
                return Json("""
                    {"blocklist":{"addressingMode":"lid","dhash":"new","items":[
                      {"lid":"100@lid","phoneNumber":"15550100@s.whatsapp.net","active":true}]}}
                    """);
            }

            using var body = JsonDocument.Parse(await request.Content!.ReadAsStringAsync(ct));
            Assert.Equal("100@lid", body.RootElement.GetProperty("jid").GetString());
            Assert.Equal(value, body.RootElement.GetProperty("action").GetString());
            Assert.Equal("hash+previous", body.RootElement.GetProperty("dhash").GetString());
            return Json("""{"blocklist":null}""");
        });

        var ct = TestContext.Current.CancellationToken;
        var blocklist = await client.GetBlocklistAsync(cancellationToken: ct);
        Assert.NotNull(blocklist);
        Assert.Equal("new", blocklist.Dhash);
        Assert.Equal(new WhatsAppBlocklistItem("100@lid", "15550100@s.whatsapp.net", true), Assert.Single(blocklist.Items));
        Assert.Null(await client.GetBlocklistAsync("hash+previous", ct));
        Assert.Null(await client.UpdateBlocklistAsync("100@lid", action, "hash+previous", ct));
    }

    [Fact]
    public async Task PrivacyQueries_ReturnStatusAudienceAndUserDevices()
    {
        using var client = CreateClient(async (request, ct) =>
        {
            if (request.RequestUri!.AbsolutePath == "/v1/account/status-privacy")
            {
                Assert.Equal(HttpMethod.Get, request.Method);
                return Json("""[{"type":"contacts","list":["100@lid"],"isDefault":true}]""");
            }

            Assert.Equal("/v1/users/devices", request.RequestUri.AbsolutePath);
            using var body = JsonDocument.Parse(await request.Content!.ReadAsStringAsync(ct));
            Assert.Equal("100@lid", Assert.Single(body.RootElement.GetProperty("jids").EnumerateArray()).GetString());
            return Json("""["100:4@lid"]""");
        });

        var ct = TestContext.Current.CancellationToken;
        var privacy = Assert.Single(await client.GetStatusPrivacyAsync(ct));
        Assert.True(privacy.IsDefault);
        Assert.Equal("100@lid", Assert.Single(privacy.List));
        Assert.Equal("100:4@lid", Assert.Single(await client.GetUserDevicesAsync(["100@lid"], ct)));
    }

    [Fact]
    public async Task UpdateBlocklist_RejectsUndefinedActionBeforeSending()
    {
        using var client = CreateClient((_, _) => throw new InvalidOperationException());

        await Assert.ThrowsAsync<ArgumentOutOfRangeException>("action",
            () => client.UpdateBlocklistAsync("100@lid", (BlocklistAction)99, cancellationToken: TestContext.Current.CancellationToken));
    }
}
