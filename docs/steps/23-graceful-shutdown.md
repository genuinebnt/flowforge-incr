# 23: Graceful shutdown

**Goal:** a deploy or scale-down loses no finished work and repeats as little as
possible. This completes Phase 3.

## Contract

On SIGTERM the server:

1. fails `/readyz`, and starts no new executions or tasks;
2. waits up to `FLOWFORGE_DRAIN_TIMEOUT` (default 20s) for running tasks;
3. interrupts what remains, which stays resumable;
4. closes the HTTP server and exits 0.

## Two kinds of stop

**Drain** is a request: finish what you are doing. **Cancel** is an order: stop
now. They are separate signals, and the code uses a channel for one and a
context for the other.

## Watch out

`select` chooses randomly among ready cases. The drain is therefore checked
again at the top of the loop.

On a platform, the drain timeout must be shorter than the time allowed before
the process is killed. Step 41 sets both.

## Port note

In async Rust you will need both signals too. Compare `CancellationToken` and
`TaskTracker`.
