package main

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/store/sqlstore"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	"google.golang.org/protobuf/proto"
)

type bridge struct {
	lifetime         context.Context
	database         *sqlstore.Container
	mu               sync.Mutex
	client           bridgeDevice
	paired           *atomic.Bool
	readContacts     func(context.Context) (map[types.JID]types.ContactInfo, error)
	textStreams      textStreams
	subscriptionsMu  sync.Mutex
	subscriptions    map[uint32]*eventSubscription
	connectionCancel context.CancelFunc
	connectionLease  uint64
	qrChannels       int

	// emitFullSyncAppState makes Whatsmeow emit events for the app state of the full sync after pairing. Without it,
	// the chat settings that already existed are only stored, and a consumer never learns about them.
	emitFullSyncAppState bool
}

type bridgeDevice interface {
	groupAdministration
	groupMembership
	groupCreation
	clientActivity
	accountPrivacy
	userOperations
	sessionOperations
	newsletterOperations
	messageOperations
	mediaOperations
	clientConfiguration
	eventHandlers
	Connect() error
	ConnectContext(context.Context) error
	Disconnect()
	IsConnected() bool
	IsLoggedIn() bool
	GetQRChannel(context.Context) (<-chan whatsmeow.QRChannelItem, error)
	SendMessage(context.Context, types.JID, *waE2E.Message, ...whatsmeow.SendRequestExtra) (whatsmeow.SendResponse, error)
	Upload(context.Context, []byte, whatsmeow.MediaType) (whatsmeow.UploadResponse, error)
	GetJoinedGroups(context.Context) ([]*types.GroupInfo, error)
	GetGroupInfo(context.Context, types.JID) (*types.GroupInfo, error)
}

type connectionStatus struct {
	IsPaired    bool `json:"isPaired"`
	IsConnected bool `json:"isConnected"`
	IsLoggedIn  bool `json:"isLoggedIn"`
}

type pairingUpdate struct {
	Event               string                          `json:"event"`
	Code                string                          `json:"code,omitempty"`
	ExpiresInSeconds    int                             `json:"expiresInSeconds,omitempty"`
	IsTerminal          bool                            `json:"isTerminal"`
	TimeoutNanoseconds  int64                           `json:"timeoutNanoseconds,omitempty"`
	Error               string                          `json:"error,omitempty"`
	PasskeyRequest      *events.PairPasskeyRequest      `json:"passkeyRequest,omitempty"`
	PasskeyConfirmation *events.PairPasskeyConfirmation `json:"passkeyConfirmation,omitempty"`
}

type sentMessage struct {
	ID        string    `json:"id"`
	Timestamp time.Time `json:"timestamp"`
}

func (b *bridge) loadDevice() error {
	b.removeAllSubscriptions()
	b.client = nil
	device, err := b.database.GetFirstDevice(b.lifetime)
	if err != nil {
		return err
	}
	client := whatsmeow.NewClient(device, nil)
	client.BackgroundEventCtx = b.lifetime
	client.EmitAppStateEventsOnFullSync = b.emitFullSyncAppState
	paired := new(atomic.Bool)
	paired.Store(device.ID != nil)
	client.AddEventHandler(func(event any) {
		switch message := event.(type) {
		case *events.PairSuccess:
			paired.Store(true)
		case *events.LoggedOut:
			paired.Store(false)
		case *events.Message:
			b.textStreams.publish(message)
		}
	})
	b.client, b.paired = client, paired
	b.readContacts = func(ctx context.Context) (map[types.JID]types.ContactInfo, error) {
		return device.Contacts.GetAllContacts(ctx)
	}
	return nil
}

func (b *bridge) routes(token string) http.Handler {
	routes := http.NewServeMux()
	routes.HandleFunc("GET /v1/status", b.status)
	routes.HandleFunc("POST /v1/connect", b.connect)
	routes.HandleFunc("POST /v1/connection/open", b.openConnection)
	routes.HandleFunc("POST /v1/disconnect", b.disconnect)
	routes.HandleFunc("POST /v1/pair", b.pair)
	routes.HandleFunc("POST /v1/messages/text", b.sendText)
	routes.HandleFunc("POST /v1/messages/image", b.sendImage)
	routes.HandleFunc("GET /v1/contacts", b.getContacts)
	routes.HandleFunc("GET /v1/groups", b.getJoinedGroups)
	routes.HandleFunc("GET /v1/groups/info", b.getGroupInfo)
	b.registerGroupAdministration(routes)
	b.registerGroupMembership(routes)
	b.registerGroupCreation(routes)
	b.registerActivity(routes)
	b.registerAccountPrivacy(routes)
	b.registerMediaOperations(routes)
	b.registerUsers(routes)
	b.registerSession(routes)
	b.registerNewsletters(routes)
	b.registerMessages(routes)
	b.registerDownloads(routes)
	b.registerClientConfiguration(routes)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/events/messages/text", b.watchTextMessages)
	mux.HandleFunc("GET /v1/pair/qr", b.openQRChannel)
	mux.HandleFunc("POST /v1/connection/open-context", b.openConnectionContext)
	mux.HandleFunc("POST /v1/session/wait", b.waitForConnection)
	b.registerEventHandlers(mux)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if !b.mu.TryLock() {
			http.Error(w, "Another bridge operation is in progress.", http.StatusConflict)
			return
		}
		defer b.mu.Unlock()
		if b.client == nil {
			http.Error(w, "The device is unavailable.", http.StatusServiceUnavailable)
			return
		}
		routes.ServeHTTP(w, r)
	})
	expected := []byte("Bearer " + token)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), expected) != 1 {
			http.Error(w, "Unauthorized.", http.StatusUnauthorized)
			return
		}
		mux.ServeHTTP(w, r)
	})
}

func (b *bridge) status(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, b.connectionStatus())
}

func (b *bridge) connectionStatus() connectionStatus {
	connected := b.client.IsConnected()
	return connectionStatus{b.paired.Load(), connected, connected && b.client.IsLoggedIn()}
}

func (b *bridge) connect(w http.ResponseWriter, r *http.Request) {
	if !b.paired.Load() {
		http.Error(w, "Pair the device before connecting.", http.StatusConflict)
		return
	}
	if err := b.client.ConnectContext(b.lifetime); err != nil && !errors.Is(err, whatsmeow.ErrAlreadyConnected) {
		http.Error(w, "Whatsmeow could not connect.", http.StatusBadGateway)
		return
	}
	b.status(w, r)
}

func (b *bridge) disconnect(w http.ResponseWriter, r *http.Request) {
	b.disconnectDevice()
	b.status(w, r)
}

func (b *bridge) pair(w http.ResponseWriter, r *http.Request) {
	if b.qrChannels != 0 {
		http.Error(w, "A QR channel is already active.", http.StatusConflict)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Minute)
	defer cancel()
	updates, err := b.client.GetQRChannel(ctx)
	if err != nil {
		http.Error(w, "Pairing requires a disconnected, unpaired device.", http.StatusConflict)
		return
	}
	paired := false
	defer func() {
		if !paired {
			cancel()
			b.disconnectDevice()
			_ = b.loadDevice()
		}
	}()

	// The paired connection outlives the request that streamed its QR codes.
	if err := b.client.ConnectContext(b.lifetime); err != nil {
		http.Error(w, "Whatsmeow could not connect for pairing.", http.StatusBadGateway)
		return
	}

	w.Header().Set("Content-Type", "application/x-ndjson")
	encoder := json.NewEncoder(w)
	controller := http.NewResponseController(w)
	for {
		select {
		case <-ctx.Done():
			return
		case item, open := <-updates:
			if !open {
				return
			}
			terminal := item.Event != whatsmeow.QRChannelEventCode
			if item.Event == whatsmeow.QRChannelSuccess.Event {
				paired = true
				b.paired.Store(true)
			}
			if !writeStreamFrame(controller, encoder, pairingUpdate{
				Event: item.Event, Code: item.Code, ExpiresInSeconds: int(item.Timeout / time.Second), IsTerminal: terminal,
			}) || terminal {
				return
			}
		}
	}
}

func (b *bridge) sendText(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Recipient string `json:"recipient"`
		Text      string `json:"text"`
	}
	if !decodeRequest(w, r, 65536, &request) {
		return
	}

	jid, err := types.ParseJID(request.Recipient)
	if err != nil || jid.User == "" || jid.Server == "" || strings.TrimSpace(request.Text) == "" {
		http.Error(w, "Provide a recipient JID and message text.", http.StatusBadRequest)
		return
	}
	if !b.requireConnected(w) {
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	b.sendPayload(ctx, w, jid, &waE2E.Message{Conversation: proto.String(request.Text)})
}

func decodeRequest(w http.ResponseWriter, r *http.Request, maxBytes int64, result any) bool {
	var body io.Reader = r.Body
	if maxBytes > 0 {
		body = http.MaxBytesReader(w, r.Body, maxBytes)
	}
	decoder := json.NewDecoder(body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(result); err != nil {
		http.Error(w, "Expected a JSON request.", http.StatusBadRequest)
		return false
	}
	if err := decoder.Decode(new(json.RawMessage)); err != io.EOF {
		http.Error(w, "Expected one JSON object.", http.StatusBadRequest)
		return false
	}
	return true
}

func (b *bridge) sendPayload(ctx context.Context, w http.ResponseWriter, jid types.JID, payload *waE2E.Message) {
	result, err := b.client.SendMessage(ctx, jid, payload)
	if err != nil {
		http.Error(w, "Whatsmeow did not confirm the send.", http.StatusBadGateway)
		return
	}
	writeJSON(w, sentMessage{result.ID, result.Timestamp.UTC()})
}

func writeJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(value)
}
