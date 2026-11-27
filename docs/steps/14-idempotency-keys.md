# 14: Idempotency keys

**Goal:** retrying "start" can never start the work twice.

## The problem

A client sends a request and the connection drops. It cannot know whether the
server acted. For reads, retrying is harmless. For "start", it is not.

## Contract

- `Idempotency-Key` on `POST .../executions`.
- The same key and request return the same execution, marked
  `Idempotent-Replayed: true`.
- The same key for a different request gives 422.
- A failed request does not use up its key.

## Design

The key row and the execution are written in **one transaction**. A unique
constraint makes concurrent duplicates wait, then read the winner's result. No
"check, then insert" race is possible, even across several servers.

Because the key makes it safe, the client now retries on its own, with the same
key on every attempt.

## Think about

When may old keys be deleted? What happens to a client that retries after that?
This pattern returns in step 34 for message consumers.
