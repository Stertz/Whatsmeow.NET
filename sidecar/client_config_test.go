package main

import (
	"context"
	"net/http"
	"net/url"
	"reflect"
	"testing"
	"time"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/appstate"
	armadillo "go.mau.fi/whatsmeow/proto"
	"go.mau.fi/whatsmeow/proto/waConsumerApplication"
	"go.mau.fi/whatsmeow/proto/waMsgApplication"
	"go.mau.fi/whatsmeow/proto/waSyncAction"
	"go.mau.fi/whatsmeow/types"
	"golang.org/x/net/proxy"
	"google.golang.org/protobuf/proto"
)

func TestClientConfigurationForwardsArguments(t *testing.T) {
	value := encoded(t, &waSyncAction.SyncActionValue{MuteAction: &waSyncAction.MuteAction{Muted: proto.Bool(true)}})
	consumer := encoded(t, &waConsumerApplication.ConsumerApplication{})
	metadata := encoded(t, &waMsgApplication.MessageApplication_Metadata{})
	options := whatsmeow.SetProxyOptions{NoWebsocket: true, OnlyLogin: true, NoMedia: true}
	runUpstreamCases(t, []upstreamCase{
		{
			name: "fetch app state", method: http.MethodPost, path: "/v1/app-state/fetch",
			body: `{"name":"regular_high","fullSync":true,"onlyIfNotSynced":true}`, upstream: "FetchAppState",
			arguments: []any{appstate.WAPatchRegularHigh, true, true}, status: http.StatusNoContent,
		},
		{
			name: "send app state", method: http.MethodPost, path: "/v1/app-state/send",
			body:      `{"timestamp":"2026-11-29T10:00:00Z","type":"regular_high","mutations":[{"index":["mute","12001@g.us"],"version":2,"value":"` + value + `"}]}`,
			upstream:  "SendAppState",
			arguments: []any{appstate.WAPatchRegularHigh, testTime, []string{"mute", "12001@g.us"}, int32(2), true},
			status:    http.StatusNoContent,
		},
		{
			name: "send app state without timestamp", method: http.MethodPost, path: "/v1/app-state/send",
			body:      `{"type":"regular","mutations":[{"index":["pin_v1"],"version":5,"value":"` + value + `"}]}`,
			upstream:  "SendAppState",
			arguments: []any{appstate.WAPatchRegular, time.Time{}, []string{"pin_v1"}, int32(5), true},
			status:    http.StatusNoContent,
		},
		{
			name: "send Messenger message", method: http.MethodPost, path: "/v1/messages/fb",
			body: `{"recipient":"15550100@s.whatsapp.net","message":{"protobufType":"WAConsumerApplication.ConsumerApplication","protobuf":"` +
				consumer + `"},"metadata":"` + metadata + `","options":{"id":"custom"}}`,
			upstream:  "SendFBMessage",
			arguments: []any{testUser, "WAConsumerApplication.ConsumerApplication", true, []whatsmeow.SendRequestExtra{{ID: "custom"}}},
			result:    whatsmeow.SendResponse{ID: "fb"}, response: `"ID":"fb"`,
		},
		{
			name: "send Messenger message without metadata", method: http.MethodPost, path: "/v1/messages/fb",
			body:      `{"recipient":"15550100@s.whatsapp.net","message":{"protobufType":"WAConsumerApplication.ConsumerApplication","protobuf":""}}`,
			upstream:  "SendFBMessage",
			arguments: []any{testUser, "WAConsumerApplication.ConsumerApplication", false, []whatsmeow.SendRequestExtra(nil)},
			result:    whatsmeow.SendResponse{ID: "fb"},
		},
		{
			name: "proxy URL", method: http.MethodPost, path: "/v1/client/proxy",
			body: `{"url":"http://127.0.0.1:3128","options":{"noWebsocket":true,"onlyLogin":true,"noMedia":true}}`, upstream: "SetProxy",
			arguments: []any{"http://127.0.0.1:3128", options}, status: http.StatusNoContent,
		},
		{
			name: "environment proxy", method: http.MethodPost, path: "/v1/client/proxy", body: `{"fromEnvironment":true}`,
			upstream: "SetProxy", arguments: []any{"environment", whatsmeow.SetProxyOptions{}}, status: http.StatusNoContent,
		},
		{
			name: "no proxy", method: http.MethodPost, path: "/v1/client/proxy", body: `{}`,
			upstream: "SetProxy", arguments: []any{"none", whatsmeow.SetProxyOptions{}}, status: http.StatusNoContent,
		},
		{
			name: "proxy address", method: http.MethodPost, path: "/v1/client/proxy-address",
			body: `{"address":"socks5://127.0.0.1:1080","options":{"noMedia":true}}`, upstream: "SetProxyAddress",
			arguments: []any{"socks5://127.0.0.1:1080", whatsmeow.SetProxyOptions{NoMedia: true}}, status: http.StatusNoContent,
		},
		{
			name: "SOCKS proxy", method: http.MethodPost, path: "/v1/client/socks-proxy",
			body:     `{"address":"127.0.0.1:1080","username":"user","password":"secret","options":{"onlyLogin":true}}`,
			upstream: "SetSOCKSProxy", arguments: []any{true, whatsmeow.SetProxyOptions{OnlyLogin: true}}, status: http.StatusNoContent,
		},
		{
			name: "SOCKS proxy without credentials", method: http.MethodPost, path: "/v1/client/socks-proxy",
			body: `{"address":"127.0.0.1:1080"}`, upstream: "SetSOCKSProxy", arguments: []any{true, whatsmeow.SetProxyOptions{}},
			status: http.StatusNoContent,
		},
		{
			name: "media HTTP client", method: http.MethodPost, path: "/v1/client/http/media",
			body:      `{"timeoutNanoseconds":30000000000,"proxyUrl":"https://127.0.0.1:8443","disableKeepAlives":true,"maxIdleConnsPerHost":4,"idleConnTimeoutNanoseconds":60000000000}`,
			upstream:  "SetMediaHTTPClient",
			arguments: []any{30 * time.Second, "https://127.0.0.1:8443", true, 4, time.Minute},
			status:    http.StatusNoContent,
		},
		{
			name: "websocket HTTP client", method: http.MethodPost, path: "/v1/client/http/websocket", body: `{"disableProxy":true}`,
			upstream: "SetWebsocketHTTPClient", arguments: []any{time.Duration(0), "none", false, 0, 90 * time.Second},
			status: http.StatusNoContent,
		},
		{
			name: "pre-login HTTP client", method: http.MethodPost, path: "/v1/client/http/pre-login", body: `{}`,
			upstream: "SetPreLoginHTTPClient", arguments: []any{time.Duration(0), "environment", false, 0, 90 * time.Second},
			status: http.StatusNoContent,
		},
	})
}

func TestClientConfigurationRejectsInvalidInput(t *testing.T) {
	value := encoded(t, &waSyncAction.SyncActionValue{})
	runRejectedCases(t, true, map[string][3]string{
		"fetch without name":       {http.MethodPost, "/v1/app-state/fetch", `{}`},
		"send without mutations":   {http.MethodPost, "/v1/app-state/send", `{"type":"regular"}`},
		"mutation without index":   {http.MethodPost, "/v1/app-state/send", `{"type":"regular","mutations":[{"value":"` + value + `"}]}`},
		"mutation without value":   {http.MethodPost, "/v1/app-state/send", `{"type":"regular","mutations":[{"index":["x"]}]}`},
		"fb invalid recipient":     {http.MethodPost, "/v1/messages/fb", `{"recipient":"bad"}`},
		"fb unknown type":          {http.MethodPost, "/v1/messages/fb", `{"recipient":"15550100@s.whatsapp.net","message":{"protobufType":"x"}}`},
		"fb not an application":    {http.MethodPost, "/v1/messages/fb", `{"recipient":"15550100@s.whatsapp.net","message":{"protobufType":"WAWebProtobufsE2E.Message","protobuf":""}}`},
		"fb bad metadata":          {http.MethodPost, "/v1/messages/fb", `{"recipient":"15550100@s.whatsapp.net","message":{"protobufType":"WAConsumerApplication.ConsumerApplication","protobuf":""},"metadata":"/w=="}`},
		"fb bad nodes":             {http.MethodPost, "/v1/messages/fb", `{"recipient":"15550100@s.whatsapp.net","message":{"protobufType":"WAConsumerApplication.ConsumerApplication","protobuf":""},"options":{"additionalNodes":["AQ=="]}}`},
		"proxy URL and env":        {http.MethodPost, "/v1/client/proxy", `{"url":"http://127.0.0.1:1","fromEnvironment":true}`},
		"proxy unsupported scheme": {http.MethodPost, "/v1/client/proxy", `{"url":"ftp://127.0.0.1:1"}`},
		"SOCKS without address":    {http.MethodPost, "/v1/client/socks-proxy", `{}`},
		"HTTP negative timeout":    {http.MethodPost, "/v1/client/http/media", `{"timeoutNanoseconds":-1}`},
		"HTTP bad proxy":           {http.MethodPost, "/v1/client/http/media", `{"proxyUrl":"127.0.0.1"}`},
	})
	device := &fakeDevice{connected: true}
	response := request(stubBridge(t, device, true).routes(testToken), http.MethodPost, "/v1/client/proxy-address",
		`{"address":"ftp://127.0.0.1:1"}`, testToken)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("expected an unsupported proxy address to be rejected, got %d", response.Code)
	}
}

func describeProxy(selected whatsmeow.Proxy) string {
	switch {
	case selected == nil:
		return "none"
	case reflect.ValueOf(selected).Pointer() == reflect.ValueOf(http.ProxyFromEnvironment).Pointer():
		return "environment"
	}
	address, _ := selected(&http.Request{URL: &url.URL{Scheme: "https", Host: "web.whatsapp.com"}})
	return address.String()
}

func describeClient(f *fakeUpstream, name string, client *http.Client) {
	transport := client.Transport.(*http.Transport)
	f.record(name, client.Timeout, describeProxy(transport.Proxy), transport.DisableKeepAlives, transport.MaxIdleConnsPerHost,
		transport.IdleConnTimeout)
}

func (f *fakeUpstream) FetchAppState(_ context.Context, name appstate.WAPatchName, fullSync, onlyIfNotSynced bool) error {
	_, err := fakeReturn[any](f, "FetchAppState", name, fullSync, onlyIfNotSynced)
	return err
}

func (f *fakeUpstream) SendAppState(_ context.Context, patch appstate.PatchInfo) error {
	mutation := patch.Mutations[0]
	_, err := fakeReturn[any](f, "SendAppState", patch.Type, patch.Timestamp, mutation.Index, mutation.Version,
		mutation.Value.GetMuteAction().GetMuted())
	return err
}

func (f *fakeUpstream) SendFBMessage(
	_ context.Context, to types.JID, message armadillo.RealMessageApplicationSub,
	metadata *waMsgApplication.MessageApplication_Metadata, extra ...whatsmeow.SendRequestExtra,
) (whatsmeow.SendResponse, error) {
	return fakeReturn[whatsmeow.SendResponse](f, "SendFBMessage", to,
		string(proto.MessageName(message)), metadata != nil, extra)
}

func (f *fakeUpstream) SetProxy(selected whatsmeow.Proxy, options ...whatsmeow.SetProxyOptions) {
	f.record("SetProxy", describeProxy(selected), options[0])
}

func (f *fakeUpstream) SetProxyAddress(address string, options ...whatsmeow.SetProxyOptions) error {
	f.record("SetProxyAddress", address, options[0])
	if _, err := proxyURL(address); err != nil {
		return err
	}
	return nil
}

func (f *fakeUpstream) SetSOCKSProxy(dialer proxy.Dialer, options ...whatsmeow.SetProxyOptions) {
	f.record("SetSOCKSProxy", dialer != nil, options[0])
}

func (f *fakeUpstream) SetMediaHTTPClient(client *http.Client) {
	describeClient(f, "SetMediaHTTPClient", client)
}

func (f *fakeUpstream) SetWebsocketHTTPClient(client *http.Client) {
	describeClient(f, "SetWebsocketHTTPClient", client)
}

func (f *fakeUpstream) SetPreLoginHTTPClient(client *http.Client) {
	describeClient(f, "SetPreLoginHTTPClient", client)
}
