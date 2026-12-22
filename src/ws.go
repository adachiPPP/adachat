package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

type wsClient struct {
	userID int64
	conn   *websocket.Conn
	send   chan []byte
	mobile bool
}

type Hub struct {
	mu      sync.RWMutex
	clients map[int64]map[*wsClient]struct{}
}

func newHub() *Hub {
	return &Hub{clients: make(map[int64]map[*wsClient]struct{})}
}

func (h *Hub) add(c *wsClient) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	m := h.clients[c.userID]
	if m == nil {
		m = make(map[*wsClient]struct{})
		h.clients[c.userID] = m
	}
	first := len(m) == 0
	m[c] = struct{}{}
	return first
}

func (h *Hub) remove(c *wsClient) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	m := h.clients[c.userID]
	if m == nil {
		return false
	}
	delete(m, c)
	if len(m) == 0 {
		delete(h.clients, c.userID)
		return true
	}
	return false
}

func (h *Hub) hasUser(userID int64) bool {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients[userID]) > 0
}

func (h *Hub) hasMobile(userID int64) bool {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for c := range h.clients[userID] {
		if c.mobile {
			return true
		}
	}
	return false
}

func isMobileUA(ua string) bool {
	ua = strings.ToLower(ua)
	return strings.Contains(ua, "mobile") || strings.Contains(ua, "android") || strings.Contains(ua, "iphone")
}

func (h *Hub) onlineUsers() []int64 {
	h.mu.RLock()
	defer h.mu.RUnlock()
	out := make([]int64, 0, len(h.clients))
	for id := range h.clients {
		out = append(out, id)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

func (h *Hub) sendTo(ids []int64, data []byte) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for _, id := range ids {
		for c := range h.clients[id] {
			select {
			case c.send <- data:
			default:
			}
		}
	}
}

func (h *Hub) sendToExcept(ids []int64, except int64, data []byte) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for _, id := range ids {
		if id == except {
			continue
		}
		for c := range h.clients[id] {
			select {
			case c.send <- data:
			default:
			}
		}
	}
}

func (h *Hub) broadcastAll(data []byte) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for _, clients := range h.clients {
		for c := range clients {
			select {
			case c.send <- data:
			default:
			}
		}
	}
}

func (a *App) handleWS(w http.ResponseWriter, r *http.Request) {
	u, err := a.currentUser(r)
	if err != nil {
		var restricted *restrictedError
		if errors.As(err, &restricted) {
			http.Error(w, restricted.Error(), http.StatusForbidden)
			return
		}
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	conn, err := a.upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	c := &wsClient{
		userID: u.ID,
		conn:   conn,
		send:   make(chan []byte, 256),
		mobile: isMobileUA(r.UserAgent()),
	}
	_ = a.hub.add(c)
	a.broadcastPresenceState(u.ID)
	go a.writePump(c)
	a.voiceSnapshot(c, u.ID)
	a.readPump(c, u)
}

func (a *App) writePump(c *wsClient) {
	ticker := time.NewTicker(30 * time.Second)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()
	for {
		select {
		case msg, ok := <-c.send:
			if !ok {
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.conn.WriteMessage(websocket.TextMessage, msg); err != nil {
				return
			}
		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

func (a *App) readPump(c *wsClient, u *apiUser) {
	defer func() {
		a.voiceDisconnect(c)
		a.hub.remove(c)
		c.conn.Close()
		a.broadcastPresenceState(u.ID)
	}()
	c.conn.SetReadLimit(65536)
	c.conn.SetReadDeadline(time.Now().Add(90 * time.Second))
	c.conn.SetPongHandler(func(string) error {
		c.conn.SetReadDeadline(time.Now().Add(90 * time.Second))
		return nil
	})
	for {
		_, data, err := c.conn.ReadMessage()
		if err != nil {
			return
		}
		var in struct {
			Type               string          `json:"type"`
			ConversationID     int64           `json:"conversation_id"`
			ChannelID          int64           `json:"channel_id"`
			CallConversationID int64           `json:"call_conversation_id"`
			ToUserID           int64           `json:"to_user_id"`
			Muted              bool            `json:"muted"`
			Deafened           bool            `json:"deafened"`
			Data               json.RawMessage `json:"data"`
		}
		if json.Unmarshal(data, &in) != nil {
			continue
		}
		switch in.Type {
		case "voice_join":
			if in.CallConversationID > 0 {
				a.dmCallJoin(c, u, in.CallConversationID)
			} else {
				a.voiceJoin(c, u, in.ChannelID)
			}
		case "voice_leave":
			a.voiceLeave(c, true)
		case "voice_state":
			a.voiceState(c, u.ID, in.Muted, in.Deafened)
		case "voice_signal":
			a.voiceSignal(c, u.ID, in.ToUserID, in.Data)
		case "dm_call_start":
			a.dmCallStart(c, u, in.ConversationID)
		case "dm_call_accept":
			a.dmCallRelay(c, u, in.ConversationID, "dm_call_accepted")
		case "dm_call_decline":
			a.dmCallRelay(c, u, in.ConversationID, "dm_call_declined")
		case "dm_call_cancel":
			a.dmCallRelay(c, u, in.ConversationID, "dm_call_cancelled")
		case "typing":
			if in.ConversationID <= 0 {
				continue
			}
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			ok, err := a.canAccessConversation(ctx, u.ID, in.ConversationID)
			if err != nil || !ok {
				cancel()
				continue
			}
			recipients, err := a.conversationRecipientIDs(ctx, in.ConversationID)
			cancel()
			if err != nil {
				continue
			}
			payload, _ := json.Marshal(map[string]any{
				"type":            "typing",
				"conversation_id": in.ConversationID,
				"user_id":         u.ID,
				"username":        u.Username,
			})
			a.hub.sendToExcept(recipients, u.ID, payload)
		}
	}
}

func (a *App) broadcastPresenceState(userID int64) {
	status := a.userStatus(context.Background(), userID)
	online := a.hub.hasUser(userID) && status != "offline"
	payload, _ := json.Marshal(map[string]any{
		"type":    "presence",
		"user_id": userID,
		"online":  online,
		"status":  status,
		"mobile":  a.hub.hasMobile(userID),
	})
	a.hub.broadcastAll(payload)
}

func (a *App) broadcastProfileUpdate(ctx context.Context, userID int64) {
	var u apiUser
	if err := a.db.QueryRowContext(ctx, `
		SELECT id, username, display_name, avatar_url, nameplate FROM users WHERE id = ?`, userID).
		Scan(&u.ID, &u.Username, &u.DisplayName, &u.AvatarURL, &u.Nameplate); err != nil {
		return
	}
	var hasBanner int
	var pronouns string
	_ = a.db.QueryRowContext(ctx, `
		SELECT CASE WHEN custom_banner <> '' THEN 1 ELSE 0 END, pronouns FROM users WHERE id = ?`, userID).
		Scan(&hasBanner, &pronouns)
	payload, err := json.Marshal(map[string]any{
		"type":       "profile_update",
		"user":       u,
		"has_banner": hasBanner == 1,
		"pronouns":   pronouns,
		"version":    time.Now().UnixMilli(),
	})
	if err != nil {
		return
	}
	a.hub.broadcastAll(payload)
}

func (a *App) broadcastMessageEdit(convID int64, msg apiMessage, recipients []int64) {
	payload, err := json.Marshal(map[string]any{
		"type":            "message_edit",
		"conversation_id": convID,
		"message":         msg,
	})
	if err != nil {
		log.Printf("marshal message edit: %v", err)
		return
	}
	a.hub.sendTo(recipients, payload)
}

func (a *App) broadcastMessagePin(convID, messageID int64, pinned bool, pinnedAt int64, recipients []int64) {
	payload, err := json.Marshal(map[string]any{
		"type":            "message_pin",
		"conversation_id": convID,
		"message_id":      messageID,
		"pinned":          pinned,
		"pinned_at":       pinnedAt,
	})
	if err != nil {
		log.Printf("marshal message pin: %v", err)
		return
	}
	a.hub.sendTo(recipients, payload)
}

func (a *App) broadcastReaction(convID, messageID int64, emoji string, userID int64, count int, added bool, recipients []int64) {
	payload, err := json.Marshal(map[string]any{
		"type":            "reaction",
		"conversation_id": convID,
		"message_id":      messageID,
		"emoji":           emoji,
		"user_id":         userID,
		"count":           count,
		"added":           added,
	})
	if err != nil {
		log.Printf("marshal reaction: %v", err)
		return
	}
	a.hub.sendTo(recipients, payload)
}

func (a *App) broadcastMessageDelete(convID, messageID int64, recipients []int64) {
	payload, err := json.Marshal(map[string]any{
		"type":            "message_delete",
		"conversation_id": convID,
		"message_id":      messageID,
	})
	if err != nil {
		log.Printf("marshal message delete: %v", err)
		return
	}
	a.hub.sendTo(recipients, payload)
}

func (a *App) broadcastMessage(convID int64, msg apiMessage, recipients []int64) {
	payload, err := json.Marshal(map[string]any{
		"type":            "message",
		"conversation_id": convID,
		"message":         msg,
	})
	if err != nil {
		log.Printf("marshal broadcast message: %v", err)
		return
	}
	a.hub.sendTo(recipients, payload)
}
