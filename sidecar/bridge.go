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
	lifetime     context.Context
	database     *sqlstore.Container
	mu           sync.Mutex
	client       bridgeDevice
	paired       *atomic.Bool
	readContacts func(context.Context) (map[types.JID]types.ContactInfo, error)
	textStreams  textStreams
}

type bridgeDevice interface {
	groupAdministration
	groupMembership
	groupCreation
	clientActivity
	accountPrivacy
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
	Event            string `json:"event"`
	Code             string `json:"code,omitempty"`
	ExpiresInSeconds int    `json:"expiresInSeconds,omitempty"`
	IsTerminal       bool   `json:"isTerminal"`
}

type sentMessage struct {
	ID        string    `json:"id"`
	Timestamp time.Time `json:"timestamp"`
}

func (b *bridge) loadDevice() error {
	b.client = nil
	device, err := b.database.GetFirstDevice(b.lifetime)
	if err != nil {
		return err
	}
	client := whatsmeow.NewClient(device, nil)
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
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/events/messages/text", b.watchTextMessages)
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
	connected := b.client.IsConnected()
	writeJSON(w, connectionStatus{b.paired.Load(), connected, connected && b.client.IsLoggedIn()})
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
	b.client.Disconnect()
	b.status(w, r)
}

func (b *bridge) pair(w http.ResponseWriter, r *http.Request) {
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
			b.client.Disconnect()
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
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBytes))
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
