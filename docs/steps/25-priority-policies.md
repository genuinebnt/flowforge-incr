# 25: Priority policies

**Goal:** when workers are scarce, start the most useful ready task first.

## Contract

`FLOWFORGE_SCHEDULING_POLICY` is `critical-path` (default), `in-order` or
`shortest-first`.

## Design

A policy only **orders** ready tasks. It cannot make a blocked task run. That
separation means a bad policy costs time but never correctness.

## What the tests can and cannot claim

Finding the best schedule with limited workers is NP-hard. So the tests check:

- one graph where critical-path-first is strictly better;
- the dependency rules for every policy;
- Graham's bound: any schedule that never idles with work ready is within a
  factor of two of the best;
- that over many random graphs, critical-path-first does no worse in total.

## Think about

Find a graph where critical-path-first loses to another order.
