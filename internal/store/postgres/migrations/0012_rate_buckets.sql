-- Token buckets shared by all servers. Losing them only means that limits start
-- full again, so the table skips the write-ahead log for speed.
CREATE UNLOGGED TABLE rate_buckets (
    key        text PRIMARY KEY,
    tokens     double precision NOT NULL,
    allowed    boolean          NOT NULL, -- the outcome of the last request
    updated_at timestamptz      NOT NULL
);
