using System.Text.Json;

namespace Whatsmeow.NET;

public sealed partial class WhatsmeowClient
{
    /// <summary>Unlinks this device from the account, deletes the stored session, and loads a fresh unpaired device.</summary>
    public Task LogoutAsync(CancellationToken cancellationToken = default) =>
        ExecuteAsync(HttpMethod.Post, "v1/session/logout", null, cancellationToken);

    /// <summary>Waits until the device is connected and logged in. Returns false when the timeout ends first.</summary>
    public Task<bool> WaitForConnectionAsync(TimeSpan timeout, CancellationToken cancellationToken = default)
    {
        ArgumentOutOfRangeException.ThrowIfLessThan(timeout, TimeSpan.Zero);
        return ReadValueAsync(HttpMethod.Post, "v1/session/wait",
            Body(new WaitRequest(ToNanoseconds(timeout)), WireJson.Default.WaitRequest), WireJson.Default.Boolean,
            cancellationToken, useDefaultTimeout: false);
    }

    /// <summary>Requests a pairing code for a phone number. Connect the unpaired device with ConnectDeviceAsync first.</summary>
    /// <param name="clientDisplayName">The name shown on the phone, in the form "Browser (OS)", such as "Chrome (Linux)".</param>
    public Task<string> PairPhoneAsync(string phone, bool showPushNotification, PairClientType clientType,
        string clientDisplayName, CancellationToken cancellationToken = default)
    {
        ArgumentException.ThrowIfNullOrWhiteSpace(phone);
        ArgumentException.ThrowIfNullOrWhiteSpace(clientDisplayName);
        var code = clientType switch
        {
            PairClientType.Unknown => "0",
            PairClientType.Chrome => "1",
            PairClientType.Edge => "2",
            PairClientType.Firefox => "3",
            PairClientType.InternetExplorer => "4",
            PairClientType.Opera => "5",
            PairClientType.Safari => "6",
            PairClientType.Electron => "7",
            PairClientType.Uwp => "8",
            PairClientType.OtherWebClient => "9",
            PairClientType.MacOS => "c",
            PairClientType.Android => "e",
            _ => throw new ArgumentOutOfRangeException(nameof(clientType))
        };
        return ReadAsync(HttpMethod.Post, "v1/session/pair-phone",
            Body(new PairPhoneRequest(phone, showPushNotification, code, clientDisplayName), WireJson.Default.PairPhoneRequest),
            WireJson.Default.String, cancellationToken);
    }

    /// <summary>Marks the connection as passive or active. A passive connection does not receive offline messages.</summary>
    public Task SetPassiveAsync(bool passive, CancellationToken cancellationToken = default) =>
        ExecuteAsync(HttpMethod.Post, "v1/session/passive", Body(new PassiveRequest(passive), WireJson.Default.PassiveRequest),
            cancellationToken);

    /// <summary>Sends delivery receipts as active receipts even while the presence is unavailable.</summary>
    public Task SetForceActiveDeliveryReceiptsAsync(bool active, CancellationToken cancellationToken = default) =>
        ExecuteAsync(HttpMethod.Post, "v1/session/force-active-delivery-receipts",
            Body(new ActiveRequest(active), WireJson.Default.ActiveRequest), cancellationToken);

    /// <summary>Limits how many retry receipts Whatsmeow handles in parallel.</summary>
    public Task SetMaxParallelRetryReceiptHandlingAsync(long limit, CancellationToken cancellationToken = default)
    {
        ArgumentOutOfRangeException.ThrowIfLessThan(limit, 1);
        return ExecuteAsync(HttpMethod.Post, "v1/session/max-parallel-retry-receipts",
            Body(new LimitRequest(limit), WireJson.Default.LimitRequest), cancellationToken);
    }

    /// <summary>Accepts a terms of service notice at the given stage.</summary>
    public Task AcceptTosNoticeAsync(string noticeId, string stage, CancellationToken cancellationToken = default)
    {
        ArgumentException.ThrowIfNullOrWhiteSpace(noticeId);
        ArgumentException.ThrowIfNullOrWhiteSpace(stage);
        return ExecuteAsync(HttpMethod.Post, "v1/session/tos-notice",
            Body(new TosNoticeRequest(noticeId, stage), WireJson.Default.TosNoticeRequest), cancellationToken);
    }

    /// <summary>Tells WhatsApp that a dirty state type, such as "account_sync" or "groups", has been synchronized.</summary>
    public Task MarkNotDirtyAsync(string cleanType, DateTimeOffset timestamp, CancellationToken cancellationToken = default)
    {
        ArgumentException.ThrowIfNullOrWhiteSpace(cleanType);
        return ExecuteAsync(HttpMethod.Post, "v1/session/not-dirty",
            Body(new NotDirtyRequest(cleanType, timestamp), WireJson.Default.NotDirtyRequest), cancellationToken);
    }

    /// <summary>Reads the push notification configuration stored on the server.</summary>
    public Task<WhatsAppBinaryNode?> GetServerPushNotificationConfigAsync(CancellationToken cancellationToken = default) =>
        ReadOptionalAsync(HttpMethod.Get, "v1/session/push-config", null, WireJson.Default.WhatsAppBinaryNode, cancellationToken);

    /// <summary>Registers an FCM, APNs, or web push endpoint for notifications.</summary>
    public Task RegisterForPushNotificationsAsync(WhatsAppPushConfig config, CancellationToken cancellationToken = default)
    {
        ArgumentNullException.ThrowIfNull(config);
        var request = config switch
        {
            WhatsAppFcmPushConfig fcm => new PushConfigRequest("fcm", fcm.Token, null, null, null, null, null),
            WhatsAppApnsPushConfig apns => new PushConfigRequest("apns", apns.Token, apns.VoipToken,
                apns.MessageIdEncryptionKey, null, null, null),
            WhatsAppWebPushConfig web => new PushConfigRequest("web", null, null, null, web.Endpoint, web.Auth, web.P256dh),
            _ => throw new ArgumentException("Use an FCM, APNs, or web push configuration.", nameof(config))
        };
        return ExecuteAsync(HttpMethod.Post, "v1/session/push-config", Body(request, WireJson.Default.PushConfigRequest),
            cancellationToken);
    }

    /// <summary>Confirms a passkey-based pairing after a passkey-confirmation QR channel item.</summary>
    public Task SendPasskeyConfirmationAsync(CancellationToken cancellationToken = default) =>
        ExecuteAsync(HttpMethod.Post, "v1/session/passkey/confirm", null, cancellationToken);

    /// <summary>Sends a WebAuthn assertion, such as the JSON of PublicKeyCredential.toJSON(), for a passkey request.</summary>
    public Task SendPasskeyResponseAsync(JsonElement credential, CancellationToken cancellationToken = default)
    {
        if (credential.ValueKind != JsonValueKind.Object)
        {
            throw new ArgumentException("Provide the WebAuthn credential as a JSON object.", nameof(credential));
        }

        return ExecuteAsync(HttpMethod.Post, "v1/session/passkey/response",
            Body(new PasskeyResponseRequest(credential), WireJson.Default.PasskeyResponseRequest), cancellationToken);
    }
}
