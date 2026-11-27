package dsl

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"flowforge/internal/workflow"
)

// Everything the language MEANS is in this file: values, operators, built-in
// functions and limits. The interpreter and the VM both call into it, so they
// can differ in how they walk a program but not in what it does.

// Value is a runtime value: int64, Millis, bool, string, []Value, TaskRef or
// nil (nothing). Lists are never changed after they are made.
//
// At run time each value still carries its type, and operations still look.
// The checker (check.go) makes those looks succeed. They stay as a safety net,
// and as the meaning of the reference interpreter.
type Value any

// Millis is a length of time. It is not a number: adding 5 to 2s is almost
// certainly a mistake about units.
type Millis int64

// TaskRef is what task() returns. Using it as a dependency, instead of a
// string, means a misspelled name is an error at that very line.
type TaskRef struct{ ID string }

func typeName(v Value) string {
	switch v.(type) {
	case int64:
		return "a number"
	case Millis:
		return "a duration"
	case bool:
		return "a boolean"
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
	maxValueLength = 100_000 // bytes in a string, or items in a list
	maxCallDepth   = 200
	// maxFuel bounds the total work of a program.
	maxFuel = 2_000_000
)

// builder collects what the program declares, and meters its work.
//
// Fuel is spent on things that can repeat or grow: loop turns, calls, the size
// of every new string and list, and items compared. Both evaluators spend it at
// the same points, so they run out at the same moment. It is charged BEFORE
// the work is done.
//
// Why meter size and not only steps? "s = s + s" in a loop takes few steps and
// doubles memory each time.
type builder struct {
	def   workflow.Definition
	named bool
	ids   map[string]bool
	spent int
}

func (b *builder) charge(pos Pos, units int) error {
	b.spent += max(1, units)
	if b.spent > maxFuel {
		return errorf(pos, "the program does too much work (is there a loop or recursion that is too big?)")
	}
	return nil
}

func (b *builder) definition(pos Pos) (workflow.Definition, error) {
	if !b.named {
		return workflow.Definition{}, errorf(pos, `the program never names its workflow: add workflow("name")`)
	}
	return b.def, nil
}

func (b *builder) list(pos Pos, items []Value) (Value, error) {
	if len(items) > maxValueLength {
		return nil, errorf(pos, "the list is too long")
	}
	return items, b.charge(pos, len(items))
}

func condition(pos Pos, v Value) (bool, error) {
	c, ok := v.(bool)
	if !ok {
		return false, faultf(pos, "a condition must be a boolean, not %s", typeName(v))
	}
	return c, nil
}

func iterable(pos Pos, v Value) ([]Value, error) {
	items, ok := v.([]Value)
	if !ok {
		return nil, faultf(pos, "for needs a list, not %s", typeName(v))
	}
	return items, nil
}

func (b *builder) index(pos Pos, list, at Value) (Value, error) {
	items, ok := list.([]Value)
	i, isInt := at.(int64)
	if !ok || !isInt {
		return nil, faultf(pos, "cannot index %s with %s", typeName(list), typeName(at))
	}
	if i < 0 || i >= int64(len(items)) {
		return nil, errorf(pos, "index %d is outside a list of %d", i, len(items))
	}
	return items[i], nil
}

// unary applies - or !.
func unary(pos Pos, op Kind, v Value) (Value, error) {
	switch n := v.(type) {
	case bool:
		if op == Not {
			return !n, nil
		}
	case int64:
		if op == Minus {
			if n == math.MinInt64 {
				return nil, errorf(pos, "the number is out of range")
			}
			return -n, nil
		}
	}
	return nil, faultf(pos, "cannot apply %s to %s", op, typeName(v))
}

// binary applies every two-sided operator except && and ||, which control
// whether their right side is evaluated at all.
func (b *builder) binary(pos Pos, op Kind, left, right Value) (Value, error) {
	mismatch := func() error {
		return faultf(pos, "cannot apply %s to %s and %s", op, typeName(left), typeName(right))
	}
	if op == Eq || op == Ne {
		same, err := b.equal(pos, left, right)
		if err != nil {
			return nil, err
		}
		return same == (op == Eq), nil
	}
	switch l := left.(type) {
	case string:
		r, ok := right.(string)
		if !ok {
			return nil, mismatch()
		}
		switch op {
		case Plus:
			if len(l)+len(r) > maxValueLength {
				return nil, errorf(pos, "the string is too long")
			}
			if err := b.charge(pos, len(l)+len(r)); err != nil {
				return nil, err
			}
			return l + r, nil
		case Lt, Le, Gt, Ge:
			return ordered(op, strings.Compare(l, r)), nil
		}
	case int64:
		switch r := right.(type) {
		case int64:
			if isComparison(op) {
				return ordered(op, compare(l, r)), nil
			}
			n, err := integer(pos, op, l, r)
			return n, err
		case Millis:
			if op == Star { // 3 * 2s
				n, err := integer(pos, op, l, int64(r))
				return Millis(valueOr(n)), err
			}
		}
	case Millis:
		switch r := right.(type) {
		case Millis:
			if isComparison(op) {
				return ordered(op, compare(l, r)), nil
			}
			if op == Plus || op == Minus {
				n, err := integer(pos, op, int64(l), int64(r))
				return Millis(valueOr(n)), err
			}
		case int64:
			if op == Star || op == Slash {
				n, err := integer(pos, op, int64(l), r)
				return Millis(valueOr(n)), err
			}
		}
	}
	return nil, mismatch()
}

func valueOr(v Value) int64 { n, _ := v.(int64); return n }

func isComparison(op Kind) bool { return op == Lt || op == Le || op == Gt || op == Ge }

func compare[T int64 | Millis](a, b T) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

func ordered(op Kind, c int) bool {
	switch op {
	case Lt:
		return c < 0
	case Le:
		return c <= 0
	case Gt:
		return c > 0
	}
	return c >= 0
}

// integer does checked arithmetic: overflow is an error, not a silent
// wrap-around to a nonsense value.
func integer(pos Pos, op Kind, l, r int64) (Value, error) {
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
	case Slash, Percent:
		if r == 0 {
			return nil, errorf(pos, "division by zero")
		}
		overflow = l == math.MinInt64 && r == -1
		if !overflow && op == Slash {
			result = l / r
		} else if !overflow {
			result = l % r
		}
	default:
		return nil, faultf(pos, "cannot apply %s to numbers", op)
	}
	if overflow {
		return nil, errorf(pos, "the number is out of range")
	}
	return result, nil
}

// equal compares values of the same type, item by item for lists.
//
// It charges for every item. A list can hold the same inner list twice, and
// that one the same again: forty levels is a few steps to build and a million
// million items to compare.
func (b *builder) equal(pos Pos, left, right Value) (bool, error) {
	if err := b.charge(pos, 1); err != nil {
		return false, err
	}
	if typeName(left) != typeName(right) {
		return false, faultf(pos, "cannot compare %s with %s", typeName(left), typeName(right))
	}
	l, isList := left.([]Value)
	if !isList {
		return left == right, nil
	}
	r := right.([]Value)
	if len(l) != len(r) {
		return false, nil
	}
	for i := range l {
		same, err := b.equal(pos, l[i], r[i])
		if err != nil || !same {
			return false, err
		}
	}
	return true, nil
}

// builtinNames are the functions the language provides.
var builtinNames = []string{"workflow", "task", "len", "append", "range", "str"}

type namedValue struct {
	name  string
	value Value
}

// call runs a built-in function.
func (b *builder) call(pos Pos, name string, args []Value, named []namedValue) (Value, error) {
	if len(named) > 0 && name != "task" {
		return nil, faultf(pos, "%s takes no named arguments", name)
	}
	switch name {
	case "workflow":
		title, ok := arg[string](args, 0)
		if len(args) != 1 || !ok {
			return nil, faultf(pos, `workflow takes one string: workflow("name")`)
		}
		if b.named {
			return nil, errorf(pos, "the workflow is already named %q", b.def.Name)
		}
		b.def.Name, b.named = title, true
		return nil, nil
	case "task":
		return b.task(pos, args, named)
	case "len":
		if len(args) == 1 {
			switch v := args[0].(type) {
			case []Value:
				return int64(len(v)), nil
			case string:
				return int64(len(v)), nil
			}
		}
		return nil, faultf(pos, "len takes a list or a string")
	case "append":
		items, ok := arg[[]Value](args, 0)
		if len(args) != 2 || !ok {
			return nil, faultf(pos, "append takes a list and an item")
		}
		// A copy every time, so no one else's list can change. Clone then append
		// is O(n), which the fuel charge reflects.
		return b.list(pos, append(slices.Clip(items), args[1]))
	case "range":
		from, to := int64(0), int64(0)
		var ok bool
		switch len(args) {
		case 1:
			to, ok = args[0].(int64)
		case 2:
			var fromOK, toOK bool
			from, fromOK = args[0].(int64)
			to, toOK = args[1].(int64)
			ok = fromOK && toOK
		}
		if !ok {
			return nil, faultf(pos, "range takes range(end) or range(start, end)")
		}
		n := max(0, to-from)
		if to > from && (n <= 0 || n > maxValueLength) {
			return nil, errorf(pos, "the list is too long")
		}
		if err := b.charge(pos, int(n)); err != nil {
			return nil, err
		}
		items := make([]Value, n)
		for i := range items {
			items[i] = from + int64(i)
		}
		return items, nil
	case "str":
		if len(args) == 1 {
			var s string
			switch v := args[0].(type) {
			case int64:
				s = strconv.FormatInt(v, 10)
			case Millis:
				s = fmt.Sprintf("%dms", int64(v))
			case bool:
				s = strconv.FormatBool(v)
			case string:
				s = v
			case TaskRef:
				s = v.ID
			default:
				return nil, faultf(pos, "str cannot convert %s", typeName(v))
			}
			return s, b.charge(pos, len(s))
		}
		return nil, faultf(pos, "str takes one value")
	}
	return nil, faultf(pos, "there is no function called %s", name)
}

func arg[T any](args []Value, i int) (v T, ok bool) {
	if i < len(args) {
		v, ok = args[i].(T)
	}
	return v, ok
}

// task declares a task:
//
//	task(id, duration, [deps], after:, retries:, backoff:, timeout:, weight:, fail:)
func (b *builder) task(pos Pos, args []Value, named []namedValue) (Value, error) {
	if len(args) < 2 || len(args) > 3 {
		return nil, faultf(pos, "task takes an id, a duration and optionally a list of dependencies")
	}
	id, idOK := args[0].(string)
	if !idOK {
		return nil, faultf(pos, "a task id must be a string, not %s", typeName(args[0]))
	}
	var ms int64
	switch d := args[1].(type) {
	case Millis:
		ms = int64(d)
	case int64:
		// The checker refuses this. The dynamic layer below it still reads a bare
		// number as milliseconds, as before durations existed.
		ms = d
	default:
		return nil, faultf(pos, "a task's duration must be a duration, not %s", typeName(d))
	}
	if ms < 0 {
		return nil, errorf(pos, "a duration cannot be negative")
	}
	t := workflow.Task{ID: id, DurationMS: uint64(ms), DependsOn: []string{}}
	dependencies := func(v Value) error {
		deps, ok := v.([]Value)
		if !ok {
			return faultf(pos, "dependencies must be a list, not %s", typeName(v))
		}
		if err := b.charge(pos, len(deps)); err != nil {
			return err
		}
		for _, d := range deps {
			switch dep := d.(type) {
			case TaskRef:
				t.DependsOn = append(t.DependsOn, dep.ID)
			case string:
				t.DependsOn = append(t.DependsOn, dep)
			default:
				return faultf(pos, "a dependency must be a task or its id, not %s", typeName(d))
			}
		}
		return nil
	}
	if len(args) == 3 {
		if err := dependencies(args[2]); err != nil {
			return nil, err
		}
	}
	for _, n := range named {
		count := func(least, most int64) (uint32, error) {
			v, ok := n.value.(int64)
			if !ok {
				return 0, faultf(pos, "%s must be a number", n.name)
			}
			if v < least || v > most {
				return 0, errorf(pos, "%s must be a number from %d to %d", n.name, least, most)
			}
			return uint32(v), nil
		}
		length := func() (uint64, error) {
			v, ok := n.value.(Millis)
			if !ok {
				return 0, faultf(pos, "%s must be a duration", n.name)
			}
			if v <= 0 {
				return 0, errorf(pos, "%s must be a positive duration", n.name)
			}
			return uint64(v), nil
		}
		var err error
		switch n.name {
		case "after":
			if len(args) == 3 {
				return nil, faultf(pos, "give the dependencies once, either third or as after:")
			}
			err = dependencies(n.value)
		case "retries":
			var v uint32
			v, err = count(0, workflow.MaxAttemptsLimit-1)
			t.MaxAttempts = v + 1
		case "backoff":
			t.RetryBackoffMS, err = length()
		case "timeout":
			t.TimeoutMS, err = length()
		case "weight":
			t.Weight, err = count(1, workflow.MaxWeight)
		case "fail":
			t.FailAttempts, err = count(0, workflow.MaxAttemptsLimit)
		default:
			err = faultf(pos, "task has no argument called %s", n.name)
		}
		if err != nil {
			return nil, err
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
