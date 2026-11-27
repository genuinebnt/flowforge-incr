# 0004. Pub/Sub for events, Cloud Tasks only for timers

Status: accepted. Written after the fact, from the code in this repository.

## Context

Both deliver messages, and they solve different problems.

## Decision

Pub/Sub announces facts to any number of subscribers. Cloud Tasks could call one endpoint at a chosen time, needed only if no server runs to poll. Workers pull jobs from PostgreSQL.

## Consequences

The Terraform keeps one server instance running and so creates no task queue. The job queue costs polling queries, and gains one transactional store to reason about.
