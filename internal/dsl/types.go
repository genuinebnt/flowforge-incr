package dsl

// Type is a static type: what the checker knows about a value before the
// program runs.
//
// Port note: this wants to be a recursive enum, with the element type boxed.
type Type struct {
	kind typeKind
	elem *Type // of a list
}

type typeKind int

const (
	kindNothing typeKind = iota // what a function without a result returns
	kindInt
	kindDuration
	kindBool
	kindString
	kindTask
	kindList
)

var (
	tNothing  = Type{kind: kindNothing}
	tInt      = Type{kind: kindInt}
	tDuration = Type{kind: kindDuration}
	tBool     = Type{kind: kindBool}
	tString   = Type{kind: kindString}
	tTask     = Type{kind: kindTask}
)

var namedTypes = map[string]Type{"int": tInt, "duration": tDuration, "bool": tBool, "string": tString, "task": tTask}

func listOf(elem Type) Type { return Type{kind: kindList, elem: &elem} }

// Equal compares structurally: two list[int] are the same type.
func (t Type) Equal(u Type) bool {
	return t.kind == u.kind && (t.kind != kindList || t.elem.Equal(*u.elem))
}

// describe names a type as it reads in an error message, in the same words the
// run-time errors use.
func (t Type) describe() string {
	switch t.kind {
	case kindInt:
		return "a number"
	case kindDuration:
		return "a duration"
	case kindBool:
		return "a boolean"
	case kindString:
		return "a string"
	case kindTask:
		return "a task"
	case kindList:
		return "a " + t.String()
	}
	return "nothing"
}

// String writes a type as a program would.
func (t Type) String() string {
	if t.kind == kindList {
		return "list[" + t.elem.String() + "]"
	}
	for name, named := range namedTypes {
		if named.kind == t.kind {
			return name
		}
	}
	return "nothing"
}
