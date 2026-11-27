# 35: Job leases and fencing tokens

**Goal:** hand tasks to workers that may crash or disappear. This begins Phase 6.

## The ideas

| | |
|---|---|
| Lease | a job is borrowed for a limited time, kept by heartbeats |
| Fencing token | grows on every lease; writes must present the latest |
| `SKIP LOCKED` | many workers take different rows without waiting |

Read the package comment in `internal/jobs/jobs.go` first. Then walk through
`TestAStaleWorkerIsFencedOff`: it is the scenario every lease design must pass.

## Design

- `jobs.Runner` is just another `engine.Runner`. **The engine did not change.**
- The database's clock decides expiry. Workers are told a duration.
- A worker that cannot reach the queue for a whole lease abandons the job.
- A job that loses its worker five times is failed.

## What fencing cannot do

It stops a stale worker from **recording** a result. It cannot undo what that
worker already did to the outside world.

## Try it

`FLOWFORGE_RUNNER=queue FLOWFORGE_EMBEDDED_WORKERS=4`. Step 36 moves the
workers into their own processes.
