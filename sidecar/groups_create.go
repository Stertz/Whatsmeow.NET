package main

import (
	"context"
	"encoding/json"
	"net/http"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/types"
)

type groupCreation interface {
	CreateGroup(context.Context, whatsmeow.ReqCreateGroup) (*types.GroupInfo, error)
	SetGroupPhoto(context.Context, types.JID, []byte) (string, error)
	GetGroupInfoFromLink(context.Context, string) (*types.GroupInfo, error)
	GetGroupInfoFromInvite(context.Context, types.JID, types.JID, string, int64) (*types.GroupInfo, error)
	JoinGroupWithInvite(context.Context, types.JID, types.JID, string, int64) error
}

func (b *bridge) registerGroupCreation(routes *http.ServeMux) {
	routes.HandleFunc("POST /v1/groups/create", b.createGroup)
	routes.HandleFunc("POST /v1/groups/photo", b.setGroupPhoto)
	routes.HandleFunc("POST /v1/groups/info-from-link", b.groupInfoFromLink)
	routes.HandleFunc("POST /v1/groups/info-from-invite", b.groupInfoFromInvite)
	routes.HandleFunc("POST /v1/groups/join-by-invite", b.joinGroupByInvite)
}

func (b *bridge) createGroup(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Name                          string                   `json:"name"`
		Participants                  []string                 `json:"participants"`
		IsLocked                      bool                     `json:"isLocked"`
		IsAnnounce                    bool                     `json:"isAnnounce"`
		IsEphemeral                   bool                     `json:"isEphemeral"`
		DisappearingTimer             uint32                   `json:"disappearingTimer"`
		IsJoinApprovalRequired        bool                     `json:"isJoinApprovalRequired"`
		MemberAddMode                 types.GroupMemberAddMode `json:"memberAddMode"`
		IsParent                      bool                     `json:"isParent"`
		DefaultMembershipApprovalMode string                   `json:"defaultMembershipApprovalMode"`
		LinkedParentJID               string                   `json:"linkedParentJid"`
	}
	if !decodeRequest(w, r, 65536, &request) {
		return
	}
	if request.Name == "" {
		http.Error(w, "Provide the group name.", http.StatusBadRequest)
		return
	}

	var participants []types.JID
	if len(request.Participants) > 0 {
		var ok bool
		participants, ok = parseParticipantJIDs(w, request.Participants)
		if !ok {
			return
		}
	}
	var parent types.JID
	if request.LinkedParentJID != "" {
		var ok bool
		parent, ok = parseGroupJID(w, request.LinkedParentJID)
		if !ok {
			return
		}
	}
	switch request.MemberAddMode {
	case "", types.GroupMemberAddModeAdmin, types.GroupMemberAddModeAllMember:
	default:
		http.Error(w, "Provide a supported group member add mode.", http.StatusBadRequest)
		return
	}
	if !b.requireConnected(w) {
		return
	}

	group, err := b.client.CreateGroup(r.Context(), whatsmeow.ReqCreateGroup{
		Name:                        request.Name,
		Participants:                participants,
		GroupEphemeral:              types.GroupEphemeral{IsEphemeral: request.IsEphemeral, DisappearingTimer: request.DisappearingTimer},
		GroupAnnounce:               types.GroupAnnounce{IsAnnounce: request.IsAnnounce},
		GroupLocked:                 types.GroupLocked{IsLocked: request.IsLocked},
		GroupMembershipApprovalMode: types.GroupMembershipApprovalMode{IsJoinApprovalRequired: request.IsJoinApprovalRequired},
		MemberAddMode:               request.MemberAddMode,
		GroupParent: types.GroupParent{
			IsParent: request.IsParent, DefaultMembershipApprovalMode: request.DefaultMembershipApprovalMode,
		},
		GroupLinkedParent: types.GroupLinkedParent{LinkedParentJID: parent},
	})
	if err != nil {
		http.Error(w, "Whatsmeow could not create the group.", http.StatusBadGateway)
		return
	}
	writeJSON(w, mapGroup(group))
}

func (b *bridge) setGroupPhoto(w http.ResponseWriter, r *http.Request) {
	jid, ok := parseGroupJID(w, r.URL.Query().Get("jid"))
	if !ok {
		return
	}
	var request struct {
		Avatar json.RawMessage `json:"avatar"`
	}
	if !decodeRequest(w, r, 6*1024*1024, &request) {
		return
	}
	var avatar []byte
	if err := json.Unmarshal(request.Avatar, &avatar); err != nil {
		http.Error(w, "Provide a base64 image or null to remove it.", http.StatusBadRequest)
		return
	}
	if len(avatar) > maxImageBytes {
		http.Error(w, "The group photo exceeds 4 MiB.", http.StatusBadRequest)
		return
	}
	if !b.requireConnected(w) {
		return
	}
	b.writeGroupPhoto(w, r, jid, avatar)
}

func (b *bridge) writeGroupPhoto(w http.ResponseWriter, r *http.Request, jid types.JID, avatar []byte) {
	id, err := b.client.SetGroupPhoto(r.Context(), jid, avatar)
	if err != nil {
		http.Error(w, "Whatsmeow could not update the group photo.", http.StatusBadGateway)
		return
	}
	writeJSON(w, id)
}

func (b *bridge) groupInfoFromLink(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Invite string `json:"invite"`
	}
	if !decodeRequest(w, r, 65536, &request) {
		return
	}
	if request.Invite == "" {
		http.Error(w, "Provide a group invite link or code.", http.StatusBadRequest)
		return
	}
	if !b.requireConnected(w) {
		return
	}
	group, err := b.client.GetGroupInfoFromLink(r.Context(), request.Invite)
	if err != nil {
		http.Error(w, "Whatsmeow could not read group information from the invite link.", http.StatusBadGateway)
		return
	}
	writeJSON(w, mapGroup(group))
}

type groupInvitation struct {
	InviterJID string `json:"inviterJid"`
	Code       string `json:"code"`
	Expiration int64  `json:"expiration"`
}

func readGroupInvitation(w http.ResponseWriter, r *http.Request) (types.JID, types.JID, groupInvitation, bool) {
	var request groupInvitation
	group, ok := parseGroupJID(w, r.URL.Query().Get("jid"))
	if !ok || !decodeRequest(w, r, 65536, &request) {
		return group, types.JID{}, request, false
	}
	inviter, err := types.ParseJID(request.InviterJID)
	if err != nil || inviter.User == "" || inviter.Server == "" || request.Code == "" {
		http.Error(w, "Provide an inviter JID and the invite message code.", http.StatusBadRequest)
		return group, inviter, request, false
	}
	return group, inviter, request, true
}

func (b *bridge) groupInfoFromInvite(w http.ResponseWriter, r *http.Request) {
	group, inviter, request, ok := readGroupInvitation(w, r)
	if !ok || !b.requireConnected(w) {
		return
	}
	info, err := b.client.GetGroupInfoFromInvite(r.Context(), group, inviter, request.Code, request.Expiration)
	if err != nil {
		http.Error(w, "Whatsmeow could not read group information from the invite message.", http.StatusBadGateway)
		return
	}
	writeJSON(w, mapGroup(info))
}

func (b *bridge) joinGroupByInvite(w http.ResponseWriter, r *http.Request) {
	group, inviter, request, ok := readGroupInvitation(w, r)
	if ok && b.requireConnected(w) {
		groupCommandResult(w, b.client.JoinGroupWithInvite(r.Context(), group, inviter, request.Code, request.Expiration))
	}
}
