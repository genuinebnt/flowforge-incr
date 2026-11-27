// Package engine runs workflow executions and defines the state they move
// through.
package engine

import (
	"context"
	"errors"
	"time"

	"flowforge/internal/workflow"
)

// Status is the state of an execution or of one of its tasks.
//
//	execution: pending -> running -> succeeded | failed | cancelled
//	task:      pending -> running -> succeeded | failed | cancelled
//	           running -> pending (failed, and will be retried)
//	           pending -> skipped
//
// A pending execution may also be cancelled. A running task may be started
// again after its owner dies. Every status except pending and running is
// terminal.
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
	Cancelled Status = "cancelled"
)

// Terminal reports whether the status can never change again.
func (s Status) Terminal() bool { return s != Pending && s != Running }

// Execution is one run of one version of a workflow.
type Execution struct {
	ID       string
	Workflow string
	Version  int
	Status   Status
	// CancelRequested is set once someone has asked for cancellation. The
	// execution becomes cancelled when its owner acts on the request.
	CancelRequested bool
	// TraceParent is that of the request which created the execution.
	TraceParent string
	CreatedAt   time.Time
	StartedAt   *time.Time
	FinishedAt  *time.Time
	// Tasks is in execution order.
	Tasks []TaskState
}

// TaskState is the recorded progress of one task in an execution.
type TaskState struct {
	Task     workflow.Task
	Status   Status
	Attempts int
	// RetryIn is how long a pending task must still wait before it may be
	// retried. The store computes it with its own clock, so servers with
	// different clocks agree.
	RetryIn time.Duration
	Error   string
}

var (
	// ErrNotFound means the named workflow or execution does not exist.
	ErrNotFound = errors.New("not found")
	// ErrBusy means another process currently owns the execution.
	ErrBusy = errors.New("execution is being run by another process")
	// ErrConflict means a state change was not legal from the stored state.
	ErrConflict = errors.New("state changed unexpectedly")
	// ErrCancelRequested is the cancellation cause that asks Execute to cancel
	// the execution, as opposed to merely stopping. StartTask also returns it.
	ErrCancelRequested = errors.New("cancellation requested")
	// ErrParked means the execution is only waiting for a retry far enough away
	// that Execute gave up ownership. It must be run again later.
	ErrParked = errors.New("parked until a retry is due")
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
// atomically, and rejects illegal ones with ErrConflict. Writing is only
// possible through a Claim, so ownership cannot be forgotten.
type Claim interface {
	// Execution is the state read when the claim was taken.
	Execution() Execution
	// StartTask marks a task running, counts the attempt and marks the
	// execution running. It returns ErrCancelRequested instead if cancellation
	// has been requested.
	StartTask(ctx context.Context, taskID string) error
	// SucceedTask marks a running task succeeded.
	SucceedTask(ctx context.Context, taskID string) error
	// Park records that nothing needs doing for delay. The caller should then
	// release the claim.
	Park(ctx context.Context, delay time.Duration) error
	// RetryTask puts a failed running task back to pending, not to be started
	// until delay has passed.
	RetryTask(ctx context.Context, taskID, reason string, delay time.Duration) error
	// FailTask marks a running task failed, other running tasks cancelled, every
	// pending task skipped and the execution failed.
	FailTask(ctx context.Context, taskID, reason string) error
	// Cancel marks running tasks cancelled, pending tasks skipped and the
	// execution cancelled.
	Cancel(ctx context.Context) error
	// Succeed marks the execution succeeded. Every task must have succeeded.
	Succeed(ctx context.Context) error
	// Release gives up ownership. It is safe to call more than once.
	Release()
}

// Job is one attempt at one task.
//
// (ExecutionID, task id) names the work and stays the same across attempts: it
// is the key a task with real side effects should use to make them idempotent.
type Job struct {
	ExecutionID string
	// Attempt counts from 1, including attempts cut short by a crash.
	Attempt int
	Task    workflow.Task
	// TraceParent links the job to the trace that caused it. It may be empty.
	TraceParent string
}

// Runner performs the work of one job. Delivery is at least once: a task whose
// process died before its success was recorded runs again, so real effects must
// be idempotent.
type Runner interface {
	Run(ctx context.Context, job Job) error
}

// RunnerFunc adapts a function to a Runner.
type RunnerFunc func(ctx context.Context, job Job) error

// Run calls f.
func (f RunnerFunc) Run(ctx context.Context, job Job) error { return f(ctx, job) }

// ErrSimulated is how Sleeper fails a task that asks to fail.
var ErrSimulated = errors.New("simulated failure")

// Sleeper simulates a task by waiting for its duration. It then fails if the
// task's fail_attempts says this attempt should.
var Sleeper Runner = RunnerFunc(func(ctx context.Context, job Job) error {
	timer := time.NewTimer(job.Task.Duration())
	defer timer.Stop()
	select {
	case <-timer.C:
		if job.Attempt <= int(job.Task.FailAttempts) {
			return ErrSimulated
		}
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
