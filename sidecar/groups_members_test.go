package main

import (
	"context"
	"net/http"
	"slices"
	"testing"
	"time"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/types"
)

func TestGroupMembershipDispatchesUpdatesAndReads(t *testing.T) {
	group := types.NewJID("12001", types.GroupServer)
	person := types.NewJID("15550100", types.DefaultUserServer)
	expiration := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	device := &fakeDevice{
		connected: true,
		fakeGroupMembership: fakeGroupMembership{
			topic: func(jid types.JID, previous, next, topic string) {
				if jid != group || previous != "previous" || next != "next" || topic != "" {
					t.Fatal("unexpected topic update")
				}
			},
			memberMode: func(jid types.JID, mode types.GroupMemberAddMode) {
				if jid != group || mode != types.GroupMemberAddModeAdmin {
					t.Fatal("unexpected member add mode update")
				}
			},
			members: func(jid types.JID, people []types.JID, action string) []types.GroupParticipant {
				if jid != group || !slices.Equal(people, []types.JID{person}) || (action != "add" && action != "approve") {
					t.Fatal("unexpected participant update")
				}
				return []types.GroupParticipant{{
					JID: person, PhoneNumber: person, Error: 403,
					AddRequest: &types.GroupParticipantAddRequest{Code: "invite", Expiration: expiration},
				}}
			},
			requests: []types.GroupParticipantRequest{{JID: person, RequestedAt: expiration}},
			links: []*types.GroupLinkTarget{{
				JID:               types.NewJID("12002", types.GroupServer),
				GroupName:         types.GroupName{Name: "Announcements", NameSetAt: expiration, NameSetByPN: person},
				GroupIsDefaultSub: types.GroupIsDefaultSub{IsDefaultSubGroup: true},
			}},
			linkedParticipants: []types.JID{person},
		},
	}
	handler := stubBridge(t, device, true).routes(testToken)
	const groupPath = "/v1/groups/"
	const query = "?jid=12001%40g.us"

	topic := request(handler, http.MethodPost, groupPath+"topic"+query, `{"topic":"","previousId":"previous","newId":"next"}`, testToken)
	if topic.Code != http.StatusNoContent {
		t.Fatalf("unexpected topic status: %d", topic.Code)
	}
	mode := request(handler, http.MethodPost, groupPath+"member-add-mode"+query, `{"mode":"admin_add"}`, testToken)
	if mode.Code != http.StatusNoContent {
		t.Fatalf("unexpected member add mode status: %d", mode.Code)
	}
	for _, action := range []struct{ route, value string }{{"participants", "add"}, {"join-requests", "approve"}} {
		body := `{"action":"` + action.value + `","participants":["15550100@s.whatsapp.net"]}`
		response := request(handler, http.MethodPost, groupPath+action.route+query, body, testToken)
		if response.Code != http.StatusOK {
			t.Fatalf("unexpected participant update status: %d", response.Code)
		}
		result := decode[[]groupParticipant](t, response)
		if len(result) != 1 || result[0].Error != 403 || result[0].PhoneNumber != person.String() ||
			result[0].AddRequest == nil || *result[0].AddRequest != (participantInvite{"invite", expiration}) {
			t.Fatalf("unexpected participant result: %+v", result)
		}
	}
	requests := request(handler, http.MethodGet, groupPath+"join-requests"+query, "", testToken)
	if requests.Code != http.StatusOK || !slices.Equal(decode[[]groupJoinRequest](t, requests), []groupJoinRequest{{person.String(), expiration}}) {
		t.Fatalf("unexpected join request result: %d", requests.Code)
	}
	groups := request(handler, http.MethodGet, groupPath+"subgroups"+query, "", testToken)
	if groups.Code != http.StatusOK {
		t.Fatalf("unexpected subgroup status: %d", groups.Code)
	}
	subgroups := decode[[]subgroup](t, groups)
	if len(subgroups) != 1 || subgroups[0].JID != "12002@g.us" || !subgroups[0].IsDefault || subgroups[0].NameSetByPN != person.String() {
		t.Fatalf("unexpected subgroups: %+v", subgroups)
	}
	linked := request(handler, http.MethodGet, groupPath+"linked-participants"+query, "", testToken)
	if linked.Code != http.StatusOK || !slices.Equal(decode[[]string](t, linked), []string{person.String()}) {
		t.Fatalf("unexpected linked participant result: %d", linked.Code)
	}
}

func TestGroupMembershipRejectsInvalidUpdates(t *testing.T) {
	handler := stubBridge(t, &fakeDevice{connected: true}, true).routes(testToken)
	for _, test := range []struct{ route, body string }{
		{"topic", `{"previousId":"previous"}`},
		{"member-add-mode", `{"mode":"unknown"}`},
		{"join-requests", `{"action":"remove","participants":["15550100@s.whatsapp.net"]}`},
		{"participants", `{"action":"approve","participants":["15550100@s.whatsapp.net"]}`},
		{"participants", `{"action":"add","participants":[]}`},
		{"participants", `{"action":"add","participants":["missing-server"]}`},
	} {
		response := request(handler, http.MethodPost, "/v1/groups/"+test.route+"?jid=12001@g.us", test.body, testToken)
		if response.Code != http.StatusBadRequest {
			t.Fatalf("expected %s validation to return 400, got %d", test.route, response.Code)
		}
	}
}

type fakeGroupMembership struct {
	topic              func(types.JID, string, string, string)
	memberMode         func(types.JID, types.GroupMemberAddMode)
	members            func(types.JID, []types.JID, string) []types.GroupParticipant
	requests           []types.GroupParticipantRequest
	links              []*types.GroupLinkTarget
	linkedParticipants []types.JID
}

func (f *fakeGroupMembership) SetGroupTopic(_ context.Context, group types.JID, previous, next, topic string) error {
	f.topic(group, previous, next, topic)
	return nil
}

func (f *fakeGroupMembership) SetGroupMemberAddMode(_ context.Context, group types.JID, mode types.GroupMemberAddMode) error {
	f.memberMode(group, mode)
	return nil
}

func (f *fakeGroupMembership) GetGroupRequestParticipants(context.Context, types.JID) ([]types.GroupParticipantRequest, error) {
	return f.requests, nil
}

func (f *fakeGroupMembership) UpdateGroupParticipants(_ context.Context, group types.JID, participants []types.JID, action whatsmeow.ParticipantChange) ([]types.GroupParticipant, error) {
	return f.members(group, participants, string(action)), nil
}

func (f *fakeGroupMembership) UpdateGroupRequestParticipants(_ context.Context, group types.JID, participants []types.JID, action whatsmeow.ParticipantRequestChange) ([]types.GroupParticipant, error) {
	return f.members(group, participants, string(action)), nil
}

func (f *fakeGroupMembership) GetSubGroups(context.Context, types.JID) ([]*types.GroupLinkTarget, error) {
	return f.links, nil
}

func (f *fakeGroupMembership) GetLinkedGroupsParticipants(context.Context, types.JID) ([]types.JID, error) {
	return f.linkedParticipants, nil
}
