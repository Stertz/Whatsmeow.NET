package main

import (
	"context"
	"net/http"
	"net/url"
	"time"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/appstate"
	armadillo "go.mau.fi/whatsmeow/proto"
	"go.mau.fi/whatsmeow/proto/waMsgApplication"
	"go.mau.fi/whatsmeow/proto/waSyncAction"
	"go.mau.fi/whatsmeow/types"
	"golang.org/x/net/proxy"
)

type clientConfiguration interface {
	FetchAppState(context.Context, appstate.WAPatchName, bool, bool) error
	SendAppState(context.Context, appstate.PatchInfo) error
	SendFBMessage(context.Context, types.JID, armadillo.RealMessageApplicationSub,
		*waMsgApplication.MessageApplication_Metadata, ...whatsmeow.SendRequestExtra) (whatsmeow.SendResponse, error)
	SetProxy(whatsmeow.Proxy, ...whatsmeow.SetProxyOptions)
	SetProxyAddress(string, ...whatsmeow.SetProxyOptions) error
	SetSOCKSProxy(proxy.Dialer, ...whatsmeow.SetProxyOptions)
	SetMediaHTTPClient(*http.Client)
	SetWebsocketHTTPClient(*http.Client)
	SetPreLoginHTTPClient(*http.Client)
}

type proxyOptions struct {
	NoWebsocket bool `json:"noWebsocket"`
	OnlyLogin   bool `json:"onlyLogin"`
	NoMedia     bool `json:"noMedia"`
}

func (options proxyOptions) upstream() whatsmeow.SetProxyOptions {
	return whatsmeow.SetProxyOptions{NoWebsocket: options.NoWebsocket, OnlyLogin: options.OnlyLogin, NoMedia: options.NoMedia}
}

type httpClientRequest struct {
	TimeoutNanoseconds         int64  `json:"timeoutNanoseconds"`
	ProxyURL                   string `json:"proxyUrl"`
	DisableProxy               bool   `json:"disableProxy"`
	DisableKeepAlives          bool   `json:"disableKeepAlives"`
	MaxIdleConnsPerHost        int    `json:"maxIdleConnsPerHost"`
	IdleConnTimeoutNanoseconds int64  `json:"idleConnTimeoutNanoseconds"`
}

// client builds an HTTP client from the default transport, which uses the environment proxy unless configured otherwise.
func (request httpClientRequest) client() (*http.Client, error) {
	if request.TimeoutNanoseconds < 0 || request.IdleConnTimeoutNanoseconds < 0 || request.MaxIdleConnsPerHost < 0 {
		return nil, badRequest("Timeouts and connection limits cannot be negative.")
	}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	switch {
	case request.ProxyURL != "":
		address, err := proxyURL(request.ProxyURL)
		if err != nil {
			return nil, err
		}
		transport.Proxy = http.ProxyURL(address)
	case request.DisableProxy:
		transport.Proxy = nil
	}
	transport.DisableKeepAlives = request.DisableKeepAlives
	if request.MaxIdleConnsPerHost != 0 {
		transport.MaxIdleConnsPerHost = request.MaxIdleConnsPerHost
	}
	if request.IdleConnTimeoutNanoseconds != 0 {
		transport.IdleConnTimeout = time.Duration(request.IdleConnTimeoutNanoseconds)
	}
	return &http.Client{Transport: transport, Timeout: time.Duration(request.TimeoutNanoseconds)}, nil
}

func proxyURL(value string) (*url.URL, error) {
	address, err := url.Parse(value)
	if err != nil || address.Host == "" ||
		(address.Scheme != "http" && address.Scheme != "https" && address.Scheme != "socks5") {
		return nil, badRequest("Provide an http, https, or socks5 proxy URL.")
	}
	return address, nil
}

func (b *bridge) registerClientConfiguration(routes *http.ServeMux) {
	routes.HandleFunc("POST /v1/app-state/fetch", upstreamCall(b, true, func(ctx context.Context, request struct {
		Name            appstate.WAPatchName `json:"name"`
		FullSync        bool                 `json:"fullSync"`
		OnlyIfNotSynced bool                 `json:"onlyIfNotSynced"`
	}) (any, error) {
		if request.Name == "" {
			return nil, badRequest("Provide an app state patch name.")
		}
		return noResult(b.client.FetchAppState(ctx, request.Name, request.FullSync, request.OnlyIfNotSynced))
	}))
	routes.HandleFunc("POST /v1/app-state/send", upstreamCall(b, true, func(ctx context.Context, request struct {
		Timestamp *time.Time           `json:"timestamp"`
		Type      appstate.WAPatchName `json:"type"`
		Mutations []struct {
			Index   []string `json:"index"`
			Version int32    `json:"version"`
			Value   []byte   `json:"value"`
		} `json:"mutations"`
	}) (any, error) {
		if request.Type == "" || len(request.Mutations) == 0 {
			return nil, badRequest("Provide an app state patch type and at least one mutation.")
		}
		patch := appstate.PatchInfo{Type: request.Type}
		if request.Timestamp != nil {
			patch.Timestamp = *request.Timestamp
		}
		for _, mutation := range request.Mutations {
			value, err := protobufArgument(mutation.Value, &waSyncAction.SyncActionValue{})
			if err != nil || len(mutation.Index) == 0 {
				return nil, badRequest("Each mutation needs an index and an encoded WASyncAction.SyncActionValue.")
			}
			patch.Mutations = append(patch.Mutations, appstate.MutationInfo{Index: mutation.Index, Version: mutation.Version, Value: value})
		}
		return noResult(b.client.SendAppState(ctx, patch))
	}))
	routes.HandleFunc("POST /v1/messages/fb", upstreamCall(b, true, func(ctx context.Context, request struct {
		Recipient string          `json:"recipient"`
		Message   protobufInput   `json:"message"`
		Metadata  []byte          `json:"metadata"`
		Options   *rawSendOptions `json:"options"`
	}) (any, error) {
		recipient, err := jidArgument(request.Recipient)
		if err != nil {
			return nil, err
		}
		message, err := request.Message.message()
		if err != nil {
			return nil, err
		}
		application, ok := message.(armadillo.RealMessageApplicationSub)
		if !ok {
			return nil, badRequest("The protobuf message type is not a message application payload.")
		}
		var metadata *waMsgApplication.MessageApplication_Metadata
		if request.Metadata != nil {
			if metadata, err = protobufArgument(request.Metadata, &waMsgApplication.MessageApplication_Metadata{}); err != nil {
				return nil, err
			}
		}
		extras, err := sendExtras(request.Options)
		if err != nil {
			return nil, err
		}
		sent, err := b.client.SendFBMessage(ctx, recipient, application, metadata, extras...)
		return newSendResult(sent), err
	}))
	routes.HandleFunc("POST /v1/client/proxy", upstreamCall(b, false, func(_ context.Context, request struct {
		URL             string       `json:"url"`
		FromEnvironment bool         `json:"fromEnvironment"`
		Options         proxyOptions `json:"options"`
	}) (any, error) {
		var selected whatsmeow.Proxy
		switch {
		case request.URL != "" && request.FromEnvironment:
			return nil, badRequest("Use either a proxy URL or the environment proxy.")
		case request.URL != "":
			address, err := proxyURL(request.URL)
			if err != nil {
				return nil, err
			}
			selected = http.ProxyURL(address)
		case request.FromEnvironment:
			selected = http.ProxyFromEnvironment
		}
		b.client.SetProxy(selected, request.Options.upstream())
		return nil, nil
	}))
	routes.HandleFunc("POST /v1/client/proxy-address", upstreamCall(b, false, func(_ context.Context, request struct {
		Address string       `json:"address"`
		Options proxyOptions `json:"options"`
	}) (any, error) {
		if err := b.client.SetProxyAddress(request.Address, request.Options.upstream()); err != nil {
			return nil, badRequest("Provide a supported proxy address.")
		}
		return nil, nil
	}))
	routes.HandleFunc("POST /v1/client/socks-proxy", upstreamCall(b, false, func(_ context.Context, request struct {
		Address  string       `json:"address"`
		Username string       `json:"username"`
		Password string       `json:"password"`
		Options  proxyOptions `json:"options"`
	}) (any, error) {
		if request.Address == "" {
			return nil, badRequest("Provide the SOCKS5 proxy host and port.")
		}
		var auth *proxy.Auth
		if request.Username != "" || request.Password != "" {
			auth = &proxy.Auth{User: request.Username, Password: request.Password}
		}
		dialer, err := proxy.SOCKS5("tcp", request.Address, auth, proxy.Direct)
		if err != nil {
			return nil, badRequest("Provide a valid SOCKS5 proxy.")
		}
		b.client.SetSOCKSProxy(dialer, request.Options.upstream())
		return nil, nil
	}))
	for kind, set := range map[string]func(*http.Client){
		"media":     func(client *http.Client) { b.client.SetMediaHTTPClient(client) },
		"websocket": func(client *http.Client) { b.client.SetWebsocketHTTPClient(client) },
		"pre-login": func(client *http.Client) { b.client.SetPreLoginHTTPClient(client) },
	} {
		routes.HandleFunc("POST /v1/client/http/"+kind, upstreamCall(b, false, func(_ context.Context, request httpClientRequest) (any, error) {
			client, err := request.client()
			if err != nil {
				return nil, err
			}
			set(client)
			return nil, nil
		}))
	}
}
