# adachi's chat :3c

discord-ish chat for adachip.dev.

- url: https://chat.adachip.dev/
- login: Forgejo OAuth (https://git.adachip.dev/)
- service: `chat.service`
- binary: `~/chat/chat`
- source: `~/chat/src`
- config: `~/chat/config.json` (mode 600)
- database: `~/chat/data/chat.db` (mode 600)
- frontend: `~/chat/static`

## features

- Forgejo OAuth login (no separate chat password)
- friends, friend requests, and DMs
- servers with channels, invite codes, and member lists
- real-time WebSocket messages and typing indicators
- message history in SQLite

## encryption

- TLS in transit via Cloudflare
- Message content is AES-256-GCM encrypted at rest in SQLite
- this is **not** end-to-end encryption: the chat server decrypts messages to serve them but im not a buh so i wont share any crap

keep `~/chat/config.json` backed up with the database. If the encryption key is lost or changed, old messages cannot be decrypted.

## commands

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
