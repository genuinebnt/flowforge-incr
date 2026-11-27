package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"flowforge/internal/engine"
	"flowforge/internal/event"
)

// emit appends an event inside the transaction that makes the change it
// describes. Both are saved or neither is: the log can never claim something
// that did not happen, or miss something that did.
//
// Incrementing the counter locks the execution row until commit, which is what
// puts one execution's events in a single order.
func emit(ctx context.Context, tx pgx.Tx, executionID string, kind event.Type, e event.Event) error {
	// One statement: number the event, log it and queue it for publishing.
	_, err := tx.Exec(ctx, `
		WITH next AS (
			UPDATE executions SET last_event_seq = last_event_seq + 1
			WHERE id = $1 RETURNING last_event_seq
		), logged AS (
			INSERT INTO execution_events (execution_id, seq, type, task_id, detail, attempt)
			SELECT $1, last_event_seq, $2, $3, $4, $5 FROM next
			RETURNING *
		)
		INSERT INTO outbox (execution_id, seq, payload)
		SELECT execution_id, seq, jsonb_strip_nulls(jsonb_build_object(
			'version', $6::int, 'execution_id', execution_id, 'seq', seq, 'type', type,
			'task_id', nullif(task_id, ''), 'detail', nullif(detail, ''),
			'attempt', nullif(attempt, 0), 'at', occurred_at))
		FROM logged`,
		executionID, string(kind), e.TaskID, e.Detail, e.Attempt, event.SchemaVersion)
	if err != nil {
		return fmt.Errorf("record event %s: %w", kind, err)
	}
	return nil
}

// closeTasks moves every unfinished task to its final status, running ones to
// cancelled and pending ones to skipped, and records an event for each.
func closeTasks(ctx context.Context, tx pgx.Tx, executionID string) error {
	rows, err := tx.Query(ctx, `
		WITH closed AS (
			UPDATE execution_tasks
			SET status = CASE status WHEN 'running' THEN 'cancelled' ELSE 'skipped' END,
				finished_at = now(), next_attempt_at = NULL
			WHERE execution_id = $1 AND status IN ('pending', 'running')
			RETURNING task_id, status, position
		)
		SELECT task_id, status FROM closed ORDER BY position`, executionID)
	if err != nil {
		return err
	}
	type closed struct{ Task, Status string }
	// Read all rows before writing: one connection cannot do both at once.
	tasks, err := pgx.CollectRows(rows, pgx.RowToStructByPos[closed])
	if err != nil {
		return err
	}
	for _, t := range tasks {
		kind := event.TaskSkipped
		if t.Status == string(engine.Cancelled) {
			kind = event.TaskCancelled
		}
		if err := emit(ctx, tx, executionID, kind, event.Event{TaskID: t.Task}); err != nil {
			return err
		}
	}
	return nil
}

// Events returns up to limit events with a sequence number above after, in
// order. It returns ErrNotFound for an unknown execution, so that "no events
// yet" and "no such execution" differ.
func (s *Store) Events(ctx context.Context, executionID string, after int64, limit int) ([]event.Event, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT $4::int, execution_id, seq, type, task_id, detail, attempt, occurred_at
		FROM execution_events WHERE execution_id = $1 AND seq > $2
		ORDER BY seq LIMIT $3`, executionID, after, limit, event.SchemaVersion)
	if err != nil {
		return nil, fmt.Errorf("read events: %w", err)
	}
	events, err := pgx.CollectRows(rows, pgx.RowToStructByPos[event.Event])
	if err != nil {
		return nil, fmt.Errorf("read events: %w", err)
	}
	if len(events) == 0 {
		var exists bool
		if err := s.pool.QueryRow(ctx,
			`SELECT EXISTS (SELECT 1 FROM executions WHERE id = $1)`, executionID).Scan(&exists); err != nil {
			return nil, fmt.Errorf("read events: %w", err)
		}
		if !exists {
			return nil, fmt.Errorf("execution %q %w", executionID, engine.ErrNotFound)
		}
	}
	return events, nil
}
