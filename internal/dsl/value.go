package dsl

import (
	"math"
	"strings"

	"flowforge/internal/workflow"
)

// Value is a runtime value: int64, string, []Value, TaskRef or nil (nothing).
//
// The language is dynamically typed: types belong to values, and a mismatch is
// found only when the line runs. Step 52 changes that.
type Value any

// TaskRef is what task() returns. Using it as a dependency, instead of a
// string, means a misspelled name is an error at that very line.
type TaskRef struct{ ID string }

func typeName(v Value) string {
	switch v.(type) {
	case int64:
		return "a number"
	case string:
		return "a string"
	case []Value:
		return "a list"
	case TaskRef:
		return "a task"
	}
	return "nothing"
}

// Limits protect the compiler from a program that tries to use everything.
const (
	maxTasks       = 10_000
	maxValueLength = 100_000 // characters in a string, or items in a list
)

// builder collects what the program declares. Every evaluator shares it, so
// they cannot disagree about what the built-in functions mean.
type builder struct {
	def   workflow.Definition
	named bool
	ids   map[string]bool
}

func (b *builder) definition(pos Pos) (workflow.Definition, error) {
	if !b.named {
		return workflow.Definition{}, errorf(pos, `the program never names its workflow: add workflow("name")`)
	}
	return b.def, nil
}

// arithmetic applies a binary operator. Overflow is an error rather than a
// silent wrap-around to a nonsense value.
func arithmetic(pos Pos, op Kind, left, right Value) (Value, error) {
	if l, ok := left.(string); ok && op == Plus {
		if r, ok := right.(string); ok {
			if len(l)+len(r) > maxValueLength {
				return nil, errorf(pos, "the string is too long")
			}
			return l + r, nil
		}
	}
	l, lok := left.(int64)
	r, rok := right.(int64)
	if !lok || !rok {
		return nil, errorf(pos, "cannot apply %s to %s and %s", op, typeName(left), typeName(right))
	}
	var result int64
	overflow := false
	switch op {
	case Plus:
		result = l + r
		overflow = (r > 0 && result < l) || (r < 0 && result > l)
	case Minus:
		result = l - r
		overflow = (r < 0 && result < l) || (r > 0 && result > l)
	case Star:
		result = l * r
		overflow = l != 0 && (result/l != r || (l == -1 && r == math.MinInt64))
	case Slash:
		if r == 0 {
			return nil, errorf(pos, "division by zero")
		}
		overflow = l == math.MinInt64 && r == -1
		if !overflow {
			result = l / r
		}
	}
	if overflow {
		return nil, errorf(pos, "the number is out of range")
	}
	return result, nil
}

func negate(pos Pos, v Value) (Value, error) {
	n, ok := v.(int64)
	if !ok {
		return nil, errorf(pos, "cannot negate %s", typeName(v))
	}
	if n == math.MinInt64 {
		return nil, errorf(pos, "the number is out of range")
	}
	return -n, nil
}

// call runs a built-in function.
func (b *builder) call(pos Pos, name string, args []Value) (Value, error) {
	switch name {
	case "workflow":
		title, ok := arg[string](args, 0)
		if len(args) != 1 || !ok {
			return nil, errorf(pos, `workflow takes one string: workflow("name")`)
		}
		if b.named {
			return nil, errorf(pos, "the workflow is already named %q", b.def.Name)
		}
		b.def.Name, b.named = title, true
		return nil, nil
	case "task":
		return b.task(pos, args)
	}
	return nil, errorf(pos, "there is no function called %s", name)
}

func arg[T any](args []Value, i int) (v T, ok bool) {
	if i < len(args) {
		v, ok = args[i].(T)
	}
	return v, ok
}

// task declares a task: task(id, duration_ms) or task(id, duration_ms, [deps]).
func (b *builder) task(pos Pos, args []Value) (Value, error) {
	id, idOK := arg[string](args, 0)
	ms, msOK := arg[int64](args, 1)
	if len(args) < 2 || len(args) > 3 || !idOK || !msOK {
		return nil, errorf(pos, "task takes an id, a duration in milliseconds and optionally a list of dependencies")
	}
	if ms < 0 {
		return nil, errorf(pos, "a duration cannot be negative")
	}
	t := workflow.Task{ID: id, DurationMS: uint64(ms), DependsOn: []string{}}
	if len(args) == 3 {
		deps, ok := args[2].([]Value)
		if !ok {
			return nil, errorf(pos, "dependencies must be a list, not %s", typeName(args[2]))
		}
		for _, d := range deps {
			switch dep := d.(type) {
			case TaskRef:
				t.DependsOn = append(t.DependsOn, dep.ID)
			case string:
				t.DependsOn = append(t.DependsOn, dep)
			default:
				return nil, errorf(pos, "a dependency must be a task or its id, not %s", typeName(d))
			}
		}
	}
	if err := b.add(pos, t); err != nil {
		return nil, err
	}
	return TaskRef{id}, nil
}

// add records a task. Duplicates are reported here, with a line number, which
// the later validation could not give.
func (b *builder) add(pos Pos, t workflow.Task) error {
	if b.ids == nil {
		b.ids = map[string]bool{}
	}
	if b.ids[t.ID] {
		return errorf(pos, "duplicate task id %q", strings.ToValidUTF8(t.ID, "?"))
	}
	if len(b.def.Tasks) >= maxTasks {
		return errorf(pos, "more than %d tasks", maxTasks)
	}
	b.ids[t.ID] = true
	b.def.Tasks = append(b.def.Tasks, t)
	return nil
}
