# 10: An HTTP server

**Goal:** `flowforge-server` offers workflow definitions over REST. This begins
Phase 2.

## Why now

Until now, every user needed direct database access. An API is the one contract
that the command line, other services and later a gateway will all share.

## Contract

| Request | Answer |
|---|---|
| `POST /v1/workflows` | 201 new version, 200 unchanged |
| `GET /v1/workflows` | `{"items": [...]}` |
| `GET /v1/workflows/{id}` | the latest version and its definition |
| `GET /healthz`, `GET /readyz` | 204, or 503 when not ready |

Every error looks like `{"error":{"code":"cycle","message":"..."}}`. Clients
branch on `code`. 400 means unreadable, 422 means readable but wrong.

## Design

- `classify` in `internal/api/respond.go` is the only table from errors to HTTP.
- Unknown errors are logged, and the caller sees only `internal error`.
- API types are separate from internal types.
- Every server timeout and body size is bounded.
- The server listens on loopback only, because it has no authentication yet.

## Try it

```sh
make db build
FLOWFORGE_DATABASE_URL=... bin/flowforge-server
curl -s -X POST -H 'Content-Type: application/json' \
  --data @examples/video-processing.json http://127.0.0.1:8080/v1/workflows
```

## Porting

Run the server tests against yours with `FLOWFORGE_SERVER_BIN=/path/to/server`.
It must read the same environment variables, and print `listening on <address>`
as its first line.
