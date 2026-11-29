package main

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"go.mau.fi/whatsmeow/types"
)

func TestContactsReadCachedNamesWhileDisconnected(t *testing.T) {
	first := types.NewJID("15550100", types.DefaultUserServer)
	second := types.NewJID("15550200", types.DefaultUserServer)
	b := stubBridge(t, &fakeDevice{}, true)
	b.readContacts = func(context.Context) (map[types.JID]types.ContactInfo, error) {
		return map[types.JID]types.ContactInfo{
			second: {FullName: "Another contact"},
			first:  {FirstName: "Casey", FullName: "Casey Doe", PushName: "C"},
		}, nil
	}

	response := request(b.routes(testToken), http.MethodGet, "/v1/contacts", "", testToken)
	if response.Code != http.StatusOK {
		t.Fatalf("expected contacts, got %d", response.Code)
	}
	contacts := decode[[]contact](t, response)
	if len(contacts) != 2 || contacts[0] != (contact{first.String(), "Casey", "Casey Doe", "C", ""}) || contacts[1].JID != second.String() {
		t.Fatalf("unexpected contacts: %+v", contacts)
	}

	b.paired.Store(false)
	if response := request(b.routes(testToken), http.MethodGet, "/v1/contacts", "", testToken); response.Code != http.StatusConflict {
		t.Fatalf("expected contacts to require pairing, got %d", response.Code)
	}
}

func TestGroupQueriesMapDataAndValidateJID(t *testing.T) {
	jid := types.NewJID("12001", types.GroupServer)
	member := types.NewJID("15550100", types.DefaultUserServer)
	device := &fakeDevice{connected: true}
	bridge := stubBridge(t, device, true)
	server := bridge.routes(testToken)

	empty := request(server, http.MethodGet, "/v1/groups", "", testToken)
	if empty.Code != http.StatusOK || empty.Body.String() != "[]\n" {
		t.Fatalf("expected a JSON array, got %d %s", empty.Code, empty.Body.String())
	}

	device.groups = []*types.GroupInfo{{
		JID:          jid,
		GroupName:    types.GroupName{Name: "Example"},
		GroupTopic:   types.GroupTopic{Topic: "Testing"},
		GroupLocked:  types.GroupLocked{IsLocked: true},
		Participants: []types.GroupParticipant{{JID: member, IsAdmin: true}},
	}}
	joined := request(server, http.MethodGet, "/v1/groups", "", testToken)
	if joined.Code != http.StatusOK || len(decode[[]groupInfo](t, joined)) != 1 {
		t.Fatalf("expected joined group, got %d %s", joined.Code, joined.Body.String())
	}
	info := request(server, http.MethodGet, "/v1/groups/info?jid=12001%40g.us", "", testToken)
	if info.Code != http.StatusOK || device.groupRequested != jid {
		t.Fatalf("expected group details, got %d %s", info.Code, info.Body.String())
	}
	group := decode[groupInfo](t, info)
	if group.JID != jid.String() || group.Name != "Example" || group.Topic != "Testing" || !group.IsLocked || group.IsAnnounce ||
		len(group.Participants) != 1 || group.Participants[0] != (groupParticipant{JID: member.String(), IsAdmin: true}) {
		t.Fatalf("unexpected group details: %+v", group)
	}

	invalid := request(server, http.MethodGet, "/v1/groups/info?jid=15550100%40s.whatsapp.net", "", testToken)
	if invalid.Code != http.StatusBadRequest {
		t.Fatalf("expected validation failure, got %d", invalid.Code)
	}
	device.connected = false
	disconnected := request(server, http.MethodGet, "/v1/groups", "", testToken)
	if disconnected.Code != http.StatusConflict {
		t.Fatalf("expected groups to require a connection, got %d", disconnected.Code)
	}
}

func (f *fakeDevice) GetJoinedGroups(context.Context) ([]*types.GroupInfo, error) {
	return f.groups, nil
}

func (f *fakeDevice) GetGroupInfo(_ context.Context, jid types.JID) (*types.GroupInfo, error) {
	f.groupRequested = jid
	for _, group := range f.groups {
		if group.JID == jid {
			return group, nil
		}
	}
	return nil, errors.New("group not found")
}
