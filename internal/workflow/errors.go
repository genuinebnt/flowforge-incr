package workflow

import (
	"fmt"
	"strings"
)

// InvalidError reports a definition that does not match the schema.
type InvalidError struct{ Reason string }

func (e *InvalidError) Error() string { return "invalid workflow: " + e.Reason }

// DuplicateTaskError reports two tasks with the same id.
type DuplicateTaskError struct{ ID string }

func (e *DuplicateTaskError) Error() string { return "duplicate task id: " + e.ID }

// UnknownDependencyError reports a dependency that names no task.
type UnknownDependencyError struct{ Task, Dependency string }

func (e *UnknownDependencyError) Error() string {
	return fmt.Sprintf("unknown dependency: %s (required by task %s)", e.Dependency, e.Task)
}

// CycleError reports a dependency cycle. Each task in Path depends on the next,
// and the last depends on the first.
type CycleError struct{ Path []string }

func (e *CycleError) Error() string {
	const shown = 10
	var b strings.Builder
	b.WriteString("cycle detected (each task depends on the next): ")
	for i, id := range e.Path {
		if i == shown {
			fmt.Fprintf(&b, "... (%d more) -> ", len(e.Path)-shown)
			break
		}
		b.WriteString(id + " -> ")
	}
	b.WriteString(e.Path[0])
	return b.String()
}
