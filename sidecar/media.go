package main

import (
	"context"
	"net/http"
	"time"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
	"google.golang.org/protobuf/proto"
)

const maxImageBytes = 4 * 1024 * 1024

func (b *bridge) sendImage(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Recipient string `json:"recipient"`
		Image     []byte `json:"image"`
		Caption   string `json:"caption"`
	}
	if !decodeSendRequest(w, r, 6*1024*1024, &request) {
		return
	}

	jid, err := types.ParseJID(request.Recipient)
	if err != nil || jid.User == "" || jid.Server == "" {
		http.Error(w, "Provide a recipient JID.", http.StatusBadRequest)
		return
	}
	mimeType := http.DetectContentType(request.Image)
	if len(request.Image) > maxImageBytes || (mimeType != "image/jpeg" && mimeType != "image/png") {
		http.Error(w, "Provide a JPEG or PNG image of at most 4 MiB.", http.StatusBadRequest)
		return
	}
	if !b.requireConnected(w) {
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), time.Minute)
	defer cancel()
	upload, err := b.client.Upload(ctx, request.Image, whatsmeow.MediaImage)
	if err != nil {
		http.Error(w, "Whatsmeow could not upload the image.", http.StatusBadGateway)
		return
	}
	image := &waE2E.ImageMessage{
		Caption:       proto.String(request.Caption),
		Mimetype:      proto.String(mimeType),
		URL:           &upload.URL,
		DirectPath:    &upload.DirectPath,
		MediaKey:      upload.MediaKey,
		FileEncSHA256: upload.FileEncSHA256,
		FileSHA256:    upload.FileSHA256,
		FileLength:    &upload.FileLength,
	}
	b.sendPayload(ctx, w, jid, &waE2E.Message{ImageMessage: image})
}
