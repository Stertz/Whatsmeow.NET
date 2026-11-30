package main

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"go.mau.fi/whatsmeow"
	waBinary "go.mau.fi/whatsmeow/binary"
	"go.mau.fi/whatsmeow/types"
)

type sessionOperations interface {
	Logout(context.Context) error
	WaitForConnection(time.Duration) bool
	PairPhone(context.Context, string, bool, whatsmeow.PairClientType, string) (string, error)
	SetPassive(context.Context, bool) error
	SetForceActiveDeliveryReceipts(bool)
	SetMaxParallelRetryReceiptHandling(int64)
	AcceptTOSNotice(context.Context, string, string) error
	MarkNotDirty(context.Context, string, time.Time) error
	GetServerPushNotificationConfig(context.Context) (*waBinary.Node, error)
	RegisterForPushNotifications(context.Context, whatsmeow.PushConfig) error
	SendPasskeyConfirmation(context.Context) error
	SendPasskeyResponse(context.Context, *types.WebAuthnResponse) error
}

type pushConfigRequest struct {
	Type          string `json:"type"`
	Token         string `json:"token"`
	VoIPToken     string `json:"voipToken"`
	MessageIDKey  []byte `json:"messageIdEncryptionKey"`
	Endpoint      string `json:"endpoint"`
	Authorization []byte `json:"auth"`
	P256DH        []byte `json:"p256dh"`
}

func (b *bridge) registerSession(routes *http.ServeMux) {
	routes.HandleFunc("POST /v1/session/logout", upstreamCall(b, false, func(ctx context.Context, _ struct{}) (any, error) {
		if err := b.client.Logout(ctx); err != nil {
			return nil, err
		}
		b.paired.Store(false)
		if b.database != nil {
			return nil, b.loadDevice()
		}
		return nil, nil
	}))
	routes.HandleFunc("POST /v1/session/pair-phone", upstreamCall(b, false, func(ctx context.Context, request struct {
		Phone                string `json:"phone"`
		ShowPushNotification bool   `json:"showPushNotification"`
		ClientType           string `json:"clientType"`
		ClientDisplayName    string `json:"clientDisplayName"`
	}) (any, error) {
		if request.Phone == "" || request.ClientDisplayName == "" {
			return nil, badRequest("Provide a phone number and a client display name.")
		}
		return b.client.PairPhone(ctx, request.Phone, request.ShowPushNotification,
			whatsmeow.PairClientType(request.ClientType), request.ClientDisplayName)
	}))
	routes.HandleFunc("POST /v1/session/passive", upstreamCall(b, true, func(ctx context.Context, request struct {
		Passive bool `json:"passive"`
	}) (any, error) {
		return noResult(b.client.SetPassive(ctx, request.Passive))
	}))
	routes.HandleFunc("POST /v1/session/force-active-delivery-receipts", upstreamCall(b, false, func(_ context.Context, request struct {
		Active bool `json:"active"`
	}) (any, error) {
		b.client.SetForceActiveDeliveryReceipts(request.Active)
		return nil, nil
	}))
	routes.HandleFunc("POST /v1/session/max-parallel-retry-receipts", upstreamCall(b, false, func(_ context.Context, request struct {
		Limit int64 `json:"limit"`
	}) (any, error) {
		if request.Limit < 1 {
			return nil, badRequest("Provide a positive retry receipt limit.")
		}
		b.client.SetMaxParallelRetryReceiptHandling(request.Limit)
		return nil, nil
	}))
	routes.HandleFunc("POST /v1/session/tos-notice", upstreamCall(b, true, func(ctx context.Context, request struct {
		NoticeID string `json:"noticeId"`
		Stage    string `json:"stage"`
	}) (any, error) {
		if request.NoticeID == "" || request.Stage == "" {
			return nil, badRequest("Provide the notice ID and stage.")
		}
		return noResult(b.client.AcceptTOSNotice(ctx, request.NoticeID, request.Stage))
	}))
	routes.HandleFunc("POST /v1/session/not-dirty", upstreamCall(b, true, func(ctx context.Context, request struct {
		CleanType string    `json:"cleanType"`
		Timestamp time.Time `json:"timestamp"`
	}) (any, error) {
		if request.CleanType == "" {
			return nil, badRequest("Provide the dirty state type.")
		}
		return noResult(b.client.MarkNotDirty(ctx, request.CleanType, request.Timestamp))
	}))
	routes.HandleFunc("GET /v1/session/push-config", upstreamCall(b, true, func(ctx context.Context, _ struct{}) (any, error) {
		return b.client.GetServerPushNotificationConfig(ctx)
	}))
	routes.HandleFunc("POST /v1/session/push-config", upstreamCall(b, true, func(ctx context.Context, request pushConfigRequest) (any, error) {
		config, err := pushConfig(request)
		if err != nil {
			return nil, err
		}
		return noResult(b.client.RegisterForPushNotifications(ctx, config))
	}))
	routes.HandleFunc("POST /v1/session/passkey/confirm", upstreamCall(b, true, func(ctx context.Context, _ struct{}) (any, error) {
		return noResult(b.client.SendPasskeyConfirmation(ctx))
	}))
	routes.HandleFunc("POST /v1/session/passkey/response", upstreamCall(b, true, func(ctx context.Context, request struct {
		Credential json.RawMessage `json:"credential"`
	}) (any, error) {
		var response types.WebAuthnResponse
		if len(request.Credential) == 0 || json.Unmarshal(request.Credential, &response) != nil || response.ID == "" {
			return nil, badRequest("Provide a WebAuthn credential response.")
		}
		return noResult(b.client.SendPasskeyResponse(ctx, &response))
	}))
}

// waitForConnection runs outside the operation lock so that a concurrent connect can finish.
func (b *bridge) waitForConnection(w http.ResponseWriter, r *http.Request) {
	var request struct {
		TimeoutNanoseconds int64 `json:"timeoutNanoseconds"`
	}
	if !decodeOptionalRequest(w, r, &request) {
		return
	}
	b.mu.Lock()
	device := b.client
	b.mu.Unlock()
	if device == nil {
		http.Error(w, "The device is unavailable.", http.StatusServiceUnavailable)
		return
	}
	writeJSON(w, device.WaitForConnection(time.Duration(request.TimeoutNanoseconds)))
}

func pushConfig(request pushConfigRequest) (whatsmeow.PushConfig, error) {
	switch request.Type {
	case "fcm":
		if request.Token != "" {
			return &whatsmeow.FCMPushConfig{Token: request.Token}, nil
		}
	case "apns":
		if request.Token != "" {
			return &whatsmeow.APNsPushConfig{
				Token: request.Token, VoIPToken: request.VoIPToken, MsgIDEncKey: request.MessageIDKey,
			}, nil
		}
	case "web":
		if request.Endpoint != "" {
			return &whatsmeow.WebPushConfig{
				Endpoint: request.Endpoint, Auth: request.Authorization, P256DH: request.P256DH,
			}, nil
		}
	}
	return nil, badRequest("Provide an FCM, APNs, or web push configuration.")
}
