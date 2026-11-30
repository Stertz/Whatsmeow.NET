using System.Text.Json;

namespace Whatsmeow.NET;

public sealed partial class WhatsmeowClient
{
    /// <summary>Opens the device connection, including for an unpaired device.</summary>
    public Task<ConnectionStatus> ConnectDeviceAsync(CancellationToken cancellationToken = default) =>
        ReadAsync(HttpMethod.Post, "v1/connection/open", null, WireJson.Default.ConnectionStatus,
            cancellationToken, useDefaultTimeout: false);

    /// <summary>Opens a connection whose Go context stays active until the token is cancelled or the lease is disposed.</summary>
    public async Task<WhatsAppConnection> ConnectContextAsync(CancellationToken cancellationToken = default)
    {
        var response = await OpenStreamResponseAsync(HttpMethod.Post, "v1/connection/open-context", cancellationToken,
            useDefaultTimeout: false).ConfigureAwait(false);
        try
        {
            var stream = await response.Content.ReadAsStreamAsync(cancellationToken).ConfigureAwait(false);
            using var reader = new StreamReader(stream, leaveOpen: true);
            var line = await reader.ReadLineAsync(cancellationToken).ConfigureAwait(false);
            var status = line is null ? null : JsonSerializer.Deserialize(line, WireJson.Default.ConnectionStatus);
            return new WhatsAppConnection(status ?? throw new EndOfStreamException("The bridge sent no connection status."),
                response, cancellationToken);
        }
        catch
        {
            response.Dispose();
            throw;
        }
    }

    /// <summary>Opens a QR subscription. Open the channel before connecting the unpaired device.</summary>
    public async Task<WhatsAppStream<PairingUpdate>> GetQrChannelAsync(CancellationToken cancellationToken = default)
    {
        var response = await OpenStreamResponseAsync(HttpMethod.Get, "v1/pair/qr", cancellationToken).ConfigureAwait(false);
        return new WhatsAppStream<PairingUpdate>(response, WireJson.Default.PairingUpdate);
    }
}

/// <summary>Owns the upstream context for a connected device.</summary>
public sealed class WhatsAppConnection : IDisposable
{
    private readonly HttpResponseMessage _response;
    private readonly CancellationTokenRegistration _registration;

    internal WhatsAppConnection(ConnectionStatus status, HttpResponseMessage response, CancellationToken cancellationToken)
    {
        Status = status;
        _response = response;
        _registration = cancellationToken.UnsafeRegister(static state => ((HttpResponseMessage)state!).Dispose(), response);
    }

    public ConnectionStatus Status { get; }

    public void Dispose()
    {
        _registration.Dispose();
        _response.Dispose();
    }
}
