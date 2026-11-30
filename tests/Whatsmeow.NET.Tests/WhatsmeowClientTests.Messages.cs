using System.Text.Json;
using System.Text.Json.Nodes;

namespace Whatsmeow.NET.Tests;

public sealed partial class WhatsmeowClientTests
{
    private const string Group = "12001@g.us";
    private const string ProtobufJson = """{"protobufType":"WAWebProtobufsE2E.Message","protobuf":"CgVIZWxsbw=="}""";
    private const string SendResultJson = """
        {"ID":"sent","Timestamp":"2026-11-29T10:00:00Z","ServerID":0,"Sender":"","Chat":"12001@g.us",
         "Timings":{"LIDFetch":0,"Queue":0,"Marshal":0,"GetParticipants":0,"GetDevices":0,"GroupEncrypt":0,"PeerEncrypt":0,"Send":0,"Resp":0,"Retry":0}}
        """;

    // Keep in sync with fullMessageInfoJSON in sidecar/messages_test.go.
    private const string FullMessageInfoJson = """
        {"chat":"12001@g.us","sender":"15550100@s.whatsapp.net","isFromMe":true,"isGroup":true,"addressingMode":"lid",
         "senderAlt":"100@lid","recipientAlt":"","broadcastListOwner":null,
         "broadcastRecipients":[{"lid":"100@lid","pn":"15550100@s.whatsapp.net"}],"id":"root","serverId":5,"type":"text",
         "pushName":"Casey","timestamp":"2026-11-29T10:00:00+00:00","category":null,"multicast":false,"mediaType":null,"edit":"1",
         "msgBotInfo":{"editType":null,"editTargetId":null,"editSenderTimestampMs":null,"clientThreadId":"t"},
         "msgMetaInfo":{"targetId":"x","targetSender":null,"targetChat":null,"deprecatedLidSession":true,"threadMessageId":null,
                        "threadMessageSenderJid":null},
         "isNewsletterStatus":false,"deviceSentMeta":{"destinationJid":"15550101@s.whatsapp.net","phash":"h"}}
        """;

    private static readonly WhatsAppMessageInfo FullMessageInfo = new()
    {
        Chat = Group,
        Sender = User,
        IsFromMe = true,
        IsGroup = true,
        AddressingMode = "lid",
        SenderAlt = "100@lid",
        RecipientAlt = "",
        BroadcastRecipients = [new("100@lid", User)],
        Id = "root",
        ServerId = 5,
        Type = "text",
        PushName = "Casey",
        Timestamp = new DateTimeOffset(2026, 11, 29, 10, 0, 0, TimeSpan.Zero),
        Edit = "1",
        MsgBotInfo = new(null, null, null, "t"),
        MsgMetaInfo = new MessageSendMetadata { TargetId = "x", DeprecatedLidSession = true },
        DeviceSentMeta = new("15550101@s.whatsapp.net", "h")
    };

    private static readonly WhatsAppMessageInfo RootInfo = new() { Chat = Group, Id = "root" };

    private static string RootInfoJson => JsonSerializer.Serialize(RootInfo, WireJsonOptions);

    private static readonly JsonSerializerOptions WireJsonOptions = new(JsonSerializerDefaults.Web);

    [Fact]
    public Task MessageInfo_SerializesTheBridgeContract() => AssertBridgeCallsAsync(
        new BridgeCall("POST", "/v1/messages/build/history-sync-request", "{\"info\":" + FullMessageInfoJson + ",\"count\":1}", ProtobufJson,
            (client, ct) => client.BuildHistorySyncRequestAsync(FullMessageInfo, 1, ct)));

    [Fact]
    public void IncomingMessage_FromEventReadsInfoAndProtobuf()
    {
        var data = JsonDocument.Parse("""
            {"Info":{"Chat":"12001@g.us","Sender":"15550100@s.whatsapp.net","IsFromMe":false,"IsGroup":true,"ID":"m","ServerID":0,
                     "Timestamp":"2026-11-29T10:00:00Z","VerifiedName":null,"MsgBotInfo":{"EditSenderTimestampMS":"0001-01-01T00:00:00Z"}},
             "Message":{"protobufType":"WAWebProtobufsE2E.Message","protobuf":"CgVIZWxsbw=="},"IsEphemeral":false}
            """).RootElement;

        var message = WhatsAppIncomingMessage.FromEvent(new WhatsAppEvent("Message", data, null));

        Assert.Equal("m", message.Info.Id);
        Assert.Equal(Group, message.Info.Chat);
        Assert.True(message.Info.IsGroup);
        Assert.Equal(DateTimeOffset.MinValue, message.Info.MsgBotInfo!.EditSenderTimestampMs);
        Assert.Equal(Convert.FromBase64String("CgVIZWxsbw=="), message.Message);
    }

    [Theory]
    [InlineData("Receipt", """{"Info":{},"Message":{}}""")]
    [InlineData("Message", "null")]
    [InlineData("Message", """{"Message":{}}""")]
    [InlineData("Message", """{"Info":{},"Message":null}""")]
    public void IncomingMessage_FromOtherEvent_Throws(string type, string data)
    {
        var element = JsonDocument.Parse(data).RootElement;
        Assert.Throws<ArgumentException>("message", () => WhatsAppIncomingMessage.FromEvent(new WhatsAppEvent(type, element, null)));
        Assert.Throws<ArgumentNullException>("message", () => WhatsAppIncomingMessage.FromEvent(null!));
    }

    [Fact]
    public Task MessageOperations_SendExpectedRequestsAndMapResults()
    {
        byte[] content = [10, 5, 72, 101, 108, 108, 111];
        var encoded = Convert.ToBase64String(content);
        var incoming = new WhatsAppIncomingMessage(RootInfo, content);
        string Info(string extra) => "{\"info\":" + RootInfoJson + "," + extra + "}";
        return AssertBridgeCallsAsync(
            new("POST", "/v1/messages/build/edit", $$"""{"chat":"12001@g.us","sender":null,"id":"m","content":"{{encoded}}"}""",
                ProtobufJson, async (client, ct) =>
                {
                    var built = await client.BuildEditAsync(Group, "m", content, ct);
                    Assert.Equal("WAWebProtobufsE2E.Message", built.ToString());
                    Assert.Equal(content, built.Protobuf);
                }),
            new("POST", "/v1/messages/build/key", """{"chat":"12001@g.us","sender":"","id":"m"}""", ProtobufJson,
                (client, ct) => client.BuildMessageKeyAsync(Group, null, "m", ct)),
            new("POST", "/v1/messages/build/revoke", """{"chat":"12001@g.us","sender":"15550100@s.whatsapp.net","id":"m"}""",
                ProtobufJson, (client, ct) => client.BuildRevokeAsync(Group, User, "m", ct)),
            new("POST", "/v1/messages/build/unavailable-request", """{"chat":"12001@g.us","sender":"15550100@s.whatsapp.net","id":"m"}""",
                ProtobufJson, (client, ct) => client.BuildUnavailableMessageRequestAsync(Group, User, "m", ct)),
            new("POST", "/v1/messages/build/reaction",
                """{"chat":"12001@g.us","sender":"15550100@s.whatsapp.net","id":"m","reaction":"like"}""", ProtobufJson,
                (client, ct) => client.BuildReactionAsync(Group, User, "m", "like", ct)),
            new("POST", "/v1/messages/build/poll", """{"name":"Lunch?","options":["Yes","No"],"selectableOptionCount":1}""",
                ProtobufJson, (client, ct) => client.BuildPollCreationAsync("Lunch?", ["Yes", "No"], cancellationToken: ct)),
            new("POST", "/v1/messages/build/poll-vote", Info("\"options\":[\"Yes\"]"), ProtobufJson,
                (client, ct) => client.BuildPollVoteAsync(RootInfo, ["Yes"], ct)),
            new("POST", "/v1/messages/decrypt/comment", Info($"\"message\":\"{encoded}\""), ProtobufJson,
                (client, ct) => client.DecryptCommentAsync(incoming, ct)),
            new("POST", "/v1/messages/decrypt/poll-vote", Info($"\"message\":\"{encoded}\""), ProtobufJson,
                (client, ct) => client.DecryptPollVoteAsync(incoming, ct)),
            new("POST", "/v1/messages/decrypt/reaction", Info($"\"message\":\"{encoded}\""), ProtobufJson,
                (client, ct) => client.DecryptReactionAsync(incoming, ct)),
            new("POST", "/v1/messages/decrypt/secret", Info($"\"message\":\"{encoded}\""), ProtobufJson,
                (client, ct) => client.DecryptSecretEncryptedMessageAsync(incoming, ct)),
            new("POST", "/v1/messages/encrypt/comment", Info($"\"message\":\"{encoded}\""), ProtobufJson,
                (client, ct) => client.EncryptCommentAsync(RootInfo, content, ct)),
            new("POST", "/v1/messages/encrypt/poll-vote", Info($"\"message\":\"{encoded}\""), ProtobufJson,
                (client, ct) => client.EncryptPollVoteAsync(RootInfo, content, ct)),
            new("POST", "/v1/messages/encrypt/reaction", Info($"\"message\":\"{encoded}\""), ProtobufJson,
                (client, ct) => client.EncryptReactionAsync(RootInfo, content, ct)),
            new("POST", "/v1/messages/parse-web", $$"""{"chat":"12001@g.us","webMessage":"{{encoded}}"}""",
                """{"Type":"Message","Data":{"Info":{}},"EncodingError":null}""",
                async (client, ct) => Assert.Equal("Message", (await client.ParseWebMessageAsync(Group, content, ct)).Type)),
            new("POST", "/v1/messages/revoke", """{"chat":"12001@g.us","id":"m"}""", SendResultJson,
                async (client, ct) => Assert.Equal("sent", (await client.RevokeMessageAsync(Group, "m", ct)).Id)),
            new("POST", "/v1/messages/peer", $$"""{"message":"{{encoded}}"}""", SendResultJson,
                async (client, ct) => Assert.Equal(Group, (await client.SendPeerMessageAsync(content, ct)).Chat)),
            new("POST", "/v1/receipts/protocol", """{"id":"m","type":"hist_sync"}""", null,
                (client, ct) => client.SendProtocolMessageReceiptAsync("m", "hist_sync", ct)),
            new("POST", "/v1/receipts/media-retry", Info("\"mediaKey\":\"AQ==\""), null,
                (client, ct) => client.SendMediaRetryReceiptAsync(RootInfo, [1], ct)),
            new("POST", "/v1/receipts/history-sync-error", """{"id":"m","mediaKey":"AQ=="}""", null,
                (client, ct) => client.SendHistorySyncServerErrorReceiptAsync("m", [1], ct)));
    }

    [Fact]
    public async Task MessageOperations_InvalidInput_ThrowsBeforeSending()
    {
        using var client = CreateClient((_, _) => throw new InvalidOperationException());
        var ct = TestContext.Current.CancellationToken;
        await Assert.ThrowsAsync<ArgumentException>("chatJid", () => client.BuildEditAsync(" ", "m", [], ct));
        await Assert.ThrowsAsync<ArgumentNullException>("newContent", () => client.BuildEditAsync(Group, "m", null!, ct));
        await Assert.ThrowsAsync<ArgumentOutOfRangeException>("count", () => client.BuildHistorySyncRequestAsync(RootInfo, 0, ct));
        await Assert.ThrowsAsync<ArgumentNullException>("lastKnownMessage", () => client.BuildHistorySyncRequestAsync(null!, 1, ct));
        await Assert.ThrowsAsync<ArgumentException>("messageId", () => client.BuildMessageKeyAsync(Group, null, "", ct));
        await Assert.ThrowsAsync<ArgumentException>("senderJid", () => client.BuildUnavailableMessageRequestAsync(Group, "", "m", ct));
        await Assert.ThrowsAsync<ArgumentNullException>("reaction", () => client.BuildReactionAsync(Group, User, "m", null!, ct));
        await Assert.ThrowsAsync<ArgumentOutOfRangeException>("options", () => client.BuildPollCreationAsync("Q", ["A"], 1, ct));
        await Assert.ThrowsAsync<ArgumentOutOfRangeException>("selectableOptionCount", () =>
            client.BuildPollCreationAsync("Q", ["A", "B"], 3, ct));
        await Assert.ThrowsAsync<ArgumentNullException>("options", () => client.BuildPollVoteAsync(RootInfo, null!, ct));
        await Assert.ThrowsAsync<ArgumentNullException>("message", () => client.DecryptReactionAsync(null!, ct));
        await Assert.ThrowsAsync<ArgumentNullException>("message", () => client.EncryptReactionAsync(RootInfo, null!, ct));
        await Assert.ThrowsAsync<ArgumentNullException>("webMessageInfo", () => client.ParseWebMessageAsync(Group, null!, ct));
        await Assert.ThrowsAsync<ArgumentException>("messageId", () => client.RevokeMessageAsync(Group, " ", ct));
        await Assert.ThrowsAsync<ArgumentNullException>("message", () => client.SendPeerMessageAsync(null!, ct));
        await Assert.ThrowsAsync<ArgumentNullException>("receiptType", () => client.SendProtocolMessageReceiptAsync("m", null!, ct));
        await Assert.ThrowsAsync<ArgumentOutOfRangeException>("mediaKey", () => client.SendMediaRetryReceiptAsync(RootInfo, [], ct));
        await Assert.ThrowsAsync<ArgumentNullException>("mediaKey", () => client.SendHistorySyncServerErrorReceiptAsync("m", null!, ct));
    }

    [Fact]
    public void MessageInfo_RootSerialization_UsesNullForUnsetFields()
    {
        var json = JsonNode.Parse(RootInfoJson)!.AsObject();
        Assert.Equal(Group, json["chat"]!.GetValue<string>());
        Assert.Null(json["sender"]);
    }
}
