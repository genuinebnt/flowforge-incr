# 38: API gateway and load balancing

**Goal:** one address, several servers, and failures the client does not see.

## Contract

`flowforge-gateway` with `FLOWFORGE_BACKENDS`. `FLOWFORGE_BALANCE` is
`least-connections` (default) or `round-robin`. Only `/v1/` is forwarded.

## Three decisions to study

1. **Health.** Readiness is checked on an interval, and a failed connection
   marks a backend down at once.
2. **Retry safety.** Another backend is tried only if nothing was sent, or the
   request is repeatable. `TestUnsafeRequestsAreNotRetried` guards this.
3. **Trust.** `X-Forwarded-For` is believed only from configured proxies, and
   only the entry that proxy added. Set `FLOWFORGE_TRUSTED_PROXIES` on the
   servers, or every caller appears to be the gateway.

## A trap in the standard library

Go's HTTP client **retries by itself** any request with an `Idempotency-Key`
header, when a reused connection breaks. A caller could therefore make the
gateway repeat any request just by adding the header. The gateway removes it
unless its own rule says the request is repeatable. The unit test caught this.

Check what your HTTP client retries without telling you.

## Streams

The proxy flushes every write, and counts a stream against its backend until it
closes. When a backend dies, the client reconnects with `Last-Event-ID`.

## Port note

Rust's usual building blocks here are hyper and tower. Look at what they give
you before writing a proxy by hand, and keep the retry rule.
