# 41: Containers and the whole system

**Goal:** one command runs every service, and one script proves they work.

## Try it

```sh
make up        # gateway on http://127.0.0.1:8088
make smoke     # start, run work, kill things, verify, tear down
make down
```

The API token is `local-dev-token-not-a-secret`. **Every secret in
`compose.full.yaml` is public.**

## What to study

- **Dockerfile:** two stages, a cached dependency layer, static binaries, a
  non-root user and an allow-list `.dockerignore`.
- **Only the gateway has a host port.** The internal API is not reachable from
  outside.
- **Timing must agree:** `stop_grace_period` is longer than the drain timeout.
- **Workers use the name `scheduler`**, which resolves to either server.

## The smoke test

It kills a server and a worker during a run, then checks the invariant that
matters: the audit log equals the event log, with no duplicate.

The Pub/Sub here is an in-memory stand-in. It is not the real service.
