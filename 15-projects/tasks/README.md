# Phase 15 — Practice tasks (Capstone extensions)

Pick one project at a time. Each task should be a small PR-sized change. Paths are under `15-projects/`.

## Todo CLI (`01-todo-cli`)

1. Add `--file` flag to choose JSON path instead of hard-coded `/tmp/todos.json`.
2. Add `clear` command to remove all completed todos after confirmation.
3. Add `edit <id> "new title"` subcommand.
4. Persist `updated_at` timestamp on every mutation.
5. Add `--no-color` flag to disable ANSI codes.

## REST API (`02-rest-api`)

1. Add query param `?author=` filter on `GET /api/books`.
2. Add pagination `?limit=&offset=` for list endpoint.
3. Add request ID middleware (header `X-Request-ID`).
4. Replace in-memory store with `database/sql` + SQLite (single table `books`).
5. Add `POST /api/books/bulk` accepting JSON array.

## Chat server (`03-chat-server`)

1. Add `/nick newname` command to rename client (broadcast system message).
2. Add rate limiting: max N messages per client per 10 seconds.
3. Log messages to rotating file (simple: one file per day name).
4. TLS listener with `crypto/tls` (self-signed cert for local dev).
5. **Stretch:** WebSocket upgrade using `nhooyr.io/websocket` or `gorilla/websocket`.

## URL shortener (`04-url-shortener`)

1. Add `DELETE /api/urls/{code}` to remove a short link.
2. Add optional `custom` alias in JSON body validated `[a-z0-9]{4,12}`.
3. Persist store to JSON file on disk reload on startup.
4. Add simple HTML form `GET /` to submit long URL and show short link.
5. Track `LastAccess` time per code on redirect.

## Log analyzer (`05-log-analyzer`)

1. Accept filename as `os.Args[1]` instead of only `/tmp/app.log`.
2. Output report as JSON to stdout with `--json` flag.
3. Add goroutine-safe progress: print line count every 100k lines for huge files.
4. Regex configurable for log line format via flag `-pattern`.
5. Histogram: count errors per hour bucket.

## Cross-project

6. Add `Makefile` at `15-projects/` with targets to `go build` each capstone.
7. Write a one-page `ARCHITECTURE.md` for any one project (diagram in ASCII).

**Order suggestion:** Finish all “level 1” tasks (first bullet per app) before SQLite/WebSocket/TLS.
