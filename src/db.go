package main

import (
	"database/sql"
	"fmt"
	"strings"
)

func openDB(path string) (*sql.DB, error) {
	dsn := "file:" + path + "?_busy_timeout=5000&_journal_mode=WAL&_foreign_keys=on"
	db, err := sql.Open("sqlite3", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(8)
	db.SetMaxIdleConns(8)
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}
	if err := initSchema(db); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

func initSchema(db *sql.DB) error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			forgejo_id INTEGER NOT NULL UNIQUE,
			username TEXT NOT NULL UNIQUE COLLATE NOCASE,
			display_name TEXT NOT NULL DEFAULT '',
			avatar_url TEXT NOT NULL DEFAULT '',
			forgejo_avatar_url TEXT NOT NULL DEFAULT '',
			custom_avatar TEXT NOT NULL DEFAULT '',
			custom_banner TEXT NOT NULL DEFAULT '',
			bio TEXT NOT NULL DEFAULT '',
			banner TEXT NOT NULL DEFAULT '',
			pronouns TEXT NOT NULL DEFAULT '',
			password_hash TEXT NOT NULL DEFAULT '',
			auth_source TEXT NOT NULL DEFAULT 'forgejo',
			platform_role TEXT NOT NULL DEFAULT 'user',
			moderation_kind TEXT NOT NULL DEFAULT '',
			moderation_reason TEXT NOT NULL DEFAULT '',
			moderation_until INTEGER NOT NULL DEFAULT 0,
			moderation_permanent INTEGER NOT NULL DEFAULT 0,
			status TEXT NOT NULL DEFAULT 'online',
			text_size INTEGER NOT NULL DEFAULT 14,
			theme_a TEXT NOT NULL DEFAULT '#2563eb',
			theme_b TEXT NOT NULL DEFAULT '#0b1220',
			nameplate TEXT NOT NULL DEFAULT '',
			auto_purge INTEGER NOT NULL DEFAULT 0,
			created_at INTEGER NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS friend_requests (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			from_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			to_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			status TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending','accepted','declined')),
			created_at INTEGER NOT NULL,
			UNIQUE(from_id, to_id)
		)`,
		`CREATE TABLE IF NOT EXISTS friendships (
			user_a INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			user_b INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			created_at INTEGER NOT NULL,
			PRIMARY KEY (user_a, user_b)
		)`,
		`CREATE TABLE IF NOT EXISTS servers (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			owner_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			invite_code TEXT NOT NULL UNIQUE,
			icon TEXT NOT NULL DEFAULT '',
			created_at INTEGER NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS server_members (
			server_id INTEGER NOT NULL REFERENCES servers(id) ON DELETE CASCADE,
			user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			role TEXT NOT NULL DEFAULT 'member' CHECK (role IN ('owner','admin','mod','member')),
			joined_at INTEGER NOT NULL,
			PRIMARY KEY (server_id, user_id)
		)`,
		`CREATE TABLE IF NOT EXISTS channels (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			server_id INTEGER NOT NULL REFERENCES servers(id) ON DELETE CASCADE,
			name TEXT NOT NULL,
			topic TEXT NOT NULL DEFAULT '',
			position INTEGER NOT NULL DEFAULT 0,
			kind TEXT NOT NULL DEFAULT 'text',
			created_at INTEGER NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS conversations (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			kind TEXT NOT NULL CHECK (kind IN ('dm','channel')),
			server_id INTEGER REFERENCES servers(id) ON DELETE CASCADE,
			channel_id INTEGER REFERENCES channels(id) ON DELETE CASCADE,
			dm_a INTEGER REFERENCES users(id) ON DELETE CASCADE,
			dm_b INTEGER REFERENCES users(id) ON DELETE CASCADE,
			created_at INTEGER NOT NULL,
			UNIQUE(server_id, channel_id),
			UNIQUE(dm_a, dm_b)
		)`,
		`CREATE TABLE IF NOT EXISTS messages (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			conversation_id INTEGER NOT NULL REFERENCES conversations(id) ON DELETE CASCADE,
			sender_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			nonce BLOB NOT NULL,
			ciphertext BLOB NOT NULL,
			created_at INTEGER NOT NULL,
			edited_at INTEGER NOT NULL DEFAULT 0,
			pinned INTEGER NOT NULL DEFAULT 0,
			pinned_at INTEGER NOT NULL DEFAULT 0,
			reply_to_id INTEGER NOT NULL DEFAULT 0
		)`,
		`CREATE TABLE IF NOT EXISTS reactions (
			message_id INTEGER NOT NULL REFERENCES messages(id) ON DELETE CASCADE,
			user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			emoji TEXT NOT NULL,
			created_at INTEGER NOT NULL,
			PRIMARY KEY (message_id, user_id, emoji)
		)`,
		`CREATE INDEX IF NOT EXISTS idx_reactions_message ON reactions(message_id)`,
		`CREATE TABLE IF NOT EXISTS attachments (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			message_id INTEGER NOT NULL REFERENCES messages(id) ON DELETE CASCADE,
			filename TEXT NOT NULL,
			stored_name TEXT NOT NULL,
			content_type TEXT NOT NULL,
			size INTEGER NOT NULL,
			created_at INTEGER NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS idx_attachments_message ON attachments(message_id)`,
		`CREATE INDEX IF NOT EXISTS idx_attachments_created ON attachments(created_at)`,
		`CREATE TABLE IF NOT EXISTS server_roles (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			server_id INTEGER NOT NULL REFERENCES servers(id) ON DELETE CASCADE,
			name TEXT NOT NULL COLLATE NOCASE,
			color TEXT NOT NULL DEFAULT '#8d99ad',
			position INTEGER NOT NULL DEFAULT 0,
			created_at INTEGER NOT NULL,
			UNIQUE(server_id, name)
		)`,
		`CREATE TABLE IF NOT EXISTS member_roles (
			server_id INTEGER NOT NULL REFERENCES servers(id) ON DELETE CASCADE,
			user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			role_id INTEGER NOT NULL REFERENCES server_roles(id) ON DELETE CASCADE,
			PRIMARY KEY (server_id, user_id)
		)`,
		`CREATE TABLE IF NOT EXISTS server_emojis (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			server_id INTEGER NOT NULL REFERENCES servers(id) ON DELETE CASCADE,
			name TEXT NOT NULL COLLATE NOCASE,
			stored_name TEXT NOT NULL,
			content_type TEXT NOT NULL,
			created_at INTEGER NOT NULL,
			UNIQUE(server_id, name)
		)`,
		`CREATE TABLE IF NOT EXISTS server_stickers (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			server_id INTEGER NOT NULL REFERENCES servers(id) ON DELETE CASCADE,
			name TEXT NOT NULL COLLATE NOCASE,
			stored_name TEXT NOT NULL,
			content_type TEXT NOT NULL,
			created_at INTEGER NOT NULL,
			UNIQUE(server_id, name)
		)`,
		`CREATE TABLE IF NOT EXISTS reports (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			reporter_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			target_user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			message_id INTEGER NOT NULL DEFAULT 0,
			conversation_id INTEGER NOT NULL DEFAULT 0,
			reason TEXT NOT NULL DEFAULT '',
			status TEXT NOT NULL DEFAULT 'open',
			handled_by INTEGER NOT NULL DEFAULT 0,
			handled_at INTEGER NOT NULL DEFAULT 0,
			created_at INTEGER NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS idx_reports_status ON reports(status, created_at)`,
		`CREATE TABLE IF NOT EXISTS moderation_actions (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			target_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			moderator_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			action TEXT NOT NULL,
			reason TEXT NOT NULL DEFAULT '',
			duration_seconds INTEGER NOT NULL DEFAULT 0,
			until INTEGER NOT NULL DEFAULT 0,
			created_at INTEGER NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS idx_moderation_target ON moderation_actions(target_id, id)`,
		`CREATE INDEX IF NOT EXISTS idx_messages_conversation ON messages(conversation_id, id)`,
		`CREATE INDEX IF NOT EXISTS idx_friend_requests_to ON friend_requests(to_id, status)`,
		`CREATE INDEX IF NOT EXISTS idx_member_roles_role ON member_roles(role_id)`,
	}
	for _, s := range stmts {
		if _, err := db.Exec(s); err != nil {
			return fmt.Errorf("schema: %w", err)
		}
	}
	for _, col := range []struct {
		table, name, ddl string
	}{
		{"users", "bio", "bio TEXT NOT NULL DEFAULT ''"},
		{"users", "banner", "banner TEXT NOT NULL DEFAULT ''"},
		{"users", "status", "status TEXT NOT NULL DEFAULT 'online'"},
		{"users", "forgejo_avatar_url", "forgejo_avatar_url TEXT NOT NULL DEFAULT ''"},
		{"users", "custom_avatar", "custom_avatar TEXT NOT NULL DEFAULT ''"},
		{"users", "custom_banner", "custom_banner TEXT NOT NULL DEFAULT ''"},
		{"users", "text_size", "text_size INTEGER NOT NULL DEFAULT 14"},
		{"users", "theme_a", "theme_a TEXT NOT NULL DEFAULT '#2563eb'"},
		{"users", "theme_b", "theme_b TEXT NOT NULL DEFAULT '#0b1220'"},
		{"users", "nameplate", "nameplate TEXT NOT NULL DEFAULT ''"},
		{"users", "auto_purge", "auto_purge INTEGER NOT NULL DEFAULT 0"},
		{"users", "pronouns", "pronouns TEXT NOT NULL DEFAULT ''"},
		{"users", "password_hash", "password_hash TEXT NOT NULL DEFAULT ''"},
		{"users", "auth_source", "auth_source TEXT NOT NULL DEFAULT 'forgejo'"},
		{"users", "platform_role", "platform_role TEXT NOT NULL DEFAULT 'user'"},
		{"users", "moderation_kind", "moderation_kind TEXT NOT NULL DEFAULT ''"},
		{"users", "moderation_reason", "moderation_reason TEXT NOT NULL DEFAULT ''"},
		{"users", "moderation_until", "moderation_until INTEGER NOT NULL DEFAULT 0"},
		{"users", "moderation_permanent", "moderation_permanent INTEGER NOT NULL DEFAULT 0"},
		{"servers", "icon", "icon TEXT NOT NULL DEFAULT ''"},
		{"channels", "kind", "kind TEXT NOT NULL DEFAULT 'text'"},
		{"messages", "edited_at", "edited_at INTEGER NOT NULL DEFAULT 0"},
		{"messages", "pinned", "pinned INTEGER NOT NULL DEFAULT 0"},
		{"messages", "pinned_at", "pinned_at INTEGER NOT NULL DEFAULT 0"},
		{"messages", "reply_to_id", "reply_to_id INTEGER NOT NULL DEFAULT 0"},
	} {
		if err := ensureColumn(db, col.table, col.name, col.ddl); err != nil {
			return err
		}
	}
	if _, err := db.Exec(`UPDATE users SET forgejo_avatar_url = avatar_url WHERE forgejo_avatar_url = ''`); err != nil {
		return fmt.Errorf("backfill avatar: %w", err)
	}
	if err := migrateServerMemberModRole(db); err != nil {
		return err
	}
	if err := ensurePlatformOwner(db); err != nil {
		return err
	}
	return nil
}

func ensurePlatformOwner(db *sql.DB) error {
	var owners int
	if err := db.QueryRow(`SELECT COUNT(*) FROM users WHERE platform_role = 'owner'`).Scan(&owners); err != nil {
		return err
	}
	if owners > 0 {
		return nil
	}
	res, err := db.Exec(`UPDATE users SET platform_role = 'owner' WHERE id = (SELECT id FROM users WHERE lower(username) = 'adachi' ORDER BY id LIMIT 1)`)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n > 0 {
		return nil
	}
	_, err = db.Exec(`UPDATE users SET platform_role = 'owner' WHERE id = (SELECT id FROM users ORDER BY id LIMIT 1)`)
	return err
}

func migrateServerMemberModRole(db *sql.DB) error {
	var schema string
	if err := db.QueryRow(`SELECT sql FROM sqlite_master WHERE type = 'table' AND name = 'server_members'`).Scan(&schema); err != nil {
		return err
	}
	if strings.Contains(schema, "'mod'") {
		return nil
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	stmts := []string{
		`CREATE TABLE server_members_new (
			server_id INTEGER NOT NULL REFERENCES servers(id) ON DELETE CASCADE,
			user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			role TEXT NOT NULL DEFAULT 'member' CHECK (role IN ('owner','admin','mod','member')),
			joined_at INTEGER NOT NULL,
			PRIMARY KEY (server_id, user_id)
		)`,
		`INSERT INTO server_members_new(server_id, user_id, role, joined_at)
		 SELECT server_id, user_id, role, joined_at FROM server_members`,
		`DROP TABLE server_members`,
		`ALTER TABLE server_members_new RENAME TO server_members`,
	}
	for _, s := range stmts {
		if _, err := tx.Exec(s); err != nil {
			return fmt.Errorf("migrate server_members: %w", err)
		}
	}
	return tx.Commit()
}

func ensureColumn(db *sql.DB, table, column, ddl string) error {
	rows, err := db.Query(`PRAGMA table_info(` + table + `)`)
	if err != nil {
		return fmt.Errorf("schema %s: %w", table, err)
	}
	found := false
	for rows.Next() {
		var cid int
		var name, ctype string
		var notnull, pk int
		var dflt sql.NullString
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err != nil {
			rows.Close()
			return err
		}
		if name == column {
			found = true
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	if found {
		return nil
	}
	if _, err := db.Exec(`ALTER TABLE ` + table + ` ADD COLUMN ` + ddl); err != nil {
		return fmt.Errorf("schema alter %s.%s: %w", table, column, err)
	}
	return nil
}
