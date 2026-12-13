# Keyrace - design

Date: 2026-12-13. Status: draft v2, pending approval.

## 1. Intent

A small typing-test web app for a live workshop (dataschool), in the style of monkeytype. 15 to 30 people on the same wifi join from their laptops, type a pseudo, and compete over 3 to 5 rounds. The organizer (admin) sets up each round and starts it. A live leaderboard shows who is best in the current round.

Why: a fun, competitive warm-up for the workshop. Success = everyone joins in under a minute, rounds start and stop cleanly, the leaderboard updates live, nobody needs an account.

## 2. Goals / non-goals / anti-goals

Goals:
- Run locally with one `docker compose up`, reachable from other devices on the LAN.
- Site gated by one shared password; then a pseudo only (no account, no auth).
- Admin controls rounds: settings, duration, start, stop.
- Typing experience close to monkeytype (look, caret, word flow, restart).
- Live per-round leaderboard over WebSocket.
- Scores persisted in SQLite (survive a restart).

Non-goals:
- Not a fork of monkeytype. We reuse assets and ideas, not its codebase.
- No user accounts, profiles, history across events, themes picker, settings page.
- No overall/cumulative ranking across rounds (per-round only).
- Cloud Run deployment is a fallback only: the image must be compatible (reads `PORT`), but no Terraform, no managed DB.

Anti-goals (failure even if it "works"):
- Joining takes more than pseudo + password.
- A round ends and some runs still count after the bell.
- Admin has to restart the container to change round settings.

## 3. Constraints

- Backend Go, frontend React + TypeScript (Vite). The user will not read the code: compile-time type safety on both sides plus tests on core logic are the safety net.
- Single binary: Go serves the built React app (`embed.FS`), the REST API and the WebSocket.
- SQLite via `modernc.org/sqlite` (pure Go, no cgo) so the binary stays static.
- License: GPL-3.0, because we copy monkeytype word lists and theme values. README credits monkeytype. No monkeytype name or logo in the UI.
- Host: user's Windows laptop with WSL2. LAN access must work (see section 9).
- Plain ASCII in code and docs (user rule), except French word list content.

## 4. Approaches considered

| Option | Trade-off | Verdict |
|---|---|---|
| A. Go + React (TS) + SQLite | One small binary/image, typed both sides; typing logic rewritten in React (~300 lines) | **Picked by user** |
| B. Fork monkeytype stack (Node + SolidJS + Mongo + Redis) | Reuse more typing code, but heavy infra; all event features would be new code in a big codebase not designed for it | Rejected |
| C. Node + React, all TS | Shared types front/back, but no gain over A and no single binary | Rejected |

## 5. What the user decided

Access:
- `SITE_PASSWORD` env var: shared password to enter the site (everyone).
- `ADMIN_PASSWORD` env var: separate password for the admin page.
- After site password, player types a pseudo. That is the identity.
- Two pages: player page `/` and admin page `/admin`. Admin plays on the player page like everyone (with a pseudo) and controls rounds from `/admin` (e.g. in another tab).

Round settings (set by admin before each round):
- Language: `fr` or `en`.
- Case: uppercase on/off.
- Numbers: on/off.
- Symbols: on/off.
- Content type: random words or Python code (real small programs, see 6.4).
- Round duration: configurable, default 3 min.
- Run mode: time (10, 20 or 30 s) or words (N words, monkeytype "words" mode; values 10, 25, 50).

Round flow:
- Players connect and wait on a waiting screen. When the admin starts the round, it starts automatically on every player screen; all see the round countdown.
- During the round, players do as many runs as they want.
- Restart a run: **Tab + Enter** (like monkeytype).
- Score of a run = WPM. Accuracy is recorded too and breaks WPM ties.
- Player's round score = their best run in that round.
- At round end, a run still in progress is **cut at the bell and scored on the time actually typed**. Example: run started at 2:40 in a 3:00 round stops at 3:00, scored on its 20 s; if it is the player's best, it becomes their score.
- Leaderboard: per round, live, via WebSocket.

- A bell-cut run counts only if it lasted at least 5 s.
- Admin can remove a player from the leaderboard.
- One round at a time.
- No export for now.

Anti-cheat (light):
- Paste blocked in the typing area.
- Server rejects runs above 250 WPM.

## 6. Proposed design (builder's calls, user may correct)

### 6.1 Architecture

```
 laptops on wifi
   |  HTTP + WebSocket (port 8080)
   v
 +-------------------- Docker container ---------------------+
 |  Go binary                                                |
 |   - static React build (embed.FS)                         |
 |   - REST: /api/login, /api/join, /api/admin/*, /api/runs  |
 |   - WS:   /ws  (broadcast round state + leaderboard)      |
 |   - in-memory current round state                         |
 |   - SQLite file on a volume (/data/keyrace.db)            |
 +-----------------------------------------------------------+
```

### 6.2 Data model (SQLite)

- `players(id, pseudo UNIQUE COLLATE NOCASE, hidden, created_at)`
- `rounds(id, number, settings_json, duration_s, started_at, ends_at, status)` with status `pending|running|finished`
- `runs(id, round_id, player_id, wpm, accuracy, duration_ms, correct_chars, typed_chars, cut_by_bell, created_at)`

Round leaderboard = per player, best run ordered by `wpm DESC, accuracy DESC`.

### 6.3 Identity and sessions

- Site password check sets an HTTP-only signed cookie (HMAC with a secret generated at startup or `SESSION_SECRET`).
- Join with a pseudo: if the pseudo exists, the player re-uses it (refresh or reconnect keeps their scores). Pseudo stored in the cookie. Shortcut accepted: anyone knowing the site password can take an existing pseudo; fine for a workshop.
- Admin login sets a separate admin flag in the cookie.

### 6.4 Text generation (client side, seeded per run)

- Word lists copied from monkeytype: `english_1k.json`, `french_1k.json`, `code_python.json`.
- Uppercase on: capitalize some words (about 1 in 4, plus first word).
- Numbers on: insert random numbers (about 1 in 8 words).
- Symbols on: attach punctuation (`, . ; : ! ?`, quotes, parentheses) like monkeytype punctuation mode.
- Python mode (user decision: real code, not keywords): a bank of about 20 small Python files taken from the user's own Advent of Code solutions (`~/PERSO/1.Challenges/advent_of_code`), stored in the repo as templates. Target shape: a few imports, 4-5 functions with docstrings, a `main()` and `if __name__ == "__main__":` guard, 40-90 lines, ASCII only. Files may be lightly trimmed to fit that shape. Builder call: no puzzle inputs, no file paths or personal data copied.
- One run in Python mode = one file picked at random, typed from the top. Builder calls: Enter types the newline and the next line's leading indentation is auto-filled (players never type indentation, so Tab stays free for restart); trailing spaces removed; blank lines skipped automatically. In words mode, a "word" = a whitespace-separated token. Language, case, numbers and symbols toggles are ignored in Python mode (real code already contains them); the admin form greys them out.
- Python display: monospace, keeps line breaks and indentation, scrolls line by line (not the 3-line word flow).

### 6.5 Scoring (server is authoritative)

- Client sends per run: `correct_chars`, `typed_chars`, `duration_ms`, `cut_by_bell`.
- Server computes `wpm = correct_chars / 5 / (duration_ms / 60000)` and `accuracy = correct_chars / typed_chars`.
- Server rejects: bell-cut run shorter than 5 s; round not running (with a 2 s grace after `ends_at` for network latency, only if `cut_by_bell`), `duration_ms` above run limit + 1 s, `wpm > 250`.
- Correct chars count follows monkeytype: characters of fully/partially correct words including spaces between correct words.

### 6.6 Real time

- One WebSocket per client. Server broadcasts `round_state` (settings, status, ends_at as server time) and `leaderboard` (current round, top N with pseudo, wpm, accuracy) on every change.
- Clients compute the countdown from `ends_at` plus a clock offset measured at connect.
- Leaderboard pushes are throttled (max 2 per second) to keep 30 clients smooth.

### 6.7 UI

Player page:
```
+-------------------------------------------------------------+
| keyrace      Round 2     fr - words 25 - numbers   02:13    |
|                                                             |
|   the quick brown fox jumps over|the lazy dog ...           |
|                                                             |
|   tab + enter: restart                                      |
|-------------------------------------------------------------|
| Leaderboard round 2                                         |
|  1. alice   112 wpm  97%                                    |
|  2. bob      98 wpm  95%    <- you                          |
+-------------------------------------------------------------+
```
- Monkeytype default dark look (serika dark colors, Roboto Mono font), smooth caret, words in 3 lines.
- Before the first round and between rounds: waiting screen ("waiting for the admin"), plus results of previous rounds (tabs per round). When the admin starts a round, the typing screen appears by itself on all clients, ready to type; the first key starts the run (like monkeytype).

Admin page `/admin`:
- Form with all round settings, Start round, Stop round now.
- Live leaderboard of current round, list of rounds with their results.
- "Remove from leaderboard" button next to each player.
- Can be projected on the room screen.

### 6.8 Run / deploy

- `docker compose up` with env vars in `.env` (not committed; `.env.example` committed).
- Multi-stage Dockerfile: node build -> go build -> distroless/scratch runtime.
- Listens on `0.0.0.0:${PORT:-8080}`.
- Cloud Run fallback: same image, `--max-instances=1` (in-memory state), SQLite ephemeral (lost on shutdown; acceptable, no export needed).

### 6.9 Tests

- Go: scoring (wpm, accuracy, ties), run validation (limits, bell cut, 5 s floor, grace), player removal, round lifecycle (start, end, stop early), leaderboard ordering.
- Frontend: TypeScript strict compile; unit tests (vitest) on text generation, Python auto-indent, and correct-chars counting.

## 7. Left to the builder

- Exact package layout, router choice (stdlib `net/http` preferred), WebSocket library (`github.com/coder/websocket` suggested).
- Visual details beyond the monkeytype look.
- Exact probabilities for uppercase/numbers/symbols injection.

## 8. Risks

- Truncated runs at the bell: a 5-10 s burst still scores a bit higher than a full 30 s run; accepted by the user.
- French accents: players with non-French keyboards may struggle with `e`-accents; acceptable, same for everyone.

## 9. LAN access from WSL2

The app runs in Docker on WSL2. Other devices reach it on the Windows host IP:
- Docker Desktop (WSL2 backend): published ports are exposed on Windows; allow port 8080 in Windows Firewall (private network).
- Docker Engine inside WSL: needs WSL mirrored networking (`networkingMode=mirrored` in `.wslconfig`) or a `netsh interface portproxy` rule.
README documents both and how to find the Windows LAN IP.

## 10. Builder calls after review (user may correct)

- Rounds are created one at a time: admin fills settings and clicks Start. No planned total; UI shows "Round N". One round running at a time; Start is disabled while a round runs. Settings are only editable before Start.
- Run limit for the server duration check: time mode = mode seconds + 1 s; words mode = no own cap, bounded by the round end.
- Players can start a run until the bell; the bell cuts it (section 5).
- Trusting client-reported chars beyond the 250 WPM cap and duration checks is accepted ("light" anti-cheat, user decision). Text stays generated client side.
- Remove from leaderboard = a `hidden` flag on the player: hidden from every round's leaderboard, their runs are kept and still accepted, admin can undo ("restore"). A cheater who comes back under a new pseudo must be removed again. Admin flag and player pseudo live in the same cookie, so one browser can play and admin in two tabs.
- `/ws` and all `/api/*` except `/api/login` require the site cookie; `/api/admin/*` also requires the admin flag.
- Tab inside the typing area is captured (never moves focus); Tab then Enter restarts the run.

## 11. Open questions

None.
