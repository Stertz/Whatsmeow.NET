package main

import (
	"bytes"
	"context"
	"net/http"
	"testing"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/types"
)

func TestCreateGroupMapsOptionsAndMetadata(t *testing.T) {
	group := types.NewJID("12001", types.GroupServer)
	member := types.NewJID("15550100", types.DefaultUserServer)
	owner := types.NewJID("100", types.HiddenUserServer)
	device := &fakeDevice{
		connected: true,
		fakeGroupCreation: fakeGroupCreation{
			create: func(req whatsmeow.ReqCreateGroup) *types.GroupInfo {
				if req.Name != "Example" || len(req.Participants) != 1 || req.Participants[0] != member ||
					!req.IsLocked || !req.IsAnnounce || !req.IsEphemeral || req.DisappearingTimer != 86400 ||
					!req.IsJoinApprovalRequired || req.MemberAddMode != types.GroupMemberAddModeAdmin ||
					!req.IsParent || req.DefaultMembershipApprovalMode != "request_required" {
					t.Fatalf("unexpected group options: %+v", req)
				}
				return &types.GroupInfo{
					JID:                          group,
					OwnerJID:                     owner,
					GroupTopic:                   types.GroupTopic{Topic: "Testing", TopicID: "topic-id"},
					GroupParent:                  types.GroupParent{IsParent: true},
					GroupMembershipApprovalMode: types.GroupMembershipApprovalMode{IsJoinApprovalRequired: true},
					MemberAddMode:                types.GroupMemberAddModeAdmin,
					ParticipantCount:             7,
					Suspended:                    true,
				}
			},
		},
	}
	handler := stubBridge(t, device, true).routes(testToken)
	response := request(handler, http.MethodPost, "/v1/groups/create", `{
		"name":"Example","participants":["15550100@s.whatsapp.net"],"isLocked":true,"isAnnounce":true,
		"isEphemeral":true,"disappearingTimer":86400,"isJoinApprovalRequired":true,"memberAddMode":"admin_add",
		"isParent":true,"defaultMembershipApprovalMode":"request_required"
	}`, testToken)
	if response.Code != http.StatusOK {
		t.Fatalf("unexpected create status: %d", response.Code)
	}
	info := decode[groupInfo](t, response)
	if info.JID != group.String() || info.Details.OwnerJID != owner.String() ||
		info.Details.TopicID != "topic-id" || info.Details.ParticipantCount != 7 || !info.Details.Suspended {
		t.Fatalf("unexpected group metadata: %+v", info)
	}
}

func TestGroupPhotoDistinguishesMissingImageAndRemoval(t *testing.T) {
	group := types.NewJID("12001", types.GroupServer)
	device := &fakeDevice{
		connected: true,
		fakeGroupCreation: fakeGroupCreation{
			photo: func(jid types.JID, avatar []byte) string {
				if jid != group {
					t.Fatal("unexpected group JID")
				}
				if avatar == nil {
					return "remove"
				}
				if !bytes.Equal(avatar, []byte{1, 2, 3}) {
					t.Fatal("expected photo data")
				}
				return "picture-id"
			},
		},
	}
	handler := stubBridge(t, device, true).routes(testToken)
	const path = "/v1/groups/photo?jid=12001@g.us"
	for _, test := range []struct{ body, result string }{
		{`{"avatar":"AQID"}`, "picture-id"},
		{`{"avatar":null}`, "remove"},
	} {
		response := request(handler, http.MethodPost, path, test.body, testToken)
		if response.Code != http.StatusOK || decode[string](t, response) != test.result {
			t.Fatalf("unexpected photo response: %d", response.Code)
		}
	}
	missing := request(handler, http.MethodPost, path, `{}`, testToken)
	if missing.Code != http.StatusBadRequest {
		t.Fatalf("missing photo should be rejected, got %d", missing.Code)
	}
}

func TestGroupInvitationForwardsLinkAndMessageFields(t *testing.T) {
	group := types.NewJID("12001", types.GroupServer)
	inviter := types.NewJID("100", types.HiddenUserServer)
	device := &fakeDevice{
		connected: true,
		fakeGroupCreation: fakeGroupCreation{
			fromLink: func(link string) *types.GroupInfo {
				if link != "invite-code" {
					t.Fatal("expected the invite link")
				}
				return &types.GroupInfo{JID: group}
			},
			fromInvite: func(jid, sender types.JID, code string, expiration int64) *types.GroupInfo {
				if jid != group || sender != inviter || code != "message-code" || expiration != 1796083200 {
					t.Fatal("expected the invite message fields")
				}
				return &types.GroupInfo{JID: group}
			},
		},
	}
	handler := stubBridge(t, device, true).routes(testToken)
	const invite = `{"inviterJid":"100@lid","code":"message-code","expiration":1796083200}`
	link := request(handler, http.MethodPost, "/v1/groups/info-from-link", `{"invite":"invite-code"}`, testToken)
	if link.Code != http.StatusOK || decode[groupInfo](t, link).JID != group.String() {
		t.Fatalf("unexpected link result: %d", link.Code)
	}
	info := request(handler, http.MethodPost, "/v1/groups/info-from-invite?jid=12001@g.us", invite, testToken)
	if info.Code != http.StatusOK || decode[groupInfo](t, info).JID != group.String() {
		t.Fatalf("unexpected invitation result: %d", info.Code)
	}
	joined := request(handler, http.MethodPost, "/v1/groups/join-by-invite?jid=12001@g.us", invite, testToken)
	if joined.Code != http.StatusNoContent {
		t.Fatalf("unexpected invitation accept status: %d", joined.Code)
	}
}

type fakeGroupCreation struct {
	create     func(whatsmeow.ReqCreateGroup) *types.GroupInfo
	photo      func(types.JID, []byte) string
	fromLink   func(string) *types.GroupInfo
	fromInvite func(types.JID, types.JID, string, int64) *types.GroupInfo
}

func (f *fakeGroupCreation) CreateGroup(_ context.Context, req whatsmeow.ReqCreateGroup) (*types.GroupInfo, error) {
	return f.create(req), nil
}

func (f *fakeGroupCreation) SetGroupPhoto(_ context.Context, jid types.JID, avatar []byte) (string, error) {
	return f.photo(jid, avatar), nil
}

func (f *fakeGroupCreation) GetGroupInfoFromLink(_ context.Context, invite string) (*types.GroupInfo, error) {
	return f.fromLink(invite), nil
}

func (f *fakeGroupCreation) GetGroupInfoFromInvite(_ context.Context, jid, inviter types.JID, code string, expiration int64) (*types.GroupInfo, error) {
	return f.fromInvite(jid, inviter, code, expiration), nil
}

func (f *fakeGroupCreation) JoinGroupWithInvite(_ context.Context, jid, inviter types.JID, code string, expiration int64) error {
	f.fromInvite(jid, inviter, code, expiration)
	return nil
}
