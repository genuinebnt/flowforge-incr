# 46: Load and fault testing

**Goal:** find the limits, and prove the guarantees hold while things break.

## Load

```sh
bin/flowforge-loadgen -workflow load -rate 100 -duration 10s
```

Read the package comment in `internal/loadgen` first: a naive load tester hides
exactly the stalls you are looking for.

### One measured run

An Apple M4 Pro, PostgreSQL in Docker, one server with 32 execution slots, and
a diamond of four 50 ms tasks (150 ms at best). A single six-second run per
rate, so treat the figures as an example, not a benchmark.

| Offered per second | Completed per second | p50 | p99 |
|---|---|---|---|
| 20 | 19 | 214 ms | 449 ms |
| 100 | 94 | 413 ms | 922 ms |
| 250 | 119 | 3.7 s | 6.4 s |

At 250 the system is saturated: throughput stops rising and waiting grows. A
likely cause is the 32 slots. By **Little's law**, throughput is at most slots
divided by the time each is held: 32 over about 0.25 s is about 128 a second.
That is a hypothesis. Test it by changing the number of slots.

## Faults

`TestChaos` kills servers and workers at random during runs. Then it replays
every event log against the rules: no gaps, no task started before its
dependencies, nothing succeeding twice.

`FLOWFORGE_CHAOS_SEED` replays the same choices. Timing still varies, so a
failure may not reappear.

## Not tested

Database restarts, network partitions, slow disks and clock jumps.
