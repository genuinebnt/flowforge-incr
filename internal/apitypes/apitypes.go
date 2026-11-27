// Package apitypes holds the JSON shapes of the public HTTP API.
//
// The server produces them and clients consume them. They are separate from the
// engine's and the database's types on purpose: internal types can then change
// without breaking anyone who calls the API.
package apitypes

import (
	"time"

	"flowforge/internal/event"
	"flowforge/internal/workflow"
)

// WorkflowSummary describes the latest version of a workflow.
type WorkflowSummary struct {
	// ID identifies the workflow in URLs. It is the workflow's name.
	ID        string    `json:"id"`
	Version   int       `json:"version"`
	TaskCount int       `json:"task_count"`
	CreatedAt time.Time `json:"created_at"`
}

// Workflow is a version together with its definition.
type Workflow struct {
	WorkflowSummary
	Definition workflow.Definition `json:"definition"`
}

// WorkflowList is the answer to GET /v1/workflows.
//
// A list is wrapped in an object, never returned as a bare array, so that
// fields such as a next-page cursor can be added without breaking clients.
type WorkflowList struct {
	Items []WorkflowSummary `json:"items"`
	// NextCursor, if present, fetches the next page. It is opaque: clients must
	// not read or build it.
	NextCursor string `json:"next_cursor,omitzero"`
}

// Error codes. Clients should branch on these, never on message text.
const (
	CodeInvalidWorkflow   = "invalid_workflow"
	CodeDuplicateTask     = "duplicate_task"
	CodeUnknownDependency = "unknown_dependency"
	CodeCycle             = "cycle"
	CodeNotFound          = "not_found"
	CodeMethodNotAllowed  = "method_not_allowed"
	CodePayloadTooLarge   = "payload_too_large"
	CodeUnsupportedMedia  = "unsupported_media_type"
	CodeInternal          = "internal"
	CodeInvalidRequest    = "invalid_request"
	CodeAlreadyExists     = "already_exists"
	CodeVersionMismatch   = "version_mismatch"
	CodeVersionRequired   = "version_required"
	CodeKeyReused         = "idempotency_key_reused"
	CodeConflict          = "conflict"
	CodeUnauthenticated   = "unauthenticated"
	CodeForbidden         = "forbidden"
	CodeTimeout           = "timeout"
	CodeRateLimited       = "rate_limited"
)

// ErrorBody is the body of every unsuccessful response.
type ErrorBody struct {
	Error Error `json:"error"`
}

// Error describes what went wrong.
type Error struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	// RequestID identifies the request in the server's logs.
	RequestID string `json:"request_id,omitzero"`
}

// ExecutionSummary describes an execution without its tasks.
type ExecutionSummary struct {
	ID              string     `json:"id"`
	WorkflowID      string     `json:"workflow_id"`
	WorkflowVersion int        `json:"workflow_version"`
	Status          string     `json:"status"`
	CancelRequested bool       `json:"cancel_requested,omitzero"`
	CreatedAt       time.Time  `json:"created_at"`
	StartedAt       *time.Time `json:"started_at,omitzero"`
	FinishedAt      *time.Time `json:"finished_at,omitzero"`
}

// Execution is an execution with its tasks, in execution order.
type Execution struct {
	ExecutionSummary
	Tasks []Task `json:"tasks"`
}

// Task is the progress of one task.
type Task struct {
	ID         string   `json:"id"`
	Status     string   `json:"status"`
	Attempts   int      `json:"attempts"`
	DurationMS uint64   `json:"duration_ms"`
	DependsOn  []string `json:"depends_on"`
	TimeoutMS  uint64   `json:"timeout_ms,omitzero"`
	Weight     int      `json:"weight"`
	// MaxAttempts is how often it may be tried. RetryInMS is set while it waits
	// to be tried again.
	MaxAttempts int    `json:"max_attempts"`
	RetryInMS   int64  `json:"retry_in_ms,omitzero"`
	Error       string `json:"error,omitzero"`
}

// ExecutionList is the answer to GET /v1/executions.
type ExecutionList struct {
	Items      []ExecutionSummary `json:"items"`
	NextCursor string             `json:"next_cursor,omitzero"`
}

// TaskList is the answer to GET /v1/executions/{id}/tasks.
type TaskList struct {
	Items []Task `json:"items"`
}

// Analysis is the answer to GET /v1/workflows/{id}/analysis. Times are
// milliseconds from the start, assuming unlimited workers.
type Analysis struct {
	WorkflowID      string       `json:"workflow_id"`
	WorkflowVersion int          `json:"workflow_version"`
	MakespanMS      uint64       `json:"makespan_ms"`
	TotalWorkMS     uint64       `json:"total_work_ms"`
	CriticalPath    []string     `json:"critical_path"`
	Tasks           []TaskTiming `json:"tasks"`
}

// TaskTiming says when a task can run.
type TaskTiming struct {
	ID               string `json:"id"`
	EarliestStartMS  uint64 `json:"earliest_start_ms"`
	EarliestFinishMS uint64 `json:"earliest_finish_ms"`
	LatestStartMS    uint64 `json:"latest_start_ms"`
	SlackMS          uint64 `json:"slack_ms"`
	RemainingMS      uint64 `json:"remaining_ms"`
	Critical         bool   `json:"critical"`
}

// Explanations is the answer to GET /v1/executions/{id}/explain.
type Explanations struct {
	Policy string        `json:"policy"`
	Items  []Explanation `json:"items"`
}

// Explanation says why a task is where it is.
type Explanation struct {
	TaskID    string   `json:"task_id"`
	Status    string   `json:"status"`
	State     string   `json:"state"`
	Reason    string   `json:"reason"`
	BlockedBy []string `json:"blocked_by,omitzero"`
	Rank      int      `json:"rank,omitzero"`
	Priority  int64    `json:"priority"`
}

// Impact is the answer to GET /v1/workflows/{id}/impact.
type Impact struct {
	TaskID             string   `json:"task_id"`
	Direct             []string `json:"direct"`
	Downstream         []string `json:"downstream"`
	SlackMS            uint64   `json:"slack_ms"`
	DelayMS            uint64   `json:"delay_ms"`
	MakespanIncreaseMS uint64   `json:"makespan_increase_ms"`
}

// EventList is the answer to GET /v1/executions/{id}/events.
type EventList struct {
	Items []event.Event `json:"items"`
	// NextAfter is the value of ?after= for the events that follow these.
	NextAfter int64 `json:"next_after"`
}
