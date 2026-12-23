package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
)

const testToken = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"

func TestBridgeRoutes(t *testing.T) {
	t.Run("rejects missing and invalid authorization", func(t *testing.T) {
		server := (&bridge{}).routes(testToken)
		for _, token := range []string{"", strings.Repeat("z", 64)} {
			response := request(server, http.MethodGet, "/v1/status", "", token)
			if response.Code != http.StatusUnauthorized || response.Header().Get("Cache-Control") != "no-store" {
				t.Fatalf("unexpected unauthorized response: %d", response.Code)
			}
		}
	})

	t.Run("reports fresh persisted device without connecting to WhatsApp", func(t *testing.T) {
		database, err := openStore(t.Context(), t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = database.Close() })
		b := &bridge{lifetime: t.Context(), database: database}
		if err := b.loadDevice(); err != nil {
			t.Fatal(err)
		}
		server := b.routes(testToken)
		response := request(server, http.MethodGet, "/v1/status", "", testToken)
		if response.Code != http.StatusOK || decode[connectionStatus](t, response) != (connectionStatus{}) {
			t.Fatalf("expected a fresh device, got %d %s", response.Code, response.Body.String())
		}
		response = request(server, http.MethodPost, "/v1/connect", "", testToken)
		if response.Code != http.StatusConflict {
			t.Fatalf("expected connect to require pairing, got %d", response.Code)
		}
	})

	t.Run("connects and disconnects a paired device", func(t *testing.T) {
		device := &fakeDevice{}
		server := stubBridge(t, device, true).routes(testToken)
		connected := request(server, http.MethodPost, "/v1/connect", "", testToken)
		if connected.Code != http.StatusOK || decode[connectionStatus](t, connected) != (connectionStatus{true, true, true}) {
			t.Fatalf("unexpected connect response: %d %s", connected.Code, connected.Body.String())
		}
		disconnected := request(server, http.MethodPost, "/v1/disconnect", "", testToken)
		if disconnected.Code != http.StatusOK || decode[connectionStatus](t, disconnected) != (connectionStatus{true, false, false}) {
			t.Fatalf("unexpected disconnect response: %d %s", disconnected.Code, disconnected.Body.String())
		}
	})

	t.Run("does not disclose upstream errors", func(t *testing.T) {
		device := &fakeDevice{connectError: errors.New("private upstream data")}
		server := stubBridge(t, device, true).routes(testToken)
		response := request(server, http.MethodPost, "/v1/connect", "", testToken)
		if response.Code != http.StatusBadGateway || strings.Contains(response.Body.String(), "private") {
			t.Fatalf("unexpected error response: %d %s", response.Code, response.Body.String())
		}
	})

	t.Run("rejects an overlapping request", func(t *testing.T) {
		b := stubBridge(t, &fakeDevice{}, false)
		b.mu.Lock()
		defer b.mu.Unlock()
		response := request(b.routes(testToken), http.MethodGet, "/v1/status", "", testToken)
		if response.Code != http.StatusConflict {
			t.Fatalf("expected a concurrency conflict, got %d", response.Code)
		}
	})
}

func TestLoadDeviceEmitsFullSyncAppStateOnlyWhenEnabled(t *testing.T) {
	for _, emit := range []bool{false, true} {
		database, err := openStore(t.Context(), t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = database.Close() })
		b := &bridge{lifetime: t.Context(), database: database, emitFullSyncAppState: emit}
		if err := b.loadDevice(); err != nil {
			t.Fatal(err)
		}
		client, ok := b.client.(*whatsmeow.Client)
		if !ok || client.EmitAppStateEventsOnFullSync != emit {
			t.Fatalf("expected EmitAppStateEventsOnFullSync to be %v", emit)
		}
	}
}

func TestPairStreamsCodeAndTerminalOutcome(t *testing.T) {
	updates := make(chan whatsmeow.QRChannelItem, 2)
	updates <- whatsmeow.QRChannelItem{Event: whatsmeow.QRChannelEventCode, Code: "test-qr", Timeout: time.Minute}
	updates <- whatsmeow.QRChannelSuccess
	close(updates)
	device := &fakeDevice{updates: updates}
	server := stubBridge(t, device, false).routes(testToken)

	response := request(server, http.MethodPost, "/v1/pair", "", testToken)

	if response.Code != http.StatusOK || response.Header().Get("Content-Type") != "application/x-ndjson" {
		t.Fatalf("unexpected pair response: %d %s", response.Code, response.Body.String())
	}
	decoder := json.NewDecoder(response.Body)
	for _, expected := range []pairingUpdate{{Event: "code", Code: "test-qr", ExpiresInSeconds: 60}, {Event: "success", IsTerminal: true}} {
		var got pairingUpdate
		if err := decoder.Decode(&got); err != nil || got != expected {
			t.Fatalf("expected %+v, got %+v (%v)", expected, got, err)
		}
	}
	if device.disconnects != 0 {
		t.Fatal("successful pairing must leave the connection open")
	}
}

func TestPairAbortedRequestDisconnectsAndReloadsDevice(t *testing.T) {
	database, err := openStore(t.Context(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })
	device := &fakeDevice{updates: make(chan whatsmeow.QRChannelItem)}
	b := stubBridge(t, device, false)
	b.database = database
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	r := httptest.NewRequestWithContext(ctx, http.MethodPost, "/v1/pair", nil)
	r.Header.Set("Authorization", "Bearer "+testToken)

	b.routes(testToken).ServeHTTP(httptest.NewRecorder(), r)

	if device.disconnects != 1 || b.client == device || b.client == nil {
		t.Fatal("aborted pairing must disconnect and reload the persisted device")
	}
}

func TestSendTextValidatesPayloadAndReturnsReceipt(t *testing.T) {
	timestamp := time.Date(2026, 11, 29, 10, 0, 0, 0, time.UTC)
	device := &fakeDevice{
		connected: true,
		send: func(_ context.Context, to types.JID, message *waE2E.Message) (whatsmeow.SendResponse, error) {
			if to.String() != "15550100@s.whatsapp.net" || message.GetConversation() != "Hello from .NET" {
				t.Fatal("request payload did not reach the device")
			}
			return whatsmeow.SendResponse{ID: "message-id", Timestamp: timestamp}, nil
		},
	}
	server := stubBridge(t, device, true).routes(testToken)

	for _, body := range []string{
		`{"recipient":"","text":"message"}`,
		`{"recipient":"15550100@s.whatsapp.net","text":" "}`,
		`{"recipient":"15550100@s.whatsapp.net","text":"message"}{}`,
		`{"recipient":"15550100@s.whatsapp.net","text":"message","unexpected":true}`,
	} {
		response := request(server, http.MethodPost, "/v1/messages/text", body, testToken)
		if response.Code != http.StatusBadRequest {
			t.Fatalf("expected invalid input to be rejected, got %d", response.Code)
		}
	}

	const body = `{"recipient":"15550100@s.whatsapp.net","text":"Hello from .NET"}`
	response := request(server, http.MethodPost, "/v1/messages/text", body, testToken)
	if response.Code != http.StatusOK || decode[sentMessage](t, response) != (sentMessage{"message-id", timestamp}) {
		t.Fatalf("unexpected receipt: %d %s", response.Code, response.Body.String())
	}
	device.connected = false
	response = request(server, http.MethodPost, "/v1/messages/text", body, testToken)
	if response.Code != http.StatusConflict {
		t.Fatalf("expected send to require a connection, got %d", response.Code)
	}
}

func stubBridge(t *testing.T, device *fakeDevice, paired bool) *bridge {
	state := new(atomic.Bool)
	state.Store(paired)
	return &bridge{lifetime: t.Context(), client: device, paired: state}
}

func request(server http.Handler, method, path, body, token string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	server.ServeHTTP(w, r)
	return w
}

func decode[T any](t *testing.T, response *httptest.ResponseRecorder) T {
	t.Helper()
	var value T
	if err := json.NewDecoder(response.Body).Decode(&value); err != nil {
		t.Fatal(err)
	}
	return value
}

type fakeDevice struct {
	fakeGroupAdministration
	fakeGroupMembership
	fakeGroupCreation
	fakeActivity
	fakeAccountPrivacy
	fakeUpstream
	fakeEventHandlers
	connected      bool
	connectError   error
	connects       int
	disconnects    int
	connectContext context.Context
	sendExtra      []whatsmeow.SendRequestExtra
	updates        <-chan whatsmeow.QRChannelItem
	qrError        error
	send           func(context.Context, types.JID, *waE2E.Message) (whatsmeow.SendResponse, error)
	upload         func(context.Context, []byte, whatsmeow.MediaType) (whatsmeow.UploadResponse, error)
	groups         []*types.GroupInfo
	groupRequested types.JID
}

func (f *fakeDevice) Connect() error {
	f.connects++
	f.connected = f.connectError == nil
	return f.connectError
}

func (f *fakeDevice) ConnectContext(ctx context.Context) error {
	f.connectContext = ctx
	f.connected = f.connectError == nil
	return f.connectError
}

func (f *fakeDevice) Disconnect() {
	f.connected = false
	f.disconnects++
}

func (f *fakeDevice) IsConnected() bool { return f.connected }
func (f *fakeDevice) IsLoggedIn() bool  { return f.connected }

func (f *fakeDevice) GetQRChannel(context.Context) (<-chan whatsmeow.QRChannelItem, error) {
	return f.updates, f.qrError
}

func (f *fakeDevice) SendMessage(
	ctx context.Context, to types.JID, message *waE2E.Message, extra ...whatsmeow.SendRequestExtra,
) (whatsmeow.SendResponse, error) {
	f.sendExtra = extra
	return f.send(ctx, to, message)
}
