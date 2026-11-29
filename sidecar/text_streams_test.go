package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	"google.golang.org/protobuf/proto"
)

func TestWatchTextMessagesReceivesEventsWithoutBlockingOperations(t *testing.T) {
	b := stubBridge(t, &fakeDevice{}, false)
	server := httptest.NewServer(b.routes(testToken))
	defer server.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	watch, err := http.NewRequestWithContext(ctx, http.MethodGet, server.URL+"/v1/events/messages/text", nil)
	if err != nil {
		t.Fatal(err)
	}
	watch.Header.Set("Authorization", "Bearer "+testToken)
	response, err := server.Client().Do(watch)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK || response.Header.Get("Content-Type") != "application/x-ndjson" {
		t.Fatalf("unexpected stream response: %d", response.StatusCode)
	}

	status := request(b.routes(testToken), http.MethodGet, "/v1/status", "", testToken)
	if status.Code != http.StatusOK {
		t.Fatalf("expected an independent status request to succeed, got %d", status.Code)
	}

	input := incomingTestMessage(&waE2E.Message{ExtendedTextMessage: &waE2E.ExtendedTextMessage{Text: proto.String("Hello")}})
	b.textStreams.publish(input)
	var result textMessage
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		t.Fatal(err)
	}
	if result != (textMessage{"message-id", "12001@g.us", "15550100@s.whatsapp.net", "Hello", false, input.Info.Timestamp}) {
		t.Fatalf("unexpected text event: %+v", result)
	}
}

func TestTextStreamIgnoresNonTextAndClosesSlowSubscriber(t *testing.T) {
	var streams textStreams
	slow := streams.subscribe()
	fast := streams.subscribe()
	defer streams.unsubscribe(fast)

	streams.publish(incomingTestMessage(nil))
	select {
	case <-fast:
		t.Fatal("a non-text message reached the stream")
	default:
	}
	for range textStreamBuffer + 1 {
		streams.publish(incomingTestMessage(&waE2E.Message{Conversation: proto.String("Hello")}))
		select {
		case item := <-fast:
			if item.Text != "Hello" {
				t.Fatalf("unexpected text: %q", item.Text)
			}
		default:
			t.Fatal("an active subscriber lost a message")
		}
	}
	for range textStreamBuffer {
		<-slow
	}
	if _, open := <-slow; open {
		t.Fatal("expected a slow subscriber to be disconnected")
	}
}

func incomingTestMessage(payload *waE2E.Message) *events.Message {
	return &events.Message{
		Info: types.MessageInfo{
			MessageSource: types.MessageSource{
				Chat:   types.NewJID("12001", types.GroupServer),
				Sender: types.NewJID("15550100", types.DefaultUserServer),
			},
			ID:        "message-id",
			Timestamp: time.Date(2026, 11, 29, 10, 0, 0, 0, time.UTC),
		},
		Message: payload,
	}
}
