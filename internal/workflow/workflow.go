// Package workflow defines the workflow schema and turns untrusted JSON into
// a validated Workflow.
package workflow

import (
	"encoding/json/v2"
	"fmt"
	"math"
	"slices"
	"strings"
	"time"
	"unicode"

	"flowforge/internal/dag"
)

const (
	// MaxNameBytes bounds workflow names and task ids.
	MaxNameBytes = 200
	// MaxDurationMS is the longest duration a time.Duration can hold.
	MaxDurationMS = uint64(math.MaxInt64 / int64(time.Millisecond))
)

// Definition is a workflow as written by a user. It may be invalid.
type Definition struct {
	Name  string `json:"name"`
	Tasks []Task `json:"tasks"`
}

// Task is one vertex of a workflow.
type Task struct {
	ID         string   `json:"id"`
	DurationMS uint64   `json:"duration_ms"`
	DependsOn  []string `json:"depends_on"`
}

// Duration is the task's estimated running time.
func (t Task) Duration() time.Duration { return time.Duration(t.DurationMS) * time.Millisecond }

// Workflow is a validated definition: names are usable, ids are unique, every
// dependency exists and there is no cycle. Only Compile creates one.
type Workflow struct {
	def   Definition
	order []Task
}

// Definition returns the definition the workflow was compiled from. The caller
// must not modify it.
func (w *Workflow) Definition() Definition { return w.def }

// Name is the workflow's name.
func (w *Workflow) Name() string { return w.def.Name }

// Order returns the tasks in an order that is safe to execute. Ties are broken
// by the smallest id. The caller must not modify it.
func (w *Workflow) Order() []Task { return w.order }

// The wire types use pointers to tell a missing field from a zero value.
type wireDefinition struct {
	Name  *string      `json:"name"`
	Tasks *[]*wireTask `json:"tasks"`
}

type wireTask struct {
	ID         *string   `json:"id"`
	DurationMS *uint64   `json:"duration_ms"`
	DependsOn  []*string `json:"depends_on"`
}

// Parse decodes and validates a JSON definition. Field names are case
// sensitive; unknown and repeated fields are rejected.
func Parse(data []byte) (*Workflow, error) {
	var wire *wireDefinition
	if err := json.Unmarshal(data, &wire, json.RejectUnknownMembers(true)); err != nil {
		return nil, &InvalidError{Reason: err.Error()}
	}
	switch {
	case wire == nil:
		return nil, &InvalidError{Reason: "the document is null"}
	case wire.Name == nil:
		return nil, &InvalidError{Reason: `missing field "name"`}
	case wire.Tasks == nil:
		return nil, &InvalidError{Reason: `missing field "tasks"`}
	}

	def := Definition{Name: *wire.Name, Tasks: make([]Task, len(*wire.Tasks))}
	for i, t := range *wire.Tasks {
		switch {
		case t == nil:
			return nil, invalidf("tasks[%d] is null", i)
		case t.ID == nil:
			return nil, invalidf(`tasks[%d]: missing field "id"`, i)
		case t.DurationMS == nil:
			return nil, invalidf(`tasks[%d]: missing field "duration_ms"`, i)
		}
		deps := make([]string, len(t.DependsOn))
		for j, d := range t.DependsOn {
			if d == nil {
				return nil, invalidf("tasks[%d].depends_on[%d] is null", i, j)
			}
			deps[j] = *d
		}
		def.Tasks[i] = Task{ID: *t.ID, DurationMS: *t.DurationMS, DependsOn: deps}
	}
	return Compile(def)
}

// Compile validates a definition and computes its execution order. Which error
// it reports does not depend on the order in which tasks are declared, except
// that schema errors name the first offending position.
func Compile(def Definition) (*Workflow, error) {
	if err := checkName(def.Name); err != nil {
		return nil, invalidf("name: %v", err)
	}
	for i, t := range def.Tasks {
		if err := checkName(t.ID); err != nil {
			return nil, invalidf("tasks[%d].id: %v", i, err)
		}
		if t.DurationMS > MaxDurationMS {
			return nil, invalidf("tasks[%d].duration_ms: must be at most %d", i, MaxDurationMS)
		}
	}

	// A task's graph node is its rank by id, so "smallest node first" in the
	// graph means "smallest id first" here.
	byID := slices.Clone(def.Tasks)
	slices.SortFunc(byID, func(a, b Task) int { return strings.Compare(a.ID, b.ID) })

	node := make(map[string]int, len(byID))
	for i, t := range byID {
		if _, ok := node[t.ID]; ok {
			return nil, &DuplicateTaskError{ID: t.ID}
		}
		node[t.ID] = i
	}

	deps := make([][]int, len(byID))
	for v, t := range byID {
		for _, id := range t.DependsOn {
			u, ok := node[id]
			if !ok {
				return nil, &UnknownDependencyError{Task: t.ID, Dependency: id}
			}
			deps[v] = append(deps[v], u)
		}
	}

	order, cycle := dag.New(deps).Sort()
	if cycle != nil {
		path := make([]string, len(cycle))
		for i, v := range cycle {
			path[i] = byID[v].ID
		}
		return nil, &CycleError{Path: path}
	}

	w := &Workflow{def: def, order: make([]Task, len(order))}
	for i, v := range order {
		w.order[i] = byID[v]
	}
	return w, nil
}

// checkName keeps names printable on one line and small enough to index.
func checkName(s string) error {
	switch {
	case s == "":
		return fmt.Errorf("must not be empty")
	case s == "." || s == "..":
		return fmt.Errorf("must not be %q, which cannot appear in a URL path", s)
	case len(s) > MaxNameBytes:
		return fmt.Errorf("must be at most %d bytes", MaxNameBytes)
	case strings.TrimSpace(s) != s:
		return fmt.Errorf("%q must not start or end with whitespace", s)
	case strings.ContainsFunc(s, unicode.IsControl):
		return fmt.Errorf("%q must not contain control characters", s)
	}
	return nil
}

func invalidf(format string, args ...any) error {
	return &InvalidError{Reason: fmt.Sprintf(format, args...)}
}
