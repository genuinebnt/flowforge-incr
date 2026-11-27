# 39: Surviving overload and partial failure

**Goal:** one sick server, or too much traffic, must not take everything down.

## Three protections

| Protection | Against |
|---|---|
| Circuit breaker | a backend that looks healthy and fails requests |
| Retry budget | retries multiplying load during an outage |
| Load shedding | a growing queue in front of a full system |

`FLOWFORGE_MAX_IN_FLIGHT` (default 500) sets the shedding limit.

## Details that are easy to get wrong

- Half-open admits **one** trial, even with a hundred waiting callers.
- A cancelled trial must be returned, or the breaker stays open for ever.
- A 4xx is not the backend's failure, and neither is a deliberate 503.
- Health checks are never shed.

## Think about

A fixed in-flight limit needs tuning by hand. How would an adaptive one find the
limit from measured latency? Look up AIMD.
