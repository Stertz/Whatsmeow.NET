using System.Net;
using Whatsmeow.NET;

var endpoint = new Uri(Environment.GetEnvironmentVariable("WHATSMEOW_BRIDGE_URL")
    ?? throw new InvalidOperationException("Missing bridge URL."));
var token = Environment.GetEnvironmentVariable("WHATSMEOW_BRIDGE_TOKEN")
    ?? throw new InvalidOperationException("Missing bridge token.");

using var client = new WhatsmeowClient(endpoint, token);
var fresh = new ConnectionStatus(false, false, false);
if (await client.GetStatusAsync() != fresh || await client.DisconnectAsync() != fresh)
{
    throw new InvalidOperationException("The fresh device has an unexpected status.");
}

await RequireErrorAsync(() => client.ConnectAsync(), HttpStatusCode.Conflict);
await RequireErrorAsync(() => client.SendTextAsync("15550100@s.whatsapp.net", "test"), HttpStatusCode.Conflict);
await RequireErrorAsync(() => client.SendImageAsync("15550100@s.whatsapp.net", [137, 80, 78, 71, 13, 10, 26, 10]),
    HttpStatusCode.Conflict);
await RequireErrorAsync(() => client.SendMessageAsync("15550100@s.whatsapp.net", [10, 4, 116, 101, 115, 116]),
    HttpStatusCode.Conflict);
await RequireErrorAsync(() => client.UploadAsync([1, 2, 3], WhatsAppMediaType.Document), HttpStatusCode.Conflict);
await RequireErrorAsync(() => client.GetContactsAsync(), HttpStatusCode.Conflict);
await RequireErrorAsync(() => client.GetJoinedGroupsAsync(), HttpStatusCode.Conflict);
await RequireErrorAsync(() => client.GetGroupInfoAsync("12001@g.us"), HttpStatusCode.Conflict);
await RequireErrorAsync(() => client.GetGroupInfoAsync("15550100@s.whatsapp.net"), HttpStatusCode.BadRequest);
await RequireErrorAsync(() => client.SetGroupNameAsync("12001@g.us", "Local smoke group"), HttpStatusCode.Conflict);
await RequireErrorAsync(() => client.GetGroupInviteLinkAsync("12001@g.us"), HttpStatusCode.Conflict);
await RequireErrorAsync(() => client.GetGroupRequestParticipantsAsync("12001@g.us"), HttpStatusCode.Conflict);
await RequireErrorAsync(() => client.UpdateGroupParticipantsAsync("12001@g.us", ["15550100@s.whatsapp.net"],
    GroupParticipantAction.Promote), HttpStatusCode.Conflict);
await RequireErrorAsync(() => client.CreateGroupAsync(new WhatsAppGroupCreateOptions("Local smoke group", [])),
    HttpStatusCode.Conflict);
await RequireErrorAsync(() => client.SetGroupPhotoAsync("12001@g.us", null), HttpStatusCode.Conflict);
await RequireErrorAsync(() => client.SendPresenceAsync(PresenceState.Available), HttpStatusCode.Conflict);
await RequireErrorAsync(() => client.GetBlocklistAsync(), HttpStatusCode.Conflict);
if (string.IsNullOrEmpty(await client.GenerateMessageIdAsync()))
{
    throw new InvalidOperationException("Whatsmeow returned an empty message ID.");
}

using var unauthorized = new WhatsmeowClient(endpoint, token[0] == '0' ? new string('1', 64) : new string('0', 64));
await RequireErrorAsync(() => unauthorized.GetStatusAsync(), HttpStatusCode.Unauthorized);
await RequireErrorAsync(async () =>
{
    await using var stream = unauthorized.WatchTextMessagesAsync().GetAsyncEnumerator();
    _ = await stream.MoveNextAsync();
}, HttpStatusCode.Unauthorized);
await RequireErrorAsync(() => unauthorized.AddEventHandlerAsync((_, _) => ValueTask.CompletedTask), HttpStatusCode.Unauthorized);

static async Task RequireErrorAsync(Func<Task> operation, HttpStatusCode expected)
{
    try
    {
        await operation();
    }
    catch (HttpRequestException error) when (error.StatusCode == expected)
    {
        return;
    }

    throw new InvalidOperationException($"Expected the bridge to return HTTP {(int)expected}.");
}
