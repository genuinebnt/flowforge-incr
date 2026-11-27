ALTER TABLE execution_tasks ADD COLUMN weight integer NOT NULL DEFAULT 1 CHECK (weight >= 1);
