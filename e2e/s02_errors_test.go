package e2e

import "testing"

func TestUsageErrors(t *testing.T) {
	for _, args := range [][]string{{}, {"validate"}, {"validate", "a", "b"}, {"frobnicate"}} {
		assertFails(t, run(t, args...), "usage")
	}
}

func TestMissingFileIsNamed(t *testing.T) {
	assertFails(t, run(t, "validate", "/definitely/not/here.json"), "/definitely/not/here.json")
}

func TestMalformedInput(t *testing.T) {
	for _, body := range []string{
		"", "{ this is not json", `[]`,
		`{"name":"w","tasks":[{"id":"a","duration_ms":-5}]}`,
		`{"name":"w","tasks":[{"id":7,"duration_ms":1}]}`,
		`{"name":"w","tasks":"nope"}`,
		`{"name":"w","tasks":[{"id":"a","duration_ms":1,"depends_on":"b"}]}`,
	} {
		assertFails(t, run(t, "validate", writeFile(t, body)), "invalid")
	}
}
