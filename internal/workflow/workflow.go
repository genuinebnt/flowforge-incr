// Package workflow defines what a workflow is.
//
// A workflow is a directed graph written by a user: each task is a vertex, and
// "B depends on A" is an edge saying A must finish before B may start.
package workflow

import (
	"encoding/json/v2"
	"fmt"
	"math"
	"strings"
	"time"
	"unicode"
)

const (
	// MaxNameBytes bounds workflow names and task ids. Later they become
	// database keys and URL segments, where unbounded strings cause trouble.
	MaxNameBytes = 200
	// MaxWeight bounds a task's weight.
	MaxWeight = 1_000_000
	// MaxAttemptsLimit bounds max_attempts and fail_attempts.
	MaxAttemptsLimit = 100
	// MaxDurationMS is the longest duration time.Duration can represent.
	// Without this bound, converting a huge value would silently wrap around.
	MaxDurationMS = uint64(math.MaxInt64 / int64(time.Millisecond))
)

// Definition is a workflow as written by a user.
type Definition struct {
	Name  string `json:"name"`
	Tasks []Task `json:"tasks"`
}

// Task is one unit of work.
type Task struct {
	ID string `json:"id"`
	// DurationMS is how long the task is expected to take, in milliseconds.
	// It is unsigned because a negative duration has no meaning.
	DurationMS uint64 `json:"duration_ms"`
	// DependsOn lists the ids of tasks that must finish first.
	DependsOn []string `json:"depends_on"`
	// TimeoutMS is how long the task may run before it is stopped and counted
	// as failed. Zero means no limit. It is left out of JSON when unset, so
	// definitions saved before it existed still compare equal.
	TimeoutMS uint64 `json:"timeout_ms,omitzero"`
	// Weight is the task's resource need, in abstract units such as cores.
	// Zero, the unset value, means 1.
	Weight uint32 `json:"weight,omitzero"`
	// MaxAttempts is how often the task may be tried before it fails the
	// execution. Zero, the unset value, means once.
	MaxAttempts uint32 `json:"max_attempts,omitzero"`
	// RetryBackoffMS is the first delay between attempts. It doubles each time.
	RetryBackoffMS uint64 `json:"retry_backoff_ms,omitzero"`
	// FailAttempts makes the simulated task fail its first N attempts. It
	// exists only because tasks are simulated.
	FailAttempts uint32 `json:"fail_attempts,omitzero"`
}

// Attempts is how many times the task may be tried. Unset means once.
func (t Task) Attempts() int { return max(1, int(t.MaxAttempts)) }

// Backoff is the first retry delay, or zero for the engine's default.
func (t Task) Backoff() time.Duration { return time.Duration(t.RetryBackoffMS) * time.Millisecond }

// Units is how much of an execution's capacity the task occupies while it
// runs. An unset weight counts as 1.
func (t Task) Units() int { return max(1, int(t.Weight)) }

// Timeout is the task's time limit, or zero for none.
func (t Task) Timeout() time.Duration { return time.Duration(t.TimeoutMS) * time.Millisecond }

// Duration is the task's expected running time.
func (t Task) Duration() time.Duration { return time.Duration(t.DurationMS) * time.Millisecond }

// The wire types describe exactly what may arrive from outside. Their fields
// are pointers so that "missing" (nil) differs from "present but zero". A plain
// uint64 would turn a forgotten duration_ms into a valid 0.
//
// Port note: this is a Go workaround. Think about what your decoder does with a
// missing field before you copy this two-type arrangement.
type wireDefinition struct {
	Name  *string      `json:"name"`
	Tasks *[]*wireTask `json:"tasks"`
}

type wireTask struct {
	ID         *string   `json:"id"`
	DurationMS *uint64   `json:"duration_ms"`
	DependsOn  []*string `json:"depends_on"` // optional
	TimeoutMS  *uint64   `json:"timeout_ms"` // optional
	Weight     *uint32   `json:"weight"`     // optional

	MaxAttempts    *uint32 `json:"max_attempts"`     // optional
	RetryBackoffMS *uint64 `json:"retry_backoff_ms"` // optional
	FailAttempts   *uint32 `json:"fail_attempts"`    // optional
}

// Parse decodes and validates a JSON definition.
//
// It is deliberately strict. Field names are case sensitive, and unknown or
// repeated fields are rejected. Otherwise a typo such as "depend_on" would be
// ignored, and a task would quietly lose its dependency and run too early.
func Parse(data []byte) (*Workflow, error) {
	var wire *wireDefinition
	// json/v2 is already case sensitive and rejects repeated names, trailing
	// data and invalid UTF-8. Unknown members must be asked for.
	if err := json.Unmarshal(data, &wire, json.RejectUnknownMembers(true)); err != nil {
		return nil, &InvalidError{Reason: err.Error()}
	}
	switch {
	case wire == nil:
		return nil, invalidf("the document is null")
	case wire.Name == nil:
		return nil, invalidf(`missing field "name"`)
	case wire.Tasks == nil:
		return nil, invalidf(`missing field "tasks"`)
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
		if t.TimeoutMS != nil {
			// Written as zero, it would be ambiguous: no limit, or no time at all?
			if *t.TimeoutMS == 0 {
				return nil, invalidf("tasks[%d].timeout_ms: must be at least 1; leave it out for no limit", i)
			}
			def.Tasks[i].TimeoutMS = *t.TimeoutMS
		}
		if t.Weight != nil {
			if *t.Weight == 0 {
				return nil, invalidf("tasks[%d].weight: must be at least 1", i)
			}
			def.Tasks[i].Weight = *t.Weight
		}
		if t.MaxAttempts != nil {
			if *t.MaxAttempts == 0 {
				return nil, invalidf("tasks[%d].max_attempts: must be at least 1", i)
			}
			def.Tasks[i].MaxAttempts = *t.MaxAttempts
		}
		if t.RetryBackoffMS != nil {
			def.Tasks[i].RetryBackoffMS = *t.RetryBackoffMS
		}
		if t.FailAttempts != nil {
			def.Tasks[i].FailAttempts = *t.FailAttempts
		}
	}
	return Compile(def)
}

// checkFields applies the rules on individual values. It is separate from
// decoding because a Definition built in code needs the same rules.
func checkFields(def Definition) error {
	if err := checkName(def.Name); err != nil {
		return invalidf("name: %v", err)
	}
	for i, t := range def.Tasks {
		if err := checkName(t.ID); err != nil {
			return invalidf("tasks[%d].id: %v", i, err)
		}
		if t.DurationMS > MaxDurationMS {
			return invalidf("tasks[%d].duration_ms: must be at most %d", i, MaxDurationMS)
		}
		if t.MaxAttempts > MaxAttemptsLimit || t.FailAttempts > MaxAttemptsLimit {
			return invalidf("tasks[%d]: max_attempts and fail_attempts must be at most %d", i, MaxAttemptsLimit)
		}
		if t.RetryBackoffMS > MaxDurationMS {
			return invalidf("tasks[%d].retry_backoff_ms: must be at most %d", i, MaxDurationMS)
		}
		if t.Weight > MaxWeight {
			return invalidf("tasks[%d].weight: must be at most %d", i, MaxWeight)
		}
		if t.TimeoutMS > MaxDurationMS {
			return invalidf("tasks[%d].timeout_ms: must be at most %d", i, MaxDurationMS)
		}
	}
	return nil
}

// checkName keeps names printable on one line, usable in a URL and small
// enough to index. Control characters matter: `order` will print one id per
// line, so an id containing a newline would forge extra output.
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
