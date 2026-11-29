package main

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
)

func TestSendImageUploadsAndMapsEncryptionDetails(t *testing.T) {
	imageBytes := []byte{137, 80, 78, 71, 13, 10, 26, 10}
	timestamp := time.Date(2026, 11, 29, 10, 0, 0, 0, time.UTC)
	device := &fakeDevice{
		connected: true,
		upload: func(_ context.Context, data []byte, mediaType whatsmeow.MediaType) (whatsmeow.UploadResponse, error) {
			if mediaType != whatsmeow.MediaImage || !bytes.Equal(data, imageBytes) {
				t.Fatal("image data did not reach the upload operation")
			}
			return whatsmeow.UploadResponse{
				URL: "https://example.invalid/image", DirectPath: "/image",
				MediaKey: []byte{1}, FileSHA256: []byte{2}, FileEncSHA256: []byte{3}, FileLength: uint64(len(data)),
			}, nil
		},
		send: func(_ context.Context, to types.JID, message *waE2E.Message) (whatsmeow.SendResponse, error) {
			image := message.GetImageMessage()
			if to.String() != "15550100@s.whatsapp.net" || image.GetMimetype() != "image/png" ||
				image.GetCaption() != "Example" || image.GetURL() != "https://example.invalid/image" ||
				image.GetDirectPath() != "/image" || image.GetFileLength() != uint64(len(imageBytes)) ||
				!bytes.Equal(image.GetMediaKey(), []byte{1}) || !bytes.Equal(image.GetFileSHA256(), []byte{2}) ||
				!bytes.Equal(image.GetFileEncSHA256(), []byte{3}) {
				t.Fatal("image message was not populated from the upload response")
			}
			return whatsmeow.SendResponse{ID: "image-id", Timestamp: timestamp}, nil
		},
	}
	server := stubBridge(t, device, true).routes(testToken)
	const body = `{"recipient":"15550100@s.whatsapp.net","image":"iVBORw0KGgo=","caption":"Example"}`
	sent := request(server, http.MethodPost, "/v1/messages/image", body, testToken)
	if sent.Code != http.StatusOK || decode[sentMessage](t, sent) != (sentMessage{"image-id", timestamp}) {
		t.Fatalf("unexpected send response: %d", sent.Code)
	}

	device.upload = func(context.Context, []byte, whatsmeow.MediaType) (whatsmeow.UploadResponse, error) {
		return whatsmeow.UploadResponse{}, errors.New("upload failed")
	}
	device.send = nil
	failed := request(server, http.MethodPost, "/v1/messages/image", body, testToken)
	if failed.Code != http.StatusBadGateway {
		t.Fatalf("expected upload failure, got %d", failed.Code)
	}
	invalid := request(server, http.MethodPost, "/v1/messages/image",
		`{"recipient":"15550100@s.whatsapp.net","image":"AA=="}`, testToken)
	if invalid.Code != http.StatusBadRequest {
		t.Fatalf("expected unsupported media to be rejected, got %d", invalid.Code)
	}
}

func (f *fakeDevice) Upload(ctx context.Context, data []byte, mediaType whatsmeow.MediaType) (whatsmeow.UploadResponse, error) {
	return f.upload(ctx, data, mediaType)
}
