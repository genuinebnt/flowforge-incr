package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"flowforge/internal/engine"
)

// The compiler checks here that Store still satisfies the engine's interface.
var _ engine.Store = (*Store)(nil)

// Every state change is a guarded UPDATE: its WHERE clause names the status it
// expects. If another writer got there first, no row matches and the change is
// refused. The database enforces the state machine even if the caller is wrong.

// changeOne runs a guarded update that must affect exactly one row.
func changeOne(ctx context.Context, tx pgx.Tx, sql string, args ...any) error {
	tag, err := tx.Exec(ctx, sql, args...)
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return engine.ErrConflict
	}
	return nil
}

// inTx runs f in a transaction, so a change is saved completely or not at all.
func (s *Store) inTx(ctx context.Context, action string, f func(pgx.Tx) error) error {
	if err := pgx.BeginFunc(ctx, s.pool, f); err != nil {
		return fmt.Errorf("%s: %w", action, err)
	}
	return nil
}

// StartTask implements engine.Store.
func (s *Store) StartTask(ctx context.Context, id, taskID string) error {
	return s.inTx(ctx, "start task "+taskID, func(tx pgx.Tx) error {
		if err := changeOne(ctx, tx, `
			UPDATE executions SET status = 'running', started_at = coalesce(started_at, now())
			WHERE id = $1 AND status IN ('pending', 'running')`, id); err != nil {
			return err
		}
		return changeOne(ctx, tx, `
			UPDATE execution_tasks
			SET status = 'running', attempts = attempts + 1, started_at = now()
			WHERE execution_id = $1 AND task_id = $2 AND status = 'pending'`, id, taskID)
	})
}

const finishTask = `
	UPDATE execution_tasks SET status = $3, error = $4, finished_at = now()
	WHERE execution_id = $1 AND task_id = $2 AND status = 'running'`

// SucceedTask implements engine.Store.
func (s *Store) SucceedTask(ctx context.Context, id, taskID string) error {
	return s.inTx(ctx, "record success of "+taskID, func(tx pgx.Tx) error {
		return changeOne(ctx, tx, finishTask, id, taskID, engine.Succeeded, "")
	})
}

// FailTask implements engine.Store. The failed task, the skipped tasks and the
// failed execution are one transaction: no reader can see only part of it.
func (s *Store) FailTask(ctx context.Context, id, taskID, reason string) error {
	return s.inTx(ctx, "record failure of "+taskID, func(tx pgx.Tx) error {
		if err := changeOne(ctx, tx, finishTask, id, taskID, engine.Failed, reason); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			UPDATE execution_tasks SET status = 'skipped', finished_at = now()
			WHERE execution_id = $1 AND status = 'pending'`, id); err != nil {
			return err
		}
		return changeOne(ctx, tx, `
			UPDATE executions SET status = 'failed', finished_at = now()
			WHERE id = $1 AND status = 'running'`, id)
	})
}

// Succeed implements engine.Store.
func (s *Store) Succeed(ctx context.Context, id string) error {
	return s.inTx(ctx, "record success of "+id, func(tx pgx.Tx) error {
		return changeOne(ctx, tx, `
			UPDATE executions SET status = 'succeeded',
				started_at = coalesce(started_at, now()), finished_at = now()
			WHERE id = $1 AND status IN ('pending', 'running') AND NOT EXISTS (
				SELECT 1 FROM execution_tasks WHERE execution_id = $1 AND status <> 'succeeded')`, id)
	})
}
