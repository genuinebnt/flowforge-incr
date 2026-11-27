# 12: The command line becomes an API client

**Goal:** the command line uses only the public API.

## Why now

A command line with database access skips the API's rules, and it breaks when
the schema changes. Making it a client also proves the API is complete enough to
use.

## Contract

- `FLOWFORGE_API_URL` points at the server.
- `workflow create|list|get`, `run <id> [--wait]`, `execution list|get`
- `validate` and `order` still work offline.
- `execution resume` and `recover` are gone: the server recovers by itself.

## Worth copying

- A client timeout. Go's default HTTP client has none.
- 4xx and 5xx become errors that keep the server's `code`.
- `IsRetryable` separates "try again" from "your request is wrong".
- Escaping ids in URL paths.

## Removed tests

The tests for steps 08 and 09 drove the database through the command line. Their
behaviour is now covered through the server by the step 11 tests.
