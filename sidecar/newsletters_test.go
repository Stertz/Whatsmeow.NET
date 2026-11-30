package main

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"go.mau.fi/util/jsontime"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
	"google.golang.org/protobuf/proto"
)

var testNewsletter = types.NewJID("120363000000000001", types.NewsletterServer)

func TestNewsletterOperationsForwardArgumentsAndProjectResults(t *testing.T) {
	metadata := &types.NewsletterMetadata{
		ID:    testNewsletter,
		State: types.WrappedNewsletterState{Type: "active"},
		ThreadMeta: types.NewsletterThreadMetadata{
			CreationTime: jsontime.UnixString{Time: testTime}, Name: types.NewsletterText{Text: "News"}, SubscriberCount: 3,
		},
		ViewerMeta: &types.NewsletterViewerMetadata{Mute: types.NewsletterMuteOff, Role: types.NewsletterRoleOwner},
	}
	message := []*types.NewsletterMessage{{
		MessageServerID: 7, MessageID: "m", Timestamp: testTime, ReactionCounts: map[string]int{"like": 2},
		Message: &waE2E.Message{Conversation: proto.String("Hello")},
	}}
	runUpstreamCases(t, []upstreamCase{
		{
			name: "create", method: http.MethodPost, path: "/v1/newsletters",
			body: `{"name":"News","description":"About","picture":"AQ=="}`, upstream: "CreateNewsletter",
			arguments: []any{whatsmeow.CreateNewsletterParams{Name: "News", Description: "About", Picture: []byte{1}}},
			result:    metadata, response: `"CreationTime":"2026-11-29T10:00:00Z"`,
		},
		{
			name: "follow", method: http.MethodPost, path: "/v1/newsletters/follow", body: `{"jid":"120363000000000001@newsletter"}`,
			upstream: "FollowNewsletter", arguments: []any{testNewsletter}, status: http.StatusNoContent,
		},
		{
			name: "unfollow", method: http.MethodPost, path: "/v1/newsletters/unfollow", body: `{"jid":"120363000000000001@newsletter"}`,
			upstream: "UnfollowNewsletter", arguments: []any{testNewsletter}, status: http.StatusNoContent,
		},
		{
			name: "info", method: http.MethodPost, path: "/v1/newsletters/info", body: `{"jid":"120363000000000001@newsletter"}`,
			upstream: "GetNewsletterInfo", arguments: []any{testNewsletter}, result: metadata, response: `"Role":"owner"`,
		},
		{
			name: "info from invite", method: http.MethodPost, path: "/v1/newsletters/info-from-invite", body: `{"key":"invite"}`,
			upstream: "GetNewsletterInfoWithInvite", arguments: []any{"invite"}, result: metadata, response: `"SubscriberCount":3`,
		},
		{
			name: "messages", method: http.MethodPost, path: "/v1/newsletters/messages",
			body: `{"jid":"120363000000000001@newsletter","count":10,"before":20}`, upstream: "GetNewsletterMessages",
			arguments: []any{testNewsletter, whatsmeow.GetNewsletterMessagesParams{Count: 10, Before: 20}},
			result:    message, response: `"ReactionCounts":{"like":2}`,
		},
		{
			name: "updates", method: http.MethodPost, path: "/v1/newsletters/message-updates",
			body:      `{"jid":"120363000000000001@newsletter","count":5,"since":"2026-11-29T10:00:00Z","after":3}`,
			upstream:  "GetNewsletterMessageUpdates",
			arguments: []any{testNewsletter, whatsmeow.GetNewsletterUpdatesParams{Count: 5, Since: testTime, After: 3}},
			result:    message, response: `"protobufType":"WAWebProtobufsE2E.Message"`,
		},
		{
			name: "updates without since", method: http.MethodPost, path: "/v1/newsletters/message-updates",
			body: `{"jid":"120363000000000001@newsletter"}`, upstream: "GetNewsletterMessageUpdates",
			arguments: []any{testNewsletter, whatsmeow.GetNewsletterUpdatesParams{}}, result: []*types.NewsletterMessage{}, response: `[]`,
		},
		{
			name: "subscribed", method: http.MethodGet, path: "/v1/newsletters", upstream: "GetSubscribedNewsletters",
			arguments: []any{}, result: []*types.NewsletterMetadata{metadata}, response: `"Text":"News"`,
		},
		{
			name: "viewed", method: http.MethodPost, path: "/v1/newsletters/viewed",
			body: `{"jid":"120363000000000001@newsletter","serverIds":[1,2]}`, upstream: "NewsletterMarkViewed",
			arguments: []any{testNewsletter, []types.MessageServerID{1, 2}}, status: http.StatusNoContent,
		},
		{
			name: "reaction", method: http.MethodPost, path: "/v1/newsletters/reaction",
			body:     `{"jid":"120363000000000001@newsletter","serverId":7,"reaction":"like","messageId":"r"}`,
			upstream: "NewsletterSendReaction", arguments: []any{testNewsletter, types.MessageServerID(7), "like", types.MessageID("r")},
			status: http.StatusNoContent,
		},
		{
			name: "live updates", method: http.MethodPost, path: "/v1/newsletters/live-updates",
			body: `{"jid":"120363000000000001@newsletter"}`, upstream: "NewsletterSubscribeLiveUpdates",
			arguments: []any{testNewsletter}, result: 5 * time.Minute, response: `300000000000`,
		},
		{
			name: "mute", method: http.MethodPost, path: "/v1/newsletters/mute", body: `{"jid":"120363000000000001@newsletter","mute":true}`,
			upstream: "NewsletterToggleMute", arguments: []any{testNewsletter, true}, status: http.StatusNoContent,
		},
	})
}

func TestNewsletterOperationsRejectInvalidInput(t *testing.T) {
	runRejectedCases(t, true, map[string][3]string{
		"create without name": {http.MethodPost, "/v1/newsletters", `{}`},
		"follow invalid":      {http.MethodPost, "/v1/newsletters/follow", `{"jid":"bad"}`},
		"info invalid":        {http.MethodPost, "/v1/newsletters/info", `{}`},
		"missing invite":      {http.MethodPost, "/v1/newsletters/info-from-invite", `{}`},
		"messages invalid":    {http.MethodPost, "/v1/newsletters/messages", `{"jid":"bad"}`},
		"updates invalid":     {http.MethodPost, "/v1/newsletters/message-updates", `{}`},
		"viewed without IDs":  {http.MethodPost, "/v1/newsletters/viewed", `{"jid":"120363000000000001@newsletter"}`},
		"reaction invalid":    {http.MethodPost, "/v1/newsletters/reaction", `{"jid":"bad"}`},
		"live invalid":        {http.MethodPost, "/v1/newsletters/live-updates", `{"jid":""}`},
		"mute invalid":        {http.MethodPost, "/v1/newsletters/mute", `{"jid":"bad"}`},
	})
}

func TestNewsletterUploadsSendBodiesAndSpoolStreams(t *testing.T) {
	payload := strings.Repeat("n", 1024)
	device := &fakeDevice{connected: true}
	device.results = map[string]any{
		"UploadNewsletter":       whatsmeow.UploadResponse{URL: "https://example.invalid/n", Handle: "h", FileLength: 1024},
		"UploadNewsletterReader": whatsmeow.UploadResponse{URL: "https://example.invalid/s", Handle: "s"},
	}
	server := stubBridge(t, device, true).routes(testToken)
	query := "?type=WhatsApp%20Image%20Keys"

	upload := request(server, http.MethodPost, "/v1/newsletters/media/upload"+query, payload, testToken)
	stream := request(server, http.MethodPost, "/v1/newsletters/media/upload-stream"+query, payload, testToken)

	if upload.Code != http.StatusOK || !strings.Contains(upload.Body.String(), `"handle":"h"`) ||
		!bytes.Equal(device.calls["UploadNewsletter"][0].([]byte), []byte(payload)) ||
		device.calls["UploadNewsletter"][1] != whatsmeow.MediaImage {
		t.Fatalf("unexpected newsletter upload: %d %s", upload.Code, upload.Body.String())
	}
	if stream.Code != http.StatusOK || !strings.Contains(stream.Body.String(), `"handle":"s"`) ||
		device.calls["UploadNewsletterReader"][0] != payload {
		t.Fatalf("unexpected newsletter stream upload: %d %s", stream.Code, stream.Body.String())
	}
	device.err = badRequest("rejected")
	if response := request(server, http.MethodPost, "/v1/newsletters/media/upload-stream"+query, payload, testToken); response.Code != http.StatusBadRequest {
		t.Fatalf("expected an invalid upload to be rejected, got %d", response.Code)
	}
}

func TestWithSpooledBodyReportsUnreadableBodies(t *testing.T) {
	_, err := withSpooledBody(io.MultiReader(strings.NewReader("x"), failingReader{}), func(*os.File) (int, error) {
		return 0, nil
	})
	if _, ok := err.(badRequest); !ok {
		t.Fatalf("expected a bad request, got %v", err)
	}
}

type failingReader struct{}

func (failingReader) Read([]byte) (int, error) { return 0, io.ErrUnexpectedEOF }

func (f *fakeUpstream) CreateNewsletter(_ context.Context, params whatsmeow.CreateNewsletterParams) (*types.NewsletterMetadata, error) {
	return fakeReturn[*types.NewsletterMetadata](f, "CreateNewsletter", params)
}

func (f *fakeUpstream) FollowNewsletter(_ context.Context, jid types.JID) error {
	_, err := fakeReturn[any](f, "FollowNewsletter", jid)
	return err
}

func (f *fakeUpstream) UnfollowNewsletter(_ context.Context, jid types.JID) error {
	_, err := fakeReturn[any](f, "UnfollowNewsletter", jid)
	return err
}

func (f *fakeUpstream) GetNewsletterInfo(_ context.Context, jid types.JID) (*types.NewsletterMetadata, error) {
	return fakeReturn[*types.NewsletterMetadata](f, "GetNewsletterInfo", jid)
}

func (f *fakeUpstream) GetNewsletterInfoWithInvite(_ context.Context, key string) (*types.NewsletterMetadata, error) {
	return fakeReturn[*types.NewsletterMetadata](f, "GetNewsletterInfoWithInvite", key)
}

func (f *fakeUpstream) GetNewsletterMessages(
	_ context.Context, jid types.JID, params *whatsmeow.GetNewsletterMessagesParams,
) ([]*types.NewsletterMessage, error) {
	return fakeReturn[[]*types.NewsletterMessage](f, "GetNewsletterMessages", jid, *params)
}

func (f *fakeUpstream) GetNewsletterMessageUpdates(
	_ context.Context, jid types.JID, params *whatsmeow.GetNewsletterUpdatesParams,
) ([]*types.NewsletterMessage, error) {
	return fakeReturn[[]*types.NewsletterMessage](f, "GetNewsletterMessageUpdates", jid, *params)
}

func (f *fakeUpstream) GetSubscribedNewsletters(context.Context) ([]*types.NewsletterMetadata, error) {
	return fakeReturn[[]*types.NewsletterMetadata](f, "GetSubscribedNewsletters")
}

func (f *fakeUpstream) NewsletterMarkViewed(_ context.Context, jid types.JID, ids []types.MessageServerID) error {
	_, err := fakeReturn[any](f, "NewsletterMarkViewed", jid, ids)
	return err
}

func (f *fakeUpstream) NewsletterSendReaction(
	_ context.Context, jid types.JID, serverID types.MessageServerID, reaction string, id types.MessageID,
) error {
	_, err := fakeReturn[any](f, "NewsletterSendReaction", jid, serverID, reaction, id)
	return err
}

func (f *fakeUpstream) NewsletterSubscribeLiveUpdates(_ context.Context, jid types.JID) (time.Duration, error) {
	return fakeReturn[time.Duration](f, "NewsletterSubscribeLiveUpdates", jid)
}

func (f *fakeUpstream) NewsletterToggleMute(_ context.Context, jid types.JID, mute bool) error {
	_, err := fakeReturn[any](f, "NewsletterToggleMute", jid, mute)
	return err
}

func (f *fakeUpstream) UploadNewsletter(_ context.Context, data []byte, mediaType whatsmeow.MediaType) (whatsmeow.UploadResponse, error) {
	return fakeReturn[whatsmeow.UploadResponse](f, "UploadNewsletter", data, mediaType)
}

func (f *fakeUpstream) UploadNewsletterReader(
	_ context.Context, data io.ReadSeeker, mediaType whatsmeow.MediaType,
) (whatsmeow.UploadResponse, error) {
	content, _ := io.ReadAll(data)
	return fakeReturn[whatsmeow.UploadResponse](f, "UploadNewsletterReader", string(content), mediaType)
}
