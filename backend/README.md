# Rulda backend

A single Go binary, `rulda-api`, that stores pilot sign-ups from the landing
page and can also serve the landing page itself. Data lives in one SQLite
file. In production it runs as a systemd service, with no Docker.

## Layout

```
backend/
├── cmd/rulda-api/          main: starts the server, or exports sign-ups as CSV
├── internal/
│   ├── config/             settings from RULDA_* environment variables
│   ├── httpapi/            routes, handlers, rate limiter, middleware (+ tests)
│   ├── signup/             contact validation and normalization (+ tests)
│   └── store/              SQLite access and schema.sql (embedded in the binary)
├── deploy/
│   ├── rulda-api.service       systemd unit
│   ├── rulda-api.env.example   environment file the unit loads
│   └── rulda.sysusers.conf     creates the `rulda` system user
└── Makefile
```

Requires Go 1.26. The one dependency is `modernc.org/sqlite`, a pure-Go
SQLite driver, so builds need no C compiler (`CGO_ENABLED=0`).

## API

| Method | Path           | Purpose                                   |
|--------|----------------|-------------------------------------------|
| POST   | `/api/signups` | Join the pilot                            |
| GET    | `/healthz`     | `200 {"status":"ok"}` when the DB answers |
| GET    | `/*`           | Landing page, if `RULDA_FRONTEND_DIR` set |

`POST /api/signups` takes `{"contact": "..."}`, a phone number or a
`@telegram` username.

| Response | When |
|----------|------|
| `201 {"status":"ok"}` | New sign-up saved |
| `200 {"status":"ok"}` | Contact already signed up (not an error for the user) |
| `400 {"error":"..."}` | Body isn't JSON, has unknown fields, or is over 1 KB |
| `415` | Content-Type isn't `application/json` |
| `422 {"error":"..."}` | Contact isn't a valid phone number or Telegram username |
| `429` | More than `RULDA_SIGNUPS_PER_MINUTE` requests from one IP |

Contacts are normalized before saving, so one person is stored once however
they type it: `90 123 45 67` and `+998 (90) 123-45-67` both become
`+998901234567`, and `@Aziz_19` becomes `@aziz_19`. A 9-digit number is taken
as Uzbek and gets `+998`.

The form also sends a hidden `website` field. People never fill it in, so a
value there means a bot; the server answers as if it saved the contact, but
doesn't.

## Configuration

| Variable | Default | Meaning |
|----------|---------|---------|
| `RULDA_ADDR` | `127.0.0.1:8080` | Listen address |
| `RULDA_DB_PATH` | `rulda.db` | SQLite file (created if missing) |
| `RULDA_FRONTEND_DIR` | empty | Directory served at `/`; empty serves API only |
| `RULDA_TRUST_PROXY` | `false` | Take client IP from `X-Forwarded-For` (only behind a proxy) |
| `RULDA_SIGNUPS_PER_MINUTE` | `5` | Rate limit per client IP |

## Local development

```bash
make test
make run
```

Build the frontend first (`npm run build` in `../frontend`). `make run` serves the built landing page and API at http://127.0.0.1:8090 (not 8080, which
the server default uses) and
stores data in `backend/rulda.db` (git-ignored).

Export sign-ups:

```bash
RULDA_DB_PATH=rulda.db go run ./cmd/rulda-api export-signups
```

## Deploying with systemd

On the server (amd64 Linux with systemd), from a checkout of the repo:

```bash
cd backend && make build
sudo install -m 0755 bin/rulda-api /usr/local/bin/rulda-api
(cd ../frontend && npm ci && npm run build)
sudo mkdir -p /usr/local/share/rulda/frontend && sudo cp -r ../frontend/dist/. /usr/local/share/rulda/frontend/
sudo install -m 0644 deploy/rulda.sysusers.conf /usr/lib/sysusers.d/rulda.conf
sudo systemd-sysusers
sudo install -d -m 0755 /etc/rulda
sudo install -m 0640 -g rulda deploy/rulda-api.env.example /etc/rulda/rulda-api.env
sudo install -m 0644 deploy/rulda-api.service /etc/systemd/system/rulda-api.service
sudo systemctl daemon-reload
sudo systemctl enable --now rulda-api
```

Check it:

```bash
systemctl status rulda-api
journalctl -u rulda-api -f
curl http://127.0.0.1:8080/healthz
```

Update to a new build: copy the new binary over `/usr/local/bin/rulda-api`,
then `sudo systemctl restart rulda-api`.

Export sign-ups on the server:

```bash
sudo -u rulda env RULDA_DB_PATH=/var/lib/rulda/rulda.db rulda-api export-signups > signups.csv
```

Back up the database (safe while the service runs; needs the `sqlite3` package):

```bash
sudo -u rulda sqlite3 /var/lib/rulda/rulda.db ".backup '/var/lib/rulda/backup.db'"
```

### HTTPS

The service listens on localhost only. Put nginx or Caddy in front for TLS
and set `RULDA_TRUST_PROXY=true`. A minimal Caddyfile:

```
rulda.uz {
    reverse_proxy 127.0.0.1:8080
}
```

## Known MVP limits

- Rate limits are kept in memory: they reset on restart and assume one instance.
- The schema is applied with `CREATE TABLE IF NOT EXISTS` on every start.
  The first schema change that can't be written that way needs numbered migrations.
- No admin UI: sign-ups are read with `export-signups`.
