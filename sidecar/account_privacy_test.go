package main

import (
	"context"
	"net/http"
	"slices"
	"testing"

	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
)

func TestAccountPrivacyUsesUpstreamSettingsAndCacheOption(t *testing.T) {
	person := types.NewJID("100", types.HiddenUserServer)
	device := &fakeDevice{
		connected: true,
		fakeAccountPrivacy: fakeAccountPrivacy{
			settings: types.PrivacySettings{LastSeen: types.PrivacySettingNone, Defense: types.PrivacySettingOff},
			fetch: func(ignoreCache bool) {
				if !ignoreCache {
					t.Fatal("ignoreCache was not forwarded")
				}
			},
			set: func(name types.PrivacySettingType, value types.PrivacySetting) {
				if name != "last" || value != types.PrivacySettingNone {
					t.Fatal("the privacy setting did not reach Whatsmeow")
				}
			},
			status: []types.StatusPrivacy{{Type: "contacts", List: []types.JID{person}, IsDefault: true}},
			devices: func(jids []types.JID) []types.JID {
				if !slices.Equal(jids, []types.JID{person}) {
					t.Fatal("unexpected user device lookup")
				}
				result := person
				result.Device = 4
				return []types.JID{result}
			},
		},
	}
	server := stubBridge(t, device, true).routes(testToken)
	for _, test := range []struct{ method, path, body string }{
		{http.MethodGet, "/v1/account/privacy", ""},
		{http.MethodPost, "/v1/account/privacy/fetch", `{"ignoreCache":true}`},
		{http.MethodPost, "/v1/account/privacy", `{"name":"last","value":"none"}`},
	} {
		response := request(server, test.method, test.path, test.body, testToken)
		if response.Code != http.StatusOK || decode[privacySettings](t, response).LastSeen != types.PrivacySettingNone {
			t.Fatalf("unexpected privacy response: %d", response.Code)
		}
	}
	status := request(server, http.MethodGet, "/v1/account/status-privacy", "", testToken)
	result := decode[[]statusPrivacy](t, status)
	if status.Code != http.StatusOK || len(result) != 1 || !result[0].IsDefault || !slices.Equal(result[0].List, []string{person.String()}) {
		t.Fatalf("unexpected status privacy response: %d", status.Code)
	}
	devices := request(server, http.MethodPost, "/v1/users/devices", `{"jids":["100@lid"]}`, testToken)
	if devices.Code != http.StatusOK || !slices.Equal(decode[[]string](t, devices), []string{"100:4@lid"}) {
		t.Fatalf("unexpected devices response: %d", devices.Code)
	}
}

func TestBlocklistReturnsNullForMatchingHash(t *testing.T) {
	person := types.NewJID("100", types.HiddenUserServer)
	device := &fakeDevice{
		connected: true,
		fakeAccountPrivacy: fakeAccountPrivacy{
			readBlocklist: func(hash string) *types.Blocklist {
				if hash == "hash+previous" {
					return nil
				}
				if hash != "" {
					t.Fatalf("unexpected hash %q", hash)
				}
				return &types.Blocklist{
					AddressingMode: "lid",
					DHash:          "new",
					Items:          []types.BlocklistItem{{LID: person, Active: true}},
				}
			},
			changeBlocklist: func(jid types.JID, action events.BlocklistChangeAction, hash string) {
				if jid != person || action != events.BlocklistChangeActionBlock || hash != "hash+previous" {
					t.Fatal("unexpected blocklist change")
				}
			},
		},
	}
	server := stubBridge(t, device, true).routes(testToken)
	const path = "/v1/account/blocklist"
	full := request(server, http.MethodGet, path, "", testToken)
	result := decode[struct {
		Blocklist *blocklist `json:"blocklist"`
	}](t, full)
	if full.Code != http.StatusOK || result.Blocklist == nil || result.Blocklist.DHash != "new" ||
		len(result.Blocklist.Items) != 1 || result.Blocklist.Items[0].LID != person.String() {
		t.Fatalf("unexpected blocklist response: %d", full.Code)
	}

	for _, test := range []struct{ method, path, body string }{
		{http.MethodGet, path + "?dhash=hash%2Bprevious", ""},
		{http.MethodPost, path, `{"jid":"100@lid","action":"block","dhash":"hash+previous"}`},
	} {
		response := request(server, test.method, test.path, test.body, testToken)
		if response.Code != http.StatusOK || response.Body.String() != "{\"blocklist\":null}\n" {
			t.Fatalf("expected an unchanged blocklist, got %d %s", response.Code, response.Body.String())
		}
	}
}

type fakeAccountPrivacy struct {
	settings        types.PrivacySettings
	fetch           func(bool)
	set             func(types.PrivacySettingType, types.PrivacySetting)
	status          []types.StatusPrivacy
	devices         func([]types.JID) []types.JID
	readBlocklist   func(string) *types.Blocklist
	changeBlocklist func(types.JID, events.BlocklistChangeAction, string)
}

func (f *fakeAccountPrivacy) GetPrivacySettings(context.Context) types.PrivacySettings {
	return f.settings
}

func (f *fakeAccountPrivacy) TryFetchPrivacySettings(_ context.Context, ignoreCache bool) (*types.PrivacySettings, error) {
	f.fetch(ignoreCache)
	return &f.settings, nil
}

func (f *fakeAccountPrivacy) SetPrivacySetting(_ context.Context, name types.PrivacySettingType, value types.PrivacySetting) (types.PrivacySettings, error) {
	f.set(name, value)
	return f.settings, nil
}

func (f *fakeAccountPrivacy) GetStatusPrivacy(context.Context) ([]types.StatusPrivacy, error) {
	return f.status, nil
}

func (f *fakeAccountPrivacy) GetBlocklist(_ context.Context, hash string) (*types.Blocklist, error) {
	return f.readBlocklist(hash), nil
}

func (f *fakeAccountPrivacy) UpdateBlocklist(_ context.Context, jid types.JID, action events.BlocklistChangeAction, hash string) (*types.Blocklist, error) {
	f.changeBlocklist(jid, action, hash)
	return nil, nil
}

func (f *fakeAccountPrivacy) GetUserDevicesContext(_ context.Context, jids []types.JID) ([]types.JID, error) {
	return f.devices(jids), nil
}
