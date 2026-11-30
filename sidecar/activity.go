package main

import (
	"context"
	"net/http"
	"time"

	"go.mau.fi/whatsmeow/types"
)

type clientActivity interface {
	GenerateMessageID() types.MessageID
	ResetConnection()
	SendPresence(context.Context, types.Presence) error
	SendChatPresence(context.Context, types.JID, types.ChatPresence, types.ChatPresenceMedia) error
	MarkRead(context.Context, []types.MessageID, time.Time, types.JID, types.JID, ...types.ReceiptType) error
	RejectCall(context.Context, types.JID, string) error
}

func (b *bridge) registerActivity(routes *http.ServeMux) {
	routes.HandleFunc("POST /v1/messages/generate-id", b.generateMessageID)
	routes.HandleFunc("POST /v1/connection/reset", b.resetConnection)
	routes.HandleFunc("POST /v1/presence", b.sendPresence)
	routes.HandleFunc("POST /v1/chats/presence", b.sendChatPresence)
	routes.HandleFunc("POST /v1/messages/read", b.markRead)
	routes.HandleFunc("POST /v1/calls/reject", b.rejectCall)
}

func (b *bridge) generateMessageID(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, b.client.GenerateMessageID())
}

func (b *bridge) resetConnection(w http.ResponseWriter, _ *http.Request) {
	b.client.ResetConnection()
	w.WriteHeader(http.StatusNoContent)
}

func (b *bridge) sendPresence(w http.ResponseWriter, r *http.Request) {
	var request struct {
		State types.Presence `json:"state"`
	}
	if !decodeRequest(w, r, 65536, &request) {
		return
	}
	if request.State != types.PresenceAvailable && request.State != types.PresenceUnavailable {
		http.Error(w, "Provide a supported presence state.", http.StatusBadRequest)
		return
	}
	if b.requireConnected(w) {
		activityResult(w, b.client.SendPresence(r.Context(), request.State))
	}
}

func (b *bridge) sendChatPresence(w http.ResponseWriter, r *http.Request) {
	var request struct {
		ChatJID string                  `json:"chatJid"`
		State   types.ChatPresence      `json:"state"`
		Media   types.ChatPresenceMedia `json:"media"`
	}
	if !decodeRequest(w, r, 65536, &request) {
		return
	}
	if (request.State != types.ChatPresenceComposing && request.State != types.ChatPresencePaused) ||
		(request.Media != types.ChatPresenceMediaText && request.Media != types.ChatPresenceMediaAudio) {
		http.Error(w, "Provide a supported chat presence state and medium.", http.StatusBadRequest)
		return
	}
	chat, ok := parseAddress(w, request.ChatJID)
	if ok && b.requireConnected(w) {
		activityResult(w, b.client.SendChatPresence(r.Context(), chat, request.State, request.Media))
	}
}

func (b *bridge) markRead(w http.ResponseWriter, r *http.Request) {
	var request struct {
		ChatJID   string             `json:"chatJid"`
		SenderJID string             `json:"senderJid"`
		IDs       []string           `json:"ids"`
		Timestamp *time.Time         `json:"timestamp"`
		Receipt   *types.ReceiptType `json:"receiptType"`
	}
	if !decodeRequest(w, r, 65536, &request) {
		return
	}
	if len(request.IDs) == 0 || request.Timestamp == nil {
		http.Error(w, "Provide message IDs and a timestamp.", http.StatusBadRequest)
		return
	}
	for _, id := range request.IDs {
		if id == "" {
			http.Error(w, "Provide valid message IDs.", http.StatusBadRequest)
			return
		}
	}
	chat, ok := parseAddress(w, request.ChatJID)
	if !ok {
		return
	}
	var sender types.JID
	if request.SenderJID != "" {
		sender, ok = parseAddress(w, request.SenderJID)
		if !ok {
			return
		}
	}
	if !b.requireConnected(w) {
		return
	}

	var override []types.ReceiptType
	if request.Receipt != nil {
		override = []types.ReceiptType{*request.Receipt}
	}
	activityResult(w, b.client.MarkRead(r.Context(), request.IDs, *request.Timestamp, chat, sender, override...))
}

func (b *bridge) rejectCall(w http.ResponseWriter, r *http.Request) {
	var request struct {
		CallerJID string `json:"callerJid"`
		CallID    string `json:"callId"`
	}
	if !decodeRequest(w, r, 65536, &request) {
		return
	}
	if request.CallID == "" {
		http.Error(w, "Provide the call ID.", http.StatusBadRequest)
		return
	}
	caller, ok := parseAddress(w, request.CallerJID)
	if ok && b.requireConnected(w) {
		activityResult(w, b.client.RejectCall(r.Context(), caller, request.CallID))
	}
}

func parseAddress(w http.ResponseWriter, value string) (types.JID, bool) {
	jid, err := types.ParseJID(value)
	if err != nil || jid.User == "" || jid.Server == "" {
		http.Error(w, "Provide a JID with a user and server.", http.StatusBadRequest)
		return types.JID{}, false
	}
	return jid, true
}

func activityResult(w http.ResponseWriter, err error) {
	if err != nil {
		http.Error(w, "Whatsmeow could not complete the requested operation.", http.StatusBadGateway)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
