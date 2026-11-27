package workflow

import (
	"errors"
	"strings"
	"testing"
)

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
		"dot name":            `{"name":"..","tasks":[]}`,
		"missing tasks":       `{"name":"w"}`,
		"tasks not a list":    `{"name":"w","tasks":"x"}`,
		"null task":           `{"name":"w","tasks":[null]}`,
		"missing id":          `{"name":"w","tasks":[{"duration_ms":1}]}`,
		"numeric id":          `{"name":"w","tasks":[{"id":7,"duration_ms":1}]}`,
		"empty id":            `{"name":"w","tasks":[{"id":"","duration_ms":1}]}`,
		"newline in id":       `{"name":"w","tasks":[{"id":"a\nb","duration_ms":1}]}`,
		"NUL in id":           `{"name":"w","tasks":[{"id":"a\u0000","duration_ms":1}]}`,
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
