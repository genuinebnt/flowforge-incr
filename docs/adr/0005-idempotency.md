# 0005. How idempotency is represented

Status: accepted. Written after the fact, from the code in this repository.

## Context

Requests, messages and tasks can all arrive twice.

## Decision

API: a caller's key and the new execution are saved in one transaction. Consumers: an inbox row and the effect in one transaction, keyed by execution and sequence. Tasks: the pair of execution and task id is the stable key a real task must pass on.

## Consequences

Repeats are harmless where the effect is in our database. Outside it, we can only offer the key. Keys and inbox rows are never deleted yet.
