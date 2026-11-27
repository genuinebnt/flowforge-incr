# 47: Infrastructure as code and CI

**Goal:** the deployment and the checks are code that can be reviewed.

## What is here

- `deploy/terraform/`: Cloud Run services and worker pools, Cloud SQL on a
  private network, Pub/Sub, Secret Manager, one identity per service.
- `.github/workflows/ci.yml`: lint, tests with PostgreSQL, fuzzing, Terraform
  checks, alert tests and an image build.

## Status: validated, never run

`terraform fmt` and `validate` pass, and `actionlint` accepts the workflow.
**Nothing was planned or applied against Google Cloud, and the workflow has
never run**, because this repository has no remote. `validate` checks syntax and
types, not whether the cloud accepts the result.

Before real use: configure remote state, check `trusted_proxies` (see
`variables.tf`), put a load balancer or domain in front, and review costs.

## Later fixes

A review after the last step found problems that `validate` could not: no Cloud
SQL edition was set, the server could open more database connections than the
database allows, and servers could start before the database existed. The files
on `master` are fixed. `deploy/README.md` there explains how to use them.

## Decisions worth studying

- The server is deployed **twice** because Cloud Run routes to one port.
- The dispatcher needs `min_instance_count = 1` and `cpu_idle = false`.
- Workers are a **worker pool**, since they serve no requests.
- The worker identity has **no database access**.
- No transaction-mode pooler: ownership needs real sessions.
