package e2e

import "testing"

func TestStrictSchema(t *testing.T) {
	for _, body := range []string{
		`{"name":"w","tasks":[{"duration_ms":1}]}`,
		`{"name":"w","tasks":[{"id":"a"}]}`,
		`{"name":"w","tasks":[{"id":"","duration_ms":1}]}`,
		`{"name":"w","tasks":[{"id":"a\nb","duration_ms":1}]}`,
		`{"name":"w","tasks":[{"id":"a","duration_ms":1,"depend_on":["b"]}]}`,
		`{"name":"w","name":"x","tasks":[]}`,
		`null`,
	} {
		assertFails(t, run(t, "validate", writeFile(t, body)), "invalid")
	}
}
