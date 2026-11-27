# 32: The transactional outbox

**Goal:** other services hear about every change, even across crashes.

## The problem

"Save, then publish" loses the message if the process dies in between.
"Publish, then save" announces things that never happened.

## The pattern

Save the change **and** the message in one transaction. A relay publishes from
the table afterwards.

## What it guarantees

| | |
|---|---|
| No lost messages | yes |
| No false messages | yes |
| Order within an execution | yes |
| Order across executions | no |
| Exactly once | **no**, at least once |

## Two traps worth understanding

1. **Do not use an id cursor** to find unpublished rows. Commit order differs
   from id order.
2. **Several relays reorder messages.** Hence one active relay, chosen by a
   lock, with others standing by.

## Set it up

`FLOWFORGE_PUBLISHER=stderr` prints the messages. Step 33 uses Pub/Sub.

## Think about

Published rows are never deleted here. How would you clean them up safely?
