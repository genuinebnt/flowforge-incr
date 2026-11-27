package postgres

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"flowforge/internal/engine"
	"flowforge/internal/jobs"
)

var (
	_ jobs.Queue  = (*Store)(nil)
	_ jobs.Source = (*Store)(nil)
)

// Enqueue implements jobs.Queue.
func (s *Store) Enqueue(ctx context.Context, job engine.Job) (string, error) {
	task, err := json.Marshal(job.Task)
	if err != nil {
		return "", err
	}
	// The task id goes last: it may contain "/".
	id := fmt.Sprintf("%s/%d/%s", job.ExecutionID, job.Attempt, job.Task.ID)
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `
			UPDATE jobs SET status = 'cancelled'
			WHERE execution_id = $1 AND task_id = $2 AND id <> $3 AND status IN ('queued', 'leased')`,
			job.ExecutionID, job.Task.ID, id); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO jobs (id, execution_id, task_id, attempt, task, trace_parent)
			VALUES ($1, $2, $3, $4, $5::jsonb, $6)
			ON CONFLICT (id) DO NOTHING`, id, job.ExecutionID, job.Task.ID, job.Attempt, string(task), job.TraceParent)
		return err
	})
	if err != nil {
		return "", fmt.Errorf("enqueue %s: %w", id, err)
	}
	return id, nil
}

// Result implements jobs.Queue.
func (s *Store) Result(ctx context.Context, id string) (jobs.Result, error) {
	var status, failure string
	if err := s.pool.QueryRow(ctx, `SELECT status, error FROM jobs WHERE id = $1`, id).
		Scan(&status, &failure); err != nil {
		return jobs.Result{}, fmt.Errorf("read job %s: %w", id, err)
	}
	switch status {
	case "done":
		return jobs.Result{Done: true, Failure: failure}, nil
	case "cancelled":
		return jobs.Result{Done: true, Failure: "the job was cancelled"}, nil
	}
	return jobs.Result{}, nil
}

// CancelJob implements jobs.Queue.
func (s *Store) CancelJob(ctx context.Context, id string) error {
	_, err := s.pool.Exec(ctx,
		`UPDATE jobs SET status = 'cancelled' WHERE id = $1 AND status IN ('queued', 'leased')`, id)
	return err
}

// Lease implements jobs.Source.
//
// FOR UPDATE SKIP LOCKED is what makes a table work as a queue: each of many
// workers locks a different row, without waiting for the others. All times are
// the database's, so workers' clocks do not matter.
func (s *Store) Lease(ctx context.Context, worker string, ttl time.Duration) (jobs.Lease, error) {
	// Give up on jobs that have exhausted their deliveries.
	if _, err := s.pool.Exec(ctx, `
		UPDATE jobs SET status = 'done', error = format('the worker was lost %s times', lease_token)
		WHERE status = 'leased' AND lease_expires_at < clock_timestamp() AND lease_token >= $1`,
		jobs.MaxDeliveries); err != nil {
		return jobs.Lease{}, fmt.Errorf("lease: %w", err)
	}
	lease := jobs.Lease{TTL: ttl}
	var task []byte
	err := s.pool.QueryRow(ctx, `
		UPDATE jobs SET status = 'leased', lease_token = lease_token + 1, worker = $1,
			lease_expires_at = clock_timestamp() + $2 * interval '1 millisecond'
		WHERE id = (
			SELECT id FROM jobs
			WHERE status = 'queued' OR (status = 'leased' AND lease_expires_at < clock_timestamp())
			ORDER BY created_at, id
			FOR UPDATE SKIP LOCKED LIMIT 1
		)
		RETURNING id, lease_token, execution_id, attempt, task, trace_parent`, worker, ttl.Milliseconds()).
		Scan(&lease.JobID, &lease.Token, &lease.Job.ExecutionID, &lease.Job.Attempt, &task, &lease.Job.TraceParent)
	if errors.Is(err, pgx.ErrNoRows) {
		return jobs.Lease{}, jobs.ErrNoWork
	}
	if err != nil {
		return jobs.Lease{}, fmt.Errorf("lease: %w", err)
	}
	if err := json.Unmarshal(task, &lease.Job.Task); err != nil {
		return jobs.Lease{}, fmt.Errorf("lease: decode task: %w", err)
	}
	return lease, nil
}

// fenced runs an update that only the current lease holder may make.
func (s *Store) fenced(ctx context.Context, sql string, args ...any) error {
	tag, err := s.pool.Exec(ctx, sql, args...)
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return jobs.ErrLeaseLost
	}
	return nil
}

// Heartbeat implements jobs.Source. A lease that has expired but that nobody
// else has taken may still be extended: the token shows no one has.
func (s *Store) Heartbeat(ctx context.Context, id string, token int64, ttl time.Duration) error {
	return s.fenced(ctx, `
		UPDATE jobs SET lease_expires_at = clock_timestamp() + $3 * interval '1 millisecond'
		WHERE id = $1 AND lease_token = $2 AND status = 'leased'`, id, token, ttl.Milliseconds())
}

// Complete implements jobs.Source. Repeating a completion that already
// succeeded is fine: the reply may have been lost.
func (s *Store) Complete(ctx context.Context, id string, token int64, failure string) error {
	return s.fenced(ctx, `
		UPDATE jobs SET status = 'done', error = $3
		WHERE id = $1 AND lease_token = $2
			AND (status = 'leased' OR (status = 'done' AND error = $3))`, id, token, failure)
}

// JobBacklog reports how many jobs wait for a worker, and how long the oldest
// has waited.
func (s *Store) JobBacklog(ctx context.Context) (count int, oldest time.Duration, err error) {
	var seconds float64
	err = s.pool.QueryRow(ctx, `
		SELECT count(*), coalesce(extract(epoch FROM clock_timestamp() - min(created_at)), 0)::float8
		FROM jobs WHERE status = 'queued'`).Scan(&count, &seconds)
	return count, time.Duration(seconds * float64(time.Second)), err
}
