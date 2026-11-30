using System.Net.Http.Json;
using System.Text.Json;

namespace Whatsmeow.NET;

/// <summary>An upstream event with its exported fields. Protobuf fields carry their message type and encoded bytes.</summary>
public sealed record WhatsAppEvent(string Type, JsonElement? Data, string? EncodingError)
{
    public override string ToString() => Type;
}

/// <summary>
/// An upstream event handler. Dispose it, or pass its Id to RemoveEventHandlerAsync, to remove the handler, and observe
/// Completion for handler errors or an unexpected end of the subscription.
/// </summary>
public sealed class WhatsAppEventRegistration : IDisposable
{
    private readonly WhatsAppStream<EventHandlerFrame> _stream;
    private CancellationTokenSource? _stopping;

    private WhatsAppEventRegistration(uint id, WhatsAppStream<EventHandlerFrame> stream,
        IAsyncEnumerator<EventHandlerFrame> frames, Func<uint, EventHandlerFrame, CancellationToken, ValueTask> dispatch,
        CancellationTokenSource stopping)
    {
        Id = id;
        _stream = stream;
        _stopping = stopping;
        Completion = DispatchAsync(frames, dispatch, stopping.Token);
    }

    /// <summary>The upstream handler ID.</summary>
    public uint Id { get; }

    public Task Completion { get; }

    public void Dispose()
    {
        var stopping = Interlocked.Exchange(ref _stopping, null);
        if (stopping is null)
        {
            return;
        }

        using (stopping)
        {
            try
            {
                stopping.Cancel();
            }
            finally
            {
                _stream.Dispose();
            }
        }
    }

    internal static async Task<WhatsAppEventRegistration> StartAsync(WhatsAppStream<EventHandlerFrame> stream,
        Func<uint, EventHandlerFrame, CancellationToken, ValueTask> dispatch, CancellationToken cancellationToken)
    {
        var stopping = CancellationTokenSource.CreateLinkedTokenSource(cancellationToken);
        var frames = stream.ReadAllAsync(stopping.Token).GetAsyncEnumerator(stopping.Token);
        try
        {
            if (!await frames.MoveNextAsync().ConfigureAwait(false) || frames.Current.HandlerId == 0)
            {
                throw new EndOfStreamException("The bridge sent no event handler ID.");
            }
        }
        catch
        {
            await frames.DisposeAsync().ConfigureAwait(false);
            stream.Dispose();
            stopping.Dispose();
            throw;
        }

        return new(frames.Current.HandlerId, stream, frames, dispatch, stopping);
    }

    private async Task DispatchAsync(IAsyncEnumerator<EventHandlerFrame> frames,
        Func<uint, EventHandlerFrame, CancellationToken, ValueTask> dispatch, CancellationToken cancellationToken)
    {
        await Task.Yield();
        try
        {
            while (await frames.MoveNextAsync().ConfigureAwait(false))
            {
                await dispatch(Id, frames.Current, cancellationToken).ConfigureAwait(false);
            }

            throw new EndOfStreamException("The bridge ended the event subscription.");
        }
        catch (Exception error) when (cancellationToken.IsCancellationRequested
            && error is OperationCanceledException or ObjectDisposedException or IOException)
        {
        }
        finally
        {
            await frames.DisposeAsync().ConfigureAwait(false);
            _stream.Dispose();
        }
    }
}

internal sealed record EventHandlerFrame(uint HandlerId, ulong Sequence, string? Type, JsonElement? Data, string? EncodingError)
{
    public WhatsAppEvent ToEvent() => new(Type ?? "", Data, EncodingError);
}

public sealed partial class WhatsmeowClient
{
    /// <summary>
    /// Adds an upstream handler for every event of the Go client. Events are buffered; a handler that falls behind ends the
    /// subscription, and Completion then faults with EndOfStreamException.
    /// </summary>
    public async Task<WhatsAppEventRegistration> AddEventHandlerAsync(
        Func<WhatsAppEvent, CancellationToken, ValueTask> handler, CancellationToken cancellationToken = default)
    {
        ArgumentNullException.ThrowIfNull(handler);
        var stream = await OpenEventHandlerAsync(false, cancellationToken).ConfigureAwait(false);
        return await WhatsAppEventRegistration.StartAsync(stream,
            (_, frame, token) => handler(frame.ToEvent(), token), cancellationToken).ConfigureAwait(false);
    }

    /// <summary>
    /// Adds an upstream handler whose result Whatsmeow waits for. Return false to mark the event as unhandled, so that
    /// Whatsmeow does not acknowledge it. Results that take longer than two minutes count as false. Keep handlers short,
    /// because Whatsmeow processes events one at a time.
    /// </summary>
    public async Task<WhatsAppEventRegistration> AddEventHandlerWithSuccessStatusAsync(
        Func<WhatsAppEvent, CancellationToken, ValueTask<bool>> handler, CancellationToken cancellationToken = default)
    {
        ArgumentNullException.ThrowIfNull(handler);
        var stream = await OpenEventHandlerAsync(true, cancellationToken).ConfigureAwait(false);
        return await WhatsAppEventRegistration.StartAsync(stream, async (id, frame, token) =>
        {
            bool success;
            try
            {
                success = await handler(frame.ToEvent(), token).ConfigureAwait(false);
            }
            catch
            {
                await ReportEventResultAsync(id, frame.Sequence, false, CancellationToken.None).ConfigureAwait(false);
                throw;
            }

            await ReportEventResultAsync(id, frame.Sequence, success, token).ConfigureAwait(false);
        }, cancellationToken).ConfigureAwait(false);
    }

    /// <summary>Removes a handler added by this or another client of the bridge. Returns false when it is not registered.</summary>
    public Task<bool> RemoveEventHandlerAsync(uint id, CancellationToken cancellationToken = default) =>
        ReadValueAsync(HttpMethod.Post, "v1/events/handlers/remove",
            JsonContent.Create(new EventHandlerRemoveRequest(id), WireJson.Default.EventHandlerRemoveRequest),
            WireJson.Default.Boolean, cancellationToken);

    /// <summary>Removes every handler added through the bridge. The bridge's own internal handler stays registered.</summary>
    public Task RemoveEventHandlersAsync(CancellationToken cancellationToken = default) =>
        ExecuteAsync(HttpMethod.Post, "v1/events/handlers/remove-all", null, cancellationToken);

    private async Task<WhatsAppStream<EventHandlerFrame>> OpenEventHandlerAsync(bool acknowledge,
        CancellationToken cancellationToken)
    {
        var response = await OpenStreamResponseAsync(HttpMethod.Get, "v1/events/handlers?ack=" + (acknowledge ? "true" : "false"),
            cancellationToken).ConfigureAwait(false);
        return new WhatsAppStream<EventHandlerFrame>(response, WireJson.Default.EventHandlerFrame);
    }

    private Task ReportEventResultAsync(uint id, ulong sequence, bool success, CancellationToken cancellationToken) =>
        ExecuteAsync(HttpMethod.Post, "v1/events/handlers/result",
            JsonContent.Create(new EventResultRequest(id, sequence, success), WireJson.Default.EventResultRequest),
            cancellationToken);
}
