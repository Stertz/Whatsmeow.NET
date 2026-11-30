using System.Text.Json;

namespace Whatsmeow.NET.Tests;

public sealed partial class WhatsmeowClientTests
{
    private const string User = "15550100@s.whatsapp.net";

    [Fact]
    public Task UserOperations_SendExpectedRequestsAndMapResults() => AssertBridgeCallsAsync(
        new("POST", "/v1/users/on-whatsapp", """{"phones":["+15550100"]}""",
            """[{"Query":"+15550100","JID":"15550100@s.whatsapp.net","IsIn":true,"PhoneNumber":"","VerifiedName":{"Certificate":null,"Details":{"protobufType":"WAWebProtobufsVnameCert.VerifiedNameCertificate.Details","protobuf":"AQ=="},"VerifiedLevel":"","Version":2,"HostStorage":0,"ActualActors":0,"PrivacyModeTS":"0001-01-01T00:00:00Z"}}]""",
            async (client, ct) =>
            {
                var status = Assert.Single(await client.IsOnWhatsAppAsync(["+15550100"], ct));
                Assert.True(status.IsIn);
                Assert.Equal(User, status.Jid);
                Assert.Equal(2, status.VerifiedName!.Version);
                Assert.Equal("WAWebProtobufsVnameCert.VerifiedNameCertificate.Details", status.VerifiedName.Details!.ToString());
                Assert.Equal(new byte[] { 1 }, status.VerifiedName.Details.Protobuf);
            }),
        new("POST", "/v1/users/info", """{"jids":["15550100@s.whatsapp.net"]}""",
            """{"15550100@s.whatsapp.net":{"Devices":["15550100@s.whatsapp.net"],"LID":"100@lid","PictureID":"p","Status":"Busy","VerifiedName":null}}""",
            async (client, ct) =>
            {
                var info = (await client.GetUserInfoAsync([User], ct))[User];
                Assert.Equal(new WhatsAppUserInfo(null, "Busy", "p", info.Devices, "100@lid"), info);
                Assert.Equal([User], info.Devices!);
            }),
        new("POST", "/v1/users/profile-picture",
            """{"jid":"12001@g.us","preview":true,"existingId":"old","isCommunity":true,"commonGid":"12001@g.us","inviteCode":"code","personaId":"persona"}""",
            """{"URL":"https://example.invalid/p","ID":"1","Type":"preview","DirectPath":"/p","Hash":"AQ=="}""",
            async (client, ct) =>
            {
                var picture = await client.GetProfilePictureInfoAsync("12001@g.us", new WhatsAppProfilePictureOptions
                {
                    Preview = true,
                    ExistingId = "old",
                    IsCommunity = true,
                    CommonGroupJid = "12001@g.us",
                    InviteCode = "code",
                    PersonaId = "persona"
                }, ct);
                Assert.Equal("https://example.invalid/p", picture!.Url);
                Assert.Equal(new byte[] { 1 }, picture.Hash);
            }),
        new("POST", "/v1/users/profile-picture",
            """{"jid":"15550100@s.whatsapp.net","preview":false,"existingId":null,"isCommunity":false,"commonGid":null,"inviteCode":null,"personaId":null}""",
            "null", async (client, ct) => Assert.Null(await client.GetProfilePictureInfoAsync(User, cancellationToken: ct))),
        new("POST", "/v1/users/business-profile", """{"jid":"15550100@s.whatsapp.net"}""",
            """{"JID":"15550100@s.whatsapp.net","Address":"Main St","Email":"shop@example.invalid","Categories":[{"ID":"1","Name":"Shop"}],"ProfileOptions":{"cart":"true"},"BusinessHoursTimeZone":"UTC","BusinessHours":[{"DayOfWeek":"mon","Mode":"open_24h","OpenTime":"","CloseTime":""}]}""",
            async (client, ct) =>
            {
                var profile = await client.GetBusinessProfileAsync(User, ct);
                Assert.Equal(new WhatsAppBusinessCategory("1", "Shop"), Assert.Single(profile.Categories!));
                Assert.Equal("true", profile.ProfileOptions!["cart"]);
                Assert.Equal("open_24h", Assert.Single(profile.BusinessHours!).Mode);
            }),
        new("POST", "/v1/users/contact-link", """{"revoke":true}""", "\"link-code\"",
            async (client, ct) => Assert.Equal("link-code", await client.GetContactQrLinkAsync(true, ct))),
        new("POST", "/v1/users/contact-link/resolve", """{"code":"c"}""",
            """{"JID":"15550100@s.whatsapp.net","Type":"contact","PushName":"Casey"}""",
            async (client, ct) => Assert.Equal(new WhatsAppContactLinkTarget(User, "contact", "Casey"),
                await client.ResolveContactQrLinkAsync("c", ct))),
        new("POST", "/v1/users/business-link/resolve", """{"code":"b"}""",
            """{"JID":"15550100@s.whatsapp.net","PushName":"Shop","VerifiedName":"Shop Ltd","IsSigned":true,"VerifiedLevel":"high","Message":"Hello"}""",
            async (client, ct) => Assert.Equal(new WhatsAppBusinessLinkTarget(User, "Shop", "Shop Ltd", true, "high", "Hello"),
                await client.ResolveBusinessMessageLinkAsync("b", ct))),
        new("POST", "/v1/account/status-message", """{"text":"Available","emoji":"🙂","durationSeconds":60}""", null,
            (client, ct) => client.SetStatusMessageAsync("Available", "🙂", TimeSpan.FromMinutes(1), ct)),
        new("POST", "/v1/account/status-message", """{"text":null,"emoji":"🙂","durationSeconds":0}""", null,
            (client, ct) => client.SetStatusMessageAsync(null, "🙂", cancellationToken: ct)),
        new("POST", "/v1/users/presence/subscribe", """{"jid":"15550100@s.whatsapp.net"}""", null,
            (client, ct) => client.SubscribePresenceAsync(User, ct)),
        new("POST", "/v1/chats/disappearing-timer",
            """{"chatJid":"12001@g.us","timerNanoseconds":86400000000000,"settingTimestamp":"2026-11-29T10:00:00+00:00"}""", null,
            (client, ct) => client.SetDisappearingTimerAsync("12001@g.us", TimeSpan.FromDays(1),
                new DateTimeOffset(2026, 11, 29, 10, 0, 0, TimeSpan.Zero), ct)),
        new("POST", "/v1/account/default-disappearing-timer", """{"timerNanoseconds":604800000000000}""", null,
            (client, ct) => client.SetDefaultDisappearingTimerAsync(TimeSpan.FromDays(7), ct)),
        new("GET", "/v1/bots", null, """[{"BotJID":"15550100@s.whatsapp.net","PersonaID":"p"}]""",
            async (client, ct) => Assert.Equal(new WhatsAppBot(User, "p"), Assert.Single(await client.GetBotListV2Async(ct)))),
        new("POST", "/v1/bots/profiles", """{"bots":[{"botJid":"15550100@s.whatsapp.net","personaId":"p"}]}""",
            """[{"JID":"15550100@s.whatsapp.net","Name":"Meta AI","Attributes":"","Description":"","Category":"","IsDefault":true,"Prompts":["Hi"],"PersonaID":"p","Commands":[{"Name":"/help","Description":"Help"}],"CommandsDescription":""}]""",
            async (client, ct) =>
            {
                var profile = Assert.Single(await client.GetBotProfilesAsync([new WhatsAppBot(User, "p")], ct));
                Assert.Equal(new WhatsAppBotCommand("/help", "Help"), Assert.Single(profile.Commands!));
            }),
        new("POST", "/v1/users/lid-mapping", """{"first":"100@lid","second":"15550100@s.whatsapp.net"}""", null,
            (client, ct) => client.StoreLidPnMappingAsync("100@lid", User, ct)),
        new("POST", "/v1/business/orders", """{"orderId":"o","token":"dA=="}""",
            """{"ID":"o","CreatedAt":"2026-11-29T10:00:00Z","CatalogID":"","Price":{"Subtotal":100,"Total":110,"Currency":"USD","PriceStatus":""},"Products":[{"ID":"p","ImageID":"","ImageURL":"","Price":100,"Currency":"USD","Name":"Item","Quantity":1,"VariantInfo":{"Properties":""}}]}""",
            async (client, ct) =>
            {
                var order = await client.GetOrderDetailsAsync("o", "dA==", ct);
                Assert.Equal(110, order.Price.Total);
                Assert.Equal("Item", Assert.Single(order.Products!).Name);
            }),
        new("POST", "/v1/stickers/packs", """{"packId":"pack"}""",
            """{"StickerPackID":"pack","Name":"Pack","Publisher":"","Description":"","FileSize":"10","ImageDataHash":"","Stickers":[{"MediaKey":"AQ==","EncFileHash":null,"FileHash":null,"DirectPath":"/s","URL":"","FileSize":10,"MimeType":"image/webp","Height":512,"Width":512,"Emojis":["🙂"],"AccessibilityText":"","Handle":"","StickerHashWithoutMeta":null,"PreviewWebpID":""}],"Animated":0,"Lottie":0,"PreviewImageIDs":null,"TrayImageID":"","TrayImagePreview":""}""",
            async (client, ct) =>
            {
                var sticker = Assert.Single((await client.FetchStickerPackAsync("pack", ct)).Stickers!);
                Assert.Equal(["🙂"], sticker.Emojis!);
                Assert.Equal(new byte[] { 1 }, sticker.MediaKey);
            }));

    [Fact]
    public async Task UserOperations_InvalidInput_ThrowsBeforeSending()
    {
        using var client = CreateClient((_, _) => throw new InvalidOperationException());
        var ct = TestContext.Current.CancellationToken;
        await Assert.ThrowsAsync<ArgumentNullException>("phones", () => client.IsOnWhatsAppAsync(null!, ct));
        await Assert.ThrowsAsync<ArgumentNullException>("jids", () => client.GetUserInfoAsync(null!, ct));
        await Assert.ThrowsAsync<ArgumentException>("jid", () => client.GetProfilePictureInfoAsync(" ", cancellationToken: ct));
        await Assert.ThrowsAsync<ArgumentException>("jid", () => client.GetBusinessProfileAsync("", ct));
        await Assert.ThrowsAsync<ArgumentException>("code", () => client.ResolveContactQrLinkAsync(" ", ct));
        await Assert.ThrowsAsync<ArgumentException>("text", () => client.SetStatusMessageAsync(null, cancellationToken: ct));
        await Assert.ThrowsAsync<ArgumentOutOfRangeException>("duration", () =>
            client.SetStatusMessageAsync("x", duration: TimeSpan.FromSeconds(-1), cancellationToken: ct));
        await Assert.ThrowsAsync<ArgumentException>("chatJid", () => client.SetDisappearingTimerAsync("", TimeSpan.Zero, null, ct));
        await Assert.ThrowsAsync<ArgumentNullException>("bots", () => client.GetBotProfilesAsync(null!, ct));
        await Assert.ThrowsAsync<ArgumentException>("second", () => client.StoreLidPnMappingAsync("100@lid", " ", ct));
        await Assert.ThrowsAsync<ArgumentException>("token", () => client.GetOrderDetailsAsync("o", "", ct));
        await Assert.ThrowsAsync<ArgumentException>("packId", () => client.FetchStickerPackAsync(" ", ct));
    }

    [Fact]
    public Task SessionOperations_SendExpectedRequestsAndMapResults() => AssertBridgeCallsAsync(
        new("POST", "/v1/session/logout", null, null, (client, ct) => client.LogoutAsync(ct)),
        new("POST", "/v1/session/wait", """{"timeoutNanoseconds":5000000000}""", "true",
            async (client, ct) => Assert.True(await client.WaitForConnectionAsync(TimeSpan.FromSeconds(5), ct))),
        new BridgeCall("POST", "/v1/session/pair-phone",
            """{"phone":"+15550100","showPushNotification":true,"clientType":"1","clientDisplayName":"Chrome (Linux)"}""",
            "\"ABCD-EFGH\"", async (client, ct) => Assert.Equal("ABCD-EFGH",
                await client.PairPhoneAsync("+15550100", true, PairClientType.Chrome, "Chrome (Linux)", ct))),
        new("POST", "/v1/session/passive", """{"passive":true}""", null, (client, ct) => client.SetPassiveAsync(true, ct)),
        new("POST", "/v1/session/force-active-delivery-receipts", """{"active":true}""", null,
            (client, ct) => client.SetForceActiveDeliveryReceiptsAsync(true, ct)),
        new("POST", "/v1/session/max-parallel-retry-receipts", """{"limit":4}""", null,
            (client, ct) => client.SetMaxParallelRetryReceiptHandlingAsync(4, ct)),
        new("POST", "/v1/session/tos-notice", """{"noticeId":"n","stage":"5"}""", null,
            (client, ct) => client.AcceptTosNoticeAsync("n", "5", ct)),
        new("POST", "/v1/session/not-dirty", """{"cleanType":"groups","timestamp":"2026-11-29T10:00:00+00:00"}""", null,
            (client, ct) => client.MarkNotDirtyAsync("groups", new DateTimeOffset(2026, 11, 29, 10, 0, 0, TimeSpan.Zero), ct)),
        new("GET", "/v1/session/push-config", null, """{"Tag":"config","Attrs":{"jid":"15550100@s.whatsapp.net"},"Content":[{"Tag":"item","Attrs":null,"Content":null}]}""",
            async (client, ct) =>
            {
                var node = await client.GetServerPushNotificationConfigAsync(ct);
                Assert.Equal("config", node!.ToString());
                Assert.Equal(User, node.Attrs!["jid"].GetString());
                Assert.Equal(JsonValueKind.Array, node.Content!.Value.ValueKind);
            }),
        new("GET", "/v1/session/push-config", null, null,
            async (client, ct) => Assert.Null(await client.GetServerPushNotificationConfigAsync(ct))),
        new("POST", "/v1/session/push-config",
            """{"type":"fcm","token":"t","voipToken":null,"messageIdEncryptionKey":null,"endpoint":null,"auth":null,"p256dh":null}""",
            null, (client, ct) => client.RegisterForPushNotificationsAsync(new WhatsAppFcmPushConfig("t"), ct)),
        new("POST", "/v1/session/push-config",
            """{"type":"apns","token":"t","voipToken":"v","messageIdEncryptionKey":"AQ==","endpoint":null,"auth":null,"p256dh":null}""",
            null, (client, ct) => client.RegisterForPushNotificationsAsync(new WhatsAppApnsPushConfig("t", "v", [1]), ct)),
        new("POST", "/v1/session/push-config",
            """{"type":"web","token":null,"voipToken":null,"messageIdEncryptionKey":null,"endpoint":"https://example.invalid/push","auth":"AQ==","p256dh":"Ag=="}""",
            null, (client, ct) => client.RegisterForPushNotificationsAsync(
                new WhatsAppWebPushConfig("https://example.invalid/push", [1], [2]), ct)),
        new("POST", "/v1/session/passkey/confirm", null, null, (client, ct) => client.SendPasskeyConfirmationAsync(ct)),
        new("POST", "/v1/session/passkey/response", """{"credential":{"id":"credential","type":"public-key"}}""", null,
            (client, ct) => client.SendPasskeyResponseAsync(
                JsonDocument.Parse("""{"id":"credential","type":"public-key"}""").RootElement, ct)));

    [Fact]
    public async Task SessionOperations_InvalidInput_ThrowsBeforeSending()
    {
        using var client = CreateClient((_, _) => throw new InvalidOperationException());
        var ct = TestContext.Current.CancellationToken;
        await Assert.ThrowsAsync<ArgumentOutOfRangeException>("timeout", () =>
            client.WaitForConnectionAsync(TimeSpan.FromSeconds(-1), ct));
        await Assert.ThrowsAsync<ArgumentException>("clientDisplayName", () =>
            client.PairPhoneAsync("+15550100", false, PairClientType.Chrome, " ", ct));
        await Assert.ThrowsAsync<ArgumentOutOfRangeException>("clientType", () =>
            client.PairPhoneAsync("+15550100", false, (PairClientType)99, "Chrome (Linux)", ct));
        await Assert.ThrowsAsync<ArgumentOutOfRangeException>("limit", () => client.SetMaxParallelRetryReceiptHandlingAsync(0, ct));
        await Assert.ThrowsAsync<ArgumentException>("stage", () => client.AcceptTosNoticeAsync("n", "", ct));
        await Assert.ThrowsAsync<ArgumentException>("cleanType", () => client.MarkNotDirtyAsync(" ", DateTimeOffset.UnixEpoch, ct));
        await Assert.ThrowsAsync<ArgumentNullException>("config", () => client.RegisterForPushNotificationsAsync(null!, ct));
        await Assert.ThrowsAsync<ArgumentException>("credential", () =>
            client.SendPasskeyResponseAsync(JsonDocument.Parse("[]").RootElement, ct));
    }

    [Theory]
    [InlineData(PairClientType.Unknown, "0")]
    [InlineData(PairClientType.Edge, "2")]
    [InlineData(PairClientType.Firefox, "3")]
    [InlineData(PairClientType.InternetExplorer, "4")]
    [InlineData(PairClientType.Opera, "5")]
    [InlineData(PairClientType.Safari, "6")]
    [InlineData(PairClientType.Electron, "7")]
    [InlineData(PairClientType.Uwp, "8")]
    [InlineData(PairClientType.OtherWebClient, "9")]
    [InlineData(PairClientType.MacOS, "c")]
    [InlineData(PairClientType.Android, "e")]
    public Task PairPhone_MapsClientTypeToUpstreamCode(PairClientType clientType, string code) => AssertBridgeCallsAsync(
        new BridgeCall("POST", "/v1/session/pair-phone",
            $$"""{"phone":"+15550100","showPushNotification":false,"clientType":"{{code}}","clientDisplayName":"Chrome (Linux)"}""",
            "\"CODE\"", (client, ct) => client.PairPhoneAsync("+15550100", false, clientType, "Chrome (Linux)", ct)));
}
