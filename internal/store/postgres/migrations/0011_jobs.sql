-- Work handed to workers. One row per attempt at one task.
CREATE TABLE jobs (
    id               text PRIMARY KEY,   -- execution/attempt/task
    execution_id     text        NOT NULL REFERENCES executions (id) ON DELETE CASCADE,
    task_id          text        NOT NULL,
    attempt          integer     NOT NULL,
    task             jsonb       NOT NULL,
    status           text        NOT NULL DEFAULT 'queued'
                     CHECK (status IN ('queued', 'leased', 'done', 'cancelled')),
    -- Increases every time the job is leased. A write must present the current
    -- value, which shuts out every earlier holder.
    lease_token      bigint      NOT NULL DEFAULT 0,
    lease_expires_at timestamptz,
    worker           text        NOT NULL DEFAULT '',
    error            text        NOT NULL DEFAULT '',
    created_at       timestamptz NOT NULL DEFAULT clock_timestamp()
);

CREATE INDEX jobs_available ON jobs (created_at) WHERE status IN ('queued', 'leased');
CREATE INDEX jobs_by_task ON jobs (execution_id, task_id);
