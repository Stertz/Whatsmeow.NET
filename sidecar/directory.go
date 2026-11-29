package main

import (
	"net/http"
	"slices"
	"strings"
	"time"

	"go.mau.fi/whatsmeow/types"
)

type contact struct {
	JID          string `json:"jid"`
	FirstName    string `json:"firstName"`
	FullName     string `json:"fullName"`
	PushName     string `json:"pushName"`
	BusinessName string `json:"businessName"`
}

type groupInfo struct {
	JID          string             `json:"jid"`
	Name         string             `json:"name"`
	Topic        string             `json:"topic"`
	IsLocked     bool               `json:"isLocked"`
	IsAnnounce   bool               `json:"isAnnounce"`
	Participants []groupParticipant `json:"participants"`
}

type groupParticipant struct {
	JID          string             `json:"jid"`
	IsAdmin      bool               `json:"isAdmin"`
	IsSuperAdmin bool               `json:"isSuperAdmin"`
	PhoneNumber  string             `json:"phoneNumber"`
	LID          string             `json:"lid"`
	DisplayName  string             `json:"displayName"`
	Error        int                `json:"error"`
	AddRequest   *participantInvite `json:"addRequest,omitempty"`
}

type participantInvite struct {
	Code       string    `json:"code"`
	Expiration time.Time `json:"expiration"`
}

func (b *bridge) getContacts(w http.ResponseWriter, r *http.Request) {
	if !b.paired.Load() {
		http.Error(w, "Pair the device before reading contacts.", http.StatusConflict)
		return
	}

	entries, err := b.readContacts(r.Context())
	if err != nil {
		http.Error(w, "Whatsmeow could not read local contacts.", http.StatusInternalServerError)
		return
	}
	result := make([]contact, 0, len(entries))
	for jid, entry := range entries {
		result = append(result, contact{jid.String(), entry.FirstName, entry.FullName, entry.PushName, entry.BusinessName})
	}
	slices.SortFunc(result, func(a, b contact) int { return strings.Compare(a.JID, b.JID) })
	writeJSON(w, result)
}

func (b *bridge) getJoinedGroups(w http.ResponseWriter, r *http.Request) {
	if !b.requireConnected(w) {
		return
	}

	groups, err := b.client.GetJoinedGroups(r.Context())
	if err != nil {
		http.Error(w, "Whatsmeow could not list joined groups.", http.StatusBadGateway)
		return
	}
	result := make([]groupInfo, 0, len(groups))
	for _, group := range groups {
		result = append(result, mapGroup(group))
	}
	writeJSON(w, result)
}

func (b *bridge) getGroupInfo(w http.ResponseWriter, r *http.Request) {
	jid, ok := parseGroupJID(w, r.URL.Query().Get("jid"))
	if !ok {
		return
	}
	if !b.requireConnected(w) {
		return
	}

	group, err := b.client.GetGroupInfo(r.Context(), jid)
	if err != nil {
		http.Error(w, "Whatsmeow could not read group information.", http.StatusBadGateway)
		return
	}
	writeJSON(w, mapGroup(group))
}

func mapGroup(group *types.GroupInfo) groupInfo {
	return groupInfo{group.JID.String(), group.Name, group.Topic, group.IsLocked, group.IsAnnounce, mapGroupParticipants(group.Participants)}
}

func mapGroupParticipants(members []types.GroupParticipant) []groupParticipant {
	participants := make([]groupParticipant, 0, len(members))
	for _, member := range members {
		participant := groupParticipant{
			JID: member.JID.String(), IsAdmin: member.IsAdmin, IsSuperAdmin: member.IsSuperAdmin,
			PhoneNumber: member.PhoneNumber.String(), LID: member.LID.String(),
			DisplayName: member.DisplayName, Error: member.Error,
		}
		if member.AddRequest != nil {
			participant.AddRequest = &participantInvite{member.AddRequest.Code, member.AddRequest.Expiration.UTC()}
		}
		participants = append(participants, participant)
	}
	return participants
}

func (b *bridge) requireConnected(w http.ResponseWriter) bool {
	if b.client.IsConnected() && b.client.IsLoggedIn() {
		return true
	}
	http.Error(w, "Connect a paired device before using this operation.", http.StatusConflict)
	return false
}
