-- The W3C traceparent of the request that caused the work. Work happens later,
-- maybe on another machine, so the trace context has to be stored with it.
ALTER TABLE executions ADD COLUMN trace_parent text NOT NULL DEFAULT '';
ALTER TABLE jobs       ADD COLUMN trace_parent text NOT NULL DEFAULT '';
