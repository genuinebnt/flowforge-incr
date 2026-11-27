-- Cancellation is a request recorded by any process. Only the execution's owner
-- acts on it, so there is still a single writer of status.
ALTER TABLE executions ADD COLUMN cancel_requested_at timestamptz;

ALTER TABLE executions DROP CONSTRAINT executions_status_check;
ALTER TABLE executions DROP CONSTRAINT executions_check;
ALTER TABLE executions ADD CONSTRAINT executions_status_check
    CHECK (status IN ('pending', 'running', 'succeeded', 'failed', 'cancelled'));
ALTER TABLE executions ADD CONSTRAINT executions_finished_check
    CHECK ((finished_at IS NOT NULL) = (status IN ('succeeded', 'failed', 'cancelled')));

ALTER TABLE execution_tasks DROP CONSTRAINT execution_tasks_status_check;
ALTER TABLE execution_tasks ADD CONSTRAINT execution_tasks_status_check
    CHECK (status IN ('pending', 'running', 'succeeded', 'failed', 'skipped', 'cancelled'));

CREATE INDEX executions_by_workflow ON executions (workflow_id, id);

-- A key is scoped to the caller, so callers cannot see each other's keys.
CREATE TABLE idempotency_keys (
    principal    text        NOT NULL,
    key          text        NOT NULL,
    request_hash bytea       NOT NULL,
    execution_id text        NOT NULL REFERENCES executions (id) ON DELETE CASCADE
                 DEFERRABLE INITIALLY DEFERRED,
    created_at   timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (principal, key)
);
