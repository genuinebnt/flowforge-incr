# 42: Parking and delayed wake-ups

**Goal:** waiting for hours should cost nothing. This completes Phase 6.

## Part one: parking

Since step 29, an execution waiting to retry kept an owner, a dispatcher slot
and a database connection. With `FLOWFORGE_PARK_AFTER`, a long wait stores
`wake_at` and **releases everything**. Polling picks it up when due. A
cancellation is not made to wait.

## Part two: Cloud Tasks

Only needed when no server may be running at the due time, as with a service
scaled to zero.

`FLOWFORGE_CLOUD_TASKS_QUEUE`, `FLOWFORGE_WAKE_URL`, `FLOWFORGE_WAKE_TOKEN`.

| | Pub/Sub | Cloud Tasks |
|---|---|---|
| Means | "this happened" | "do this" |
| Receivers | any number of subscribers | one endpoint |
| Delayed delivery | no | yes |

The wake-up is a **hint**. `wake_at` in the database decides.

**Not verified against real Cloud Tasks.** The test uses a hand-written fake,
which checks the request we send and nothing about the service.
