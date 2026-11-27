# 0010. What ordering is guaranteed

Status: accepted. Written after the fact, from the code in this repository.

## Context

Consumers and clients need to know what they may assume.

## Decision

Within one execution, events have one gapless order, kept by the stream, the outbox relay and Pub/Sub ordering keys. Between executions there is no guarantee.

## Consequences

Consumers can rebuild one execution's history. They must tolerate repeats. Dead-lettering a message leaves a gap in that execution's history for that consumer.
