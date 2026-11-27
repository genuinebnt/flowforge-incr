# 05: Cycle detection

**Goal:** a workflow with a cycle is rejected, and the message shows the cycle.

## Why now

This is the rule that makes the graph a DAG. Without it, some task would wait
for itself and the workflow could never finish.

## Contract

`cycle detected ...` for self-dependencies, rings of any size, and cycles that
sit next to valid tasks. Valid graphs, diamonds included, still pass.

## Design

- A new package, `internal/dag`, works only on integers.
- Kahn's algorithm: repeatedly take a task with nothing left to wait for. If
  some tasks are never taken, there is a cycle.
- `findCycle` then walks the leftovers to produce a concrete path.

## Testing idea worth copying

`TestSortArbitraryGraphs` never says what the answer should be for a particular
graph. It checks the evidence: a returned order must respect every edge, and a
returned cycle must consist of real edges.

## Think about

How would you detect cycles with depth-first search and three colours? What
would you have to change so that 20,000 tasks in a chain do not overflow?
