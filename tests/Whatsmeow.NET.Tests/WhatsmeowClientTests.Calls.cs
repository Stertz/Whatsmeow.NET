using System.Net;
using System.Text;
using System.Text.Json.Nodes;

namespace Whatsmeow.NET.Tests;

public sealed partial class WhatsmeowClientTests
{
    /// <summary>One public client call, the request the bridge must receive, and the bridge response.</summary>
    private sealed record BridgeCall(string Method, string PathAndQuery, string? Body, string? Response,
        Func<WhatsmeowClient, CancellationToken, Task> Invoke);

    private static async Task AssertBridgeCallsAsync(params BridgeCall[] calls)
    {
        foreach (var call in calls)
        {
            using var client = CreateClient(async (request, ct) =>
            {
                Assert.Equal(call.Method, request.Method.Method);
                Assert.Equal(call.PathAndQuery, request.RequestUri!.PathAndQuery);
                if (call.Body is null)
                {
                    Assert.Null(request.Content);
                }
                else
                {
                    var actual = JsonNode.Parse(await request.Content!.ReadAsStringAsync(ct));
                    Assert.True(JsonNode.DeepEquals(JsonNode.Parse(call.Body), actual),
                        $"{call.PathAndQuery} sent {actual?.ToJsonString()}");
                }

                return call.Response is null
                    ? new HttpResponseMessage(HttpStatusCode.NoContent)
                    : new HttpResponseMessage(HttpStatusCode.OK)
                    {
                        Content = new StringContent(call.Response, Encoding.UTF8, "application/json")
                    };
            });

            await call.Invoke(client, TestContext.Current.CancellationToken);
        }
    }
}
