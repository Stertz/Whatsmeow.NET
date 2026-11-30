package main

import (
	"context"
	"time"

	"go.mau.fi/whatsmeow"
	waBinary "go.mau.fi/whatsmeow/binary"
	"go.mau.fi/whatsmeow/types"
)

func (f *fakeUpstream) IsOnWhatsApp(_ context.Context, phones []string) ([]types.IsOnWhatsAppResponse, error) {
	return fakeReturn[[]types.IsOnWhatsAppResponse](f, "IsOnWhatsApp", phones)
}

func (f *fakeUpstream) GetUserInfo(_ context.Context, jids []types.JID) (map[types.JID]types.UserInfo, error) {
	return fakeReturn[map[types.JID]types.UserInfo](f, "GetUserInfo", jids)
}

func (f *fakeUpstream) GetProfilePictureInfo(
	_ context.Context, jid types.JID, params *whatsmeow.GetProfilePictureParams,
) (*types.ProfilePictureInfo, error) {
	return fakeReturn[*types.ProfilePictureInfo](f, "GetProfilePictureInfo", jid, *params)
}

func (f *fakeUpstream) GetBusinessProfile(_ context.Context, jid types.JID) (*types.BusinessProfile, error) {
	return fakeReturn[*types.BusinessProfile](f, "GetBusinessProfile", jid)
}

func (f *fakeUpstream) GetContactQRLink(_ context.Context, revoke bool) (string, error) {
	return fakeReturn[string](f, "GetContactQRLink", revoke)
}

func (f *fakeUpstream) ResolveContactQRLink(_ context.Context, code string) (*types.ContactQRLinkTarget, error) {
	return fakeReturn[*types.ContactQRLinkTarget](f, "ResolveContactQRLink", code)
}

func (f *fakeUpstream) ResolveBusinessMessageLink(_ context.Context, code string) (*types.BusinessMessageLinkTarget, error) {
	return fakeReturn[*types.BusinessMessageLinkTarget](f, "ResolveBusinessMessageLink", code)
}

func (f *fakeUpstream) SetStatusMessage(_ context.Context, input types.SetStatusInput) error {
	_, err := fakeReturn[any](f, "SetStatusMessage", input)
	return err
}

func (f *fakeUpstream) SubscribePresence(_ context.Context, jid types.JID) error {
	_, err := fakeReturn[any](f, "SubscribePresence", jid)
	return err
}

func (f *fakeUpstream) SetDisappearingTimer(_ context.Context, chat types.JID, timer time.Duration, setting time.Time) error {
	_, err := fakeReturn[any](f, "SetDisappearingTimer", chat, timer, setting)
	return err
}

func (f *fakeUpstream) SetDefaultDisappearingTimer(_ context.Context, timer time.Duration) error {
	_, err := fakeReturn[any](f, "SetDefaultDisappearingTimer", timer)
	return err
}

func (f *fakeUpstream) GetBotListV2(context.Context) ([]types.BotListInfo, error) {
	return fakeReturn[[]types.BotListInfo](f, "GetBotListV2")
}

func (f *fakeUpstream) GetBotProfiles(_ context.Context, bots []types.BotListInfo) ([]types.BotProfileInfo, error) {
	return fakeReturn[[]types.BotProfileInfo](f, "GetBotProfiles", bots)
}

func (f *fakeUpstream) StoreLIDPNMapping(_ context.Context, first, second types.JID) {
	f.record("StoreLIDPNMapping", first, second)
}

func (f *fakeUpstream) GetOrderDetails(_ context.Context, orderID, token string) (*types.OrderDetails, error) {
	return fakeReturn[*types.OrderDetails](f, "GetOrderDetails", orderID, token)
}

func (f *fakeUpstream) FetchStickerPack(_ context.Context, packID string) (*types.StickerPack, error) {
	return fakeReturn[*types.StickerPack](f, "FetchStickerPack", packID)
}

func (f *fakeUpstream) Logout(context.Context) error {
	_, err := fakeReturn[any](f, "Logout")
	return err
}

func (f *fakeUpstream) WaitForConnection(timeout time.Duration) bool {
	result, _ := fakeReturn[bool](f, "WaitForConnection", timeout)
	return result
}

func (f *fakeUpstream) PairPhone(
	_ context.Context, phone string, show bool, client whatsmeow.PairClientType, name string,
) (string, error) {
	return fakeReturn[string](f, "PairPhone", phone, show, client, name)
}

func (f *fakeUpstream) SetPassive(_ context.Context, passive bool) error {
	_, err := fakeReturn[any](f, "SetPassive", passive)
	return err
}

func (f *fakeUpstream) SetForceActiveDeliveryReceipts(active bool) {
	f.record("SetForceActiveDeliveryReceipts", active)
}

func (f *fakeUpstream) SetMaxParallelRetryReceiptHandling(limit int64) {
	f.record("SetMaxParallelRetryReceiptHandling", limit)
}

func (f *fakeUpstream) AcceptTOSNotice(_ context.Context, id, stage string) error {
	_, err := fakeReturn[any](f, "AcceptTOSNotice", id, stage)
	return err
}

func (f *fakeUpstream) MarkNotDirty(_ context.Context, cleanType string, timestamp time.Time) error {
	_, err := fakeReturn[any](f, "MarkNotDirty", cleanType, timestamp)
	return err
}

func (f *fakeUpstream) GetServerPushNotificationConfig(context.Context) (*waBinary.Node, error) {
	return fakeReturn[*waBinary.Node](f, "GetServerPushNotificationConfig")
}

func (f *fakeUpstream) RegisterForPushNotifications(_ context.Context, config whatsmeow.PushConfig) error {
	_, err := fakeReturn[any](f, "RegisterForPushNotifications", config)
	return err
}

func (f *fakeUpstream) SendPasskeyConfirmation(context.Context) error {
	_, err := fakeReturn[any](f, "SendPasskeyConfirmation")
	return err
}

func (f *fakeUpstream) SendPasskeyResponse(_ context.Context, response *types.WebAuthnResponse) error {
	_, err := fakeReturn[any](f, "SendPasskeyResponse", *response)
	return err
}
