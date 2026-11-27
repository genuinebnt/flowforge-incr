// Package engine runs a workflow: it decides what happens to each task and
// when.
//
// It does not know how a task does its work (that is a Runner) or how anyone
// hears about progress (that is Observe). Keeping both outside lets tests run
// the engine with fake tasks and no output.
package engine

import (
	"context"
	"errors"
	"time"

	"flowforge/internal/workflow"
)

// Status is the state of a run or of one of its tasks.
//
//	run:  running -> succeeded | failed
//	task: pending -> running -> succeeded | failed
//	      pending -> skipped
//
// Port note: Go has no sum types, so this is a string with named constants and
// the compiler cannot check that a switch covers them all. Rust can do better.
type Status string

// The statuses. Skipped applies to tasks only.
const (
	Pending   Status = "pending"
	Running   Status = "running"
	Succeeded Status = "succeeded"
	Failed    Status = "failed"
	Skipped   Status = "skipped"
)

// ErrInterrupted means the caller cancelled before the work finished.
var ErrInterrupted = errors.New("interrupted")

// Runner performs the work of one task. It must return soon after ctx is
// cancelled.
//
// Port note: context.Context is Go's way of passing cancellation down a call
// chain. Async Rust cancels differently (by dropping a future, or with an
// explicit token). Decide which you mean before porting this signature.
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
	select { // whichever happens first
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
})

// Event is a task changing status.
type Event struct {
	TaskID string
	Status Status
	Error  string
}

// TaskState is the progress of one task.
type TaskState struct {
	Task   workflow.Task
	Status Status
	Error  string
}

// Report is the outcome of a run. Tasks are in execution order.
type Report struct {
	Status Status
	Tasks  []TaskState
}

// Executor runs workflows one task at a time.
type Executor struct {
	Runner Runner
	// Observe, if set, is called on every task status change.
	Observe func(Event)
}

// Execute runs every task in dependency order.
//
// A failing task is a normal outcome, not an error from Execute: the report
// says Failed, and every task not yet started is Skipped. This engine stops at
// the first failure, even for tasks that did not depend on the failed one.
//
// An error means Execute could not finish its job. Today the only case is
// ErrInterrupted.
func (e *Executor) Execute(ctx context.Context, w *workflow.Workflow) (Report, error) {
	report := Report{Status: Running}
	for _, task := range w.Order() {
		report.Tasks = append(report.Tasks, TaskState{Task: task, Status: Pending})
	}

	// Because w.Order() already respects dependencies, walking it in sequence is
	// enough. By the time a task is reached, everything it needs has succeeded.
	for i := range report.Tasks {
		// A pointer into the slice, so updates change the report itself.
		t := &report.Tasks[i]
		if ctx.Err() != nil {
			return report, ErrInterrupted
		}
		e.transition(t, Running, "")

		err := e.Runner.Run(ctx, t.Task)
		switch {
		case err != nil && ctx.Err() != nil:
			// The task failed because we cancelled it, which is not its fault.
			return report, ErrInterrupted
		case err != nil:
			e.transition(t, Failed, err.Error())
			for j := i + 1; j < len(report.Tasks); j++ {
				e.transition(&report.Tasks[j], Skipped, "")
			}
			report.Status = Failed
			return report, nil
		}
		e.transition(t, Succeeded, "")
	}
	report.Status = Succeeded
	return report, nil
}

// transition is the single place a task's status changes.
func (e *Executor) transition(t *TaskState, status Status, reason string) {
	t.Status, t.Error = status, reason
	if e.Observe != nil {
		e.Observe(Event{TaskID: t.Task.ID, Status: status, Error: reason})
	}
}
