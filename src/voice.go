package main

import (
	"context"
	"encoding/json"
	"log"
	"sort"
	"time"
)

type voiceParticipant struct {
	UserID      int64
	Username    string
	DisplayName string
	AvatarURL   string
	Nameplate   string
	Muted       bool
	Deafened    bool
	Client      *wsClient
}

type voiceRoom struct {
	ChannelID int64
	ServerID  int64
	Members   map[int64]*voiceParticipant
}

type apiVoiceParticipant struct {
	UserID      int64  `json:"user_id"`
	Username    string `json:"username"`
	DisplayName string `json:"display_name"`
	AvatarURL   string `json:"avatar_url"`
	Nameplate   string `json:"nameplate,omitempty"`
	Muted       bool   `json:"muted"`
	Deafened    bool   `json:"deafened"`
}

func voiceParticipantAPI(p *voiceParticipant) apiVoiceParticipant {
	return apiVoiceParticipant{
		UserID:      p.UserID,
		Username:    p.Username,
		DisplayName: p.DisplayName,
		AvatarURL:   p.AvatarURL,
		Nameplate:   p.Nameplate,
		Muted:       p.Muted,
		Deafened:    p.Deafened,
	}
}

func sendWS(c *wsClient, payload any) {
	if c == nil {
		return
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return
	}
	select {
	case c.send <- data:
	default:
	}
}

func (a *App) voiceChannelInfo(ctx context.Context, userID, channelID int64) (int64, bool) {
	var serverID int64
	err := a.db.QueryRowContext(ctx, `
		SELECT c.server_id FROM channels c
		JOIN server_members sm ON sm.server_id = c.server_id AND sm.user_id = ?
		WHERE c.id = ? AND c.kind = 'voice'`, userID, channelID).Scan(&serverID)
	return serverID, err == nil
}

func (a *App) voiceJoin(c *wsClient, u *apiUser, channelID int64) {
	if channelID <= 0 {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	serverID, ok := a.voiceChannelInfo(ctx, u.ID, channelID)
	cancel()
	if !ok {
		sendWS(c, map[string]any{"type": "voice_error", "error": "you can't join that voice channel"})
		return
	}

	var oldServerID, oldChannelID int64
	oldPeers := make([]*wsClient, 0)
	peers := make([]apiVoiceParticipant, 0)
	var otherClients []*wsClient

	a.voiceMu.Lock()
	if oldChannel, exists := a.voiceUserRoom[u.ID]; exists {
		oldChannelID = oldChannel
		if oldRoom := a.voiceRooms[oldChannel]; oldRoom != nil {
			oldServerID = oldRoom.ServerID
			for id, p := range oldRoom.Members {
				if id != u.ID && p.Client != nil {
					oldPeers = append(oldPeers, p.Client)
				}
			}
			delete(oldRoom.Members, u.ID)
			if len(oldRoom.Members) == 0 {
				delete(a.voiceRooms, oldChannel)
			}
		}
		delete(a.voiceUserRoom, u.ID)
	}
	room := a.voiceRooms[channelID]
	if room == nil {
		room = &voiceRoom{ChannelID: channelID, ServerID: serverID, Members: make(map[int64]*voiceParticipant)}
		a.voiceRooms[channelID] = room
	}
	me := &voiceParticipant{
		UserID:      u.ID,
		Username:    u.Username,
		DisplayName: u.DisplayName,
		AvatarURL:   u.AvatarURL,
		Nameplate:   u.Nameplate,
		Client:      c,
	}
	room.Members[u.ID] = me
	a.voiceUserRoom[u.ID] = channelID
	for id, p := range room.Members {
		if id == u.ID {
			continue
		}
		peers = append(peers, voiceParticipantAPI(p))
		if p.Client != nil {
			otherClients = append(otherClients, p.Client)
		}
	}
	a.voiceMu.Unlock()

	sort.Slice(peers, func(i, j int) bool { return peers[i].DisplayName < peers[j].DisplayName })
	sendWS(c, map[string]any{
		"type":       "voice_joined",
		"channel_id": channelID,
		"peers":      peers,
	})
	for _, peer := range otherClients {
		sendWS(peer, map[string]any{
			"type":        "voice_peer_joined",
			"channel_id":  channelID,
			"participant": voiceParticipantAPI(me),
		})
	}
	if oldChannelID > 0 {
		for _, peer := range oldPeers {
			sendWS(peer, map[string]any{
				"type":       "voice_peer_left",
				"channel_id": oldChannelID,
				"user_id":    u.ID,
			})
		}
	}
	a.broadcastVoicePresence(channelID, serverID)
	if oldChannelID > 0 && oldChannelID != channelID {
		a.broadcastVoicePresence(oldChannelID, oldServerID)
	}
}

func (a *App) voiceLeave(c *wsClient, notify bool) {
	var channelID, serverID int64
	peers := make([]*wsClient, 0)
	a.voiceMu.Lock()
	channelID = a.voiceUserRoom[c.userID]
	if channelID <= 0 {
		a.voiceMu.Unlock()
		return
	}
	room := a.voiceRooms[channelID]
	if room == nil {
		delete(a.voiceUserRoom, c.userID)
		a.voiceMu.Unlock()
		return
	}
	p := room.Members[c.userID]
	if p == nil || p.Client != c {
		a.voiceMu.Unlock()
		return
	}
	serverID = room.ServerID
	for id, peer := range room.Members {
		if id != c.userID && peer.Client != nil {
			peers = append(peers, peer.Client)
		}
	}
	delete(room.Members, c.userID)
	delete(a.voiceUserRoom, c.userID)
	if len(room.Members) == 0 {
		delete(a.voiceRooms, channelID)
	}
	a.voiceMu.Unlock()

	if notify {
		sendWS(c, map[string]any{"type": "voice_left", "channel_id": channelID})
	}
	for _, peer := range peers {
		sendWS(peer, map[string]any{
			"type":       "voice_peer_left",
			"channel_id": channelID,
			"user_id":    c.userID,
		})
	}
	a.broadcastVoicePresence(channelID, serverID)
}

func (a *App) voiceState(c *wsClient, userID int64, muted, deafened bool) {
	var channelID, serverID int64
	a.voiceMu.Lock()
	channelID = a.voiceUserRoom[userID]
	if channelID > 0 {
		if room := a.voiceRooms[channelID]; room != nil {
			if p := room.Members[userID]; p != nil && p.Client == c {
				p.Muted = muted
				p.Deafened = deafened
				serverID = room.ServerID
			}
		}
	}
	a.voiceMu.Unlock()
	if channelID > 0 && serverID > 0 {
		a.broadcastVoicePresence(channelID, serverID)
	}
}

func (a *App) voiceSignal(c *wsClient, userID, toUserID int64, data json.RawMessage) {
	if toUserID <= 0 || len(data) == 0 || len(data) > 100000 {
		return
	}
	var target *wsClient
	a.voiceMu.Lock()
	channelID := a.voiceUserRoom[userID]
	if channelID > 0 {
		if room := a.voiceRooms[channelID]; room != nil {
			if p := room.Members[toUserID]; p != nil && p.Client != c {
				target = p.Client
			}
		}
	}
	a.voiceMu.Unlock()
	if target == nil {
		return
	}
	sendWS(target, map[string]any{
		"type":         "voice_signal",
		"from_user_id": userID,
		"data":         data,
	})
}

func (a *App) voiceSnapshot(c *wsClient, userID int64) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	rows, err := a.db.QueryContext(ctx, `SELECT server_id FROM server_members WHERE user_id = ?`, userID)
	if err != nil {
		return
	}
	servers := make(map[int64]bool)
	for rows.Next() {
		var id int64
		if rows.Scan(&id) == nil {
			servers[id] = true
		}
	}
	rows.Close()
	if len(servers) == 0 {
		return
	}
	type snapshot struct {
		channelID int64
		serverID  int64
		users     []apiVoiceParticipant
	}
	a.voiceMu.Lock()
	snaps := make([]snapshot, 0)
	for channelID, room := range a.voiceRooms {
		if !servers[room.ServerID] {
			continue
		}
		var users []apiVoiceParticipant
		for _, p := range room.Members {
			users = append(users, voiceParticipantAPI(p))
		}
		snaps = append(snaps, snapshot{channelID: channelID, serverID: room.ServerID, users: users})
	}
	a.voiceMu.Unlock()
	for _, snap := range snaps {
		sendWS(c, map[string]any{
			"type":         "voice_presence",
			"channel_id":   snap.channelID,
			"participants": snap.users,
		})
	}
}

func (a *App) broadcastVoicePresence(channelID, serverID int64) {
	if channelID <= 0 || serverID <= 0 {
		return
	}
	participants := make([]apiVoiceParticipant, 0)
	a.voiceMu.Lock()
	if room := a.voiceRooms[channelID]; room != nil {
		for _, p := range room.Members {
			participants = append(participants, voiceParticipantAPI(p))
		}
	}
	a.voiceMu.Unlock()
	sort.Slice(participants, func(i, j int) bool {
		return participants[i].DisplayName < participants[j].DisplayName
	})
	payload, err := json.Marshal(map[string]any{
		"type":         "voice_presence",
		"channel_id":   channelID,
		"participants": participants,
	})
	if err != nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	a.hub.sendTo(a.serverMemberIDs(ctx, serverID), payload)
}

func (a *App) voiceDisconnect(c *wsClient) {
	a.voiceLeave(c, false)
}

func (a *App) logVoiceRooms() {
	a.voiceMu.Lock()
	defer a.voiceMu.Unlock()
	for channelID, room := range a.voiceRooms {
		log.Printf("voice channel %d has %d connected users", channelID, len(room.Members))
	}
}
