# 27: Downstream impact

**Goal:** before changing a task, see what depends on it and what a delay costs.

## Contract

`GET /v1/workflows/{id}/impact?task=T&delay_ms=N`

## Design

- Reachability is a breadth-first search: mark a node when it is **queued**, not
  when it is taken, or it can be queued many times.
- The delay needs no second analysis: it is `delay - slack`, never below zero.
  The test proves that against a full recalculation.
- The task is a query parameter, since a task id may contain `/`.

## Think about

Answering this for **every** task at once is the transitive closure. How would
bit sets help, and what would it cost in memory for 20,000 tasks?
