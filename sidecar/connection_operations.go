package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"go.mau.fi/whatsmeow"
)

func (b *bridge) openConnection(w http.ResponseWriter, r *http.Request) {
	if err := b.client.Connect(); err != nil {
		writeConnectionError(w, err)
		return
	}
	b.status(w, r)
}

func (b *bridge) openConnectionContext(w http.ResponseWriter, r *http.Request) {
	if !b.mu.TryLock() {
		http.Error(w, "Another bridge operation is in progress.", http.StatusConflict)
		return
	}
	if b.client == nil {
		b.mu.Unlock()
		http.Error(w, "The device is unavailable.", http.StatusServiceUnavailable)
		return
	}
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	if err := b.client.ConnectContext(ctx); err != nil {
		b.mu.Unlock()
		writeConnectionError(w, err)
		return
	}
	if b.connectionCancel != nil {
		b.connectionCancel()
	}
	b.connectionLease++
	lease, device := b.connectionLease, b.client
	b.connectionCancel = cancel
	status := b.connectionStatus()
	b.mu.Unlock()

	w.Header().Set("Content-Type", "application/x-ndjson")
	if writeStreamFrame(http.NewResponseController(w), json.NewEncoder(w), status) {
		<-ctx.Done()
	}
	// Upstream stops its keep-alive and handler loops with the context, so close the socket with the lease.
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.connectionLease == lease && b.client == device {
		b.disconnectDevice()
	}
}

func writeConnectionError(w http.ResponseWriter, err error) {
	if errors.Is(err, whatsmeow.ErrAlreadyConnected) {
		http.Error(w, "The Whatsmeow socket is already connected.", http.StatusConflict)
		return
	}
	http.Error(w, "Whatsmeow could not connect.", http.StatusBadGateway)
}

func (b *bridge) disconnectDevice() {
	b.client.Disconnect()
	b.connectionLease++
	if b.connectionCancel != nil {
		b.connectionCancel()
		b.connectionCancel = nil
	}
}

func (b *bridge) openQRChannel(w http.ResponseWriter, r *http.Request) {
	if !b.mu.TryLock() {
		http.Error(w, "Another bridge operation is in progress.", http.StatusConflict)
		return
	}
	device, paired := b.client, b.paired
	if device == nil {
		b.mu.Unlock()
		http.Error(w, "The device is unavailable.", http.StatusServiceUnavailable)
		return
	}

	ctx, cancel := context.WithCancel(r.Context())
	updates, err := device.GetQRChannel(ctx)
	if err != nil {
		b.mu.Unlock()
		cancel()
		http.Error(w, "Pairing requires a disconnected, unpaired device.", http.StatusConflict)
		return
	}
	b.qrChannels++
	b.mu.Unlock()
	defer func() {
		cancel()
		b.mu.Lock()
		defer b.mu.Unlock()
		b.qrChannels--
		if b.qrChannels == 0 && b.client == device && !paired.Load() {
			b.disconnectDevice()
			_ = b.loadDevice()
		}
	}()

	w.Header().Set("Content-Type", "application/x-ndjson")
	controller := http.NewResponseController(w)
	if controller.Flush() != nil {
		return
	}
	encoder := json.NewEncoder(w)
	for {
		select {
		case <-ctx.Done():
			return
		case item, open := <-updates:
			if !open {
				return
			}
			if item.Event == whatsmeow.QRChannelSuccess.Event {
				paired.Store(true)
			}
			if !writeStreamFrame(controller, encoder, projectQRItem(item)) {
				return
			}
		}
	}
}

func projectQRItem(item whatsmeow.QRChannelItem) pairingUpdate {
	var detail string
	if item.Error != nil {
		detail = item.Error.Error()
	}
	update := pairingUpdate{
		Event: item.Event, Code: item.Code, Error: detail,
		ExpiresInSeconds: int(item.Timeout / time.Second), TimeoutNanoseconds: int64(item.Timeout),
		PasskeyRequest: item.PasskeyRequest, PasskeyConfirmation: item.PasskeyConfirmation,
	}
	switch item.Event {
	case whatsmeow.QRChannelEventCode, whatsmeow.QRChannelEventPasskeyRequest,
		whatsmeow.QRChannelEventPasskeyResponse, whatsmeow.QRChannelScannedWithoutMultidevice.Event:
	default:
		update.IsTerminal = true
	}
	return update
}
