package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
)

func TestOpenConnectionUsesConnectForUnpairedDevice(t *testing.T) {
	device := &fakeDevice{}
	server := stubBridge(t, device, false).routes(testToken)

	response := request(server, http.MethodPost, "/v1/connection/open", "", testToken)

	if response.Code != http.StatusOK || device.connects != 1 ||
		decode[connectionStatus](t, response) != (connectionStatus{false, true, true}) {
		t.Fatalf("unexpected open response: %d %s", response.Code, response.Body.String())
	}
	device.connectError = whatsmeow.ErrAlreadyConnected
	if response := request(server, http.MethodPost, "/v1/connection/open", "", testToken); response.Code != http.StatusConflict {
		t.Fatalf("expected an existing socket to conflict, got %d", response.Code)
	}
	device.connectError = errors.New("private upstream data")
	response = request(server, http.MethodPost, "/v1/connection/open", "", testToken)
	if response.Code != http.StatusBadGateway || containsPrivate(response) {
		t.Fatalf("unexpected connect failure: %d %s", response.Code, response.Body.String())
	}
}

func TestOpenConnectionContextDisconnectsWhenTheLeaseEnds(t *testing.T) {
	device := &fakeDevice{}
	b := stubBridge(t, device, true)
	server := httptest.NewServer(b.routes(testToken))
	defer server.Close()
	ctx, cancel := context.WithCancel(t.Context())
	response := openStream(t, ctx, server, http.MethodPost, "/v1/connection/open-context")
	defer response.Body.Close()

	var status connectionStatus
	if err := json.NewDecoder(response.Body).Decode(&status); err != nil || status != (connectionStatus{true, true, true}) {
		t.Fatalf("unexpected lease status: %+v (%v)", status, err)
	}
	if conflict := request(b.routes(testToken), http.MethodGet, "/v1/status", "", testToken); conflict.Code != http.StatusOK {
		t.Fatalf("an open lease must not block other requests, got %d", conflict.Code)
	}
	b.mu.Lock()
	leaseContext := device.connectContext
	b.mu.Unlock()
	cancel()

	waitFor(t, func() bool {
		b.mu.Lock()
		defer b.mu.Unlock()
		return device.disconnects == 1
	})
	if leaseContext.Err() == nil {
		t.Fatal("the upstream connection context outlived its lease")
	}
}

func TestOpenConnectionContextKeepsReplacedLeaseConnected(t *testing.T) {
	device := &fakeDevice{}
	b := stubBridge(t, device, true)
	server := httptest.NewServer(b.routes(testToken))
	defer server.Close()
	ctx, cancel := context.WithCancel(t.Context())
	first := openStream(t, ctx, server, http.MethodPost, "/v1/connection/open-context")
	defer first.Body.Close()
	if err := json.NewDecoder(first.Body).Decode(new(connectionStatus)); err != nil {
		t.Fatal(err)
	}

	b.mu.Lock()
	b.disconnectDevice()
	b.mu.Unlock()
	defer cancel()
	// The handler finishes its lease cleanup before the response body ends.
	if _, err := io.Copy(io.Discard, first.Body); err != nil {
		t.Fatal(err)
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.connectionCancel != nil || device.disconnects != 1 {
		t.Fatalf("an ended lease must not disconnect a newer connection, got %d disconnects", device.disconnects)
	}
}

func TestOpenConnectionContextRejectsFailuresAndOverlaps(t *testing.T) {
	device := &fakeDevice{connectError: errors.New("private upstream data")}
	b := stubBridge(t, device, true)
	response := request(b.routes(testToken), http.MethodPost, "/v1/connection/open-context", "", testToken)
	if response.Code != http.StatusBadGateway || containsPrivate(response) {
		t.Fatalf("unexpected lease failure: %d %s", response.Code, response.Body.String())
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, route := range []struct{ method, path string }{
		{http.MethodPost, "/v1/connection/open-context"},
		{http.MethodGet, "/v1/pair/qr"},
	} {
		if response := request(b.routes(testToken), route.method, route.path, "", testToken); response.Code != http.StatusConflict {
			t.Fatalf("expected %s to conflict, got %d", route.path, response.Code)
		}
	}
}

func TestUnavailableDeviceRejectsStreamingConnections(t *testing.T) {
	b := &bridge{lifetime: t.Context()}
	for _, route := range []struct{ method, path string }{
		{http.MethodPost, "/v1/connection/open-context"},
		{http.MethodGet, "/v1/pair/qr"},
	} {
		if response := request(b.routes(testToken), route.method, route.path, "", testToken); response.Code != http.StatusServiceUnavailable {
			t.Fatalf("expected %s to require a device, got %d", route.path, response.Code)
		}
	}
}

func TestQRChannelStreamsEveryUpstreamItem(t *testing.T) {
	updates := make(chan whatsmeow.QRChannelItem, 5)
	passkey := &events.PairPasskeyRequest{PublicKey: &types.WebAuthnPublicKey{RelyingPartID: "example.invalid"}}
	updates <- whatsmeow.QRChannelItem{Event: whatsmeow.QRChannelEventCode, Code: "test-qr", Timeout: 1500 * time.Millisecond}
	updates <- whatsmeow.QRChannelItem{Event: whatsmeow.QRChannelEventPasskeyRequest, PasskeyRequest: passkey}
	updates <- whatsmeow.QRChannelItem{
		Event:               whatsmeow.QRChannelEventPasskeyResponse,
		PasskeyConfirmation: &events.PairPasskeyConfirmation{Code: "123", SkipHandoffUX: true},
	}
	updates <- whatsmeow.QRChannelScannedWithoutMultidevice
	updates <- whatsmeow.QRChannelSuccess
	close(updates)
	device := &fakeDevice{updates: updates}
	b := stubBridge(t, device, false)

	response := request(b.routes(testToken), http.MethodGet, "/v1/pair/qr", "", testToken)

	if response.Code != http.StatusOK || response.Header().Get("Content-Type") != "application/x-ndjson" {
		t.Fatalf("unexpected QR response: %d %s", response.Code, response.Body.String())
	}
	decoder := json.NewDecoder(response.Body)
	var items []pairingUpdate
	for decoder.More() {
		var item pairingUpdate
		if err := decoder.Decode(&item); err != nil {
			t.Fatal(err)
		}
		items = append(items, item)
	}
	if len(items) != 5 || items[0].Code != "test-qr" || items[0].ExpiresInSeconds != 1 ||
		items[0].TimeoutNanoseconds != int64(1500*time.Millisecond) || items[0].IsTerminal ||
		items[1].PasskeyRequest.PublicKey.RelyingPartID != "example.invalid" || items[1].IsTerminal ||
		items[2].PasskeyConfirmation.Code != "123" || items[2].IsTerminal || items[3].IsTerminal ||
		items[4].Event != "success" || !items[4].IsTerminal {
		t.Fatalf("unexpected QR items: %+v", items)
	}
	if !b.paired.Load() || device.disconnects != 0 || b.qrChannels != 0 {
		t.Fatal("a successful QR channel must keep the paired connection")
	}
}

func TestQRChannelReportsErrorsAndReloadsUnpairedDevice(t *testing.T) {
	database, err := openStore(t.Context(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })
	updates := make(chan whatsmeow.QRChannelItem, 1)
	updates <- whatsmeow.QRChannelItem{Event: whatsmeow.QRChannelEventError, Error: errors.New("pairing failed")}
	close(updates)
	device := &fakeDevice{updates: updates}
	b := stubBridge(t, device, false)
	b.database = database

	response := request(b.routes(testToken), http.MethodGet, "/v1/pair/qr", "", testToken)

	item := decode[pairingUpdate](t, response)
	if item.Event != "error" || item.Error != "pairing failed" || !item.IsTerminal {
		t.Fatalf("unexpected QR error: %+v", item)
	}
	if device.disconnects != 1 || b.client == device || b.client == nil {
		t.Fatal("an unpaired QR channel must disconnect and reload the device")
	}
}

func TestPairRejectsAnActiveQRChannel(t *testing.T) {
	b := stubBridge(t, &fakeDevice{}, false)
	b.qrChannels = 1
	if response := request(b.routes(testToken), http.MethodPost, "/v1/pair", "", testToken); response.Code != http.StatusConflict {
		t.Fatalf("expected an active QR channel to conflict, got %d", response.Code)
	}
}

func TestQRChannelRejectsAPairedDevice(t *testing.T) {
	device := &fakeDevice{qrError: whatsmeow.ErrQRStoreContainsID}
	response := request(stubBridge(t, device, true).routes(testToken), http.MethodGet, "/v1/pair/qr", "", testToken)
	if response.Code != http.StatusConflict {
		t.Fatalf("expected a paired device to conflict, got %d", response.Code)
	}
}

func openStream(t *testing.T, ctx context.Context, server *httptest.Server, method, path string) *http.Response {
	t.Helper()
	r, err := http.NewRequestWithContext(ctx, method, server.URL+path, nil)
	if err != nil {
		t.Fatal(err)
	}
	r.Header.Set("Authorization", "Bearer "+testToken)
	response, err := server.Client().Do(r)
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != http.StatusOK || response.Header.Get("Content-Type") != "application/x-ndjson" {
		t.Fatalf("unexpected stream response: %d", response.StatusCode)
	}
	return response
}

func waitFor(t *testing.T, condition func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for !condition() {
		if time.Now().After(deadline) {
			t.Fatal("timed out waiting for the bridge")
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func containsPrivate(response *httptest.ResponseRecorder) bool {
	return strings.Contains(response.Body.String(), "private")
}
