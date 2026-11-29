package main

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"go.mau.fi/whatsmeow/types"
)

func TestGroupAdministrationDispatchesCommands(t *testing.T) {
	group := types.NewJID("12001", types.GroupServer)
	child := types.NewJID("12002", types.GroupServer)
	for _, test := range []struct {
		operation string
		body      string
		value     any
	}{
		{"name", `{"value":"Updated group"}`, "Updated group"},
		{"description", `{"value":""}`, ""},
		{"locked", `{"enabled":false}`, false},
		{"announce", `{"enabled":true}`, true},
		{"join-approval", `{"enabled":false}`, false},
		{"link", `{"childJid":"12002@g.us"}`, child},
		{"unlink", `{"childJid":"12002@g.us"}`, child},
		{"leave", "", nil},
	} {
		t.Run(test.operation, func(t *testing.T) {
			called := false
			device := &fakeDevice{
				connected: true,
				fakeGroupAdministration: fakeGroupAdministration{
					changeGroup: func(operation string, jid types.JID, value any) error {
						called = true
						if operation != test.operation || jid != group || value != test.value {
							t.Fatalf("unexpected upstream call: %s %s %v", operation, jid, value)
						}
						return nil
					},
				},
			}
			handler := stubBridge(t, device, true).routes(testToken)
			response := request(handler, http.MethodPost, "/v1/groups/"+test.operation+"?jid=12001%40g.us", test.body, testToken)
			if response.Code != http.StatusNoContent || !called {
				t.Fatalf("expected group command to succeed, got %d", response.Code)
			}
		})
	}
}

func TestGroupAdministrationValidatesInputsAndPreservesErrors(t *testing.T) {
	device := &fakeDevice{
		connected: true,
		fakeGroupAdministration: fakeGroupAdministration{
			changeGroup: func(operation string, _ types.JID, _ any) error {
				if operation != "leave" {
					t.Fatalf("unexpected call for invalid operation %s", operation)
				}
				return errors.New("private upstream response")
			},
		},
	}
	handler := stubBridge(t, device, true).routes(testToken)
	for _, test := range []struct {
		path string
		body string
	}{
		{"name?jid=15550100@s.whatsapp.net", `{"value":"new name"}`},
		{"description?jid=12001@g.us", `{}`},
		{"locked?jid=12001@g.us", `{}`},
		{"link?jid=12001@g.us", `{"childJid":"wrong"}`},
		{"join-by-link", `{}`},
	} {
		failed := request(handler, http.MethodPost, "/v1/groups/"+test.path, test.body, testToken)
		if failed.Code != http.StatusBadRequest {
			t.Fatalf("%s: expected bad request, got %d", test.path, failed.Code)
		}
	}
	failed := request(handler, http.MethodPost, "/v1/groups/leave?jid=12001@g.us", "", testToken)
	if failed.Code != http.StatusBadGateway || failed.Body.String() != "Whatsmeow could not update the group.\n" {
		t.Fatalf("expected a redacted error, got %d %q", failed.Code, failed.Body.String())
	}
	device.connected = false
	failed = request(handler, http.MethodPost, "/v1/groups/leave?jid=12001@g.us", "", testToken)
	if failed.Code != http.StatusConflict {
		t.Fatalf("expected group commands to require login, got %d", failed.Code)
	}
}

func TestGroupInvitationUsesUpstreamOptions(t *testing.T) {
	group := types.NewJID("12001", types.GroupServer)
	device := &fakeDevice{
		connected: true,
		fakeGroupAdministration: fakeGroupAdministration{
			changeGroup: func(operation string, jid types.JID, value any) error {
				switch operation {
				case "invite-link":
					if jid != group || value != true {
						t.Fatal("expected reset to reach Whatsmeow")
					}
				case "join-by-link":
					if value != "invite-code" {
						t.Fatal("expected the invite code to reach Whatsmeow")
					}
				default:
					t.Fatalf("unexpected operation: %s", operation)
				}
				return nil
			},
			inviteLink: "https://chat.whatsapp.com/example",
			joined:     group,
		},
	}
	handler := stubBridge(t, device, true).routes(testToken)
	invite := request(handler, http.MethodPost, "/v1/groups/invite-link?jid=12001@g.us", `{"reset":true}`, testToken)
	if invite.Code != http.StatusOK || decode[string](t, invite) != device.inviteLink {
		t.Fatalf("unexpected invite response: %d", invite.Code)
	}
	joined := request(handler, http.MethodPost, "/v1/groups/join-by-link", `{"invite":"invite-code"}`, testToken)
	if joined.Code != http.StatusOK || decode[string](t, joined) != group.String() {
		t.Fatalf("unexpected join response: %d", joined.Code)
	}
}

type fakeGroupAdministration struct {
	changeGroup func(string, types.JID, any) error
	inviteLink  string
	joined      types.JID
}

func (f *fakeGroupAdministration) SetGroupName(_ context.Context, jid types.JID, name string) error {
	return f.changeGroup("name", jid, name)
}

func (f *fakeGroupAdministration) SetGroupDescription(_ context.Context, jid types.JID, description string) error {
	return f.changeGroup("description", jid, description)
}

func (f *fakeGroupAdministration) SetGroupLocked(_ context.Context, jid types.JID, locked bool) error {
	return f.changeGroup("locked", jid, locked)
}

func (f *fakeGroupAdministration) SetGroupAnnounce(_ context.Context, jid types.JID, announce bool) error {
	return f.changeGroup("announce", jid, announce)
}

func (f *fakeGroupAdministration) SetGroupJoinApprovalMode(_ context.Context, jid types.JID, mode bool) error {
	return f.changeGroup("join-approval", jid, mode)
}

func (f *fakeGroupAdministration) LinkGroup(_ context.Context, parent, child types.JID) error {
	return f.changeGroup("link", parent, child)
}

func (f *fakeGroupAdministration) UnlinkGroup(_ context.Context, parent, child types.JID) error {
	return f.changeGroup("unlink", parent, child)
}

func (f *fakeGroupAdministration) GetGroupInviteLink(_ context.Context, jid types.JID, reset bool) (string, error) {
	return f.inviteLink, f.changeGroup("invite-link", jid, reset)
}

func (f *fakeGroupAdministration) JoinGroupWithLink(_ context.Context, invite string) (types.JID, error) {
	return f.joined, f.changeGroup("join-by-link", types.JID{}, invite)
}

func (f *fakeGroupAdministration) LeaveGroup(_ context.Context, jid types.JID) error {
	return f.changeGroup("leave", jid, nil)
}
