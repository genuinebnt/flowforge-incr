# 28: Resource-aware scheduling

**Goal:** a task that needs four cores counts as four. This completes Phase 4.

## Contract

A task may set `weight` (default 1). The weights of an execution's running tasks
never exceed `FLOWFORGE_EXECUTION_CAPACITY` (default 8). A task heavier than
the capacity runs alone.

## The two forces

**Backfilling** starts a smaller task when the preferred one does not fit, so
capacity is not wasted. **Starvation** is what happens to the large task if
smaller ones keep arriving. `maxBypass` bounds how often it can be passed over.

Delete that bound and run `TestHeavyTasksAreNotStarved` to see why it exists.

## Limits

The capacity is per execution, not per server or machine, and has one dimension.
Real schedulers pack CPU and memory together, which is much harder.

## Benchmarks

`go test ./internal/engine/ -run '^$' -bench . -benchmem` measures the
scheduling overhead alone. Take a baseline before optimising your port.
