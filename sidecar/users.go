package main

import (
	"context"
	"net/http"
	"time"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/types"
)

type userOperations interface {
	IsOnWhatsApp(context.Context, []string) ([]types.IsOnWhatsAppResponse, error)
	GetUserInfo(context.Context, []types.JID) (map[types.JID]types.UserInfo, error)
	GetProfilePictureInfo(context.Context, types.JID, *whatsmeow.GetProfilePictureParams) (*types.ProfilePictureInfo, error)
	GetBusinessProfile(context.Context, types.JID) (*types.BusinessProfile, error)
	GetContactQRLink(context.Context, bool) (string, error)
	ResolveContactQRLink(context.Context, string) (*types.ContactQRLinkTarget, error)
	ResolveBusinessMessageLink(context.Context, string) (*types.BusinessMessageLinkTarget, error)
	SetStatusMessage(context.Context, types.SetStatusInput) error
	SubscribePresence(context.Context, types.JID) error
	SetDisappearingTimer(context.Context, types.JID, time.Duration, time.Time) error
	SetDefaultDisappearingTimer(context.Context, time.Duration) error
	GetBotListV2(context.Context) ([]types.BotListInfo, error)
	GetBotProfiles(context.Context, []types.BotListInfo) ([]types.BotProfileInfo, error)
	StoreLIDPNMapping(context.Context, types.JID, types.JID)
	GetOrderDetails(context.Context, string, string) (*types.OrderDetails, error)
	FetchStickerPack(context.Context, string) (*types.StickerPack, error)
}

type jidRequest struct {
	JID string `json:"jid"`
}

type jidsRequest struct {
	JIDs []string `json:"jids"`
}

type codeRequest struct {
	Code string `json:"code"`
}

type profilePictureRequest struct {
	JID         string `json:"jid"`
	Preview     bool   `json:"preview"`
	ExistingID  string `json:"existingId"`
	IsCommunity bool   `json:"isCommunity"`
	CommonGID   string `json:"commonGid"`
	InviteCode  string `json:"inviteCode"`
	PersonaID   string `json:"personaId"`
}

type statusMessageRequest struct {
	Text            *string `json:"text"`
	Emoji           *string `json:"emoji"`
	DurationSeconds int64   `json:"durationSeconds"`
}

type disappearingTimerRequest struct {
	ChatJID          string     `json:"chatJid"`
	TimerNanoseconds int64      `json:"timerNanoseconds"`
	SettingTimestamp *time.Time `json:"settingTimestamp"`
}

type botRequest struct {
	BotJID    string `json:"botJid"`
	PersonaID string `json:"personaId"`
}

func (b *bridge) registerUsers(routes *http.ServeMux) {
	routes.HandleFunc("POST /v1/users/on-whatsapp", upstreamCall(b, true,
		func(ctx context.Context, request struct {
			Phones []string `json:"phones"`
		}) (any, error) {
			if len(request.Phones) == 0 {
				return nil, badRequest("Provide at least one phone number.")
			}
			return b.client.IsOnWhatsApp(ctx, request.Phones)
		}))
	routes.HandleFunc("POST /v1/users/info", upstreamCall(b, true, func(ctx context.Context, request jidsRequest) (any, error) {
		jids, err := jidArguments(request.JIDs)
		if err != nil {
			return nil, err
		}
		return b.client.GetUserInfo(ctx, jids)
	}))
	routes.HandleFunc("POST /v1/users/profile-picture", upstreamCall(b, true, b.getProfilePicture))
	routes.HandleFunc("POST /v1/users/business-profile", upstreamCall(b, true, func(ctx context.Context, request jidRequest) (any, error) {
		jid, err := jidArgument(request.JID)
		if err != nil {
			return nil, err
		}
		return b.client.GetBusinessProfile(ctx, jid)
	}))
	routes.HandleFunc("POST /v1/users/contact-link", upstreamCall(b, true, func(ctx context.Context, request struct {
		Revoke bool `json:"revoke"`
	}) (any, error) {
		return b.client.GetContactQRLink(ctx, request.Revoke)
	}))
	routes.HandleFunc("POST /v1/users/contact-link/resolve", upstreamCall(b, true, func(ctx context.Context, request codeRequest) (any, error) {
		if request.Code == "" {
			return nil, badRequest("Provide a contact link code.")
		}
		return b.client.ResolveContactQRLink(ctx, request.Code)
	}))
	routes.HandleFunc("POST /v1/users/business-link/resolve", upstreamCall(b, true, func(ctx context.Context, request codeRequest) (any, error) {
		if request.Code == "" {
			return nil, badRequest("Provide a business message link code.")
		}
		return b.client.ResolveBusinessMessageLink(ctx, request.Code)
	}))
	routes.HandleFunc("POST /v1/account/status-message", upstreamCall(b, true, b.setStatusMessage))
	routes.HandleFunc("POST /v1/users/presence/subscribe", upstreamCall(b, true, func(ctx context.Context, request jidRequest) (any, error) {
		jid, err := jidArgument(request.JID)
		if err != nil {
			return nil, err
		}
		return noResult(b.client.SubscribePresence(ctx, jid))
	}))
	routes.HandleFunc("POST /v1/chats/disappearing-timer", upstreamCall(b, true, func(ctx context.Context, request disappearingTimerRequest) (any, error) {
		chat, err := jidArgument(request.ChatJID)
		if err != nil {
			return nil, err
		}
		var setting time.Time
		if request.SettingTimestamp != nil {
			setting = *request.SettingTimestamp
		}
		return noResult(b.client.SetDisappearingTimer(ctx, chat, time.Duration(request.TimerNanoseconds), setting))
	}))
	routes.HandleFunc("POST /v1/account/default-disappearing-timer", upstreamCall(b, true, func(ctx context.Context, request struct {
		TimerNanoseconds int64 `json:"timerNanoseconds"`
	}) (any, error) {
		return noResult(b.client.SetDefaultDisappearingTimer(ctx, time.Duration(request.TimerNanoseconds)))
	}))
	routes.HandleFunc("GET /v1/bots", upstreamCall(b, true, func(ctx context.Context, _ struct{}) (any, error) {
		return b.client.GetBotListV2(ctx)
	}))
	routes.HandleFunc("POST /v1/bots/profiles", upstreamCall(b, true, b.getBotProfiles))
	routes.HandleFunc("POST /v1/users/lid-mapping", upstreamCall(b, false, func(ctx context.Context, request struct {
		First  string `json:"first"`
		Second string `json:"second"`
	}) (any, error) {
		first, err := jidArgument(request.First)
		if err != nil {
			return nil, err
		}
		second, err := jidArgument(request.Second)
		if err != nil {
			return nil, err
		}
		b.client.StoreLIDPNMapping(ctx, first, second)
		return nil, nil
	}))
	routes.HandleFunc("POST /v1/business/orders", upstreamCall(b, true, func(ctx context.Context, request struct {
		OrderID string `json:"orderId"`
		Token   string `json:"token"`
	}) (any, error) {
		if request.OrderID == "" || request.Token == "" {
			return nil, badRequest("Provide an order ID and token.")
		}
		return b.client.GetOrderDetails(ctx, request.OrderID, request.Token)
	}))
	routes.HandleFunc("POST /v1/stickers/packs", upstreamCall(b, true, func(ctx context.Context, request struct {
		PackID string `json:"packId"`
	}) (any, error) {
		if request.PackID == "" {
			return nil, badRequest("Provide a sticker pack ID.")
		}
		return b.client.FetchStickerPack(ctx, request.PackID)
	}))
}

func (b *bridge) getProfilePicture(ctx context.Context, request profilePictureRequest) (any, error) {
	jid, err := jidArgument(request.JID)
	if err != nil {
		return nil, err
	}
	common, err := optionalJIDArgument(request.CommonGID)
	if err != nil {
		return nil, err
	}
	return b.client.GetProfilePictureInfo(ctx, jid, &whatsmeow.GetProfilePictureParams{
		Preview: request.Preview, ExistingID: request.ExistingID, IsCommunity: request.IsCommunity,
		CommonGID: common, InviteCode: request.InviteCode, PersonaID: request.PersonaID,
	})
}

func (b *bridge) setStatusMessage(ctx context.Context, request statusMessageRequest) (any, error) {
	if request.Text == nil && request.Emoji == nil {
		return nil, badRequest("Provide status text, an emoji, or both.")
	}
	input := types.SetStatusInput{Text: request.Text}
	if request.Emoji != nil {
		input.Emoji = &types.SetStatusEmoji{Content: *request.Emoji}
	}
	input.Duration.Duration = time.Duration(request.DurationSeconds) * time.Second
	return noResult(b.client.SetStatusMessage(ctx, input))
}

func (b *bridge) getBotProfiles(ctx context.Context, request struct {
	Bots []botRequest `json:"bots"`
}) (any, error) {
	bots := make([]types.BotListInfo, 0, len(request.Bots))
	for _, bot := range request.Bots {
		jid, err := jidArgument(bot.BotJID)
		if err != nil {
			return nil, err
		}
		bots = append(bots, types.BotListInfo{BotJID: jid, PersonaID: bot.PersonaID})
	}
	return b.client.GetBotProfiles(ctx, bots)
}
