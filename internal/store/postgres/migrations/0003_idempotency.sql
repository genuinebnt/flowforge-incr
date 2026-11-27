-- A key is scoped to a caller, so callers cannot see or collide with each
-- other's keys. The reference is checked at commit time, because the key row is
-- written before the execution it points to.
CREATE TABLE idempotency_keys (
    principal    text        NOT NULL,
    key          text        NOT NULL,
    request_hash bytea       NOT NULL,
    execution_id text        NOT NULL REFERENCES executions (id) ON DELETE CASCADE
                 DEFERRABLE INITIALLY DEFERRED,
    created_at   timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (principal, key)
);
