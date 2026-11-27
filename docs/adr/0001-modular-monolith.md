# 0001. Start as a modular monolith

Status: accepted. Written after the fact, from the code in this repository.

## Context

The domain boundaries and failure modes were unknown at the start.

## Decision

One program with packages that depend in one direction. A service is extracted only for a concrete need: workers for independent scaling and no database access (step 36); the gateway as the front door (step 38); the audit consumer to isolate a downstream effect (step 34).

## Consequences

Refactoring stayed cheap while the design moved. The server still holds the API and the scheduler, so they scale together. Splitting them would need a reason that does not exist yet.
