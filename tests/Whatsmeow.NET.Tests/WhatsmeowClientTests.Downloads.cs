using System.Text;

namespace Whatsmeow.NET.Tests;

public sealed partial class WhatsmeowClientTests
{
    private static readonly byte[] Media = Encoding.UTF8.GetBytes("media");
    private static readonly WhatsAppProtobuf ImageMessage = new("WAWebProtobufsE2E.ImageMessage", [1]);
    private const string ImageJson = """{"protobufType":"WAWebProtobufsE2E.ImageMessage","protobuf":"AQ=="}""";
    private const string PathJson = """
        {"directPath":"/p","encFileHash":"AQ==","fileHash":"Ag==","mediaKey":"Aw==","mediaType":"WhatsApp Image Keys","mmsType":"image","allowNoHash":true}
        """;

    [Fact]
    public Task Downloads_SendExpectedRequestsAndReturnBytes()
    {
        async Task ToStream(Func<Stream, Task> download)
        {
            using var destination = new MemoryStream();
            await download(destination);
            Assert.Equal(Media, destination.ToArray());
        }

        return AssertBridgeCallsAsync(
            new("POST", "/v1/media/download", ImageJson, "media",
                async (client, ct) => Assert.Equal(Media, await client.DownloadAsync(ImageMessage, ct))),
            new("POST", "/v1/media/download-to-file", ImageJson, "media",
                (client, ct) => ToStream(stream => client.DownloadToFileAsync(ImageMessage, stream, ct))),
            new("POST", "/v1/media/download-any", """{"message":"AQ=="}""", "media",
                async (client, ct) => Assert.Equal(Media, await client.DownloadAnyAsync([1], ct))),
            new("POST", "/v1/media/download-thumbnail", ImageJson, "media",
                async (client, ct) => Assert.Equal(Media, await client.DownloadThumbnailAsync(ImageMessage, ct))),
            new("POST", "/v1/media/download-fb", """{"transport":"AQ==","mediaType":"WhatsApp Image Keys"}""", "media",
                async (client, ct) => Assert.Equal(Media, await client.DownloadFbAsync([1], WhatsAppMediaType.Image, ct))),
            new("POST", "/v1/media/download-fb-to-file", """{"transport":"AQ==","mediaType":"WhatsApp Image Keys"}""", "media",
                (client, ct) => ToStream(stream => client.DownloadFbToFileAsync([1], WhatsAppMediaType.Image, stream, ct))),
            new("POST", "/v1/media/download-path", PathJson, "media",
                async (client, ct) => Assert.Equal(Media, await client.DownloadMediaWithPathAsync("/p", [1], [2], [3],
                    WhatsAppMediaType.Image, "image", true, ct))),
            new("POST", "/v1/media/download-path-to-file", PathJson, "media",
                (client, ct) => ToStream(stream => client.DownloadMediaWithPathToFileAsync("/p", [1], [2], [3],
                    WhatsAppMediaType.Image, "image", stream, true, ct))),
            new("POST", "/v1/media/download-only-path", """{"directPath":"/o"}""", "media",
                async (client, ct) => Assert.Equal(Media, await client.DownloadMediaWithOnlyPathAsync("/o", ct))),
            new("POST", "/v1/media/download-only-path-to-file", """{"directPath":"/o"}""", "media",
                (client, ct) => ToStream(stream => client.DownloadMediaWithOnlyPathToFileAsync("/o", stream, ct))),
            new("POST", "/v1/media/history-sync", """{"notification":"AQ==","synchronousStorage":true}""", "media",
                async (client, ct) =>
                {
                    var history = await client.DownloadHistorySyncAsync([1], true, ct);
                    Assert.Equal("WAWebProtobufsHistorySync.HistorySync", history.ProtobufType);
                    Assert.Equal(Media, history.Protobuf);
                }),
            new("POST", "/v1/media/delete", """{"mediaType":"WhatsApp History Keys","directPath":"/h","encFileHash":null,"encHandle":""}""",
                null, (client, ct) => client.DeleteMediaAsync(WhatsAppMediaType.History, "/h", null, null, ct)));
    }

    [Fact]
    public async Task UploadReader_StreamsTheBody()
    {
        using var client = CreateClient(async (request, ct) =>
        {
            Assert.Equal("/v1/media/upload-stream?type=WhatsApp%20Document%20Keys", request.RequestUri!.PathAndQuery);
            Assert.Equal(Media, await request.Content!.ReadAsByteArrayAsync(ct));
            return Json("""{"url":"","directPath":"","handle":"reader","objectId":"","fileLength":5}""");
        });

        var uploaded = await client.UploadReaderAsync(new MemoryStream(Media), WhatsAppMediaType.Document,
            TestContext.Current.CancellationToken);

        Assert.Equal("reader", uploaded.Handle);
    }

    [Theory]
    [InlineData(System.Net.HttpStatusCode.Gone)]
    [InlineData(System.Net.HttpStatusCode.UnprocessableEntity)]
    public async Task Download_BridgeRejection_PreservesStatusCode(System.Net.HttpStatusCode status)
    {
        using var client = CreateClient((_, _) => Task.FromResult(new HttpResponseMessage(status)));

        var failure = await Assert.ThrowsAsync<HttpRequestException>(() =>
            client.DownloadAnyAsync([1], TestContext.Current.CancellationToken));

        Assert.Equal(status, failure.StatusCode);
    }

    [Fact]
    public async Task Downloads_InvalidInput_ThrowsBeforeSending()
    {
        using var client = CreateClient((_, _) => throw new InvalidOperationException());
        var ct = TestContext.Current.CancellationToken;
        await Assert.ThrowsAsync<ArgumentNullException>("message", () => client.DownloadAsync(null!, ct));
        await Assert.ThrowsAsync<ArgumentNullException>("destination", () => client.DownloadToFileAsync(ImageMessage, null!, ct));
        await Assert.ThrowsAsync<ArgumentNullException>("message", () => client.DownloadAnyAsync(null!, ct));
        await Assert.ThrowsAsync<ArgumentNullException>("transport", () => client.DownloadFbAsync(null!, WhatsAppMediaType.Image, ct));
        await Assert.ThrowsAsync<ArgumentException>("mediaType", () => client.DownloadFbAsync([], " ", ct));
        await Assert.ThrowsAsync<ArgumentNullException>("mediaKey", () =>
            client.DownloadMediaWithPathAsync("/p", null, null, null!, WhatsAppMediaType.Image, "image", cancellationToken: ct));
        await Assert.ThrowsAsync<ArgumentNullException>("mmsType", () =>
            client.DownloadMediaWithPathAsync("/p", null, null, [], WhatsAppMediaType.Image, null!, cancellationToken: ct));
        await Assert.ThrowsAsync<ArgumentException>("directPath", () => client.DownloadMediaWithOnlyPathAsync("", ct));
        await Assert.ThrowsAsync<ArgumentNullException>("notification", () => client.DownloadHistorySyncAsync(null!, false, ct));
        await Assert.ThrowsAsync<ArgumentException>("directPath", () => client.DeleteMediaAsync(WhatsAppMediaType.History, " ", null, null, ct));
        await Assert.ThrowsAsync<ArgumentNullException>("plaintext", () => client.UploadReaderAsync(null!, WhatsAppMediaType.Image, ct));
    }
}
