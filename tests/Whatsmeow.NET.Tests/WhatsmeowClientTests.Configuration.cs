namespace Whatsmeow.NET.Tests;

public sealed partial class WhatsmeowClientTests
{
    private const string NoProxyOptions = """{"noWebsocket":false,"onlyLogin":false,"noMedia":false}""";

    [Fact]
    public Task Configuration_SendExpectedRequests() => AssertBridgeCallsAsync(
        new("POST", "/v1/app-state/fetch", """{"name":"regular_high","fullSync":true,"onlyIfNotSynced":false}""", null,
            (client, ct) => client.FetchAppStateAsync("regular_high", true, cancellationToken: ct)),
        new("POST", "/v1/app-state/send",
            """{"timestamp":null,"type":"regular_high","mutations":[{"index":["mute","12001@g.us"],"version":2,"value":"AQ=="}]}""",
            null, (client, ct) => client.SendAppStateAsync("regular_high", [new(["mute", Group], 2, [1])], cancellationToken: ct)),
        new("POST", "/v1/messages/fb",
            """{"recipient":"15550100@s.whatsapp.net","message":{"protobufType":"WAConsumerApplication.ConsumerApplication","protobuf":"AQ=="},"metadata":null,"options":null}""",
            SendResultJson, async (client, ct) => Assert.Equal("sent", (await client.SendFbMessageAsync(User,
                new WhatsAppProtobuf("WAConsumerApplication.ConsumerApplication", [1]), cancellationToken: ct)).Id)),
        new("POST", "/v1/client/proxy",
            """{"url":"http://127.0.0.1:3128","fromEnvironment":false,"options":{"noWebsocket":true,"onlyLogin":true,"noMedia":true}}""",
            null, (client, ct) => client.SetProxyAsync("http://127.0.0.1:3128",
                new WhatsAppProxyOptions { NoWebsocket = true, OnlyLogin = true, NoMedia = true }, ct)),
        new("POST", "/v1/client/proxy", "{\"url\":\"\",\"fromEnvironment\":false,\"options\":" + NoProxyOptions + "}", null,
            (client, ct) => client.SetProxyAsync(null, cancellationToken: ct)),
        new("POST", "/v1/client/proxy", "{\"url\":\"\",\"fromEnvironment\":true,\"options\":" + NoProxyOptions + "}", null,
            (client, ct) => client.SetProxyFromEnvironmentAsync(cancellationToken: ct)),
        new("POST", "/v1/client/proxy-address", "{\"address\":\"socks5://127.0.0.1:1080\",\"options\":" + NoProxyOptions + "}", null,
            (client, ct) => client.SetProxyAddressAsync("socks5://127.0.0.1:1080", cancellationToken: ct)),
        new("POST", "/v1/client/socks-proxy",
            "{\"address\":\"127.0.0.1:1080\",\"username\":\"user\",\"password\":\"secret\",\"options\":" + NoProxyOptions + "}", null,
            (client, ct) => client.SetSocksProxyAsync("127.0.0.1:1080", "user", "secret", cancellationToken: ct)),
        new("POST", "/v1/client/http/media",
            """{"timeoutNanoseconds":30000000000,"proxyUrl":"https://127.0.0.1:8443","disableProxy":false,"disableKeepAlives":true,"maxIdleConnsPerHost":4,"idleConnTimeoutNanoseconds":60000000000}""",
            null, (client, ct) => client.SetMediaHttpClientAsync(new WhatsAppHttpClientOptions
            {
                Timeout = TimeSpan.FromSeconds(30),
                ProxyUrl = "https://127.0.0.1:8443",
                DisableKeepAlives = true,
                MaxIdleConnectionsPerHost = 4,
                IdleConnectionTimeout = TimeSpan.FromMinutes(1)
            }, ct)),
        new("POST", "/v1/client/http/websocket",
            """{"timeoutNanoseconds":0,"proxyUrl":"","disableProxy":true,"disableKeepAlives":false,"maxIdleConnsPerHost":0,"idleConnTimeoutNanoseconds":0}""",
            null, (client, ct) => client.SetWebsocketHttpClientAsync(new WhatsAppHttpClientOptions { DisableProxy = true }, ct)),
        new("POST", "/v1/client/http/pre-login",
            """{"timeoutNanoseconds":0,"proxyUrl":"","disableProxy":false,"disableKeepAlives":false,"maxIdleConnsPerHost":0,"idleConnTimeoutNanoseconds":0}""",
            null, (client, ct) => client.SetPreLoginHttpClientAsync(new WhatsAppHttpClientOptions(), ct)));

    [Fact]
    public async Task Configuration_InvalidInput_ThrowsBeforeSending()
    {
        using var client = CreateClient((_, _) => throw new InvalidOperationException());
        var ct = TestContext.Current.CancellationToken;
        await Assert.ThrowsAsync<ArgumentException>("name", () => client.FetchAppStateAsync(" ", cancellationToken: ct));
        await Assert.ThrowsAsync<ArgumentOutOfRangeException>("mutations", () => client.SendAppStateAsync("regular", [], cancellationToken: ct));
        await Assert.ThrowsAsync<ArgumentNullException>("message", () => client.SendFbMessageAsync(User, null!, cancellationToken: ct));
        await Assert.ThrowsAsync<ArgumentException>("recipient", () =>
            client.SendFbMessageAsync("", new WhatsAppProtobuf("x", []), cancellationToken: ct));
        await Assert.ThrowsAsync<ArgumentException>("address", () => client.SetProxyAddressAsync("", cancellationToken: ct));
        await Assert.ThrowsAsync<ArgumentException>("address", () => client.SetSocksProxyAsync(" ", cancellationToken: ct));
        await Assert.ThrowsAsync<ArgumentNullException>("options", () => client.SetMediaHttpClientAsync(null!, ct));
        await Assert.ThrowsAsync<ArgumentOutOfRangeException>("options", () =>
            client.SetMediaHttpClientAsync(new WhatsAppHttpClientOptions { Timeout = TimeSpan.FromSeconds(-1) }, ct));
        await Assert.ThrowsAsync<ArgumentOutOfRangeException>("options", () =>
            client.SetMediaHttpClientAsync(new WhatsAppHttpClientOptions { IdleConnectionTimeout = TimeSpan.FromSeconds(-1) }, ct));
        await Assert.ThrowsAsync<ArgumentOutOfRangeException>("options", () =>
            client.SetMediaHttpClientAsync(new WhatsAppHttpClientOptions { MaxIdleConnectionsPerHost = -1 }, ct));
    }
}
