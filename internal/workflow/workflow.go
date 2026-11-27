// Package workflow defines what a workflow is.
//
// A workflow is a directed graph written by a user: each task is a vertex, and
// "B depends on A" is an edge saying A must finish before B may start.
package workflow

import (
	"encoding/json/v2"
	"fmt"
)

// Definition is a workflow as written by a user.
//
// The struct tags map JSON keys to fields. Port note: this plays the role that
// a derive-based serialisation library plays in Rust.
type Definition struct {
	Name  string `json:"name"`
	Tasks []Task `json:"tasks"`
}

// Task is one unit of work.
type Task struct {
	ID string `json:"id"`
	// DurationMS is how long the task is expected to take, in milliseconds.
	// It is unsigned because a negative duration has no meaning. Choosing the
	// type makes the decoder reject one without any extra code.
	DurationMS uint64 `json:"duration_ms"`
	// DependsOn lists the ids of tasks that must finish first.
	DependsOn []string `json:"depends_on"`
}

// Parse decodes a JSON workflow definition.
func Parse(data []byte) (Definition, error) {
	var def Definition
	if err := json.Unmarshal(data, &def); err != nil {
		return Definition{}, fmt.Errorf("invalid workflow: %w", err)
	}
	return def, nil
}
