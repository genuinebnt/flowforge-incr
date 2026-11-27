# 0007. Task ownership and retries

Status: accepted. Written after the fact, from the code in this repository.

## Context

Exactly one owner must change an execution, and any process can die.

## Decision

An execution is owned by a session advisory lock, with all writes on that session. A worker's job is held by a lease with a fencing token. Retries are stored state with a time measured by the database.

## Consequences

Stored state stays consistent. Task effects are at least once, and can overlap when an owner is cut off without knowing. A transaction-mode pooler cannot be used.
