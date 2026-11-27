-- Zero means no timeout.
ALTER TABLE execution_tasks ADD COLUMN timeout_ms bigint NOT NULL DEFAULT 0
    CHECK (timeout_ms >= 0);
