package workflow

import (
	"errors"
	"testing"
)

func TestSemanticErrorsCarryNames(t *testing.T) {
	_, err := Compile(Definition{Name: "w", Tasks: []Task{{ID: "b", DependsOn: []string{"ghost"}}}})
	if e, ok := errors.AsType[*UnknownDependencyError](err); !ok || e.Task != "b" || e.Dependency != "ghost" {
		t.Fatalf("got %v", err)
	}

	_, err = Compile(Definition{Name: "w", Tasks: []Task{{ID: "d"}, {ID: "d"}}})
	if e, ok := errors.AsType[*DuplicateTaskError](err); !ok || e.ID != "d" {
		t.Fatalf("got %v", err)
	}
}

// A definition built in code gets the same field checks as a parsed one.
func TestCompileChecksFields(t *testing.T) {
	_, err := Compile(Definition{Name: ""})
	if _, ok := errors.AsType[*InvalidError](err); !ok {
		t.Fatalf("got %v", err)
	}
}
