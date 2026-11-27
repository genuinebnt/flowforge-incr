-- A row is one immutable version of a workflow definition.
CREATE TABLE workflows (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name       text        NOT NULL,
    version    integer     NOT NULL CHECK (version > 0),
    definition jsonb       NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (name, version)
);

-- An execution is pinned to the version that existed when it was created.
CREATE TABLE executions (
    id          text PRIMARY KEY,
    workflow_id bigint      NOT NULL REFERENCES workflows (id),
    status      text        NOT NULL DEFAULT 'pending'
                CHECK (status IN ('pending', 'running', 'succeeded', 'failed')),
    created_at  timestamptz NOT NULL DEFAULT now(),
    started_at  timestamptz,
    finished_at timestamptz,
    CHECK ((finished_at IS NOT NULL) = (status IN ('succeeded', 'failed')))
);

CREATE INDEX executions_unfinished ON executions (created_at, id)
    WHERE status IN ('pending', 'running');

-- position is fixed at creation, so a resumed execution keeps its order even if
-- a later release breaks ties differently.
CREATE TABLE execution_tasks (
    execution_id text        NOT NULL REFERENCES executions (id) ON DELETE CASCADE,
    task_id      text        NOT NULL,
    position     integer     NOT NULL,
    duration_ms  bigint      NOT NULL CHECK (duration_ms >= 0),
    depends_on   text[]      NOT NULL,
    status       text        NOT NULL DEFAULT 'pending'
                 CHECK (status IN ('pending', 'running', 'succeeded', 'failed', 'skipped')),
    attempts     integer     NOT NULL DEFAULT 0,
    error        text        NOT NULL DEFAULT '',
    started_at   timestamptz,
    finished_at  timestamptz,
    PRIMARY KEY (execution_id, task_id),
    UNIQUE (execution_id, position)
);
