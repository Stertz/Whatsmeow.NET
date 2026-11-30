package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/proto/waHistorySync"
	"go.mau.fi/whatsmeow/proto/waMediaTransport"
	"google.golang.org/protobuf/proto"
)

func TestDownloadsReturnBinaryBodies(t *testing.T) {
	image := &waE2E.ImageMessage{DirectPath: proto.String("/image"), MediaKey: []byte{1}}
	imageJSON := `{"protobufType":"WAWebProtobufsE2E.ImageMessage","protobuf":"` + encoded(t, image) + `"}`
	transport := `"` + encoded(t, &waMediaTransport.WAMediaTransport_Integral{DirectPath: proto.String("/fb")}) + `"`
	const path = `{"directPath":"/p","encFileHash":"AQ==","fileHash":"Ag==","mediaKey":"Aw==","mediaType":"WhatsApp Image Keys","mmsType":"image","allowNoHash":true}`
	pathArguments := []any{"/p", []byte{1}, []byte{2}, []byte{3}, whatsmeow.MediaImage, "image", true}
	for _, test := range []struct {
		name, path, body, upstream string
		arguments                  []any
	}{
		{"message", "/v1/media/download", imageJSON, "Download", []any{"/image"}},
		{"message to file", "/v1/media/download-to-file", imageJSON, "DownloadToFile", []any{"/image"}},
		{"any", "/v1/media/download-any", `{"message":"` + encoded(t, &waE2E.Message{ImageMessage: image}) + `"}`, "DownloadAny", []any{"/image"}},
		{"thumbnail", "/v1/media/download-thumbnail", imageJSON, "DownloadThumbnail", []any{"/image"}},
		{"facebook", "/v1/media/download-fb", `{"transport":` + transport + `,"mediaType":"WhatsApp Image Keys"}`, "DownloadFB",
			[]any{"/fb", whatsmeow.MediaImage}},
		{"facebook to file", "/v1/media/download-fb-to-file", `{"transport":` + transport + `,"mediaType":"WhatsApp Image Keys"}`,
			"DownloadFBToFile", []any{"/fb", whatsmeow.MediaImage}},
		{"path", "/v1/media/download-path", path, "DownloadMediaWithPath", pathArguments},
		{"path to file", "/v1/media/download-path-to-file", path, "DownloadMediaWithPathToFile", pathArguments},
		{"only path", "/v1/media/download-only-path", `{"directPath":"/o"}`, "DownloadMediaWithOnlyPath", []any{"/o"}},
		{"only path to file", "/v1/media/download-only-path-to-file", `{"directPath":"/o"}`, "DownloadMediaWithOnlyPathToFile", []any{"/o"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			device := &fakeDevice{connected: true}
			response := request(stubBridge(t, device, true).routes(testToken), http.MethodPost, test.path, test.body, testToken)
			if response.Code != http.StatusOK || response.Body.String() != "media" ||
				response.Header().Get("Content-Type") != "application/octet-stream" || response.Header().Get("Content-Length") != "5" {
				t.Fatalf("unexpected download: %d %q", response.Code, response.Body.String())
			}
			if arguments := device.calls[test.upstream]; !reflect.DeepEqual(arguments, test.arguments) {
				t.Fatalf("unexpected %s arguments: %#v", test.upstream, arguments)
			}
		})
	}
}

func TestDownloadErrorsMapToStatusCodes(t *testing.T) {
	for _, test := range []struct {
		err    error
		status int
	}{
		{whatsmeow.ErrMediaDownloadFailedWith404, http.StatusNotFound},
		{fmt.Errorf("wrapped: %w", whatsmeow.ErrMediaDownloadFailedWith410), http.StatusGone},
		{whatsmeow.ErrMediaDownloadFailedWith403, http.StatusForbidden},
		{whatsmeow.ErrNothingDownloadableFound, http.StatusUnprocessableEntity},
		{fmt.Errorf("%w ImageMessage", whatsmeow.ErrUnknownMediaType), http.StatusUnprocessableEntity},
		{whatsmeow.DownloadHTTPError{Response: &http.Response{StatusCode: 500}}, http.StatusBadGateway},
		{errors.New("private upstream data"), http.StatusBadGateway},
	} {
		for _, path := range []string{"/v1/media/download-only-path", "/v1/media/download-only-path-to-file"} {
			device := &fakeDevice{connected: true}
			device.err = test.err
			response := request(stubBridge(t, device, true).routes(testToken), http.MethodPost, path, `{"directPath":"/o"}`, testToken)
			if response.Code != test.status || containsPrivate(response) {
				t.Fatalf("expected %d from %s for %v, got %d", test.status, path, test.err, response.Code)
			}
		}
	}
}

func TestDownloadsRejectInvalidInput(t *testing.T) {
	runRejectedCases(t, true, map[string][3]string{
		"unknown type":          {http.MethodPost, "/v1/media/download", `{"protobufType":"Unknown","protobuf":""}`},
		"missing bytes":         {http.MethodPost, "/v1/media/download", `{"protobufType":"WAWebProtobufsE2E.ImageMessage"}`},
		"not downloadable":      {http.MethodPost, "/v1/media/download-to-file", `{"protobufType":"WAWebProtobufsE2E.Message","protobuf":""}`},
		"not a thumbnail":       {http.MethodPost, "/v1/media/download-thumbnail", `{"protobufType":"WAWebProtobufsE2E.Message","protobuf":""}`},
		"thumbnail unknown":     {http.MethodPost, "/v1/media/download-thumbnail", `{"protobufType":"Unknown"}`},
		"any missing":           {http.MethodPost, "/v1/media/download-any", `{}`},
		"fb without type":       {http.MethodPost, "/v1/media/download-fb", `{"transport":""}`},
		"fb file without type":  {http.MethodPost, "/v1/media/download-fb-to-file", `{}`},
		"path without key":      {http.MethodPost, "/v1/media/download-path", `{"directPath":"/p","mediaType":"x"}`},
		"path file without key": {http.MethodPost, "/v1/media/download-path-to-file", `{"directPath":"/p"}`},
		"empty only path":       {http.MethodPost, "/v1/media/download-only-path", `{}`},
		"empty only path file":  {http.MethodPost, "/v1/media/download-only-path-to-file", `{}`},
		"history missing":       {http.MethodPost, "/v1/media/history-sync", `{}`},
		"delete without path":   {http.MethodPost, "/v1/media/delete", `{"mediaType":"x"}`},
		"unknown field":         {http.MethodPost, "/v1/media/download", `{"x":1}`},
	})
	runRejectedCases(t, false, map[string][3]string{
		"download disconnected": {http.MethodPost, "/v1/media/download-only-path", `{"directPath":"/o"}`},
		"file disconnected":     {http.MethodPost, "/v1/media/download-only-path-to-file", `{"directPath":"/o"}`},
	})
}

func TestHistorySyncDeleteMediaAndUploadReader(t *testing.T) {
	device := &fakeDevice{connected: true}
	device.results = map[string]any{
		"DownloadHistorySync": &waHistorySync.HistorySync{SyncType: waHistorySync.HistorySync_RECENT.Enum(), ChunkOrder: proto.Uint32(2)},
		"UploadReader":        whatsmeow.UploadResponse{Handle: "reader"},
	}
	server := stubBridge(t, device, true).routes(testToken)
	notification := encoded(t, &waE2E.HistorySyncNotification{DirectPath: proto.String("/h")})

	history := request(server, http.MethodPost, "/v1/media/history-sync", `{"notification":"`+notification+`","synchronousStorage":true}`, testToken)
	var decoded waHistorySync.HistorySync
	if history.Code != http.StatusOK || proto.Unmarshal(history.Body.Bytes(), &decoded) != nil || decoded.GetChunkOrder() != 2 ||
		!reflect.DeepEqual(device.calls["DownloadHistorySync"], []any{"/h", true}) {
		t.Fatalf("unexpected history sync: %d %v", history.Code, device.calls["DownloadHistorySync"])
	}
	deleted := request(server, http.MethodPost, "/v1/media/delete",
		`{"mediaType":"WhatsApp History Keys","directPath":"/h","encFileHash":"AQ==","encHandle":"e"}`, testToken)
	if deleted.Code != http.StatusNoContent ||
		!reflect.DeepEqual(device.calls["DeleteMedia"], []any{whatsmeow.MediaHistory, "/h", []byte{1}, "e"}) {
		t.Fatalf("unexpected delete: %d %v", deleted.Code, device.calls["DeleteMedia"])
	}
	uploaded := request(server, http.MethodPost, "/v1/media/upload-stream?type=WhatsApp%20Document%20Keys", "streamed", testToken)
	if uploaded.Code != http.StatusOK || !strings.Contains(uploaded.Body.String(), `"handle":"reader"`) ||
		!reflect.DeepEqual(device.calls["UploadReader"], []any{"streamed", true, whatsmeow.MediaDocument}) {
		t.Fatalf("unexpected reader upload: %d %v", uploaded.Code, device.calls["UploadReader"])
	}
	device.err = errors.New("history failed")
	if response := request(server, http.MethodPost, "/v1/media/history-sync", `{"notification":"`+notification+`"}`, testToken); response.Code != http.StatusBadGateway {
		t.Fatalf("expected a history sync failure, got %d", response.Code)
	}
}

func (f *fakeUpstream) fakeDownload(name string, args ...any) ([]byte, error) {
	f.record(name, args...)
	return []byte("media"), f.err
}

func (f *fakeUpstream) fakeDownloadToFile(file whatsmeow.File, name string, args ...any) error {
	f.record(name, args...)
	if f.err != nil {
		return f.err
	}
	_, err := file.Write([]byte("media"))
	return err
}

func (f *fakeUpstream) Download(_ context.Context, message whatsmeow.DownloadableMessage) ([]byte, error) {
	return f.fakeDownload("Download", message.GetDirectPath())
}

func (f *fakeUpstream) DownloadToFile(_ context.Context, message whatsmeow.DownloadableMessage, file whatsmeow.File) error {
	return f.fakeDownloadToFile(file, "DownloadToFile", message.GetDirectPath())
}

func (f *fakeUpstream) DownloadAny(_ context.Context, message *waE2E.Message) ([]byte, error) {
	return f.fakeDownload("DownloadAny", message.GetImageMessage().GetDirectPath())
}

func (f *fakeUpstream) DownloadThumbnail(_ context.Context, message whatsmeow.DownloadableThumbnail) ([]byte, error) {
	return f.fakeDownload("DownloadThumbnail", message.(*waE2E.ImageMessage).GetDirectPath())
}

func (f *fakeUpstream) DownloadFB(
	_ context.Context, transport *waMediaTransport.WAMediaTransport_Integral, mediaType whatsmeow.MediaType,
) ([]byte, error) {
	return f.fakeDownload("DownloadFB", transport.GetDirectPath(), mediaType)
}

func (f *fakeUpstream) DownloadFBToFile(
	_ context.Context, transport *waMediaTransport.WAMediaTransport_Integral, mediaType whatsmeow.MediaType, file whatsmeow.File,
) error {
	return f.fakeDownloadToFile(file, "DownloadFBToFile", transport.GetDirectPath(), mediaType)
}

func (f *fakeUpstream) DownloadMediaWithPath(
	_ context.Context, path string, encHash, hash, key []byte, mediaType whatsmeow.MediaType, mms string, allowNoHash bool,
) ([]byte, error) {
	return f.fakeDownload("DownloadMediaWithPath", path, encHash, hash, key, mediaType, mms, allowNoHash)
}

func (f *fakeUpstream) DownloadMediaWithPathToFile(
	_ context.Context, path string, encHash, hash, key []byte, mediaType whatsmeow.MediaType, mms string, allowNoHash bool,
	file whatsmeow.File,
) error {
	return f.fakeDownloadToFile(file, "DownloadMediaWithPathToFile", path, encHash, hash, key, mediaType, mms, allowNoHash)
}

func (f *fakeUpstream) DownloadMediaWithOnlyPath(_ context.Context, path string) ([]byte, error) {
	return f.fakeDownload("DownloadMediaWithOnlyPath", path)
}

func (f *fakeUpstream) DownloadMediaWithOnlyPathToFile(_ context.Context, path string, file whatsmeow.File) error {
	return f.fakeDownloadToFile(file, "DownloadMediaWithOnlyPathToFile", path)
}

func (f *fakeUpstream) DownloadHistorySync(
	_ context.Context, notification *waE2E.HistorySyncNotification, synchronous bool,
) (*waHistorySync.HistorySync, error) {
	return fakeReturn[*waHistorySync.HistorySync](f, "DownloadHistorySync", notification.GetDirectPath(), synchronous)
}

func (f *fakeUpstream) DeleteMedia(_ context.Context, mediaType whatsmeow.MediaType, path string, hash []byte, handle string) error {
	_, err := fakeReturn[any](f, "DeleteMedia", mediaType, path, hash, handle)
	return err
}

func (f *fakeUpstream) UploadReader(
	_ context.Context, plaintext io.Reader, temp io.ReadWriteSeeker, mediaType whatsmeow.MediaType,
) (whatsmeow.UploadResponse, error) {
	content, _ := io.ReadAll(plaintext)
	_, writeErr := temp.Write([]byte("encrypted"))
	return fakeReturn[whatsmeow.UploadResponse](f, "UploadReader", string(content), writeErr == nil, mediaType)
}
