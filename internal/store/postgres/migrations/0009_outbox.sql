-- Messages waiting to be published. A row is written in the same transaction as
-- the change it announces, so there is never a change without its message, nor
-- a message without its change.
CREATE TABLE outbox (
    id           bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    execution_id text        NOT NULL,
    seq          bigint      NOT NULL,
    payload      jsonb       NOT NULL,
    created_at   timestamptz NOT NULL DEFAULT clock_timestamp(),
    published_at timestamptz,
    UNIQUE (execution_id, seq)
);

CREATE INDEX outbox_unpublished ON outbox (id) WHERE published_at IS NULL;
