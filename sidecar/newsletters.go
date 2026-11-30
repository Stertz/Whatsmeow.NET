package main

import (
	"context"
	"io"
	"net/http"
	"os"
	"time"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/types"
)

type newsletterOperations interface {
	CreateNewsletter(context.Context, whatsmeow.CreateNewsletterParams) (*types.NewsletterMetadata, error)
	FollowNewsletter(context.Context, types.JID) error
	UnfollowNewsletter(context.Context, types.JID) error
	GetNewsletterInfo(context.Context, types.JID) (*types.NewsletterMetadata, error)
	GetNewsletterInfoWithInvite(context.Context, string) (*types.NewsletterMetadata, error)
	GetNewsletterMessages(context.Context, types.JID, *whatsmeow.GetNewsletterMessagesParams) ([]*types.NewsletterMessage, error)
	GetNewsletterMessageUpdates(context.Context, types.JID, *whatsmeow.GetNewsletterUpdatesParams) ([]*types.NewsletterMessage, error)
	GetSubscribedNewsletters(context.Context) ([]*types.NewsletterMetadata, error)
	NewsletterMarkViewed(context.Context, types.JID, []types.MessageServerID) error
	NewsletterSendReaction(context.Context, types.JID, types.MessageServerID, string, types.MessageID) error
	NewsletterSubscribeLiveUpdates(context.Context, types.JID) (time.Duration, error)
	NewsletterToggleMute(context.Context, types.JID, bool) error
	UploadNewsletter(context.Context, []byte, whatsmeow.MediaType) (whatsmeow.UploadResponse, error)
	UploadNewsletterReader(context.Context, io.ReadSeeker, whatsmeow.MediaType) (whatsmeow.UploadResponse, error)
}

type newsletterQuery struct {
	JID    string                `json:"jid"`
	Count  int                   `json:"count"`
	Before types.MessageServerID `json:"before"`
	Since  *time.Time            `json:"since"`
	After  types.MessageServerID `json:"after"`
}

func (b *bridge) registerNewsletters(routes *http.ServeMux) {
	routes.HandleFunc("POST /v1/newsletters", upstreamCall(b, true, func(ctx context.Context, request struct {
		Name        string `json:"name"`
		Description string `json:"description"`
		Picture     []byte `json:"picture"`
	}) (any, error) {
		if request.Name == "" {
			return nil, badRequest("Provide a newsletter name.")
		}
		return b.client.CreateNewsletter(ctx, whatsmeow.CreateNewsletterParams{
			Name: request.Name, Description: request.Description, Picture: request.Picture,
		})
	}))
	routes.HandleFunc("POST /v1/newsletters/follow", b.newsletterCommand(func(ctx context.Context, jid types.JID) error {
		return b.client.FollowNewsletter(ctx, jid)
	}))
	routes.HandleFunc("POST /v1/newsletters/unfollow", b.newsletterCommand(func(ctx context.Context, jid types.JID) error {
		return b.client.UnfollowNewsletter(ctx, jid)
	}))
	routes.HandleFunc("POST /v1/newsletters/info", upstreamCall(b, true, func(ctx context.Context, request jidRequest) (any, error) {
		jid, err := jidArgument(request.JID)
		if err != nil {
			return nil, err
		}
		return b.client.GetNewsletterInfo(ctx, jid)
	}))
	routes.HandleFunc("POST /v1/newsletters/info-from-invite", upstreamCall(b, true, func(ctx context.Context, request struct {
		Key string `json:"key"`
	}) (any, error) {
		if request.Key == "" {
			return nil, badRequest("Provide a newsletter invite key or link.")
		}
		return b.client.GetNewsletterInfoWithInvite(ctx, request.Key)
	}))
	routes.HandleFunc("POST /v1/newsletters/messages", upstreamCall(b, true, func(ctx context.Context, request newsletterQuery) (any, error) {
		jid, err := jidArgument(request.JID)
		if err != nil {
			return nil, err
		}
		return b.client.GetNewsletterMessages(ctx, jid, &whatsmeow.GetNewsletterMessagesParams{Count: request.Count, Before: request.Before})
	}))
	routes.HandleFunc("POST /v1/newsletters/message-updates", upstreamCall(b, true, func(ctx context.Context, request newsletterQuery) (any, error) {
		jid, err := jidArgument(request.JID)
		if err != nil {
			return nil, err
		}
		params := &whatsmeow.GetNewsletterUpdatesParams{Count: request.Count, After: request.After}
		if request.Since != nil {
			params.Since = *request.Since
		}
		return b.client.GetNewsletterMessageUpdates(ctx, jid, params)
	}))
	routes.HandleFunc("GET /v1/newsletters", upstreamCall(b, true, func(ctx context.Context, _ struct{}) (any, error) {
		return b.client.GetSubscribedNewsletters(ctx)
	}))
	routes.HandleFunc("POST /v1/newsletters/viewed", upstreamCall(b, true, func(ctx context.Context, request struct {
		JID       string                  `json:"jid"`
		ServerIDs []types.MessageServerID `json:"serverIds"`
	}) (any, error) {
		jid, err := jidArgument(request.JID)
		if err != nil || len(request.ServerIDs) == 0 {
			return nil, badRequest("Provide a newsletter JID and at least one server message ID.")
		}
		return noResult(b.client.NewsletterMarkViewed(ctx, jid, request.ServerIDs))
	}))
	routes.HandleFunc("POST /v1/newsletters/reaction", upstreamCall(b, true, func(ctx context.Context, request struct {
		JID       string                `json:"jid"`
		ServerID  types.MessageServerID `json:"serverId"`
		Reaction  string                `json:"reaction"`
		MessageID types.MessageID       `json:"messageId"`
	}) (any, error) {
		jid, err := jidArgument(request.JID)
		if err != nil {
			return nil, err
		}
		return noResult(b.client.NewsletterSendReaction(ctx, jid, request.ServerID, request.Reaction, request.MessageID))
	}))
	routes.HandleFunc("POST /v1/newsletters/live-updates", upstreamCall(b, true, func(ctx context.Context, request jidRequest) (any, error) {
		jid, err := jidArgument(request.JID)
		if err != nil {
			return nil, err
		}
		duration, err := b.client.NewsletterSubscribeLiveUpdates(ctx, jid)
		return int64(duration), err
	}))
	routes.HandleFunc("POST /v1/newsletters/mute", upstreamCall(b, true, func(ctx context.Context, request struct {
		JID  string `json:"jid"`
		Mute bool   `json:"mute"`
	}) (any, error) {
		jid, err := jidArgument(request.JID)
		if err != nil {
			return nil, err
		}
		return noResult(b.client.NewsletterToggleMute(ctx, jid, request.Mute))
	}))
	routes.HandleFunc("POST /v1/newsletters/media/upload", func(w http.ResponseWriter, r *http.Request) {
		b.uploadWith(w, r, func(data []byte, mediaType whatsmeow.MediaType) (whatsmeow.UploadResponse, error) {
			return b.client.UploadNewsletter(r.Context(), data, mediaType)
		})
	})
	routes.HandleFunc("POST /v1/newsletters/media/upload-stream", func(w http.ResponseWriter, r *http.Request) {
		b.uploadStreamWith(w, r, func(body io.Reader, mediaType whatsmeow.MediaType) (whatsmeow.UploadResponse, error) {
			return withSpooledBody(body, func(file *os.File) (whatsmeow.UploadResponse, error) {
				return b.client.UploadNewsletterReader(r.Context(), file, mediaType)
			})
		})
	})
}

func (b *bridge) newsletterCommand(command func(context.Context, types.JID) error) http.HandlerFunc {
	return upstreamCall(b, true, func(ctx context.Context, request jidRequest) (any, error) {
		jid, err := jidArgument(request.JID)
		if err != nil {
			return nil, err
		}
		return noResult(command(ctx, jid))
	})
}

// withSpooledBody copies a request body to a private temporary file for upstream readers that need to seek.
func withSpooledBody[T any](body io.Reader, use func(*os.File) (T, error)) (T, error) {
	return withTemporaryFile(func(file *os.File) (T, error) {
		var zero T
		if _, err := io.Copy(file, body); err != nil {
			return zero, badRequest("The binary request body could not be read.")
		}
		if _, err := file.Seek(0, io.SeekStart); err != nil {
			return zero, err
		}
		return use(file)
	})
}
