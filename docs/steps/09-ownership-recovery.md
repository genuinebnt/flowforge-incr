# 09: Ownership and recovery

**Goal:** after a crash, another process finishes the work. While the first
process is alive, nobody else can touch it. This completes Phase 1.

## The problem

An execution says `running`. Is its owner dead, or just slow? Guessing wrong
means either work stuck forever, or two processes running it at once.

## Contract

- `execution resume <id>` continues one execution.
- `recover` continues every unfinished one.
- Both refuse an execution that another live process owns.
- Recorded successes never run again. The interrupted task does, and its
  `attempts` shows that.

## Design

- The owner takes a PostgreSQL **session advisory lock**.
- All writes go through the **same connection** that holds the lock. If the
  connection dies, the lock is freed, and the old owner can no longer write.
- So no timeout has to be guessed, and no fencing token is needed. Step 35
  shows what changes when owner and database are further apart.
- Tasks run **at least once**. A crash between doing the work and saving the
  result repeats the task, so real effects must be idempotent.

## Read

1. `internal/engine/engine.go`: `Store` became `Claim`. Diff it against step 08.
2. `internal/store/postgres/claim.go`: the comment on `claim` is the key idea.
3. `e2e/s09_recovery_test.go`: kills a live process and checks what survives.

## Think about

- What breaks if a connection pooler hands your session to someone else?
- The lock is freed when the server notices the connection is gone. When might
  that take a long time?
