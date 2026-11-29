package main

import (
	"context"
	"net/http"
	"time"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/types"
)

type groupMembership interface {
	SetGroupTopic(context.Context, types.JID, string, string, string) error
	SetGroupMemberAddMode(context.Context, types.JID, types.GroupMemberAddMode) error
	GetGroupRequestParticipants(context.Context, types.JID) ([]types.GroupParticipantRequest, error)
	UpdateGroupParticipants(context.Context, types.JID, []types.JID, whatsmeow.ParticipantChange) ([]types.GroupParticipant, error)
	UpdateGroupRequestParticipants(context.Context, types.JID, []types.JID, whatsmeow.ParticipantRequestChange) ([]types.GroupParticipant, error)
	GetSubGroups(context.Context, types.JID) ([]*types.GroupLinkTarget, error)
	GetLinkedGroupsParticipants(context.Context, types.JID) ([]types.JID, error)
}

func (b *bridge) registerGroupMembership(routes *http.ServeMux) {
	routes.HandleFunc("POST /v1/groups/topic", b.setGroupTopic)
	routes.HandleFunc("POST /v1/groups/member-add-mode", b.setGroupMemberAddMode)
	routes.HandleFunc("GET /v1/groups/join-requests", b.getGroupRequests)
	routes.HandleFunc("POST /v1/groups/participants", b.changeGroupParticipants(false))
	routes.HandleFunc("POST /v1/groups/join-requests", b.changeGroupParticipants(true))
	routes.HandleFunc("GET /v1/groups/subgroups", b.getSubGroups)
	routes.HandleFunc("GET /v1/groups/linked-participants", b.getLinkedGroupParticipants)
}

func (b *bridge) setGroupTopic(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Topic       *string `json:"topic"`
		PreviousID string  `json:"previousId"`
		NewID      string  `json:"newId"`
	}
	jid, ok := parseGroupJID(w, r.URL.Query().Get("jid"))
	if !ok || !decodeRequest(w, r, 65536, &request) {
		return
	}
	if request.Topic == nil {
		http.Error(w, "Provide the group topic.", http.StatusBadRequest)
		return
	}
	if b.requireConnected(w) {
		groupCommandResult(w, b.client.SetGroupTopic(r.Context(), jid, request.PreviousID, request.NewID, *request.Topic))
	}
}

func (b *bridge) setGroupMemberAddMode(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Mode types.GroupMemberAddMode `json:"mode"`
	}
	jid, ok := parseGroupJID(w, r.URL.Query().Get("jid"))
	if !ok || !decodeRequest(w, r, 65536, &request) {
		return
	}
	if request.Mode != types.GroupMemberAddModeAdmin && request.Mode != types.GroupMemberAddModeAllMember {
		http.Error(w, "Provide a supported group member add mode.", http.StatusBadRequest)
		return
	}
	if b.requireConnected(w) {
		groupCommandResult(w, b.client.SetGroupMemberAddMode(r.Context(), jid, request.Mode))
	}
}

type groupJoinRequest struct {
	JID         string    `json:"jid"`
	RequestedAt time.Time `json:"requestedAt"`
}

func (b *bridge) getGroupRequests(w http.ResponseWriter, r *http.Request) {
	jid, ok := parseGroupJID(w, r.URL.Query().Get("jid"))
	if !ok || !b.requireConnected(w) {
		return
	}
	requests, err := b.client.GetGroupRequestParticipants(r.Context(), jid)
	if err != nil {
		http.Error(w, "Whatsmeow could not list group join requests.", http.StatusBadGateway)
		return
	}
	result := make([]groupJoinRequest, 0, len(requests))
	for _, request := range requests {
		result = append(result, groupJoinRequest{request.JID.String(), request.RequestedAt.UTC()})
	}
	writeJSON(w, result)
}

func (b *bridge) changeGroupParticipants(joinRequests bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Participants []string `json:"participants"`
			Action       string   `json:"action"`
		}
		jid, ok := parseGroupJID(w, r.URL.Query().Get("jid"))
		if !ok || !decodeRequest(w, r, 65536, &request) {
			return
		}
		if !validParticipantAction(request.Action, joinRequests) {
			http.Error(w, "Provide a supported participant action.", http.StatusBadRequest)
			return
		}
		participants, ok := parseParticipantJIDs(w, request.Participants)
		if !ok || !b.requireConnected(w) {
			return
		}

		var updated []types.GroupParticipant
		var err error
		if joinRequests {
			updated, err = b.client.UpdateGroupRequestParticipants(r.Context(), jid, participants, whatsmeow.ParticipantRequestChange(request.Action))
		} else {
			updated, err = b.client.UpdateGroupParticipants(r.Context(), jid, participants, whatsmeow.ParticipantChange(request.Action))
		}
		if err != nil {
			http.Error(w, "Whatsmeow could not update group participants.", http.StatusBadGateway)
			return
		}
		writeJSON(w, mapGroupParticipants(updated))
	}
}

func validParticipantAction(action string, joinRequests bool) bool {
	if joinRequests {
		return action == string(whatsmeow.ParticipantChangeApprove) || action == string(whatsmeow.ParticipantChangeReject)
	}
	switch whatsmeow.ParticipantChange(action) {
	case whatsmeow.ParticipantChangeAdd, whatsmeow.ParticipantChangeRemove,
		whatsmeow.ParticipantChangePromote, whatsmeow.ParticipantChangeDemote:
		return true
	default:
		return false
	}
}

func parseParticipantJIDs(w http.ResponseWriter, values []string) ([]types.JID, bool) {
	result := make([]types.JID, 0, len(values))
	if len(values) == 0 {
		http.Error(w, "Provide at least one participant JID.", http.StatusBadRequest)
		return nil, false
	}
	for _, value := range values {
		jid, err := types.ParseJID(value)
		if err != nil || jid.User == "" || jid.Server == "" {
			http.Error(w, "Provide valid participant JIDs.", http.StatusBadRequest)
			return nil, false
		}
		result = append(result, jid)
	}
	return result, true
}

type subgroup struct {
	JID         string    `json:"jid"`
	Name        string    `json:"name"`
	NameSetAt   time.Time `json:"nameSetAt"`
	NameSetBy   string    `json:"nameSetBy"`
	NameSetByPN string    `json:"nameSetByPhoneNumber"`
	IsDefault   bool      `json:"isDefaultSubGroup"`
}

func (b *bridge) getSubGroups(w http.ResponseWriter, r *http.Request) {
	jid, ok := parseGroupJID(w, r.URL.Query().Get("jid"))
	if !ok || !b.requireConnected(w) {
		return
	}
	groups, err := b.client.GetSubGroups(r.Context(), jid)
	if err != nil {
		http.Error(w, "Whatsmeow could not list subgroups.", http.StatusBadGateway)
		return
	}
	result := make([]subgroup, 0, len(groups))
	for _, group := range groups {
		result = append(result, subgroup{
			group.JID.String(), group.Name, group.NameSetAt.UTC(), group.NameSetBy.String(),
			group.NameSetByPN.String(), group.IsDefaultSubGroup,
		})
	}
	writeJSON(w, result)
}

func (b *bridge) getLinkedGroupParticipants(w http.ResponseWriter, r *http.Request) {
	jid, ok := parseGroupJID(w, r.URL.Query().Get("jid"))
	if !ok || !b.requireConnected(w) {
		return
	}
	participants, err := b.client.GetLinkedGroupsParticipants(r.Context(), jid)
	if err != nil {
		http.Error(w, "Whatsmeow could not list linked group participants.", http.StatusBadGateway)
		return
	}
	result := make([]string, 0, len(participants))
	for _, participant := range participants {
		result = append(result, participant.String())
	}
	writeJSON(w, result)
}
