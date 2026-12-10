package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

var emojiNamePattern = regexp.MustCompile(`^[a-zA-Z0-9_]{2,32}$`)

func (a *App) emojiDir() string {
	return filepath.Join(filepath.Dir(a.cfg.DBPath), "emojis")
}

func (a *App) stickerDir() string {
	return filepath.Join(filepath.Dir(a.cfg.DBPath), "stickers")
}

func (a *App) isServerMember(ctx context.Context, serverID, userID int64) bool {
	var one int
	err := a.db.QueryRowContext(ctx, `
		SELECT 1 FROM server_members WHERE server_id = ? AND user_id = ?`, serverID, userID).Scan(&one)
	return err == nil
}

func (a *App) serverMemberIDs(ctx context.Context, serverID int64) []int64 {
	rows, err := a.db.QueryContext(ctx, `SELECT user_id FROM server_members WHERE server_id = ?`, serverID)
	if err != nil {
		return nil
	}
	defer rows.Close()
	out := make([]int64, 0)
	for rows.Next() {
		var id int64
		if rows.Scan(&id) == nil {
			out = append(out, id)
		}
	}
	return out
}

func (a *App) serverEmojis(ctx context.Context, serverID int64) []apiEmoji {
	out := make([]apiEmoji, 0)
	rows, err := a.db.QueryContext(ctx, `
		SELECT id, name FROM server_emojis WHERE server_id = ? ORDER BY lower(name), id`, serverID)
	if err != nil {
		log.Printf("server emojis: %v", err)
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var e apiEmoji
		if rows.Scan(&e.ID, &e.Name) == nil {
			e.URL = fmt.Sprintf("/api/servers/%d/emojis/%d", serverID, e.ID)
			out = append(out, e)
		}
	}
	return out
}

func (a *App) serverStickers(ctx context.Context, serverID int64) []apiSticker {
	out := make([]apiSticker, 0)
	rows, err := a.db.QueryContext(ctx, `
		SELECT id, name, content_type FROM server_stickers WHERE server_id = ? ORDER BY lower(name), id`, serverID)
	if err != nil {
		log.Printf("server stickers: %v", err)
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var s apiSticker
		if rows.Scan(&s.ID, &s.Name, &s.ContentType) == nil {
			s.URL = fmt.Sprintf("/api/servers/%d/stickers/%d", serverID, s.ID)
			out = append(out, s)
		}
	}
	return out
}

func (a *App) handleUploadServerEmoji(w http.ResponseWriter, r *http.Request, me *apiUser) {
	serverID, err := parseID(r, "serverID")
	if err != nil {
		jsonErr(w, http.StatusBadRequest, "invalid server")
		return
	}
	if !a.canModerateServer(r.Context(), serverID, me.ID) {
		jsonErr(w, http.StatusForbidden, "only server admins can manage emojis")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4<<20)
	if err := r.ParseMultipartForm(3 << 20); err != nil {
		jsonErr(w, http.StatusBadRequest, "invalid upload")
		return
	}
	name := strings.TrimSpace(r.FormValue("name"))
	if !emojiNamePattern.MatchString(name) {
		jsonErr(w, http.StatusBadRequest, "emoji name must be 2-32 letters, numbers or _")
		return
	}
	file, _, err := r.FormFile("emoji")
	if err != nil {
		jsonErr(w, http.StatusBadRequest, "emoji file is required")
		return
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, (512<<10)+1))
	if err != nil || len(data) > 512<<10 {
		jsonErr(w, http.StatusRequestEntityTooLarge, "emoji must be 512KB or smaller")
		return
	}
	ext := imageExtension(data)
	if ext == "" {
		jsonErr(w, http.StatusBadRequest, "emoji must be PNG, JPEG, WebP, or GIF")
		return
	}
	dir := a.emojiDir()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		jsonErr(w, http.StatusInternalServerError, "could not save emoji")
		return
	}
	stored := randomToken(12) + ext
	if err := os.WriteFile(filepath.Join(dir, stored), data, 0o600); err != nil {
		jsonErr(w, http.StatusInternalServerError, "could not save emoji")
		return
	}
	res, err := a.db.ExecContext(r.Context(), `
		INSERT INTO server_emojis(server_id, name, stored_name, content_type, created_at)
		VALUES(?, ?, ?, ?, ?)`,
		serverID, name, stored, http.DetectContentType(data), time.Now().Unix())
	if err != nil {
		_ = os.Remove(filepath.Join(dir, stored))
		jsonErr(w, http.StatusConflict, "an emoji with that name already exists")
		return
	}
	id, _ := res.LastInsertId()
	a.broadcastServerMedia(serverID)
	writeJSON(w, http.StatusOK, apiEmoji{ID: id, Name: name, URL: fmt.Sprintf("/api/servers/%d/emojis/%d", serverID, id)})
}

func (a *App) handleUploadServerSticker(w http.ResponseWriter, r *http.Request, me *apiUser) {
	serverID, err := parseID(r, "serverID")
	if err != nil {
		jsonErr(w, http.StatusBadRequest, "invalid server")
		return
	}
	if !a.canModerateServer(r.Context(), serverID, me.ID) {
		jsonErr(w, http.StatusForbidden, "only server admins can manage stickers")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 6<<20)
	if err := r.ParseMultipartForm(5 << 20); err != nil {
		jsonErr(w, http.StatusBadRequest, "invalid upload")
		return
	}
	name := strings.TrimSpace(r.FormValue("name"))
	if n := utf8.RuneCountInString(name); n < 1 || n > 32 {
		jsonErr(w, http.StatusBadRequest, "sticker name must be 1-32 characters")
		return
	}
	file, _, err := r.FormFile("sticker")
	if err != nil {
		jsonErr(w, http.StatusBadRequest, "sticker file is required")
		return
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, (1<<20)+1))
	if err != nil || len(data) > 1<<20 {
		jsonErr(w, http.StatusRequestEntityTooLarge, "sticker must be 1MB or smaller")
		return
	}
	ext := imageExtension(data)
	if ext == "" {
		jsonErr(w, http.StatusBadRequest, "sticker must be PNG, JPEG, WebP, or GIF")
		return
	}
	dir := a.stickerDir()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		jsonErr(w, http.StatusInternalServerError, "could not save sticker")
		return
	}
	stored := randomToken(12) + ext
	contentType := http.DetectContentType(data)
	if err := os.WriteFile(filepath.Join(dir, stored), data, 0o600); err != nil {
		jsonErr(w, http.StatusInternalServerError, "could not save sticker")
		return
	}
	res, err := a.db.ExecContext(r.Context(), `
		INSERT INTO server_stickers(server_id, name, stored_name, content_type, created_at)
		VALUES(?, ?, ?, ?, ?)`,
		serverID, name, stored, contentType, time.Now().Unix())
	if err != nil {
		_ = os.Remove(filepath.Join(dir, stored))
		jsonErr(w, http.StatusConflict, "a sticker with that name already exists")
		return
	}
	id, _ := res.LastInsertId()
	a.broadcastServerMedia(serverID)
	writeJSON(w, http.StatusOK, apiSticker{ID: id, Name: name, ContentType: contentType, URL: fmt.Sprintf("/api/servers/%d/stickers/%d", serverID, id)})
}

func (a *App) handleDeleteServerEmoji(w http.ResponseWriter, r *http.Request, me *apiUser) {
	serverID, err := parseID(r, "serverID")
	if err != nil {
		jsonErr(w, http.StatusBadRequest, "invalid server")
		return
	}
	emojiID, err := parseID(r, "emojiID")
	if err != nil {
		jsonErr(w, http.StatusBadRequest, "invalid emoji")
		return
	}
	if !a.canModerateServer(r.Context(), serverID, me.ID) {
		jsonErr(w, http.StatusForbidden, "only server admins can manage emojis")
		return
	}
	var stored string
	if err := a.db.QueryRowContext(r.Context(), `
		SELECT stored_name FROM server_emojis WHERE id = ? AND server_id = ?`, emojiID, serverID).Scan(&stored); err != nil {
		jsonErr(w, http.StatusNotFound, "emoji not found")
		return
	}
	if _, err := a.db.ExecContext(r.Context(), `DELETE FROM server_emojis WHERE id = ? AND server_id = ?`, emojiID, serverID); err != nil {
		jsonErr(w, http.StatusInternalServerError, "could not delete emoji")
		return
	}
	_ = os.Remove(filepath.Join(a.emojiDir(), filepath.Base(stored)))
	a.broadcastServerMedia(serverID)
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (a *App) handleDeleteServerSticker(w http.ResponseWriter, r *http.Request, me *apiUser) {
	serverID, err := parseID(r, "serverID")
	if err != nil {
		jsonErr(w, http.StatusBadRequest, "invalid server")
		return
	}
	stickerID, err := parseID(r, "stickerID")
	if err != nil {
		jsonErr(w, http.StatusBadRequest, "invalid sticker")
		return
	}
	if !a.canModerateServer(r.Context(), serverID, me.ID) {
		jsonErr(w, http.StatusForbidden, "only server admins can manage stickers")
		return
	}
	var stored string
	if err := a.db.QueryRowContext(r.Context(), `
		SELECT stored_name FROM server_stickers WHERE id = ? AND server_id = ?`, stickerID, serverID).Scan(&stored); err != nil {
		jsonErr(w, http.StatusNotFound, "sticker not found")
		return
	}
	if _, err := a.db.ExecContext(r.Context(), `DELETE FROM server_stickers WHERE id = ? AND server_id = ?`, stickerID, serverID); err != nil {
		jsonErr(w, http.StatusInternalServerError, "could not delete sticker")
		return
	}
	_ = os.Remove(filepath.Join(a.stickerDir(), filepath.Base(stored)))
	a.broadcastServerMedia(serverID)
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (a *App) handleServeServerEmoji(w http.ResponseWriter, r *http.Request, me *apiUser) {
	serverID, err := parseID(r, "serverID")
	if err != nil {
		http.NotFound(w, r)
		return
	}
	emojiID, err := parseID(r, "emojiID")
	if err != nil || !a.isServerMember(r.Context(), serverID, me.ID) {
		http.NotFound(w, r)
		return
	}
	var stored, contentType string
	if err := a.db.QueryRowContext(r.Context(), `
		SELECT stored_name, content_type FROM server_emojis WHERE id = ? AND server_id = ?`, emojiID, serverID).
		Scan(&stored, &contentType); err != nil {
		http.NotFound(w, r)
		return
	}
	path := filepath.Join(a.emojiDir(), filepath.Base(stored))
	if _, err := os.Stat(path); err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	http.ServeFile(w, r, path)
}

func (a *App) handleServeServerSticker(w http.ResponseWriter, r *http.Request, me *apiUser) {
	serverID, err := parseID(r, "serverID")
	if err != nil {
		http.NotFound(w, r)
		return
	}
	stickerID, err := parseID(r, "stickerID")
	if err != nil || !a.isServerMember(r.Context(), serverID, me.ID) {
		http.NotFound(w, r)
		return
	}
	var stored, contentType string
	if err := a.db.QueryRowContext(r.Context(), `
		SELECT stored_name, content_type FROM server_stickers WHERE id = ? AND server_id = ?`, stickerID, serverID).
		Scan(&stored, &contentType); err != nil {
		http.NotFound(w, r)
		return
	}
	path := filepath.Join(a.stickerDir(), filepath.Base(stored))
	if _, err := os.Stat(path); err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	http.ServeFile(w, r, path)
}

func (a *App) broadcastServerMedia(serverID int64) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	payload, err := json.Marshal(map[string]any{
		"type":      "server_media",
		"server_id": serverID,
		"emojis":    a.serverEmojis(ctx, serverID),
		"stickers":  a.serverStickers(ctx, serverID),
	})
	if err != nil {
		return
	}
	a.hub.sendTo(a.serverMemberIDs(ctx, serverID), payload)
}
