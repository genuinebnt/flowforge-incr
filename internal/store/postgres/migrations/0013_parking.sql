-- A parked execution has nothing to do until this time, so no server needs to
-- own it.
ALTER TABLE executions ADD COLUMN wake_at timestamptz;
