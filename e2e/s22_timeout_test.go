package e2e

import (
	"strings"
	"testing"

	"flowforge/internal/pgtest"
)

const timingOut = `{"name":"w","tasks":[
	{"id":"slow","duration_ms":60000,"timeout_ms":200},
	{"id":"after","duration_ms":1,"depends_on":["slow"]}]}`

// A timeout is also the first way to see a failed execution from outside.
func TestTaskTimeoutFailsTheExecution(t *testing.T) {
	s := startServer(t, pgtest.Schema(t))
	s.expect(s.send("POST", "/v1/workflows", timingOut), 201, nil)
	r := runAPI(t, s.url, "run", "w", "--wait")
	id := executionLine.FindStringSubmatch(r.stdout)
	if r.code != 1 || id == nil || !strings.Contains(r.stdout, "execution "+id[1]+" failed") {
		t.Fatalf("%+v", r)
	}
	e := s.execution(id[1])
	if e.summary() != "failed: slow=failed/1 after=skipped/0" || e.Tasks[0].Error != "timed out after 200ms" {
		t.Fatalf("%s %q", e.summary(), e.Tasks[0].Error)
	}
}

func TestZeroTimeoutIsRejected(t *testing.T) {
	body := `{"name":"w","tasks":[{"id":"a","duration_ms":1,"timeout_ms":0}]}`
	assertFails(t, run(t, "validate", writeFile(t, body)), "timeout_ms")
}
