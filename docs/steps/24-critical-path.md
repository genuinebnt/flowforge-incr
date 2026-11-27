# 24: The critical path

**Goal:** say how fast a workflow could possibly run, and which tasks decide it.
This begins Phase 4.

## Contract

`GET /v1/workflows/{id}/analysis` and `workflow analyze <id>` report the
shortest possible running time, the total work, one critical path, and each
task's earliest start, latest start and slack.

## The dynamic programming

Read the comment on `Analyze`. One forward pass and one backward pass over the
topological order give everything.

Notice what topological order buys: every value you need has already been
computed. No recursion, no memo table.

## Test to study

`TestAnalyzeAgainstAllPaths` compares with brute force over every path in 3,000
small graphs. An exponential but obvious program makes a fine judge.

## Think about

- These times assume unlimited workers. What changes with two? That question is
  much harder, and step 25 only approximates it.
- Why must the additions saturate?
