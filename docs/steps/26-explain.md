# 26: Explain the scheduler

**Goal:** answer "why has this task not started?"

## Contract

`GET /v1/executions/{id}/explain` and `execution explain <id>` mark each task
`blocked` (by what), `ready` (its place in line, and why), or finished, with the
reason. This is Phase 4's exit criterion.

## Design

The explanation is derived from stored state using the **same** scoring and
tie-break as the scheduler. An explanation computed some other way would
eventually disagree with what really happens.

It is honest about its limits: from the database, a server cannot know how busy
another server's worker pool is, and the wording does not claim to.
