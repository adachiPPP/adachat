package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"mime"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

type apiUser struct {
	ID          int64  `json:"id"`
	Username    string `json:"username"`
	DisplayName string `json:"display_name"`
	AvatarURL   string `json:"avatar_url"`
	Nameplate   string `json:"nameplate,omitempty"`
}

type apiRole struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Color string `json:"color"`
}

type apiEmoji struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	URL  string `json:"url"`
}

type apiSticker struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	URL         string `json:"url"`
	ContentType string `json:"content_type"`
}

type apiMember struct {
	apiUser
	Role      string `json:"role"`
	RoleID    int64  `json:"role_id,omitempty"`
	RoleName  string `json:"role_name,omitempty"`
	RoleColor string `json:"role_color,omitempty"`
}

type apiChannel struct {
	ID             int64  `json:"id"`
	ConversationID int64  `json:"conversation_id"`
	Name           string `json:"name"`
	Topic          string `json:"topic"`
	Kind           string `json:"kind"`
}

type apiServer struct {
	ID         int64        `json:"id"`
	Name       string       `json:"name"`
	OwnerID    int64        `json:"owner_id"`
	InviteCode string       `json:"invite_code"`
	IconURL    string       `json:"icon_url,omitempty"`
	Role       string       `json:"role"`
	Channels   []apiChannel `json:"channels"`
	Members    []apiMember  `json:"members"`
	Roles      []apiRole    `json:"roles"`
	Emojis     []apiEmoji   `json:"emojis"`
	Stickers   []apiSticker `json:"stickers"`
}

type apiFriend struct {
	apiUser
	DMConversationID *int64 `json:"dm_conversation_id,omitempty"`
}

type apiRequest struct {
	ID        int64   `json:"id"`
	From      apiUser `json:"from"`
	CreatedAt int64   `json:"created_at"`
}

type apiDM struct {
	ConversationID int64   `json:"conversation_id"`
	User           apiUser `json:"user"`
	LastAt         int64   `json:"last_at"`
}

type apiAttachment struct {
	ID          int64  `json:"id"`
	Filename    string `json:"filename"`
	ContentType string `json:"content_type"`
	Size        int64  `json:"size"`
	URL         string `json:"url"`
}

type apiReply struct {
	ID          int64   `json:"id"`
	Sender      apiUser `json:"sender"`
	Content     string  `json:"content"`
	Attachments int     `json:"attachments,omitempty"`
}

type apiReaction struct {
	Emoji string `json:"emoji"`
	Count int    `json:"count"`
	Me    bool   `json:"me"`
}

type apiMessage struct {
	ID             int64           `json:"id"`
	ConversationID int64           `json:"conversation_id"`
	Sender         apiUser         `json:"sender"`
	Content        string          `json:"content"`
	CreatedAt      int64           `json:"created_at"`
	EditedAt       int64           `json:"edited_at,omitempty"`
	Pinned         bool            `json:"pinned,omitempty"`
	PinnedAt       int64           `json:"pinned_at,omitempty"`
	Attachments    []apiAttachment `json:"attachments,omitempty"`
	ReplyTo        *apiReply       `json:"reply_to,omitempty"`
	Reactions      []apiReaction   `json:"reactions,omitempty"`
}

type apiProfile struct {
	apiUser
	Bio          string          `json:"bio"`
	Banner       string          `json:"banner"`
	BannerURL    string          `json:"banner_url,omitempty"`
	ThemeA       string          `json:"theme_a"`
	ThemeB       string          `json:"theme_b"`
	Status       string          `json:"status"`
	AuthSource   string          `json:"auth_source,omitempty"`
	Pronouns     string          `json:"pronouns"`
	PlatformRole string          `json:"platform_role"`
	Moderation   *apiRestriction `json:"moderation,omitempty"`
	ServerRole   string          `json:"server_role,omitempty"`
	CustomRole   *apiRole        `json:"custom_role,omitempty"`
}

type userSettings struct {
	TextSize  int    `json:"text_size"`
	ThemeA    string `json:"theme_a"`
	ThemeB    string `json:"theme_b"`
	Nameplate string `json:"nameplate"`
	AutoPurge bool   `json:"auto_purge"`
}

type presenceEntry struct {
	UserID int64  `json:"user_id"`
	Status string `json:"status"`
	Mobile bool   `json:"mobile"`
}

type apiSearchUser struct {
	apiUser
	Status string `json:"status"`
}

type bootstrapResponse struct {
	User           *apiUser        `json:"user"`
	Servers        []apiServer     `json:"servers"`
	Friends        []apiFriend     `json:"friends"`
	Requests       []apiRequest    `json:"requests"`
	DMs            []apiDM         `json:"dms"`
	Presence       []presenceEntry `json:"presence"`
	MyStatus       string          `json:"my_status"`
	MySettings     userSettings    `json:"my_settings"`
	MyPlatformRole string          `json:"my_platform_role"`
	OpenReports    int             `json:"open_reports"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("write json: %v", err)
	}
}

func jsonErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func readJSON(r *http.Request, dst any) error {
	defer r.Body.Close()
	dec := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	return dec.Decode(dst)
}

func parseID(r *http.Request, name string) (int64, error) {
	v, err := strconv.ParseInt(r.PathValue(name), 10, 64)
	if err != nil || v <= 0 {
		return 0, fmt.Errorf("invalid %s", name)
	}
	return v, nil
}

func (a *App) handleMe(w http.ResponseWriter, r *http.Request, u *apiUser) {
	writeJSON(w, http.StatusOK, u)
}

var colorPattern = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

func (a *App) handleGetProfile(w http.ResponseWriter, r *http.Request, me *apiUser) {
	targetID, err := parseID(r, "userID")
	if err != nil {
		jsonErr(w, http.StatusBadRequest, "invalid user")
		return
	}
	profile, err := a.loadProfile(r.Context(), targetID)
	if err != nil {
		jsonErr(w, http.StatusNotFound, "user not found")
		return
	}
	p := *profile
	if targetID == me.ID || a.canModeratePlatform(r.Context(), me.ID) {
		p.Moderation = a.platformModerationSummary(r.Context(), targetID)
	}
	if sidStr := r.URL.Query().Get("server_id"); sidStr != "" {
		sid, err := strconv.ParseInt(sidStr, 10, 64)
		if err == nil && sid > 0 {
			var myRole string
			if err := a.db.QueryRowContext(r.Context(), `
				SELECT role FROM server_members WHERE server_id = ? AND user_id = ?`, sid, me.ID).Scan(&myRole); err == nil {
				var sysRole string
				var roleID int64
				var roleName, roleColor string
				err := a.db.QueryRowContext(r.Context(), `
					SELECT sm.role, COALESCE(r.id, 0), COALESCE(r.name, ''), COALESCE(r.color, '')
					FROM server_members sm
					LEFT JOIN member_roles mr ON mr.server_id = sm.server_id AND mr.user_id = sm.user_id
					LEFT JOIN server_roles r ON r.id = mr.role_id
					WHERE sm.server_id = ? AND sm.user_id = ?`, sid, targetID).
					Scan(&sysRole, &roleID, &roleName, &roleColor)
				if err == nil {
					p.ServerRole = sysRole
					if roleID != 0 {
						p.CustomRole = &apiRole{ID: roleID, Name: roleName, Color: roleColor}
					}
				}
			}
		}
	}
	writeJSON(w, http.StatusOK, p)
}

func (a *App) loadProfile(ctx context.Context, userID int64) (*apiProfile, error) {
	var p apiProfile
	var customBanner string
	err := a.db.QueryRowContext(ctx, `
		SELECT id, username, display_name, avatar_url, nameplate, bio, banner, status, theme_a, theme_b, custom_banner, auth_source, pronouns, platform_role
		FROM users WHERE id = ?`, userID).
		Scan(&p.ID, &p.Username, &p.DisplayName, &p.AvatarURL, &p.Nameplate, &p.Bio, &p.Banner, &p.Status, &p.ThemeA, &p.ThemeB, &customBanner, &p.AuthSource, &p.Pronouns, &p.PlatformRole)
	if err != nil {
		return nil, err
	}
	if customBanner != "" {
		p.BannerURL = fmt.Sprintf("/api/users/%d/banner", userID)
	}
	return &p, nil
}

func (a *App) handleGetSettings(w http.ResponseWriter, r *http.Request, me *apiUser) {
	writeJSON(w, http.StatusOK, a.userSettings(r.Context(), me.ID))
}

func (a *App) updateForgejoFullName(ctx context.Context, username, display string) error {
	if a.cfg.ForgejoAdminToken == "" {
		return fmt.Errorf("forgejo_admin_token is not configured")
	}
	payload, err := json.Marshal(map[string]string{"full_name": display})
	if err != nil {
		return err
	}
	endpoint := strings.TrimRight(a.cfg.ForgejoURL, "/") + "/api/v1/admin/users/" + url.PathEscape(username)
	req, err := http.NewRequestWithContext(ctx, http.MethodPatch, endpoint, strings.NewReader(string(payload)))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "token "+a.cfg.ForgejoAdminToken)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	resp, err := (&http.Client{Timeout: 10 * time.Second}).Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("forgejo returned %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	return nil
}

func (a *App) handlePatchMe(w http.ResponseWriter, r *http.Request, me *apiUser) {
	var in struct {
		DisplayName *string `json:"display_name"`
		Bio         *string `json:"bio"`
		Banner      *string `json:"banner"`
		Status      *string `json:"status"`
		TextSize    *int    `json:"text_size"`
		ThemeA      *string `json:"theme_a"`
		ThemeB      *string `json:"theme_b"`
		Nameplate   *string `json:"nameplate"`
		AutoPurge   *bool   `json:"auto_purge"`
		Pronouns    *string `json:"pronouns"`
	}
	if err := readJSON(r, &in); err != nil {
		jsonErr(w, http.StatusBadRequest, "invalid request")
		return
	}
	if in.DisplayName != nil {
		display := strings.TrimSpace(*in.DisplayName)
		if n := utf8.RuneCountInString(display); n < 1 || n > 50 {
			jsonErr(w, http.StatusBadRequest, "display name must be 1-50 characters")
			return
		}
		var authSource string
		if err := a.db.QueryRowContext(r.Context(), `SELECT auth_source FROM users WHERE id = ?`, me.ID).Scan(&authSource); err != nil {
			jsonErr(w, http.StatusInternalServerError, "could not load account")
			return
		}
		if authSource != "local" {
			if err := a.updateForgejoFullName(r.Context(), me.Username, display); err != nil {
				log.Printf("sync forgejo full name: %v", err)
				jsonErr(w, http.StatusBadGateway, "could not update your Forgejo display name")
				return
			}
		}
		if _, err := a.db.ExecContext(r.Context(), `UPDATE users SET display_name = ? WHERE id = ?`, display, me.ID); err != nil {
			jsonErr(w, http.StatusInternalServerError, "could not save display name")
			return
		}
	}
	if in.Bio != nil {
		bio := strings.TrimSpace(*in.Bio)
		if utf8.RuneCountInString(bio) > 190 {
			jsonErr(w, http.StatusBadRequest, "bio must be 190 characters or fewer")
			return
		}
		if _, err := a.db.ExecContext(r.Context(), `UPDATE users SET bio = ? WHERE id = ?`, bio, me.ID); err != nil {
			jsonErr(w, http.StatusInternalServerError, "could not save bio")
			return
		}
	}
	if in.Banner != nil {
		banner := strings.TrimSpace(*in.Banner)
		if banner != "" && !colorPattern.MatchString(banner) {
			jsonErr(w, http.StatusBadRequest, "banner must be a hex color")
			return
		}
		if _, err := a.db.ExecContext(r.Context(), `UPDATE users SET banner = ? WHERE id = ?`, banner, me.ID); err != nil {
			jsonErr(w, http.StatusInternalServerError, "could not save banner")
			return
		}
	}
	statusChanged := false
	if in.Status != nil {
		status := strings.TrimSpace(*in.Status)
		switch status {
		case "online", "idle", "dnd", "offline":
		default:
			jsonErr(w, http.StatusBadRequest, "invalid status")
			return
		}
		if _, err := a.db.ExecContext(r.Context(), `UPDATE users SET status = ? WHERE id = ?`, status, me.ID); err != nil {
			jsonErr(w, http.StatusInternalServerError, "could not save status")
			return
		}
		statusChanged = true
	}
	if in.TextSize != nil {
		if *in.TextSize < 12 || *in.TextSize > 18 {
			jsonErr(w, http.StatusBadRequest, "text size must be between 12 and 18")
			return
		}
		if _, err := a.db.ExecContext(r.Context(), `UPDATE users SET text_size = ? WHERE id = ?`, *in.TextSize, me.ID); err != nil {
			jsonErr(w, http.StatusInternalServerError, "could not save text size")
			return
		}
	}
	if in.ThemeA != nil {
		v := strings.TrimSpace(*in.ThemeA)
		if !colorPattern.MatchString(v) {
			jsonErr(w, http.StatusBadRequest, "theme color must be a hex color")
			return
		}
		if _, err := a.db.ExecContext(r.Context(), `UPDATE users SET theme_a = ? WHERE id = ?`, v, me.ID); err != nil {
			jsonErr(w, http.StatusInternalServerError, "could not save theme")
			return
		}
	}
	if in.ThemeB != nil {
		v := strings.TrimSpace(*in.ThemeB)
		if !colorPattern.MatchString(v) {
			jsonErr(w, http.StatusBadRequest, "theme color must be a hex color")
			return
		}
		if _, err := a.db.ExecContext(r.Context(), `UPDATE users SET theme_b = ? WHERE id = ?`, v, me.ID); err != nil {
			jsonErr(w, http.StatusInternalServerError, "could not save theme")
			return
		}
	}
	if in.Nameplate != nil {
		v := strings.TrimSpace(*in.Nameplate)
		if v != "" && !colorPattern.MatchString(v) {
			jsonErr(w, http.StatusBadRequest, "nameplate must be a hex color")
			return
		}
		if _, err := a.db.ExecContext(r.Context(), `UPDATE users SET nameplate = ? WHERE id = ?`, v, me.ID); err != nil {
			jsonErr(w, http.StatusInternalServerError, "could not save nameplate")
			return
		}
	}
	if in.AutoPurge != nil {
		v := 0
		if *in.AutoPurge {
			v = 1
		}
		if _, err := a.db.ExecContext(r.Context(), `UPDATE users SET auto_purge = ? WHERE id = ?`, v, me.ID); err != nil {
			jsonErr(w, http.StatusInternalServerError, "could not save purge setting")
			return
		}
	}
	if in.Pronouns != nil {
		v := strings.TrimSpace(*in.Pronouns)
		if utf8.RuneCountInString(v) > 40 {
			jsonErr(w, http.StatusBadRequest, "pronouns must be 40 characters or fewer")
			return
		}
		if _, err := a.db.ExecContext(r.Context(), `UPDATE users SET pronouns = ? WHERE id = ?`, v, me.ID); err != nil {
			jsonErr(w, http.StatusInternalServerError, "could not save pronouns")
			return
		}
	}
	if statusChanged {
		a.broadcastPresenceState(me.ID)
	}
	a.broadcastProfileUpdate(r.Context(), me.ID)
	p, err := a.loadProfile(r.Context(), me.ID)
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, "could not load profile")
		return
	}
	writeJSON(w, http.StatusOK, p)
}

func (a *App) avatarDir() string {
	return filepath.Join(filepath.Dir(a.cfg.DBPath), "avatars")
}

func (a *App) bannerDir() string {
	return filepath.Join(filepath.Dir(a.cfg.DBPath), "banners")
}

func (a *App) uploadDir() string {
	return filepath.Join(filepath.Dir(a.cfg.DBPath), "uploads")
}

func imageExtension(data []byte) string {
	switch http.DetectContentType(data) {
	case "image/png":
		return ".png"
	case "image/jpeg":
		return ".jpg"
	case "image/webp":
		return ".webp"
	case "image/gif":
		return ".gif"
	default:
		return ""
	}
}

func (a *App) handleUploadMyAvatar(w http.ResponseWriter, r *http.Request, me *apiUser) {
	r.Body = http.MaxBytesReader(w, r.Body, 11<<20)
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		jsonErr(w, http.StatusBadRequest, "invalid upload")
		return
	}
	file, _, err := r.FormFile("avatar")
	if err != nil {
		jsonErr(w, http.StatusBadRequest, "avatar file is required")
		return
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, (10<<20)+1))
	if err != nil || int64(len(data)) > 10<<20 {
		jsonErr(w, http.StatusRequestEntityTooLarge, "avatar must be 10MB or smaller")
		return
	}
	ext := imageExtension(data)
	if ext == "" {
		jsonErr(w, http.StatusBadRequest, "avatar must be PNG, JPEG, WebP, or GIF")
		return
	}
	dir := a.avatarDir()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		jsonErr(w, http.StatusInternalServerError, "could not save avatar")
		return
	}
	if old, _ := filepath.Glob(filepath.Join(dir, fmt.Sprintf("%d.*", me.ID))); old != nil {
		for _, f := range old {
			_ = os.Remove(f)
		}
	}
	filename := fmt.Sprintf("%d%s", me.ID, ext)
	if err := os.WriteFile(filepath.Join(dir, filename), data, 0o600); err != nil {
		jsonErr(w, http.StatusInternalServerError, "could not save avatar")
		return
	}
	if _, err := a.db.ExecContext(r.Context(), `
		UPDATE users SET custom_avatar = ?, avatar_url = ? WHERE id = ?`,
		filename, fmt.Sprintf("/api/users/%d/avatar", me.ID), me.ID); err != nil {
		jsonErr(w, http.StatusInternalServerError, "could not save avatar")
		return
	}
	a.broadcastProfileUpdate(r.Context(), me.ID)
	writeJSON(w, http.StatusOK, map[string]string{"url": fmt.Sprintf("/api/users/%d/avatar", me.ID)})
}

func (a *App) handleDeleteMyAvatar(w http.ResponseWriter, r *http.Request, me *apiUser) {
	if old, _ := filepath.Glob(filepath.Join(a.avatarDir(), fmt.Sprintf("%d.*", me.ID))); old != nil {
		for _, f := range old {
			_ = os.Remove(f)
		}
	}
	if _, err := a.db.ExecContext(r.Context(), `
		UPDATE users SET custom_avatar = '', avatar_url = forgejo_avatar_url WHERE id = ?`, me.ID); err != nil {
		jsonErr(w, http.StatusInternalServerError, "could not remove avatar")
		return
	}
	a.broadcastProfileUpdate(r.Context(), me.ID)
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (a *App) handleGetUserAvatar(w http.ResponseWriter, r *http.Request, me *apiUser) {
	id, err := parseID(r, "userID")
	if err != nil {
		http.NotFound(w, r)
		return
	}
	var custom, avatarURL, forgejoURL string
	if err := a.db.QueryRowContext(r.Context(), `
		SELECT custom_avatar, avatar_url, forgejo_avatar_url FROM users WHERE id = ?`, id).
		Scan(&custom, &avatarURL, &forgejoURL); err != nil {
		http.NotFound(w, r)
		return
	}
	if custom != "" {
		path := filepath.Join(a.avatarDir(), filepath.Base(custom))
		if _, err := os.Stat(path); err == nil {
			w.Header().Set("Cache-Control", "no-store")
			http.ServeFile(w, r, path)
			return
		}
		if forgejoURL != "" {
			http.Redirect(w, r, forgejoURL, http.StatusFound)
			return
		}
		http.NotFound(w, r)
		return
	}
	target := avatarURL
	if target == "" {
		target = forgejoURL
	}
	if target == "" {
		http.NotFound(w, r)
		return
	}
	http.Redirect(w, r, target, http.StatusFound)
}

func (a *App) handleUploadMyBanner(w http.ResponseWriter, r *http.Request, me *apiUser) {
	r.Body = http.MaxBytesReader(w, r.Body, 16<<20)
	if err := r.ParseMultipartForm(15 << 20); err != nil {
		jsonErr(w, http.StatusBadRequest, "invalid upload")
		return
	}
	file, _, err := r.FormFile("banner")
	if err != nil {
		jsonErr(w, http.StatusBadRequest, "banner file is required")
		return
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, (15<<20)+1))
	if err != nil || int64(len(data)) > 15<<20 {
		jsonErr(w, http.StatusRequestEntityTooLarge, "banner must be 15MB or smaller")
		return
	}
	ext := imageExtension(data)
	if ext == "" {
		jsonErr(w, http.StatusBadRequest, "banner must be PNG, JPEG, WebP, or GIF")
		return
	}
	dir := a.bannerDir()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		jsonErr(w, http.StatusInternalServerError, "could not save banner")
		return
	}
	if old, _ := filepath.Glob(filepath.Join(dir, fmt.Sprintf("%d.*", me.ID))); old != nil {
		for _, f := range old {
			_ = os.Remove(f)
		}
	}
	filename := fmt.Sprintf("%d%s", me.ID, ext)
	if err := os.WriteFile(filepath.Join(dir, filename), data, 0o600); err != nil {
		jsonErr(w, http.StatusInternalServerError, "could not save banner")
		return
	}
	if _, err := a.db.ExecContext(r.Context(), `UPDATE users SET custom_banner = ? WHERE id = ?`, filename, me.ID); err != nil {
		jsonErr(w, http.StatusInternalServerError, "could not save banner")
		return
	}
	a.broadcastProfileUpdate(r.Context(), me.ID)
	writeJSON(w, http.StatusOK, map[string]string{"url": fmt.Sprintf("/api/users/%d/banner", me.ID)})
}

func (a *App) handleDeleteMyBanner(w http.ResponseWriter, r *http.Request, me *apiUser) {
	if old, _ := filepath.Glob(filepath.Join(a.bannerDir(), fmt.Sprintf("%d.*", me.ID))); old != nil {
		for _, f := range old {
			_ = os.Remove(f)
		}
	}
	if _, err := a.db.ExecContext(r.Context(), `UPDATE users SET custom_banner = '' WHERE id = ?`, me.ID); err != nil {
		jsonErr(w, http.StatusInternalServerError, "could not remove banner")
		return
	}
	a.broadcastProfileUpdate(r.Context(), me.ID)
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (a *App) handleGetUserBanner(w http.ResponseWriter, r *http.Request, me *apiUser) {
	id, err := parseID(r, "userID")
	if err != nil {
		http.NotFound(w, r)
		return
	}
	var custom string
	if err := a.db.QueryRowContext(r.Context(), `SELECT custom_banner FROM users WHERE id = ?`, id).Scan(&custom); err != nil || custom == "" {
		http.NotFound(w, r)
		return
	}
	path := filepath.Join(a.bannerDir(), filepath.Base(custom))
	if _, err := os.Stat(path); err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	http.ServeFile(w, r, path)
}

func (a *App) handleCreateRole(w http.ResponseWriter, r *http.Request, me *apiUser) {
	serverID, err := parseID(r, "serverID")
	if err != nil {
		jsonErr(w, http.StatusBadRequest, "invalid server")
		return
	}
	if !a.canModerateServer(r.Context(), serverID, me.ID) {
		jsonErr(w, http.StatusForbidden, "only server admins can manage roles")
		return
	}
	var in struct {
		Name  string `json:"name"`
		Color string `json:"color"`
	}
	if err := readJSON(r, &in); err != nil {
		jsonErr(w, http.StatusBadRequest, "invalid request")
		return
	}
	name := strings.TrimSpace(in.Name)
	if n := utf8.RuneCountInString(name); n < 1 || n > 32 {
		jsonErr(w, http.StatusBadRequest, "role name must be 1-32 characters")
		return
	}
	color := strings.TrimSpace(in.Color)
	if color == "" {
		color = "#8d99ad"
	}
	if !colorPattern.MatchString(color) {
		jsonErr(w, http.StatusBadRequest, "role color must be a hex color")
		return
	}
	var exists int
	if err := a.db.QueryRowContext(r.Context(), `
		SELECT 1 FROM server_roles WHERE server_id = ? AND name = ? COLLATE NOCASE`, serverID, name).Scan(&exists); err == nil {
		jsonErr(w, http.StatusConflict, "a role with that name already exists")
		return
	}
	res, err := a.db.ExecContext(r.Context(), `
		INSERT INTO server_roles(server_id, name, color, position, created_at) VALUES(?, ?, ?, 0, ?)`,
		serverID, name, color, time.Now().Unix())
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, "could not create role")
		return
	}
	id, _ := res.LastInsertId()
	writeJSON(w, http.StatusOK, apiRole{ID: id, Name: name, Color: color})
}

func (a *App) handleDeleteRole(w http.ResponseWriter, r *http.Request, me *apiUser) {
	serverID, err := parseID(r, "serverID")
	if err != nil {
		jsonErr(w, http.StatusBadRequest, "invalid server")
		return
	}
	roleID, err := parseID(r, "roleID")
	if err != nil {
		jsonErr(w, http.StatusBadRequest, "invalid role")
		return
	}
	if !a.canModerateServer(r.Context(), serverID, me.ID) {
		jsonErr(w, http.StatusForbidden, "only server admins can manage roles")
		return
	}
	if _, err := a.db.ExecContext(r.Context(), `
		DELETE FROM server_roles WHERE id = ? AND server_id = ?`, roleID, serverID); err != nil {
		jsonErr(w, http.StatusInternalServerError, "could not delete role")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (a *App) handleAssignRole(w http.ResponseWriter, r *http.Request, me *apiUser) {
	serverID, err := parseID(r, "serverID")
	if err != nil {
		jsonErr(w, http.StatusBadRequest, "invalid server")
		return
	}
	userID, err := parseID(r, "userID")
	if err != nil {
		jsonErr(w, http.StatusBadRequest, "invalid user")
		return
	}
	if !a.canModerateServer(r.Context(), serverID, me.ID) {
		jsonErr(w, http.StatusForbidden, "only server admins can manage roles")
		return
	}
	var in struct {
		RoleID int64 `json:"role_id"`
	}
	if err := readJSON(r, &in); err != nil {
		jsonErr(w, http.StatusBadRequest, "invalid request")
		return
	}
	var one int
	if err := a.db.QueryRowContext(r.Context(), `
		SELECT 1 FROM server_members WHERE server_id = ? AND user_id = ?`, serverID, userID).Scan(&one); err != nil {
		jsonErr(w, http.StatusNotFound, "user is not a member")
		return
	}
	if in.RoleID == 0 {
		if _, err := a.db.ExecContext(r.Context(), `
			DELETE FROM member_roles WHERE server_id = ? AND user_id = ?`, serverID, userID); err != nil {
			jsonErr(w, http.StatusInternalServerError, "could not clear role")
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
		return
	}
	if err := a.db.QueryRowContext(r.Context(), `
		SELECT 1 FROM server_roles WHERE id = ? AND server_id = ?`, in.RoleID, serverID).Scan(&one); err != nil {
		jsonErr(w, http.StatusNotFound, "role not found")
		return
	}
	if _, err := a.db.ExecContext(r.Context(), `
		INSERT INTO member_roles(server_id, user_id, role_id) VALUES(?, ?, ?)
		ON CONFLICT(server_id, user_id) DO UPDATE SET role_id = excluded.role_id`,
		serverID, userID, in.RoleID); err != nil {
		jsonErr(w, http.StatusInternalServerError, "could not assign role")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (a *App) handleAssignSystemRole(w http.ResponseWriter, r *http.Request, me *apiUser) {
	serverID, err := parseID(r, "serverID")
	if err != nil {
		jsonErr(w, http.StatusBadRequest, "invalid server")
		return
	}
	userID, err := parseID(r, "userID")
	if err != nil {
		jsonErr(w, http.StatusBadRequest, "invalid user")
		return
	}
	var requesterRole, targetRole string
	if err := a.db.QueryRowContext(r.Context(), `
		SELECT role FROM server_members WHERE server_id = ? AND user_id = ?`, serverID, me.ID).Scan(&requesterRole); err != nil {
		jsonErr(w, http.StatusForbidden, "not a member")
		return
	}
	if requesterRole != "owner" && requesterRole != "admin" {
		jsonErr(w, http.StatusForbidden, "you cannot change system roles")
		return
	}
	if err := a.db.QueryRowContext(r.Context(), `
		SELECT role FROM server_members WHERE server_id = ? AND user_id = ?`, serverID, userID).Scan(&targetRole); err != nil {
		jsonErr(w, http.StatusNotFound, "user is not a member")
		return
	}
	if targetRole == "owner" {
		jsonErr(w, http.StatusForbidden, "the owner role cannot be changed")
		return
	}
	var in struct {
		Role string `json:"role"`
	}
	if err := readJSON(r, &in); err != nil {
		jsonErr(w, http.StatusBadRequest, "invalid request")
		return
	}
	switch in.Role {
	case "admin", "mod", "member":
	default:
		jsonErr(w, http.StatusBadRequest, "invalid system role")
		return
	}
	if requesterRole == "admin" {
		if in.Role == "admin" || targetRole == "admin" {
			jsonErr(w, http.StatusForbidden, "only the owner can manage admins")
			return
		}
	}
	if _, err := a.db.ExecContext(r.Context(), `
		UPDATE server_members SET role = ? WHERE server_id = ? AND user_id = ?`, in.Role, serverID, userID); err != nil {
		jsonErr(w, http.StatusInternalServerError, "could not update role")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (a *App) iconDir() string {
	return filepath.Join(filepath.Dir(a.cfg.DBPath), "icons")
}

func (a *App) handleUploadServerIcon(w http.ResponseWriter, r *http.Request, me *apiUser) {
	serverID, err := parseID(r, "serverID")
	if err != nil {
		jsonErr(w, http.StatusBadRequest, "invalid server")
		return
	}
	if !a.canModerateServer(r.Context(), serverID, me.ID) {
		jsonErr(w, http.StatusForbidden, "only server admins can change the icon")
		return
	}
	if err := r.ParseMultipartForm(3 << 20); err != nil {
		jsonErr(w, http.StatusBadRequest, "invalid upload")
		return
	}
	file, _, err := r.FormFile("icon")
	if err != nil {
		jsonErr(w, http.StatusBadRequest, "icon file is required")
		return
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, 2<<20+1))
	if err != nil {
		jsonErr(w, http.StatusBadRequest, "could not read icon")
		return
	}
	if len(data) > 2<<20 {
		jsonErr(w, http.StatusRequestEntityTooLarge, "icon must be 2MB or smaller")
		return
	}
	var ext string
	switch http.DetectContentType(data) {
	case "image/png":
		ext = ".png"
	case "image/jpeg":
		ext = ".jpg"
	case "image/webp":
		ext = ".webp"
	case "image/gif":
		ext = ".gif"
	default:
		jsonErr(w, http.StatusBadRequest, "icon must be a PNG, JPEG, WebP, or GIF")
		return
	}
	dir := a.iconDir()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		jsonErr(w, http.StatusInternalServerError, "could not save icon")
		return
	}
	if old, _ := filepath.Glob(filepath.Join(dir, fmt.Sprintf("%d.*", serverID))); old != nil {
		for _, f := range old {
			_ = os.Remove(f)
		}
	}
	filename := fmt.Sprintf("%d%s", serverID, ext)
	if err := os.WriteFile(filepath.Join(dir, filename), data, 0o600); err != nil {
		jsonErr(w, http.StatusInternalServerError, "could not save icon")
		return
	}
	if _, err := a.db.ExecContext(r.Context(), `UPDATE servers SET icon = ? WHERE id = ?`, filename, serverID); err != nil {
		jsonErr(w, http.StatusInternalServerError, "could not save icon")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"icon_url": fmt.Sprintf("/api/servers/%d/icon", serverID)})
}

func (a *App) handleGetServerIcon(w http.ResponseWriter, r *http.Request, me *apiUser) {
	serverID, err := parseID(r, "serverID")
	if err != nil {
		http.NotFound(w, r)
		return
	}
	var one int
	if err := a.db.QueryRowContext(r.Context(), `
		SELECT 1 FROM server_members WHERE server_id = ? AND user_id = ?`, serverID, me.ID).Scan(&one); err != nil {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	var icon string
	if err := a.db.QueryRowContext(r.Context(), `SELECT icon FROM servers WHERE id = ?`, serverID).Scan(&icon); err != nil || icon == "" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	http.ServeFile(w, r, filepath.Join(a.iconDir(), filepath.Base(icon)))
}

func (a *App) handleDeleteServerIcon(w http.ResponseWriter, r *http.Request, me *apiUser) {
	serverID, err := parseID(r, "serverID")
	if err != nil {
		jsonErr(w, http.StatusBadRequest, "invalid server")
		return
	}
	if !a.canModerateServer(r.Context(), serverID, me.ID) {
		jsonErr(w, http.StatusForbidden, "only server admins can change the icon")
		return
	}
	if old, _ := filepath.Glob(filepath.Join(a.iconDir(), fmt.Sprintf("%d.*", serverID))); old != nil {
		for _, f := range old {
			_ = os.Remove(f)
		}
	}
	if _, err := a.db.ExecContext(r.Context(), `UPDATE servers SET icon = '' WHERE id = ?`, serverID); err != nil {
		jsonErr(w, http.StatusInternalServerError, "could not remove icon")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (a *App) handleBootstrap(w http.ResponseWriter, r *http.Request, me *apiUser) {
	ctx := r.Context()
	resp := bootstrapResponse{
		User:       me,
		Servers:    make([]apiServer, 0),
		Friends:    make([]apiFriend, 0),
		Requests:   make([]apiRequest, 0),
		DMs:        make([]apiDM, 0),
		Presence:   make([]presenceEntry, 0),
		MyStatus:   a.userStatus(ctx, me.ID),
		MySettings: a.userSettings(ctx, me.ID),
	}
	resp.MyPlatformRole = a.platformRole(ctx, me.ID)
	if roleRank(resp.MyPlatformRole) >= 1 {
		_ = a.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reports WHERE status = 'open'`).Scan(&resp.OpenReports)
	}

	type serverRow struct {
		id, ownerID                  int64
		name, inviteCode, icon, role string
	}
	rows, err := a.db.QueryContext(ctx, `
		SELECT s.id, s.name, s.owner_id, s.invite_code, s.icon, sm.role
		FROM servers s
		JOIN server_members sm ON sm.server_id = s.id
		WHERE sm.user_id = ?
		ORDER BY lower(s.name), s.id`, me.ID)
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, "could not load servers")
		log.Printf("bootstrap servers: %v", err)
		return
	}
	var serverRows []serverRow
	for rows.Next() {
		var sr serverRow
		if err := rows.Scan(&sr.id, &sr.name, &sr.ownerID, &sr.inviteCode, &sr.icon, &sr.role); err != nil {
			rows.Close()
			jsonErr(w, http.StatusInternalServerError, "could not load servers")
			log.Printf("bootstrap servers scan: %v", err)
			return
		}
		serverRows = append(serverRows, sr)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		jsonErr(w, http.StatusInternalServerError, "could not load servers")
		log.Printf("bootstrap servers rows: %v", err)
		return
	}
	for _, sr := range serverRows {
		s := apiServer{
			ID:         sr.id,
			Name:       sr.name,
			OwnerID:    sr.ownerID,
			InviteCode: sr.inviteCode,
			Role:       sr.role,
			Channels:   a.serverChannels(ctx, sr.id),
			Members:    a.serverMembers(ctx, sr.id),
			Roles:      a.serverRoles(ctx, sr.id),
			Emojis:     a.serverEmojis(ctx, sr.id),
			Stickers:   a.serverStickers(ctx, sr.id),
		}
		if sr.icon != "" {
			s.IconURL = fmt.Sprintf("/api/servers/%d/icon", sr.id)
		}
		resp.Servers = append(resp.Servers, s)
	}

	friendRows, err := a.db.QueryContext(ctx, `
		SELECT u.id, u.username, u.display_name, u.avatar_url, u.nameplate,
			(SELECT c.id FROM conversations c
			 WHERE c.kind = 'dm' AND ((c.dm_a = ? AND c.dm_b = u.id) OR (c.dm_a = u.id AND c.dm_b = ?))
			 LIMIT 1)
		FROM friendships f
		JOIN users u ON u.id = CASE WHEN f.user_a = ? THEN f.user_b ELSE f.user_a END
		WHERE f.user_a = ? OR f.user_b = ?
		ORDER BY lower(u.username)`, me.ID, me.ID, me.ID, me.ID, me.ID)
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, "could not load friends")
		log.Printf("bootstrap friends: %v", err)
		return
	}
	for friendRows.Next() {
		var f apiFriend
		var dmID sql.NullInt64
		if err := friendRows.Scan(&f.ID, &f.Username, &f.DisplayName, &f.AvatarURL, &f.Nameplate, &dmID); err != nil {
			friendRows.Close()
			jsonErr(w, http.StatusInternalServerError, "could not load friends")
			log.Printf("bootstrap friends scan: %v", err)
			return
		}
		if dmID.Valid {
			v := dmID.Int64
			f.DMConversationID = &v
		}
		resp.Friends = append(resp.Friends, f)
	}
	friendRows.Close()
	if err := friendRows.Err(); err != nil {
		jsonErr(w, http.StatusInternalServerError, "could not load friends")
		log.Printf("bootstrap friends rows: %v", err)
		return
	}

	reqRows, err := a.db.QueryContext(ctx, `
		SELECT fr.id, fr.created_at, u.id, u.username, u.display_name, u.avatar_url, u.nameplate
		FROM friend_requests fr
		JOIN users u ON u.id = fr.from_id
		WHERE fr.to_id = ? AND fr.status = 'pending'
		ORDER BY fr.id DESC`, me.ID)
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, "could not load friend requests")
		log.Printf("bootstrap requests: %v", err)
		return
	}
	for reqRows.Next() {
		var fr apiRequest
		if err := reqRows.Scan(&fr.ID, &fr.CreatedAt, &fr.From.ID, &fr.From.Username, &fr.From.DisplayName, &fr.From.AvatarURL, &fr.From.Nameplate); err != nil {
			reqRows.Close()
			jsonErr(w, http.StatusInternalServerError, "could not load friend requests")
			log.Printf("bootstrap requests scan: %v", err)
			return
		}
		resp.Requests = append(resp.Requests, fr)
	}
	reqRows.Close()
	if err := reqRows.Err(); err != nil {
		jsonErr(w, http.StatusInternalServerError, "could not load friend requests")
		log.Printf("bootstrap requests rows: %v", err)
		return
	}

	dmRows, err := a.db.QueryContext(ctx, `
		SELECT c.id, u.id, u.username, u.display_name, u.avatar_url, u.nameplate,
			COALESCE((SELECT MAX(m.created_at) FROM messages m WHERE m.conversation_id = c.id), 0)
		FROM conversations c
		JOIN users u ON u.id = CASE WHEN c.dm_a = ? THEN c.dm_b ELSE c.dm_a END
		WHERE c.kind = 'dm' AND (c.dm_a = ? OR c.dm_b = ?)
		ORDER BY 7 DESC, c.id DESC`, me.ID, me.ID, me.ID)
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, "could not load direct messages")
		log.Printf("bootstrap dms: %v", err)
		return
	}
	for dmRows.Next() {
		var dm apiDM
		if err := dmRows.Scan(&dm.ConversationID, &dm.User.ID, &dm.User.Username, &dm.User.DisplayName, &dm.User.AvatarURL, &dm.User.Nameplate, &dm.LastAt); err != nil {
			dmRows.Close()
			jsonErr(w, http.StatusInternalServerError, "could not load direct messages")
			log.Printf("bootstrap dms scan: %v", err)
			return
		}
		resp.DMs = append(resp.DMs, dm)
	}
	dmRows.Close()
	if err := dmRows.Err(); err != nil {
		jsonErr(w, http.StatusInternalServerError, "could not load direct messages")
		log.Printf("bootstrap dms rows: %v", err)
		return
	}

	resp.Presence = a.presenceEntries(ctx)
	writeJSON(w, http.StatusOK, resp)
}

func (a *App) userStatus(ctx context.Context, userID int64) string {
	var status string
	if err := a.db.QueryRowContext(ctx, `SELECT status FROM users WHERE id = ?`, userID).Scan(&status); err != nil {
		return "offline"
	}
	switch status {
	case "online", "idle", "dnd", "offline":
		return status
	default:
		return "online"
	}
}

func (a *App) userSettings(ctx context.Context, userID int64) userSettings {
	s := userSettings{TextSize: 14, ThemeA: "#2563eb", ThemeB: "#0b1220"}
	var autoPurge int
	if err := a.db.QueryRowContext(ctx, `
		SELECT text_size, theme_a, theme_b, nameplate, auto_purge FROM users WHERE id = ?`, userID).
		Scan(&s.TextSize, &s.ThemeA, &s.ThemeB, &s.Nameplate, &autoPurge); err != nil {
		return s
	}
	s.AutoPurge = autoPurge != 0
	return s
}

func (a *App) presenceEntries(ctx context.Context) []presenceEntry {
	ids := a.hub.onlineUsers()
	out := make([]presenceEntry, 0, len(ids))
	for _, id := range ids {
		status := a.userStatus(ctx, id)
		if status == "offline" {
			continue
		}
		out = append(out, presenceEntry{UserID: id, Status: status, Mobile: a.hub.hasMobile(id)})
	}
	return out
}

func (a *App) serverChannels(ctx context.Context, serverID int64) []apiChannel {
	out := make([]apiChannel, 0)
	rows, err := a.db.QueryContext(ctx, `
		SELECT c.id, conv.id, c.name, c.topic, c.kind
		FROM channels c
		JOIN conversations conv ON conv.channel_id = c.id AND conv.kind = 'channel'
		WHERE c.server_id = ?
		ORDER BY c.kind, c.position, c.id`, serverID)
	if err != nil {
		log.Printf("server channels: %v", err)
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var c apiChannel
		if err := rows.Scan(&c.ID, &c.ConversationID, &c.Name, &c.Topic, &c.Kind); err != nil {
			log.Printf("server channels scan: %v", err)
			return out
		}
		out = append(out, c)
	}
	return out
}

func (a *App) serverMembers(ctx context.Context, serverID int64) []apiMember {
	out := make([]apiMember, 0)
	rows, err := a.db.QueryContext(ctx, `
		SELECT u.id, u.username, u.display_name, u.avatar_url, u.nameplate, sm.role,
			COALESCE(r.id, 0), COALESCE(r.name, ''), COALESCE(r.color, '')
		FROM server_members sm
		JOIN users u ON u.id = sm.user_id
		LEFT JOIN member_roles mr ON mr.server_id = sm.server_id AND mr.user_id = sm.user_id
		LEFT JOIN server_roles r ON r.id = mr.role_id
		WHERE sm.server_id = ?
		ORDER BY lower(u.username)`, serverID)
	if err != nil {
		log.Printf("server members: %v", err)
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var m apiMember
		if err := rows.Scan(&m.ID, &m.Username, &m.DisplayName, &m.AvatarURL, &m.Nameplate, &m.Role, &m.RoleID, &m.RoleName, &m.RoleColor); err != nil {
			log.Printf("server members scan: %v", err)
			return out
		}
		out = append(out, m)
	}
	return out
}

func (a *App) serverRoles(ctx context.Context, serverID int64) []apiRole {
	out := make([]apiRole, 0)
	rows, err := a.db.QueryContext(ctx, `
		SELECT id, name, color FROM server_roles WHERE server_id = ? ORDER BY position, lower(name), id`, serverID)
	if err != nil {
		log.Printf("server roles: %v", err)
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var r apiRole
		if err := rows.Scan(&r.ID, &r.Name, &r.Color); err != nil {
			log.Printf("server roles scan: %v", err)
			return out
		}
		out = append(out, r)
	}
	return out
}

func (a *App) handleUserSearch(w http.ResponseWriter, r *http.Request, me *apiUser) {
	if !a.searchLimiter.allow(me.ID, 5, 10) {
		jsonErr(w, http.StatusTooManyRequests, "slow down")
		return
	}
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if q == "" || utf8.RuneCountInString(q) > 50 {
		writeJSON(w, http.StatusOK, []apiSearchUser{})
		return
	}
	a.syncForgejoUsers(r.Context(), q, me)
	like := "%" + strings.ToLower(q) + "%"
	rows, err := a.db.QueryContext(r.Context(), `
		SELECT id, username, display_name, avatar_url, nameplate
		FROM users
		WHERE id != ? AND (lower(username) LIKE ? OR lower(display_name) LIKE ?)
		ORDER BY lower(username) LIMIT 20`, me.ID, like, like)
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, "search failed")
		log.Printf("user search: %v", err)
		return
	}
	defer rows.Close()
	out := make([]apiSearchUser, 0)
	for rows.Next() {
		var u apiSearchUser
		if err := rows.Scan(&u.ID, &u.Username, &u.DisplayName, &u.AvatarURL, &u.Nameplate); err != nil {
			jsonErr(w, http.StatusInternalServerError, "search failed")
			return
		}
		u.Status = a.friendStatus(r.Context(), me.ID, u.ID)
		out = append(out, u)
	}
	writeJSON(w, http.StatusOK, out)
}

func (a *App) syncForgejoUsers(ctx context.Context, query string, me *apiUser) {
	if a.cfg.ForgejoToken == "" {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	endpoint := strings.TrimRight(a.cfg.ForgejoURL, "/") + "/api/v1/users/search?limit=20&q=" + url.QueryEscape(query)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return
	}
	req.Header.Set("Authorization", "token "+a.cfg.ForgejoToken)
	req.Header.Set("Accept", "application/json")
	resp, err := (&http.Client{Timeout: 3 * time.Second}).Do(req)
	if err != nil {
		log.Printf("forgejo user search: %v", err)
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		log.Printf("forgejo user search: status %d", resp.StatusCode)
		return
	}
	var payload struct {
		Data []ForgejoUser `json:"data"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&payload); err != nil {
		log.Printf("forgejo user search decode: %v", err)
		return
	}
	now := time.Now().Unix()
	for _, fu := range payload.Data {
		if fu.ID == 0 || fu.Login == "" || strings.EqualFold(fu.Login, me.Username) {
			continue
		}
		display := strings.TrimSpace(fu.FullName)
		if display == "" {
			display = fu.Login
		}
		_, err := a.db.ExecContext(ctx, `
			INSERT INTO users(forgejo_id, username, display_name, avatar_url, created_at)
			VALUES(?, ?, ?, ?, ?)
			ON CONFLICT(forgejo_id) DO UPDATE SET
				display_name = excluded.display_name,
				avatar_url = excluded.avatar_url`,
			fu.ID, fu.Login, display, fu.AvatarURL, now)
		if err != nil {
			log.Printf("sync forgejo user %s: %v", fu.Login, err)
		}
	}
}

func (a *App) friendStatus(ctx context.Context, me, other int64) string {
	if a.isFriend(ctx, me, other) {
		return "friend"
	}
	var id int64
	err := a.db.QueryRowContext(ctx, `SELECT id FROM friend_requests WHERE from_id = ? AND to_id = ? AND status = 'pending'`, other, me).Scan(&id)
	if err == nil {
		return "incoming"
	}
	err = a.db.QueryRowContext(ctx, `SELECT id FROM friend_requests WHERE from_id = ? AND to_id = ? AND status = 'pending'`, me, other).Scan(&id)
	if err == nil {
		return "pending"
	}
	return "none"
}

func (a *App) isFriend(ctx context.Context, x, y int64) bool {
	lo, hi := pair(x, y)
	var one int
	err := a.db.QueryRowContext(ctx, `SELECT 1 FROM friendships WHERE user_a = ? AND user_b = ?`, lo, hi).Scan(&one)
	return err == nil
}

func pair(x, y int64) (int64, int64) {
	if x < y {
		return x, y
	}
	return y, x
}

func (a *App) handleFriendRequest(w http.ResponseWriter, r *http.Request, me *apiUser) {
	if !a.friendLimiter.allow(me.ID, 1, 5) {
		jsonErr(w, http.StatusTooManyRequests, "slow down")
		return
	}
	var in struct {
		Username string `json:"username"`
	}
	if err := readJSON(r, &in); err != nil || strings.TrimSpace(in.Username) == "" {
		jsonErr(w, http.StatusBadRequest, "username is required")
		return
	}
	target, err := a.userByUsername(r.Context(), strings.TrimSpace(in.Username))
	if err != nil {
		jsonErr(w, http.StatusNotFound, "user not found")
		return
	}
	if target.ID == me.ID {
		jsonErr(w, http.StatusBadRequest, "you cannot befriend yourself")
		return
	}
	if a.isFriend(r.Context(), me.ID, target.ID) {
		jsonErr(w, http.StatusConflict, "already friends")
		return
	}

	var reqID int64
	err = a.db.QueryRowContext(r.Context(), `
		SELECT id FROM friend_requests
		WHERE from_id = ? AND to_id = ? AND status = 'pending'`, target.ID, me.ID).Scan(&reqID)
	if err == nil {
		convID, err := a.acceptFriend(r.Context(), reqID, me.ID, target.ID)
		if err != nil {
			jsonErr(w, http.StatusInternalServerError, "could not accept request")
			log.Printf("auto accept friend: %v", err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"status": "accepted", "conversation_id": convID})
		return
	}
	if err != nil && err != sql.ErrNoRows {
		jsonErr(w, http.StatusInternalServerError, "database error")
		log.Printf("friend incoming check: %v", err)
		return
	}

	err = a.db.QueryRowContext(r.Context(), `
		SELECT id FROM friend_requests
		WHERE from_id = ? AND to_id = ? AND status = 'pending'`, me.ID, target.ID).Scan(&reqID)
	if err == nil {
		writeJSON(w, http.StatusOK, map[string]any{"status": "pending"})
		return
	}
	if err != nil && err != sql.ErrNoRows {
		jsonErr(w, http.StatusInternalServerError, "database error")
		log.Printf("friend outgoing check: %v", err)
		return
	}

	now := time.Now().Unix()
	_, err = a.db.ExecContext(r.Context(), `
		INSERT INTO friend_requests(from_id, to_id, status, created_at)
		VALUES(?, ?, 'pending', ?)
		ON CONFLICT(from_id, to_id) DO UPDATE SET status = 'pending', created_at = excluded.created_at`,
		me.ID, target.ID, now)
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, "could not send request")
		log.Printf("friend request insert: %v", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": "pending"})
}

func (a *App) handleFriendAccept(w http.ResponseWriter, r *http.Request, me *apiUser) {
	var in struct {
		ID int64 `json:"id"`
	}
	if err := readJSON(r, &in); err != nil || in.ID <= 0 {
		jsonErr(w, http.StatusBadRequest, "invalid request id")
		return
	}
	var fromID int64
	err := a.db.QueryRowContext(r.Context(), `
		SELECT from_id FROM friend_requests
		WHERE id = ? AND to_id = ? AND status = 'pending'`, in.ID, me.ID).Scan(&fromID)
	if err != nil {
		jsonErr(w, http.StatusNotFound, "request not found")
		return
	}
	convID, err := a.acceptFriend(r.Context(), in.ID, me.ID, fromID)
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, "could not accept request")
		log.Printf("friend accept: %v", err)
		return
	}
	friend, _ := a.userByID(r.Context(), fromID)
	writeJSON(w, http.StatusOK, map[string]any{"conversation_id": convID, "friend": friend})
}

func (a *App) acceptFriend(ctx context.Context, reqID, meID, fromID int64) (int64, error) {
	if _, err := a.db.ExecContext(ctx, `
		DELETE FROM friend_requests
		WHERE id = ? OR (from_id = ? AND to_id = ?) OR (from_id = ? AND to_id = ?)`,
		reqID, meID, fromID, fromID, meID); err != nil {
		return 0, err
	}
	lo, hi := pair(meID, fromID)
	if _, err := a.db.ExecContext(ctx, `
		INSERT OR IGNORE INTO friendships(user_a, user_b, created_at) VALUES(?, ?, ?)`,
		lo, hi, time.Now().Unix()); err != nil {
		return 0, err
	}
	return a.ensureDM(ctx, meID, fromID)
}

func (a *App) handleFriendDecline(w http.ResponseWriter, r *http.Request, me *apiUser) {
	var in struct {
		ID int64 `json:"id"`
	}
	if err := readJSON(r, &in); err != nil || in.ID <= 0 {
		jsonErr(w, http.StatusBadRequest, "invalid request id")
		return
	}
	_, err := a.db.ExecContext(r.Context(), `DELETE FROM friend_requests WHERE id = ? AND to_id = ?`, in.ID, me.ID)
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, "could not decline request")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (a *App) handleFriendRemove(w http.ResponseWriter, r *http.Request, me *apiUser) {
	otherID, err := parseID(r, "userID")
	if err != nil {
		jsonErr(w, http.StatusBadRequest, "invalid user")
		return
	}
	lo, hi := pair(me.ID, otherID)
	if _, err := a.db.ExecContext(r.Context(), `DELETE FROM friendships WHERE user_a = ? AND user_b = ?`, lo, hi); err != nil {
		jsonErr(w, http.StatusInternalServerError, "could not remove friend")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (a *App) handleOpenDM(w http.ResponseWriter, r *http.Request, me *apiUser) {
	otherID, err := parseID(r, "userID")
	if err != nil {
		jsonErr(w, http.StatusBadRequest, "invalid user")
		return
	}
	other, err := a.userByID(r.Context(), otherID)
	if err != nil {
		jsonErr(w, http.StatusNotFound, "user not found")
		return
	}
	if !a.isFriend(r.Context(), me.ID, otherID) {
		jsonErr(w, http.StatusForbidden, "you are not friends")
		return
	}
	convID, err := a.ensureDM(r.Context(), me.ID, otherID)
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, "could not open conversation")
		log.Printf("open dm: %v", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"conversation_id": convID, "user": other})
}

func (a *App) ensureDM(ctx context.Context, x, y int64) (int64, error) {
	lo, hi := pair(x, y)
	var id int64
	err := a.db.QueryRowContext(ctx, `
		SELECT id FROM conversations WHERE kind = 'dm' AND dm_a = ? AND dm_b = ?`, lo, hi).Scan(&id)
	if err == nil {
		return id, nil
	}
	if err != sql.ErrNoRows {
		return 0, err
	}
	res, err := a.db.ExecContext(ctx, `
		INSERT INTO conversations(kind, dm_a, dm_b, created_at) VALUES('dm', ?, ?, ?)`,
		lo, hi, time.Now().Unix())
	if err != nil {

		if e2 := a.db.QueryRowContext(ctx, `
			SELECT id FROM conversations WHERE kind = 'dm' AND dm_a = ? AND dm_b = ?`, lo, hi).Scan(&id); e2 == nil {
			return id, nil
		}
		return 0, err
	}
	return res.LastInsertId()
}

func (a *App) handleCreateServer(w http.ResponseWriter, r *http.Request, me *apiUser) {
	if !a.serverLimiter.allow(me.ID, 0.05, 2) {
		jsonErr(w, http.StatusTooManyRequests, "slow down")
		return
	}
	var in struct {
		Name string `json:"name"`
	}
	if err := readJSON(r, &in); err != nil {
		jsonErr(w, http.StatusBadRequest, "invalid request")
		return
	}
	name := strings.TrimSpace(in.Name)
	if n := utf8.RuneCountInString(name); n < 2 || n > 50 {
		jsonErr(w, http.StatusBadRequest, "server name must be 2-50 characters")
		return
	}
	var code string
	for i := 0; i < 8; i++ {
		code = randomCode(8)
		var exists int
		if err := a.db.QueryRowContext(r.Context(), `SELECT 1 FROM servers WHERE invite_code = ?`, code).Scan(&exists); err == sql.ErrNoRows {
			break
		}
	}
	now := time.Now().Unix()
	tx, err := a.db.BeginTx(r.Context(), nil)
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, "could not create server")
		return
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(r.Context(), `
		INSERT INTO servers(name, owner_id, invite_code, created_at) VALUES(?, ?, ?, ?)`,
		name, me.ID, code, now)
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, "could not create server")
		log.Printf("create server: %v", err)
		return
	}
	serverID, _ := res.LastInsertId()
	if _, err := tx.ExecContext(r.Context(), `
		INSERT INTO server_members(server_id, user_id, role, joined_at) VALUES(?, ?, 'owner', ?)`,
		serverID, me.ID, now); err != nil {
		jsonErr(w, http.StatusInternalServerError, "could not create server")
		return
	}
	chRes, err := tx.ExecContext(r.Context(), `
		INSERT INTO channels(server_id, name, topic, position, created_at) VALUES(?, 'general', 'General chat', 0, ?)`,
		serverID, now)
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, "could not create server")
		return
	}
	channelID, _ := chRes.LastInsertId()
	convRes, err := tx.ExecContext(r.Context(), `
		INSERT INTO conversations(kind, server_id, channel_id, created_at) VALUES('channel', ?, ?, ?)`,
		serverID, channelID, now)
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, "could not create server")
		return
	}
	convID, _ := convRes.LastInsertId()
	if err := tx.Commit(); err != nil {
		jsonErr(w, http.StatusInternalServerError, "could not create server")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"server_id": serverID, "channel_id": channelID, "conversation_id": convID, "invite_code": code,
	})
}

var channelSanitize = regexp.MustCompile(`[^a-z0-9_-]+`)
var dashCollapse = regexp.MustCompile(`-+`)

func normalizeChannelName(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.ReplaceAll(s, " ", "-")
	s = channelSanitize.ReplaceAllString(s, "-")
	s = dashCollapse.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	if len(s) > 40 {
		s = strings.Trim(s[:40], "-")
	}
	if s == "" {
		s = "channel"
	}
	return s
}

func (a *App) handleCreateChannel(w http.ResponseWriter, r *http.Request, me *apiUser) {
	if !a.channelLimiter.allow(me.ID, 0.5, 5) {
		jsonErr(w, http.StatusTooManyRequests, "slow down")
		return
	}
	serverID, err := parseID(r, "serverID")
	if err != nil {
		jsonErr(w, http.StatusBadRequest, "invalid server")
		return
	}
	var role string
	err = a.db.QueryRowContext(r.Context(), `
		SELECT role FROM server_members WHERE server_id = ? AND user_id = ?`, serverID, me.ID).Scan(&role)
	if err != nil {
		jsonErr(w, http.StatusForbidden, "not a member")
		return
	}
	if role != "owner" && role != "admin" {
		jsonErr(w, http.StatusForbidden, "only admins can create channels")
		return
	}
	var in struct {
		Name string `json:"name"`
		Kind string `json:"kind"`
	}
	if err := readJSON(r, &in); err != nil {
		jsonErr(w, http.StatusBadRequest, "invalid request")
		return
	}
	kind := strings.TrimSpace(in.Kind)
	if kind == "" {
		kind = "text"
	}
	if kind != "text" && kind != "voice" {
		jsonErr(w, http.StatusBadRequest, "invalid channel kind")
		return
	}
	name := normalizeChannelName(in.Name)
	var exists int64
	if err := a.db.QueryRowContext(r.Context(), `
		SELECT id FROM channels WHERE server_id = ? AND lower(name) = ?`, serverID, name).Scan(&exists); err == nil {
		jsonErr(w, http.StatusConflict, "a channel with that name already exists")
		return
	}
	now := time.Now().Unix()
	tx, err := a.db.BeginTx(r.Context(), nil)
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, "could not create channel")
		return
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(r.Context(), `
		INSERT INTO channels(server_id, name, topic, position, kind, created_at) VALUES(?, ?, '', 0, ?, ?)`,
		serverID, name, kind, now)
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, "could not create channel")
		return
	}
	channelID, _ := res.LastInsertId()
	convRes, err := tx.ExecContext(r.Context(), `
		INSERT INTO conversations(kind, server_id, channel_id, created_at) VALUES('channel', ?, ?, ?)`,
		serverID, channelID, now)
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, "could not create channel")
		return
	}
	convID, _ := convRes.LastInsertId()
	if err := tx.Commit(); err != nil {
		jsonErr(w, http.StatusInternalServerError, "could not create channel")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"channel_id": channelID, "conversation_id": convID, "name": name, "kind": kind})
}

func (a *App) handleJoinInvite(w http.ResponseWriter, r *http.Request, me *apiUser) {
	code := strings.ToUpper(strings.TrimSpace(r.PathValue("code")))
	if code == "" {
		jsonErr(w, http.StatusBadRequest, "invalid invite")
		return
	}
	var serverID int64
	if err := a.db.QueryRowContext(r.Context(), `SELECT id FROM servers WHERE invite_code = ?`, code).Scan(&serverID); err != nil {
		jsonErr(w, http.StatusNotFound, "invite not found")
		return
	}
	_, err := a.db.ExecContext(r.Context(), `
		INSERT OR IGNORE INTO server_members(server_id, user_id, role, joined_at) VALUES(?, ?, 'member', ?)`,
		serverID, me.ID, time.Now().Unix())
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, "could not join server")
		log.Printf("join invite: %v", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"server_id": serverID})
}

type conversation struct {
	ID        int64
	Kind      string
	ServerID  sql.NullInt64
	ChannelID sql.NullInt64
	DMA       sql.NullInt64
	DMB       sql.NullInt64
}

func (a *App) getConversation(ctx context.Context, id int64) (*conversation, error) {
	var c conversation
	err := a.db.QueryRowContext(ctx, `
		SELECT id, kind, server_id, channel_id, dm_a, dm_b FROM conversations WHERE id = ?`, id).
		Scan(&c.ID, &c.Kind, &c.ServerID, &c.ChannelID, &c.DMA, &c.DMB)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (a *App) canAccessConversation(ctx context.Context, uid, convID int64) (bool, error) {
	c, err := a.getConversation(ctx, convID)
	if err != nil {
		return false, err
	}
	switch c.Kind {
	case "dm":
		return c.DMA.Valid && c.DMB.Valid && (c.DMA.Int64 == uid || c.DMB.Int64 == uid), nil
	case "channel":
		if !c.ServerID.Valid {
			return false, nil
		}
		var one int
		err := a.db.QueryRowContext(ctx, `
			SELECT 1 FROM server_members WHERE server_id = ? AND user_id = ?`, c.ServerID.Int64, uid).Scan(&one)
		return err == nil, nil
	default:
		return false, nil
	}
}

func (a *App) conversationRecipientIDs(ctx context.Context, convID int64) ([]int64, error) {
	c, err := a.getConversation(ctx, convID)
	if err != nil {
		return nil, err
	}
	if c.Kind == "dm" {
		if !c.DMA.Valid || !c.DMB.Valid {
			return nil, nil
		}
		return []int64{c.DMA.Int64, c.DMB.Int64}, nil
	}
	if c.Kind == "channel" && c.ServerID.Valid {
		rows, err := a.db.QueryContext(ctx, `SELECT user_id FROM server_members WHERE server_id = ?`, c.ServerID.Int64)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		out := make([]int64, 0)
		for rows.Next() {
			var id int64
			if err := rows.Scan(&id); err != nil {
				return nil, err
			}
			out = append(out, id)
		}
		return out, nil
	}
	return nil, nil
}

func (a *App) handleGetMessages(w http.ResponseWriter, r *http.Request, me *apiUser) {
	convID, err := parseID(r, "convID")
	if err != nil {
		jsonErr(w, http.StatusBadRequest, "invalid conversation")
		return
	}
	ok, err := a.canAccessConversation(r.Context(), me.ID, convID)
	if err != nil || !ok {
		jsonErr(w, http.StatusForbidden, "no access")
		return
	}
	before := int64(0)
	if v := r.URL.Query().Get("before"); v != "" {
		before, _ = strconv.ParseInt(v, 10, 64)
	}
	limit := 50
	if v := r.URL.Query().Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 && n <= 100 {
			limit = n
		}
	}
	rows, err := a.db.QueryContext(r.Context(), `
		SELECT m.id, m.nonce, m.ciphertext, m.created_at, m.edited_at, m.pinned, m.pinned_at, m.reply_to_id,
			u.id, u.username, u.display_name, u.avatar_url, u.nameplate
		FROM messages m
		JOIN users u ON u.id = m.sender_id
		WHERE m.conversation_id = ? AND (? = 0 OR m.id < ?)
		ORDER BY m.id DESC LIMIT ?`, convID, before, before, limit)
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, "could not load messages")
		log.Printf("get messages: %v", err)
		return
	}
	defer rows.Close()
	out := make([]apiMessage, 0, limit)
	for rows.Next() {
		var m apiMessage
		var nonce, ciphertext []byte
		var replyToID int64
		if err := rows.Scan(&m.ID, &nonce, &ciphertext, &m.CreatedAt, &m.EditedAt, &m.Pinned, &m.PinnedAt, &replyToID,
			&m.Sender.ID, &m.Sender.Username, &m.Sender.DisplayName, &m.Sender.AvatarURL, &m.Sender.Nameplate); err != nil {
			jsonErr(w, http.StatusInternalServerError, "could not load messages")
			return
		}
		m.ConversationID = convID
		content, err := a.decryptMessage(nonce, ciphertext)
		if err != nil {
			log.Printf("decrypt message %d: %v", m.ID, err)
			content = "[message could not be decrypted]"
		}
		m.Content = content
		m.Attachments = a.attachmentsForMessage(r.Context(), m.ID)
		m.Reactions = a.reactionsForMessage(r.Context(), m.ID, me.ID)
		if replyToID > 0 {
			m.ReplyTo = a.replyPreview(r.Context(), replyToID)
		}
		out = append(out, m)
	}
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	writeJSON(w, http.StatusOK, map[string]any{"messages": out})
}

const (
	maxUploadTotal = int64(50 << 20)
	maxUploadFiles = 5
)

func (a *App) attachmentsForMessage(ctx context.Context, messageID int64) []apiAttachment {
	out := make([]apiAttachment, 0)
	rows, err := a.db.QueryContext(ctx, `
		SELECT id, filename, content_type, size FROM attachments WHERE message_id = ? ORDER BY id`, messageID)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var at apiAttachment
		if err := rows.Scan(&at.ID, &at.Filename, &at.ContentType, &at.Size); err != nil {
			return out
		}
		at.URL = fmt.Sprintf("/api/attachments/%d", at.ID)
		out = append(out, at)
	}
	return out
}

func (a *App) attachmentFiles(ctx context.Context, messageID int64) []string {
	rows, err := a.db.QueryContext(ctx, `SELECT stored_name FROM attachments WHERE message_id = ?`, messageID)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err == nil {
			out = append(out, name)
		}
	}
	return out
}

func (a *App) saveAttachment(ctx context.Context, messageID int64, header *multipart.FileHeader) (apiAttachment, error) {
	var at apiAttachment
	if header.Size > maxUploadTotal {
		return at, fmt.Errorf("file too large")
	}
	f, err := header.Open()
	if err != nil {
		return at, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxUploadTotal+1))
	if err != nil {
		return at, err
	}
	if int64(len(data)) > maxUploadTotal {
		return at, fmt.Errorf("file too large")
	}
	contentType := http.DetectContentType(data)
	ext := strings.ToLower(filepath.Ext(header.Filename))
	if len(ext) < 2 || len(ext) > 10 {
		ext = ".bin"
	}
	safeExt := true
	for _, r := range ext[1:] {
		if !((r >= 'a' && r <= 'z') || (r >= '0' && r <= '9')) {
			safeExt = false
		}
	}
	if !safeExt {
		ext = ".bin"
	}
	stored := randomToken(18) + ext
	dir := a.uploadDir()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return at, err
	}
	path := filepath.Join(dir, stored)
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return at, err
	}
	now := time.Now().Unix()
	res, err := a.db.ExecContext(ctx, `
		INSERT INTO attachments(message_id, filename, stored_name, content_type, size, created_at)
		VALUES(?, ?, ?, ?, ?, ?)`,
		messageID, filepath.Base(header.Filename), stored, contentType, len(data), now)
	if err != nil {
		_ = os.Remove(path)
		return at, err
	}
	id, _ := res.LastInsertId()
	return apiAttachment{
		ID:          id,
		Filename:    filepath.Base(header.Filename),
		ContentType: contentType,
		Size:        int64(len(data)),
		URL:         fmt.Sprintf("/api/attachments/%d", id),
	}, nil
}

func (a *App) handleSendMessage(w http.ResponseWriter, r *http.Request, me *apiUser) {
	if !a.msgLimiter.allow(me.ID, 5, 10) {
		jsonErr(w, http.StatusTooManyRequests, "slow down")
		return
	}
	convID, err := parseID(r, "convID")
	if err != nil {
		jsonErr(w, http.StatusBadRequest, "invalid conversation")
		return
	}
	ok, err := a.canAccessConversation(r.Context(), me.ID, convID)
	if err != nil || !ok {
		jsonErr(w, http.StatusForbidden, "no access")
		return
	}
	var content string
	var files []*multipart.FileHeader
	replyToID := int64(0)
	multipartRequest := strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data")
	if multipartRequest {
		r.Body = http.MaxBytesReader(w, r.Body, 55<<20)
		if err := r.ParseMultipartForm(8 << 20); err != nil {
			jsonErr(w, http.StatusBadRequest, "invalid upload")
			return
		}
		content = r.FormValue("content")
		replyToID, _ = strconv.ParseInt(r.FormValue("reply_to_id"), 10, 64)
		files = r.MultipartForm.File["files"]
	} else {
		var in struct {
			Content   string `json:"content"`
			ReplyToID int64  `json:"reply_to_id"`
		}
		if err := readJSON(r, &in); err != nil {
			jsonErr(w, http.StatusBadRequest, "invalid request")
			return
		}
		content = in.Content
		replyToID = in.ReplyToID
	}
	content = strings.TrimSpace(content)
	if utf8.RuneCountInString(content) > 4000 {
		jsonErr(w, http.StatusBadRequest, "message must be 4000 characters or fewer")
		return
	}
	if len(files) > maxUploadFiles {
		jsonErr(w, http.StatusBadRequest, "at most 5 files per message")
		return
	}
	var total int64
	for _, f := range files {
		total += f.Size
	}
	if total > maxUploadTotal {
		jsonErr(w, http.StatusRequestEntityTooLarge, "files must total 50MB or less")
		return
	}
	if content == "" && len(files) == 0 {
		jsonErr(w, http.StatusBadRequest, "message cannot be empty")
		return
	}
	if replyToID > 0 {
		var parentConv int64
		if err := a.db.QueryRowContext(r.Context(), `SELECT conversation_id FROM messages WHERE id = ?`, replyToID).Scan(&parentConv); err != nil || parentConv != convID {
			jsonErr(w, http.StatusBadRequest, "invalid reply target")
			return
		}
	}
	nonce, ciphertext, err := a.encryptMessage(content)
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, "could not encrypt message")
		return
	}
	now := time.Now().Unix()
	res, err := a.db.ExecContext(r.Context(), `
		INSERT INTO messages(conversation_id, sender_id, nonce, ciphertext, created_at, reply_to_id)
		VALUES(?, ?, ?, ?, ?, ?)`, convID, me.ID, nonce, ciphertext, now, replyToID)
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, "could not save message")
		return
	}
	id, _ := res.LastInsertId()
	msg := apiMessage{
		ID:             id,
		ConversationID: convID,
		Sender:         *me,
		Content:        content,
		CreatedAt:      now,
	}
	if replyToID > 0 {
		msg.ReplyTo = a.replyPreview(r.Context(), replyToID)
	}
	for _, header := range files {
		at, err := a.saveAttachment(r.Context(), id, header)
		if err != nil {
			for _, name := range a.attachmentFiles(r.Context(), id) {
				_ = os.Remove(filepath.Join(a.uploadDir(), filepath.Base(name)))
			}
			_, _ = a.db.ExecContext(r.Context(), `DELETE FROM messages WHERE id = ?`, id)
			jsonErr(w, http.StatusInternalServerError, "could not save attachment")
			return
		}
		msg.Attachments = append(msg.Attachments, at)
	}
	recipients, err := a.conversationRecipientIDs(r.Context(), convID)
	if err == nil {
		a.broadcastMessage(convID, msg, recipients)
	} else {
		log.Printf("recipients for message %d: %v", id, err)
	}
	writeJSON(w, http.StatusOK, map[string]any{"message": msg})
}

type messageAccess struct {
	ConversationID int64
	SenderID       int64
	Sender         apiUser
	Content        string
	CreatedAt      int64
	EditedAt       int64
	Pinned         bool
	PinnedAt       int64
	ReplyToID      int64
	ReplyTo        *apiReply
	Attachments    []apiAttachment
	Kind           string
	ServerID       sql.NullInt64
}

func (a *App) loadMessage(ctx context.Context, id int64) (*messageAccess, error) {
	var m messageAccess
	var nonce, ciphertext []byte
	err := a.db.QueryRowContext(ctx, `
		SELECT m.conversation_id, m.sender_id, m.nonce, m.ciphertext, m.created_at, m.edited_at, m.pinned, m.pinned_at, m.reply_to_id,
			u.id, u.username, u.display_name, u.avatar_url, u.nameplate,
			c.kind, c.server_id
		FROM messages m
		JOIN users u ON u.id = m.sender_id
		JOIN conversations c ON c.id = m.conversation_id
		WHERE m.id = ?`, id).
		Scan(&m.ConversationID, &m.SenderID, &nonce, &ciphertext, &m.CreatedAt, &m.EditedAt, &m.Pinned, &m.PinnedAt, &m.ReplyToID,
			&m.Sender.ID, &m.Sender.Username, &m.Sender.DisplayName, &m.Sender.AvatarURL, &m.Sender.Nameplate,
			&m.Kind, &m.ServerID)
	if err != nil {
		return nil, err
	}
	content, err := a.decryptMessage(nonce, ciphertext)
	if err != nil {
		return nil, err
	}
	m.Content = content
	m.Attachments = a.attachmentsForMessage(ctx, id)
	if m.ReplyToID > 0 {
		m.ReplyTo = a.replyPreview(ctx, m.ReplyToID)
	}
	return &m, nil
}

func (a *App) replyPreview(ctx context.Context, messageID int64) *apiReply {
	var r apiReply
	var nonce, ciphertext []byte
	err := a.db.QueryRowContext(ctx, `
		SELECT m.id, m.nonce, m.ciphertext, u.id, u.username, u.display_name, u.avatar_url, u.nameplate,
			(SELECT COUNT(*) FROM attachments x WHERE x.message_id = m.id)
		FROM messages m
		JOIN users u ON u.id = m.sender_id
		WHERE m.id = ?`, messageID).
		Scan(&r.ID, &nonce, &ciphertext, &r.Sender.ID, &r.Sender.Username, &r.Sender.DisplayName, &r.Sender.AvatarURL, &r.Sender.Nameplate, &r.Attachments)
	if err != nil {
		return nil
	}
	content, err := a.decryptMessage(nonce, ciphertext)
	if err != nil {
		content = ""
	}
	if content == "" && r.Attachments > 0 {
		content = "Attachment"
	}
	if utf8.RuneCountInString(content) > 300 {
		content = string([]rune(content)[:300]) + "…"
	}
	r.Content = content
	return &r
}

func (a *App) reactionsForMessage(ctx context.Context, messageID, meID int64) []apiReaction {
	rows, err := a.db.QueryContext(ctx, `
		SELECT emoji, COUNT(*), MAX(CASE WHEN user_id = ? THEN 1 ELSE 0 END)
		FROM reactions
		WHERE message_id = ?
		GROUP BY emoji
		ORDER BY MIN(created_at), emoji`, meID, messageID)
	if err != nil {
		return nil
	}
	defer rows.Close()
	out := make([]apiReaction, 0)
	for rows.Next() {
		var r apiReaction
		var me int
		if err := rows.Scan(&r.Emoji, &r.Count, &me); err == nil {
			r.Me = me != 0
			out = append(out, r)
		}
	}
	return out
}

func (a *App) canModerateServer(ctx context.Context, serverID, userID int64) bool {
	var role string
	err := a.db.QueryRowContext(ctx, `
		SELECT role FROM server_members WHERE server_id = ? AND user_id = ?`, serverID, userID).Scan(&role)
	return err == nil && (role == "owner" || role == "admin")
}

func (a *App) canModerateMessages(ctx context.Context, serverID, userID int64) bool {
	var role string
	err := a.db.QueryRowContext(ctx, `
		SELECT role FROM server_members WHERE server_id = ? AND user_id = ?`, serverID, userID).Scan(&role)
	return err == nil && (role == "owner" || role == "admin" || role == "mod")
}

func (a *App) canModerateMessage(ctx context.Context, meID int64, m *messageAccess) bool {
	if m.SenderID == meID {
		return true
	}
	if m.Kind == "channel" && m.ServerID.Valid {
		return a.canModerateMessages(ctx, m.ServerID.Int64, meID)
	}
	return false
}

func (a *App) handleEditMessage(w http.ResponseWriter, r *http.Request, me *apiUser) {
	msgID, err := parseID(r, "messageID")
	if err != nil {
		jsonErr(w, http.StatusBadRequest, "invalid message")
		return
	}
	var in struct {
		Content string `json:"content"`
	}
	if err := readJSON(r, &in); err != nil {
		jsonErr(w, http.StatusBadRequest, "invalid request")
		return
	}
	content := strings.TrimSpace(in.Content)
	if n := utf8.RuneCountInString(content); n == 0 || n > 4000 {
		jsonErr(w, http.StatusBadRequest, "message must be 1-4000 characters")
		return
	}
	m, err := a.loadMessage(r.Context(), msgID)
	if err != nil {
		jsonErr(w, http.StatusNotFound, "message not found")
		return
	}
	if m.SenderID != me.ID {
		jsonErr(w, http.StatusForbidden, "you can only edit your own messages")
		return
	}
	nonce, ciphertext, err := a.encryptMessage(content)
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, "could not encrypt message")
		return
	}
	now := time.Now().Unix()
	if _, err := a.db.ExecContext(r.Context(), `
		UPDATE messages SET nonce = ?, ciphertext = ?, edited_at = ? WHERE id = ?`,
		nonce, ciphertext, now, msgID); err != nil {
		jsonErr(w, http.StatusInternalServerError, "could not edit message")
		log.Printf("edit message: %v", err)
		return
	}
	msg := apiMessage{
		ID:             msgID,
		ConversationID: m.ConversationID,
		Sender:         m.Sender,
		Content:        content,
		CreatedAt:      m.CreatedAt,
		EditedAt:       now,
		Pinned:         m.Pinned,
		PinnedAt:       m.PinnedAt,
		Attachments:    m.Attachments,
		ReplyTo:        m.ReplyTo,
		Reactions:      a.reactionsForMessage(r.Context(), msgID, me.ID),
	}
	recipients, err := a.conversationRecipientIDs(r.Context(), m.ConversationID)
	if err == nil {
		a.broadcastMessageEdit(m.ConversationID, msg, recipients)
	}
	writeJSON(w, http.StatusOK, map[string]any{"message": msg})
}

func (a *App) handleDeleteMessage(w http.ResponseWriter, r *http.Request, me *apiUser) {
	msgID, err := parseID(r, "messageID")
	if err != nil {
		jsonErr(w, http.StatusBadRequest, "invalid message")
		return
	}
	m, err := a.loadMessage(r.Context(), msgID)
	if err != nil {
		jsonErr(w, http.StatusNotFound, "message not found")
		return
	}
	if !a.canModerateMessage(r.Context(), me.ID, m) {
		jsonErr(w, http.StatusForbidden, "you cannot delete this message")
		return
	}
	files := a.attachmentFiles(r.Context(), msgID)
	if _, err := a.db.ExecContext(r.Context(), `DELETE FROM messages WHERE id = ?`, msgID); err != nil {
		jsonErr(w, http.StatusInternalServerError, "could not delete message")
		return
	}
	for _, name := range files {
		_ = os.Remove(filepath.Join(a.uploadDir(), filepath.Base(name)))
	}
	recipients, err := a.conversationRecipientIDs(r.Context(), m.ConversationID)
	if err == nil {
		a.broadcastMessageDelete(m.ConversationID, msgID, recipients)
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (a *App) handlePinMessage(w http.ResponseWriter, r *http.Request, me *apiUser) {
	msgID, err := parseID(r, "messageID")
	if err != nil {
		jsonErr(w, http.StatusBadRequest, "invalid message")
		return
	}
	var in struct {
		Pinned bool `json:"pinned"`
	}
	if err := readJSON(r, &in); err != nil {
		jsonErr(w, http.StatusBadRequest, "invalid request")
		return
	}
	m, err := a.loadMessage(r.Context(), msgID)
	if err != nil {
		jsonErr(w, http.StatusNotFound, "message not found")
		return
	}
	if m.Kind == "channel" && m.ServerID.Valid {
		if !a.canModerateMessages(r.Context(), m.ServerID.Int64, me.ID) {
			jsonErr(w, http.StatusForbidden, "you cannot pin messages here")
			return
		}
	} else {
		ok, err := a.canAccessConversation(r.Context(), me.ID, m.ConversationID)
		if err != nil || !ok {
			jsonErr(w, http.StatusForbidden, "no access")
			return
		}
	}
	pinnedAt := int64(0)
	if in.Pinned {
		pinnedAt = time.Now().Unix()
	}
	if _, err := a.db.ExecContext(r.Context(), `
		UPDATE messages SET pinned = ?, pinned_at = ? WHERE id = ?`,
		boolInt(in.Pinned), pinnedAt, msgID); err != nil {
		jsonErr(w, http.StatusInternalServerError, "could not update pin")
		return
	}
	recipients, err := a.conversationRecipientIDs(r.Context(), m.ConversationID)
	if err == nil {
		a.broadcastMessagePin(m.ConversationID, msgID, in.Pinned, pinnedAt, recipients)
	}
	writeJSON(w, http.StatusOK, map[string]any{"message_id": msgID, "pinned": in.Pinned, "pinned_at": pinnedAt})
}

func boolInt(v bool) int {
	if v {
		return 1
	}
	return 0
}

func (a *App) handleGetPinned(w http.ResponseWriter, r *http.Request, me *apiUser) {
	convID, err := parseID(r, "convID")
	if err != nil {
		jsonErr(w, http.StatusBadRequest, "invalid conversation")
		return
	}
	ok, err := a.canAccessConversation(r.Context(), me.ID, convID)
	if err != nil || !ok {
		jsonErr(w, http.StatusForbidden, "no access")
		return
	}
	rows, err := a.db.QueryContext(r.Context(), `
		SELECT m.id, m.nonce, m.ciphertext, m.created_at, m.edited_at, m.pinned, m.pinned_at, m.reply_to_id,
			u.id, u.username, u.display_name, u.avatar_url, u.nameplate
		FROM messages m
		JOIN users u ON u.id = m.sender_id
		WHERE m.conversation_id = ? AND m.pinned = 1
		ORDER BY m.pinned_at DESC, m.id DESC LIMIT 50`, convID)
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, "could not load pinned messages")
		return
	}
	defer rows.Close()
	out := make([]apiMessage, 0)
	for rows.Next() {
		var m apiMessage
		var nonce, ciphertext []byte
		var replyToID int64
		if err := rows.Scan(&m.ID, &nonce, &ciphertext, &m.CreatedAt, &m.EditedAt, &m.Pinned, &m.PinnedAt, &replyToID,
			&m.Sender.ID, &m.Sender.Username, &m.Sender.DisplayName, &m.Sender.AvatarURL, &m.Sender.Nameplate); err != nil {
			jsonErr(w, http.StatusInternalServerError, "could not load pinned messages")
			return
		}
		m.ConversationID = convID
		if content, err := a.decryptMessage(nonce, ciphertext); err == nil {
			m.Content = content
		} else {
			m.Content = "[message could not be decrypted]"
		}
		m.Attachments = a.attachmentsForMessage(r.Context(), m.ID)
		m.Reactions = a.reactionsForMessage(r.Context(), m.ID, me.ID)
		if replyToID > 0 {
			m.ReplyTo = a.replyPreview(r.Context(), replyToID)
		}
		out = append(out, m)
	}
	writeJSON(w, http.StatusOK, map[string]any{"messages": out})
}

func (a *App) handleToggleReaction(w http.ResponseWriter, r *http.Request, me *apiUser) {
	msgID, err := parseID(r, "messageID")
	if err != nil {
		jsonErr(w, http.StatusBadRequest, "invalid message")
		return
	}
	var in struct {
		Emoji string `json:"emoji"`
	}
	if err := readJSON(r, &in); err != nil {
		jsonErr(w, http.StatusBadRequest, "invalid request")
		return
	}
	emoji := strings.TrimSpace(in.Emoji)
	if n := utf8.RuneCountInString(emoji); n < 1 || n > 16 || strings.ContainsAny(emoji, " \t\r\n") {
		jsonErr(w, http.StatusBadRequest, "invalid emoji")
		return
	}
	m, err := a.loadMessage(r.Context(), msgID)
	if err != nil {
		jsonErr(w, http.StatusNotFound, "message not found")
		return
	}
	ok, err := a.canAccessConversation(r.Context(), me.ID, m.ConversationID)
	if err != nil || !ok {
		jsonErr(w, http.StatusForbidden, "no access")
		return
	}
	res, err := a.db.ExecContext(r.Context(), `
		DELETE FROM reactions WHERE message_id = ? AND user_id = ? AND emoji = ?`, msgID, me.ID, emoji)
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, "could not update reaction")
		return
	}
	removed, _ := res.RowsAffected()
	added := removed == 0
	if added {
		if _, err := a.db.ExecContext(r.Context(), `
			INSERT OR IGNORE INTO reactions(message_id, user_id, emoji, created_at) VALUES(?, ?, ?, ?)`,
			msgID, me.ID, emoji, time.Now().Unix()); err != nil {
			jsonErr(w, http.StatusInternalServerError, "could not update reaction")
			return
		}
	}
	var count int
	if err := a.db.QueryRowContext(r.Context(), `
		SELECT COUNT(*) FROM reactions WHERE message_id = ? AND emoji = ?`, msgID, emoji).Scan(&count); err != nil {
		jsonErr(w, http.StatusInternalServerError, "could not count reactions")
		return
	}
	recipients, err := a.conversationRecipientIDs(r.Context(), m.ConversationID)
	if err == nil {
		a.broadcastReaction(m.ConversationID, msgID, emoji, me.ID, count, added, recipients)
	}
	writeJSON(w, http.StatusOK, map[string]any{"emoji": emoji, "count": count, "me": added, "added": added})
}

func (a *App) handleGetAttachment(w http.ResponseWriter, r *http.Request, me *apiUser) {
	attachmentID, err := parseID(r, "attachmentID")
	if err != nil {
		http.NotFound(w, r)
		return
	}
	var filename, stored, contentType string
	var convID int64
	err = a.db.QueryRowContext(r.Context(), `
		SELECT a.filename, a.stored_name, a.content_type, m.conversation_id
		FROM attachments a
		JOIN messages m ON m.id = a.message_id
		WHERE a.id = ?`, attachmentID).Scan(&filename, &stored, &contentType, &convID)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	ok, err := a.canAccessConversation(r.Context(), me.ID, convID)
	if err != nil || !ok {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	path := filepath.Join(a.uploadDir(), filepath.Base(stored))
	if _, err := os.Stat(path); err != nil {
		http.NotFound(w, r)
		return
	}
	disposition := "attachment"
	switch contentType {
	case "image/png", "image/jpeg", "image/gif", "image/webp", "image/avif",
		"video/mp4", "video/webm", "audio/mpeg", "audio/ogg", "audio/wav", "audio/webm":
		disposition = "inline"
	}
	w.Header().Set("Content-Type", contentType)
	if v := mime.FormatMediaType(disposition, map[string]string{"filename": filename}); v != "" {
		w.Header().Set("Content-Disposition", v)
	}
	w.Header().Set("Cache-Control", "private, max-age=3600")
	http.ServeFile(w, r, path)
}
