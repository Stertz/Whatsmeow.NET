using System.Net;
using System.Text;
using System.Text.Json;

namespace Whatsmeow.NET.Tests;

public sealed partial class WhatsmeowClientTests
{
    private const string ConnectedStatusJson = """{"isPaired":false,"isConnected":true,"isLoggedIn":false}""";

    [Fact]
    public async Task ConnectDevice_PostsToConnectionOpen()
    {
        using var client = CreateClient((request, _) =>
        {
            Assert.Equal(HttpMethod.Post, request.Method);
            Assert.Equal("/v1/connection/open", request.RequestUri!.AbsolutePath);
            return Task.FromResult(Json(ConnectedStatusJson));
        });

        var status = await client.ConnectDeviceAsync(TestContext.Current.CancellationToken);

        Assert.Equal(new ConnectionStatus(false, true, false), status);
    }

    [Fact]
    public async Task ConnectContext_ReturnsStatusAndClosesTheLeaseOnDispose()
    {
        var body = new HeldStream(ConnectedStatusJson + "\n");
        using var client = CreateClient((request, _) =>
        {
            Assert.Equal(HttpMethod.Post, request.Method);
            Assert.Equal("/v1/connection/open-context", request.RequestUri!.AbsolutePath);
            return Task.FromResult(Stream(body));
        });

        var connection = await client.ConnectContextAsync(TestContext.Current.CancellationToken);

        Assert.Equal(new ConnectionStatus(false, true, false), connection.Status);
        Assert.False(body.IsDisposed);
        connection.Dispose();
        Assert.True(body.IsDisposed);
    }

    [Fact]
    public async Task ConnectContext_CancellationClosesTheLease()
    {
        var body = new HeldStream(ConnectedStatusJson + "\n");
        using var cancellation = CancellationTokenSource.CreateLinkedTokenSource(TestContext.Current.CancellationToken);
        using var client = CreateClient((_, _) => Task.FromResult(Stream(body)));
        using var connection = await client.ConnectContextAsync(cancellation.Token);

        await cancellation.CancelAsync();

        Assert.True(body.IsDisposed);
    }

    [Theory]
    [InlineData("")]
    [InlineData("null\n")]
    public async Task ConnectContext_MissingStatus_ThrowsAndReleasesResponse(string payload)
    {
        var body = new HeldStream(payload, endAfterPayload: true);
        using var client = CreateClient((_, _) => Task.FromResult(Stream(body)));

        await Assert.ThrowsAsync<EndOfStreamException>(() => client.ConnectContextAsync(TestContext.Current.CancellationToken));

        Assert.True(body.IsDisposed);
    }

    [Fact]
    public async Task StreamingOperation_BridgeRejection_PreservesStatusCode()
    {
        using var client = CreateClient((_, _) => Task.FromResult(new HttpResponseMessage(HttpStatusCode.Conflict)));

        var failure = await Assert.ThrowsAsync<HttpRequestException>(() =>
            client.ConnectContextAsync(TestContext.Current.CancellationToken));

        Assert.Equal(HttpStatusCode.Conflict, failure.StatusCode);
    }

    [Fact]
    public async Task QrChannel_StreamsAllItemsWithPasskeyDetails()
    {
        using var client = CreateClient((request, _) =>
        {
            Assert.Equal(HttpMethod.Get, request.Method);
            Assert.Equal("/v1/pair/qr", request.RequestUri!.AbsolutePath);
            return Task.FromResult(Json("""
                {"event":"code","code":"test-qr","expiresInSeconds":1,"timeoutNanoseconds":1500000000,"isTerminal":false}
                {"event":"passkey-request","isTerminal":false,"passkeyRequest":{"PublicKey":{"rpId":"example.invalid"}}}
                {"event":"passkey-confirmation","isTerminal":false,"passkeyConfirmation":{"Code":"123"}}
                {"event":"error","error":"pairing failed","isTerminal":true}
                """, "application/x-ndjson"));
        });
        var ct = TestContext.Current.CancellationToken;
        using var channel = await client.GetQrChannelAsync(ct);

        var items = new List<PairingUpdate>();
        await foreach (var item in channel.ReadAllAsync(ct))
        {
            items.Add(item);
        }

        Assert.Equal(4, items.Count);
        Assert.Equal(1_500_000_000, items[0].TimeoutNanoseconds);
        Assert.Equal("example.invalid", items[1].PasskeyRequest!.Value.GetProperty("PublicKey").GetProperty("rpId").GetString());
        Assert.Equal("123", items[2].PasskeyConfirmation!.Value.GetProperty("Code").GetString());
        Assert.Equal("pairing failed", items[3].Error);
        Assert.True(items[3].IsTerminal);
    }

    [Fact]
    public async Task WhatsAppStream_SecondRead_Throws()
    {
        using var client = CreateClient((_, _) => Task.FromResult(Json("")));
        var ct = TestContext.Current.CancellationToken;
        using var channel = await client.GetQrChannelAsync(ct);
        await foreach (var _ in channel.ReadAllAsync(ct))
        {
        }

        await Assert.ThrowsAsync<InvalidOperationException>(async () =>
        {
            await foreach (var _ in channel.ReadAllAsync(ct))
            {
            }
        });
    }

    [Fact]
    public async Task WhatsAppStream_NullItem_Throws()
    {
        using var client = CreateClient((_, _) => Task.FromResult(Json("null")));
        var ct = TestContext.Current.CancellationToken;
        using var channel = await client.GetQrChannelAsync(ct);

        await Assert.ThrowsAsync<JsonException>(async () =>
        {
            await foreach (var _ in channel.ReadAllAsync(ct))
            {
            }
        });
    }

    [Fact]
    public async Task AddEventHandler_DispatchesEventsAndReportsUnexpectedEnd()
    {
        using var client = CreateClient((request, _) =>
        {
            Assert.Equal(HttpMethod.Get, request.Method);
            Assert.Equal("/v1/events/handlers?ack=false", request.RequestUri!.PathAndQuery);
            return Task.FromResult(Json("""
                {"handlerId":7}
                {"sequence":1,"type":"Connected","data":{}}
                {"sequence":2,"type":"Unsupported","encodingError":"unsupported event map key type float64"}
                """, "application/x-ndjson"));
        });
        var received = new List<WhatsAppEvent>();

        using var registration = await client.AddEventHandlerAsync((item, _) =>
        {
            received.Add(item);
            return ValueTask.CompletedTask;
        }, TestContext.Current.CancellationToken);

        Assert.Equal(7u, registration.Id);
        await Assert.ThrowsAsync<EndOfStreamException>(() => registration.Completion);
        Assert.Collection(received,
            item =>
            {
                Assert.Equal("Connected", item.ToString());
                Assert.Equal(JsonValueKind.Object, item.Data!.Value.ValueKind);
            },
            item =>
            {
                Assert.Null(item.Data);
                Assert.Equal("unsupported event map key type float64", item.EncodingError);
            });
    }

    [Theory]
    [InlineData("")]
    [InlineData("{\"sequence\":1,\"type\":\"Connected\"}\n")]
    public async Task AddEventHandler_MissingHandlerId_ThrowsAndReleasesResponse(string payload)
    {
        var body = new HeldStream(payload, endAfterPayload: true);
        using var client = CreateClient((_, _) => Task.FromResult(Stream(body)));

        await Assert.ThrowsAsync<EndOfStreamException>(() =>
            client.AddEventHandlerAsync((_, _) => ValueTask.CompletedTask, TestContext.Current.CancellationToken));

        Assert.True(body.IsDisposed);
    }

    [Fact]
    public async Task AddEventHandler_DisposeStopsTheSubscription()
    {
        var body = new HeldStream("{\"handlerId\":1}\n{\"sequence\":1,\"type\":\"Connected\",\"data\":{}}\n");
        using var client = CreateClient((_, _) => Task.FromResult(Stream(body)));
        var first = new TaskCompletionSource(TaskCreationOptions.RunContinuationsAsynchronously);
        var registration = await client.AddEventHandlerAsync((_, _) =>
        {
            first.TrySetResult();
            return ValueTask.CompletedTask;
        }, TestContext.Current.CancellationToken);
        await first.Task.WaitAsync(TestContext.Current.CancellationToken);

        registration.Dispose();
        registration.Dispose();

        await registration.Completion.WaitAsync(TestContext.Current.CancellationToken);
        Assert.True(body.IsDisposed);
    }

    [Fact]
    public async Task AddEventHandler_HandlerFailure_FaultsCompletion()
    {
        using var client = CreateClient((_, _) => Task.FromResult(Json("""
            {"handlerId":1}
            {"sequence":1,"type":"Connected","data":{}}
            """)));

        using var registration = await client.AddEventHandlerAsync(
            (_, _) => throw new InvalidOperationException("handler failed"), TestContext.Current.CancellationToken);

        var failure = await Assert.ThrowsAsync<InvalidOperationException>(() => registration.Completion);
        Assert.Equal("handler failed", failure.Message);
    }

    [Fact]
    public async Task AddEventHandlerWithSuccessStatus_ReportsEachResult()
    {
        var results = new List<string>();
        using var client = CreateClient(async (request, ct) =>
        {
            if (request.Method == HttpMethod.Get)
            {
                Assert.Equal("/v1/events/handlers?ack=true", request.RequestUri!.PathAndQuery);
                return Json("""
                    {"handlerId":3}
                    {"sequence":1,"type":"Message","data":{}}
                    {"sequence":2,"type":"Receipt","data":{}}
                    {"sequence":3,"type":"Failure","data":{}}
                    """, "application/x-ndjson");
            }

            Assert.Equal("/v1/events/handlers/result", request.RequestUri!.AbsolutePath);
            results.Add(await request.Content!.ReadAsStringAsync(ct));
            return new HttpResponseMessage(HttpStatusCode.NoContent);
        });

        using var registration = await client.AddEventHandlerWithSuccessStatusAsync((item, _) => item.Type == "Failure"
            ? throw new InvalidOperationException("handler failed")
            : ValueTask.FromResult(item.Type == "Message"), TestContext.Current.CancellationToken);

        await Assert.ThrowsAsync<InvalidOperationException>(() => registration.Completion);
        Assert.Equal([
            """{"handlerId":3,"sequence":1,"success":true}""",
            """{"handlerId":3,"sequence":2,"success":false}""",
            """{"handlerId":3,"sequence":3,"success":false}"""
        ], results);
    }

    [Fact]
    public Task RemoveEventHandlers_SendExpectedRequests() => AssertBridgeCallsAsync(
        new("POST", "/v1/events/handlers/remove", """{"handlerId":7}""", "true",
            async (client, ct) => Assert.True(await client.RemoveEventHandlerAsync(7, ct))),
        new("POST", "/v1/events/handlers/remove-all", null, null, (client, ct) => client.RemoveEventHandlersAsync(ct)));

    [Fact]
    public async Task AddEventHandler_NullHandler_ThrowsBeforeSending()
    {
        using var client = CreateClient((_, _) => throw new InvalidOperationException());
        await Assert.ThrowsAsync<ArgumentNullException>("handler", () =>
            client.AddEventHandlerAsync(null!, TestContext.Current.CancellationToken));
        await Assert.ThrowsAsync<ArgumentNullException>("handler", () =>
            client.AddEventHandlerWithSuccessStatusAsync(null!, TestContext.Current.CancellationToken));
    }

    [Fact]
    public async Task SendMessage_EncodesProtobufAndOptionsAndMapsResult()
    {
        byte[] message = [10, 5, 72, 101, 108, 108, 111];
        byte[] node = [0, 248, 1, 4];
        using var client = CreateClient(async (request, ct) =>
        {
            Assert.Equal(HttpMethod.Post, request.Method);
            Assert.Equal("/v1/messages/raw", request.RequestUri!.AbsolutePath);
            using var data = JsonDocument.Parse(await request.Content!.ReadAsStringAsync(ct));
            var root = data.RootElement;
            Assert.Equal("15550100@s.whatsapp.net", root.GetProperty("recipient").GetString());
            Assert.Equal(message, root.GetProperty("message").GetBytesFromBase64());
            var options = root.GetProperty("options");
            Assert.Equal("custom-id", options.GetProperty("id").GetString());
            Assert.True(options.GetProperty("peer").GetBoolean());
            Assert.Equal(3_000_000_000, options.GetProperty("timeoutNanoseconds").GetInt64());
            Assert.Equal("target", options.GetProperty("meta").GetProperty("targetId").GetString());
            Assert.Equal(node, options.GetProperty("additionalNodes")[0].GetBytesFromBase64());
            return Json("""
                {"id":"raw-id","timestamp":"2026-11-29T10:00:00Z","serverId":42,"sender":"15550101@s.whatsapp.net",
                 "chat":"15550100@s.whatsapp.net","timings":{"LIDFetch":1,"Queue":2,"Marshal":3,"GetParticipants":4,
                 "GetDevices":5,"GroupEncrypt":6,"PeerEncrypt":7,"Send":8,"Resp":9,"Retry":10}}
                """);
        });
        var sendOptions = new MessageSendOptions
        {
            Id = "custom-id",
            Peer = true,
            TimeoutNanoseconds = 3_000_000_000,
            Meta = new MessageSendMetadata { TargetId = "target" },
            AdditionalNodes = [node]
        };

        var result = await client.SendMessageAsync("15550100@s.whatsapp.net", message, sendOptions,
            TestContext.Current.CancellationToken);

        Assert.Equal(new MessageSendResult("raw-id", new DateTimeOffset(2026, 11, 29, 10, 0, 0, TimeSpan.Zero), 42,
            "15550101@s.whatsapp.net", "15550100@s.whatsapp.net", new MessageSendTimings(1, 2, 3, 4, 5, 6, 7, 8, 9, 10)), result);
    }

    [Fact]
    public async Task SendMessage_InvalidInput_ThrowsBeforeSending()
    {
        using var client = CreateClient((_, _) => throw new InvalidOperationException());
        var ct = TestContext.Current.CancellationToken;
        await Assert.ThrowsAsync<ArgumentException>("recipient", () => client.SendMessageAsync(" ", [], cancellationToken: ct));
        await Assert.ThrowsAsync<ArgumentNullException>("protobufMessage", () =>
            client.SendMessageAsync("15550100@s.whatsapp.net", null!, cancellationToken: ct));
    }

    [Fact]
    public async Task Upload_SendsBinaryBodyAndMapsUploadResult()
    {
        byte[] payload = [1, 2, 3];
        using var client = CreateClient(async (request, ct) =>
        {
            Assert.Equal(HttpMethod.Post, request.Method);
            Assert.Equal("/v1/media/upload?type=WhatsApp%20Document%20Keys", request.RequestUri!.PathAndQuery);
            Assert.Equal(payload, await request.Content!.ReadAsByteArrayAsync(ct));
            return Json("""
                {"url":"https://example.invalid/media","directPath":"/media","handle":"handle","objectId":"object",
                 "mediaKey":"AQ==","fileEncSha256":"Ag==","fileSha256":"Aw==","fileLength":3,"streamingSidecar":null}
                """);
        });

        var result = await client.UploadAsync(payload, WhatsAppMediaType.Document, TestContext.Current.CancellationToken);

        Assert.Equal("https://example.invalid/media", result.Url);
        Assert.Equal("/media", result.DirectPath);
        Assert.Equal("handle", result.Handle);
        Assert.Equal("object", result.ObjectId);
        Assert.Equal(new byte[] { 1 }, result.MediaKey);
        Assert.Equal(new byte[] { 2 }, result.FileEncSha256);
        Assert.Equal(new byte[] { 3 }, result.FileSha256);
        Assert.Equal(3UL, result.FileLength);
        Assert.Null(result.StreamingSidecar);
        Assert.Equal(nameof(UploadedMedia), result.ToString());
    }

    [Fact]
    public async Task Upload_InvalidInput_ThrowsBeforeSending()
    {
        using var client = CreateClient((_, _) => throw new InvalidOperationException());
        var ct = TestContext.Current.CancellationToken;
        await Assert.ThrowsAsync<ArgumentNullException>("plaintext", () => client.UploadAsync(null!, WhatsAppMediaType.Image, ct));
        await Assert.ThrowsAsync<ArgumentException>("mediaType", () => client.UploadAsync([], " ", ct));
    }

    private static HttpResponseMessage Stream(Stream body)
    {
        var content = new StreamContent(body);
        content.Headers.ContentType = new("application/x-ndjson");
        return new HttpResponseMessage(HttpStatusCode.OK) { Content = content };
    }

    /// <summary>Returns a payload and then waits like an open bridge stream until it is cancelled or disposed.</summary>
    private sealed class HeldStream(string payload, bool endAfterPayload = false) : Stream
    {
        private readonly MemoryStream _payload = new(Encoding.UTF8.GetBytes(payload));
        private readonly TaskCompletionSource _disposed = new(TaskCreationOptions.RunContinuationsAsynchronously);

        public bool IsDisposed => _disposed.Task.IsCompleted;
        public override bool CanRead => true;
        public override bool CanSeek => false;
        public override bool CanWrite => false;
        public override long Length => throw new NotSupportedException();
        public override long Position { get => throw new NotSupportedException(); set => throw new NotSupportedException(); }

        public override async ValueTask<int> ReadAsync(Memory<byte> buffer, CancellationToken cancellationToken = default)
        {
            ObjectDisposedException.ThrowIf(IsDisposed, this);
            var read = _payload.Read(buffer.Span);
            if (read != 0 || endAfterPayload)
            {
                return read;
            }

            await _disposed.Task.WaitAsync(cancellationToken).ConfigureAwait(false);
            throw new ObjectDisposedException(nameof(HeldStream));
        }

        public override Task<int> ReadAsync(byte[] buffer, int offset, int count, CancellationToken cancellationToken) =>
            ReadAsync(buffer.AsMemory(offset, count), cancellationToken).AsTask();

        public override int Read(byte[] buffer, int offset, int count) => throw new NotSupportedException();
        public override void Flush() { }
        public override long Seek(long offset, SeekOrigin origin) => throw new NotSupportedException();
        public override void SetLength(long value) => throw new NotSupportedException();
        public override void Write(byte[] buffer, int offset, int count) => throw new NotSupportedException();

        protected override void Dispose(bool disposing)
        {
            _disposed.TrySetResult();
            base.Dispose(disposing);
        }
    }
}
