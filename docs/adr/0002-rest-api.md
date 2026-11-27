# 0002. REST for commands and queries

Status: accepted. Written after the fact, from the code in this repository.

## Context

Clients are a command line and other programs.

## Decision

Resources over HTTP and JSON under /v1, with stable error codes, cursors, If-Match and idempotency keys. gRPC is not used: the one internal protocol is three small calls.

## Consequences

Any tool can call it. The OpenAPI description is maintained by hand, and tests check only its routes and error codes, not its shapes.
