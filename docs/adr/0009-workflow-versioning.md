# 0009. How versions affect executions

Status: accepted. Written after the fact, from the code in this repository.

## Context

Definitions change while executions run.

## Decision

Versions never change. An execution copies its tasks and order when created. Updates require the version being replaced.

## Consequences

A running execution is never altered by an edit. Task rows are copied per execution, which costs storage. There is no way to move an execution to a newer version.
