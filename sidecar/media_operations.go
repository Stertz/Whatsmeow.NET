package main

import (
	"errors"
	"io"
	"net/http"
	"time"

	"go.mau.fi/whatsmeow"
	waBinary "go.mau.fi/whatsmeow/binary"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
	"google.golang.org/protobuf/proto"
)

func (b *bridge) registerMediaOperations(routes *http.ServeMux) {
	routes.HandleFunc("POST /v1/messages/raw", b.sendRawMessage)
	routes.HandleFunc("POST /v1/media/upload", b.uploadMedia)
	routes.HandleFunc("PUT /v1/groups/photo", b.changeGroupPhoto)
	routes.HandleFunc("DELETE /v1/groups/photo", b.changeGroupPhoto)
	routes.HandleFunc("PUT /v1/profile/photo", b.changeProfilePhoto)
	routes.HandleFunc("DELETE /v1/profile/photo", b.changeProfilePhoto)
}

type rawSendOptions struct {
	ID                 types.MessageID    `json:"id"`
	InlineBotJID       types.JID          `json:"inlineBotJid"`
	Peer               bool               `json:"peer"`
	TimeoutNanoseconds int64              `json:"timeoutNanoseconds"`
	MediaHandle        string             `json:"mediaHandle"`
	Meta               *types.MsgMetaInfo `json:"meta"`
	AdditionalNodes    *[][]byte          `json:"additionalNodes"`
	CheckPermissions   bool               `json:"checkPermissions"`
}

func (b *bridge) sendRawMessage(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Recipient string          `json:"recipient"`
		Message   []byte          `json:"message"`
		Options   *rawSendOptions `json:"options"`
	}
	if !b.requireConnected(w) || !decodeRequest(w, r, 0, &request) {
		return
	}
	recipient, ok := parseAddress(w, request.Recipient)
	if !ok {
		return
	}
	var message waE2E.Message
	if request.Message == nil || proto.Unmarshal(request.Message, &message) != nil {
		http.Error(w, "Provide an encoded WhatsApp message.", http.StatusBadRequest)
		return
	}
	options, err := sendExtras(request.Options)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	sent, err := b.client.SendMessage(r.Context(), recipient, &message, options...)
	if err != nil {
		http.Error(w, "Whatsmeow did not confirm the send.", http.StatusBadGateway)
		return
	}
	writeJSON(w, newSendResult(sent))
}

// sendResult is the wire form of a SendResponse, which .NET reads as MessageSendResult.
type sendResult struct {
	ID        types.MessageID               `json:"id"`
	Timestamp time.Time                     `json:"timestamp"`
	ServerID  types.MessageServerID         `json:"serverId"`
	Sender    string                        `json:"sender"`
	Chat      string                        `json:"chat"`
	Timings   whatsmeow.MessageDebugTimings `json:"timings"`
}

func newSendResult(sent whatsmeow.SendResponse) sendResult {
	return sendResult{sent.ID, sent.Timestamp.UTC(), sent.ServerID, sent.Sender.String(), sent.Chat.String(), sent.DebugTimings}
}

// sendExtras converts optional .NET send options into upstream SendRequestExtra values.
func sendExtras(input *rawSendOptions) ([]whatsmeow.SendRequestExtra, error) {
	if input == nil {
		return nil, nil
	}
	extra := whatsmeow.SendRequestExtra{
		ID: input.ID, InlineBotJID: input.InlineBotJID, Peer: input.Peer,
		Timeout: time.Duration(input.TimeoutNanoseconds), MediaHandle: input.MediaHandle,
		Meta: input.Meta, CheckPermissions: input.CheckPermissions,
	}
	if input.AdditionalNodes != nil {
		nodes := make([]waBinary.Node, 0, len(*input.AdditionalNodes))
		for _, packet := range *input.AdditionalNodes {
			if len(packet) < 2 || packet[0] != 0 {
				return nil, badRequest("Provide uncompressed WhatsApp binary nodes.")
			}
			node, err := waBinary.Unmarshal(packet[1:])
			if err != nil {
				return nil, badRequest("An additional WhatsApp node is invalid.")
			}
			nodes = append(nodes, *node)
		}
		extra.AdditionalNodes = &nodes
	}
	return []whatsmeow.SendRequestExtra{extra}, nil
}

func (b *bridge) uploadMedia(w http.ResponseWriter, r *http.Request) {
	b.uploadWith(w, r, func(body []byte, mediaType whatsmeow.MediaType) (whatsmeow.UploadResponse, error) {
		return b.client.Upload(r.Context(), body, mediaType)
	})
}

// uploadWith validates the media type, reads the binary body, and writes the upload result.
func (b *bridge) uploadWith(w http.ResponseWriter, r *http.Request,
	upload func([]byte, whatsmeow.MediaType) (whatsmeow.UploadResponse, error),
) {
	b.uploadStreamWith(w, r, func(body io.Reader, mediaType whatsmeow.MediaType) (whatsmeow.UploadResponse, error) {
		data, err := io.ReadAll(body)
		if err != nil {
			return whatsmeow.UploadResponse{}, badRequest("The binary request body could not be read.")
		}
		return upload(data, mediaType)
	})
}

// uploadStreamWith passes the binary body to the upload without buffering it in memory.
func (b *bridge) uploadStreamWith(w http.ResponseWriter, r *http.Request,
	upload func(io.Reader, whatsmeow.MediaType) (whatsmeow.UploadResponse, error),
) {
	if !b.requireConnected(w) {
		return
	}
	mediaType := r.URL.Query().Get("type")
	if mediaType == "" {
		http.Error(w, "Provide a WhatsApp media type.", http.StatusBadRequest)
		return
	}
	// Large bodies can take longer than the server's read timeout.
	_ = http.NewResponseController(w).SetReadDeadline(time.Time{})
	result, err := upload(r.Body, whatsmeow.MediaType(mediaType))
	var invalid badRequest
	switch {
	case errors.As(err, &invalid):
		http.Error(w, string(invalid), http.StatusBadRequest)
	case err != nil:
		http.Error(w, "Whatsmeow could not upload the media.", http.StatusBadGateway)
	default:
		writeJSON(w, uploadResult(result))
	}
}

func uploadResult(upload whatsmeow.UploadResponse) any {
	return struct {
		URL              string `json:"url"`
		DirectPath       string `json:"directPath"`
		Handle           string `json:"handle"`
		ObjectID         string `json:"objectId"`
		MediaKey         []byte `json:"mediaKey"`
		FileEncSHA256    []byte `json:"fileEncSha256"`
		FileSHA256       []byte `json:"fileSha256"`
		FileLength       uint64 `json:"fileLength"`
		StreamingSidecar []byte `json:"streamingSidecar"`
	}{
		upload.URL, upload.DirectPath, upload.Handle, upload.ObjectID,
		upload.MediaKey, upload.FileEncSHA256, upload.FileSHA256, upload.FileLength, upload.StreamingSidecar,
	}
}

func (b *bridge) changeGroupPhoto(w http.ResponseWriter, r *http.Request) {
	jid, ok := parseGroupJID(w, r.URL.Query().Get("jid"))
	if !ok || !b.requireConnected(w) {
		return
	}
	var avatar []byte
	if r.Method == http.MethodPut {
		avatar, ok = readMediaBody(w, r)
		if !ok {
			return
		}
	}
	b.writeGroupPhoto(w, r, jid, avatar)
}

// changeProfilePhoto updates the photo of the linked account: Whatsmeow sets it when the photo has no target.
func (b *bridge) changeProfilePhoto(w http.ResponseWriter, r *http.Request) {
	if !b.requireConnected(w) {
		return
	}
	var avatar []byte
	if r.Method == http.MethodPut {
		var ok bool
		if avatar, ok = readMediaBody(w, r); !ok {
			return
		}
	}
	b.writeGroupPhoto(w, r, types.EmptyJID, avatar)
}

func readMediaBody(w http.ResponseWriter, r *http.Request) ([]byte, bool) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "The binary request body could not be read.", http.StatusBadRequest)
		return nil, false
	}
	if body == nil {
		body = []byte{}
	}
	return body, true
}
