package main

import (
	"context"
	"net/http"

	"go.mau.fi/whatsmeow/types"
)

type groupAdministration interface {
	SetGroupName(context.Context, types.JID, string) error
	SetGroupDescription(context.Context, types.JID, string) error
	SetGroupLocked(context.Context, types.JID, bool) error
	SetGroupAnnounce(context.Context, types.JID, bool) error
	SetGroupJoinApprovalMode(context.Context, types.JID, bool) error
	LinkGroup(context.Context, types.JID, types.JID) error
	UnlinkGroup(context.Context, types.JID, types.JID) error
	GetGroupInviteLink(context.Context, types.JID, bool) (string, error)
	JoinGroupWithLink(context.Context, string) (types.JID, error)
	LeaveGroup(context.Context, types.JID) error
}

func (b *bridge) registerGroupAdministration(routes *http.ServeMux) {
	routes.HandleFunc("POST /v1/groups/name", b.changeGroupText(groupAdministration.SetGroupName))
	routes.HandleFunc("POST /v1/groups/description", b.changeGroupText(groupAdministration.SetGroupDescription))
	routes.HandleFunc("POST /v1/groups/locked", b.changeGroupFlag(groupAdministration.SetGroupLocked))
	routes.HandleFunc("POST /v1/groups/announce", b.changeGroupFlag(groupAdministration.SetGroupAnnounce))
	routes.HandleFunc("POST /v1/groups/join-approval", b.changeGroupFlag(groupAdministration.SetGroupJoinApprovalMode))
	routes.HandleFunc("POST /v1/groups/link", b.changeGroupLink(groupAdministration.LinkGroup))
	routes.HandleFunc("POST /v1/groups/unlink", b.changeGroupLink(groupAdministration.UnlinkGroup))
	routes.HandleFunc("POST /v1/groups/invite-link", b.getGroupInviteLink)
	routes.HandleFunc("POST /v1/groups/join-by-link", b.joinGroupByLink)
	routes.HandleFunc("POST /v1/groups/leave", b.leaveGroup)
}

func (b *bridge) changeGroupText(
	change func(groupAdministration, context.Context, types.JID, string) error,
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		jid, ok := parseGroupJID(w, r.URL.Query().Get("jid"))
		if !ok {
			return
		}
		var request struct {
			Value *string `json:"value"`
		}
		if !decodeRequest(w, r, 65536, &request) {
			return
		}
		if request.Value == nil {
			http.Error(w, "Provide the new group value.", http.StatusBadRequest)
			return
		}
		if b.requireConnected(w) {
			groupCommandResult(w, change(b.client, r.Context(), jid, *request.Value))
		}
	}
}

func (b *bridge) changeGroupFlag(
	change func(groupAdministration, context.Context, types.JID, bool) error,
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		jid, ok := parseGroupJID(w, r.URL.Query().Get("jid"))
		if !ok {
			return
		}
		var request struct {
			Enabled *bool `json:"enabled"`
		}
		if !decodeRequest(w, r, 65536, &request) {
			return
		}
		if request.Enabled == nil {
			http.Error(w, "Provide the new group setting.", http.StatusBadRequest)
			return
		}
		if b.requireConnected(w) {
			groupCommandResult(w, change(b.client, r.Context(), jid, *request.Enabled))
		}
	}
}

func (b *bridge) changeGroupLink(
	change func(groupAdministration, context.Context, types.JID, types.JID) error,
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		parent, ok := parseGroupJID(w, r.URL.Query().Get("jid"))
		if !ok {
			return
		}
		var request struct {
			ChildJID string `json:"childJid"`
		}
		if !decodeRequest(w, r, 65536, &request) {
			return
		}
		child, ok := parseGroupJID(w, request.ChildJID)
		if ok && b.requireConnected(w) {
			groupCommandResult(w, change(b.client, r.Context(), parent, child))
		}
	}
}

func (b *bridge) getGroupInviteLink(w http.ResponseWriter, r *http.Request) {
	jid, ok := parseGroupJID(w, r.URL.Query().Get("jid"))
	if !ok {
		return
	}
	var request struct {
		Reset bool `json:"reset"`
	}
	if !decodeRequest(w, r, 65536, &request) || !b.requireConnected(w) {
		return
	}
	link, err := b.client.GetGroupInviteLink(r.Context(), jid, request.Reset)
	if err != nil {
		http.Error(w, "Whatsmeow could not obtain a group invite link.", http.StatusBadGateway)
		return
	}
	writeJSON(w, link)
}

func (b *bridge) joinGroupByLink(w http.ResponseWriter, r *http.Request) {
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
	jid, err := b.client.JoinGroupWithLink(r.Context(), request.Invite)
	if err != nil {
		http.Error(w, "Whatsmeow could not join the group.", http.StatusBadGateway)
		return
	}
	writeJSON(w, jid.String())
}

func (b *bridge) leaveGroup(w http.ResponseWriter, r *http.Request) {
	jid, ok := parseGroupJID(w, r.URL.Query().Get("jid"))
	if ok && b.requireConnected(w) {
		groupCommandResult(w, b.client.LeaveGroup(r.Context(), jid))
	}
}

func parseGroupJID(w http.ResponseWriter, value string) (types.JID, bool) {
	jid, err := types.ParseJID(value)
	if err != nil || jid.User == "" || jid.Server != types.GroupServer {
		http.Error(w, "Provide a group JID.", http.StatusBadRequest)
		return types.JID{}, false
	}
	return jid, true
}

func groupCommandResult(w http.ResponseWriter, err error) {
	if err != nil {
		http.Error(w, "Whatsmeow could not update the group.", http.StatusBadGateway)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
