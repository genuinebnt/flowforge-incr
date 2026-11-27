// Package postgres stores workflow definitions and execution state in
// PostgreSQL.
package postgres

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"flowforge/internal/engine"
	"flowforge/internal/event"
	"flowforge/internal/workflow"
)

// Store is safe for concurrent use.
type Store struct{ pool *pgxpool.Pool }

// Option adjusts how Open connects.
type Option func(*pgxpool.Config)

// WithMinPoolSize makes sure the pool may grow to at least n connections. Each
// claim keeps one connection for as long as it is held, so a process running
// many executions needs room for them and for everything else.
func WithMinPoolSize(n int) Option {
	return func(c *pgxpool.Config) { c.MaxConns = max(c.MaxConns, int32(n)) }
}

// Open connects to the database and brings its schema up to date. The caller
// must call Close.
func Open(ctx context.Context, url string, options ...Option) (*Store, error) {
	config, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, fmt.Errorf("database configuration: %w", err)
	}
	for _, option := range options {
		option(config)
	}
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("database configuration: %w", err)
	}
	s := &Store{pool: pool}
	if err := s.migrate(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("prepare database: %w", err)
	}
	return s, nil
}

// Close releases the connections. Every claim must have been released.
func (s *Store) Close() { s.pool.Close() }

// WorkflowVersion identifies a stored definition.
type WorkflowVersion struct {
	Name      string
	Version   int
	Tasks     int
	CreatedAt time.Time
}

var (
	// ErrExists means a workflow with that name has already been created.
	ErrExists = errors.New("already exists")
	// ErrVersionMismatch means the workflow has moved past the expected version.
	ErrVersionMismatch = errors.New("version mismatch")
	// ErrKeyReused means an idempotency key was reused for a different request.
	ErrKeyReused = errors.New("idempotency key was used for a different request")
)

// CreateWorkflow stores version 1 of a new workflow. It returns ErrExists if
// the name is taken.
func (s *Store) CreateWorkflow(ctx context.Context, w *workflow.Workflow) (WorkflowVersion, error) {
	return s.saveWorkflow(ctx, w, 0)
}

// UpdateWorkflow stores the version after expected, which must be the latest.
// If w equals that version, nothing is written and it is returned.
func (s *Store) UpdateWorkflow(ctx context.Context, w *workflow.Workflow, expected int) (WorkflowVersion, error) {
	if expected < 1 {
		return WorkflowVersion{}, ErrVersionMismatch
	}
	return s.saveWorkflow(ctx, w, expected)
}

func (s *Store) saveWorkflow(ctx context.Context, w *workflow.Workflow, expected int) (WorkflowVersion, error) {
	definition, err := json.Marshal(w.Definition())
	if err != nil {
		return WorkflowVersion{}, err
	}
	v := WorkflowVersion{Name: w.Name(), Tasks: len(w.Order())}

	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		// Serialises writers of one name, so the check below cannot go stale.
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock($1, hashtext($2))`, migrationLock, v.Name); err != nil {
			return err
		}
		var latest int
		var same bool
		var created time.Time
		err := tx.QueryRow(ctx, `
			SELECT version, created_at, definition = $2::jsonb
			FROM workflows WHERE name = $1 ORDER BY version DESC LIMIT 1`,
			v.Name, string(definition)).Scan(&latest, &created, &same)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		switch {
		case expected == 0 && latest > 0:
			return fmt.Errorf("workflow %q %w", v.Name, ErrExists)
		case expected > 0 && latest == 0:
			return fmt.Errorf("workflow %q %w", v.Name, engine.ErrNotFound)
		case expected != latest:
			return fmt.Errorf("workflow %q is at version %d, not %d: %w", v.Name, latest, expected, ErrVersionMismatch)
		case same:
			v.Version, v.CreatedAt = latest, created
			return nil
		}
		v.Version = latest + 1
		return tx.QueryRow(ctx, `
			INSERT INTO workflows (name, version, definition)
			VALUES ($1, $2, $3::jsonb) RETURNING created_at`,
			v.Name, v.Version, string(definition)).Scan(&v.CreatedAt)
	})
	if err != nil {
		return WorkflowVersion{}, fmt.Errorf("save workflow: %w", err)
	}
	return v, nil
}

// StoredWorkflow is one version together with its definition.
type StoredWorkflow struct {
	WorkflowVersion
	Definition workflow.Definition
}

// Workflow returns the latest version of the named workflow.
func (s *Store) Workflow(ctx context.Context, name string) (StoredWorkflow, error) {
	out := StoredWorkflow{WorkflowVersion: WorkflowVersion{Name: name}}
	var definition []byte
	err := s.pool.QueryRow(ctx, `
		SELECT version, created_at, definition
		FROM workflows WHERE name = $1 ORDER BY version DESC LIMIT 1`, name).
		Scan(&out.Version, &out.CreatedAt, &definition)
	if errors.Is(err, pgx.ErrNoRows) {
		return out, fmt.Errorf("workflow %q %w", name, engine.ErrNotFound)
	}
	if err != nil {
		return out, fmt.Errorf("read workflow: %w", err)
	}
	// Stored data is validated again: it may come from an older release.
	w, err := workflow.Parse(definition)
	if err != nil {
		// %v, not %w: a bad stored definition is our fault, not the caller's.
		return out, fmt.Errorf("stored definition of %q: %v", name, err)
	}
	out.Definition, out.Tasks = w.Definition(), len(w.Order())
	return out, nil
}

// Ping reports whether the database answers.
func (s *Store) Ping(ctx context.Context) error { return s.pool.Ping(ctx) }

// Workflows lists the latest version of up to limit workflows whose names sort
// after the given one, in byte order of name.
func (s *Store) Workflows(ctx context.Context, after string, limit int) ([]WorkflowVersion, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT DISTINCT ON (name COLLATE "C")
			name, version, jsonb_array_length(definition->'tasks'), created_at
		FROM workflows WHERE name COLLATE "C" > $1
		ORDER BY name COLLATE "C", version DESC LIMIT $2`, after, limit)
	if err != nil {
		return nil, fmt.Errorf("list workflows: %w", err)
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[WorkflowVersion])
}

// IdempotencyKey makes CreateExecution safe to repeat.
type IdempotencyKey struct {
	Principal   string
	Key         string
	RequestHash []byte
}

// CreateExecution records a pending execution of the latest version of the
// named workflow and returns its id. With a key that was used before for the
// same request, it returns the earlier id and replayed is true.
func (s *Store) CreateExecution(ctx context.Context, name string, key *IdempotencyKey) (id string, replayed bool, err error) {
	id = "ex-" + uuid.NewV7().String()

	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if key != nil {
			// A concurrent request with the same key blocks here until the first
			// one commits or rolls back.
			tag, err := tx.Exec(ctx, `
				INSERT INTO idempotency_keys (principal, key, request_hash, execution_id)
				VALUES ($1, $2, $3, $4) ON CONFLICT (principal, key) DO NOTHING`,
				key.Principal, key.Key, key.RequestHash, id)
			if err != nil {
				return err
			}
			if tag.RowsAffected() == 0 {
				var hash []byte
				if err := tx.QueryRow(ctx, `
					SELECT request_hash, execution_id FROM idempotency_keys
					WHERE principal = $1 AND key = $2`, key.Principal, key.Key).Scan(&hash, &id); err != nil {
					return err
				}
				if !bytes.Equal(hash, key.RequestHash) {
					return ErrKeyReused
				}
				replayed = true
				return nil
			}
		}
		if err := insertExecution(ctx, tx, id, name); err != nil {
			return err
		}
		return emit(ctx, tx, id, event.ExecutionCreated, event.Event{})
	})
	if err != nil {
		return "", false, fmt.Errorf("create execution: %w", err)
	}
	return id, replayed, nil
}

func insertExecution(ctx context.Context, tx pgx.Tx, id, name string) error {
	var workflowID int64
	var definition []byte
	err := tx.QueryRow(ctx,
		`SELECT id, definition FROM workflows WHERE name = $1 ORDER BY version DESC LIMIT 1`,
		name).Scan(&workflowID, &definition)
	if errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("workflow %q %w", name, engine.ErrNotFound)
	}
	if err != nil {
		return err
	}
	w, err := workflow.Parse(definition)
	if err != nil {
		return fmt.Errorf("stored definition of %q: %w", name, err)
	}

	if _, err := tx.Exec(ctx,
		`INSERT INTO executions (id, workflow_id, trace_parent) VALUES ($1, $2, $3)`,
		id, workflowID, engine.TraceParent(ctx)); err != nil {
		return err
	}
	_, err = tx.CopyFrom(ctx,
		pgx.Identifier{"execution_tasks"},
		[]string{"execution_id", "task_id", "position", "duration_ms", "depends_on", "timeout_ms", "weight",
			"max_attempts", "backoff_ms", "fail_attempts"},
		pgx.CopyFromSlice(len(w.Order()), func(i int) ([]any, error) {
			t := w.Order()[i]
			deps := t.DependsOn
			if deps == nil {
				deps = []string{}
			}
			return []any{id, t.ID, i, int64(t.DurationMS), deps, int64(t.TimeoutMS), t.Units(),
				t.Attempts(), int64(t.RetryBackoffMS), int64(t.FailAttempts)}, nil
		}))
	return err
}

const selectExecution = `
	SELECT e.id, w.name, w.version, e.status, e.cancel_requested_at IS NOT NULL,
		e.created_at, e.started_at, e.finished_at, e.trace_parent
	FROM executions e JOIN workflows w ON w.id = e.workflow_id`

func scanExecution(row pgx.CollectableRow) (e engine.Execution, err error) {
	err = row.Scan(&e.ID, &e.Workflow, &e.Version, &e.Status, &e.CancelRequested,
		&e.CreatedAt, &e.StartedAt, &e.FinishedAt, &e.TraceParent)
	return e, err
}

// RequestCancel records that an execution should be cancelled. The owner acts
// on it later. It returns ErrConflict if the execution has already finished
// some other way, and succeeds if it is already cancelled.
func (s *Store) RequestCancel(ctx context.Context, id string) error {
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var status engine.Status
		var requested bool
		// The lock makes the check and the change one step.
		err := tx.QueryRow(ctx, `
			SELECT status, cancel_requested_at IS NOT NULL FROM executions
			WHERE id = $1 FOR UPDATE`, id).Scan(&status, &requested)
		switch {
		case errors.Is(err, pgx.ErrNoRows):
			return fmt.Errorf("execution %q %w", id, engine.ErrNotFound)
		case err != nil:
			return err
		case status == engine.Cancelled, requested && !status.Terminal():
			return nil // already done: asking again changes nothing
		case status.Terminal():
			return fmt.Errorf("execution %q has already %s: %w", id, status, engine.ErrConflict)
		}
		if _, err := tx.Exec(ctx,
			`UPDATE executions SET cancel_requested_at = now() WHERE id = $1`, id); err != nil {
			return err
		}
		return emit(ctx, tx, id, event.ExecutionCancelRequested, event.Event{})
	})
	if err != nil {
		return fmt.Errorf("request cancellation: %w", err)
	}
	return nil
}

// Unfinished returns the ids of pending and running executions, oldest first,
// and whether cancellation has been requested for each.
func (s *Store) Unfinished(ctx context.Context) ([]Pending, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, cancel_requested_at IS NOT NULL FROM executions
		WHERE status IN ('pending', 'running')
			-- Parked executions are left alone until due, unless they are to be
			-- cancelled, which should not wait.
			AND (wake_at IS NULL OR wake_at <= clock_timestamp() OR cancel_requested_at IS NOT NULL)
		ORDER BY created_at, id`)
	if err != nil {
		return nil, fmt.Errorf("list unfinished executions: %w", err)
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Pending])
}

// Pending is an execution that still needs an owner to finish it.
type Pending struct {
	ID              string
	CancelRequested bool
}

// ExecutionFilter selects executions. Empty fields match everything.
type ExecutionFilter struct {
	Workflow string
	Status   engine.Status
	// Before is the id of the last execution on the previous page.
	Before string
	Limit  int
}

// Executions lists executions without their tasks, newest first. Ids are
// time ordered (UUIDv7), so ordering by id is stable under concurrent inserts.
func (s *Store) Executions(ctx context.Context, f ExecutionFilter) ([]engine.Execution, error) {
	rows, err := s.pool.Query(ctx, selectExecution+`
		WHERE ($1 = '' OR w.name = $1) AND ($2 = '' OR e.status = $2)
			AND ($3 = '' OR e.id COLLATE "C" < $3)
		ORDER BY e.id COLLATE "C" DESC LIMIT $4`,
		f.Workflow, string(f.Status), f.Before, f.Limit)
	if err != nil {
		return nil, fmt.Errorf("list executions: %w", err)
	}
	return pgx.CollectRows(rows, scanExecution)
}

// Execution returns one execution and its tasks, read from a single snapshot.
func (s *Store) Execution(ctx context.Context, id string) (engine.Execution, error) {
	var exec engine.Execution
	err := pgx.BeginTxFunc(ctx, s.pool,
		pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly},
		func(tx pgx.Tx) (err error) {
			exec, err = readExecution(ctx, tx, id)
			return err
		})
	return exec, err
}

type querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

func readExecution(ctx context.Context, q querier, id string) (engine.Execution, error) {
	rows, err := q.Query(ctx, selectExecution+` WHERE e.id = $1`, id)
	if err != nil {
		return engine.Execution{}, fmt.Errorf("read execution: %w", err)
	}
	exec, err := pgx.CollectExactlyOneRow(rows, scanExecution)
	if errors.Is(err, pgx.ErrNoRows) {
		return exec, fmt.Errorf("execution %q %w", id, engine.ErrNotFound)
	}
	if err != nil {
		return exec, fmt.Errorf("read execution: %w", err)
	}

	rows, err = q.Query(ctx, `
		SELECT task_id, duration_ms, depends_on, status, attempts, error, timeout_ms, weight,
			max_attempts, backoff_ms, fail_attempts,
			greatest(0, ceil(extract(epoch FROM next_attempt_at - clock_timestamp()) * 1000))::bigint
		FROM execution_tasks WHERE execution_id = $1 ORDER BY position`, id)
	if err != nil {
		return exec, fmt.Errorf("read tasks: %w", err)
	}
	exec.Tasks, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (t engine.TaskState, err error) {
		var duration, timeout, backoff int64
		var retryMS *int64
		err = row.Scan(&t.Task.ID, &duration, &t.Task.DependsOn, &t.Status, &t.Attempts, &t.Error, &timeout, &t.Task.Weight,
			&t.Task.MaxAttempts, &backoff, &t.Task.FailAttempts, &retryMS)
		t.Task.DurationMS, t.Task.TimeoutMS = uint64(duration), uint64(timeout)
		t.Task.RetryBackoffMS = uint64(backoff)
		// greatest() ignores NULL, so a task with no retry reads as 0.
		if retryMS != nil {
			t.RetryIn = time.Duration(*retryMS) * time.Millisecond
		}
		return t, err
	})
	if err != nil {
		return exec, fmt.Errorf("read tasks: %w", err)
	}
	return exec, nil
}
