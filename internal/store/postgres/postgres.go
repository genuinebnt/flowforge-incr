// Package postgres stores workflow definitions and execution state in
// PostgreSQL.
package postgres

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"flowforge/internal/engine"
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

// SaveWorkflow stores w as the next version of its name. If it equals the
// latest version nothing is written and created is false.
func (s *Store) SaveWorkflow(ctx context.Context, w *workflow.Workflow) (v WorkflowVersion, created bool, err error) {
	definition, err := json.Marshal(w.Definition())
	if err != nil {
		return v, false, err
	}
	v = WorkflowVersion{Name: w.Name(), Tasks: len(w.Order())}

	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		// Without this, two writers could both allocate the same version.
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock($1, hashtext($2))`, migrationLock, v.Name); err != nil {
			return err
		}
		var same bool
		err := tx.QueryRow(ctx, `
			SELECT version, created_at, definition = $2::jsonb
			FROM workflows WHERE name = $1 ORDER BY version DESC LIMIT 1`,
			v.Name, string(definition)).Scan(&v.Version, &v.CreatedAt, &same)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		if same {
			return nil
		}
		v.Version++
		created = true
		return tx.QueryRow(ctx, `
			INSERT INTO workflows (name, version, definition)
			VALUES ($1, $2, $3::jsonb) RETURNING created_at`,
			v.Name, v.Version, string(definition)).Scan(&v.CreatedAt)
	})
	if err != nil {
		return WorkflowVersion{}, false, fmt.Errorf("save workflow: %w", err)
	}
	return v, created, nil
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

// Workflows lists the latest version of each workflow, by name.
func (s *Store) Workflows(ctx context.Context) ([]WorkflowVersion, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT DISTINCT ON (name) name, version, jsonb_array_length(definition->'tasks'), created_at
		FROM workflows ORDER BY name, version DESC`)
	if err != nil {
		return nil, fmt.Errorf("list workflows: %w", err)
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[WorkflowVersion])
}

// CreateExecution records a pending execution of the latest version of the
// named workflow and returns its id.
func (s *Store) CreateExecution(ctx context.Context, name string) (string, error) {
	id := "ex-" + uuid.NewV7().String()

	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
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
		// Stored data is validated again: it may come from an older release.
		w, err := workflow.Parse(definition)
		if err != nil {
			return fmt.Errorf("stored definition of %q: %w", name, err)
		}

		if _, err := tx.Exec(ctx,
			`INSERT INTO executions (id, workflow_id) VALUES ($1, $2)`, id, workflowID); err != nil {
			return err
		}
		_, err = tx.CopyFrom(ctx,
			pgx.Identifier{"execution_tasks"},
			[]string{"execution_id", "task_id", "position", "duration_ms", "depends_on"},
			pgx.CopyFromSlice(len(w.Order()), func(i int) ([]any, error) {
				t := w.Order()[i]
				deps := t.DependsOn
				if deps == nil {
					deps = []string{}
				}
				return []any{id, t.ID, i, int64(t.DurationMS), deps}, nil
			}))
		return err
	})
	if err != nil {
		return "", fmt.Errorf("create execution: %w", err)
	}
	return id, nil
}

const selectExecution = `
	SELECT e.id, w.name, w.version, e.status, e.created_at, e.started_at, e.finished_at
	FROM executions e JOIN workflows w ON w.id = e.workflow_id`

func scanExecution(row pgx.CollectableRow) (e engine.Execution, err error) {
	err = row.Scan(&e.ID, &e.Workflow, &e.Version, &e.Status, &e.CreatedAt, &e.StartedAt, &e.FinishedAt)
	return e, err
}

// Executions lists executions without their tasks, oldest first. With
// unfinishedOnly it returns only those that are pending or running.
func (s *Store) Executions(ctx context.Context, unfinishedOnly bool) ([]engine.Execution, error) {
	rows, err := s.pool.Query(ctx, selectExecution+`
		WHERE NOT $1 OR e.status IN ('pending', 'running')
		ORDER BY e.created_at, e.id`, unfinishedOnly)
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
		SELECT task_id, duration_ms, depends_on, status, attempts, error
		FROM execution_tasks WHERE execution_id = $1 ORDER BY position`, id)
	if err != nil {
		return exec, fmt.Errorf("read tasks: %w", err)
	}
	exec.Tasks, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (t engine.TaskState, err error) {
		var duration int64
		err = row.Scan(&t.Task.ID, &duration, &t.Task.DependsOn, &t.Status, &t.Attempts, &t.Error)
		t.Task.DurationMS = uint64(duration)
		return t, err
	})
	if err != nil {
		return exec, fmt.Errorf("read tasks: %w", err)
	}
	return exec, nil
}
