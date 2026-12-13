# keyrace

## What it is

A typing race for a workshop on a local network. 15-30 players join from their browser, type as fast as they can during timed rounds, and watch a live leaderboard. One Go binary (with the React UI embedded) plus a SQLite file.

## Quick start

```
cp .env.example .env
# edit .env: set SITE_PASSWORD and ADMIN_PASSWORD (and SESSION_SECRET)
docker compose up -d --build
```

Scores are kept in the `keyrace-data` Docker volume and survive restarts. `docker compose down -v` wipes them.

## Workshop flow

- Admin opens `http://<ip>:8080/admin` and logs in with `ADMIN_PASSWORD`.
- Players open `http://<ip>:8080`, enter `SITE_PASSWORD`, then a pseudo.
- Admin configures and starts a round (language, case, numbers, symbols, words or Python, run mode, duration).
- Players do as many runs as they want. Tab then Enter restarts a run.
- Best run per round counts. Ranking: WPM, then accuracy, then earliest run.
- At the bell, a run in progress is cut and scored on the time typed. It counts only if it lasted at least 5 s.

## Find your LAN IP and open the firewall

On the Windows host:

```
ipconfig
```

Use the IPv4 address of the Wi-Fi adapter. Then allow inbound TCP 8080 on the private network (PowerShell as admin):

```
New-NetFirewallRule -DisplayName "keyrace" -Direction Inbound -Protocol TCP -LocalPort 8080 -Action Allow -Profile Private
```

Make sure the Wi-Fi network is marked "Private" in Windows. Some guest wifis isolate clients: test with a phone first.

## WSL notes

- Docker Desktop (WSL2 backend): published ports are exposed on Windows. Only the firewall rule is needed.
- Docker Engine inside WSL: Windows does not forward the port by default. Either:
  - enable mirrored networking in `%UserProfile%\.wslconfig`, then run `wsl --shutdown`:
    ```
    [wsl2]
    networkingMode=mirrored
    ```
  - or add a port proxy (PowerShell as admin), with the WSL IP from `wsl hostname -I`:
    ```
    netsh interface portproxy add v4tov4 listenport=8080 listenaddress=0.0.0.0 connectport=8080 connectaddress=<WSL IP>
    ```
    The WSL IP changes on reboot: redo the rule.

If port 8080 is taken on the host, set `HOST_PORT` in `.env` and use it in the URLs.

## Local development

```
SITE_PASSWORD=a ADMIN_PASSWORD=b DB_PATH=./dev.db PORT=8080 go run ./cmd/keyrace
cd web && npm ci && npm run dev
```

The Vite dev server proxies `/api` and `/ws` to `localhost:8080`. The Go binary embeds `web/dist`, so run `cd web && npm run build` once before `go run`/`go build`.

Env vars: `SITE_PASSWORD` and `ADMIN_PASSWORD` (required), `SESSION_SECRET` (optional, random at startup if empty), `PORT` (default 8080), `DB_PATH` (default `/data/keyrace.db`).

## Tests

```
go test ./...
cd web && npm run test
```

## Cloud Run fallback

Same image. Keep a single instance, because game state is in memory:

```
gcloud run deploy keyrace --source . --max-instances=1 --port 8080 --allow-unauthenticated \
  --set-env-vars SITE_PASSWORD=...,ADMIN_PASSWORD=...,SESSION_SECRET=...
```

`--allow-unauthenticated` is needed so browsers can reach the service; the app has its own password gate.

The SQLite file is ephemeral: data is lost when the instance shuts down.

## Credits and license

Word lists and theme colors come from [monkeytype](https://github.com/monkeytypegame/monkeytype) (GPL-3.0). Python snippets are adapted from the author's own Advent of Code solutions. Licensed under GPL-3.0, see `LICENSE`.
