# 33: Publish to Pub/Sub

**Goal:** other services can subscribe to what happens.

## Contract

`FLOWFORGE_PUBLISHER=pubsub`, with `FLOWFORGE_PUBSUB_PROJECT` and
`FLOWFORGE_PUBSUB_TOPIC`. `PUBSUB_EMULATOR_HOST` points at an emulator.

## Design

- One package knows about Pub/Sub. The rest sees `outbox.Publisher`.
- The **ordering key** is the execution id.
- `event_id` is `<execution>/<seq>`. It stays the same when an event is sent
  again, while the broker's message id does not. Consumers deduplicate on it.
- A failed publish pauses the ordering key, and must be resumed.

## Try it locally

```sh
bin/flowforge-pubsub-dev &
PUBSUB_EMULATOR_HOST=127.0.0.1:8085 FLOWFORGE_PUBLISHER=pubsub \
  FLOWFORGE_PUBSUB_PROJECT=local FLOWFORGE_AUTH=disabled ... bin/flowforge-server
```

The tests use Google's in-memory fake. **Nothing here has been run against the
real service.**

## Port note

Check which Pub/Sub client libraries exist for Rust, and who maintains them,
before you commit to one. Any broker with ordered, at-least-once delivery
teaches the same lessons.
