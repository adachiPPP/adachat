package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"
)

type apiRestriction struct {
	Kind      string `json:"kind"`
	Reason    string `json:"reason"`
	Until     int64  `json:"until"`
	Permanent bool   `json:"permanent"`
}

type apiReport struct {
	ID             int64   `json:"id"`
	Reason         string  `json:"reason"`
	Status         string  `json:"status"`
	CreatedAt      int64   `json:"created_at"`
	Reporter       apiUser `json:"reporter"`
	Target         apiUser `json:"target"`
	MessageID      int64   `json:"message_id,omitempty"`
	ConversationID int64   `json:"conversation_id,omitempty"`
	MessagePreview string  `json:"message_preview,omitempty"`
}

type apiModerationEntry struct {
	ID        int64   `json:"id"`
	Action    string  `json:"action"`
	Reason    string  `json:"reason"`
	Duration  int64   `json:"duration_seconds"`
	Until     int64   `json:"until"`
	CreatedAt int64   `json:"created_at"`
	Moderator apiUser `json:"moderator"`
}

type accountRestriction struct {
	Kind      string
	Reason    string
	Until     int64
	Permanent bool
}

func (r *accountRestriction) active() bool {
	return r != nil && (r.Permanent || r.Until > time.Now().Unix())
}

func (r *accountRestriction) message() string {
	if r == nil {
		return ""
	}
	label := "suspended"
	if r.Kind == "ban" {
		label = "banned"
	}
	when := "permanently"
	if !r.Permanent && r.Until > 0 {
		when = "until " + time.Unix(r.Until, 0).Format("2006-01-02 15:04")
	}
	msg := "your account is " + label + " " + when
	if r.Reason != "" {
		msg += ": " + r.Reason
	}
	return msg
}

type restrictedError struct {
	restriction *accountRestriction
}

func (e *restrictedError) Error() string {
	return e.restriction.message()
}

func (a *App) restriction(ctx context.Context, uid int64) *accountRestriction {
	var r accountRestriction
	var permanent int
	err := a.db.QueryRowContext(ctx, `
		SELECT moderation_kind, moderation_reason, moderation_until, moderation_permanent
		FROM users WHERE id = ?`, uid).
		Scan(&r.Kind, &r.Reason, &r.Until, &permanent)
	if err != nil || r.Kind == "" {
		return nil
	}
	r.Permanent = permanent != 0
	if !r.active() {
		return nil
	}
	return &r
}

func roleRank(role string) int {
	switch role {
	case "owner":
		return 3
	case "admin":
		return 2
	case "mod":
		return 1
	default:
		return 0
	}
}

func normalizePlatformRole(role string) string {
	switch role {
	case "mod", "admin", "owner":
		return role
	default:
		return "user"
	}
}

func (a *App) platformRole(ctx context.Context, uid int64) string {
	var role string
	if err := a.db.QueryRowContext(ctx, `SELECT platform_role FROM users WHERE id = ?`, uid).Scan(&role); err != nil {
		return "user"
	}
	return normalizePlatformRole(role)
}

func (a *App) canModeratePlatform(ctx context.Context, uid int64) bool {
	return roleRank(a.platformRole(ctx, uid)) >= 1
}

func (a *App) canAdminPlatform(ctx context.Context, uid int64) bool {
	return roleRank(a.platformRole(ctx, uid)) >= 2
}

func (a *App) isPlatformOwner(ctx context.Context, uid int64) bool {
	return roleRank(a.platformRole(ctx, uid)) >= 3
}

func (a *App) moderatorIDs(ctx context.Context) []int64 {
	rows, err := a.db.QueryContext(ctx, `SELECT id FROM users WHERE platform_role IN ('mod','admin','owner')`)
	if err != nil {
		return nil
	}
	defer rows.Close()
	ids := make([]int64, 0)
	for rows.Next() {
		var id int64
		if rows.Scan(&id) == nil {
			ids = append(ids, id)
		}
	}
	return ids
}

func (a *App) notifyModerators(payload any) {
	data, err := json.Marshal(payload)
	if err != nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	a.hub.sendTo(a.moderatorIDs(ctx), data)
}

func (a *App) notifyUser(userID int64, payload any) {
	if userID <= 0 {
		return
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return
	}
	a.hub.sendTo([]int64{userID}, data)
}

func (a *App) messagePreview(ctx context.Context, messageID int64) string {
	if messageID <= 0 {
		return ""
	}
	var nonce, ciphertext []byte
	if err := a.db.QueryRowContext(ctx, `SELECT nonce, ciphertext FROM messages WHERE id = ?`, messageID).
		Scan(&nonce, &ciphertext); err != nil {
		return ""
	}
	content, err := a.decryptMessage(nonce, ciphertext)
	if err != nil {
		return ""
	}
	content = strings.TrimSpace(content)
	if utf8.RuneCountInString(content) > 140 {
		content = string([]rune(content)[:140]) + "…"
	}
	return content
}

func (a *App) handleCreateReport(w http.ResponseWriter, r *http.Request, me *apiUser) {
	if !a.reportLimiter.allow(me.ID, 0.1, 5) {
		jsonErr(w, http.StatusTooManyRequests, "slow down, meow")
		return
	}
	var in struct {
		TargetUserID int64  `json:"target_user_id"`
		MessageID    int64  `json:"message_id"`
		Reason       string `json:"reason"`
	}
	if err := readJSON(r, &in); err != nil {
		jsonErr(w, http.StatusBadRequest, "invalid request")
		return
	}
	reason := strings.TrimSpace(in.Reason)
	if utf8.RuneCountInString(reason) > 500 {
		jsonErr(w, http.StatusBadRequest, "reason must be 500 characters or fewer")
		return
	}
	conversationID := int64(0)
	targetID := in.TargetUserID
	if in.MessageID > 0 {
		var senderID, convID int64
		if err := a.db.QueryRowContext(r.Context(), `SELECT sender_id, conversation_id FROM messages WHERE id = ?`, in.MessageID).
			Scan(&senderID, &convID); err != nil {
			jsonErr(w, http.StatusNotFound, "message not found")
			return
		}
		ok, err := a.canAccessConversation(r.Context(), me.ID, convID)
		if err != nil || !ok {
			jsonErr(w, http.StatusForbidden, "no access to that message")
			return
		}
		targetID = senderID
		conversationID = convID
	}
	if targetID <= 0 {
		jsonErr(w, http.StatusBadRequest, "who are you reporting?")
		return
	}
	if targetID == me.ID {
		jsonErr(w, http.StatusBadRequest, "you can't report yourself, silly")
		return
	}
	if _, err := a.userByID(r.Context(), targetID); err != nil {
		jsonErr(w, http.StatusNotFound, "user not found")
		return
	}
	if _, err := a.db.ExecContext(r.Context(), `
		INSERT INTO reports(reporter_id, target_user_id, message_id, conversation_id, reason, created_at)
		VALUES(?, ?, ?, ?, ?, ?)`,
		me.ID, targetID, in.MessageID, conversationID, reason, time.Now().Unix()); err != nil {
		jsonErr(w, http.StatusInternalServerError, "could not save report")
		return
	}
	a.notifyModerators(map[string]any{"type": "report_new"})
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (a *App) handleListReports(w http.ResponseWriter, r *http.Request, me *apiUser) {
	if !a.canModeratePlatform(r.Context(), me.ID) {
		jsonErr(w, http.StatusForbidden, "moderators only")
		return
	}
	rows, err := a.db.QueryContext(r.Context(), `
		SELECT id, reporter_id, target_user_id, message_id, conversation_id, reason, status, created_at
		FROM reports WHERE status = 'open' ORDER BY id DESC LIMIT 100`)
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, "could not load reports")
		return
	}
	defer rows.Close()
	out := make([]apiReport, 0)
	for rows.Next() {
		var rep apiReport
		var reporterID, targetID int64
		if err := rows.Scan(&rep.ID, &reporterID, &targetID, &rep.MessageID, &rep.ConversationID, &rep.Reason, &rep.Status, &rep.CreatedAt); err != nil {
			continue
		}
		if reporter, err := a.userByID(r.Context(), reporterID); err == nil {
			rep.Reporter = *reporter
		}
		if target, err := a.userByID(r.Context(), targetID); err == nil {
			rep.Target = *target
		}
		rep.MessagePreview = a.messagePreview(r.Context(), rep.MessageID)
		out = append(out, rep)
	}
	writeJSON(w, http.StatusOK, out)
}

func (a *App) handleResolveReport(w http.ResponseWriter, r *http.Request, me *apiUser) {
	if !a.canModeratePlatform(r.Context(), me.ID) {
		jsonErr(w, http.StatusForbidden, "moderators only")
		return
	}
	reportID, err := parseID(r, "reportID")
	if err != nil {
		jsonErr(w, http.StatusBadRequest, "invalid report")
		return
	}
	var in struct {
		Status string `json:"status"`
	}
	if err := readJSON(r, &in); err != nil {
		jsonErr(w, http.StatusBadRequest, "invalid request")
		return
	}
	status := strings.TrimSpace(in.Status)
	if status != "resolved" && status != "dismissed" {
		jsonErr(w, http.StatusBadRequest, "status must be resolved or dismissed")
		return
	}
	res, err := a.db.ExecContext(r.Context(), `
		UPDATE reports SET status = ?, handled_by = ?, handled_at = ? WHERE id = ? AND status = 'open'`,
		status, me.ID, time.Now().Unix(), reportID)
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, "could not update report")
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		jsonErr(w, http.StatusNotFound, "report not found")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": status})
}

func (a *App) handleModerateUser(w http.ResponseWriter, r *http.Request, me *apiUser) {
	targetID, err := parseID(r, "userID")
	if err != nil {
		jsonErr(w, http.StatusBadRequest, "invalid user")
		return
	}
	if targetID == me.ID {
		jsonErr(w, http.StatusBadRequest, "you can't moderate yourself, meow")
		return
	}
	myRole := a.platformRole(r.Context(), me.ID)
	if roleRank(myRole) < 1 {
		jsonErr(w, http.StatusForbidden, "moderators only")
		return
	}
	targetRole := a.platformRole(r.Context(), targetID)
	if roleRank(targetRole) >= roleRank(myRole) {
		jsonErr(w, http.StatusForbidden, "you can't moderate someone with the same or higher role")
		return
	}
	var in struct {
		Action          string `json:"action"`
		Reason          string `json:"reason"`
		DurationSeconds int64  `json:"duration_seconds"`
		Permanent       bool   `json:"permanent"`
	}
	if err := readJSON(r, &in); err != nil {
		jsonErr(w, http.StatusBadRequest, "invalid request")
		return
	}
	action := strings.TrimSpace(in.Action)
	reason := strings.TrimSpace(in.Reason)
	if utf8.RuneCountInString(reason) > 300 {
		jsonErr(w, http.StatusBadRequest, "reason must be 300 characters or fewer")
		return
	}
	now := time.Now().Unix()
	duration := in.DurationSeconds
	var until int64
	switch action {
	case "warn":
		duration = 0
	case "suspend", "ban":
		if action == "ban" && roleRank(myRole) < 2 {
			jsonErr(w, http.StatusForbidden, "only admins can ban people")
			return
		}
		if in.Permanent && roleRank(myRole) < 2 {
			jsonErr(w, http.StatusForbidden, "only admins can hand out permanent punishments")
			return
		}
		if !in.Permanent && (duration < 60 || duration > 10*365*86400) {
			jsonErr(w, http.StatusBadRequest, "duration must be between 1 minute and 10 years")
			return
		}
		if in.Permanent {
			duration = 0
		} else {
			until = now + duration
		}
		permanent := 0
		if in.Permanent {
			permanent = 1
		}
		if _, err := a.db.ExecContext(r.Context(), `
			UPDATE users SET moderation_kind = ?, moderation_reason = ?, moderation_until = ?, moderation_permanent = ?
			WHERE id = ?`, action, reason, until, permanent, targetID); err != nil {
			jsonErr(w, http.StatusInternalServerError, "could not update user")
			return
		}
	case "lift":
		if _, err := a.db.ExecContext(r.Context(), `
			UPDATE users SET moderation_kind = '', moderation_reason = '', moderation_until = 0, moderation_permanent = 0
			WHERE id = ?`, targetID); err != nil {
			jsonErr(w, http.StatusInternalServerError, "could not update user")
			return
		}
	default:
		jsonErr(w, http.StatusBadRequest, "unknown moderation action")
		return
	}
	if _, err := a.db.ExecContext(r.Context(), `
		INSERT INTO moderation_actions(target_id, moderator_id, action, reason, duration_seconds, until, created_at)
		VALUES(?, ?, ?, ?, ?, ?, ?)`,
		targetID, me.ID, action, reason, duration, until, now); err != nil {
		log.Printf("moderation action: %v", err)
	}
	a.notifyUser(targetID, map[string]any{
		"type":      "moderation",
		"action":    action,
		"reason":    reason,
		"until":     until,
		"permanent": in.Permanent,
		"moderator": me.Username,
	})
	writeJSON(w, http.StatusOK, map[string]any{
		"status":    "ok",
		"action":    action,
		"until":     until,
		"permanent": in.Permanent,
	})
}

func (a *App) handleSetPlatformRole(w http.ResponseWriter, r *http.Request, me *apiUser) {
	if !a.isPlatformOwner(r.Context(), me.ID) {
		jsonErr(w, http.StatusForbidden, "only the owner can change platform roles")
		return
	}
	targetID, err := parseID(r, "userID")
	if err != nil {
		jsonErr(w, http.StatusBadRequest, "invalid user")
		return
	}
	if targetID == me.ID {
		jsonErr(w, http.StatusBadRequest, "you can't change your own role, meow")
		return
	}
	if roleRank(a.platformRole(r.Context(), targetID)) >= 3 {
		jsonErr(w, http.StatusForbidden, "you can't change an owner's role")
		return
	}
	var in struct {
		Role string `json:"role"`
	}
	if err := readJSON(r, &in); err != nil {
		jsonErr(w, http.StatusBadRequest, "invalid request")
		return
	}
	role := strings.TrimSpace(in.Role)
	if role != "user" && role != "mod" && role != "admin" {
		jsonErr(w, http.StatusBadRequest, "role must be user, mod or admin")
		return
	}
	if _, err := a.db.ExecContext(r.Context(), `UPDATE users SET platform_role = ? WHERE id = ?`, role, targetID); err != nil {
		jsonErr(w, http.StatusInternalServerError, "could not update role")
		return
	}
	if _, err := a.db.ExecContext(r.Context(), `
		INSERT INTO moderation_actions(target_id, moderator_id, action, reason, created_at)
		VALUES(?, ?, ?, ?, ?)`,
		targetID, me.ID, "role:"+role, "", time.Now().Unix()); err != nil {
		log.Printf("platform role action: %v", err)
	}
	a.notifyUser(targetID, map[string]any{"type": "platform_role", "role": role})
	writeJSON(w, http.StatusOK, map[string]string{"role": role})
}

type apiDirectoryUser struct {
	apiUser
	PlatformRole string `json:"platform_role"`
	Status       string `json:"status"`
}

func (a *App) handleDirectoryUsers(w http.ResponseWriter, r *http.Request, me *apiUser) {
	if !a.canModeratePlatform(r.Context(), me.ID) {
		jsonErr(w, http.StatusForbidden, "moderators only")
		return
	}
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	like := "%" + strings.ToLower(q) + "%"
	rows, err := a.db.QueryContext(r.Context(), `
		SELECT id, username, display_name, avatar_url, nameplate, platform_role, status
		FROM users
		WHERE ? = '' OR lower(username) LIKE ? OR lower(display_name) LIKE ?
		ORDER BY CASE platform_role WHEN 'owner' THEN 0 WHEN 'admin' THEN 1 WHEN 'mod' THEN 2 ELSE 3 END, lower(username)
		LIMIT 200`, q, like, like)
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, "could not load users")
		return
	}
	defer rows.Close()
	out := make([]apiDirectoryUser, 0)
	for rows.Next() {
		var u apiDirectoryUser
		if rows.Scan(&u.ID, &u.Username, &u.DisplayName, &u.AvatarURL, &u.Nameplate, &u.PlatformRole, &u.Status) == nil {
			out = append(out, u)
		}
	}
	writeJSON(w, http.StatusOK, out)
}

func (a *App) handleModerationHistory(w http.ResponseWriter, r *http.Request, me *apiUser) {
	if !a.canModeratePlatform(r.Context(), me.ID) {
		jsonErr(w, http.StatusForbidden, "moderators only")
		return
	}
	targetID, err := parseID(r, "userID")
	if err != nil {
		jsonErr(w, http.StatusBadRequest, "invalid user")
		return
	}
	rows, err := a.db.QueryContext(r.Context(), `
		SELECT id, moderator_id, action, reason, duration_seconds, until, created_at
		FROM moderation_actions WHERE target_id = ? ORDER BY id DESC LIMIT 50`, targetID)
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, "could not load history")
		return
	}
	defer rows.Close()
	out := make([]apiModerationEntry, 0)
	for rows.Next() {
		var entry apiModerationEntry
		var modID int64
		if err := rows.Scan(&entry.ID, &modID, &entry.Action, &entry.Reason, &entry.Duration, &entry.Until, &entry.CreatedAt); err != nil {
			continue
		}
		if mod, err := a.userByID(r.Context(), modID); err == nil {
			entry.Moderator = *mod
		}
		out = append(out, entry)
	}
	writeJSON(w, http.StatusOK, out)
}

func (a *App) platformModerationSummary(ctx context.Context, userID int64) *apiRestriction {
	r := a.restriction(ctx, userID)
	if r == nil {
		return nil
	}
	return &apiRestriction{Kind: r.Kind, Reason: r.Reason, Until: r.Until, Permanent: r.Permanent}
}
