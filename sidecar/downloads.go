package main

import (
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"strconv"
	"time"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/proto/waHistorySync"
	"go.mau.fi/whatsmeow/proto/waMediaTransport"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
)

type mediaOperations interface {
	Download(context.Context, whatsmeow.DownloadableMessage) ([]byte, error)
	DownloadToFile(context.Context, whatsmeow.DownloadableMessage, whatsmeow.File) error
	DownloadAny(context.Context, *waE2E.Message) ([]byte, error)
	DownloadThumbnail(context.Context, whatsmeow.DownloadableThumbnail) ([]byte, error)
	DownloadFB(context.Context, *waMediaTransport.WAMediaTransport_Integral, whatsmeow.MediaType) ([]byte, error)
	DownloadFBToFile(context.Context, *waMediaTransport.WAMediaTransport_Integral, whatsmeow.MediaType, whatsmeow.File) error
	DownloadMediaWithPath(context.Context, string, []byte, []byte, []byte, whatsmeow.MediaType, string, bool) ([]byte, error)
	DownloadMediaWithPathToFile(context.Context, string, []byte, []byte, []byte, whatsmeow.MediaType, string, bool, whatsmeow.File) error
	DownloadMediaWithOnlyPath(context.Context, string) ([]byte, error)
	DownloadMediaWithOnlyPathToFile(context.Context, string, whatsmeow.File) error
	DownloadHistorySync(context.Context, *waE2E.HistorySyncNotification, bool) (*waHistorySync.HistorySync, error)
	DeleteMedia(context.Context, whatsmeow.MediaType, string, []byte, string) error
	UploadReader(context.Context, io.Reader, io.ReadWriteSeeker, whatsmeow.MediaType) (whatsmeow.UploadResponse, error)
}

// protobufInput is a protobuf message of any registered type, as returned by the projection.
type protobufInput struct {
	ProtobufType string `json:"protobufType"`
	Protobuf     []byte `json:"protobuf"`
}

func (input protobufInput) message() (proto.Message, error) {
	kind, err := protoregistry.GlobalTypes.FindMessageByName(protoreflect.FullName(input.ProtobufType))
	if err != nil {
		return nil, badRequest("Provide a known protobuf message type.")
	}
	message := kind.New().Interface()
	if input.Protobuf == nil || proto.Unmarshal(input.Protobuf, message) != nil {
		return nil, badRequest("Provide an encoded protobuf message.")
	}
	return message, nil
}

func (input protobufInput) downloadable() (whatsmeow.DownloadableMessage, error) {
	message, err := input.message()
	if err != nil {
		return nil, err
	}
	downloadable, ok := message.(whatsmeow.DownloadableMessage)
	if !ok {
		return nil, badRequest("The protobuf message type has no downloadable media.")
	}
	return downloadable, nil
}

type mediaPathRequest struct {
	DirectPath  string `json:"directPath"`
	EncFileHash []byte `json:"encFileHash"`
	FileHash    []byte `json:"fileHash"`
	MediaKey    []byte `json:"mediaKey"`
	MediaType   string `json:"mediaType"`
	MMSType     string `json:"mmsType"`
	AllowNoHash bool   `json:"allowNoHash"`
}

func (request mediaPathRequest) validate() error {
	if request.DirectPath == "" || len(request.MediaKey) == 0 || request.MediaType == "" {
		return badRequest("Provide a direct path, media key, and media type.")
	}
	return nil
}

type transportRequest struct {
	Transport []byte `json:"transport"`
	MediaType string `json:"mediaType"`
}

func (request transportRequest) parse() (*waMediaTransport.WAMediaTransport_Integral, whatsmeow.MediaType, error) {
	transport, err := protobufArgument(request.Transport, &waMediaTransport.WAMediaTransport_Integral{})
	if err != nil || request.MediaType == "" {
		return nil, "", badRequest("Provide an encoded media transport and a media type.")
	}
	return transport, whatsmeow.MediaType(request.MediaType), nil
}

type onlyPathRequest struct {
	DirectPath string `json:"directPath"`
}

func (b *bridge) registerDownloads(routes *http.ServeMux) {
	routes.HandleFunc("POST /v1/media/download", download(b, func(ctx context.Context, request protobufInput) ([]byte, error) {
		message, err := request.downloadable()
		if err != nil {
			return nil, err
		}
		return b.client.Download(ctx, message)
	}))
	routes.HandleFunc("POST /v1/media/download-to-file", downloadToFile(b, func(ctx context.Context, request protobufInput, file whatsmeow.File) error {
		message, err := request.downloadable()
		if err != nil {
			return err
		}
		return b.client.DownloadToFile(ctx, message, file)
	}))
	routes.HandleFunc("POST /v1/media/download-any", download(b, func(ctx context.Context, request struct {
		Message []byte `json:"message"`
	}) ([]byte, error) {
		message, err := protobufArgument(request.Message, &waE2E.Message{})
		if err != nil {
			return nil, err
		}
		return b.client.DownloadAny(ctx, message)
	}))
	routes.HandleFunc("POST /v1/media/download-thumbnail", download(b, func(ctx context.Context, request protobufInput) ([]byte, error) {
		message, err := request.message()
		if err != nil {
			return nil, err
		}
		thumbnail, ok := message.(whatsmeow.DownloadableThumbnail)
		if !ok {
			return nil, badRequest("The protobuf message type has no downloadable thumbnail.")
		}
		return b.client.DownloadThumbnail(ctx, thumbnail)
	}))
	routes.HandleFunc("POST /v1/media/download-fb", download(b, func(ctx context.Context, request transportRequest) ([]byte, error) {
		transport, mediaType, err := request.parse()
		if err != nil {
			return nil, err
		}
		return b.client.DownloadFB(ctx, transport, mediaType)
	}))
	routes.HandleFunc("POST /v1/media/download-fb-to-file", downloadToFile(b, func(ctx context.Context, request transportRequest, file whatsmeow.File) error {
		transport, mediaType, err := request.parse()
		if err != nil {
			return err
		}
		return b.client.DownloadFBToFile(ctx, transport, mediaType, file)
	}))
	routes.HandleFunc("POST /v1/media/download-path", download(b, func(ctx context.Context, request mediaPathRequest) ([]byte, error) {
		if err := request.validate(); err != nil {
			return nil, err
		}
		return b.client.DownloadMediaWithPath(ctx, request.DirectPath, request.EncFileHash, request.FileHash, request.MediaKey,
			whatsmeow.MediaType(request.MediaType), request.MMSType, request.AllowNoHash)
	}))
	routes.HandleFunc("POST /v1/media/download-path-to-file", downloadToFile(b, func(ctx context.Context, request mediaPathRequest, file whatsmeow.File) error {
		if err := request.validate(); err != nil {
			return err
		}
		return b.client.DownloadMediaWithPathToFile(ctx, request.DirectPath, request.EncFileHash, request.FileHash, request.MediaKey,
			whatsmeow.MediaType(request.MediaType), request.MMSType, request.AllowNoHash, file)
	}))
	routes.HandleFunc("POST /v1/media/download-only-path", download(b, func(ctx context.Context, request onlyPathRequest) ([]byte, error) {
		if request.DirectPath == "" {
			return nil, badRequest("Provide a direct path.")
		}
		return b.client.DownloadMediaWithOnlyPath(ctx, request.DirectPath)
	}))
	routes.HandleFunc("POST /v1/media/download-only-path-to-file", downloadToFile(b, func(ctx context.Context, request onlyPathRequest, file whatsmeow.File) error {
		if request.DirectPath == "" {
			return badRequest("Provide a direct path.")
		}
		return b.client.DownloadMediaWithOnlyPathToFile(ctx, request.DirectPath, file)
	}))
	routes.HandleFunc("POST /v1/media/history-sync", download(b, func(ctx context.Context, request struct {
		Notification       []byte `json:"notification"`
		SynchronousStorage bool   `json:"synchronousStorage"`
	}) ([]byte, error) {
		notification, err := protobufArgument(request.Notification, &waE2E.HistorySyncNotification{})
		if err != nil {
			return nil, err
		}
		history, err := b.client.DownloadHistorySync(ctx, notification, request.SynchronousStorage)
		if err != nil {
			return nil, err
		}
		return proto.Marshal(history)
	}))
	routes.HandleFunc("POST /v1/media/delete", upstreamCall(b, true, func(ctx context.Context, request struct {
		MediaType   string `json:"mediaType"`
		DirectPath  string `json:"directPath"`
		EncFileHash []byte `json:"encFileHash"`
		EncHandle   string `json:"encHandle"`
	}) (any, error) {
		if request.MediaType == "" || request.DirectPath == "" {
			return nil, badRequest("Provide a media type and direct path.")
		}
		return noResult(b.client.DeleteMedia(ctx, whatsmeow.MediaType(request.MediaType), request.DirectPath,
			request.EncFileHash, request.EncHandle))
	}))
	routes.HandleFunc("POST /v1/media/upload-stream", func(w http.ResponseWriter, r *http.Request) {
		b.uploadStreamWith(w, r, func(body io.Reader, mediaType whatsmeow.MediaType) (whatsmeow.UploadResponse, error) {
			return withTemporaryFile(func(file *os.File) (whatsmeow.UploadResponse, error) {
				return b.client.UploadReader(r.Context(), body, file, mediaType)
			})
		})
	})
}

// download writes the downloaded bytes as a binary body, avoiding base64 for large media.
func download[Request any](b *bridge, run func(context.Context, Request) ([]byte, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var request Request
		if !decodeOptionalRequest(w, r, &request) || !b.requireConnected(w) {
			return
		}
		data, err := run(r.Context(), request)
		if err != nil {
			writeDownloadError(w, err)
			return
		}
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("Content-Length", strconv.Itoa(len(data)))
		_, _ = w.Write(data)
	}
}

// downloadToFile downloads into a private temporary file and streams it to the caller.
func downloadToFile[Request any](b *bridge, run func(context.Context, Request, whatsmeow.File) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var request Request
		if !decodeOptionalRequest(w, r, &request) || !b.requireConnected(w) {
			return
		}
		_, err := withTemporaryFile(func(file *os.File) (struct{}, error) {
			if err := run(r.Context(), request, file); err != nil {
				return struct{}{}, err
			}
			size, err := file.Seek(0, io.SeekEnd)
			if err == nil {
				_, err = file.Seek(0, io.SeekStart)
			}
			if err != nil {
				return struct{}{}, err
			}
			w.Header().Set("Content-Type", "application/octet-stream")
			w.Header().Set("Content-Length", strconv.FormatInt(size, 10))
			_ = http.NewResponseController(w).SetWriteDeadline(time.Time{})
			_, _ = io.Copy(w, file)
			return struct{}{}, nil
		})
		if err != nil {
			writeDownloadError(w, err)
		}
	}
}

func writeDownloadError(w http.ResponseWriter, err error) {
	var invalid badRequest
	var status whatsmeow.DownloadHTTPError
	switch {
	case errors.As(err, &invalid):
		http.Error(w, string(invalid), http.StatusBadRequest)
	case errors.Is(err, whatsmeow.ErrNothingDownloadableFound), errors.Is(err, whatsmeow.ErrUnknownMediaType):
		http.Error(w, "The message has no downloadable media.", http.StatusUnprocessableEntity)
	case errors.As(err, &status) && status.Response != nil &&
		(status.StatusCode == http.StatusForbidden || status.StatusCode == http.StatusNotFound || status.StatusCode == http.StatusGone):
		http.Error(w, "The media server no longer has this media. Request a media retry.", status.StatusCode)
	default:
		writeUpstreamResult(w, nil, err)
	}
}

// withTemporaryFile gives an upstream operation a private temporary file and removes it afterwards.
func withTemporaryFile[T any](use func(*os.File) (T, error)) (T, error) {
	file, err := os.CreateTemp("", "whatsmeow-bridge-*")
	if err != nil {
		var zero T
		return zero, err
	}
	defer os.Remove(file.Name())
	defer file.Close()
	return use(file)
}
