package workflow

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

func ids(tasks []Task) []string {
	out := make([]string, len(tasks))
	for i, t := range tasks {
		out[i] = t.ID
	}
	return out
}

func TestParseValid(t *testing.T) {
	w, err := Parse([]byte(`{"name":"w","tasks":[
		{"id":"c","duration_ms":3,"depends_on":["a","b","a"]},
		{"id":"b","duration_ms":0,"depends_on":null},
		{"id":"a","duration_ms":1}
	]}`))
	if err != nil {
		t.Fatal(err)
	}
	if got, want := ids(w.Order()), []string{"a", "b", "c"}; !slices.Equal(got, want) {
		t.Fatalf("order = %v, want %v", got, want)
	}
	if got := ids(w.Definition().Tasks); !slices.Equal(got, []string{"c", "b", "a"}) {
		t.Fatalf("definition must keep declaration order, got %v", got)
	}
}

func TestParseRejectsBadShape(t *testing.T) {
	cases := map[string]string{
		"empty input":         ``,
		"not json":            `{ nope`,
		"null document":       `null`,
		"array document":      `[]`,
		"trailing data":       `{"name":"w","tasks":[]} {}`,
		"missing name":        `{"tasks":[]}`,
		"null name":           `{"name":null,"tasks":[]}`,
		"empty name":          `{"name":"","tasks":[]}`,
		"missing tasks":       `{"name":"w"}`,
		"tasks not a list":    `{"name":"w","tasks":"x"}`,
		"null task":           `{"name":"w","tasks":[null]}`,
		"missing id":          `{"name":"w","tasks":[{"duration_ms":1}]}`,
		"numeric id":          `{"name":"w","tasks":[{"id":7,"duration_ms":1}]}`,
		"empty id":            `{"name":"w","tasks":[{"id":"","duration_ms":1}]}`,
		"newline in id":       `{"name":"w","tasks":[{"id":"a\nb","duration_ms":1}]}`,
		"NUL in id":           `{"name":"w","tasks":[{"id":"a\u0000","duration_ms":1}]}`,
		"dot name":            `{"name":"..","tasks":[]}`,
		"padded id":           `{"name":"w","tasks":[{"id":" a","duration_ms":1}]}`,
		"long id":             `{"name":"w","tasks":[{"id":"` + strings.Repeat("a", 201) + `","duration_ms":1}]}`,
		"missing duration":    `{"name":"w","tasks":[{"id":"a"}]}`,
		"negative duration":   `{"name":"w","tasks":[{"id":"a","duration_ms":-5}]}`,
		"fraction duration":   `{"name":"w","tasks":[{"id":"a","duration_ms":1.5}]}`,
		"string duration":     `{"name":"w","tasks":[{"id":"a","duration_ms":"1"}]}`,
		"overflow duration":   `{"name":"w","tasks":[{"id":"a","duration_ms":9223372036855}]}`,
		"deps not a list":     `{"name":"w","tasks":[{"id":"a","duration_ms":1,"depends_on":"b"}]}`,
		"null dependency":     `{"name":"w","tasks":[{"id":"a","duration_ms":1,"depends_on":[null]}]}`,
		"misspelled field":    `{"name":"w","tasks":[{"id":"a","duration_ms":1,"depend_on":[]}]}`,
		"wrong case field":    `{"Name":"w","tasks":[]}`,
		"repeated field":      `{"name":"w","name":"x","tasks":[]}`,
		"unknown root member": `{"name":"w","tasks":[],"extra":1}`,
		"invalid utf-8":       "{\"name\":\"\xff\",\"tasks\":[]}",
	}
	for label, input := range cases {
		t.Run(label, func(t *testing.T) {
			_, err := Parse([]byte(input))
			if _, ok := errors.AsType[*InvalidError](err); !ok {
				t.Fatalf("Parse(%q) error = %v, want *InvalidError", input, err)
			}
		})
	}
}

func TestSemanticErrorsCarryNames(t *testing.T) {
	_, err := Compile(Definition{Name: "w", Tasks: []Task{{ID: "b", DependsOn: []string{"ghost"}}}})
	if e, ok := errors.AsType[*UnknownDependencyError](err); !ok || e.Task != "b" || e.Dependency != "ghost" {
		t.Fatalf("got %v", err)
	}

	_, err = Compile(Definition{Name: "w", Tasks: []Task{{ID: "d"}, {ID: "d"}}})
	if e, ok := errors.AsType[*DuplicateTaskError](err); !ok || e.ID != "d" {
		t.Fatalf("got %v", err)
	}

	_, err = Compile(Definition{Name: "w", Tasks: []Task{
		{ID: "a"},
		{ID: "z", DependsOn: []string{"x", "a"}},
		{ID: "x", DependsOn: []string{"y"}},
		{ID: "y", DependsOn: []string{"z"}},
	}})
	if e, ok := errors.AsType[*CycleError](err); !ok || !slices.Equal(e.Path, []string{"x", "y", "z"}) {
		t.Fatalf("got %v", err)
	}
}

func TestLongCycleMessageIsBounded(t *testing.T) {
	e := &CycleError{Path: make([]string, 20000)}
	if len(e.Error()) > 200 {
		t.Fatalf("message is %d bytes", len(e.Error()))
	}
}

func FuzzParse(f *testing.F) {
	f.Add([]byte(`{"name":"w","tasks":[{"id":"a","duration_ms":1,"depends_on":["a"]}]}`))
	f.Add([]byte(`{"name":"w","tasks":[{"id":"a","duration_ms":1},{"id":"b","duration_ms":2,"depends_on":["a"]}]}`))
	f.Fuzz(func(t *testing.T, data []byte) {
		w, err := Parse(data)
		if err != nil {
			return
		}
		done := map[string]bool{}
		for _, task := range w.Order() {
			for _, d := range task.DependsOn {
				if !done[d] {
					t.Fatalf("%q ordered before its dependency %q", task.ID, d)
				}
			}
			done[task.ID] = true
		}
		if len(done) != len(w.Definition().Tasks) {
			t.Fatalf("order has %d tasks, definition %d", len(done), len(w.Definition().Tasks))
		}
	})
}
