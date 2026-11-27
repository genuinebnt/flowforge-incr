# 04: References must resolve

**Goal:** reject duplicate ids and dependencies that name no task.

## Why now

The graph work in the next step assumes every edge has two real ends. Checking
that first keeps the graph code free of "what if it is missing" branches.

## Contract

- `unknown dependency: <id> ...` and `duplicate task id: <id>`.
- With several problems, the same one is reported however the file is ordered.

## Design

A new type, `*Workflow`, can only be made by `Compile`. Holding one proves the
checks passed.

## Think about

`validate` stops at the first problem. A compiler usually reports many. What
would it take to collect them all, and when would that be worth it?
