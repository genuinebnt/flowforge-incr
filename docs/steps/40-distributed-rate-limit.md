# 40: One limit across all servers

**Goal:** the limit stays the same however many servers there are.

## Contract

`FLOWFORGE_RATE_LIMIT_STORE` is `local` (default) or `shared`.

## The one thing to get right

Refill, check and take are **one atomic statement**. Written as "read, decide,
write", two servers read the same token and both spend it.
`TestSharedLimitHoldsAcrossServers` sends 150 requests through three "servers"
and expects exactly the burst.

## Choices to be able to defend

| Choice | Here | The other way |
|---|---|---|
| Store down | fail open | fail closed |
| Clock | the database's | each server's (drifts) |
| Cost | a write per request | local shares, synced now and then |
| Store | PostgreSQL | Redis with a script |

## Think about

How many writes per second would this table take at your expected load? Measure
with the load tool from step 46.
