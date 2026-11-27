ALTER TABLE execution_tasks
    ADD COLUMN max_attempts  integer NOT NULL DEFAULT 1 CHECK (max_attempts >= 1),
    ADD COLUMN backoff_ms    bigint  NOT NULL DEFAULT 0 CHECK (backoff_ms >= 0),
    ADD COLUMN fail_attempts integer NOT NULL DEFAULT 0 CHECK (fail_attempts >= 0),
    -- Set while a failed task waits to be tried again.
    ADD COLUMN next_attempt_at timestamptz;
