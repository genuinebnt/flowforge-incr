# 34: Idempotent consumers and dead letters

**Goal:** processing a message twice has the effect of processing it once. This
completes Phase 5.

## Design

- **Inbox:** the event id and the effect are saved in one transaction. A second
  delivery finds the id and does nothing.
- **Two kinds of failure.** A message that can never succeed (garbage, unknown
  version) is set aside at once. Anything else is retried a limited number of
  times, then set aside.
- A message is **never dropped** unless it was saved to `dead_letters` first.
- `flowforge-audit` is a separate service that only sees the broker.

## The limit of the inbox

It protects effects made **in the same database**. For an email or a payment,
pass the event id to that service as its idempotency key.

## Test to study

`TestAuditSurvivesDuplicatesAndRestarts` republishes everything and kills the
consumer. `audit_log` has no unique constraint on purpose, so the test would see
any duplicate.

## Think about

Dead-lettering a message breaks the order for that execution. When would that
be unacceptable?
