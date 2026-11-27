# 13: Safe updates and pagination

**Goal:** two editors cannot silently overwrite each other, and lists stay small.

## Contract

- `POST /v1/workflows` creates only. An existing name gives 409.
- `PUT /v1/workflows/{id}` needs `If-Match: "<version>"`. Missing gives 428,
  stale gives 412.
- Lists take `limit` (1 to 200) and `cursor`, and return `next_cursor`.
- `GET /v1/executions` also filters by `workflow` and `status`.

## Design

- **Optimistic concurrency.** Nothing is locked while a person edits. The check
  happens at save time, under a short per-name lock.
- **Cursors, not page numbers.** Inserts during paging cannot skip or repeat
  items. Execution ids are time ordered (UUIDv7), so ordering by id is stable.
- **Fetch one extra row** to learn whether another page exists.
- **Unknown filters are errors**, never an empty result.

## Test to study

`TestConcurrentUpdatesHaveOneWinner`: ten writers hold version 1, and exactly
one succeeds.
