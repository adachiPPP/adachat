package main

import (
	"context"
	"log"
	"os"
	"path/filepath"
	"time"
)

func (a *App) startJanitor() {
	go func() {
		a.cleanupOldData(context.Background())
		ticker := time.NewTicker(time.Hour)
		defer ticker.Stop()
		for range ticker.C {
			a.cleanupOldData(context.Background())
		}
	}()
}

func (a *App) cleanupOldData(ctx context.Context) {
	now := time.Now().Unix()
	attachmentCutoff := now - 48*60*60
	rows, err := a.db.QueryContext(ctx, `
		SELECT a.id, a.stored_name
		FROM attachments a
		JOIN messages m ON m.id = a.message_id
		WHERE m.pinned = 0 AND a.created_at < ?`, attachmentCutoff)
	if err == nil {
		type oldAttachment struct {
			id   int64
			name string
		}
		var old []oldAttachment
		for rows.Next() {
			var x oldAttachment
			if err := rows.Scan(&x.id, &x.name); err == nil {
				old = append(old, x)
			}
		}
		rows.Close()
		for _, x := range old {
			_ = os.Remove(filepath.Join(a.uploadDir(), filepath.Base(x.name)))
			_, _ = a.db.ExecContext(ctx, `DELETE FROM attachments WHERE id = ?`, x.id)
		}
		if len(old) > 0 {
			log.Printf("janitor: removed %d expired attachments", len(old))
		}
	} else {
		log.Printf("janitor attachments: %v", err)
	}

	messageCutoff := now - 28*24*60*60
	msgRows, err := a.db.QueryContext(ctx, `
		SELECT m.id
		FROM messages m
		JOIN users u ON u.id = m.sender_id
		WHERE u.auto_purge = 1 AND m.pinned = 0 AND m.created_at < ?`, messageCutoff)
	if err == nil {
		var ids []int64
		for msgRows.Next() {
			var id int64
			if err := msgRows.Scan(&id); err == nil {
				ids = append(ids, id)
			}
		}
		msgRows.Close()
		for _, id := range ids {
			files := a.attachmentFiles(ctx, id)
			if _, err := a.db.ExecContext(ctx, `DELETE FROM messages WHERE id = ?`, id); err != nil {
				continue
			}
			for _, name := range files {
				_ = os.Remove(filepath.Join(a.uploadDir(), filepath.Base(name)))
			}
		}
		if len(ids) > 0 {
			log.Printf("janitor: auto-purged %d messages", len(ids))
		}
	} else {
		log.Printf("janitor messages: %v", err)
	}
}
