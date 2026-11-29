using Whatsmeow.NET;

using var stopping = new CancellationTokenSource();
Console.CancelKeyPress += (_, e) =>
{
    e.Cancel = true;
    stopping.Cancel();
};

var token = Environment.GetEnvironmentVariable("WHATSMEOW_BRIDGE_TOKEN");
if (token is null || args.Length > 1 || (args.Length == 1 && args[0] != "pair"))
{
    Console.Error.WriteLine("Set WHATSMEOW_BRIDGE_TOKEN and run with an optional 'pair' argument.");
    return 2;
}

var origin = Environment.GetEnvironmentVariable("WHATSMEOW_BRIDGE_URL") ?? "http://127.0.0.1:8765";
using var client = new WhatsmeowClient(new Uri(origin), token);
if (args.Length == 0)
{
    var status = await client.GetStatusAsync(stopping.Token);
    Console.WriteLine($"Paired={status.IsPaired} Connected={status.IsConnected} LoggedIn={status.IsLoggedIn}");
    return 0;
}

await foreach (var update in client.PairWithQrAsync(stopping.Token))
{
    if (update.Code is { } code)
    {
        Console.WriteLine($"Render this value as a QR code locally and scan it from Linked devices (expires in {update.ExpiresInSeconds}s).");
        Console.WriteLine(code);
        continue;
    }

    Console.WriteLine(update.Event);
    if (update.IsTerminal)
    {
        return update.Event == "success" ? 0 : 1;
    }
}

return 1;
