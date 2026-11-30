namespace Whatsmeow.NET.Tests;

public sealed partial class WhatsmeowClientTests
{
    private const string Newsletter = "120363000000000001@newsletter";

    private const string NewsletterJson = """
        {"ID":"120363000000000001@newsletter","State":{"Type":"active"},
         "ThreadMeta":{"CreationTime":"2026-11-29T10:00:00Z","InviteCode":"invite","Name":{"Text":"News","ID":"1","UpdateTime":"2026-11-29T10:00:00Z"},
                       "Description":{"Text":"About","ID":"2","UpdateTime":"0001-01-01T00:00:00Z"},"SubscriberCount":3,"VerificationState":"verified",
                       "Picture":null,"Preview":{"URL":"","ID":"","Type":"","DirectPath":"","Hash":null},"Settings":{"ReactionCodes":{"Value":"all"}}},
         "ViewerMeta":{"Mute":"off","Role":"owner"}}
        """;

    private const string NewsletterMessagesJson = """
        [{"MessageServerID":7,"MessageID":"m","Type":"text","Timestamp":"2026-11-29T10:00:00Z","ViewsCount":4,"ForwardsCount":1,
          "ReactionCounts":{"like":2},"Message":{"protobufType":"WAWebProtobufsE2E.Message","protobuf":"CgVIZWxsbw=="}}]
        """;

    [Fact]
    public Task NewsletterOperations_SendExpectedRequestsAndMapResults() => AssertBridgeCallsAsync(
        new("POST", "/v1/newsletters", """{"name":"News","description":"About","picture":"AQ=="}""", NewsletterJson,
            async (client, ct) =>
            {
                var created = await client.CreateNewsletterAsync("News", "About", [1], ct);
                Assert.Equal("News", created.ThreadMeta.Name.Text);
                Assert.Equal("owner", created.ViewerMeta!.Role);
                Assert.Equal("all", created.ThreadMeta.Settings.ReactionCodes.Value);
            }),
        new("POST", "/v1/newsletters", """{"name":"News","description":"","picture":null}""", NewsletterJson,
            (client, ct) => client.CreateNewsletterAsync("News", cancellationToken: ct)),
        new("POST", "/v1/newsletters/follow", """{"jid":"120363000000000001@newsletter"}""", null,
            (client, ct) => client.FollowNewsletterAsync(Newsletter, ct)),
        new("POST", "/v1/newsletters/unfollow", """{"jid":"120363000000000001@newsletter"}""", null,
            (client, ct) => client.UnfollowNewsletterAsync(Newsletter, ct)),
        new("POST", "/v1/newsletters/info", """{"jid":"120363000000000001@newsletter"}""", NewsletterJson,
            async (client, ct) => Assert.Equal(3, (await client.GetNewsletterInfoAsync(Newsletter, ct))!.ThreadMeta.SubscriberCount)),
        new("POST", "/v1/newsletters/info-from-invite", """{"key":"invite"}""", "null",
            async (client, ct) => Assert.Null(await client.GetNewsletterInfoWithInviteAsync("invite", ct))),
        new("POST", "/v1/newsletters/messages", """{"jid":"120363000000000001@newsletter","count":10,"before":20,"since":null,"after":0}""",
            NewsletterMessagesJson, async (client, ct) =>
            {
                var post = Assert.Single(await client.GetNewsletterMessagesAsync(Newsletter, 10, 20, ct));
                Assert.Equal(7, post.MessageServerId);
                Assert.Equal(2, post.ReactionCounts!["like"]);
                Assert.Equal("WAWebProtobufsE2E.Message", post.Message!.ProtobufType);
            }),
        new("POST", "/v1/newsletters/message-updates",
            """{"jid":"120363000000000001@newsletter","count":5,"before":0,"since":"2026-11-29T10:00:00+00:00","after":3}""",
            NewsletterMessagesJson, async (client, ct) => Assert.Single(await client.GetNewsletterMessageUpdatesAsync(Newsletter, 5,
                new DateTimeOffset(2026, 11, 29, 10, 0, 0, TimeSpan.Zero), 3, ct))),
        new("GET", "/v1/newsletters", null, "[" + NewsletterJson + "]",
            async (client, ct) => Assert.Single(await client.GetSubscribedNewslettersAsync(ct))),
        new("POST", "/v1/newsletters/viewed", """{"jid":"120363000000000001@newsletter","serverIds":[1,2]}""", null,
            (client, ct) => client.NewsletterMarkViewedAsync(Newsletter, [1, 2], ct)),
        new("POST", "/v1/newsletters/reaction", """{"jid":"120363000000000001@newsletter","serverId":7,"reaction":"like","messageId":""}""",
            null, (client, ct) => client.NewsletterSendReactionAsync(Newsletter, 7, "like", cancellationToken: ct)),
        new("POST", "/v1/newsletters/live-updates", """{"jid":"120363000000000001@newsletter"}""", "300000000000",
            async (client, ct) => Assert.Equal(TimeSpan.FromMinutes(5), await client.NewsletterSubscribeLiveUpdatesAsync(Newsletter, ct))),
        new("POST", "/v1/newsletters/mute", """{"jid":"120363000000000001@newsletter","mute":true}""", null,
            (client, ct) => client.NewsletterToggleMuteAsync(Newsletter, true, ct)));

    [Theory]
    [InlineData(false, "/v1/newsletters/media/upload?type=WhatsApp%20Image%20Keys")]
    [InlineData(true, "/v1/newsletters/media/upload-stream?type=WhatsApp%20Image%20Keys")]
    public async Task NewsletterUploads_SendBinaryBody(bool stream, string expectedPath)
    {
        byte[] payload = [1, 2, 3];
        using var client = CreateClient(async (request, ct) =>
        {
            Assert.Equal(expectedPath, request.RequestUri!.PathAndQuery);
            Assert.Equal(payload, await request.Content!.ReadAsByteArrayAsync(ct));
            return Json("""{"url":"","directPath":"","handle":"h","objectId":"","fileLength":3}""");
        });
        var ct = TestContext.Current.CancellationToken;

        var result = stream
            ? await client.UploadNewsletterReaderAsync(new MemoryStream(payload), WhatsAppMediaType.Image, ct)
            : await client.UploadNewsletterAsync(payload, WhatsAppMediaType.Image, ct);

        Assert.Equal("h", result.Handle);
    }

    [Fact]
    public async Task NewsletterOperations_InvalidInput_ThrowsBeforeSending()
    {
        using var client = CreateClient((_, _) => throw new InvalidOperationException());
        var ct = TestContext.Current.CancellationToken;
        await Assert.ThrowsAsync<ArgumentException>("name", () => client.CreateNewsletterAsync(" ", cancellationToken: ct));
        await Assert.ThrowsAsync<ArgumentException>("key", () => client.GetNewsletterInfoWithInviteAsync("", ct));
        await Assert.ThrowsAsync<ArgumentException>("jid", () => client.GetNewsletterMessagesAsync("", cancellationToken: ct));
        await Assert.ThrowsAsync<ArgumentException>("jid", () => client.GetNewsletterMessageUpdatesAsync(" ", cancellationToken: ct));
        await Assert.ThrowsAsync<ArgumentOutOfRangeException>("serverIds", () => client.NewsletterMarkViewedAsync(Newsletter, [], ct));
        await Assert.ThrowsAsync<ArgumentNullException>("reaction", () => client.NewsletterSendReactionAsync(Newsletter, 1, null!, null, ct));
        await Assert.ThrowsAsync<ArgumentException>("jid", () => client.NewsletterToggleMuteAsync("", true, ct));
        await Assert.ThrowsAsync<ArgumentNullException>("data", () => client.UploadNewsletterAsync(null!, WhatsAppMediaType.Image, ct));
        await Assert.ThrowsAsync<ArgumentNullException>("data", () =>
            client.UploadNewsletterReaderAsync(null!, WhatsAppMediaType.Image, ct));
        await Assert.ThrowsAsync<ArgumentException>("mediaType", () => client.UploadNewsletterAsync([], " ", ct));
    }
}
