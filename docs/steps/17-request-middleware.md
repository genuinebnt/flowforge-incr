# 17: What every request needs

**Goal:** each request has an id, a log line, a deadline and a safety net.

## Contract

- `X-Request-ID` is accepted if harmless, otherwise generated. It is returned,
  logged and included in error bodies.
- A request over its deadline gets 503 with code `timeout`.
- A panic gives that one request a 500. The server keeps running.

## Design

Each concern is a handler that wraps another. Read the comment in
`internal/api/middleware.go` for why the order is what it is.

The deadline travels in the context down to the database query, so abandoned
work really stops.

## Watch out

Wrapping a response writer hides its optional features. `Unwrap` restores them.
Step 31 depends on this.
