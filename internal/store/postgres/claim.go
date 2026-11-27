package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"flowforge/internal/engine"
	"flowforge/internal/event"
)

var _ engine.Store = (*Store)(nil)

const releaseTimeout = 5 * time.Second

// claim owns an execution through a session advisory lock. Every write goes
// through the connection that holds the lock. PostgreSQL drops the lock when
// that connection ends, so a dead owner frees the execution, and an owner that
// has lost the lock has also lost its means of writing. No lease or fencing
// token is needed while all writes stay on this connection.
//
// This requires a real session per connection: it does not work behind a
// pooler in transaction mode.
type claim struct {
	conn *pgxpool.Conn
	exec engine.Execution
}

// Claim implements engine.Store.
func (s *Store) Claim(ctx context.Context, id string) (engine.Claim, error) {
	conn, err := s.pool.Acquire(ctx)
	if err != nil {
		return nil, fmt.Errorf("claim execution: %w", err)
	}
	var locked bool
	if err := conn.QueryRow(ctx,
		`SELECT pg_try_advisory_lock(hashtextextended($1, 0))`, id).Scan(&locked); err != nil {
		discard(conn) // the lock may or may not have been taken
		return nil, fmt.Errorf("claim execution: %w", err)
	}
	if !locked {
		conn.Release()
		return nil, fmt.Errorf("claim %s: %w", id, engine.ErrBusy)
	}

	c := &claim{conn: conn, exec: engine.Execution{ID: id}}
	// Read only after locking, so no other owner can change what we see.
	exec, err := readExecution(ctx, conn, id)
	if err != nil {
		c.Release()
		return nil, err
	}
	c.exec = exec
	return c, nil
}

func (c *claim) Execution() engine.Execution { return c.exec }

// Release unlocks. If that fails the connection is closed, which also unlocks.
// Calls after the first do nothing.
func (c *claim) Release() {
	if c.conn == nil {
		return
	}
	conn := c.conn
	c.conn = nil
	ctx, cancel := context.WithTimeout(context.Background(), releaseTimeout)
	defer cancel()
	var unlocked bool
	err := conn.QueryRow(ctx,
		`SELECT pg_advisory_unlock(hashtextextended($1, 0))`, c.exec.ID).Scan(&unlocked)
	if err != nil || !unlocked {
		discard(conn)
		return
	}
	conn.Release()
}

// discard closes a connection instead of returning it to the pool.
func discard(conn *pgxpool.Conn) {
	ctx, cancel := context.WithTimeout(context.Background(), releaseTimeout)
	defer cancel()
	_ = conn.Hijack().Close(ctx) // the server unlocks even if this fails
}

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

func (c *claim) inTx(ctx context.Context, action string, f func(pgx.Tx) error) error {
	if err := pgx.BeginFunc(ctx, c.conn, f); err != nil {
		return fmt.Errorf("%s: %w", action, err)
	}
	return nil
}

// StartTask implements engine.Claim.
func (c *claim) StartTask(ctx context.Context, taskID string) error {
	return c.inTx(ctx, "start task "+taskID, func(tx pgx.Tx) error {
		// FOR UPDATE orders this against a concurrent cancellation request.
		var cancelRequested bool
		if err := tx.QueryRow(ctx,
			`SELECT cancel_requested_at IS NOT NULL FROM executions WHERE id = $1 FOR UPDATE`,
			c.exec.ID).Scan(&cancelRequested); err != nil {
			return err
		}
		if cancelRequested {
			return engine.ErrCancelRequested
		}
		var firstStart bool
		if err := tx.QueryRow(ctx,
			`SELECT status = 'pending' FROM executions WHERE id = $1`, c.exec.ID).Scan(&firstStart); err != nil {
			return err
		}
		if err := changeOne(ctx, tx, `
			UPDATE executions SET status = 'running', started_at = coalesce(started_at, now()), wake_at = NULL
			WHERE id = $1 AND status IN ('pending', 'running')`, c.exec.ID); err != nil {
			return err
		}
		if firstStart {
			if err := emit(ctx, tx, c.exec.ID, event.ExecutionStarted, event.Event{}); err != nil {
				return err
			}
		}
		var attempt int
		err := tx.QueryRow(ctx, `
			UPDATE execution_tasks
			SET status = 'running', attempts = attempts + 1, started_at = now(),
				error = '', finished_at = NULL, next_attempt_at = NULL
			WHERE execution_id = $1 AND task_id = $2 AND status IN ('pending', 'running')
			RETURNING attempts`, c.exec.ID, taskID).Scan(&attempt)
		if errors.Is(err, pgx.ErrNoRows) {
			return engine.ErrConflict
		}
		if err != nil {
			return err
		}
		return emit(ctx, tx, c.exec.ID, event.TaskStarted, event.Event{TaskID: taskID, Attempt: attempt})
	})
}

// Cancel implements engine.Claim.
func (c *claim) Cancel(ctx context.Context) error {
	return c.inTx(ctx, "cancel "+c.exec.ID, func(tx pgx.Tx) error {
		if err := changeOne(ctx, tx, `
			UPDATE executions SET status = 'cancelled', finished_at = now(),
				cancel_requested_at = coalesce(cancel_requested_at, now())
			WHERE id = $1 AND status IN ('pending', 'running')`, c.exec.ID); err != nil {
			return err
		}
		if err := closeTasks(ctx, tx, c.exec.ID); err != nil {
			return err
		}
		return emit(ctx, tx, c.exec.ID, event.ExecutionCancelled, event.Event{})
	})
}

const finishTask = `
	UPDATE execution_tasks SET status = $3, error = $4, finished_at = now()
	WHERE execution_id = $1 AND task_id = $2 AND status = 'running'`

// SucceedTask implements engine.Claim.
func (c *claim) SucceedTask(ctx context.Context, taskID string) error {
	return c.inTx(ctx, "record success of "+taskID, func(tx pgx.Tx) error {
		if err := changeOne(ctx, tx, finishTask, c.exec.ID, taskID, engine.Succeeded, ""); err != nil {
			return err
		}
		return emit(ctx, tx, c.exec.ID, event.TaskSucceeded, event.Event{TaskID: taskID})
	})
}

// Park implements engine.Claim.
func (c *claim) Park(ctx context.Context, delay time.Duration) error {
	return c.inTx(ctx, "park "+c.exec.ID, func(tx pgx.Tx) error {
		return changeOne(ctx, tx, `
			UPDATE executions SET wake_at = clock_timestamp() + $2 * interval '1 millisecond'
			WHERE id = $1 AND status = 'running'`, c.exec.ID, delay.Milliseconds())
	})
}

// RetryTask implements engine.Claim.
func (c *claim) RetryTask(ctx context.Context, taskID, reason string, delay time.Duration) error {
	return c.inTx(ctx, "schedule retry of "+taskID, func(tx pgx.Tx) error {
		if err := changeOne(ctx, tx, `
			UPDATE execution_tasks SET status = 'pending', error = $3,
				next_attempt_at = clock_timestamp() + $4 * interval '1 millisecond'
			WHERE execution_id = $1 AND task_id = $2 AND status = 'running'`,
			c.exec.ID, taskID, reason, delay.Milliseconds()); err != nil {
			return err
		}
		return emit(ctx, tx, c.exec.ID, event.TaskRetryScheduled, event.Event{TaskID: taskID, Detail: reason})
	})
}

// FailTask implements engine.Claim.
func (c *claim) FailTask(ctx context.Context, taskID, reason string) error {
	return c.inTx(ctx, "record failure of "+taskID, func(tx pgx.Tx) error {
		if err := changeOne(ctx, tx, finishTask, c.exec.ID, taskID, engine.Failed, reason); err != nil {
			return err
		}
		if err := emit(ctx, tx, c.exec.ID, event.TaskFailed, event.Event{TaskID: taskID, Detail: reason}); err != nil {
			return err
		}
		// Others still running have been told to stop.
		if err := closeTasks(ctx, tx, c.exec.ID); err != nil {
			return err
		}
		if err := changeOne(ctx, tx, `
			UPDATE executions SET status = 'failed', finished_at = now()
			WHERE id = $1 AND status = 'running'`, c.exec.ID); err != nil {
			return err
		}
		return emit(ctx, tx, c.exec.ID, event.ExecutionFailed, event.Event{})
	})
}

// Succeed implements engine.Claim.
func (c *claim) Succeed(ctx context.Context) error {
	return c.inTx(ctx, "record success of "+c.exec.ID, func(tx pgx.Tx) error {
		if err := changeOne(ctx, tx, `
			UPDATE executions SET status = 'succeeded',
				started_at = coalesce(started_at, now()), finished_at = now()
			WHERE id = $1 AND status IN ('pending', 'running') AND NOT EXISTS (
				SELECT 1 FROM execution_tasks WHERE execution_id = $1 AND status <> 'succeeded')`,
			c.exec.ID); err != nil {
			return err
		}
		return emit(ctx, tx, c.exec.ID, event.ExecutionSucceeded, event.Event{})
	})
}
