# 19: Describe the API

**Goal:** `GET /v1/openapi.json` documents the API. This completes Phase 2.

## Design

The description is written by hand and compiled into the server. Two tests stop
it drifting: it must list exactly the routes the server has, and exactly the
error codes the code defines. To make the first possible, the routes became a
table.

These tests do **not** check request or response shapes against the schemas.

## Think about

Generating the description from code avoids drift. Writing it first makes it a
design tool. Which would you choose for your port, and why?
