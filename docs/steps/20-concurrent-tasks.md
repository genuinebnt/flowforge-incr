# 20: Run independent tasks together

**Goal:** tasks that do not depend on each other run at the same time. This
begins Phase 3.

## Contract

- A task starts only after all of its dependencies have succeeded.
- At most `FLOWFORGE_MAX_PARALLEL_TASKS` (default 4) run per execution.
- One failure cancels the tasks still running and skips the rest.

## The design to understand before porting

One **coordinator** owns all state. **Workers** only run a task and report back.
No locks, and the database connection is never shared.

Then read for these four details:

1. Dependents are released only after the success is **saved**.
2. The results channel is large enough that no worker ever blocks.
3. A deferred function stops and **waits for every worker** on every exit path.
4. When interrupted, workers that still succeed are recorded.

## Tests to study

`TestConcurrencyInvariants` never predicts an exact schedule. It checks the
promises on 300 random graphs, with a fake clock. With no effective limit the
run must take exactly the longest path, which only real overlap can achieve.

## Port note

In Rust, dropping a future does not run its cleanup code. Decide how your
coordinator waits for cancelled jobs.
