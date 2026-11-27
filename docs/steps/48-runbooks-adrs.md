# 48: Runbooks and decision records

**Goal:** someone else can operate this system and understand why it is built
this way. This completes Phase 7.

- `docs/runbooks.md`: one section per alert, plus stuck executions and dead
  letters. A test checks each alert has one.
- `docs/adr/`: the ten decisions listed in section 16 of `flowforge.md`.

The runbook steps were written from the code and **have not been exercised in a
real incident**. The ownership query is worth trying against a running system.

## Exercise

Break something with `compose.full.yaml` (stop `pubsub`, or all workers), wait
for the symptom, and follow the runbook. Fix whatever it gets wrong.
