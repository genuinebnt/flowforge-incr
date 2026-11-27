# 21: A worker pool and backpressure

**Goal:** the whole server runs at most `FLOWFORGE_WORKERS` tasks at once.

## Why now

A limit per execution does not protect the machine: 100 executions times 4 tasks
is 400 tasks. The server needs one shared bound.

## Three limits, three jobs

| Setting | Bounds |
|---|---|
| `FLOWFORGE_MAX_EXECUTIONS` | executions this server owns |
| `FLOWFORGE_MAX_PARALLEL_TASKS` | tasks of one execution |
| `FLOWFORGE_WORKERS` | tasks in the whole server |

## The idea that matters

**Waiting for a slot and waiting for results are one `select`.** If the
coordinator blocked just on the pool, it could not save finished work.

**Backpressure** here means work that cannot run stays as data in the plan or
the database. Nothing queues up goroutines.

## Port note

A permit that releases itself when dropped removes a whole class of leaks.
`TestSharedPoolBoundsAllExecutions` checks for leaked slots.
