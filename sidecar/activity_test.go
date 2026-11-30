package main

import (
	"context"
	"net/http"
	"slices"
	"testing"
	"time"

	"go.mau.fi/whatsmeow/types"
)

func TestActivityRoutesForwardInputs(t *testing.T) {
	group := types.NewJID("12001", types.GroupServer)
	person := types.NewJID("100", types.HiddenUserServer)
	timestamp := time.Date(2026, 11, 29, 10, 0, 0, 0, time.UTC)
	device := &fakeDevice{
		connected: true,
		fakeActivity: fakeActivity{
			presence: func(state types.Presence) {
				if state != types.PresenceAvailable {
					t.Fatal("wrong availability")
				}
			},
			chatPresence: func(jid types.JID, state types.ChatPresence, media types.ChatPresenceMedia) {
				if jid != group || state != types.ChatPresenceComposing || media != types.ChatPresenceMediaAudio {
					t.Fatal("wrong chat presence")
				}
			},
			read: func(ids []types.MessageID, at time.Time, chat, sender types.JID, receipt []types.ReceiptType) {
				if !slices.Equal(ids, []types.MessageID{"m1"}) || !at.Equal(timestamp) ||
					chat != group || sender != person || !slices.Equal(receipt, []types.ReceiptType{types.ReceiptTypePlayed}) {
					t.Fatal("wrong read receipt")
				}
			},
			reject: func(caller types.JID, id string) {
				if caller != person || id != "call-1" {
					t.Fatal("wrong call rejection")
				}
			},
		},
	}
	handler := stubBridge(t, device, true).routes(testToken)
	id := request(handler, http.MethodPost, "/v1/messages/generate-id", "", testToken)
	if id.Code != http.StatusOK || decode[string](t, id) != "message-id" {
		t.Fatalf("unexpected message ID result: %d", id.Code)
	}
	for _, input := range []struct{ path, body string }{
		{"/v1/connection/reset", ""},
		{"/v1/presence", `{"state":"available"}`},
		{"/v1/chats/presence", `{"chatJid":"12001@g.us","state":"composing","media":"audio"}`},
		{"/v1/messages/read", `{"chatJid":"12001@g.us","senderJid":"100@lid","ids":["m1"],"timestamp":"2026-11-29T10:00:00Z","receiptType":"played"}`},
		{"/v1/calls/reject", `{"callerJid":"100@lid","callId":"call-1"}`},
	} {
		response := request(handler, http.MethodPost, input.path, input.body, testToken)
		if response.Code != http.StatusNoContent {
			t.Fatalf("unexpected %s response: %d", input.path, response.Code)
		}
	}
	if !device.reset {
		t.Fatal("reset did not reach Whatsmeow")
	}
}

func TestActivityRejectsInvalidInput(t *testing.T) {
	handler := stubBridge(t, &fakeDevice{connected: true}, true).routes(testToken)
	for _, input := range []struct{ path, body string }{
		{"/v1/presence", `{"state":"wrong"}`},
		{"/v1/chats/presence", `{"chatJid":"12001@g.us","state":"composing","media":"unknown"}`},
		{"/v1/messages/read", `{"chatJid":"12001@g.us","ids":[]}`},
		{"/v1/calls/reject", `{"callerJid":"missing-server","callId":"call-1"}`},
	} {
		response := request(handler, http.MethodPost, input.path, input.body, testToken)
		if response.Code != http.StatusBadRequest {
			t.Fatalf("unexpected %s status: %d", input.path, response.Code)
		}
	}
}

type fakeActivity struct {
	reset        bool
	presence     func(types.Presence)
	chatPresence func(types.JID, types.ChatPresence, types.ChatPresenceMedia)
	read         func([]types.MessageID, time.Time, types.JID, types.JID, []types.ReceiptType)
	reject       func(types.JID, string)
}

func (f *fakeActivity) GenerateMessageID() types.MessageID { return "message-id" }

func (f *fakeActivity) ResetConnection() {
	f.reset = true
}

func (f *fakeActivity) SendPresence(_ context.Context, state types.Presence) error {
	f.presence(state)
	return nil
}

func (f *fakeActivity) SendChatPresence(_ context.Context, chat types.JID, state types.ChatPresence, media types.ChatPresenceMedia) error {
	f.chatPresence(chat, state, media)
	return nil
}

func (f *fakeActivity) MarkRead(_ context.Context, ids []types.MessageID, at time.Time, chat, sender types.JID, receipt ...types.ReceiptType) error {
	f.read(ids, at, chat, sender, receipt)
	return nil
}

func (f *fakeActivity) RejectCall(_ context.Context, caller types.JID, id string) error {
	f.reject(caller, id)
	return nil
}
