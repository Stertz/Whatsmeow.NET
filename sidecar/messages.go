package main

import (
	"context"
	"net/http"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waCommon"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/proto/waWeb"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
)

type messageOperations interface {
	BuildEdit(types.JID, types.MessageID, *waE2E.Message) *waE2E.Message
	BuildHistorySyncRequest(*types.MessageInfo, int) *waE2E.Message
	BuildMessageKey(types.JID, types.JID, types.MessageID) *waCommon.MessageKey
	BuildPollCreation(string, []string, int) *waE2E.Message
	BuildPollVote(context.Context, *types.MessageInfo, []string) (*waE2E.Message, error)
	BuildReaction(types.JID, types.JID, types.MessageID, string) *waE2E.Message
	BuildRevoke(types.JID, types.JID, types.MessageID) *waE2E.Message
	BuildUnavailableMessageRequest(types.JID, types.JID, string) *waE2E.Message
	DecryptComment(context.Context, *events.Message) (*waE2E.Message, error)
	DecryptPollVote(context.Context, *events.Message) (*waE2E.PollVoteMessage, error)
	DecryptReaction(context.Context, *events.Message) (*waE2E.ReactionMessage, error)
	DecryptSecretEncryptedMessage(context.Context, *events.Message) (*waE2E.Message, error)
	EncryptComment(context.Context, *types.MessageInfo, *waE2E.Message) (*waE2E.Message, error)
	EncryptPollVote(context.Context, *types.MessageInfo, *waE2E.PollVoteMessage) (*waE2E.PollUpdateMessage, error)
	EncryptReaction(context.Context, *types.MessageInfo, *waE2E.ReactionMessage) (*waE2E.EncReactionMessage, error)
	ParseWebMessage(types.JID, *waWeb.WebMessageInfo) (*events.Message, error)
	RevokeMessage(context.Context, types.JID, types.MessageID) (whatsmeow.SendResponse, error)
	SendPeerMessage(context.Context, *waE2E.Message) (whatsmeow.SendResponse, error)
	SendProtocolMessageReceipt(context.Context, types.MessageID, types.ReceiptType) error
	SendMediaRetryReceipt(context.Context, *types.MessageInfo, []byte) error
	SendHistorySyncServerErrorReceipt(context.Context, types.MessageID, []byte) error
}

// messageTarget identifies a message by chat, sender, and ID.
type messageTarget struct {
	Chat   string          `json:"chat"`
	Sender string          `json:"sender"`
	ID     types.MessageID `json:"id"`
}

func (target messageTarget) parse() (types.JID, types.JID, error) {
	chat, err := jidArgument(target.Chat)
	if err != nil {
		return chat, chat, err
	}
	sender, err := optionalJIDArgument(target.Sender)
	if err != nil || target.ID == "" {
		return chat, sender, badRequest("Provide a chat JID, an optional sender JID, and a message ID.")
	}
	return chat, sender, nil
}

// incomingMessage carries the parts of an events.Message that the decrypt operations read.
type incomingMessage struct {
	Info    types.MessageInfo `json:"info"`
	Message []byte            `json:"message"`
}

func (input incomingMessage) event() (*events.Message, error) {
	message, err := protobufArgument(input.Message, &waE2E.Message{})
	if err != nil {
		return nil, err
	}
	return &events.Message{Info: input.Info, Message: message}, nil
}

func (b *bridge) registerMessages(routes *http.ServeMux) {
	routes.HandleFunc("POST /v1/messages/build/edit", upstreamCall(b, false, func(_ context.Context, request struct {
		messageTarget
		Content []byte `json:"content"`
	}) (any, error) {
		chat, _, err := request.parse()
		if err != nil {
			return nil, err
		}
		content, err := protobufArgument(request.Content, &waE2E.Message{})
		if err != nil {
			return nil, err
		}
		return b.client.BuildEdit(chat, request.ID, content), nil
	}))
	routes.HandleFunc("POST /v1/messages/build/history-sync-request", upstreamCall(b, false, func(_ context.Context, request struct {
		Info  types.MessageInfo `json:"info"`
		Count int               `json:"count"`
	}) (any, error) {
		if request.Count < 1 {
			return nil, badRequest("Provide a positive message count.")
		}
		return b.client.BuildHistorySyncRequest(&request.Info, request.Count), nil
	}))
	routes.HandleFunc("POST /v1/messages/build/key", b.buildFromTarget(func(chat, sender types.JID, id types.MessageID) any {
		return b.client.BuildMessageKey(chat, sender, id)
	}))
	routes.HandleFunc("POST /v1/messages/build/revoke", b.buildFromTarget(func(chat, sender types.JID, id types.MessageID) any {
		return b.client.BuildRevoke(chat, sender, id)
	}))
	routes.HandleFunc("POST /v1/messages/build/unavailable-request", b.buildFromTarget(func(chat, sender types.JID, id types.MessageID) any {
		return b.client.BuildUnavailableMessageRequest(chat, sender, id)
	}))
	routes.HandleFunc("POST /v1/messages/build/reaction", upstreamCall(b, false, func(_ context.Context, request struct {
		messageTarget
		Reaction string `json:"reaction"`
	}) (any, error) {
		chat, sender, err := request.parse()
		if err != nil {
			return nil, err
		}
		return b.client.BuildReaction(chat, sender, request.ID, request.Reaction), nil
	}))
	routes.HandleFunc("POST /v1/messages/build/poll", upstreamCall(b, false, func(_ context.Context, request struct {
		Name                  string   `json:"name"`
		Options               []string `json:"options"`
		SelectableOptionCount int      `json:"selectableOptionCount"`
	}) (any, error) {
		if request.Name == "" || len(request.Options) < 2 || request.SelectableOptionCount < 0 ||
			request.SelectableOptionCount > len(request.Options) {
			return nil, badRequest("Provide a poll name, at least two options, and a valid selectable option count.")
		}
		return b.client.BuildPollCreation(request.Name, request.Options, request.SelectableOptionCount), nil
	}))
	routes.HandleFunc("POST /v1/messages/build/poll-vote", upstreamCall(b, false, func(ctx context.Context, request struct {
		Info    types.MessageInfo `json:"info"`
		Options []string          `json:"options"`
	}) (any, error) {
		return b.client.BuildPollVote(ctx, &request.Info, request.Options)
	}))
	routes.HandleFunc("POST /v1/messages/decrypt/comment", b.decrypt(func(ctx context.Context, message *events.Message) (any, error) {
		return b.client.DecryptComment(ctx, message)
	}))
	routes.HandleFunc("POST /v1/messages/decrypt/poll-vote", b.decrypt(func(ctx context.Context, message *events.Message) (any, error) {
		return b.client.DecryptPollVote(ctx, message)
	}))
	routes.HandleFunc("POST /v1/messages/decrypt/reaction", b.decrypt(func(ctx context.Context, message *events.Message) (any, error) {
		return b.client.DecryptReaction(ctx, message)
	}))
	routes.HandleFunc("POST /v1/messages/decrypt/secret", b.decrypt(func(ctx context.Context, message *events.Message) (any, error) {
		return b.client.DecryptSecretEncryptedMessage(ctx, message)
	}))
	routes.HandleFunc("POST /v1/messages/encrypt/comment", b.encrypt(func(ctx context.Context, info *types.MessageInfo, data []byte) (any, error) {
		comment, err := protobufArgument(data, &waE2E.Message{})
		if err != nil {
			return nil, err
		}
		return b.client.EncryptComment(ctx, info, comment)
	}))
	routes.HandleFunc("POST /v1/messages/encrypt/poll-vote", b.encrypt(func(ctx context.Context, info *types.MessageInfo, data []byte) (any, error) {
		vote, err := protobufArgument(data, &waE2E.PollVoteMessage{})
		if err != nil {
			return nil, err
		}
		return b.client.EncryptPollVote(ctx, info, vote)
	}))
	routes.HandleFunc("POST /v1/messages/encrypt/reaction", b.encrypt(func(ctx context.Context, info *types.MessageInfo, data []byte) (any, error) {
		reaction, err := protobufArgument(data, &waE2E.ReactionMessage{})
		if err != nil {
			return nil, err
		}
		return b.client.EncryptReaction(ctx, info, reaction)
	}))
	routes.HandleFunc("POST /v1/messages/parse-web", upstreamCall(b, false, func(_ context.Context, request struct {
		Chat       string `json:"chat"`
		WebMessage []byte `json:"webMessage"`
	}) (any, error) {
		chat, err := jidArgument(request.Chat)
		if err != nil {
			return nil, err
		}
		web, err := protobufArgument(request.WebMessage, &waWeb.WebMessageInfo{})
		if err != nil {
			return nil, err
		}
		message, err := b.client.ParseWebMessage(chat, web)
		if err != nil {
			return nil, badRequest("Whatsmeow could not parse the web message.")
		}
		return encodeClientEvent(message), nil
	}))
	routes.HandleFunc("POST /v1/messages/revoke", upstreamCall(b, true, func(ctx context.Context, request struct {
		Chat string          `json:"chat"`
		ID   types.MessageID `json:"id"`
	}) (any, error) {
		chat, err := jidArgument(request.Chat)
		if err != nil || request.ID == "" {
			return nil, badRequest("Provide a chat JID and a message ID.")
		}
		sent, err := b.client.RevokeMessage(ctx, chat, request.ID)
		return newSendResult(sent), err
	}))
	routes.HandleFunc("POST /v1/messages/peer", upstreamCall(b, true, func(ctx context.Context, request struct {
		Message []byte `json:"message"`
	}) (any, error) {
		message, err := protobufArgument(request.Message, &waE2E.Message{})
		if err != nil {
			return nil, err
		}
		sent, err := b.client.SendPeerMessage(ctx, message)
		return newSendResult(sent), err
	}))
	routes.HandleFunc("POST /v1/receipts/protocol", upstreamCall(b, true, func(ctx context.Context, request struct {
		ID   types.MessageID   `json:"id"`
		Type types.ReceiptType `json:"type"`
	}) (any, error) {
		if request.ID == "" {
			return nil, badRequest("Provide a message ID.")
		}
		return noResult(b.client.SendProtocolMessageReceipt(ctx, request.ID, request.Type))
	}))
	routes.HandleFunc("POST /v1/receipts/media-retry", upstreamCall(b, true, func(ctx context.Context, request struct {
		Info     types.MessageInfo `json:"info"`
		MediaKey []byte            `json:"mediaKey"`
	}) (any, error) {
		if request.Info.ID == "" || len(request.MediaKey) == 0 {
			return nil, badRequest("Provide the message information and media key.")
		}
		return noResult(b.client.SendMediaRetryReceipt(ctx, &request.Info, request.MediaKey))
	}))
	routes.HandleFunc("POST /v1/receipts/history-sync-error", upstreamCall(b, true, func(ctx context.Context, request struct {
		ID       types.MessageID `json:"id"`
		MediaKey []byte          `json:"mediaKey"`
	}) (any, error) {
		if request.ID == "" {
			return nil, badRequest("Provide a message ID.")
		}
		return noResult(b.client.SendHistorySyncServerErrorReceipt(ctx, request.ID, request.MediaKey))
	}))
}

func (b *bridge) buildFromTarget(build func(types.JID, types.JID, types.MessageID) any) http.HandlerFunc {
	return upstreamCall(b, false, func(_ context.Context, request messageTarget) (any, error) {
		chat, sender, err := request.parse()
		if err != nil {
			return nil, err
		}
		return build(chat, sender, request.ID), nil
	})
}

func (b *bridge) decrypt(operation func(context.Context, *events.Message) (any, error)) http.HandlerFunc {
	return upstreamCall(b, false, func(ctx context.Context, request incomingMessage) (any, error) {
		message, err := request.event()
		if err != nil {
			return nil, err
		}
		return operation(ctx, message)
	})
}

func (b *bridge) encrypt(operation func(context.Context, *types.MessageInfo, []byte) (any, error)) http.HandlerFunc {
	return upstreamCall(b, false, func(ctx context.Context, request struct {
		Info    types.MessageInfo `json:"info"`
		Message []byte            `json:"message"`
	}) (any, error) {
		if request.Info.ID == "" {
			return nil, badRequest("Provide the root message information.")
		}
		return operation(ctx, &request.Info, request.Message)
	})
}
