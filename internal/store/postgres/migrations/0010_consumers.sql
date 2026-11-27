-- The inbox: which events each consumer has already processed. It is the
-- consumer's counterpart of the outbox.
--
-- In a larger system a consumer would keep these tables in its own database.
CREATE TABLE inbox (
    consumer     text        NOT NULL,
    event_id     text        NOT NULL,
    processed_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (consumer, event_id)
);

CREATE TABLE consumer_failures (
    consumer text    NOT NULL,
    event_id text    NOT NULL,
    attempts integer NOT NULL,
    PRIMARY KEY (consumer, event_id)
);

-- Messages that were given up on, kept for a person to look at.
CREATE TABLE dead_letters (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    consumer   text        NOT NULL,
    event_id   text        NOT NULL,
    payload    bytea       NOT NULL,
    reason     text        NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (consumer, event_id)
);

CREATE TABLE audit_log (
    execution_id text        NOT NULL,
    seq          bigint      NOT NULL,
    type         text        NOT NULL,
    task_id      text        NOT NULL,
    detail       text        NOT NULL,
    occurred_at  timestamptz NOT NULL,
    recorded_at  timestamptz NOT NULL DEFAULT now()
);
-- Deliberately no unique constraint: a duplicate here would mean the inbox
-- failed, and the tests check for that.
CREATE INDEX audit_log_by_execution ON audit_log (execution_id, seq);
