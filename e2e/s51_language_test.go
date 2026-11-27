package e2e

import (
	"strings"
	"testing"

	"flowforge/internal/pgtest"
)

// A program goes all the way: compiled by the client, run by the server.
func TestProgramRunsOnTheServer(t *testing.T) {
	s := startServer(t, pgtest.Schema(t))
	if r := runAPI(t, s.url, "workflow", "create", "../examples/deploy.flow"); r.code != 0 ||
		r.stdout != "created deploy version 1 (8 tasks)\n" {
		t.Fatalf("%+v", r)
	}
	r := runAPI(t, s.url, "run", "deploy", "--wait")
	if r.code != 0 || !strings.Contains(r.stdout, "task announce succeeded\n") {
		t.Fatalf("%+v", r)
	}
}

func TestRunawayProgramFailsFast(t *testing.T) {
	assertFails(t, run(t, "validate", flowFile(t, "workflow(\"w\")\nfn f() -> int { return f() }\nlet x = f()")), "too deeply")
}
