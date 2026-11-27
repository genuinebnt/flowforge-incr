-- Cancellation is a request that any process may record. Only the execution's
-- owner acts on it, so status still has a single writer.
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
