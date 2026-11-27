# 01: Parse and count

**Goal:** `flowforge validate <file>` reads a workflow and prints `ok: <N> tasks`.

## Why start here

It is the thinnest slice that goes all the way through: arguments, a file, a
typed model and output. Everything later hangs off this path.

## Contract

- Success: `ok: <N> tasks` on stdout, exit 0.
- `depends_on` may be left out. It then means no dependencies.
- Wrong usage or an unreadable file: a message on stderr, exit 1.

## Read in this order

1. `internal/workflow/workflow.go`: the domain model.
2. `internal/cli/cli.go`: one command, with results and diagnostics kept apart.
3. `e2e/harness_test.go`: how the program is tested from outside.

## Worth noticing

`duration_ms` is unsigned. The type rules out negative durations, so no
validation code is needed for them.

## Not yet

Bad input is only lightly handled (step 02), and a misspelled field is silently
ignored (step 03).
