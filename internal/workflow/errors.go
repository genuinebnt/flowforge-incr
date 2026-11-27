package workflow

import "fmt"

// Errors are types, not just strings, so that callers can tell them apart
// without reading message text. A later HTTP API will turn each type into a
// status code, while the command line turns them all into exit code 1.
//
// Port note: this family of types maps naturally onto a single Rust enum.

// InvalidError reports input that does not match the workflow schema.
type InvalidError struct{ Reason string }

func (e *InvalidError) Error() string { return "invalid workflow: " + e.Reason }

// DuplicateTaskError reports two tasks with the same id.
type DuplicateTaskError struct{ ID string }

func (e *DuplicateTaskError) Error() string { return "duplicate task id: " + e.ID }

// UnknownDependencyError reports a dependency that names no task. It carries
// both ids, because a message without them is useless in a large file.
type UnknownDependencyError struct{ Task, Dependency string }

func (e *UnknownDependencyError) Error() string {
	return fmt.Sprintf("unknown dependency: %s (required by task %s)", e.Dependency, e.Task)
}
