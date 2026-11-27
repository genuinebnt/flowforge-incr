// Package engine runs workflow executions and defines the state they move
// through.
//
// It does not know how a task does its work (that is a Runner), where state is
// kept (a Store) or how anyone hears about progress (Observe).
package engine

import (
	"context"
	"errors"
	"fmt"
	"time"

	"flowforge/internal/workflow"
)

// Status is the state of an execution or of one of its tasks.
//
//	execution: pending -> running -> succeeded | failed
//	task:      pending -> running -> succeeded | failed
//	           pending -> skipped
//
// Port note: Go has no sum types, so this is a string with named constants and
// the compiler cannot check that a switch covers them all.
type Status string

// The statuses. Skipped applies to tasks only.
const (
	Pending   Status = "pending"
	Running   Status = "running"
	Succeeded Status = "succeeded"
	Failed    Status = "failed"
	Skipped   Status = "skipped"
)

// Terminal reports whether the status can never change again.
func (s Status) Terminal() bool { return s != Pending && s != Running }

// Execution is one run of one version of a workflow. A workflow is the plan; an
// execution is one attempt at carrying it out.
type Execution struct {
	ID         string
	Workflow   string
	Version    int
	Status     Status
	CreatedAt  time.Time
	StartedAt  *time.Time // nil until it starts
	FinishedAt *time.Time
	// Tasks is in execution order.
	Tasks []TaskState
}

// TaskState is the recorded progress of one task in an execution.
type TaskState struct {
	Task     workflow.Task
	Status   Status
	Attempts int
	Error    string
}

var (
	// ErrNotFound means the named workflow or execution does not exist.
	ErrNotFound = errors.New("not found")
	// ErrConflict means a state change was not legal from the stored state.
	ErrConflict = errors.New("state changed unexpectedly")
	// ErrInterrupted means the caller cancelled before the execution finished.
	ErrInterrupted = errors.New("interrupted")
)

// Store keeps execution state. Each method persists one state change
// atomically, and rejects an illegal one with ErrConflict.
//
// The interface is declared here, by its user, and implemented elsewhere. That
// is the usual Go direction: the engine does not import the database package.
//
// Port note: this is a trait. Decide where it should live so that your engine
// does not depend on your database crate or module.
type Store interface {
	Execution(ctx context.Context, executionID string) (Execution, error)
	// StartTask marks a task running, counts the attempt and marks the
	// execution running.
	StartTask(ctx context.Context, executionID, taskID string) error
	SucceedTask(ctx context.Context, executionID, taskID string) error
	// FailTask marks a running task failed, every pending task skipped and the
	// execution failed.
	FailTask(ctx context.Context, executionID, taskID, reason string) error
	// Succeed marks the execution succeeded. Every task must have succeeded.
	Succeed(ctx context.Context, executionID string) error
}

// Runner performs the work of one task. It must return soon after ctx is
// cancelled.
type Runner interface {
	Run(ctx context.Context, task workflow.Task) error
}

// RunnerFunc adapts a plain function to the Runner interface.
type RunnerFunc func(ctx context.Context, task workflow.Task) error

// Run calls f.
func (f RunnerFunc) Run(ctx context.Context, task workflow.Task) error { return f(ctx, task) }

// Sleeper simulates a task by waiting for its duration, or until cancelled.
var Sleeper Runner = RunnerFunc(func(ctx context.Context, task workflow.Task) error {
	timer := time.NewTimer(task.Duration())
	defer timer.Stop()
	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
})

// Event is a task status change that has been persisted.
type Event struct {
	TaskID string
	Status Status
	Error  string
}

// persistTimeout bounds the writes that must survive cancellation.
const persistTimeout = 10 * time.Second

// Executor runs executions one task at a time.
type Executor struct {
	Store  Store
	Runner Runner
	// Observe, if set, is called after each change is persisted.
	Observe func(Event)
}

// Execute runs a pending execution to a terminal status, which it returns.
//
// The rule is "save first, then announce". Nothing is reported as done unless
// it is in the store.
//
// A task error fails the execution and is not an error from Execute. If ctx is
// cancelled first, Execute returns ErrInterrupted and the execution is left as
// it was, unfinished.
func (e *Executor) Execute(ctx context.Context, executionID string) (Status, error) {
	exec, err := e.Store.Execution(ctx, executionID)
	if err != nil {
		return "", err
	}
	if exec.Status != Pending {
		return "", fmt.Errorf("execution %s is %s, not pending: %w", executionID, exec.Status, ErrConflict)
	}

	succeeded := make(map[string]bool, len(exec.Tasks))
	for i, t := range exec.Tasks {
		id := t.Task.ID
		if ctx.Err() != nil {
			return "", ErrInterrupted
		}
		// The order was computed at creation. Check it anyway: running a task
		// before its dependencies is the one thing this system must never do.
		for _, dep := range t.Task.DependsOn {
			if !succeeded[dep] {
				return "", fmt.Errorf("%w: task %s is ordered before its dependency %s", ErrConflict, id, dep)
			}
		}

		// Record the start before doing the work. If the process dies in
		// between, the stored state shows which task may have run.
		if err := e.Store.StartTask(ctx, executionID, id); err != nil {
			if ctx.Err() != nil {
				return "", ErrInterrupted
			}
			return "", err
		}
		e.observe(Event{TaskID: id, Status: Running})

		runErr := e.Runner.Run(ctx, t.Task)
		if runErr != nil && ctx.Err() != nil {
			return "", ErrInterrupted
		}

		// The outcome is known, so record it even if ctx has just been cancelled.
		if err := persist(ctx, func(ctx context.Context) error {
			if runErr != nil {
				return e.Store.FailTask(ctx, executionID, id, runErr.Error())
			}
			return e.Store.SucceedTask(ctx, executionID, id)
		}); err != nil {
			return "", err
		}
		if runErr != nil {
			e.observe(Event{TaskID: id, Status: Failed, Error: runErr.Error()})
			for _, rest := range exec.Tasks[i+1:] {
				e.observe(Event{TaskID: rest.Task.ID, Status: Skipped})
			}
			return Failed, nil
		}
		succeeded[id] = true
		e.observe(Event{TaskID: id, Status: Succeeded})
	}

	if err := persist(ctx, func(ctx context.Context) error {
		return e.Store.Succeed(ctx, executionID)
	}); err != nil {
		return "", err
	}
	return Succeeded, nil
}

func (e *Executor) observe(ev Event) {
	if e.Observe != nil {
		e.Observe(ev)
	}
}

// persist runs a write on a context that ignores the caller's cancellation but
// still has a deadline.
//
// Port note: this matters in async Rust too. Dropping a future mid-write would
// lose the result of work that already happened.
func persist(ctx context.Context, write func(context.Context) error) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), persistTimeout)
	defer cancel()
	return write(ctx)
}
