package main

import (
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/gorilla/websocket"
	_ "github.com/mattn/go-sqlite3"
	"golang.org/x/oauth2"
)

type Config struct {
	Listen            string `json:"listen"`
	PublicURL         string `json:"public_url"`
	ForgejoURL        string `json:"forgejo_url"`
	ClientID          string `json:"client_id"`
	ClientSecret      string `json:"client_secret"`
	ForgejoToken      string `json:"forgejo_token"`
	ForgejoAdminToken string `json:"forgejo_admin_token"`
	SessionSecret     string `json:"session_secret"`
	EncryptionKey     string `json:"encryption_key"`
	DBPath            string `json:"db_path"`
	StaticDir         string `json:"static_dir"`
	KlipyAPIKey       string `json:"klipy_api_key"`
}

type App struct {
	cfg           Config
	db            *sql.DB
	oauth         *oauth2.Config
	hub           *Hub
	sessionKey    []byte
	encKey        []byte
	secureCookies bool
	upgrader      websocket.Upgrader

	msgLimiter      *rateLimiter
	friendLimiter   *rateLimiter
	serverLimiter   *rateLimiter
	searchLimiter   *rateLimiter
	channelLimiter  *rateLimiter
	loginLimiter    *rateLimiter
	registerLimiter *rateLimiter
	reportLimiter   *rateLimiter

	voiceMu       sync.Mutex
	voiceRooms    map[int64]*voiceRoom
	voiceUserRoom map[int64]int64
}

func main() {
	configPath := flag.String("config", "config.json", "path to config file")
	flag.Parse()

	log.SetFlags(log.LstdFlags | log.Lshortfile)

	cfg, err := loadConfig(*configPath)
	if err != nil {
		log.Fatalf("config: %v", err)
	}
	if err := os.MkdirAll(filepath.Dir(cfg.DBPath), 0o700); err != nil {
		log.Fatalf("create database directory: %v", err)
	}
	db, err := openDB(cfg.DBPath)
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer db.Close()

	sessionKey, err := base64.StdEncoding.DecodeString(cfg.SessionSecret)
	if err != nil || len(sessionKey) < 32 {
		log.Fatalf("session_secret must be base64 of at least 32 bytes")
	}
	encKey, err := base64.StdEncoding.DecodeString(cfg.EncryptionKey)
	if err != nil || len(encKey) != 32 {
		log.Fatalf("encryption_key must be base64 of exactly 32 bytes")
	}

	publicURL := strings.TrimRight(cfg.PublicURL, "/")
	forgejoURL := strings.TrimRight(cfg.ForgejoURL, "/")

	a := &App{
		cfg:             cfg,
		db:              db,
		sessionKey:      sessionKey,
		encKey:          encKey,
		secureCookies:   strings.HasPrefix(publicURL, "https://"),
		msgLimiter:      newRateLimiter(),
		friendLimiter:   newRateLimiter(),
		serverLimiter:   newRateLimiter(),
		searchLimiter:   newRateLimiter(),
		channelLimiter:  newRateLimiter(),
		loginLimiter:    newRateLimiter(),
		registerLimiter: newRateLimiter(),
		reportLimiter:   newRateLimiter(),
		voiceRooms:      make(map[int64]*voiceRoom),
		voiceUserRoom:   make(map[int64]int64),
		upgrader: websocket.Upgrader{
			ReadBufferSize:  4096,
			WriteBufferSize: 4096,
			CheckOrigin: func(r *http.Request) bool {
				origin := r.Header.Get("Origin")
				if origin == "" {
					return true
				}
				u, err := url.Parse(origin)
				if err != nil {
					return false
				}
				return strings.EqualFold(u.Host, r.Host)
			},
		},
	}
	a.oauth = &oauth2.Config{
		ClientID:     cfg.ClientID,
		ClientSecret: cfg.ClientSecret,
		RedirectURL:  publicURL + "/auth/callback",
		Endpoint: oauth2.Endpoint{
			AuthURL:   forgejoURL + "/login/oauth/authorize",
			TokenURL:  forgejoURL + "/login/oauth/access_token",
			AuthStyle: oauth2.AuthStyleInParams,
		},
		Scopes: []string{"read:user"},
	}
	a.hub = newHub()
	a.startJanitor()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		fmt.Fprintln(w, "ok")
	})
	mux.HandleFunc("GET /auth/login", a.handleAuthLogin)
	mux.HandleFunc("GET /auth/callback", a.handleAuthCallback)
	mux.HandleFunc("GET /auth/logout", a.handleLogout)
	mux.HandleFunc("POST /auth/logout", a.handleLogout)
	mux.HandleFunc("POST /api/login", a.handleLocalLogin)
	mux.HandleFunc("POST /api/register", a.handleRegister)
	mux.HandleFunc("GET /api/bootstrap", a.auth(a.handleBootstrap))
	mux.HandleFunc("GET /api/me", a.auth(a.handleMe))
	mux.HandleFunc("PATCH /api/me", a.auth(a.handlePatchMe))
	mux.HandleFunc("GET /api/me/settings", a.auth(a.handleGetSettings))
	mux.HandleFunc("POST /api/me/avatar", a.auth(a.handleUploadMyAvatar))
	mux.HandleFunc("DELETE /api/me/avatar", a.auth(a.handleDeleteMyAvatar))
	mux.HandleFunc("POST /api/me/banner", a.auth(a.handleUploadMyBanner))
	mux.HandleFunc("DELETE /api/me/banner", a.auth(a.handleDeleteMyBanner))
	mux.HandleFunc("GET /api/users/search", a.auth(a.handleUserSearch))
	mux.HandleFunc("GET /api/users/{userID}", a.auth(a.handleGetProfile))
	mux.HandleFunc("GET /api/users/{userID}/avatar", a.auth(a.handleGetUserAvatar))
	mux.HandleFunc("GET /api/users/{userID}/banner", a.auth(a.handleGetUserBanner))
	mux.HandleFunc("POST /api/friends/request", a.auth(a.handleFriendRequest))
	mux.HandleFunc("POST /api/friends/accept", a.auth(a.handleFriendAccept))
	mux.HandleFunc("POST /api/friends/decline", a.auth(a.handleFriendDecline))
	mux.HandleFunc("DELETE /api/friends/{userID}", a.auth(a.handleFriendRemove))
	mux.HandleFunc("POST /api/dm/{userID}", a.auth(a.handleOpenDM))
	mux.HandleFunc("POST /api/servers", a.auth(a.handleCreateServer))
	mux.HandleFunc("POST /api/servers/{serverID}/channels", a.auth(a.handleCreateChannel))
	mux.HandleFunc("POST /api/servers/{serverID}/roles", a.auth(a.handleCreateRole))
	mux.HandleFunc("DELETE /api/servers/{serverID}/roles/{roleID}", a.auth(a.handleDeleteRole))
	mux.HandleFunc("POST /api/servers/{serverID}/members/{userID}/role", a.auth(a.handleAssignRole))
	mux.HandleFunc("POST /api/servers/{serverID}/members/{userID}/system-role", a.auth(a.handleAssignSystemRole))
	mux.HandleFunc("POST /api/servers/{serverID}/icon", a.auth(a.handleUploadServerIcon))
	mux.HandleFunc("DELETE /api/servers/{serverID}/icon", a.auth(a.handleDeleteServerIcon))
	mux.HandleFunc("GET /api/servers/{serverID}/icon", a.auth(a.handleGetServerIcon))
	mux.HandleFunc("POST /api/servers/{serverID}/emojis", a.auth(a.handleUploadServerEmoji))
	mux.HandleFunc("DELETE /api/servers/{serverID}/emojis/{emojiID}", a.auth(a.handleDeleteServerEmoji))
	mux.HandleFunc("GET /api/servers/{serverID}/emojis/{emojiID}", a.auth(a.handleServeServerEmoji))
	mux.HandleFunc("POST /api/servers/{serverID}/stickers", a.auth(a.handleUploadServerSticker))
	mux.HandleFunc("DELETE /api/servers/{serverID}/stickers/{stickerID}", a.auth(a.handleDeleteServerSticker))
	mux.HandleFunc("GET /api/servers/{serverID}/stickers/{stickerID}", a.auth(a.handleServeServerSticker))
	mux.HandleFunc("POST /api/reports", a.auth(a.handleCreateReport))
	mux.HandleFunc("GET /api/reports", a.auth(a.handleListReports))
	mux.HandleFunc("POST /api/reports/{reportID}/resolve", a.auth(a.handleResolveReport))
	mux.HandleFunc("GET /api/users", a.auth(a.handleDirectoryUsers))
	mux.HandleFunc("POST /api/users/{userID}/moderate", a.auth(a.handleModerateUser))
	mux.HandleFunc("POST /api/users/{userID}/platform-role", a.auth(a.handleSetPlatformRole))
	mux.HandleFunc("GET /api/users/{userID}/moderation", a.auth(a.handleModerationHistory))
	mux.HandleFunc("GET /api/klipy/search", a.auth(a.handleKlipySearch))
	mux.HandleFunc("GET /api/klipy/media", a.auth(a.handleKlipyMedia))
	mux.HandleFunc("POST /api/invites/{code}", a.auth(a.handleJoinInvite))
	mux.HandleFunc("GET /api/conversations/{convID}/messages", a.auth(a.handleGetMessages))
	mux.HandleFunc("POST /api/conversations/{convID}/messages", a.auth(a.handleSendMessage))
	mux.HandleFunc("PATCH /api/messages/{messageID}", a.auth(a.handleEditMessage))
	mux.HandleFunc("DELETE /api/messages/{messageID}", a.auth(a.handleDeleteMessage))
	mux.HandleFunc("POST /api/messages/{messageID}/pin", a.auth(a.handlePinMessage))
	mux.HandleFunc("POST /api/messages/{messageID}/reactions", a.auth(a.handleToggleReaction))
	mux.HandleFunc("GET /api/conversations/{convID}/pinned", a.auth(a.handleGetPinned))
	mux.HandleFunc("GET /api/attachments/{attachmentID}", a.auth(a.handleGetAttachment))
	mux.HandleFunc("GET /ws", a.handleWS)

	staticDir := cfg.StaticDir
	fs := http.FileServer(http.Dir(staticDir))
	mux.Handle("/static/", http.StripPrefix("/static/", staticCache(fs)))
	mux.HandleFunc("/favicon.svg", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, filepath.Join(staticDir, "favicon.svg"))
	})
	mux.HandleFunc("/", a.handleIndex)

	srv := &http.Server{
		Addr:              cfg.Listen,
		Handler:           securityHeaders(mux),
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	go func() {
		log.Printf("chat listening on %s (public %s)", cfg.Listen, publicURL)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("serve: %v", err)
		}
	}()

	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGINT, syscall.SIGTERM)
	<-ch
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
	log.Println("chat stopped")
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "same-origin")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Content-Security-Policy",
			"default-src 'self'; img-src 'self' https://git.adachip.dev data:; style-src 'self' 'unsafe-inline'; "+
				"script-src 'self'; connect-src 'self' ws: wss:; frame-ancestors 'none'; base-uri 'none'; "+
				"form-action 'self' https://git.adachip.dev")
		next.ServeHTTP(w, r)
	})
}

func staticCache(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache")
		next.ServeHTTP(w, r)
	})
}

func (a *App) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Cache-Control", "no-cache")
	http.ServeFile(w, r, filepath.Join(a.cfg.StaticDir, "index.html"))
}

func loadConfig(path string) (Config, error) {
	var cfg Config
	b, err := os.ReadFile(path)
	if err != nil {
		return cfg, err
	}
	if err := json.Unmarshal(b, &cfg); err != nil {
		return cfg, err
	}
	if cfg.Listen == "" {
		cfg.Listen = "127.0.0.1:3002"
	}
	if cfg.DBPath == "" {
		cfg.DBPath = "data/chat.db"
	}
	if cfg.StaticDir == "" {
		cfg.StaticDir = "static"
	}
	cfg.PublicURL = strings.TrimRight(cfg.PublicURL, "/")
	cfg.ForgejoURL = strings.TrimRight(cfg.ForgejoURL, "/")
	if cfg.PublicURL == "" || cfg.ForgejoURL == "" {
		return cfg, fmt.Errorf("public_url and forgejo_url are required")
	}
	if cfg.ClientID == "" || cfg.ClientSecret == "" {
		return cfg, fmt.Errorf("client_id and client_secret are required")
	}
	return cfg, nil
}
