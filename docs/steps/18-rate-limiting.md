# 18: Rate limiting

**Goal:** one caller cannot crowd out the others or guess tokens at speed.

## Contract

- Over the limit: 429, code `rate_limited`, with `Retry-After` in seconds.
- `FLOWFORGE_RATE_LIMIT=rate:burst` (default `50:100`, or `off`), per caller.
- After ten failed sign-ins, an address is refused for a while.
- Health checks are never limited.

## The token bucket

Read the comment on `Limiter` in `internal/ratelimit/ratelimit.go`. Three ideas
carry it: lazy refill, an injected clock, and forgetting full buckets.

## Test to study

`TestNeverExceedsTheBound` throws random arrival patterns at the limiter and
checks one inequality: allowed ≤ burst + rate × elapsed.

## Think about

- Compare a fixed window counter. What happens at the window's edge?
- Throttling by address also blocks honest users who share that address.
- With three servers, what limit does a caller really get? See step 40.
