# Runbooks

One section per alert in `deploy/observability/alerts.yml`. Start with what to
check; change things only after you know what is wrong.

Queries below run against the FlowForge database. Use a read-only login.

## ApiErrorRatioHigh

**Means:** more than 5% of requests get a 5xx.

1. Which route? Break `flowforge_http_requests_total` down by `route`, `status`.
2. Find a failing request's `request_id`, then search the server logs for it.
   The cause is logged, even though the caller only sees `internal error`.
3. 503 `timeout` points at a slow database. 503 on `/readyz` only means a
   server is draining.
4. If it began with a deploy, roll back first and investigate afterwards.

## JobsNotBeingTaken

**Means:** a job has waited over a minute.

1. Are workers running and healthy? Check their logs for `lease failed`.
2. `401` there means the service keys do not match, or clocks differ by more
   than the token's leeway.
3. All workers busy? `sum(flowforge_tasks_running)` near the total concurrency
   means you need more workers.

```sql
SELECT status, worker, count(*), min(created_at) FROM jobs
WHERE status IN ('queued', 'leased') GROUP BY 1, 2;
```

## OutboxStuck

**Means:** events are not reaching the broker. **State is safe**: they wait in
the table.

1. Server logs show `publish failed; will retry` with the reason.
2. Usual causes: permissions, a missing topic, or the broker being down.
3. One message that can never be published blocks all behind it:

```sql
SELECT id, execution_id, seq, payload FROM outbox
WHERE published_at IS NULL ORDER BY id LIMIT 3;
```

Only after understanding why, and recording it, set that row's `published_at`.
Consumers will then never receive that event.

## TaskFailureRatioHigh

**Means:** many task attempts fail. The system may be working correctly.

```sql
SELECT error, count(*) FROM execution_tasks
WHERE status = 'failed' AND finished_at > now() - interval '1 hour'
GROUP BY 1 ORDER BY 2 DESC LIMIT 10;
```

`the worker was lost 5 times` suggests a task that crashes its worker.

## ServerDown

1. Did it exit? The last log line says why, often configuration.
2. Other servers take over its executions automatically. No cleanup is needed.

## Dead letters (no alert yet)

```sql
SELECT consumer, event_id, reason, created_at FROM dead_letters ORDER BY id DESC LIMIT 20;
```

To process one again after a fix, publish its payload again and delete its rows
from `dead_letters` and `consumer_failures`. The inbox prevents double effects.

## An execution looks stuck

1. `flowforge execution explain <id>` says what each task is waiting for.
2. `flowforge execution get <id>`: is a cancellation requested?
3. Who owns it? No row means no server does:

```sql
SELECT a.pid, a.client_addr, a.backend_start FROM pg_locks l
JOIN pg_stat_activity a USING (pid), (SELECT hashtextextended('<id>', 0) AS k) key
WHERE l.locktype = 'advisory' AND l.objsubid = 1
  AND l.classid::bigint = ((k >> 32) & 4294967295) AND l.objid::bigint = (k & 4294967295);
```

If a vanished machine still holds it, `pg_terminate_backend(pid)` frees it.
Terminating a **live** owner's session is safe for stored state, but its running
tasks may run again.

## Deploy and roll back

- Migrations run at startup and only go forward. Old code must keep working with
  the new schema: add first, remove in a later release.
- Rolling back means deploying the previous image, not undoing migrations.
- **Not guaranteed here:** these migrations were not tested for compatibility
  between old and new servers running together.
