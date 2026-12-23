package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"go.mau.fi/whatsmeow"
	waBinary "go.mau.fi/whatsmeow/binary"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
	"google.golang.org/protobuf/proto"
)

func TestSendRawMessageForwardsProtobufAndOptions(t *testing.T) {
	timestamp := time.Date(2026, 11, 29, 10, 0, 0, 0, time.UTC)
	device := &fakeDevice{
		connected: true,
		send: func(_ context.Context, to types.JID, message *waE2E.Message) (whatsmeow.SendResponse, error) {
			if to.String() != "15550100@s.whatsapp.net" || message.GetConversation() != "Raw hello" {
				t.Fatalf("unexpected raw message: %s %v", to, message)
			}
			return whatsmeow.SendResponse{
				ID: "raw-id", Timestamp: timestamp, ServerID: 42,
				Sender: types.NewJID("15550101", types.DefaultUserServer), Chat: to,
				DebugTimings: whatsmeow.MessageDebugTimings{Queue: time.Millisecond, Send: 2 * time.Millisecond},
			}, nil
		},
	}
	server := stubBridge(t, device, true).routes(testToken)
	node, err := waBinary.Marshal(waBinary.Node{Tag: "meta", Attrs: waBinary.Attrs{"kind": "test"}})
	if err != nil {
		t.Fatal(err)
	}
	body := rawSendBody(t, &waE2E.Message{Conversation: proto.String("Raw hello")}, map[string]any{
		"id": "custom-id", "inlineBotJid": "15550102@s.whatsapp.net", "peer": true,
		"timeoutNanoseconds": int64(3 * time.Second), "mediaHandle": "handle", "checkPermissions": true,
		"meta":            map[string]any{"targetId": "target", "threadMessageSenderJid": "15550103@s.whatsapp.net"},
		"additionalNodes": [][]byte{node},
	})

	response := request(server, http.MethodPost, "/v1/messages/raw", body, testToken)

	if response.Code != http.StatusOK {
		t.Fatalf("unexpected raw send status: %d %s", response.Code, response.Body.String())
	}
	var result struct {
		ID        string    `json:"id"`
		Timestamp time.Time `json:"timestamp"`
		ServerID  int       `json:"serverId"`
		Sender    string    `json:"sender"`
		Chat      string    `json:"chat"`
		Timings   struct{ Queue, Send int64 }
	}
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		t.Fatal(err)
	}
	if result.ID != "raw-id" || !result.Timestamp.Equal(timestamp) || result.ServerID != 42 ||
		result.Sender != "15550101@s.whatsapp.net" || result.Chat != "15550100@s.whatsapp.net" ||
		result.Timings.Queue != int64(time.Millisecond) || result.Timings.Send != int64(2*time.Millisecond) {
		t.Fatalf("unexpected raw send result: %+v", result)
	}
	if len(device.sendExtra) != 1 {
		t.Fatalf("expected one send option set, got %d", len(device.sendExtra))
	}
	extra := device.sendExtra[0]
	if extra.ID != "custom-id" || extra.InlineBotJID.String() != "15550102@s.whatsapp.net" || !extra.Peer ||
		extra.Timeout != 3*time.Second || extra.MediaHandle != "handle" || !extra.CheckPermissions ||
		extra.Meta.TargetID != "target" || extra.Meta.ThreadMessageSenderJID.String() != "15550103@s.whatsapp.net" ||
		extra.AdditionalNodes == nil || len(*extra.AdditionalNodes) != 1 || (*extra.AdditionalNodes)[0].Tag != "meta" ||
		(*extra.AdditionalNodes)[0].Attrs["kind"] != "test" {
		t.Fatalf("unexpected send options: %+v", extra)
	}

	plain := rawSendBody(t, &waE2E.Message{Conversation: proto.String("Raw hello")}, nil)
	if response := request(server, http.MethodPost, "/v1/messages/raw", plain, testToken); response.Code != http.StatusOK ||
		len(device.sendExtra) != 0 {
		t.Fatalf("expected a send without options, got %d and %d option sets", response.Code, len(device.sendExtra))
	}
}

func TestSendRawMessageRejectsInvalidInputAndHidesErrors(t *testing.T) {
	device := &fakeDevice{
		connected: true,
		send: func(context.Context, types.JID, *waE2E.Message) (whatsmeow.SendResponse, error) {
			return whatsmeow.SendResponse{}, errors.New("private upstream data")
		},
	}
	server := stubBridge(t, device, true).routes(testToken)
	valid := &waE2E.Message{Conversation: proto.String("Raw hello")}
	for _, body := range []string{
		`{"recipient":"15550100@s.whatsapp.net"}`,
		`{"recipient":"15550100@s.whatsapp.net","message":"/w=="}`,
		`{"recipient":"","message":""}`,
		rawSendBody(t, valid, map[string]any{"additionalNodes": [][]byte{{1, 2}}}),
		rawSendBody(t, valid, map[string]any{"additionalNodes": [][]byte{{0, 255}}}),
	} {
		if response := request(server, http.MethodPost, "/v1/messages/raw", body, testToken); response.Code != http.StatusBadRequest {
			t.Fatalf("expected %s to be rejected, got %d", body, response.Code)
		}
	}
	response := request(server, http.MethodPost, "/v1/messages/raw", rawSendBody(t, valid, nil), testToken)
	if response.Code != http.StatusBadGateway || strings.Contains(response.Body.String(), "private") {
		t.Fatalf("unexpected send failure: %d %s", response.Code, response.Body.String())
	}
	device.connected = false
	if response := request(server, http.MethodPost, "/v1/messages/raw", rawSendBody(t, valid, nil), testToken); response.Code != http.StatusConflict {
		t.Fatalf("expected raw send to require a connection, got %d", response.Code)
	}
}

func TestUploadMediaReturnsEveryUploadField(t *testing.T) {
	payload := []byte("synthetic document")
	device := &fakeDevice{
		connected: true,
		upload: func(_ context.Context, data []byte, mediaType whatsmeow.MediaType) (whatsmeow.UploadResponse, error) {
			if mediaType != whatsmeow.MediaDocument || !bytes.Equal(data, payload) {
				t.Fatalf("unexpected upload: %q %q", mediaType, data)
			}
			return whatsmeow.UploadResponse{
				URL: "https://example.invalid/media", DirectPath: "/media", Handle: "handle", ObjectID: "object",
				MediaKey: []byte{1}, FileEncSHA256: []byte{2}, FileSHA256: []byte{3}, FileLength: uint64(len(data)),
				StreamingSidecar: []byte{4},
			}, nil
		},
	}
	server := stubBridge(t, device, true).routes(testToken)
	path := "/v1/media/upload?type=" + strings.ReplaceAll(string(whatsmeow.MediaDocument), " ", "%20")

	response := request(server, http.MethodPost, path, string(payload), testToken)

	if response.Code != http.StatusOK {
		t.Fatalf("unexpected upload status: %d %s", response.Code, response.Body.String())
	}
	var result struct {
		URL, DirectPath, Handle, ObjectID                     string
		MediaKey, FileEncSHA256, FileSHA256, StreamingSidecar []byte
		FileLength                                            uint64
	}
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		t.Fatal(err)
	}
	if result.URL != "https://example.invalid/media" || result.DirectPath != "/media" || result.Handle != "handle" ||
		result.ObjectID != "object" || !bytes.Equal(result.MediaKey, []byte{1}) ||
		!bytes.Equal(result.FileEncSHA256, []byte{2}) || !bytes.Equal(result.FileSHA256, []byte{3}) ||
		!bytes.Equal(result.StreamingSidecar, []byte{4}) || result.FileLength != uint64(len(payload)) {
		t.Fatalf("unexpected upload result: %+v", result)
	}

	if response := request(server, http.MethodPost, "/v1/media/upload", "data", testToken); response.Code != http.StatusBadRequest {
		t.Fatalf("expected a missing media type to be rejected, got %d", response.Code)
	}
	device.upload = func(context.Context, []byte, whatsmeow.MediaType) (whatsmeow.UploadResponse, error) {
		return whatsmeow.UploadResponse{}, errors.New("private upstream data")
	}
	response = request(server, http.MethodPost, path, "data", testToken)
	if response.Code != http.StatusBadGateway || strings.Contains(response.Body.String(), "private") {
		t.Fatalf("unexpected upload failure: %d %s", response.Code, response.Body.String())
	}
}

func TestChangeGroupPhotoAcceptsAnyImageSizeAndRemoval(t *testing.T) {
	group := types.NewJID("12001", types.GroupServer)
	var received [][]byte
	device := &fakeDevice{
		connected: true,
		fakeGroupCreation: fakeGroupCreation{photo: func(jid types.JID, avatar []byte) string {
			if jid != group {
				t.Fatalf("unexpected group: %s", jid)
			}
			received = append(received, avatar)
			return "photo-id"
		}},
	}
	server := stubBridge(t, device, true).routes(testToken)
	large := strings.Repeat("x", 5*1024*1024)

	put := request(server, http.MethodPut, "/v1/groups/photo?jid=12001@g.us", large, testToken)
	removed := request(server, http.MethodDelete, "/v1/groups/photo?jid=12001@g.us", "", testToken)

	if put.Code != http.StatusOK || decode[string](t, put) != "photo-id" || removed.Code != http.StatusOK {
		t.Fatalf("unexpected photo responses: %d %d", put.Code, removed.Code)
	}
	if len(received) != 2 || len(received[0]) != len(large) || received[1] != nil {
		t.Fatal("expected a full image followed by a removal")
	}
	if response := request(server, http.MethodPut, "/v1/groups/photo?jid=invalid", "x", testToken); response.Code != http.StatusBadRequest {
		t.Fatalf("expected an invalid group to be rejected, got %d", response.Code)
	}
}

func TestChangeProfilePhotoTargetsTheLinkedAccount(t *testing.T) {
	var received [][]byte
	device := &fakeDevice{
		connected: true,
		fakeGroupCreation: fakeGroupCreation{photo: func(jid types.JID, avatar []byte) string {
			if !jid.IsEmpty() {
				t.Fatalf("expected no target, got %s", jid)
			}
			received = append(received, avatar)
			return "profile-id"
		}},
	}
	server := stubBridge(t, device, true).routes(testToken)

	put := request(server, http.MethodPut, "/v1/profile/photo", "jpeg", testToken)
	removed := request(server, http.MethodDelete, "/v1/profile/photo", "", testToken)

	if put.Code != http.StatusOK || decode[string](t, put) != "profile-id" || removed.Code != http.StatusOK {
		t.Fatalf("unexpected photo responses: %d %d", put.Code, removed.Code)
	}
	if len(received) != 2 || string(received[0]) != "jpeg" || received[1] != nil {
		t.Fatal("expected the image followed by a removal")
	}
	device.connected = false
	if response := request(server, http.MethodPut, "/v1/profile/photo", "jpeg", testToken); response.Code != http.StatusConflict {
		t.Fatalf("expected a disconnected client to be rejected, got %d", response.Code)
	}
}

func rawSendBody(t *testing.T, message *waE2E.Message, options map[string]any) string {
	t.Helper()
	encoded, err := proto.Marshal(message)
	if err != nil {
		t.Fatal(err)
	}
	body := map[string]any{"recipient": "15550100@s.whatsapp.net", "message": base64.StdEncoding.EncodeToString(encoded)}
	if options != nil {
		body["options"] = options
	}
	data, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}
