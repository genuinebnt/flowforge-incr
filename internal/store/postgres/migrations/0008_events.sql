-- An append-only record of what happened to each execution.
--
-- seq numbers one execution's events 1, 2, 3, ... with no gaps. It is handed
-- out by incrementing a counter on the execution row, whose row lock makes
-- writers of one execution queue. So a reader that has seen event n can never
-- later find an event numbered n or lower appearing. A database sequence would
-- not promise that: numbers can be committed out of order.
ALTER TABLE executions ADD COLUMN last_event_seq bigint NOT NULL DEFAULT 0;

CREATE TABLE execution_events (
    execution_id text        NOT NULL REFERENCES executions (id) ON DELETE CASCADE,
    seq          bigint      NOT NULL,
    type         text        NOT NULL,
    task_id      text        NOT NULL DEFAULT '',
    detail       text        NOT NULL DEFAULT '',
    attempt      integer     NOT NULL DEFAULT 0,
    occurred_at  timestamptz NOT NULL DEFAULT clock_timestamp(),
    PRIMARY KEY (execution_id, seq)
);
