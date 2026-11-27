// Package event defines the events an execution produces.
//
// These are a public contract: they are streamed to clients and published to
// other services. Add fields and types freely, but never change the meaning of
// an existing one.
package event

import "time"

// Type says what happened.
type Type string

// The event types.
const (
	ExecutionCreated         Type = "execution.created"
	ExecutionStarted         Type = "execution.started"
	ExecutionCancelRequested Type = "execution.cancel_requested"
	ExecutionSucceeded       Type = "execution.succeeded"
	ExecutionFailed          Type = "execution.failed"
	ExecutionCancelled       Type = "execution.cancelled"

	TaskStarted        Type = "task.started"
	TaskSucceeded      Type = "task.succeeded"
	TaskFailed         Type = "task.failed"
	TaskRetryScheduled Type = "task.retry_scheduled"
	TaskCancelled      Type = "task.cancelled"
	TaskSkipped        Type = "task.skipped"
)

// Final reports whether no event can follow this one.
func (t Type) Final() bool {
	return t == ExecutionSucceeded || t == ExecutionFailed || t == ExecutionCancelled
}

// SchemaVersion is the version of the Event shape. A consumer should reject a
// version it does not know instead of guessing.
const SchemaVersion = 1

// Event is one thing that happened to an execution.
type Event struct {
	Version     int    `json:"version"`
	ExecutionID string `json:"execution_id"`
	// Seq numbers an execution's events from 1 without gaps, in the order they
	// happened. (ExecutionID, Seq) identifies an event for ever, which is how
	// consumers recognise a duplicate.
	Seq     int64     `json:"seq"`
	Type    Type      `json:"type"`
	TaskID  string    `json:"task_id,omitzero"`
	Detail  string    `json:"detail,omitzero"`
	Attempt int       `json:"attempt,omitzero"`
	At      time.Time `json:"at"`
}
