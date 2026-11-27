# 31: Stream events with SSE

**Goal:** watch an execution as it happens, without missing anything.

## Contract

- `GET /v1/executions/{id}/events` with `Accept: text/event-stream`.
- Each message has `id` (the sequence number), `event` and `data`.
- `Last-Event-ID` resumes. The stream ends after the final event.
- Heartbeat comments flow while nothing happens.
- `execution watch <id>` and `run --wait` use the stream.

## Four production details

1. **Replay then follow** is one loop with one cursor, so there is no gap
   between history and live events.
2. **Slow clients** need no queue: the database is the buffer.
3. **Timeouts** change shape: no overall request or write deadline, but a limit
   on every write.
4. **Shutdown** must end streams, or it waits for them for ever.

## The client

It records an id only **after** handling the event, ignores ids it has seen, and
reconnects with that cursor. Study `TestWatchResumesWithoutGapsOrDuplicates`.
