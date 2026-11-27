// Package apitypes holds the JSON shapes of the public HTTP API.
//
// The server produces them and clients consume them. They are separate from the
// engine's and the database's types on purpose: internal types can then change
// without breaking anyone who calls the API.
package apitypes

import (
	"time"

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
)

// ErrorBody is the body of every unsuccessful response.
type ErrorBody struct {
	Error Error `json:"error"`
}

// Error describes what went wrong.
type Error struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}
