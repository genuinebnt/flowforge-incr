// Package engine runs workflow executions and defines the state they move
// through.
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
// A running task may be started again after its owner dies. Succeeded, failed
// and skipped are terminal.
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
func (s Status) Terminal() bool { return s == Succeeded || s == Failed || s == Skipped }

// Execution is one run of one version of a workflow.
type Execution struct {
	ID         string
	Workflow   string
	Version    int
	Status     Status
	CreatedAt  time.Time
	StartedAt  *time.Time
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
	// ErrBusy means another process currently owns the execution.
	ErrBusy = errors.New("execution is being run by another process")
	// ErrConflict means a state change was not legal from the stored state.
	ErrConflict = errors.New("state changed unexpectedly")
	// ErrInterrupted means the caller cancelled before the execution finished.
	// It can be resumed later.
	ErrInterrupted = errors.New("interrupted")
)

// Store gives out exclusive ownership of executions.
type Store interface {
	// Claim takes ownership of an execution. It returns ErrNotFound or ErrBusy
	// when it cannot. Ownership must end if the owning process dies.
	Claim(ctx context.Context, executionID string) (Claim, error)
}

// Claim is ownership of one execution. Each method persists one state change
// atomically, and rejects illegal ones with ErrConflict.
//
// Writing is only possible through a Claim. Ownership is therefore not a rule
// callers have to remember: without it there is nothing to call.
//
// Port note: this fits Rust's ownership well. Consider what dropping a claim
// should do, and whether release can fail or needs to await.
type Claim interface {
	// Execution is the state read when the claim was taken.
	Execution() Execution
	// StartTask marks a task running, counts the attempt and marks the
	// execution running.
	StartTask(ctx context.Context, taskID string) error
	// SucceedTask marks a running task succeeded.
	SucceedTask(ctx context.Context, taskID string) error
	// FailTask marks a running task failed, every pending task skipped and the
	// execution failed.
	FailTask(ctx context.Context, taskID, reason string) error
	// Succeed marks the execution succeeded. Every task must have succeeded.
	Succeed(ctx context.Context) error
	// Release gives up ownership. It is safe to call more than once.
	Release()
}

// Runner performs the work of one task. Delivery is at least once: a task whose
// process died before its success was recorded runs again, so real effects must
// be idempotent.
type Runner interface {
	Run(ctx context.Context, executionID string, task workflow.Task) error
}

// RunnerFunc adapts a function to a Runner.
type RunnerFunc func(ctx context.Context, executionID string, task workflow.Task) error

// Run calls f.
func (f RunnerFunc) Run(ctx context.Context, executionID string, task workflow.Task) error {
	return f(ctx, executionID, task)
}

// Sleeper simulates a task by waiting for its duration.
var Sleeper Runner = RunnerFunc(func(ctx context.Context, _ string, task workflow.Task) error {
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
	// Claimed, if set, is called once ownership has been obtained.
	Claimed func()
	// Observe, if set, is called after each change is persisted.
	Observe func(Event)
}

// Execute starts or resumes an execution and runs it to a terminal status,
// which it returns. Tasks already recorded as succeeded are not run again. A
// finished execution is returned unchanged.
//
// A task error fails the execution and is not an error from Execute. If ctx is
// cancelled first, Execute returns ErrInterrupted and the execution stays
// resumable.
func (e *Executor) Execute(ctx context.Context, executionID string) (Status, error) {
	claim, err := e.Store.Claim(ctx, executionID)
	if err != nil {
		return "", interrupted(ctx, err)
	}
	defer claim.Release()
	if e.Claimed != nil {
		e.Claimed()
	}

	exec := claim.Execution()
	if exec.Status.Terminal() {
		return exec.Status, nil
	}

	succeeded := make(map[string]bool, len(exec.Tasks))
	for _, t := range exec.Tasks {
		if t.Status == Succeeded {
			succeeded[t.Task.ID] = true
		}
	}

	for _, t := range exec.Tasks {
		id := t.Task.ID
		if succeeded[id] {
			continue
		}
		if ctx.Err() != nil {
			return "", ErrInterrupted
		}
		// Guard the core invariant against a corrupt stored order.
		for _, dep := range t.Task.DependsOn {
			if !succeeded[dep] {
				return "", fmt.Errorf("%w: task %s is ordered before its dependency %s", ErrConflict, id, dep)
			}
		}

		if err := claim.StartTask(ctx, id); err != nil {
			return "", interrupted(ctx, err)
		}
		e.observe(Event{TaskID: id, Status: Running})

		runErr := e.Runner.Run(ctx, executionID, t.Task)
		if runErr != nil && ctx.Err() != nil {
			return "", ErrInterrupted // the task stays running and is retried on resume
		}

		// The outcome is known, so record it even if ctx has just been cancelled.
		if err := persist(ctx, func(ctx context.Context) error {
			if runErr != nil {
				return claim.FailTask(ctx, id, runErr.Error())
			}
			return claim.SucceedTask(ctx, id)
		}); err != nil {
			return "", err
		}
		if runErr != nil {
			e.observe(Event{TaskID: id, Status: Failed, Error: runErr.Error()})
			return Failed, nil
		}
		succeeded[id] = true
		e.observe(Event{TaskID: id, Status: Succeeded})
	}

	if err := persist(ctx, claim.Succeed); err != nil {
		return "", err
	}
	return Succeeded, nil
}

func (e *Executor) observe(ev Event) {
	if e.Observe != nil {
		e.Observe(ev)
	}
}

func persist(ctx context.Context, write func(context.Context) error) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), persistTimeout)
	defer cancel()
	return write(ctx)
}

// interrupted reports err as ErrInterrupted when cancellation caused it.
func interrupted(ctx context.Context, err error) error {
	if ctx.Err() != nil {
		return fmt.Errorf("%w: %w", ErrInterrupted, err)
	}
	return err
}
