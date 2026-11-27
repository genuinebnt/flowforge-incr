-- Recovery looks only for unfinished executions. A partial index stays small
-- however much finished history builds up.
CREATE INDEX executions_unfinished ON executions (created_at, id)
    WHERE status IN ('pending', 'running');
