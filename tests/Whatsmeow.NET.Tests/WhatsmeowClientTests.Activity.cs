using System.Net;
using System.Text.Json;

namespace Whatsmeow.NET.Tests;

public sealed partial class WhatsmeowClientTests
{
    [Fact]
    public async Task Activity_GeneratesIdAndResetsConnection()
    {
        using var client = CreateClient((request, _) =>
        {
            Assert.Equal(HttpMethod.Post, request.Method);
            Assert.Null(request.Content);
            return Task.FromResult(request.RequestUri!.AbsolutePath switch
            {
                "/v1/messages/generate-id" => Json(""" "message-id" """),
                "/v1/connection/reset" => new HttpResponseMessage(HttpStatusCode.NoContent),
                _ => throw new InvalidOperationException("Unexpected activity route.")
            });
        });

        var ct = TestContext.Current.CancellationToken;
        Assert.Equal("message-id", await client.GenerateMessageIdAsync(ct));
        await client.ResetConnectionAsync(ct);
    }

    [Theory]
    [InlineData(PresenceState.Available, "available", ChatPresenceState.Composing, "composing", ChatPresenceMedia.Audio, "audio")]
    [InlineData(PresenceState.Unavailable, "unavailable", ChatPresenceState.Paused, "paused", ChatPresenceMedia.Text, "")]
    public async Task Presence_UsesUpstreamStates(PresenceState presence, string value, ChatPresenceState chatState,
        string chatValue, ChatPresenceMedia media, string medium)
    {
        using var client = CreateClient(async (request, ct) =>
        {
            Assert.Equal(HttpMethod.Post, request.Method);
            using var payload = JsonDocument.Parse(await request.Content!.ReadAsStringAsync(ct));
            if (request.RequestUri!.AbsolutePath == "/v1/presence")
            {
                Assert.Equal(value, payload.RootElement.GetProperty("state").GetString());
            }
            else
            {
                Assert.Equal("/v1/chats/presence", request.RequestUri.AbsolutePath);
                Assert.Equal("12001@g.us", payload.RootElement.GetProperty("chatJid").GetString());
                Assert.Equal(chatValue, payload.RootElement.GetProperty("state").GetString());
                Assert.Equal(medium, payload.RootElement.GetProperty("media").GetString());
            }

            return new HttpResponseMessage(HttpStatusCode.NoContent);
        });

        var ct = TestContext.Current.CancellationToken;
        await client.SendPresenceAsync(presence, ct);
        await client.SendChatPresenceAsync("12001@g.us", chatState, media, ct);
    }

    [Fact]
    public async Task MarkReadAndRejectCall_ForwardIdentifiers()
    {
        var timestamp = new DateTimeOffset(2026, 11, 29, 10, 0, 0, TimeSpan.Zero);
        using var client = CreateClient(async (request, ct) =>
        {
            using var payload = JsonDocument.Parse(await request.Content!.ReadAsStringAsync(ct));
            var root = payload.RootElement;
            if (request.RequestUri!.AbsolutePath == "/v1/messages/read")
            {
                Assert.Equal("12001@g.us", root.GetProperty("chatJid").GetString());
                Assert.Equal("100@lid", root.GetProperty("senderJid").GetString());
                Assert.Equal("m1", Assert.Single(root.GetProperty("ids").EnumerateArray()).GetString());
                Assert.Equal(timestamp, root.GetProperty("timestamp").GetDateTimeOffset());
                Assert.Equal("played", root.GetProperty("receiptType").GetString());
            }
            else
            {
                Assert.Equal("/v1/calls/reject", request.RequestUri.AbsolutePath);
                Assert.Equal("100@lid", root.GetProperty("callerJid").GetString());
                Assert.Equal("call-1", root.GetProperty("callId").GetString());
            }

            return new HttpResponseMessage(HttpStatusCode.NoContent);
        });

        var ct = TestContext.Current.CancellationToken;
        await client.MarkReadAsync("12001@g.us", ["m1"], timestamp, "100@lid", "played", ct);
        await client.RejectCallAsync("100@lid", "call-1", ct);
    }

    [Fact]
    public void Presence_RejectsUndefinedOptionsBeforeSending()
    {
        using var client = CreateClient((_, _) => throw new InvalidOperationException());
        var ct = TestContext.Current.CancellationToken;
        Assert.Throws<ArgumentOutOfRangeException>("state", () => { _ = client.SendPresenceAsync((PresenceState)99, ct); });
        Assert.Throws<ArgumentOutOfRangeException>("state",
            () => { _ = client.SendChatPresenceAsync("12001@g.us", (ChatPresenceState)99, cancellationToken: ct); });
        Assert.Throws<ArgumentOutOfRangeException>("media",
            () => { _ = client.SendChatPresenceAsync("12001@g.us", ChatPresenceState.Paused, (ChatPresenceMedia)99, ct); });
        Assert.Throws<ArgumentOutOfRangeException>("messageIds",
            () => { _ = client.MarkReadAsync("12001@g.us", [], DateTimeOffset.UnixEpoch, cancellationToken: ct); });
    }
}
