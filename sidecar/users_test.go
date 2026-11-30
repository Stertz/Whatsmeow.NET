package main

import (
	"errors"
	"net/http"
	"testing"
	"time"

	"go.mau.fi/whatsmeow"
	waBinary "go.mau.fi/whatsmeow/binary"
	"go.mau.fi/whatsmeow/proto/waVnameCert"
	"go.mau.fi/whatsmeow/types"
	"google.golang.org/protobuf/proto"
)

var (
	testUser  = types.NewJID("15550100", types.DefaultUserServer)
	testOther = types.NewJID("15550101", types.DefaultUserServer)
	testLID   = types.NewJID("100", types.HiddenUserServer)
	testGroup = types.NewJID("12001", types.GroupServer)
	testTime  = time.Date(2026, 11, 29, 10, 0, 0, 0, time.UTC)
)

func TestUserOperationsForwardArgumentsAndProjectResults(t *testing.T) {
	status := "Available"
	runUpstreamCases(t, []upstreamCase{
		{
			name: "is on WhatsApp", method: http.MethodPost, path: "/v1/users/on-whatsapp",
			body: `{"phones":["+15550100"]}`, upstream: "IsOnWhatsApp", arguments: []any{[]string{"+15550100"}},
			result: []types.IsOnWhatsAppResponse{{Query: "+15550100", JID: testUser, IsIn: true, VerifiedName: &types.VerifiedName{
				Details: &waVnameCert.VerifiedNameCertificate_Details{VerifiedName: proto.String("Example")}, Version: 2,
			}}},
			response: `"JID":"15550100@s.whatsapp.net"`,
		},
		{
			name: "user info", method: http.MethodPost, path: "/v1/users/info",
			body: `{"jids":["15550100@s.whatsapp.net"]}`, upstream: "GetUserInfo", arguments: []any{[]types.JID{testUser}},
			result:   map[types.JID]types.UserInfo{testUser: {Status: "Busy", Devices: []types.JID{testUser}, LID: testLID}},
			response: `"15550100@s.whatsapp.net":{"Devices":["15550100@s.whatsapp.net"],"LID":"100@lid","PictureID":"","Status":"Busy","VerifiedName":null}`,
		},
		{
			name: "profile picture", method: http.MethodPost, path: "/v1/users/profile-picture",
			body:     `{"jid":"12001@g.us","preview":true,"existingId":"old","isCommunity":true,"commonGid":"12001@g.us","inviteCode":"code","personaId":"persona"}`,
			upstream: "GetProfilePictureInfo", arguments: []any{testGroup, whatsmeow.GetProfilePictureParams{
				Preview: true, ExistingID: "old", IsCommunity: true, CommonGID: testGroup, InviteCode: "code", PersonaID: "persona",
			}},
			result:   &types.ProfilePictureInfo{URL: "https://example.invalid/p", ID: "1", Type: "preview", Hash: []byte{1}},
			response: `"Hash":"AQ=="`,
		},
		{
			name: "missing profile picture", method: http.MethodPost, path: "/v1/users/profile-picture",
			body: `{"jid":"15550100@s.whatsapp.net"}`, upstream: "GetProfilePictureInfo",
			result: (*types.ProfilePictureInfo)(nil), response: `null`,
		},
		{
			name: "business profile", method: http.MethodPost, path: "/v1/users/business-profile",
			body: `{"jid":"15550100@s.whatsapp.net"}`, upstream: "GetBusinessProfile", arguments: []any{testUser},
			result: &types.BusinessProfile{JID: testUser, Categories: []types.Category{{ID: "1", Name: "Shop"}},
				ProfileOptions: map[string]string{"cart": "true"}, BusinessHours: []types.BusinessHoursConfig{{DayOfWeek: "mon"}}},
			response: `"ProfileOptions":{"cart":"true"}`,
		},
		{
			name: "contact link", method: http.MethodPost, path: "/v1/users/contact-link", body: `{"revoke":true}`,
			upstream: "GetContactQRLink", arguments: []any{true}, result: "link-code", response: `"link-code"`,
		},
		{
			name: "resolve contact link", method: http.MethodPost, path: "/v1/users/contact-link/resolve", body: `{"code":"c"}`,
			upstream: "ResolveContactQRLink", arguments: []any{"c"},
			result: &types.ContactQRLinkTarget{JID: testUser, Type: "contact", PushName: "Casey"}, response: `"PushName":"Casey"`,
		},
		{
			name: "resolve business link", method: http.MethodPost, path: "/v1/users/business-link/resolve", body: `{"code":"b"}`,
			upstream: "ResolveBusinessMessageLink", arguments: []any{"b"},
			result: &types.BusinessMessageLinkTarget{JID: testUser, Message: "Hello"}, response: `"Message":"Hello"`,
		},
		{
			name: "status message", method: http.MethodPost, path: "/v1/account/status-message",
			body: `{"text":"Available","emoji":"🙂","durationSeconds":60}`, upstream: "SetStatusMessage",
			arguments: []any{func() types.SetStatusInput {
				input := types.SetStatusInput{Text: &status, Emoji: &types.SetStatusEmoji{Content: "🙂"}}
				input.Duration.Duration = time.Minute
				return input
			}()},
			status: http.StatusNoContent,
		},
		{
			name: "subscribe presence", method: http.MethodPost, path: "/v1/users/presence/subscribe",
			body: `{"jid":"15550100@s.whatsapp.net"}`, upstream: "SubscribePresence", arguments: []any{testUser},
			status: http.StatusNoContent,
		},
		{
			name: "disappearing timer", method: http.MethodPost, path: "/v1/chats/disappearing-timer",
			body:     `{"chatJid":"12001@g.us","timerNanoseconds":86400000000000,"settingTimestamp":"2026-11-29T10:00:00Z"}`,
			upstream: "SetDisappearingTimer", arguments: []any{testGroup, 24 * time.Hour, testTime}, status: http.StatusNoContent,
		},
		{
			name: "disappearing timer without timestamp", method: http.MethodPost, path: "/v1/chats/disappearing-timer",
			body:     `{"chatJid":"12001@g.us","timerNanoseconds":0}`,
			upstream: "SetDisappearingTimer", arguments: []any{testGroup, time.Duration(0), time.Time{}}, status: http.StatusNoContent,
		},
		{
			name: "default disappearing timer", method: http.MethodPost, path: "/v1/account/default-disappearing-timer",
			body: `{"timerNanoseconds":604800000000000}`, upstream: "SetDefaultDisappearingTimer",
			arguments: []any{7 * 24 * time.Hour}, status: http.StatusNoContent,
		},
		{
			name: "bots", method: http.MethodGet, path: "/v1/bots", upstream: "GetBotListV2", arguments: []any{},
			result: []types.BotListInfo{{BotJID: testUser, PersonaID: "p"}}, response: `"BotJID":"15550100@s.whatsapp.net"`,
		},
		{
			name: "bot profiles", method: http.MethodPost, path: "/v1/bots/profiles",
			body: `{"bots":[{"botJid":"15550100@s.whatsapp.net","personaId":"p"}]}`, upstream: "GetBotProfiles",
			arguments: []any{[]types.BotListInfo{{BotJID: testUser, PersonaID: "p"}}},
			result:    []types.BotProfileInfo{{JID: testUser, Commands: []types.BotProfileCommand{{Name: "/help"}}}},
			response:  `"Commands":[{"Description":"","Name":"/help"}]`,
		},
		{
			name: "LID mapping", method: http.MethodPost, path: "/v1/users/lid-mapping",
			body: `{"first":"100@lid","second":"15550100@s.whatsapp.net"}`, upstream: "StoreLIDPNMapping",
			arguments: []any{testLID, testUser}, status: http.StatusNoContent,
		},
		{
			name: "order details", method: http.MethodPost, path: "/v1/business/orders", body: `{"orderId":"o","token":"dA=="}`,
			upstream: "GetOrderDetails", arguments: []any{"o", "dA=="},
			result:   &types.OrderDetails{ID: "o", CreatedAt: testTime, Products: []types.OrderProduct{{ID: "p", Quantity: 2}}},
			response: `"CreatedAt":"2026-11-29T10:00:00Z"`,
		},
		{
			name: "sticker pack", method: http.MethodPost, path: "/v1/stickers/packs", body: `{"packId":"pack"}`,
			upstream: "FetchStickerPack", arguments: []any{"pack"},
			result:   &types.StickerPack{StickerPackID: "pack", Stickers: []*types.StickerPackItem{{MediaKey: []byte{1}, Emojis: []string{"🙂"}}}},
			response: `"Emojis":["🙂"]`,
		},
	})
}

func TestUserOperationsRejectInvalidInput(t *testing.T) {
	runRejectedCases(t, true, map[string][3]string{
		"no phones":           {http.MethodPost, "/v1/users/on-whatsapp", `{"phones":[]}`},
		"invalid user":        {http.MethodPost, "/v1/users/info", `{"jids":["invalid"]}`},
		"invalid picture":     {http.MethodPost, "/v1/users/profile-picture", `{"jid":""}`},
		"invalid common":      {http.MethodPost, "/v1/users/profile-picture", `{"jid":"12001@g.us","commonGid":"bad"}`},
		"invalid business":    {http.MethodPost, "/v1/users/business-profile", `{"jid":"bad"}`},
		"empty contact code":  {http.MethodPost, "/v1/users/contact-link/resolve", `{}`},
		"empty business code": {http.MethodPost, "/v1/users/business-link/resolve", `{"code":""}`},
		"empty status":        {http.MethodPost, "/v1/account/status-message", `{}`},
		"invalid presence":    {http.MethodPost, "/v1/users/presence/subscribe", `{"jid":"bad"}`},
		"invalid timer chat":  {http.MethodPost, "/v1/chats/disappearing-timer", `{"chatJid":"bad"}`},
		"invalid bot":         {http.MethodPost, "/v1/bots/profiles", `{"bots":[{"botJid":"bad"}]}`},
		"invalid first":       {http.MethodPost, "/v1/users/lid-mapping", `{"first":"bad","second":"15550100@s.whatsapp.net"}`},
		"invalid second":      {http.MethodPost, "/v1/users/lid-mapping", `{"first":"100@lid","second":"bad"}`},
		"missing order token": {http.MethodPost, "/v1/business/orders", `{"orderId":"o"}`},
		"missing pack":        {http.MethodPost, "/v1/stickers/packs", `{}`},
		"unknown field":       {http.MethodPost, "/v1/users/info", `{"unknown":true}`},
		"two objects":         {http.MethodPost, "/v1/users/info", `{}{}`},
	})
	runRejectedCases(t, false, map[string][3]string{
		"disconnected": {http.MethodPost, "/v1/users/on-whatsapp", `{"phones":["+15550100"]}`},
	})
}

func TestUpstreamCallMapsErrorsWithoutDisclosingThem(t *testing.T) {
	for _, test := range []struct {
		err    error
		status int
	}{
		{errors.New("private upstream data"), http.StatusBadGateway},
		{whatsmeow.ErrNotLoggedIn, http.StatusConflict},
		{whatsmeow.ErrNotConnected, http.StatusConflict},
	} {
		device := &fakeDevice{connected: true}
		device.err = test.err
		response := request(stubBridge(t, device, true).routes(testToken), http.MethodPost, "/v1/users/contact-link", "", testToken)
		if response.Code != test.status || containsPrivate(response) {
			t.Fatalf("expected %d for %v, got %d %s", test.status, test.err, response.Code, response.Body.String())
		}
	}
	unencodable := &fakeDevice{connected: true}
	unencodable.results = map[string]any{"GetServerPushNotificationConfig": &waBinary.Node{
		Tag: "config", Content: map[float64]string{1: "unsupported"},
	}}
	response := request(stubBridge(t, unencodable, true).routes(testToken), http.MethodGet, "/v1/session/push-config", "", testToken)
	if response.Code != http.StatusInternalServerError {
		t.Fatalf("expected an encoding failure, got %d", response.Code)
	}
	oversized := request(stubBridge(t, &fakeDevice{connected: true}, true).routes(testToken), http.MethodPost,
		"/v1/users/info", `{"jids":["`+string(make([]byte, maxUpstreamRequestBytes))+`"]}`, testToken)
	if oversized.Code != http.StatusBadRequest {
		t.Fatalf("expected an oversized request to be rejected, got %d", oversized.Code)
	}
}

func TestSessionOperationsForwardArgumentsAndProjectResults(t *testing.T) {
	runUpstreamCases(t, []upstreamCase{
		{
			name: "pair phone", method: http.MethodPost, path: "/v1/session/pair-phone",
			body:     `{"phone":"+15550100","showPushNotification":true,"clientType":"1","clientDisplayName":"Chrome (Linux)"}`,
			upstream: "PairPhone", arguments: []any{"+15550100", true, whatsmeow.PairClientChrome, "Chrome (Linux)"},
			result: "ABCD-EFGH", response: `"ABCD-EFGH"`,
		},
		{
			name: "passive", method: http.MethodPost, path: "/v1/session/passive", body: `{"passive":true}`,
			upstream: "SetPassive", arguments: []any{true}, status: http.StatusNoContent,
		},
		{
			name: "active delivery receipts", method: http.MethodPost, path: "/v1/session/force-active-delivery-receipts",
			body: `{"active":true}`, upstream: "SetForceActiveDeliveryReceipts", arguments: []any{true}, status: http.StatusNoContent,
		},
		{
			name: "retry receipts", method: http.MethodPost, path: "/v1/session/max-parallel-retry-receipts",
			body: `{"limit":4}`, upstream: "SetMaxParallelRetryReceiptHandling", arguments: []any{int64(4)}, status: http.StatusNoContent,
		},
		{
			name: "terms notice", method: http.MethodPost, path: "/v1/session/tos-notice", body: `{"noticeId":"n","stage":"5"}`,
			upstream: "AcceptTOSNotice", arguments: []any{"n", "5"}, status: http.StatusNoContent,
		},
		{
			name: "not dirty", method: http.MethodPost, path: "/v1/session/not-dirty",
			body: `{"cleanType":"groups","timestamp":"2026-11-29T10:00:00Z"}`, upstream: "MarkNotDirty",
			arguments: []any{"groups", testTime}, status: http.StatusNoContent,
		},
		{
			name: "push config", method: http.MethodGet, path: "/v1/session/push-config", upstream: "GetServerPushNotificationConfig",
			result:   &waBinary.Node{Tag: "config", Attrs: waBinary.Attrs{"jid": testUser}, Content: []waBinary.Node{{Tag: "item"}}},
			response: `"Attrs":{"jid":"15550100@s.whatsapp.net"}`,
		},
		{
			name: "FCM push", method: http.MethodPost, path: "/v1/session/push-config", body: `{"type":"fcm","token":"t"}`,
			upstream: "RegisterForPushNotifications", arguments: []any{&whatsmeow.FCMPushConfig{Token: "t"}}, status: http.StatusNoContent,
		},
		{
			name: "APNs push", method: http.MethodPost, path: "/v1/session/push-config",
			body: `{"type":"apns","token":"t","voipToken":"v","messageIdEncryptionKey":"AQ=="}`, upstream: "RegisterForPushNotifications",
			arguments: []any{&whatsmeow.APNsPushConfig{Token: "t", VoIPToken: "v", MsgIDEncKey: []byte{1}}}, status: http.StatusNoContent,
		},
		{
			name: "web push", method: http.MethodPost, path: "/v1/session/push-config",
			body:     `{"type":"web","endpoint":"https://example.invalid/push","auth":"AQ==","p256dh":"Ag=="}`,
			upstream: "RegisterForPushNotifications", arguments: []any{&whatsmeow.WebPushConfig{
				Endpoint: "https://example.invalid/push", Auth: []byte{1}, P256DH: []byte{2},
			}}, status: http.StatusNoContent,
		},
		{
			name: "passkey confirmation", method: http.MethodPost, path: "/v1/session/passkey/confirm",
			upstream: "SendPasskeyConfirmation", arguments: []any{}, status: http.StatusNoContent,
		},
		{
			name: "passkey response", method: http.MethodPost, path: "/v1/session/passkey/response",
			body:     `{"credential":{"id":"credential","rawId":"AQ","type":"public-key","authenticatorAttachment":"platform","response":{"clientDataJSON":"Ag","authenticatorData":"Aw","signature":"BA"}}}`,
			upstream: "SendPasskeyResponse", arguments: []any{types.WebAuthnResponse{
				ID: "credential", RawID: []byte{1}, Type: "public-key", Response: types.WebAuthnResponseData{
					ClientDataJSON: []byte{2}, AuthenticatorData: []byte{3}, Signature: []byte{4},
				},
			}}, status: http.StatusNoContent,
		},
	})
}

func TestSessionOperationsRejectInvalidInput(t *testing.T) {
	runRejectedCases(t, true, map[string][3]string{
		"pair without phone":   {http.MethodPost, "/v1/session/pair-phone", `{"clientDisplayName":"Chrome (Linux)"}`},
		"zero retry limit":     {http.MethodPost, "/v1/session/max-parallel-retry-receipts", `{"limit":0}`},
		"missing notice stage": {http.MethodPost, "/v1/session/tos-notice", `{"noticeId":"n"}`},
		"missing clean type":   {http.MethodPost, "/v1/session/not-dirty", `{}`},
		"unknown push":         {http.MethodPost, "/v1/session/push-config", `{"type":"sms","token":"t"}`},
		"FCM without token":    {http.MethodPost, "/v1/session/push-config", `{"type":"fcm"}`},
		"APNs without token":   {http.MethodPost, "/v1/session/push-config", `{"type":"apns"}`},
		"web without endpoint": {http.MethodPost, "/v1/session/push-config", `{"type":"web"}`},
		"missing credential":   {http.MethodPost, "/v1/session/passkey/response", `{}`},
		"invalid credential":   {http.MethodPost, "/v1/session/passkey/response", `{"credential":{"id":""}}`},
	})
}

func TestLogoutReloadsAFreshDevice(t *testing.T) {
	database, err := openStore(t.Context(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })
	device := &fakeDevice{connected: true}
	b := stubBridge(t, device, true)
	b.database = database

	response := request(b.routes(testToken), http.MethodPost, "/v1/session/logout", "", testToken)

	if response.Code != http.StatusNoContent || b.paired.Load() || b.client == device || b.client == nil {
		t.Fatalf("logout must reload an unpaired device, got %d", response.Code)
	}
	failing := &fakeDevice{connected: true}
	failing.err = errors.New("logout failed")
	b = stubBridge(t, failing, true)
	if response := request(b.routes(testToken), http.MethodPost, "/v1/session/logout", "", testToken); response.Code != http.StatusBadGateway ||
		!b.paired.Load() {
		t.Fatalf("a failed logout must keep the device, got %d", response.Code)
	}
	withoutStore := stubBridge(t, &fakeDevice{connected: true}, true)
	if response := request(withoutStore.routes(testToken), http.MethodPost, "/v1/session/logout", "", testToken); response.Code != http.StatusNoContent {
		t.Fatalf("unexpected logout status: %d", response.Code)
	}
}

func TestWaitForConnectionReturnsTheUpstreamResult(t *testing.T) {
	device := &fakeDevice{}
	device.results = map[string]any{"WaitForConnection": true}
	b := stubBridge(t, device, true)

	response := request(b.routes(testToken), http.MethodPost, "/v1/session/wait", `{"timeoutNanoseconds":1000000000}`, testToken)

	if response.Code != http.StatusOK || decode[bool](t, response) != true || device.calls["WaitForConnection"][0] != time.Second {
		t.Fatalf("unexpected wait response: %d %s", response.Code, response.Body.String())
	}
	if response := request(b.routes(testToken), http.MethodPost, "/v1/session/wait", `{"x":1}`, testToken); response.Code != http.StatusBadRequest {
		t.Fatalf("expected invalid input to be rejected, got %d", response.Code)
	}
	if response := request((&bridge{}).routes(testToken), http.MethodPost, "/v1/session/wait", "", testToken); response.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected a missing device to be unavailable, got %d", response.Code)
	}
}
