package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	"golang.org/x/oauth2"
)

const (
	sessionCookieName = "chat_session"
	oauthStateCookie  = "chat_oauth_state"
	sessionDuration   = 30 * 24 * time.Hour
)

type ForgejoUser struct {
	ID        int64  `json:"id"`
	Login     string `json:"login"`
	FullName  string `json:"full_name"`
	AvatarURL string `json:"avatar_url"`
	Email     string `json:"email"`
}

type authedHandler func(http.ResponseWriter, *http.Request, *apiUser)

func (a *App) handleAuthLogin(w http.ResponseWriter, r *http.Request) {
	state := randomToken(32)
	http.SetCookie(w, &http.Cookie{
		Name:     oauthStateCookie,
		Value:    state,
		Path:     "/",
		HttpOnly: true,
		Secure:   a.secureCookies,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   600,
	})
	http.Redirect(w, r, a.oauth.AuthCodeURL(state), http.StatusFound)
}

func (a *App) handleAuthCallback(w http.ResponseWriter, r *http.Request) {
	if e := r.URL.Query().Get("error"); e != "" {
		http.Error(w, "Forgejo authorization failed: "+e, http.StatusBadRequest)
		return
	}
	stateCookie, err := r.Cookie(oauthStateCookie)
	if err != nil || stateCookie.Value == "" || r.URL.Query().Get("state") != stateCookie.Value {
		http.Error(w, "invalid OAuth state", http.StatusBadRequest)
		return
	}
	code := r.URL.Query().Get("code")
	if code == "" {
		http.Error(w, "missing OAuth code", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 25*time.Second)
	defer cancel()
	ctx = context.WithValue(ctx, oauth2.HTTPClient, &http.Client{Timeout: 20 * time.Second})

	token, err := a.oauth.Exchange(ctx, code)
	if err != nil {
		log.Printf("oauth exchange: %v", err)
		http.Error(w, "could not exchange OAuth code", http.StatusBadGateway)
		return
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, a.cfg.ForgejoURL+"/api/v1/user", nil)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	req.Header.Set("Authorization", "token "+token.AccessToken)
	req.Header.Set("Accept", "application/json")
	resp, err := (&http.Client{Timeout: 20 * time.Second}).Do(req)
	if err != nil {
		log.Printf("fetch forgejo user: %v", err)
		http.Error(w, "could not load Forgejo profile", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		log.Printf("fetch forgejo user: status %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
		http.Error(w, "could not load Forgejo profile", http.StatusBadGateway)
		return
	}
	var fu ForgejoUser
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&fu); err != nil {
		http.Error(w, "invalid Forgejo profile", http.StatusBadGateway)
		return
	}
	if fu.ID == 0 || fu.Login == "" {
		http.Error(w, "invalid Forgejo profile", http.StatusBadGateway)
		return
	}

	u, err := a.upsertUser(ctx, fu)
	if err != nil {
		log.Printf("upsert user: %v", err)
		http.Error(w, "could not create local account", http.StatusInternalServerError)
		return
	}

	exp := time.Now().Add(sessionDuration).Unix()
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    signSession(a.sessionKey, u.ID, exp),
		Path:     "/",
		HttpOnly: true,
		Secure:   a.secureCookies,
		SameSite: http.SameSiteLaxMode,
		Expires:  time.Unix(exp, 0),
		MaxAge:   int(sessionDuration.Seconds()),
	})
	http.SetCookie(w, &http.Cookie{
		Name:     oauthStateCookie,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   a.secureCookies,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})
	http.Redirect(w, r, "/", http.StatusFound)
}

func (a *App) handleLogout(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   a.secureCookies,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})
	http.Redirect(w, r, "/", http.StatusFound)
}

func (a *App) currentUser(r *http.Request) (*apiUser, error) {
	c, err := r.Cookie(sessionCookieName)
	if err != nil || c.Value == "" {
		return nil, fmt.Errorf("no session")
	}
	uid, ok := verifySession(a.sessionKey, c.Value)
	if !ok {
		return nil, fmt.Errorf("bad session")
	}
	return a.userByID(r.Context(), uid)
}

func (a *App) auth(next authedHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !csrfOK(r) {
			jsonErr(w, http.StatusForbidden, "forbidden")
			return
		}
		u, err := a.currentUser(r)
		if err != nil {
			jsonErr(w, http.StatusUnauthorized, "unauthorized")
			return
		}
		next(w, r, u)
	}
}

func csrfOK(r *http.Request) bool {
	switch r.Method {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return true
	}
	if r.Header.Get("X-Chat-CSRF") != "1" {
		return false
	}
	if origin := r.Header.Get("Origin"); origin != "" {
		u, err := url.Parse(origin)
		if err != nil || !strings.EqualFold(u.Host, r.Host) {
			return false
		}
	}
	return true
}

func (a *App) upsertUser(ctx context.Context, fu ForgejoUser) (*apiUser, error) {
	display := strings.TrimSpace(fu.FullName)
	if display == "" {
		display = fu.Login
	}
	username := fu.Login

	var existingID int64
	err := a.db.QueryRowContext(ctx, `SELECT id FROM users WHERE username = ? COLLATE NOCASE`, username).Scan(&existingID)
	if err == nil {
		var existingForgejo int64
		if err := a.db.QueryRowContext(ctx, `SELECT forgejo_id FROM users WHERE id = ?`, existingID).Scan(&existingForgejo); err != nil {
			return nil, err
		}
		if existingForgejo != fu.ID {
			username = fmt.Sprintf("%s_%d", username, fu.ID)
		}
	} else if err != sql.ErrNoRows {
		return nil, err
	}

	now := time.Now().Unix()
	_, err = a.db.ExecContext(ctx, `
		INSERT INTO users(forgejo_id, username, display_name, avatar_url, forgejo_avatar_url, created_at)
		VALUES(?, ?, ?, ?, ?, ?)
		ON CONFLICT(forgejo_id) DO UPDATE SET
			username = excluded.username,
			display_name = excluded.display_name,
			forgejo_avatar_url = excluded.forgejo_avatar_url,
			avatar_url = CASE WHEN users.custom_avatar <> '' THEN users.avatar_url ELSE excluded.avatar_url END`,
		fu.ID, username, display, fu.AvatarURL, fu.AvatarURL, now)
	if err != nil {
		return nil, err
	}
	return a.userByForgejoID(ctx, fu.ID)
}

func (a *App) userByID(ctx context.Context, id int64) (*apiUser, error) {
	var u apiUser
	err := a.db.QueryRowContext(ctx, `SELECT id, username, display_name, avatar_url, nameplate FROM users WHERE id = ?`, id).
		Scan(&u.ID, &u.Username, &u.DisplayName, &u.AvatarURL, &u.Nameplate)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (a *App) userByForgejoID(ctx context.Context, id int64) (*apiUser, error) {
	var u apiUser
	err := a.db.QueryRowContext(ctx, `SELECT id, username, display_name, avatar_url, nameplate FROM users WHERE forgejo_id = ?`, id).
		Scan(&u.ID, &u.Username, &u.DisplayName, &u.AvatarURL, &u.Nameplate)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (a *App) userByUsername(ctx context.Context, username string) (*apiUser, error) {
	var u apiUser
	err := a.db.QueryRowContext(ctx, `SELECT id, username, display_name, avatar_url, nameplate FROM users WHERE username = ? COLLATE NOCASE`, username).
		Scan(&u.ID, &u.Username, &u.DisplayName, &u.AvatarURL, &u.Nameplate)
	if err != nil {
		return nil, err
	}
	return &u, nil
}
