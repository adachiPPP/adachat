# adachi's chat :3c

Discord-ish chat for adachip.dev.

- URL: https://chat.adachip.dev/
- Login: Forgejo OAuth (https://git.adachip.dev/)
- Service: `chat.service`
- Binary: `~/chat/chat`
- Source: `~/chat/src`
- Config: `~/chat/config.json` (mode 600)
- Database: `~/chat/data/chat.db` (mode 600)
- Frontend: `~/chat/static`

## Features

- Forgejo OAuth login (no separate chat password)
- Friends, friend requests, and DMs
- Servers with channels, invite codes, and member lists
- Real-time WebSocket messages and typing indicators
- Message history in SQLite
- Blue / black / ash theme

## Encryption

- TLS in transit via Cloudflare
- Message content is AES-256-GCM encrypted at rest in SQLite
- This is **not** end-to-end encryption: the chat server decrypts messages to serve them

Keep `~/chat/config.json` backed up with the database. If the encryption key is lost or changed, old messages cannot be decrypted.

## Commands

```bash
doas systemctl status chat
doas systemctl restart chat
doas journalctl -u chat -f
```

Rebuild after editing Go source:

```bash
cd ~/chat/src
go build -o ~/chat/chat .
doas systemctl restart chat
```

## Notes

- Forgejo registration controls who can create a chat account.
- Friend search queries Forgejo, so users can be found before their first chat login.
- Invite links look like `https://chat.adachip.dev/#/invite/CODE`.
