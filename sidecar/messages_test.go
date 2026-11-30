package main

import (
	"context"
	"encoding/base64"
	"errors"
	"net/http"
	"testing"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waCommon"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/proto/waWeb"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	"google.golang.org/protobuf/proto"
)

func encoded(t *testing.T, message proto.Message) string {
	t.Helper()
	data, err := proto.Marshal(message)
	if err != nil {
		t.Fatal(err)
	}
	return base64.StdEncoding.EncodeToString(data)
}

func TestMessageOperationsForwardArgumentsAndProjectResults(t *testing.T) {
	text := &waE2E.Message{Conversation: proto.String("Hello")}
	info := types.MessageInfo{
		MessageSource: types.MessageSource{Chat: testGroup, Sender: testUser, IsGroup: true},
		ID:            "root", Timestamp: testTime,
	}
	const infoJSON = `{"chat":"12001@g.us","sender":"15550100@s.whatsapp.net","isGroup":true,"id":"root","timestamp":"2026-11-29T10:00:00Z"}`
	vote := &waE2E.PollVoteMessage{SelectedOptions: [][]byte{{1}}}
	reaction := &waE2E.ReactionMessage{Text: proto.String("like")}
	sent := whatsmeow.SendResponse{ID: "sent", Timestamp: testTime, Chat: testGroup}
	runUpstreamCases(t, []upstreamCase{
		{
			name: "edit", method: http.MethodPost, path: "/v1/messages/build/edit",
			body:     `{"chat":"12001@g.us","id":"m","content":"` + encoded(t, text) + `"}`,
			upstream: "BuildEdit", result: text, response: `"protobufType":"WAWebProtobufsE2E.Message"`,
		},
		{
			name: "history sync request", method: http.MethodPost, path: "/v1/messages/build/history-sync-request",
			body: `{"info":` + infoJSON + `,"count":50}`, upstream: "BuildHistorySyncRequest",
			arguments: []any{info, 50}, result: text,
		},
		{
			name: "message key", method: http.MethodPost, path: "/v1/messages/build/key",
			body: `{"chat":"12001@g.us","sender":"15550100@s.whatsapp.net","id":"m"}`, upstream: "BuildMessageKey",
			arguments: []any{testGroup, testUser, types.MessageID("m")}, result: &waCommon.MessageKey{ID: proto.String("m")},
			response: `"protobufType":"WACommon.MessageKey"`,
		},
		{
			name: "revoke builder", method: http.MethodPost, path: "/v1/messages/build/revoke",
			body: `{"chat":"12001@g.us","id":"m"}`, upstream: "BuildRevoke",
			arguments: []any{testGroup, types.JID{}, types.MessageID("m")}, result: text,
		},
		{
			name: "unavailable request", method: http.MethodPost, path: "/v1/messages/build/unavailable-request",
			body: `{"chat":"12001@g.us","sender":"15550100@s.whatsapp.net","id":"m"}`, upstream: "BuildUnavailableMessageRequest",
			arguments: []any{testGroup, testUser, "m"}, result: text,
		},
		{
			name: "reaction builder", method: http.MethodPost, path: "/v1/messages/build/reaction",
			body: `{"chat":"12001@g.us","sender":"15550100@s.whatsapp.net","id":"m","reaction":"like"}`, upstream: "BuildReaction",
			arguments: []any{testGroup, testUser, types.MessageID("m"), "like"}, result: text,
		},
		{
			name: "poll", method: http.MethodPost, path: "/v1/messages/build/poll",
			body: `{"name":"Lunch?","options":["Yes","No"],"selectableOptionCount":1}`, upstream: "BuildPollCreation",
			arguments: []any{"Lunch?", []string{"Yes", "No"}, 1}, result: text,
		},
		{
			name: "poll vote", method: http.MethodPost, path: "/v1/messages/build/poll-vote",
			body: `{"info":` + infoJSON + `,"options":["Yes"]}`, upstream: "BuildPollVote",
			arguments: []any{info, []string{"Yes"}}, result: text,
		},
		{
			name: "decrypt comment", method: http.MethodPost, path: "/v1/messages/decrypt/comment",
			body: `{"info":` + infoJSON + `,"message":"` + encoded(t, text) + `"}`, upstream: "DecryptComment",
			arguments: []any{info, "Hello"}, result: text,
		},
		{
			name: "decrypt poll vote", method: http.MethodPost, path: "/v1/messages/decrypt/poll-vote",
			body: `{"info":` + infoJSON + `,"message":"` + encoded(t, text) + `"}`, upstream: "DecryptPollVote",
			result: vote, response: `"protobufType":"WAWebProtobufsE2E.PollVoteMessage"`,
		},
		{
			name: "decrypt reaction", method: http.MethodPost, path: "/v1/messages/decrypt/reaction",
			body: `{"info":` + infoJSON + `,"message":"` + encoded(t, text) + `"}`, upstream: "DecryptReaction", result: reaction,
		},
		{
			name: "decrypt secret", method: http.MethodPost, path: "/v1/messages/decrypt/secret",
			body: `{"info":` + infoJSON + `,"message":"` + encoded(t, text) + `"}`, upstream: "DecryptSecretEncryptedMessage", result: text,
		},
		{
			name: "encrypt comment", method: http.MethodPost, path: "/v1/messages/encrypt/comment",
			body: `{"info":` + infoJSON + `,"message":"` + encoded(t, text) + `"}`, upstream: "EncryptComment",
			arguments: []any{info, "Hello"}, result: text,
		},
		{
			name: "encrypt poll vote", method: http.MethodPost, path: "/v1/messages/encrypt/poll-vote",
			body: `{"info":` + infoJSON + `,"message":"` + encoded(t, vote) + `"}`, upstream: "EncryptPollVote",
			result: &waE2E.PollUpdateMessage{}, response: `"protobufType":"WAWebProtobufsE2E.PollUpdateMessage"`,
		},
		{
			name: "encrypt reaction", method: http.MethodPost, path: "/v1/messages/encrypt/reaction",
			body: `{"info":` + infoJSON + `,"message":"` + encoded(t, reaction) + `"}`, upstream: "EncryptReaction",
			result: &waE2E.EncReactionMessage{}, response: `"protobufType":"WAWebProtobufsE2E.EncReactionMessage"`,
		},
		{
			name: "parse web message", method: http.MethodPost, path: "/v1/messages/parse-web",
			body:     `{"chat":"12001@g.us","webMessage":"` + encoded(t, &waWeb.WebMessageInfo{Key: &waCommon.MessageKey{ID: proto.String("m")}}) + `"}`,
			upstream: "ParseWebMessage", result: &events.Message{Info: info, Message: text}, response: `"Type":"Message"`,
		},
		{
			name: "revoke", method: http.MethodPost, path: "/v1/messages/revoke", body: `{"chat":"12001@g.us","id":"m"}`,
			upstream: "RevokeMessage", arguments: []any{testGroup, types.MessageID("m")}, result: sent, response: `"ID":"sent"`,
		},
		{
			name: "peer", method: http.MethodPost, path: "/v1/messages/peer", body: `{"message":"` + encoded(t, text) + `"}`,
			upstream: "SendPeerMessage", arguments: []any{"Hello"}, result: sent, response: `"Chat":"12001@g.us"`,
		},
		{
			name: "protocol receipt", method: http.MethodPost, path: "/v1/receipts/protocol", body: `{"id":"m","type":"hist_sync"}`,
			upstream: "SendProtocolMessageReceipt", arguments: []any{types.MessageID("m"), types.ReceiptTypeHistorySync},
			status: http.StatusNoContent,
		},
		{
			name: "media retry receipt", method: http.MethodPost, path: "/v1/receipts/media-retry",
			body: `{"info":` + infoJSON + `,"mediaKey":"AQ=="}`, upstream: "SendMediaRetryReceipt",
			arguments: []any{info, []byte{1}}, status: http.StatusNoContent,
		},
		{
			name: "history sync error receipt", method: http.MethodPost, path: "/v1/receipts/history-sync-error",
			body: `{"id":"m","mediaKey":"AQ=="}`, upstream: "SendHistorySyncServerErrorReceipt",
			arguments: []any{types.MessageID("m"), []byte{1}}, status: http.StatusNoContent,
		},
	})
}

func TestMessageOperationsRejectInvalidInput(t *testing.T) {
	const info = `{"chat":"12001@g.us","id":"root"}`
	runRejectedCases(t, true, map[string][3]string{
		"edit invalid chat":     {http.MethodPost, "/v1/messages/build/edit", `{"chat":"bad","id":"m"}`},
		"edit missing content":  {http.MethodPost, "/v1/messages/build/edit", `{"chat":"12001@g.us","id":"m"}`},
		"history without count": {http.MethodPost, "/v1/messages/build/history-sync-request", `{"info":` + info + `}`},
		"key without ID":        {http.MethodPost, "/v1/messages/build/key", `{"chat":"12001@g.us"}`},
		"key invalid sender":    {http.MethodPost, "/v1/messages/build/key", `{"chat":"12001@g.us","sender":"bad","id":"m"}`},
		"reaction invalid":      {http.MethodPost, "/v1/messages/build/reaction", `{"chat":"bad","id":"m"}`},
		"poll one option":       {http.MethodPost, "/v1/messages/build/poll", `{"name":"Q","options":["A"]}`},
		"poll too selectable":   {http.MethodPost, "/v1/messages/build/poll", `{"name":"Q","options":["A","B"],"selectableOptionCount":3}`},
		"decrypt no message":    {http.MethodPost, "/v1/messages/decrypt/reaction", `{"info":` + info + `}`},
		"decrypt bad message":   {http.MethodPost, "/v1/messages/decrypt/comment", `{"info":` + info + `,"message":"/w=="}`},
		"encrypt without info":  {http.MethodPost, "/v1/messages/encrypt/reaction", `{"message":""}`},
		"encrypt bad comment":   {http.MethodPost, "/v1/messages/encrypt/comment", `{"info":` + info + `}`},
		"encrypt bad vote":      {http.MethodPost, "/v1/messages/encrypt/poll-vote", `{"info":` + info + `}`},
		"encrypt bad reaction":  {http.MethodPost, "/v1/messages/encrypt/reaction", `{"info":` + info + `}`},
		"parse invalid chat":    {http.MethodPost, "/v1/messages/parse-web", `{"chat":"bad"}`},
		"parse missing message": {http.MethodPost, "/v1/messages/parse-web", `{"chat":"12001@g.us"}`},
		"revoke without ID":     {http.MethodPost, "/v1/messages/revoke", `{"chat":"12001@g.us"}`},
		"peer missing message":  {http.MethodPost, "/v1/messages/peer", `{}`},
		"protocol without ID":   {http.MethodPost, "/v1/receipts/protocol", `{}`},
		"retry without key":     {http.MethodPost, "/v1/receipts/media-retry", `{"info":` + info + `}`},
		"history error no ID":   {http.MethodPost, "/v1/receipts/history-sync-error", `{}`},
		"unknown info field":    {http.MethodPost, "/v1/messages/build/poll-vote", `{"info":{"unknown":1}}`},
	})
	device := &fakeDevice{connected: true}
	device.err = errors.New("parse failed")
	response := request(stubBridge(t, device, true).routes(testToken), http.MethodPost, "/v1/messages/parse-web",
		`{"chat":"12001@g.us","webMessage":""}`, testToken)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("expected a parse failure to be a bad request, got %d", response.Code)
	}
}

func (f *fakeUpstream) BuildEdit(chat types.JID, id types.MessageID, content *waE2E.Message) *waE2E.Message {
	result, _ := fakeReturn[*waE2E.Message](f, "BuildEdit", chat, id, content.GetConversation())
	return result
}

func (f *fakeUpstream) BuildHistorySyncRequest(info *types.MessageInfo, count int) *waE2E.Message {
	result, _ := fakeReturn[*waE2E.Message](f, "BuildHistorySyncRequest", *info, count)
	return result
}

func (f *fakeUpstream) BuildMessageKey(chat, sender types.JID, id types.MessageID) *waCommon.MessageKey {
	result, _ := fakeReturn[*waCommon.MessageKey](f, "BuildMessageKey", chat, sender, id)
	return result
}

func (f *fakeUpstream) BuildPollCreation(name string, options []string, selectable int) *waE2E.Message {
	result, _ := fakeReturn[*waE2E.Message](f, "BuildPollCreation", name, options, selectable)
	return result
}

func (f *fakeUpstream) BuildPollVote(_ context.Context, info *types.MessageInfo, options []string) (*waE2E.Message, error) {
	return fakeReturn[*waE2E.Message](f, "BuildPollVote", *info, options)
}

func (f *fakeUpstream) BuildReaction(chat, sender types.JID, id types.MessageID, reaction string) *waE2E.Message {
	result, _ := fakeReturn[*waE2E.Message](f, "BuildReaction", chat, sender, id, reaction)
	return result
}

func (f *fakeUpstream) BuildRevoke(chat, sender types.JID, id types.MessageID) *waE2E.Message {
	result, _ := fakeReturn[*waE2E.Message](f, "BuildRevoke", chat, sender, id)
	return result
}

func (f *fakeUpstream) BuildUnavailableMessageRequest(chat, sender types.JID, id string) *waE2E.Message {
	result, _ := fakeReturn[*waE2E.Message](f, "BuildUnavailableMessageRequest", chat, sender, id)
	return result
}

func (f *fakeUpstream) DecryptComment(_ context.Context, message *events.Message) (*waE2E.Message, error) {
	return fakeReturn[*waE2E.Message](f, "DecryptComment", message.Info, message.Message.GetConversation())
}

func (f *fakeUpstream) DecryptPollVote(_ context.Context, message *events.Message) (*waE2E.PollVoteMessage, error) {
	return fakeReturn[*waE2E.PollVoteMessage](f, "DecryptPollVote", message.Info)
}

func (f *fakeUpstream) DecryptReaction(_ context.Context, message *events.Message) (*waE2E.ReactionMessage, error) {
	return fakeReturn[*waE2E.ReactionMessage](f, "DecryptReaction", message.Info)
}

func (f *fakeUpstream) DecryptSecretEncryptedMessage(_ context.Context, message *events.Message) (*waE2E.Message, error) {
	return fakeReturn[*waE2E.Message](f, "DecryptSecretEncryptedMessage", message.Info)
}

func (f *fakeUpstream) EncryptComment(_ context.Context, info *types.MessageInfo, comment *waE2E.Message) (*waE2E.Message, error) {
	return fakeReturn[*waE2E.Message](f, "EncryptComment", *info, comment.GetConversation())
}

func (f *fakeUpstream) EncryptPollVote(
	_ context.Context, info *types.MessageInfo, vote *waE2E.PollVoteMessage,
) (*waE2E.PollUpdateMessage, error) {
	return fakeReturn[*waE2E.PollUpdateMessage](f, "EncryptPollVote", *info, len(vote.GetSelectedOptions()))
}

func (f *fakeUpstream) EncryptReaction(
	_ context.Context, info *types.MessageInfo, reaction *waE2E.ReactionMessage,
) (*waE2E.EncReactionMessage, error) {
	return fakeReturn[*waE2E.EncReactionMessage](f, "EncryptReaction", *info, reaction.GetText())
}

func (f *fakeUpstream) ParseWebMessage(chat types.JID, web *waWeb.WebMessageInfo) (*events.Message, error) {
	return fakeReturn[*events.Message](f, "ParseWebMessage", chat, web.GetKey().GetID())
}

func (f *fakeUpstream) RevokeMessage(_ context.Context, chat types.JID, id types.MessageID) (whatsmeow.SendResponse, error) {
	return fakeReturn[whatsmeow.SendResponse](f, "RevokeMessage", chat, id)
}

func (f *fakeUpstream) SendPeerMessage(_ context.Context, message *waE2E.Message) (whatsmeow.SendResponse, error) {
	return fakeReturn[whatsmeow.SendResponse](f, "SendPeerMessage", message.GetConversation())
}

func (f *fakeUpstream) SendProtocolMessageReceipt(_ context.Context, id types.MessageID, receipt types.ReceiptType) error {
	_, err := fakeReturn[any](f, "SendProtocolMessageReceipt", id, receipt)
	return err
}

func (f *fakeUpstream) SendMediaRetryReceipt(_ context.Context, info *types.MessageInfo, key []byte) error {
	_, err := fakeReturn[any](f, "SendMediaRetryReceipt", *info, key)
	return err
}

func (f *fakeUpstream) SendHistorySyncServerErrorReceipt(_ context.Context, id types.MessageID, key []byte) error {
	_, err := fakeReturn[any](f, "SendHistorySyncServerErrorReceipt", id, key)
	return err
}

// fullMessageInfoJSON is the exact form that the .NET WhatsAppMessageInfo record serializes.
const fullMessageInfoJSON = `{"chat":"12001@g.us","sender":"15550100@s.whatsapp.net","isFromMe":true,"isGroup":true,` +
	`"addressingMode":"lid","senderAlt":"100@lid","recipientAlt":"","broadcastListOwner":null,` +
	`"broadcastRecipients":[{"lid":"100@lid","pn":"15550100@s.whatsapp.net"}],"id":"root","serverId":5,"type":"text",` +
	`"pushName":"Casey","timestamp":"2026-11-29T10:00:00+00:00","category":null,"multicast":false,"mediaType":null,"edit":"1",` +
	`"msgBotInfo":{"editType":null,"editTargetId":null,"editSenderTimestampMs":null,"clientThreadId":"t"},` +
	`"msgMetaInfo":{"targetId":"x","targetSender":null,"targetChat":null,"deprecatedLidSession":true,"threadMessageId":null,` +
	`"threadMessageSenderJid":null},"isNewsletterStatus":false,"deviceSentMeta":{"destinationJid":"15550101@s.whatsapp.net","phash":"h"}}`

func TestMessageInfoContractAcceptsTheDotNetForm(t *testing.T) {
	device := &fakeDevice{connected: true}
	response := request(stubBridge(t, device, true).routes(testToken), http.MethodPost, "/v1/messages/build/history-sync-request",
		`{"info":`+fullMessageInfoJSON+`,"count":1}`, testToken)
	if response.Code != http.StatusOK {
		t.Fatalf("expected the .NET message info to be accepted, got %d %s", response.Code, response.Body.String())
	}
	info := device.calls["BuildHistorySyncRequest"][0].(types.MessageInfo)
	if info.Chat != testGroup || info.Sender != testUser || !info.IsFromMe || info.AddressingMode != types.AddressingModeLID ||
		info.SenderAlt != testLID || len(info.BroadcastRecipients) != 1 || info.BroadcastRecipients[0].PN != testUser ||
		info.ID != "root" || info.ServerID != 5 || info.PushName != "Casey" || !info.Timestamp.Equal(testTime) ||
		info.Edit != types.EditAttributeMessageEdit || info.MsgBotInfo.ClientThreadID != "t" || info.MsgMetaInfo.TargetID != "x" ||
		!*info.MsgMetaInfo.DeprecatedLIDSession || info.DeviceSentMeta.Phash != "h" {
		t.Fatalf("unexpected message info: %+v", info)
	}
}
