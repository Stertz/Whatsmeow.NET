using System.Net;
using System.Text;
using System.Text.Json;

namespace Whatsmeow.NET.Tests;

public sealed partial class WhatsmeowClientTests
{
    private static readonly Uri Endpoint = new("http://127.0.0.1:8765/");
    private static readonly string Token = new('a', 64);

    [Theory]
    [InlineData("http://127.0.0.1/bridge")]
    [InlineData("http://127.0.0.1/?q=1")]
    [InlineData("http://127.0.0.1/#section")]
    [InlineData("http://info@127.0.0.1/")]
    [InlineData("http://example.com/")]
    [InlineData("https://127.0.0.1/")]
    [InlineData("/relative")]
    public void Constructor_UnsupportedOrigin_Throws(string endpoint)
    {
        Assert.Throws<ArgumentException>("endpoint", () => new WhatsmeowClient(new Uri(endpoint, UriKind.RelativeOrAbsolute), Token));
    }

    [Theory]
    [InlineData("short")]
    [InlineData("zzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzz")]
    [InlineData(" ")]
    public void Constructor_InvalidToken_Throws(string token)
    {
        Assert.Throws<ArgumentException>("token", () => new WhatsmeowClient(Endpoint, token));
    }

    [Fact]
    public void Constructor_ValidLoopbackAndToken_CreatesClient()
    {
        using var client = new WhatsmeowClient(Endpoint, Token);
        Assert.NotNull(client);
    }

    [Theory]
    [InlineData("GET", "status")]
    [InlineData("POST", "connect")]
    [InlineData("POST", "disconnect")]
    public async Task ConnectionOperation_UsesExpectedRouteAndAuthorization(string method, string route)
    {
        using var client = CreateClient((request, _) =>
        {
            Assert.Equal(method, request.Method.Method);
            Assert.Equal("/v1/" + route, request.RequestUri!.AbsolutePath);
            Assert.Equal("Bearer " + Token, request.Headers.Authorization!.ToString());
            return Task.FromResult(Json("""{"isPaired":true,"isConnected":false,"isLoggedIn":false}"""));
        });

        var ct = TestContext.Current.CancellationToken;
        var status = route switch
        {
            "status" => await client.GetStatusAsync(ct),
            "connect" => await client.ConnectAsync(ct),
            _ => await client.DisconnectAsync(ct)
        };
        Assert.Equal(new ConnectionStatus(true, false, false), status);
    }

    [Fact]
    public async Task SendText_EncodesPayloadAndReturnsReceipt()
    {
        using var client = CreateClient(async (request, ct) =>
        {
            Assert.Equal(HttpMethod.Post, request.Method);
            Assert.Equal("/v1/messages/text", request.RequestUri!.AbsolutePath);
            using var data = JsonDocument.Parse(await request.Content!.ReadAsStringAsync(ct));
            Assert.Equal("15550100@s.whatsapp.net", data.RootElement.GetProperty("recipient").GetString());
            Assert.Equal("Hello from .NET", data.RootElement.GetProperty("text").GetString());
            return Json("""{"id":"message-id","timestamp":"2026-11-29T10:00:00Z"}""");
        });

        var result = await client.SendTextAsync("15550100@s.whatsapp.net", "Hello from .NET", TestContext.Current.CancellationToken);

        Assert.Equal("message-id", result.Id);
        Assert.Equal(new DateTimeOffset(2026, 11, 29, 10, 0, 0, TimeSpan.Zero), result.Timestamp);
    }

    [Theory]
    [InlineData("", "message", "recipient")]
    [InlineData("15550100@s.whatsapp.net", " ", "text")]
    public void SendText_InvalidInput_Throws(string recipient, string text, string parameter)
    {
        using var client = CreateClient((_, _) => throw new InvalidOperationException());
        Assert.Throws<ArgumentException>(parameter, () =>
        {
            _ = client.SendTextAsync(recipient, text, TestContext.Current.CancellationToken);
        });
    }

    [Fact]
    public async Task Status_BridgeRejection_PreservesStatusCode()
    {
        using var client = CreateClient((_, _) => Task.FromResult(new HttpResponseMessage(HttpStatusCode.Unauthorized)));

        var failure = await Assert.ThrowsAsync<HttpRequestException>(() => client.GetStatusAsync(TestContext.Current.CancellationToken));

        Assert.Equal(HttpStatusCode.Unauthorized, failure.StatusCode);
    }

    [Theory]
    [InlineData("null")]
    [InlineData("{}")]
    public async Task Status_InvalidResponse_Throws(string body)
    {
        using var client = CreateClient((_, _) => Task.FromResult(Json(body)));
        await Assert.ThrowsAsync<JsonException>(() => client.GetStatusAsync(TestContext.Current.CancellationToken));
    }

    [Fact]
    public async Task PairWithQr_StreamsCodeAndTerminalOutcome()
    {
        using var client = CreateClient((request, _) =>
        {
            Assert.Equal(HttpMethod.Post, request.Method);
            Assert.Equal("/v1/pair", request.RequestUri!.AbsolutePath);
            return Task.FromResult(Json("""
                {"event":"code","code":"test-qr","expiresInSeconds":60,"isTerminal":false}
                {"event":"success","isTerminal":true}
                """, "application/x-ndjson"));
        });

        var updates = new List<PairingUpdate>();
        await foreach (var update in client.PairWithQrAsync(TestContext.Current.CancellationToken))
        {
            updates.Add(update);
        }

        Assert.Collection(updates,
            item =>
            {
                Assert.Equal("test-qr", item.Code);
                Assert.Equal(60, item.ExpiresInSeconds);
                Assert.Equal("code", item.ToString());
            },
            item => Assert.Equal(new PairingUpdate("success", null, null, true), item));
    }

    [Fact]
    public async Task PairWithQr_MissingFinalEvent_Throws()
    {
        using var client = CreateClient((_, _) => Task.FromResult(Json("""
            {"event":"code","code":"test-qr","isTerminal":false}
            """)));
        var ct = TestContext.Current.CancellationToken;
        await using var updates = client.PairWithQrAsync(ct).GetAsyncEnumerator(ct);
        Assert.True(await updates.MoveNextAsync());

        await Assert.ThrowsAsync<EndOfStreamException>(async () => await updates.MoveNextAsync());
    }

    [Fact]
    public async Task PairWithQr_NullEvent_Throws()
    {
        using var client = CreateClient((_, _) => Task.FromResult(Json("null")));
        var ct = TestContext.Current.CancellationToken;
        await using var updates = client.PairWithQrAsync(ct).GetAsyncEnumerator(ct);

        await Assert.ThrowsAsync<JsonException>(async () => await updates.MoveNextAsync());
    }

    [Fact]
    public async Task Status_Cancellation_CancelsTheHttpOperation()
    {
        using var cancellation = new CancellationTokenSource();
        using var client = CreateClient(async (_, ct) =>
        {
            cancellation.Cancel();
            await Task.Delay(Timeout.Infinite, ct);
            throw new InvalidOperationException();
        });

        await Assert.ThrowsAnyAsync<OperationCanceledException>(() => client.GetStatusAsync(cancellation.Token));
    }

    [Fact]
    public async Task Contacts_MapsCachedNames()
    {
        using var client = CreateClient((request, _) =>
        {
            Assert.Equal(HttpMethod.Get, request.Method);
            Assert.Equal("/v1/contacts", request.RequestUri!.AbsolutePath);
            return Task.FromResult(Json("""
                [{"jid":"15550100@s.whatsapp.net","firstName":"Casey","fullName":"Casey Doe","pushName":"C","businessName":""}]
                """));
        });

        var result = await client.GetContactsAsync(TestContext.Current.CancellationToken);

        Assert.Equal(new WhatsAppContact("15550100@s.whatsapp.net", "Casey", "Casey Doe", "C", ""), Assert.Single(result));
    }

    [Fact]
    public async Task JoinedGroups_EmptyList_ReturnsEmptyArray()
    {
        using var client = CreateClient((request, _) =>
        {
            Assert.Equal(HttpMethod.Get, request.Method);
            Assert.Equal("/v1/groups", request.RequestUri!.AbsolutePath);
            return Task.FromResult(Json("[]"));
        });

        Assert.Empty(await client.GetJoinedGroupsAsync(TestContext.Current.CancellationToken));
    }

    [Fact]
    public async Task GroupInfo_EncodesJidAndMapsParticipants()
    {
        using var client = CreateClient((request, _) =>
        {
            Assert.Equal(HttpMethod.Get, request.Method);
            Assert.Equal("/v1/groups/info?jid=12001%40g.us", request.RequestUri!.PathAndQuery);
            return Task.FromResult(Json("""
                {"jid":"12001@g.us","name":"Example","topic":"Testing","isLocked":true,"isAnnounce":false,
                 "participants":[{"jid":"15550100@s.whatsapp.net","isAdmin":true,"isSuperAdmin":false}]}
                """));
        });

        var group = await client.GetGroupInfoAsync("12001@g.us", TestContext.Current.CancellationToken);

        Assert.Equal("12001@g.us", group.Jid);
        Assert.Equal("Example", group.Name);
        Assert.Equal("Testing", group.Topic);
        Assert.True(group.IsLocked);
        Assert.False(group.IsAnnounce);
        Assert.Equal(new WhatsAppGroupParticipant("15550100@s.whatsapp.net", true, false), Assert.Single(group.Participants));
    }

    [Fact]
    public void GroupInfo_EmptyJid_ThrowsBeforeSending()
    {
        using var client = CreateClient((_, _) => throw new InvalidOperationException());
        Assert.Throws<ArgumentException>("groupJid", () =>
        {
            _ = client.GetGroupInfoAsync(" ", TestContext.Current.CancellationToken);
        });
    }

    [Fact]
    public async Task WatchTextMessages_MapsMessageAndReportsUnexpectedEnd()
    {
        using var client = CreateClient((request, _) =>
        {
            Assert.Equal(HttpMethod.Get, request.Method);
            Assert.Equal("/v1/events/messages/text", request.RequestUri!.AbsolutePath);
            return Task.FromResult(Json("""
                {"id":"message-id","chatJid":"12001@g.us","senderJid":"15550100@s.whatsapp.net","text":"Hello","isFromMe":false,"timestamp":"2026-11-29T10:00:00Z"}
                """, "application/x-ndjson"));
        });

        var ct = TestContext.Current.CancellationToken;
        await using var stream = client.WatchTextMessagesAsync(ct).GetAsyncEnumerator(ct);

        Assert.True(await stream.MoveNextAsync());
        Assert.Equal(new ReceivedTextMessage("message-id", "12001@g.us", "15550100@s.whatsapp.net", "Hello", false,
            new DateTimeOffset(2026, 11, 29, 10, 0, 0, TimeSpan.Zero)), stream.Current);
        Assert.Equal(nameof(ReceivedTextMessage), stream.Current.ToString());
        await Assert.ThrowsAsync<EndOfStreamException>(async () => await stream.MoveNextAsync());
    }

    [Fact]
    public async Task SendImage_EncodesImageAndCaption()
    {
        byte[] image = [137, 80, 78, 71, 13, 10, 26, 10];
        using var client = CreateClient(async (request, ct) =>
        {
            Assert.Equal(HttpMethod.Post, request.Method);
            Assert.Equal("/v1/messages/image", request.RequestUri!.AbsolutePath);
            using var data = JsonDocument.Parse(await request.Content!.ReadAsStringAsync(ct));
            Assert.Equal("15550100@s.whatsapp.net", data.RootElement.GetProperty("recipient").GetString());
            Assert.Equal(image, data.RootElement.GetProperty("image").GetBytesFromBase64());
            Assert.Equal("Example", data.RootElement.GetProperty("caption").GetString());
            return Json("""{"id":"image-id","timestamp":"2026-11-29T10:00:00Z"}""");
        });

        var result = await client.SendImageAsync("15550100@s.whatsapp.net", image, "Example",
            TestContext.Current.CancellationToken);

        Assert.Equal("image-id", result.Id);
    }

    [Theory]
    [InlineData(0)]
    [InlineData(4 * 1024 * 1024 + 1)]
    public void SendImage_InvalidLength_ThrowsBeforeSending(int length)
    {
        using var client = CreateClient((_, _) => throw new InvalidOperationException());
        Assert.Throws<ArgumentOutOfRangeException>("image", () =>
        {
            _ = client.SendImageAsync("15550100@s.whatsapp.net", new byte[length],
                cancellationToken: TestContext.Current.CancellationToken);
        });
    }

    private static WhatsmeowClient CreateClient(Func<HttpRequestMessage, CancellationToken, Task<HttpResponseMessage>> send) =>
        new(new TestHandler(send), Endpoint, Token);

    private static HttpResponseMessage Json(string value, string mediaType = "application/json") =>
        new(HttpStatusCode.OK) { Content = new StringContent(value, Encoding.UTF8, mediaType) };

    private sealed class TestHandler(Func<HttpRequestMessage, CancellationToken, Task<HttpResponseMessage>> send) : HttpMessageHandler
    {
        protected override Task<HttpResponseMessage> SendAsync(HttpRequestMessage request, CancellationToken cancellationToken) =>
            send(request, cancellationToken);
    }
}
