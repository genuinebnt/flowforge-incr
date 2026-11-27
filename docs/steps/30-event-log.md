# 30: An event log

**Goal:** keep what happened, not only how things stand now.

## Contract

`GET /v1/executions/{id}/events?after=N` returns events in order.

## Two guarantees, and where they come from

1. **The log matches the state.** An event is written in the same transaction as
   the change it describes.
2. **Each execution has one gapless order.** The number comes from a counter on
   the execution row, and the row lock makes writers take turns.

Why not a database sequence? Two transactions can take numbers 5 and 6 and
commit 6 first. A reader that saw 6 would then never look for 5.

There is no order **between** executions, and none is promised.

## Not event sourcing

The tables remain the source of truth, and events describe them. In event
sourcing it is the other way round: state is rebuilt from events.

## Read

`internal/event/event.go` (the contract) and
`internal/store/postgres/events.go`.
