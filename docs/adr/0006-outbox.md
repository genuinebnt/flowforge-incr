# 0006. A transactional outbox

Status: accepted. Written after the fact, from the code in this repository.

## Context

A state change and its announcement cannot be made atomic across a database and a broker.

## Decision

Write the message with the change; one relay publishes in order and marks it sent.

## Consequences

No lost or false events, at the price of duplicates and a single active publisher. A message that cannot be published blocks the rest, which an alert watches. Rows are not cleaned up.
