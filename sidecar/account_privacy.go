package main

import (
	"context"
	"net/http"

	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
)

type accountPrivacy interface {
	GetPrivacySettings(context.Context) types.PrivacySettings
	TryFetchPrivacySettings(context.Context, bool) (*types.PrivacySettings, error)
	SetPrivacySetting(context.Context, types.PrivacySettingType, types.PrivacySetting) (types.PrivacySettings, error)
	GetStatusPrivacy(context.Context) ([]types.StatusPrivacy, error)
	GetBlocklist(context.Context, string) (*types.Blocklist, error)
	UpdateBlocklist(context.Context, types.JID, events.BlocklistChangeAction, string) (*types.Blocklist, error)
	GetUserDevicesContext(context.Context, []types.JID) ([]types.JID, error)
}

func (b *bridge) registerAccountPrivacy(routes *http.ServeMux) {
	routes.HandleFunc("GET /v1/account/privacy", b.getPrivacySettings)
	routes.HandleFunc("POST /v1/account/privacy/fetch", b.fetchPrivacySettings)
	routes.HandleFunc("POST /v1/account/privacy", b.setPrivacySetting)
	routes.HandleFunc("GET /v1/account/status-privacy", b.getStatusPrivacy)
	routes.HandleFunc("GET /v1/account/blocklist", b.getBlocklist)
	routes.HandleFunc("POST /v1/account/blocklist", b.updateBlocklist)
	routes.HandleFunc("POST /v1/users/devices", b.getUserDevices)
}

type privacySettings struct {
	GroupAdd     types.PrivacySetting `json:"groupAdd"`
	LastSeen     types.PrivacySetting `json:"lastSeen"`
	Status       types.PrivacySetting `json:"status"`
	Profile      types.PrivacySetting `json:"profile"`
	ReadReceipts types.PrivacySetting `json:"readReceipts"`
	CallAdd      types.PrivacySetting `json:"callAdd"`
	Online       types.PrivacySetting `json:"online"`
	Messages     types.PrivacySetting `json:"messages"`
	Defense      types.PrivacySetting `json:"defense"`
	Stickers     types.PrivacySetting `json:"stickers"`
}

func (b *bridge) getPrivacySettings(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, privacySettings(b.client.GetPrivacySettings(r.Context())))
}

func (b *bridge) fetchPrivacySettings(w http.ResponseWriter, r *http.Request) {
	var request struct {
		IgnoreCache bool `json:"ignoreCache"`
	}
	if !decodeRequest(w, r, 65536, &request) {
		return
	}
	settings, err := b.client.TryFetchPrivacySettings(r.Context(), request.IgnoreCache)
	if err != nil {
		http.Error(w, "Whatsmeow could not fetch privacy settings.", http.StatusBadGateway)
		return
	}
	writeJSON(w, privacySettings(*settings))
}

func (b *bridge) setPrivacySetting(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Name  types.PrivacySettingType `json:"name"`
		Value types.PrivacySetting     `json:"value"`
	}
	if !decodeRequest(w, r, 65536, &request) {
		return
	}
	if request.Name == "" {
		http.Error(w, "Provide the privacy setting name.", http.StatusBadRequest)
		return
	}
	if !b.requireConnected(w) {
		return
	}
	settings, err := b.client.SetPrivacySetting(r.Context(), request.Name, request.Value)
	if err != nil {
		http.Error(w, "Whatsmeow could not update privacy settings.", http.StatusBadGateway)
		return
	}
	writeJSON(w, privacySettings(settings))
}

type statusPrivacy struct {
	Type      types.StatusPrivacyType `json:"type"`
	List      []string                `json:"list"`
	IsDefault bool                    `json:"isDefault"`
}

func (b *bridge) getStatusPrivacy(w http.ResponseWriter, r *http.Request) {
	if !b.requireConnected(w) {
		return
	}
	settings, err := b.client.GetStatusPrivacy(r.Context())
	if err != nil {
		http.Error(w, "Whatsmeow could not read status privacy.", http.StatusBadGateway)
		return
	}
	result := make([]statusPrivacy, 0, len(settings))
	for _, setting := range settings {
		result = append(result, statusPrivacy{setting.Type, jidStrings(setting.List), setting.IsDefault})
	}
	writeJSON(w, result)
}

type blocklist struct {
	AddressingMode types.AddressingMode `json:"addressingMode"`
	DHash          string               `json:"dhash"`
	Items          []blocklistItem      `json:"items"`
}

type blocklistItem struct {
	LID    string `json:"lid"`
	PN     string `json:"phoneNumber"`
	Active bool   `json:"active"`
}

func (b *bridge) getBlocklist(w http.ResponseWriter, r *http.Request) {
	if !b.requireConnected(w) {
		return
	}
	list, err := b.client.GetBlocklist(r.Context(), r.URL.Query().Get("dhash"))
	writeBlocklist(w, list, err)
}

func (b *bridge) updateBlocklist(w http.ResponseWriter, r *http.Request) {
	var request struct {
		JID    string                       `json:"jid"`
		Action events.BlocklistChangeAction `json:"action"`
		DHash  string                       `json:"dhash"`
	}
	if !decodeRequest(w, r, 65536, &request) {
		return
	}
	if request.Action != events.BlocklistChangeActionBlock && request.Action != events.BlocklistChangeActionUnblock {
		http.Error(w, "Provide a supported blocklist action.", http.StatusBadRequest)
		return
	}
	jid, ok := parseAddress(w, request.JID)
	if !ok || !b.requireConnected(w) {
		return
	}
	list, err := b.client.UpdateBlocklist(r.Context(), jid, request.Action, request.DHash)
	writeBlocklist(w, list, err)
}

func writeBlocklist(w http.ResponseWriter, list *types.Blocklist, err error) {
	if err != nil {
		http.Error(w, "Whatsmeow could not access the blocklist.", http.StatusBadGateway)
		return
	}
	var result struct {
		Blocklist *blocklist `json:"blocklist"`
	}
	if list != nil {
		items := make([]blocklistItem, 0, len(list.Items))
		for _, item := range list.Items {
			items = append(items, blocklistItem{item.LID.String(), item.PN.String(), item.Active})
		}
		result.Blocklist = &blocklist{list.AddressingMode, list.DHash, items}
	}
	writeJSON(w, result)
}

func (b *bridge) getUserDevices(w http.ResponseWriter, r *http.Request) {
	var request struct {
		JIDs []string `json:"jids"`
	}
	if !decodeRequest(w, r, 65536, &request) {
		return
	}
	jids := make([]types.JID, 0, len(request.JIDs))
	for _, value := range request.JIDs {
		jid, ok := parseAddress(w, value)
		if !ok {
			return
		}
		jids = append(jids, jid)
	}
	if !b.requireConnected(w) {
		return
	}
	devices, err := b.client.GetUserDevicesContext(r.Context(), jids)
	if err != nil {
		http.Error(w, "Whatsmeow could not list user devices.", http.StatusBadGateway)
		return
	}
	writeJSON(w, jidStrings(devices))
}

func jidStrings(jids []types.JID) []string {
	result := make([]string, 0, len(jids))
	for _, jid := range jids {
		result = append(result, jid.String())
	}
	return result
}
