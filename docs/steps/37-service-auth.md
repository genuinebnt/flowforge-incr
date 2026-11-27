# 37: Authentication between services

**Goal:** only real workers can take jobs or report results.

## Contract

- `FLOWFORGE_SERVICE_KEYS` on the server and every worker (32+ characters;
  several, comma separated, for rotation).
- The internal API refuses to start without keys unless
  `FLOWFORGE_SERVICE_AUTH=disabled`.

## The checks, each stopping a different attack

| Check | Stops |
|---|---|
| signature, compared in constant time | forgery, guessing byte by byte |
| expiry and maximum lifetime | reuse of a stolen token |
| audience | replaying it against another service |
| signature before parsing | feeding crafted data to the parser |

## Limits

A shared key means any holder can impersonate any service. There is no
protection against replay within the minute, and none against eavesdropping:
that is TLS's job, which must be present in any real deployment.

## Port note

Use a reviewed HMAC library with constant-time verification. Never compare
signatures with `==`.
